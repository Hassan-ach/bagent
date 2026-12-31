#!/usr/bin/env bash
# ============================================================================
# bagent E2E Test Runner (shell)
# Runs every command, flag, and field path combination against the project's
# catalog and fake projects. Locks in working behavior for regression detection.
# ============================================================================

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/../.." && pwd)"

source "$SCRIPT_DIR/framework.sh"

source "$SCRIPT_DIR/test_global.sh"
source "$SCRIPT_DIR/test_catalog.sh"
source "$SCRIPT_DIR/test_init.sh"
source "$SCRIPT_DIR/test_lifecycle.sh"
source "$SCRIPT_DIR/test_profile.sh"
source "$SCRIPT_DIR/test_import_export.sh"
source "$SCRIPT_DIR/test_install.sh"

FAIL_COUNT=0
PASS_COUNT=0
TOTAL_COUNT=0

echo "============================================================================"
echo " bagent E2E Test Suite (shell)"
echo " BAGENT_BIN: $BAGENT_BIN"
echo " REAL_CATALOG: $REAL_CATALOG"
echo "============================================================================"

run_test_module() {
  local name="$1"
  echo "----------------------------------------"
  echo " MODULE: $name"
  echo "----------------------------------------"
  "$name"
}

run_test_module test_global
run_test_module test_catalog
run_test_module test_init
run_test_module test_lifecycle
run_test_module test_profile
run_test_module test_import_export
run_test_module test_install

echo "============================================================================"
echo " RESULTS: $PASS_COUNT passed / $FAIL_COUNT failed / $TOTAL_COUNT total"
echo "============================================================================"

if [ "$FAIL_COUNT" -gt 0 ]; then
  exit 1
fi
exit 0