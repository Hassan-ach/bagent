# PR body template

Rewrite the auto-generated title and body after `gh stack submit`. A reviewer should understand, correct or reject the PR from this text alone.

Title: `<type>(<scope>): <imperative summary>` (conventional, specific, no PR number)

## What
- <The change, in one to three bullets a reviewer can hold in their head.>

## Why
<The problem it solves, the report item or issue it closes, and what would happen without it.>

## Verification
- `<exact command>` → <result, e.g. "clippy clean, 214 tests pass">
- `<exact command>` → <result>
- <Any RED proof: "the new test fails with the fix reverted".>

## Size note (only if >200 changed lines)
<Changed lines and why the PR is cohesive or why it could not be split.>

## Risks
<Residual risks, behavior changes, protocol compatibility, follow-ups. Write "None known" only when true.>
