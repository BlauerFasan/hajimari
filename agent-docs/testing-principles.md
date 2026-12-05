# Testing principles

General rules for tests, in any language. Tools, commands and patterns of the project are in `AGENTS.md` and `project-checks.md`.

## Approach

- **Test first.** New behavior and every bug fix start with a test that fails, and for the expected reason. For a bug, that is the regression test that reproduces it.
- **One behavior per test.** The name says what is checked, so it can be traced to the test line in `plan.md` or to the domain basis.
- **Test behavior, not implementation.** Test through the public interface. A refactoring without behavior change must not break any test.
- **Never bend tests** (`workflow.md`). A wrong test is reported, not changed silently.

## What every test should cover

- The normal case, the edge cases (empty, one, limit, limit ± 1, maximum) and the error case.
- For permissions always the **rejected** case too.
- For input also invalid and malicious values (too long, wrong type, special characters, paths with `..`).
- Counter-checks: a test that only checks for "match" also passes when everything matches.

## Deterministic

- **Time and randomness as parameters** (clock, random source with a fixed seed), never system time or global randomness directly in the code under test.
- **No waiting with `sleep`.** Wait for an event (channel, callback, polling with timeout) or use a fake clock.
- No dependency on test order, on network access to the internet or on local files outside the repo.
- A test that sometimes fails is a bug. Report it, do not rerun it until it is green.

## Data

- **No real personal data** in tests, fixtures or snapshots. Use made-up values.
- No secrets, not even "just for tests". Test keys come from the environment or are obviously fake.
- Test data as small as possible and visible in the test itself. Table tests for many similar cases.

## Layers

- **Pure logic:** unit tests without mocks, ideally as table tests.
- **With dependencies:** small handwritten fakes instead of mock frameworks, where that is enough.
- **Database, file system, Kubernetes API:** integration tests against the real thing or an official fake (for example a fake client of the library), marked separately so they can run on their own.
- **User interface:** component tests for logic and states, plus a manual or automated run in the browser for the flow.

## Checking

- Before "done", run the check command from `AGENTS.md` and show the output.
- Do not repeat green CI locally, read red CI first (`gh pr checks`, log of the failed job).
