Prepare a commit message based on the staged changes.

1. Inspect the staged diff (`git diff --staged`).
2. Identify the change type (feat, fix, test, refactor, docs, chore, ...) and scope.
3. Understand the motivation.
4. Generate a concise Conventional Commit message:

   <type>(<scope>): <summary>

   - Summary: imperative, <= 72 chars, no vague wording.
   - Body (optional): why and what, when the summary is not enough.

Rules:

- Do not commit automatically unless explicitly requested. Output the message for review.
- Ensure the message is accurate to the staged changes.
