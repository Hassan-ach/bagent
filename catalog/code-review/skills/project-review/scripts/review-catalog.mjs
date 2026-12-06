#!/usr/bin/env node
/**
 * review-catalog.mjs — runtime discovery for the project-review workflow.
 *
 * Reads the live OpenCode configuration (global + project) and reports which
 * agents exist, their mode, and whether they are effectively read-only, plus
 * skill IDs that can be loaded by scoped reviewers. Nothing is cached, so the
 * roster cannot drift from the actual configuration.
 *
 * Usage:
 *   node review-catalog.mjs agents [--readonly] [--json] [--match <regex>]
 *   node review-catalog.mjs skills [--json] [--match <regex>] [--limit <n>]
 *
 * Exit codes: 0 success, 1 usage error, 2 discovery failure.
 */

import fs from "node:fs"
import os from "node:os"
import path from "node:path"

const HOME = os.homedir()
const CWD = process.cwd()
const GLOBAL_CONFIG_DIR = path.join(HOME, ".config", "opencode")

/* ------------------------------------------------------------------ args -- */

function parseArgs(argv) {
  const args = {
    command: argv[0],
    readonly: false,
    dispatchable: false,
    json: false,
    match: null,
    limit: 40,
    help: argv[0] === "--help" || argv[0] === "-h" || argv[0] === "help",
  }
  for (let i = 1; i < argv.length; i++) {
    const arg = argv[i]
    switch (arg) {
      case "--readonly":
        args.readonly = true
        break
      case "--dispatchable":
        args.dispatchable = true
        break
      case "--json":
        args.json = true
        break
      case "--match":
        args.match = argv[++i]
        if (!args.match) fail("--match requires a pattern")
        break
      case "--limit":
        args.limit = Number.parseInt(argv[++i], 10)
        if (!Number.isFinite(args.limit) || args.limit <= 0) fail("--limit requires a positive integer")
        break
      case "--help":
      case "-h":
        args.help = true
        break
      default:
        fail(`unknown argument: ${arg}`)
    }
  }
  if (!args.help && args.command !== "agents" && args.command !== "skills") {
    fail("expected command 'agents' or 'skills'")
  }
  return args
}

function fail(message) {
  process.stderr.write(`review-catalog: ${message}\n`)
  process.exit(message.startsWith("expected") || message.startsWith("--") || message.startsWith("unknown") ? 1 : 2)
}

/* ------------------------------------------------------------ file utils -- */

function readIfExists(file) {
  try {
    return fs.readFileSync(file, "utf8")
  } catch {
    return null
  }
}

function walk(dir, depth, out) {
  if (depth < 0) return
  let entries
  try {
    entries = fs.readdirSync(dir, { withFileTypes: true })
  } catch {
    return
  }
  for (const entry of entries) {
    if (entry.name.startsWith(".") || entry.name === "node_modules") continue
    const full = path.join(dir, entry.name)
    if (entry.isDirectory()) walk(full, depth - 1, out)
    else if (entry.isFile()) out.push(full)
  }
}

/** Remove comments and trailing commas, preserving string contents. */
function stripJsonc(text) {
  let withoutComments = ""
  let inString = false
  let inLine = false
  let inBlock = false
  let escaped = false

  for (let i = 0; i < text.length; i++) {
    const char = text[i]
    const next = text[i + 1]

    if (inLine) {
      if (char === "\n") {
        inLine = false
        withoutComments += char
      }
      continue
    }
    if (inBlock) {
      if (char === "*" && next === "/") {
        inBlock = false
        i++
      }
      continue
    }
    if (inString) {
      withoutComments += char
      if (escaped) escaped = false
      else if (char === "\\") escaped = true
      else if (char === '"') inString = false
      continue
    }
    if (char === '"') {
      inString = true
      withoutComments += char
      continue
    }
    if (char === "/" && next === "/") {
      inLine = true
      i++
      continue
    }
    if (char === "/" && next === "*") {
      inBlock = true
      i++
      continue
    }
    withoutComments += char
  }

  let out = ""
  inString = false
  escaped = false
  for (let i = 0; i < withoutComments.length; i++) {
    const char = withoutComments[i]
    if (inString) {
      out += char
      if (escaped) escaped = false
      else if (char === "\\") escaped = true
      else if (char === '"') inString = false
      continue
    }
    if (char === '"') {
      inString = true
      out += char
      continue
    }
    if (char === ",") {
      let j = i + 1
      while (j < withoutComments.length && /\s/.test(withoutComments[j])) j++
      if (withoutComments[j] === "}" || withoutComments[j] === "]") continue
    }
    out += char
  }
  return out
}

