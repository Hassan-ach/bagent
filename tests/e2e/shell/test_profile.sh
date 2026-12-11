#!/usr/bin_env bash
# Phase D: Profile commands

test_profile() {
  local bin="$BAGENT_BIN"
  local cat="$REAL_CATALOG"

  run_cmd "profile list" "$bin" profile list --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "profile list exit 0"
  assert_contains "$LAST_OUTPUT" "go-backend" "profile list has go-backend"
  assert_contains "$LAST_OUTPUT" "rust-backend" "profile list has rust-backend"

  run_cmd "profile list --json" "$bin" profile list --json --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "profile list --json exit 0"

  run_cmd "profile show go-backend" "$bin" profile show go-backend --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "profile show go-backend exit 0"
  assert_contains "$LAST_OUTPUT" "golang-patterns" "profile show go-backend resources"
  assert_contains "$LAST_OUTPUT" "postgres-patterns" "profile show go-backend resources"

  run_cmd "profile show nonexistent" "$bin" profile show nonexistent --catalog "$cat"
  assert_not_eq "0" "$LAST_EXIT" "profile show nonexistent exit non-zero"
  assert_contains "$LAST_OUTPUT" "resource not found" "profile show nonexistent message"

  run_cmd "profile compose" "$bin" profile compose go-backend rust-backend --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "profile compose exit 0"
  assert_contains "$LAST_OUTPUT" "golang-patterns" "profile compose has go-backend resources"
  assert_contains "$LAST_OUTPUT" "rust-patterns" "profile compose has rust-backend resources"

  run_cmd "profile compose --json" "$bin" profile compose go-backend rust-backend --json --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "profile compose --json exit 0"
}