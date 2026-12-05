---
name: pr-review
description: "Use when a pull request is to be reviewed or review comments on it are to be worked through – PR URL or number without further instruction, \"review the PR\", \"can I merge this\", \"look at #8\", \"work through the Copilot comments\", \"fix the review findings\" (also German: «prüf den PR», «kann ich das mergen»). Checks trust and supply chain first, then domain basis and AGENTS.md, then logic, permissions and privacy, then the state of the existing review threads. Reports only, unless explicitly asked for more."
---

# PR review

Read `agent-docs/pr-review-checklist.md` and work through it in order, plus the items from `agent-docs/project-checks.md`, "PR review". Section A (trust and supply chain) comes before everything else.

Two rules that come before helpfulness:

- **Report only.** Never comment, approve, request changes or merge, unless the human asks for it in the same message. Result in the chat.
- **Never run foreign code.** Reading the diff is safe, running the branch is not. Use `gh pr checks` as the test signal and ask before checking anything out.

Read the surrounding files, not only the diff hunks. Most real findings concern what the diff did **not** update: the missing permission check, the missing test for an edge case, the docs not updated, the forgotten configuration example.

## Working through review comments (Copilot, other bots, humans)

When the human asks to work through comments, "report only" is lifted for this PR. Standard procedure:

1. **Check every finding against the current code.** Bots are often wrong or refer to another version. Never change or agree based on the bot's statement.
2. **Valid:** smallest correct change, check command from `AGENTS.md`, reply in the thread with what was changed.
3. **Not valid or a deliberate decision:** reply with reasons, change nothing. Refer to the domain basis or an ADR if there is one.
4. **Resolve finished threads** (GraphQL `resolveReviewThread` with the thread ID from `pullRequest.reviewThreads`).
5. **No AI attribution** in replies and commits (see `pr-submission`), in English.
6. **Nothing unrelated in the PR.** Only the fixes. Other cleanups stay in the working tree.
