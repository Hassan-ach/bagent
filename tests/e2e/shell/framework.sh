#!/usr/bin/env bash
# ============================================================================
# bagent E2E Test Framework (shell)
# Sets up mock env, runs command combinations, asserts expected behavior.
# Source this file in each test module.
# ============================================================================

set -uo pipefail

BAGENT_BIN="${BAGENT_BIN:-./bin/bagent}"
BGT_BIN="${BGT_BIN:-./bin/bgt}"
REAL_CATALOG="${REAL_CATALOG:-./catalog}"
PROJECT_ROOT="${PROJECT_ROOT:-$(pwd)}"

TEST_ROOT="${TEST_ROOT:-/tmp/opencode/bagent-test/e2e-run}"
# Keep the default catalog out of the real home folder.
export XDG_DATA_HOME="$TEST_ROOT/data"

FAIL_COUNT=0
PASS_COUNT=0
TOTAL_COUNT=0

RED='\033[0;31m'
GREEN='\033[0;32m'
NC='\033[0m'

log() { echo -e "$@"; }

assert_eq() {
  local expected="$1" actual="$2" name="$3"
  TOTAL_COUNT=$((TOTAL_COUNT + 1))
  if [ "$expected" = "$actual" ]; then
    PASS_COUNT=$((PASS_COUNT + 1))
    echo -e "  ${GREEN}PASS${NC}: $name"
  else
    FAIL_COUNT=$((FAIL_COUNT + 1))
    echo -e "  ${RED}FAIL${NC}: $name"
    echo -e "    expected: $expected"
    echo -e "    actual:   $actual"
  fi
}

assert_not_eq() {
  local expected="$1" actual="$2" name="$3"
  TOTAL_COUNT=$((TOTAL_COUNT + 1))
  if [ "$expected" != "$actual" ]; then
    PASS_COUNT=$((PASS_COUNT + 1))
    echo -e "  ${GREEN}PASS${NC}: $name (exit=$actual)"
  else
    FAIL_COUNT=$((FAIL_COUNT + 1))
    echo -e "  ${RED}FAIL${NC}: $name"
    echo -e "    expected exit != $expected, actual exit: $actual"
  fi
}

assert_contains() {
  local haystack="$1" needle="$2" name="$3"
  TOTAL_COUNT=$((TOTAL_COUNT + 1))
  if [[ "$haystack" == *"$needle"* ]]; then
    PASS_COUNT=$((PASS_COUNT + 1))
    echo -e "  ${GREEN}PASS${NC}: $name"
  else
    FAIL_COUNT=$((FAIL_COUNT + 1))
    echo -e "  ${RED}FAIL${NC}: $name"
    echo -e "    output does not contain: $needle"
  fi
}

assert_not_contains() {
  local haystack="$1" needle="$2" name="$3"
  TOTAL_COUNT=$((TOTAL_COUNT + 1))
  if [[ "$haystack" == *"$needle"* ]]; then
    FAIL_COUNT=$((FAIL_COUNT + 1))
    echo -e "  ${RED}FAIL${NC}: $name"
    echo -e "    output should NOT contain: $needle"
  else
    PASS_COUNT=$((PASS_COUNT + 1))
    echo -e "  ${GREEN}PASS${NC}: $name"
  fi
}

run_cmd() {
  local desc="$1"; shift
  set +e
  LAST_OUTPUT=$("$@" 2>&1)
  LAST_EXIT=$?
  set -e
  echo "    $ $desc"
}

setup_test_env() {
  local test_name="$1"
  local env_dir="$TEST_ROOT/$test_name"
  rm -rf "$env_dir"
  mkdir -p "$env_dir"
  echo "$env_dir"
}

create_fake_catalog() {
  local cat_dir="$1"
  rm -rf "$cat_dir"
  mkdir -p "$cat_dir"

  mkdir -p "$cat_dir/engineering/skills/hello-skill"
  cat > "$cat_dir/engineering/skills/hello-skill/manifest.yaml" <<EOF
id: hello-skill
name: Hello Skill
version: 0.1.0
category: engineering
type: skill
description: A fake hello skill
tags:
  - engineering
  - skill
EOF
  cat > "$cat_dir/engineering/skills/hello-skill/SKILL.md" <<'EOF'
# Hello Skill

A fake hello skill for testing.
EOF

  mkdir -p "$cat_dir/engineering/skills/goodbye-skill"
  cat > "$cat_dir/engineering/skills/goodbye-skill/manifest.yaml" <<EOF
id: goodbye-skill
name: Goodbye Skill
version: 0.1.0
category: engineering
type: skill
description: A fake goodbye skill
tags:
  - engineering
  - skill
EOF
  cat > "$cat_dir/engineering/skills/goodbye-skill/SKILL.md" <<'EOF'
# Goodbye Skill

A fake goodbye skill for testing.
EOF

  mkdir -p "$cat_dir/engineering/agents/planner-agent"
  cat > "$cat_dir/engineering/agents/planner-agent/manifest.yaml" <<EOF
id: planner-agent
name: Planner Agent
version: 0.2.0
category: engineering
type: agent
description: A fake planner agent
tags:
  - engineering
  - agent
EOF
  cat > "$cat_dir/engineering/agents/planner-agent/AGENT.md" <<'EOF'
# Planner Agent

A fake planner agent for testing.
EOF

  mkdir -p "$cat_dir/engineering/commands/hello-cmd"
  cat > "$cat_dir/engineering/commands/hello-cmd/manifest.yaml" <<EOF
id: hello-cmd
name: Hello Command
version: 0.1.0
category: engineering
type: command
description: A fake hello command
tags:
  - engineering
  - command
EOF
  cat > "$cat_dir/engineering/commands/hello-cmd/COMMAND.md" <<'EOF'
# Hello Command

A fake hello command for testing.
EOF

  mkdir -p "$cat_dir/security/skills/sec-scan"
  cat > "$cat_dir/security/skills/sec-scan/manifest.yaml" <<EOF
id: sec-scan
name: Security Scan
version: 0.1.0
category: security
type: skill
description: Fake security scan skill
tags:
  - security
  - skill
EOF
  cat > "$cat_dir/security/skills/sec-scan/SKILL.md" <<'EOF'
# Security Scan

Fake security scan skill.
EOF

  cat > "$cat_dir/baseline.yaml" <<EOF
description: "Test baseline"
resources:
  - hello-skill
  - goodbye-skill
  - planner-agent
EOF

  cat > "$cat_dir/facets.yaml" <<EOF
languages:
  go:
    - golang-patterns
strategies:
  tdd:
    - tdd-workflow
EOF

  mkdir -p "$cat_dir/profiles"
  cat > "$cat_dir/profiles/go-backend.yaml" <<EOF
id: go-backend
name: Go Backend
description: Fake go backend profile
resources:
  - hello-skill
  - goodbye-skill
  - planner-agent
full_resources:
  - sec-scan
EOF

  echo "$cat_dir"
}

echo "Framework loaded. BAGENT_BIN=$BAGENT_BIN"