# Plan, test list and architecture decisions

Where what is recorded, so that humans and AI tools see the same state across many sessions.

## Scope

| What | Where | Records | Lifetime |
| --- | --- | --- | --- |
| Test list of the current stage | `plan.md` in the repo root | *what* is built next, test by test | until the stage is done |
| Completed plans | `docs/plan/` | what was built and decided in a stage | archive, no longer changed |
| Architecture decisions (ADR) | `docs/adr/` | *why* something is solved this way | permanent |
| Handovers and notes | `WIP/<topic>/` | intermediate state for a new session or another tool | not versioned |

If a plan contains a reason that still matters after the stage, it belongs in an ADR. The plan then refers to it.

## `plan.md`

`plan.md` always lives in the repo root, so the "go" loop (`workflow.md`) finds it without searching. Structure:

1. **Header:** title of the stage, one sentence on the "go" loop, sources (domain basis, issues, ADRs).
2. **Overview:** table of steps or blocks with number, content, reference (issue, feature) and state (`open`, `in progress`, `done <date> (PR #n)`, `moved to …`).
3. **Order**, if it has been decided, with date.
4. **One section per block:**
   - **Goal:** what works afterwards, in two sentences.
   - **Scope:** what explicitly does not belong to it.
   - **Decisions:** with letters (A, B, C …) and date, so tests and commits can refer to them ("Decision C"). Whatever applies beyond the stage also becomes an ADR.
   - **Tests:** checkboxes `- [ ]`, from the simplest to the hardest case. Each line describes observable behavior (input and expected result), not an implementation. Counter-checks and edge cases as separate lines.
5. **Later (not yet for "go"):** ideas and deferred items. "go" never takes anything from here.

Rules:

- "go" takes the first unchecked test in the first open block. If a block is blocked by a step of the human, 👤 with the missing step marks the block. "go" then moves on to the next block and says so.
- Only the human adds new tests to the list. An agent proposes them.
- A test line is checked off only when the test is green and the check command from `AGENTS.md` has run.
- Completed and merged blocks may be moved out during the stage to keep `plan.md` readable: to `docs/plan/<stage>-<blocks>.md`, the overview keeps a line with a reference.
- When the stage is complete, the rest moves to `docs/plan/<stage>-<topic>.md`, and `docs/plan/README.md` gets a line. Then a new `plan.md` begins.

## ADR (Architecture Decision Record)

A short document about a decision that someone might question later: architecture, dependencies, data model, interfaces, security, domain rules with consequences for the code. No ADR for things the code explains itself.

- **Location:** `docs/adr/NNNN-short-title.md`, numbered sequentially, four digits, title in lowercase with hyphens.
- **Structure** (one page at most):

  ```markdown
  # ADR NNNN: <decision as a statement>

  - **Status:** proposed | accepted | superseded by NNNN
  - **Date:** YYYY-MM-DD

  ## Context
  What is the situation, which forces are at work, why must a decision be made?

  ## Decision
  What applies from now on, as clear statements.

  ## Consequences
  What becomes easier, what harder, what is still open? Rejected alternatives with a one-sentence reason.
  ```

- **Never rewrite:** do not change the content of an accepted ADR. If the decision changes, create a new ADR and only set the status of the old one to "superseded by NNNN". Small clarifications go into a dated addendum at the end.
- **Index:** `docs/adr/README.md` keeps a table with number, title and status. Whoever creates or supersedes an ADR adds it in the same change.
- **Who decides:** an agent writes ADRs only as drafts with status "proposed". The human sets "accepted".
- **When an ADR is needed:** a significant new dependency (framework, database, service), a change to an interface or data model that affects others, a deviation from a rule in `AGENTS.md`, a domain decision that shapes code and tests. When in doubt, ask.
