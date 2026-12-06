# Git Workflow Mode

Git is the safety net for this workflow. Use it for frequent, meaningful checkpoints so changes can be inspected and recovered.

## Beginning of a task

1. Run `git status`.
2. Identify the current branch and recent commits (`git log --oneline -10`).
3. Identify uncommitted changes and existing work that must be preserved.
4. Create a feature branch if appropriate. Never assume the working tree is clean.

## Commit strategy

Use atomic, meaningful commits at passing checkpoints (not after every trivial edit):

1. Test checkpoint → `test(scope): ...`
2. Implementation checkpoint → `feat(scope): ...` / `fix(scope): ...`
3. Refactoring checkpoint → `refactor(scope): ...`
4. Documentation checkpoint → `docs(scope): ...`

## Before each commit

1. Inspect `git status` and the staged diff.
2. Confirm changes belong to the intended task.
3. Check for accidental secrets.
4. Ensure the message is accurate.

## Commit rules

- Never claim a commit succeeded without checking the result.
- Never commit credentials, tokens, or private keys.

## Strict Git safety rules (require explicit approval)

Never do any of the following without explicit user approval:

`git reset --hard` · `git clean -fd`/`-f` · `git push --force`/`--force-with-lease` · destructive branch deletion · rewriting existing commits · `git commit --amend` · removing user-authored commits · reverting unrelated user changes · destructive stash operations · destructive operations on another worktree.

Also never: discard uncommitted changes, overwrite user files without understanding them, push to a remote, or merge a PR automatically.

## Recovery

When an implementation fails: inspect the diff, identify the last valid checkpoint, and prefer targeted corrections. Preserve unrelated work. Never auto-reset to a previous commit — Git supports recovery; it does not replace debugging.

## Completion criteria

- Working tree state understood before any operation.
- Checkpoints committed with accurate Conventional Commit messages.
- No destructive operation performed without explicit approval.
