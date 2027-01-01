#!/usr/bin/env bash
# Release installer, against a fake release served from disk (no network).

fake_release() { # root version resource-name
  local rel="$1/download/v$2" stage
  mkdir -p "$rel"
  for os in linux darwin; do
    for arch in amd64 arm64; do
      stage="$1/stage/bagent_$2_${os}_${arch}"
      mkdir -p "$stage"
      cp "$BAGENT_BIN" "$stage/bagent"
      ln -s bagent "$stage/bgt"
      tar -czf "$rel/bagent_$2_${os}_${arch}.tar.gz" -C "$1/stage" "bagent_$2_${os}_${arch}"
    done
  done
  mkdir -p "$1/stage$2/catalog/profiles" "$1/stage$2/catalog/$3"
  local skill="$1/stage$2/catalog/engineering/skills/bagent-cli"
  mkdir -p "$skill"
  cp "$PROJECT_ROOT/catalog/engineering/skills/bagent-cli/manifest.yaml" "$skill/"
  echo "# bagent-cli $2" > "$skill/SKILL.md"
  echo "resources: []" > "$1/stage$2/catalog/baseline.yaml"
  echo "$2" > "$1/stage$2/catalog/$3/file"
  echo "id: shipped" > "$1/stage$2/catalog/profiles/shipped.yaml"
  tar -czf "$rel/bagent_$2_catalog.tar.gz" -C "$1/stage$2" catalog
  (cd "$rel" && { sha256sum bagent_* 2>/dev/null || shasum -a 256 bagent_*; } > checksums.txt)
  rm -rf "$1/latest" && mkdir -p "$1/latest" && cp -R "$rel" "$1/latest/download"
}

test_install() {
  local tmp home script="$PROJECT_ROOT/install.sh"
  tmp="$(mktemp -d)"
  home="$tmp/home dir"
  mkdir -p "$home"
  local run=(env HOME="$home" SHELL=/bin/bash XDG_DATA_HOME= INSTALL_DIR= BAGENT_CONFIG="$home/config.yaml" BAGENT_RELEASES_URL="file://$tmp/rel" sh "$script")
  local data="$home/.local/share/bagent"

  fake_release "$tmp/rel" 1.0.0 old
  run_cmd "install latest" "${run[@]}"
  assert_eq "0" "$LAST_EXIT" "install exit 0"
  assert_contains "$LAST_OUTPUT" "bagent 1.0.0 is installed" "install reports the version"
  assert_contains "$LAST_OUTPUT" "export PATH=" "install explains PATH"
  assert_eq "yes" "$([ -x "$home/.local/bin/bagent" ] && [ -x "$home/.local/bin/bgt" ] && echo yes)" "install both binaries"
  assert_contains "$(cat "$home/config.yaml")" "$data/catalog" "install configures the catalog"
  assert_contains "$LAST_OUTPUT" "$home/config.yaml" "install names the config file"
  local skill="$home/.agents/skills/bagent-cli/SKILL.md"
  assert_eq "no" "$([ -e "$skill" ] && echo yes || echo no)" "no skill without a terminal or --skill"

  run_cmd "install with skill" "${run[@]}" --skill
  assert_eq "# bagent-cli 1.0.0" "$(cat "$skill")" "--skill installs the skill"

  # An update keeps what the user added and drops what the release dropped.
  echo "id: mine" > "$data/catalog/profiles/mine.yaml"
  fake_release "$tmp/rel" 1.1.0 new
  run_cmd "install update" "${run[@]}"
  assert_eq "0" "$LAST_EXIT" "update exit 0"
  assert_eq "id: mine" "$(cat "$data/catalog/profiles/mine.yaml")" "update keeps user profiles"
  assert_eq "1.1.0" "$(cat "$data/catalog/new/file")" "update adds new files"
  assert_eq "no" "$([ -e "$data/catalog/old" ] && echo yes || echo no)" "update drops removed files"
  assert_eq "# bagent-cli 1.1.0" "$(cat "$skill")" "update refreshes the skill"

  # A skill the user edited is theirs.
  echo "mine" > "$skill"
  run_cmd "install over own skill" "${run[@]}" --skill
  assert_eq "0" "$LAST_EXIT" "own skill exit 0"
  assert_eq "mine" "$(cat "$skill")" "own skill is kept"
  assert_contains "$LAST_OUTPUT" "skill install --force" "own skill is reported"

  # Questions: no to the catalog, yes (enter) to the skill.
  local other="$tmp/other home"
  mkdir -p "$other"
  printf 'n\n\n' > "$tmp/answers"
  run_cmd "install with questions" "${run[@]:0:7}" HOME="$other" BAGENT_TTY="$tmp/answers" BAGENT_CONFIG="$other/config.yaml" sh "$script"
  assert_eq "0" "$LAST_EXIT" "questions exit 0"
  assert_eq "no" "$([ -e "$other/.local/share/bagent/catalog" ] || [ -e "$other/config.yaml" ] && echo yes || echo no)" "a declined catalog is not installed or configured"
  assert_contains "$LAST_OUTPUT" "config set-catalog" "a declined catalog explains the next step"
  assert_eq "# bagent-cli 1.1.0" "$(cat "$other/.agents/skills/bagent-cli/SKILL.md")" "the skill installs without the catalog"

  run_cmd "install pinned" "${run[@]}" --version v1.0.0 --dir "$tmp/bin" --no-catalog
  assert_eq "0" "$LAST_EXIT" "pinned version exit 0"
  assert_contains "$LAST_OUTPUT" "bagent 1.0.0 is installed" "pinned version"
  assert_eq "1.1.0" "$(cat "$data/catalog/new/file")" "--no-catalog leaves the catalog"

  # A catalog the user chose stays the configured one.
  "$BAGENT_BIN" config set-catalog "$tmp/rel/stage1.0.0/catalog" --config "$home/config.yaml" >/dev/null
  run_cmd "install with own catalog" "${run[@]}"
  assert_contains "$LAST_OUTPUT" "catalog is unchanged: $tmp/rel/stage1.0.0/catalog" "own catalog is reported"
  assert_contains "$(cat "$home/config.yaml")" "$tmp/rel/stage1.0.0/catalog" "own catalog stays configured"

  # A tampered archive must not reach the machine.
  local f
  for f in "$tmp/rel/download/v1.1.0"/bagent_*_*_*.tar.gz; do echo tampered >> "$f"; done
  run_cmd "install tampered" "${run[@]}" --dir "$tmp/none"
  assert_not_eq "0" "$LAST_EXIT" "tampered download exit non-zero"
  assert_contains "$LAST_OUTPUT" "checksum mismatch" "tampered download message"
  assert_eq "no" "$([ -e "$tmp/none" ] && echo yes || echo no)" "tampered download installs nothing"

  run_cmd "install unknown option" "${run[@]}" --nope
  assert_not_eq "0" "$LAST_EXIT" "unknown option exit non-zero"

  run_cmd "uninstall" "${run[@]}" --uninstall
  assert_eq "0" "$LAST_EXIT" "uninstall exit 0"
  assert_eq "no" "$([ -e "$home/.local/bin/bagent" ] && echo yes || echo no)" "uninstall removes the binary"
  assert_eq "yes" "$([ -f "$data/catalog/profiles/mine.yaml" ] && echo yes)" "uninstall keeps the catalog"
  rm -rf "$tmp"
}
