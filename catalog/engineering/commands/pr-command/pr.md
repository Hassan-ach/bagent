Prepare a pull request based on the actual changes in this repository. Focus on: ${1:-summary, motivation, changes, tests, verification, risks, and checklist}.

Follow this process:

1. Inspect the Git diff and commit history (`git log`, `git diff`, `git status`).
2. Inspect the relevant specification and implementation plan documents (specs/, plans/) if present.
3. Inspect test results — run tests if needed, but never claim tests passed unless you actually ran them.
4. Read contribution guidelines (CONTRIBUTING.md, .github/pull_request_template.md) if present.

Generate:

- A clear PR title.
- A concise PR description with these sections:
  - Summary
  - Motivation
  - Changes
  - Tests performed
  - Verification results
  - Risks
  - Breaking changes
  - Checklist

Rules:

- Do not claim tests passed unless they were executed and their results verified.
- Do not invent reviewers. Use the repository's reviewer conventions if present; otherwise leave reviewers unspecified.
- Do not create or publish the PR automatically unless explicitly requested.
