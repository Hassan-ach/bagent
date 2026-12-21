# gh-stack, non-interactively

The stack lives on a trunk branch (the repo default, usually `main`). Bottom = closest to trunk; top = furthest.

## Hard rules for agents

- Always pass branch names to `init`, `add`, `checkout` - without them they prompt.
- Always pass `--auto` to `submit` - without it it prompts for each PR title.
- Always pass `--json` to `view` - without it it opens a TUI.
- One remote is best. With several, set `git config remote.pushDefault origin` or pass `--remote`.
- Never run a command that can prompt: there is no terminal to answer it.

One-time setup that avoids prompts:

```bash
git config rerere.enabled true
git config remote.pushDefault origin   # only when several remotes exist
```

## Common commands

| Goal | Command |
|---|---|
| Create the stack with its first branch | `gh stack init <branch>` |
| Create the stack in one go | `gh stack init <b1> <b2> <b3>` |
| Adopt existing branches | `gh stack init <existing-b1> <existing-b2>` |
| Add the next layer | `gh stack add <branch>` |
| Add + stage + commit | `gh stack add -Am "message" <branch>` |
| Push layers | `gh stack push` |
| Push + create/update PRs (drafts) | `gh stack submit --auto` |
| Push + create/update PRs (ready) | `gh stack submit --auto --open` |
| Fetch, rebase, push, sync PR state | `gh stack sync` |
| Sync and prune merged branches | `gh stack sync --prune` |
| Rebase the whole stack | `gh stack rebase` |
| Rebase only above the current branch | `gh stack rebase --upstack` |
| Continue / abort after a conflict | `gh stack rebase --continue` / `--abort` |
| Inspect as JSON | `gh stack view --json` |
| Move within the stack | `gh stack up [n]` / `down [n]` / `top` / `bottom` / `trunk` |
| Check out a stack or PR | `gh stack checkout <stack-number or pr-number>` |
| Tear down to restructure | `gh stack unstack` |
| Merge the stack | `gh stack merge --yes [--squash|--rebase|--merge]` |

## Exit codes

| Code | Meaning | Action |
|---|---|---|
| 0 | Success | Continue |
| 2 | Not in a stack | `gh stack init` |
| 3 | Rebase conflict | Resolve, `git add`, `gh stack rebase --continue` |
| 4 | GitHub API failure | Check `gh auth status`, retry |
| 5 | Invalid arguments | Fix the invocation |
| 6 | Branch shared by several stacks | Check out a non-shared branch |
| 7 | Rebase already in progress | `gh stack rebase --continue` or `--abort` |
| 8 | Stack locked | Retry after the other process finishes |
| 9 | Stacked PRs unavailable | Enable stacked PRs on the repository |

## After a squash merge

`gh stack sync` detects it and replays the remaining layers with `git rebase --onto`. If it hits a conflict it restores every branch and exits 3; resolve as above.

## Inspecting the stack JSON

```bash
gh stack view --json | jq -r '.branches[] | "\(.pr.number // "-")\t\(.name)\t\(.pr.state // "none")"'
```

Fields per branch: `name`, `head`, `base`, `isCurrent`, `isMerged`, `isQueued`, `needsRebase`, `pr { number, url, state }`.
