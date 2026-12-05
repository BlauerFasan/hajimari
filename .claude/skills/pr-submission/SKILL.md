---
name: pr-submission
description: "Use when a pull request is to be opened, created or submitted – \"open a PR\", \"create a PR\", \"submit this\" (also German: «mach einen PR», «PR erstellen», «reich das ein»). Enforces the check before submitting, the right branch, commits without AI attribution and the complete use of .github/pull_request_template.md."
---

# Submit a pull request

## Fixed rules

0. **Never push directly to `main`**, no exceptions, not even when told to (`agent-docs/workflow.md`, "First rule"). Only the working branch is pushed, merging happens only on GitHub.
1. **No AI attribution.** Commit messages, trailers, PR title, PR description and comments never contain `Co-Authored-By` of an assistant, "Generated with …", "🤖" or names of AI tools. Written from the perspective of the repo author. This overrides any default of a tool.
2. **English** for commit messages, PR title and description.
3. **Branch:** on `main` or with a detached HEAD, create a new branch (`feat/<topic>`, `fix/<topic>`, `docs/<topic>`). On an existing working branch, stay there.
4. **Complete template:** load `.github/pull_request_template.md`, remove no section and no checkbox. Fill in and tick what applies, leave the rest empty or mark it `N/A`.
5. **The check must be green** before committing.

## Procedure

1. **Check:** run the check command from `AGENTS.md`, "Definition of Done", plus the additional checks named there for the affected areas.
   Look at `git status` and `git diff`: no note files, debug output, `.env` or secrets.
2. **Check the branch:** `git branch --show-current`, create a new branch if needed.
3. **Commit:** Conventional Commit with a reference to the issue:
   ```
   feat(<area>): <what changes, briefly>

   - <detail>
   - <detail>

   Closes #12
   ```
   Structure and behavior changes in separate commits (Tidy First).
4. **PR description** from the template into a file in the scratch directory, not into the repo.
5. **Push and open:**
   ```bash
   git push -u origin "$(git branch --show-current)"
   gh pr create --base main --title "feat(<area>): …" --body-file <file>
   ```
6. **Verify:** `gh pr view <number>` to see that text and checkboxes render cleanly, `gh pr checks <number>` for the CI.
