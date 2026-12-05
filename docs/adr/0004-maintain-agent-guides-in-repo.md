# ADR 0004: Maintain the agent guides in this repo, in English

- **Status:** accepted
- **Date:** 2026-12-05

## Context

ADR 0001 has general rules, checklists, skills and the `pre-push` hook installed from the repo `ai-development`, where they are written in German. This repo is public on GitHub (`github.com/BlauerFasan/hajimari`), so its documents and code should be readable for everyone, which means English. An update from `ai-development` would overwrite translated files with the German originals again.

## Decision

1. **Everything in this repo is written in English:** code, comments, docs, `plan.md`, ADRs, agent guides, commit messages, PR titles and descriptions.
2. **The agent guides are maintained in this repo.** The files previously managed by `ai-development` (`agent-docs/` except `project-checks.md`, `.claude/skills/`, `scripts/git-hooks/pre-push`) are no longer installed from there. The marker "Managed by ai-development" and the file `.ai-development` are removed.
3. Point 2 of ADR 0001 is replaced. Points 1, 3, 4 and 5 of ADR 0001 remain valid.

## Consequences

- Rules and checklists can be adjusted here directly, in English.
- Improvements in `ai-development` no longer arrive automatically. Taking them over is a manual, deliberate change.
- Skill descriptions keep a few German trigger phrases, because the conversation with the maintainer is in German.
- Rejected: an English variant in `ai-development` (would affect other projects and delays this repo), keeping the managed files in German (mixed languages in a public repo).
