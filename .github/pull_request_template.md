> Before submitting, run the check command from `AGENTS.md` locally. Start the title with a type: `feat:`, `fix:`, `docs:`, `refactor:`, `chore:`, `ci:`, `security:`. Short and written by hand, no pasted raw summaries.

## Description

**What problem does this PR solve?**
(1–2 sentences)

**How is it implemented?**
(Short, technical)

**Reference:** Closes #
<!-- Only part of it? Use "Part of #". -->

## How to test

1. …
2. …

## Type

- [ ] Bug fix
- [ ] New feature
- [ ] Refactoring
- [ ] Dependencies
- [ ] Docs or agent guides

## Checklist

**All PRs:**

- [ ] Check command from `AGENTS.md` green locally
- [ ] No secrets, no real personal data
- [ ] Structure and behavior changes in separate commits

**New or changed interfaces and configuration:**

- [ ] Reachable by anyone without login: checked what becomes visible or changeable
- [ ] Input validated, test for the rejected case
- [ ] Backward compatible, or the break is described in the PR description
- [ ] Docs and examples updated

**User interface:**

- [ ] Screenshots or recording attached

**Structure or conventions changed:**

- [ ] `AGENTS.md` and `agent-docs/` updated

**Configuration, annotations, API:**

- [ ] Existing `config.yaml`, `hajimari.io/*` annotations and saved start pages work unchanged
- [ ] New keys with a default in `SetDefaults`, in `config.yaml.example` and in the chart
- [ ] API fields changed: frontend updated in the same PR

**Helm chart:**

- [ ] Chart version bumped
- [ ] `README.md` generated from `README.md.gotmpl`
- [ ] RBAC unchanged at `get` and `list`, or the extension is justified in the PR description

## Evidence

<details>
<summary>Expand</summary>

Screenshots, test output or request output.

</details>

## Notes for the review

(Optional: trade-offs, open questions, areas for targeted feedback)
