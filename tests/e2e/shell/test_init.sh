#!/usr/bin_env bash
# Phase C1: init command - all flag combinations

test_init() {
  local bin="$BAGENT_BIN"
  local cat="$REAL_CATALOG"

  # --- Full init ---
  local dir
  dir=$(setup_test_env "init-full")
  run_cmd "init full" "$bin" init \
    --language go --strategy tdd --harness opencode --yes \
    --catalog "$cat" --dir "$dir"
  assert_eq "0" "$LAST_EXIT" "init full exit 0"
  assert_contains "$LAST_OUTPUT" "Installed" "init full installed"
  assert_contains "$LAST_OUTPUT" "AGENTS.md" "init full mentions AGENTS.md"
  assert_eq "0" "$([ -f "$dir/AGENTS.md" ] && echo 0 || echo 1)" "init full AGENTS.md exists"
  assert_eq "0" "$([ -d "$dir/.agents" ] && echo 0 || echo 1)" "init full .agents exists"

  # --- --no-baseline ---
  dir=$(setup_test_env "init-no-baseline")
  run_cmd "init no-baseline" "$bin" init \
    --no-baseline --language go --yes \
    --catalog "$cat" --dir "$dir"
  assert_eq "0" "$LAST_EXIT" "init no-baseline exit 0"
  assert_contains "$LAST_OUTPUT" "Baseline: 0 resource(s)" "init no-baseline excludes baseline"

  # --- --no-agents-md ---
  dir=$(setup_test_env "init-no-agents-md")
  run_cmd "init no-agents-md" "$bin" init \
    --no-agents-md --language go --strategy tdd --harness opencode --yes \
    --catalog "$cat" --dir "$dir"
  assert_eq "0" "$LAST_EXIT" "init no-agents-md exit 0"
  assert_eq "1" "$([ -f "$dir/AGENTS.md" ] && echo 0 || echo 1)" "init no-agents-md AGENTS.md does NOT exist"

  # --- --no-detect ---
  dir=$(setup_test_env "init-no-detect")
  run_cmd "init no-detect" "$bin" init \
    --no-detect --language go --harness opencode --yes \
    --catalog "$cat" --dir "$dir"
  assert_eq "0" "$LAST_EXIT" "init no-detect exit 0"

  # --- --resource single ---
  dir=$(setup_test_env "init-resource")
  run_cmd "init resource" "$bin" init \
    --resource golang-patterns --harness opencode --yes \
    --catalog "$cat" --dir "$dir"
  assert_eq "0" "$LAST_EXIT" "init resource exit 0"
  assert_contains "$LAST_OUTPUT" "golang-patterns" "init resource installs golang-patterns"

  # --- --exclude ---
  dir=$(setup_test_env "init-exclude")
  run_cmd "init exclude" "$bin" init \
    --exclude security-review --language go --harness opencode --yes \
    --catalog "$cat" --dir "$dir"
  assert_eq "0" "$LAST_EXIT" "init exclude exit 0"
  assert_contains "$LAST_OUTPUT" "Excluded: security-review" "init exclude message"

  # --- --profile ---
  dir=$(setup_test_env "init-profile")
  run_cmd "init profile" "$bin" init \
    --profile go-backend --harness opencode --yes \
    --catalog "$cat" --dir "$dir"
  assert_eq "0" "$LAST_EXIT" "init profile exit 0"
  assert_contains "$LAST_OUTPUT" "golang-patterns" "init profile installs profile resources"

  # --- --full requires --profile ---
  dir=$(setup_test_env "init-full-no-profile")
  run_cmd "init full no profile" "$bin" init \
    --full --harness opencode --yes \
    --catalog "$cat" --dir "$dir"
  assert_not_eq "0" "$LAST_EXIT" "init full no profile exit non-zero"
  assert_contains "$LAST_OUTPUT" "--full requires --profile" "init full requires profile message"

  # --- --no-tui ---
  dir=$(setup_test_env "init-no-tui")
  run_cmd "init no-tui" "$bin" init \
    --no-tui --language go --yes \
    --catalog "$cat" --dir "$dir"
  assert_eq "0" "$LAST_EXIT" "init no-tui exit 0"

  # --- preview only (no --yes) ---
  dir=$(setup_test_env "init-preview")
  run_cmd "init preview" "$bin" init \
    --language go --harness opencode \
    --catalog "$cat" --dir "$dir"
  assert_eq "0" "$LAST_EXIT" "init preview exit 0"
  assert_contains "$LAST_OUTPUT" "Preview only" "init preview message"
  assert_eq "1" "$([ -f "$dir/.agents/config.yaml" ] && echo 0 || echo 1)" "init preview does NOT write config"

  # --- --dir custom ---
  dir=$(setup_test_env "init-custom-dir")
  local custom_target="$dir/custom-subdir"
  mkdir -p "$custom_target"
  run_cmd "init custom dir" "$bin" init \
    --dir "$custom_target" --language go --harness opencode --yes \
    --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "init custom dir exit 0"
  assert_eq "0" "$([ -d "$custom_target/.agents" ] && echo 0 || echo 1)" "init custom dir .agents exists"

  # --- --baseline with malformed YAML ---
  dir=$(setup_test_env "init-bad-baseline")
  echo "resources:" > "$dir/bad-baseline.yaml"
  echo "  - id: golang-patterns" >> "$dir/bad-baseline.yaml"
  run_cmd "init bad baseline" "$bin" init \
    --baseline "$dir/bad-baseline.yaml" --language go --yes \
    --catalog "$cat" --dir "$dir"
  assert_not_eq "0" "$LAST_EXIT" "init bad baseline exit non-zero"

  # --- --interactive in non-TTY ---
  dir=$(setup_test_env "init-interactive")
  run_cmd "init interactive non-tty" "$bin" init \
    --interactive --language go --yes \
    --catalog "$cat" --dir "$dir"
  assert_eq "0" "$LAST_EXIT" "init interactive non-tty exit 0"
}