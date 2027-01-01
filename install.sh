#!/bin/sh
# Install bagent on Linux or macOS from the published releases.
#
#   curl -fsSL https://raw.githubusercontent.com/Hassan-ach/bagent/main/install.sh | sh
#   curl -fsSL .../install.sh | sh -s -- --version 0.1.0 --dir ~/bin
#
# To build from a checkout instead, use scripts/install.sh.
set -eu

REPO="https://github.com/Hassan-ach/bagent"
# Overridden by the tests to serve a fake release.
RELEASES="${BAGENT_RELEASES_URL:-$REPO/releases}"
SOURCES="${BAGENT_SOURCES_URL:-$REPO/archive/refs/tags}"

usage() {
	cat <<'EOF'
Install bagent (and its alias bgt) with the resource catalog.

Options:
  --version <x.y.z>  release to install (default: latest)
  --dir <path>       where the binaries go (default: ~/.local/bin, or $INSTALL_DIR)
  --data-dir <path>  where the catalog goes (default: ~/.local/share/bagent)
  --no-catalog       install the binaries only
  --uninstall        remove the binaries; the catalog and your settings are kept
  --help             show this help

Run it again to update. Resources and profiles you added to the catalog are kept.
EOF
}

say() { printf '%s\n' "$*"; }
step() { printf '%s%s%s %s\n' "$MAUVE" "==>" "$RESET" "$*"; }
die() {
	printf 'bagent install: %s\n' "$*" >&2
	exit 1
}

colours() {
	MAUVE="" BOLD="" RESET=""
	if [ -t 1 ] && [ -z "${NO_COLOR:-}" ] && [ "${TERM:-dumb}" != dumb ]; then
		esc=$(printf '\033')
		MAUVE="${esc}[38;5;183m" BOLD="${esc}[1m" RESET="${esc}[0m"
	fi
}

need() { command -v "$1" >/dev/null 2>&1 || die "$1 is required"; }

fetch() { # url file
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL --retry 2 -o "$2" "$1"
	elif command -v wget >/dev/null 2>&1; then
		wget -q -O "$2" "$1"
	else
		die "curl or wget is required"
	fi
}

sha256() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d ' ' -f 1
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | cut -d ' ' -f 1
	else
		die "sha256sum or shasum is required to check the download"
	fi
}

listed() { grep -q "[ *]$1\$" "$TMP/checksums.txt"; }

# download fetches a release file and refuses it unless its checksum matches.
download() {
	listed "$1" || die "release $VERSION has no $1"
	fetch "$BASE/$1" "$TMP/$1" || die "could not download $BASE/$1"
	want=$(awk -v f="$1" '{ n = $2; sub(/^\*/, "", n); if (n == f) print $1 }' "$TMP/checksums.txt")
	[ "$(sha256 "$TMP/$1")" = "$want" ] || die "checksum mismatch for $1, nothing was installed"
}

platform() {
	case "$(uname -s)" in
	Linux) OS=linux ;;
	Darwin) OS=darwin ;;
	*) die "only Linux and macOS are supported here; on Windows use install.ps1, see $REPO#install" ;;
	esac
	case "$(uname -m)" in
	x86_64 | amd64) ARCH=amd64 ;;
	arm64 | aarch64) ARCH=arm64 ;;
	*) die "no build for $(uname -m); build from source: $REPO" ;;
	esac
	# A shell under Rosetta reports x86_64 on Apple silicon.
	if [ "$OS" = darwin ] && [ "$(sysctl -n sysctl.proc_translated 2>/dev/null || echo 0)" = 1 ]; then
		ARCH=arm64
	fi
}

# put replaces a binary in one step, so a running bagent is not disturbed.
put() {
	cp "$1" "$BIN/.$2.new"
	chmod 755 "$BIN/.$2.new"
	mv -f "$BIN/.$2.new" "$BIN/$2"
}

# install_catalog merges the release's catalog into the installed one. Files
# from the previous release are dropped first; anything else is the user's.
install_catalog() {
	stage="$DATA/catalog.new"
	rm -rf "$stage"
	mkdir -p "$stage"
	if [ -d "$DATA/catalog" ]; then
		cp -R "$DATA/catalog/." "$stage/"
		if [ -f "$DATA/catalog.files" ]; then
			(cd "$stage" && while IFS= read -r f; do rm -f "./$f"; done) <"$DATA/catalog.files"
		fi
	fi
	(cd "$1" && find . -type f | sed 's|^\./||' | LC_ALL=C sort) >"$TMP/catalog.files"
	cp -R "$1/." "$stage/"
	find "$stage" -depth -type d -exec rmdir {} \; 2>/dev/null || true
	if [ -d "$DATA/catalog" ]; then
		rm -rf "$DATA/catalog.previous"
		mv "$DATA/catalog" "$DATA/catalog.previous"
	fi
	mv "$stage" "$DATA/catalog"
	cp "$TMP/catalog.files" "$DATA/catalog.files"
}