function readJsonc(file) {
  const raw = readIfExists(file)
  if (raw === null) return null
  try {
    return JSON.parse(stripJsonc(raw))
  } catch (error) {
    process.stderr.write(`review-catalog: ignoring unparsable config ${file}: ${error.message}\n`)
    return null
  }
}

function unquote(value) {
  if (!value) return ""
  return value.trim().replace(/^["']/, "").replace(/["']$/, "")
}

/* ---------------------------------------------------------- agent sources -- */

function projectConfigFiles() {
  const files = []
  let dir = CWD
  const ancestors = []
  while (true) {
    ancestors.push(dir)
    const parent = path.dirname(dir)
    if (parent === dir) break
    dir = parent
  }
  // farthest ancestor first so nearer configs override
  for (const ancestor of ancestors.reverse()) {
    for (const name of ["opencode.json", "opencode.jsonc"]) {
      files.push(path.join(ancestor, name))
    }
  }
  for (const ancestor of ancestors) {
    for (const name of ["opencode.json", "opencode.jsonc"]) {
      files.push(path.join(ancestor, ".opencode", name))
    }
  }
  return [...new Set(files)]
}

function markdownAgents(dir) {
  const files = []
  walk(dir, 3, files)
  return files.filter((file) => file.endsWith(".md"))
}

function ancestorDirs() {
  const dirs = []
  let dir = CWD
  while (true) {
    dirs.push(dir)
    const parent = path.dirname(dir)
    if (parent === dir) break
    dir = parent
  }
  return dirs
}

function parseFrontmatter(text) {
  if (!text.startsWith("---")) return { data: {}, body: text }
  const end = text.indexOf("\n---", 3)
  if (end === -1) return { data: {}, body: text }
  const front = text.slice(3, end)
  const body = text.slice(end + 4)
  const data = {}
  const permissionPattern = /-\s*action:\s*([^\n]+)\n\s*resource:\s*([^\n]+)\n\s*effect:\s*([^\n]+)/g
  const permissions = []
  for (const match of front.matchAll(permissionPattern)) {
    permissions.push({
      action: unquote(match[1]),
      resource: unquote(match[2]),
      effect: unquote(match[3]),
    })
  }

  // Top-level keys only. Indented continuation lines and block scalars are
  // folded into the previous scalar; nested blocks such as permissions and
  // metadata are skipped.
  const skipBlocks = new Set(["permissions", "metadata", "allowed-tools", "tools"])
  let currentKey = null
  for (const line of front.split("\n")) {
    if (!line.trim()) continue
    const topLevel = line.match(/^([a-zA-Z_][\w-]*):\s*(.*)$/)
    if (topLevel) {
      const [, key, rawValue] = topLevel
      if (skipBlocks.has(key)) {
        currentKey = null
        continue
      }
      currentKey = key
      data[key] = unquote(rawValue.replace(/^[|>][-+]?\s*$/, ""))
      continue
    }
    if (!currentKey || /^\s*-\s/.test(line)) continue
    const continuation = line.trim()
    if (!continuation) continue
    data[currentKey] = `${data[currentKey]} ${continuation}`.trim()
  }
  data.permissions = permissions
  return { data, body }
}

function collectAgents() {
  const agents = new Map()

  const mergeAgent = (id, definition, source) => {
    const existing = agents.get(id) || {
      id,
      mode: "primary",
      model: "",
      description: "",
      hidden: false,
      disabled: false,
      permissions: [],
      sources: [],
    }
    const merged = { ...existing }
    merged.sources = [...existing.sources, source]
    if (definition.mode) merged.mode = definition.mode
    if (definition.model) merged.model = definition.model
    if (definition.description) merged.description = definition.description
    if (definition.hidden !== undefined) merged.hidden = Boolean(definition.hidden)
    if (definition.disabled !== undefined) merged.disabled = Boolean(definition.disabled)
    const rules = Array.isArray(definition.permissions) ? definition.permissions : []
    merged.permissions = [...existing.permissions, ...rules]
    agents.set(id, merged)
  }

  // Built-in agents, lowest precedence. Only the visible ones are relevant;
  // hidden maintenance agents are omitted deliberately.
  const builtins = {
    build: { mode: "primary", description: "Default coding agent. Can edit files." },
    plan: { mode: "primary", description: "Explores and plans without editing normal project files." },
    general: { mode: "subagent", description: "Broad multi-step work; cannot launch subagents." },
    explore: { mode: "subagent", description: "Read-only codebase exploration and search." },
  }
  for (const [id, definition] of Object.entries(builtins)) {
    const permissions =
      id === "plan" || id === "explore"
        ? [{ action: "edit", resource: "*", effect: "deny" }]
        : [{ action: "edit", resource: "*", effect: "allow" }]
    mergeAgent(id, { ...definition, permissions }, "built-in")
  }

  // Global config first (lowest precedence)
  const configFiles = [
    path.join(GLOBAL_CONFIG_DIR, "opencode.json"),
    path.join(GLOBAL_CONFIG_DIR, "opencode.jsonc"),
    ...projectConfigFiles(),
  ]
  for (const file of configFiles) {
    const config = readJsonc(file)
    if (!config) continue
    const globalRules = Array.isArray(config.permissions) ? config.permissions : []
    const entries = config.agents && typeof config.agents === "object" ? config.agents : {}
    for (const [id, definition] of Object.entries(entries)) {
      if (!definition || typeof definition !== "object") continue
      mergeAgent(id, { ...definition, permissions: [...globalRules, ...(definition.permissions || [])] }, file)
    }
  }

  // File-based agents: global then project ancestors farthest-first, so a
  // nearer `.opencode/agents/<id>.md` overrides an ancestor's definition.
  const agentDirs = [
    path.join(GLOBAL_CONFIG_DIR, "agents"),
    ...ancestorDirs()
      .reverse()
      .map((dir) => path.join(dir, ".opencode", "agents")),
  ]
  for (const dir of agentDirs) {
    const files = markdownAgents(dir)
    files.sort()
    for (const file of files) {
      const raw = readIfExists(file)
      if (raw === null) continue
      const { data } = parseFrontmatter(raw)
      const id = path.basename(file, ".md")
      mergeAgent(id, data, file)
    }
  }

  return [...agents.values()]
}

/** Last matching rule wins for a given action against the wildcard resource. */
function editDecision(agent) {
  let decision = "allow (default)"
  for (const rule of agent.permissions) {
    if (!rule || typeof rule !== "object") continue
    const action = String(rule.action || "")
    if (action !== "edit" && action !== "*") continue
    const resource = String(rule.resource || "")
    if (resource !== "*" && resource !== "**") continue
    decision = String(rule.effect || "allow")
  }
  return decision
}

/* ----------------------------------------------------------- skill source -- */

function skillDirs() {
  const dirs = [
    path.join(GLOBAL_CONFIG_DIR, "skills"),
    path.join(HOME, ".claude", "skills"),
    path.join(HOME, ".agents", "skills"),
  ]
  let dir = CWD
  const ancestors = []
  while (true) {
    ancestors.push(dir)
    const parent = path.dirname(dir)
    if (parent === dir) break
    dir = parent
  }
  for (const ancestor of ancestors.reverse()) {
    dirs.push(path.join(ancestor, ".opencode", "skills"))
    dirs.push(path.join(ancestor, ".claude", "skills"))
    dirs.push(path.join(ancestor, ".agents", "skills"))
  }
  return [...new Set(dirs)]
}

function collectSkills() {
  const skills = new Map()
  for (const dir of skillDirs()) {
    let entries
    try {
      entries = fs.readdirSync(dir, { withFileTypes: true })
    } catch {
      continue
    }
    for (const entry of entries) {
      if (entry.name.startsWith(".") || entry.name === "node_modules") continue
      let file = null
      let id = null
      if (entry.isDirectory()) {
        file = path.join(dir, entry.name, "SKILL.md")
        id = entry.name
        if (!readIfExists(file)) continue
      } else if (entry.isFile() && entry.name.endsWith(".md")) {
        file = path.join(dir, entry.name)
        id = entry.name.replace(/\.md$/, "")
      } else {
        continue
      }
      const raw = readIfExists(file)
      if (raw === null) continue
      const { data } = parseFrontmatter(raw)
      skills.set(id, {
        id,
        name: data.name || id,
        description: (data.description || "").replace(/\s+/g, " ").trim(),
        path: file,
      })
    }
  }
  return [...skills.values()]
}

/* ---------------------------------------------------------------- output -- */

let matcher = null
function matches(...values) {
  if (!matcher) return true
  return values.some((value) => matcher.test(value))
}

function printHelp() {
  process.stdout.write(
    [
      "review-catalog — inspect read-only agents and skills for project review",
      "",
      "  node review-catalog.mjs agents [--readonly] [--dispatchable] [--json] [--match <regex>]",
      "  node review-catalog.mjs skills [--json] [--match <regex>] [--limit <n>]",
      "",
      "agents  lists agent id, mode, effective edit permission, and description",
      "skills  lists skill id, name, and description (filtered by --match)",
      "",
    ].join("\n"),
  )
}

function truncate(value, max) {
  if (value.length <= max) return value
  return `${value.slice(0, max - 1)}…`
}

const args = parseArgs(process.argv.slice(2))
if (args.help) {
  printHelp()
  process.exit(0)
}

if (args.match) {
  try {
    matcher = new RegExp(args.match, "i")
  } catch (error) {
    fail(`invalid --match regex: ${error.message}`)
  }
}

if (args.command === "agents") {
  const rows = collectAgents()
    .filter((agent) => !agent.hidden && !agent.disabled)
    .map((agent) => {
      const edit = editDecision(agent)
      return {
        id: agent.id,
        mode: agent.mode,
        edit,
        readonly: edit === "deny",
        dispatchable: agent.mode === "subagent" || agent.mode === "all",
        model: agent.model || "",
        description: agent.description,
        sources: agent.sources,
      }
    })
    .filter((row) => !args.readonly || row.readonly)
    .filter((row) => !args.dispatchable || row.dispatchable)
    .filter((row) => matches(row.id, row.description))
    .sort((a, b) => Number(b.readonly) - Number(a.readonly) || a.id.localeCompare(b.id))

  if (args.json) {
    process.stdout.write(`${JSON.stringify(rows, null, 2)}\n`)
  } else {
    process.stdout.write("id\tmode\tedit\treadonly\tdispatchable\tdescription\n")
    for (const row of rows) {
      process.stdout.write(
        `${row.id}\t${row.mode}\t${row.edit}\t${row.readonly ? "yes" : "no"}\t${row.dispatchable ? "yes" : "no"}\t${truncate(
          row.description.replace(/\s+/g, " "),
          92,
        )}\n`,
      )
    }
    process.stdout.write(`\n${rows.length} agent(s)\n`)
  }
  process.exit(0)
}

if (args.command === "skills") {
  const rows = collectSkills()
    .filter((skill) => matches(skill.id, skill.name, skill.description))
    .sort((a, b) => a.id.localeCompare(b.id))
    .slice(0, args.limit)

  if (args.json) {
    process.stdout.write(`${JSON.stringify(rows, null, 2)}\n`)
  } else {
    process.stdout.write("id\tname\tdescription\n")
    for (const row of rows) {
      process.stdout.write(`${row.id}\t${row.name}\t${truncate(row.description, 140)}\n`)
    }
    process.stdout.write(`\n${rows.length} skill(s) shown (limit ${args.limit})\n`)
  }
  process.exit(0)
}
