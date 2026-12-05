# agent-docs

Knowledge for AI tools and humans, so nobody has to search 20 files. Skills are only triggers and point here. The knowledge is written once, here.

These files are maintained in this repo (ADR 0004). Project-specific rules belong in `project-checks.md` and `AGENTS.md`.

| Document | When to read | Key message |
| --- | --- | --- |
| [workflow.md](workflow.md) | Before any work | Never push to `main`, commit only when asked, no AI attribution, never bend tests, the "go" loop |
| [planning-ground-rules.md](planning-ground-rules.md) | Before any plan | Back facts, leave decisions to the human, start from the current state |
| [impact-analysis-checklist.md](impact-analysis-checklist.md) | In every plan | Questions on data, permissions, privacy, operations, risk |
| [plan-review-checklist.md](plan-review-checklist.md) | Before a plan counts as done | Self-review of the plan |
| [plans-and-adrs.md](plans-and-adrs.md) | When planning, on "go", on decisions | `plan.md` as test list, ADRs for the why, archive in `docs/plan/` |
| [testing-principles.md](testing-principles.md) | When writing tests | Test first, deterministic, rejected case, no real data |
| [pr-review-checklist.md](pr-review-checklist.md) | When reviewing a PR | Trust first, then domain basis, logic, threads |
| [project-checks.md](project-checks.md) | Together with the checklists | What applies only to this project |

## For AI tools

- **At the start:** read `AGENTS.md` and `workflow.md`.
- **On "go":** the "go" loop in `workflow.md`, test list in `plan.md`, structure in `plans-and-adrs.md`.
- **On a lasting decision:** draft an ADR as described in `plans-and-adrs.md`.
- **Domain question:** look it up in the domain basis (named in `AGENTS.md`), don't guess.
- **When reviewing:** `pr-review-checklist.md` and `project-checks.md`.

## Conventions

- Everything in this repo is written in English.
- Skills live only in `.claude/skills/<name>/SKILL.md`. Claude Code and GitHub Copilot both read them there. Do not create copies in `.agents/skills/` or `.github/skills/`, otherwise Copilot sees every skill twice. `name:` equals the folder name, `description:` says what the skill does and when it applies.
- If a document does not match the code, fix it in the same change.
