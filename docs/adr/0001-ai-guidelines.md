# ADR 0001: Guides for AI tools come from ai-development

- **Status:** superseded by 0004
- **Date:** 2026-12-05

## Context

Humans and several AI tools (Claude Code, GitHub Copilot) work on this repo. Each tool reads different files. Without a shared guide the rules contradict each other, and the same mistakes repeat: direct pushes to `main`, adjusted tests, "done" without evidence, guessed domain decisions. The same general rules apply in several projects.

## Decision

1. **`AGENTS.md` is the canonical guide** for all tools. `CLAUDE.md` and `.github/copilot-instructions.md` point to it.
2. **General rules, checklists and skills come from the repo `ai-development`** and are installed with `install.sh`. Files marked "Managed by ai-development" are not changed here, but there.
3. **Project specifics** are in `AGENTS.md` and `agent-docs/project-checks.md`.
4. **Way of working:** test-driven in the "go" loop with the test list `plan.md`, Tidy First, lasting decisions as ADRs in `docs/adr/`.
5. **Pushing to `main` is blocked:** rule, local `pre-push` hook and block in `.claude/settings.json`. The repo has no GitHub remote yet. As soon as it has one, a ruleset on `main` adds protection (pull request and green checks required).

## Consequences

- Every tool finds the same rules, improvements reach all projects through an update.
- General rules cannot be adjusted in the project. Deviations belong as a rule in `AGENTS.md`, which takes precedence in case of conflict.
- The guides must be kept up to date with the code. An outdated guide is worse than none.

## Addendum 2026-12-05

The GitHub remote exists: `origin` is `github.com/BlauerFasan/hajimari` (`plan.md`, decision I). The ruleset on `main` belongs to `plan.md`, block 9.

## Addendum 2026-12-05 (translation)

Translated from German to English together with all other documents in the repo. Point 2 is replaced by ADR 0004.
