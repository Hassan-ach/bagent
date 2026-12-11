#!/usr/bin_env bash
# Phase C2: Project lifecycle commands

test_lifecycle() {
  local bin="$BAGENT_BIN"
  local cat="$REAL_CATALOG"

  local proj
  proj=$(setup_test_env "lifecycle-base")

  run_cmd "init for lifecycle" "$bin" init \
    --language go --strategy tdd --harness opencode --yes \
    --catalog "$cat" --dir "$proj"
  assert_eq "0" "$LAST_EXIT" "lifecycle init exit 0"

  # --- list ---
  run_cmd "list" "$bin" list --catalog "$cat" --dir "$proj"
  assert_eq "0" "$LAST_EXIT" "list exit 0"
  assert_contains "$LAST_OUTPUT" "golang-patterns" "list shows golang-patterns"
  assert_contains "$LAST_OUTPUT" "skill" "list shows type column"

  run_cmd "list --json" "$bin" list --json --catalog "$cat" --dir "$proj"
  assert_eq "0" "$LAST_EXIT" "list --json exit 0"
  assert_contains "$LAST_OUTPUT" '"id"' "list --json has id field"
  assert_contains "$LAST_OUTPUT" '"direct"' "list --json has direct field"

  run_cmd "list --type skill" "$bin" list --type skill --catalog "$cat" --dir "$proj"
  assert_eq "0" "$LAST_EXIT" "list --type skill exit 0"

  run_cmd "list --category security" "$bin" list --category security --catalog "$cat" --dir "$proj"
  assert_eq "0" "$LAST_EXIT" "list --category security exit 0"

  run_cmd "list --search go" "$bin" list --search go --catalog "$cat" --dir "$proj"
  assert_eq "0" "$LAST_EXIT" "list --search go exit 0"
  assert_contains "$LAST_OUTPUT" "go" "list --search go finds go resources"

  # --- add existing resource ---
  run_cmd "add existing" "$bin" add golang-testing --yes --catalog "$cat" --dir "$proj"
  assert_eq "0" "$LAST_EXIT" "add existing exit 0"
  assert_contains "$LAST_OUTPUT" "Installed 0 resource(s)" "add existing installs 0"

  # --- add new resource ---
  run_cmd "add new" "$bin" add benchmark --yes --catalog "$cat" --dir "$proj"
  assert_eq "0" "$LAST_EXIT" "add new exit 0"
  assert_contains "$LAST_OUTPUT" "benchmark" "add new adds benchmark"
  assert_contains "$LAST_OUTPUT" "Installed 1 resource(s)" "add new installs 1"

  # --- add nonexistent ---
  run_cmd "add nonexistent" "$bin" add nonexistent-resource --yes --catalog "$cat" --dir "$proj"
  assert_not_eq "0" "$LAST_EXIT" "add nonexistent exit non-zero"
  assert_contains "$LAST_OUTPUT" "resource not found" "add nonexistent message"

  # --- add no IDs (non-TTY) ---
  run_cmd "add no ids" "$bin" add --catalog "$cat" --dir "$proj"
  assert_not_eq "0" "$LAST_EXIT" "add no IDs exit non-zero"
  assert_contains "$LAST_OUTPUT" "requires at least 1 resource ID" "add no IDs message"

  # --- remove resource ---
  run_cmd "remove security-review" "$bin" remove security-review --yes --catalog "$cat" --dir "$proj"
  assert_eq "0" "$LAST_EXIT" "remove exit 0"
  assert_contains "$LAST_OUTPUT" "Removed 1 resource(s)" "remove message"

  # --- remove leaf resource ---
  run_cmd "remove go-build" "$bin" remove go-build --yes --catalog "$cat" --dir "$proj"
  assert_eq "0" "$LAST_EXIT" "remove leaf exit 0"

  # --- remove no IDs (non-TTY) ---
  run_cmd "remove no ids" "$bin" remove --catalog "$cat" --dir "$proj"
  assert_not_eq "0" "$LAST_EXIT" "remove no IDs exit non-zero"
  assert_contains "$LAST_OUTPUT" "requires at least 1 resource ID" "remove no IDs message"

  # --- sync preview ---
  run_cmd "sync preview" "$bin" sync --catalog "$cat" --dir "$proj"
  assert_eq "0" "$LAST_EXIT" "sync preview exit 0"
  assert_contains "$LAST_OUTPUT" "Preview only" "sync preview message"

  # --- sync --yes (should work if no conflicts) ---
  run_cmd "sync yes" "$bin" sync --yes --catalog "$cat" --dir "$proj"
  assert_eq "0" "$LAST_EXIT" "sync --yes exit 0"

  # --- sync --yes with modified AGENTS.md (conflict) ---
  echo "# manually modified" >> "$proj/AGENTS.md"
  run_cmd "sync conflict" "$bin" sync --yes --catalog "$cat" --dir "$proj"
  assert_not_eq "0" "$LAST_EXIT" "sync conflict exit non-zero"
  assert_contains "$LAST_OUTPUT" "managed file modified" "sync conflict message"

  # --- restore AGENTS.md for update tests ---
  head -n -1 "$proj/AGENTS.md" > "$proj/AGENTS.md.tmp" && mv "$proj/AGENTS.md.tmp" "$proj/AGENTS.md"

  # --- update preview ---
  run_cmd "update preview" "$bin" update --catalog "$cat" --dir "$proj"
  assert_eq "0" "$LAST_EXIT" "update preview exit 0"

  # --- update --yes ---
  run_cmd "update yes" "$bin" update --yes --catalog "$cat" --dir "$proj"
  assert_eq "0" "$LAST_EXIT" "update --yes exit 0"
  assert_contains "$LAST_OUTPUT" "Updated 0 resource(s)" "update no changes"

  # --- update nonexistent ---
  run_cmd "update nonexistent" "$bin" update nonexistent --yes --catalog "$cat" --dir "$proj"
  assert_not_eq "0" "$LAST_EXIT" "update nonexistent exit non-zero"
  assert_contains "$LAST_OUTPUT" "is not installed" "update nonexistent message"

  # --- export ---
  local export_dir
  export_dir=$(setup_test_env "lifecycle-export")
  run_cmd "export" "$bin" export "$export_dir/exported" --catalog "$cat" --dir "$proj"
  assert_eq "0" "$LAST_EXIT" "export exit 0"
  assert_eq "0" "$([ -f "$export_dir/exported/bagent.lock.json" ] && echo 0 || echo 1)" "export creates lock.json"
  assert_eq "0" "$([ -f "$export_dir/exported/config.yaml" ] && echo 0 || echo 1)" "export creates config.yaml"
  assert_eq "0" "$([ -f "$export_dir/exported/manifest.json" ] && echo 0 || echo 1)" "export creates manifest.json"
}