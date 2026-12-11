#!/usr/bin_env bash
# Phase E: Import / Export / Fetch / Seed
# Uses a TEMP fake catalog so import/seed never touch ./catalog.

test_import_export() {
  local bin="$BAGENT_BIN"
  local cat="$REAL_CATALOG"

  # --- Create a temp fake catalog (so import/seed never write to ./catalog) ---
  local fake_cat
  fake_cat=$(setup_test_env "fake-catalog")
  mkdir -p "$fake_cat/engineering/skills/placeholder"
  cat > "$fake_cat/engineering/skills/placeholder/manifest.yaml" <<EOF
id: placeholder
name: Placeholder
version: 0.1.0
category: engineering
type: skill
description: Placeholder skill
EOF
  cat > "$fake_cat/engineering/skills/placeholder/SKILL.md" <<'EOF'
# Placeholder

Placeholder skill.
EOF
  cat > "$fake_cat/baseline.yaml" <<EOF
description: "Test baseline"
resources:
  - placeholder
EOF
  cat > "$fake_cat/facets.yaml" <<EOF
languages: {}
strategies: {}
EOF
  mkdir -p "$fake_cat/profiles"

  local proj
  proj=$(setup_test_env "import-export-base")

  # --- Record ./catalog manifest count before any mutating ops ---
  local cat_manifests_before
  cat_manifests_before=$(find "$cat" -name "manifest.yaml" 2>/dev/null | wc -l)

  # --- init (reads from real catalog, writes to project dir only) ---
  run_cmd "init for import" "$bin" init \
    --language go --harness opencode --yes \
    --catalog "$cat" --dir "$proj"
  assert_eq "0" "$LAST_EXIT" "import-export init exit 0"

  # --- import valid file (writes to fake catalog, not ./catalog) ---
  local tmpfile
  tmpfile=$(setup_test_env "import-tmp")/test-resource-unique.md
  echo "# Test Resource Unique" > "$tmpfile"
  run_cmd "import valid" "$bin" import "$tmpfile" \
    --type skill --category engineering --catalog "$fake_cat"
  assert_eq "0" "$LAST_EXIT" "import valid exit 0"
  assert_contains "$LAST_OUTPUT" "test-resource-unique" "import valid names the resource"

  # --- import invalid type ---
  run_cmd "import invalid type" "$bin" import "$tmpfile" \
    --type invalid --catalog "$fake_cat"
  assert_not_eq "0" "$LAST_EXIT" "import invalid type exit non-zero"
  assert_contains "$LAST_OUTPUT" "unsupported import type" "import invalid type message"

  # --- import --yes (not supported) ---
  run_cmd "import --yes" "$bin" import "$tmpfile" \
    --type skill --category engineering --yes --catalog "$fake_cat"
  assert_not_eq "0" "$LAST_EXIT" "import --yes exit non-zero"
  assert_contains "$LAST_OUTPUT" "unknown flag" "import --yes unknown flag"

  # --- import nonexistent path ---
  run_cmd "import nonexistent" "$bin" import /nonexistent/path.md --catalog "$fake_cat"
  assert_not_eq "0" "$LAST_EXIT" "import nonexistent exit non-zero"

  # --- fetch nonexistent URL (network error expected) ---
  run_cmd "fetch nonexistent" "$bin" fetch https://github.com/nonexistent/repo --catalog "$fake_cat"
  assert_not_eq "0" "$LAST_EXIT" "fetch nonexistent exit non-zero"

  # --- seed no sources ---
  run_cmd "seed no sources" "$bin" seed --catalog "$fake_cat"
  assert_not_eq "0" "$LAST_EXIT" "seed no sources exit non-zero"
  assert_contains "$LAST_OUTPUT" "at least one source is required" "seed no sources message"

  # --- seed --yes no sources ---
  run_cmd "seed --yes no sources" "$bin" seed --yes --catalog "$fake_cat"
  assert_not_eq "0" "$LAST_EXIT" "seed --yes no sources exit non-zero"

  # --- seed with source (writes to fake catalog) ---
  local seed_src
  seed_src=$(setup_test_env "seed-source")
  mkdir -p "$seed_src/skills/test-seed-skill"
  cat > "$seed_src/skills/test-seed-skill/manifest.yaml" <<EOF
id: test-seed-skill
name: Test Seed Skill
version: 0.1.0
category: engineering
type: skill
description: A seed test skill
EOF
  cat > "$seed_src/skills/test-seed-skill/SKILL.md" <<'EOF'
# Test Seed Skill

A seed test skill.
EOF

  run_cmd "seed with source" "$bin" seed \
    --source test-seed-skill="$seed_src" --yes --catalog "$fake_cat"
  assert_eq "0" "$LAST_EXIT" "seed with source exit 0"
  assert_contains "$LAST_OUTPUT" "Imported" "seed imported message"

  # --- Verify ./catalog was NOT modified by import/seed ---
  local cat_manifests_after
  cat_manifests_after=$(find "$cat" -name "manifest.yaml" 2>/dev/null | wc -l)
  assert_eq "$cat_manifests_before" "$cat_manifests_after" "./catalog manifest count unchanged"
}