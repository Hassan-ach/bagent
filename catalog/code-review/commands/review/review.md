Perform an independent, read-only review of the current changes. Focus on: ${1:-correctness, security, and test coverage}.

Process:

1. Read the specification and implementation plan (specs/, plans/) if present.
2. Inspect the Git diff and related code.
3. Inspect the tests.
4. Check for requirement violations, security issues, regression risks, missing tests, and unnecessary complexity.

Rules:

- This is read-only: do NOT modify files during the review.
- Report findings by severity: Critical / High / Medium / Low.
- For each finding: file and location, description, why it matters, suggested correction.
- Distinguish actual defects from optional improvements.
