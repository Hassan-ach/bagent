Create or update documentation based on the actual implementation${1:+ for: $1}.

Follow this process:

1. Inspect existing documentation (README, docs/, API references, usage guides).
2. Inspect the actual implementation and tests.
3. Identify outdated information and missing documentation.
4. Update the relevant README sections, API references, usage guides, architecture documents, setup instructions, and examples.

Rules:

- Do not document behavior that is not implemented. Verify against the code.
- Avoid redundant documentation; do not rewrite unrelated documentation.
- Verify that every command and example is consistent with the project.
- Update only what is necessary.
