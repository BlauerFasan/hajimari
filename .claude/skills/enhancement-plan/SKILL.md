---
name: enhancement-plan
description: "Use when a new feature, a stage or an improvement is to be planned, scoped or designed – for example \"plan stage 2\", \"how do we build X\", \"design the settings page\", \"plan for issue #12\", \"is X worth it\" (also German: «plane Etappe 2», «wie bauen wir X», «lohnt sich X»). Reads the domain basis and the issue completely, checks existing code for reuse, does an impact analysis and delivers a step-by-step plan with the open decisions. Planning only, no implementation unless asked. For bugs use issue-plan."
---

# Enhancement plan (features and stages)

First read `agent-docs/planning-ground-rules.md`. It holds the rules shared by all planning skills. This file only adds the steps for features. Project specifics (domain basis, check command, impact areas) are in `AGENTS.md` and `agent-docs/project-checks.md`.

What the human expects for every feature without having to repeat it: understand what is needed in the domain, fit it into what exists instead of building a parallel system, make sure nothing breaks, and deliver a plan in small, checkable steps, with the decisions clearly shown.

Rules that come before helpfulness:

- **Ask, don't assume.** Back facts (section of the domain basis, `file:line`, URL). Ask decisions (behavior, defaults, texts, scope) as questions, recommendation first.
- **Plan only.** Do not change code, do not commit, do not post anything on GitHub, unless the human asks for it in the same message.
- **Back it up first, then claim it.**

## 1. State and basis

- Start with the state: not started, partly implemented or done in PR #N (then only plan the rest). Check with `git log --oneline -S"<term>"`, `gh issue list/pr list --search ... --state all` and `docs/adr/`.
- Read the affected part of the domain basis (named in `AGENTS.md`) completely, plus open items and existing test cases.
- For an issue: `gh issue view <n> --comments`. Separate the need from the proposed solution. The plan serves the need.
- If a requirement is unclear, contradictory or wrong in the domain, say so openly and recommend a better alternative.

## 2. Research (only if needed)

For parts that depend on the outside (libraries, external services, Kubernetes, browser APIs): read the official docs and the changelog of the version in use, back it with a URL. No general market research.

## 3. Study the code

- Read `AGENTS.md` (repo map) and the affected modules.
- What already exists and can be extended (types, functions, handlers, components, configuration fields)? **Extend instead of duplicating**, justify every new module and every new interface.
- Who may do what? Where is it checked on the server?
- What makes it bigger than it looks: configuration and backward compatibility, time zones, privacy, error cases, docs, deployment (Helm, manifests).

## 4. Impact

Go through `agent-docs/impact-analysis-checklist.md` and `agent-docs/project-checks.md` ("Impact") completely.

## 5. The plan

Check it against `agent-docs/plan-review-checklist.md` and read it through once yourself before it counts as done. In this order:

1. **State and summary:** state in one line, then 3 lines in plain language on what users can do afterwards.
2. **Goal:** the need in two sentences, and what explicitly does not belong to it.
3. **For the human to review:** behavior changes, data migrations, defaults, texts, everything that needs approval.
4. **Design:** data model, interfaces, logic and permission checks, user interface, configuration and deployment.
5. **Steps:** ordered, each deliverable and checkable on its own, files per step (new or changed), proposed PR split.
6. **Impact:** result per area and the statement of what stays unchanged for existing users.
7. **Tests and checks:** tests per layer (`agent-docs/testing-principles.md`), as a test list in the format of `plan.md`, the check command from `AGENTS.md`, updates to `AGENTS.md` and docs, a manual run in plain language.
8. **Open decisions:** only what the human must decide, each with a recommendation.
   Propose decisions that apply beyond the stage as an ADR draft (`agent-docs/plans-and-adrs.md`).
9. **Risks and deferred items.**

Get the human's approval before any change (plan mode, plan in the chat or plan document). Start with the recommendation, no list of rejected alternatives.

If it is to be implemented in a new chat or with another tool, write the self-contained handover from `planning-ground-rules.md` to `WIP/<topic>/`.