fetch_catalog() {
	archive="bagent_${VERSION}_catalog.tar.gz"
	mkdir -p "$TMP/catalog"
	if listed "$archive"; then
		download "$archive"
		tar -xzf "$TMP/$archive" -C "$TMP/catalog"
	else
		# Releases before the catalog archive: use the tagged sources.
		say "    this release has no catalog archive; using the sources of v$VERSION (no checksum)"
		fetch "$SOURCES/v$VERSION.tar.gz" "$TMP/source.tar.gz" || die "could not download the catalog"
		tar -xzf "$TMP/source.tar.gz" -C "$TMP/catalog"
	fi
	for dir in "$TMP/catalog/catalog" "$TMP"/catalog/*/catalog; do
		if [ -f "$dir/baseline.yaml" ]; then
			CATALOG=$dir
			return
		fi
	done
	die "the downloaded catalog is not usable"
}

# configure points bagent at the catalog unless the user already chose one.
configure() {
	config=$("$BIN/bagent" config show 2>/dev/null || true)
	case "$config" in
	*"catalog: (not set"*)
		"$BIN/bagent" config set-catalog "$DATA/catalog" >/dev/null
		;;
	*"catalog.path: $DATA/catalog"*) ;;
	*)
		current=$(printf '%s\n' "$config" | sed -n -e 's/^catalog\.path: //p' -e 's/^catalog\.repo: //p' -e 's/^catalog\.url: //p' | head -n 1)
		say "    your configured catalog is unchanged${current:+: $current}"
		say "    to use the new one: bagent config set-catalog \"$DATA/catalog\""
		;;
	esac
}

main() {
	colours
	VERSION="" WITH_CATALOG=1 UNINSTALL=0
	[ -n "${HOME:-}" ] || die "HOME is not set"
	BIN="${INSTALL_DIR:-$HOME/.local/bin}"
	DATA="${XDG_DATA_HOME:-$HOME/.local/share}/bagent"
	while [ $# -gt 0 ]; do
		case "$1" in
		--version | --dir | --data-dir)
			[ $# -ge 2 ] && [ -n "$2" ] || die "$1 needs a value"
			case "$1" in
			--version) VERSION=${2#v} ;;
			--dir) BIN=$2 ;;
			--data-dir) DATA=$2 ;;
			esac
			shift 2
			;;
		--no-catalog) WITH_CATALOG=0 && shift ;;
		--uninstall) UNINSTALL=1 && shift ;;
		-h | --help) usage && return ;;
		*) die "unknown option $1 (try --help)" ;;
		esac
	done

	if [ "$UNINSTALL" = 1 ]; then
		rm -f "$BIN/bagent" "$BIN/bgt"
		say "Removed bagent and bgt from $BIN."
		[ ! -d "$DATA" ] || say "The catalog is still in $DATA. It may hold resources and profiles you added."
		return
	fi

	need tar
	platform
	TMP=$(mktemp -d)
	trap 'rm -rf "$TMP"' EXIT
	trap 'exit 130' INT
	trap 'exit 143' TERM

	BASE="$RELEASES/latest/download"
	[ -z "$VERSION" ] || BASE="$RELEASES/download/v$VERSION"
	fetch "$BASE/checksums.txt" "$TMP/checksums.txt" || die "could not find ${VERSION:-the latest release} at $BASE"
	if [ -z "$VERSION" ]; then
		VERSION=$(sed -n "s/.*bagent_\(.*\)_${OS}_${ARCH}\.tar\.gz\$/\1/p" "$TMP/checksums.txt" | head -n 1)
		[ -n "$VERSION" ] || die "the latest release has no build for $OS $ARCH"
		# Stay on this release even if a newer one appears meanwhile.
		BASE="$RELEASES/download/v$VERSION"
	fi

	step "Downloading bagent $VERSION for $OS $ARCH"
	name="bagent_${VERSION}_${OS}_${ARCH}"
	download "$name.tar.gz"
	tar -xzf "$TMP/$name.tar.gz" -C "$TMP"
	if [ "$WITH_CATALOG" = 1 ]; then
		step "Downloading the catalog"
		fetch_catalog
	fi

	# Everything is downloaded and checked: only now touch the machine.
	mkdir -p "$BIN" || die "cannot create $BIN; choose another place with --dir"
	[ -w "$BIN" ] || die "cannot write to $BIN; choose another place with --dir"
	step "Installing to $BIN"
	put "$TMP/$name/bagent" bagent
	ln -sf bagent "$BIN/bgt"
	if [ "$WITH_CATALOG" = 1 ]; then
		mkdir -p "$DATA"
		DATA=$(cd "$DATA" && pwd)
		step "Installing the catalog to $DATA/catalog"
		install_catalog "$CATALOG"
		configure
	fi

	say ""
	say "${BOLD}bagent $VERSION is installed.${RESET}"
	case ":$PATH:" in
	*":$BIN:"*)
		found=$(command -v bagent || true)
		[ "$found" = "$BIN/bagent" ] || say "Another bagent comes first on your PATH: $found"
		;;
	*)
		say "Add it to your PATH, in your shell profile:"
		case "${SHELL:-}" in
		*/fish) say "  fish_add_path \"$BIN\"" ;;
		*) say "  export PATH=\"$BIN:\$PATH\"" ;;
		esac
		;;
	esac
	say "Then, in a project:  cd my-project && bagent"
}

# Called last, so a download cut short runs nothing.
main "$@"
