#!/usr/bin_env bash
# Phase B: Catalog Queries

test_catalog() {
  local bin="$BAGENT_BIN"
  local cat="$REAL_CATALOG"

  run_cmd "browse all" "$bin" browse --no-tui --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "browse all exit 0"
  assert_contains "$LAST_OUTPUT" "engineering:" "browse all has categories"
  assert_contains "$LAST_OUTPUT" "golang-patterns (skill)" "browse all has skill type"
  assert_contains "$LAST_OUTPUT" "architect (agent)" "browse all has agent type"

  run_cmd "browse json" "$bin" browse --json --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "browse --json exit 0"
  assert_contains "$LAST_OUTPUT" '"id"' "browse --json has id field"
  assert_contains "$LAST_OUTPUT" '"type"' "browse --json has type field"
  assert_contains "$LAST_OUTPUT" '"version"' "browse --json has version field"

  run_cmd "browse category security" "$bin" browse --category security --no-tui --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "browse category security exit 0"
  assert_contains "$LAST_OUTPUT" "security:" "browse category security header"
  assert_contains "$LAST_OUTPUT" "security-reviewer" "browse category security has agent"

  run_cmd "browse type skill" "$bin" browse --type skill --no-tui --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "browse type skill exit 0"
  assert_contains "$LAST_OUTPUT" "(skill)" "browse type skill output"
  assert_not_contains "$LAST_OUTPUT" "(agent)" "browse type skill excludes agent"

  run_cmd "browse category+type" "$bin" browse --category security --type skill --no-tui --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "browse category+type exit 0"
  assert_contains "$LAST_OUTPUT" "security:" "browse category+type header"

  run_cmd "browse search go" "$bin" browse --search go --no-tui --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "browse search go exit 0"
  assert_contains "$LAST_OUTPUT" "golang-patterns" "browse search go finds golang-patterns"

  run_cmd "browse search=go" "$bin" browse --search=go --no-tui --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "browse search=go exit 0"

  run_cmd "browse nonexistent cat" "$bin" browse --category nonexistent --no-tui --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "browse nonexistent cat exit 0"
  assert_contains "$LAST_OUTPUT" "No resources match" "browse nonexistent cat message"

  run_cmd "search no query" "$bin" search --catalog "$cat"
  assert_not_eq "0" "$LAST_EXIT" "search no query exit non-zero"
  assert_contains "$LAST_OUTPUT" "needs a query or filters" "search no query message"

  run_cmd "search --json no query" "$bin" search --json --catalog "$cat"
  assert_not_eq "0" "$LAST_EXIT" "search --json no query exit non-zero"
  assert_contains "$LAST_OUTPUT" "needs a query or filters" "search --json no query message"

  run_cmd "search go" "$bin" search go --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "search go exit 0"
  assert_contains "$LAST_OUTPUT" "golang-patterns" "search go finds golang-patterns"

  run_cmd "search --type skill" "$bin" search --type skill --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "search --type skill exit 0"
  assert_contains "$LAST_OUTPUT" "skill" "search --type skill output"

  run_cmd "search --category security" "$bin" search --category security --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "search --category security exit 0"
  assert_contains "$LAST_OUTPUT" "security" "search --category security output"

  run_cmd "search --tag go" "$bin" search --tag go --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "search --tag go exit 0"
  assert_contains "$LAST_OUTPUT" "golang-patterns" "search --tag go finds golang-patterns"

  run_cmd "search tag+type" "$bin" search --tag security --type skill --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "search tag+type exit 0"

  run_cmd "search nonexistent tag" "$bin" search --tag nonexistent --catalog "$cat"
  assert_eq "0" "$LAST_EXIT" "search nonexistent tag exit 0"
  assert_contains "$LAST_OUTPUT" "No resources match" "search nonexistent tag message"
}