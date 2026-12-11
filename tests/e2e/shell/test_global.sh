#!/usr/bin_env bash
# Phase A: Global/Utility Commands

test_global() {
  local bin="$BAGENT_BIN"

  run_cmd "bagent -v" "$bin" -v
  assert_eq "0" "$LAST_EXIT" "version -v exit 0"
  assert_contains "$LAST_OUTPUT" "bagent version" "version -v output"

  run_cmd "bagent --version" "$bin" --version
  assert_eq "0" "$LAST_EXIT" "version --version exit 0"
  assert_contains "$LAST_OUTPUT" "bagent version" "version --version output"

  run_cmd "completion bash" "$bin" completion bash
  assert_eq "0" "$LAST_EXIT" "completion bash exit 0"
  assert_contains "$LAST_OUTPUT" "__start_bagent" "completion bash content"

  run_cmd "completion zsh" "$bin" completion zsh
  assert_eq "0" "$LAST_EXIT" "completion zsh exit 0"
  assert_contains "$LAST_OUTPUT" "_bagent" "completion zsh content"

  run_cmd "completion fish" "$bin" completion fish
  assert_eq "0" "$LAST_EXIT" "completion fish exit 0"
  assert_contains "$LAST_OUTPUT" "__bagent_perform_completion" "completion fish content"

  run_cmd "completion powershell" "$bin" completion powershell
  assert_eq "0" "$LAST_EXIT" "completion powershell exit 0"
  assert_contains "$LAST_OUTPUT" "Register-ArgumentCompleter" "completion powershell content"

  run_cmd "config show (no config)" "$bin" config show
  assert_contains "$LAST_OUTPUT" "config:" "config show output"

  run_cmd "config show --json" "$bin" config show --json
  assert_eq "0" "$LAST_EXIT" "config show --json exit 0"
  assert_contains "$LAST_OUTPUT" '"agents_only"' "config show --json JSON"
  assert_contains "$LAST_OUTPUT" '"catalog"' "config show --json JSON catalog"

  run_cmd "doctor no project" "$bin" doctor
  assert_not_eq "0" "$LAST_EXIT" "doctor no project exit non-zero"
  assert_contains "$LAST_OUTPUT" "not a bagent workspace" "doctor no project message"

  run_cmd "validate catalog" "$bin" validate
  assert_eq "0" "$LAST_EXIT" "validate catalog exit 0"
  assert_contains "$LAST_OUTPUT" "resource(s) validated" "validate catalog message"

  run_cmd "validate --json" "$bin" validate --json
  assert_eq "0" "$LAST_EXIT" "validate --json exit 0"

  run_cmd "validate nonexistent" "$bin" validate /nonexistent/path
  assert_not_eq "0" "$LAST_EXIT" "validate nonexistent exit non-zero"

  run_cmd "validate wrong depth" "$bin" validate "$REAL_CATALOG/languages/go"
  assert_not_eq "0" "$LAST_EXIT" "validate wrong depth exit non-zero"
}