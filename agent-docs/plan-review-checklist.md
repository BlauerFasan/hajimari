# Plan review checklist

Before a plan counts as done, check it against these questions and close the gaps. Then the project-specific items from `project-checks.md`, "Plan review".

- **Source:** is every domain statement backed by a section of the domain basis, an ADR or `file:line`? Are open items phrased as questions instead of assumptions?
- **State:** has it been checked what is already done or in progress (Git history, open PRs, issues)?
- **Scope:** does the plan stay within the modules it needs? Does it say explicitly what is not included?
- **Existing code:** is existing code extended instead of building a parallel system? Is every new module and every new interface justified?
- **Rule of two:** would non-trivial logic be written a second time? Then extract it.
- **Interfaces:** for changed requests, responses, configurations or formats: all places that read or write them, and the docs?
- **Permissions and security:** who may do this? Is it checked on the server? New input validated? New secrets only through the environment or a secret?
- **State across requests:** is everything that applies across requests in a durable place, and checked and changed atomically?
- **Tests:** does the plan end with concrete tests per layer and the check command from `AGENTS.md`?
- **Minimal:** is working code adjusted in a targeted way instead of rewritten?
- **Steps:** can each step be delivered and checked on its own? Are structure and behavior changes separate (Tidy First)?
- **Guides:** new modules or conventions updated in `AGENTS.md` and `agent-docs/`? Important decisions as an ADR?
