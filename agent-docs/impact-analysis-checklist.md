# Impact checklist

For the skills `enhancement-plan` and `issue-plan`, together with `planning-ground-rules.md`. Answer every item in the plan. "Not applicable" needs a one-line reason. Then the project-specific questions from `project-checks.md`, "Impact".

## Existing data and configuration

- **Existing data:** is stored data changed, reinterpreted or does it need backfilling? Is the default safe for old entries?
- **Existing configuration:** do existing config files, environment variables, Helm values or manifests keep working unchanged? Is a migration or a changelog note needed?
- **Interfaces:** does an API, file format, CLI argument or event used by others change? Is it backward compatible?

## Permissions and roles

- Who may do this? Is it checked on the server?
- Can someone see or change more than before because of it?

## Privacy

- Is new personal data collected, displayed or logged?
- Personal data or secrets in logs, error messages, exports?

## Operations

- New environment variables or secrets: documented, never in the image?
- Rollout order: does the old code work with new data or configuration during the rollout, and vice versa?
- Resources: more memory, CPU, network calls, new external services?
- Observability: can you see in the log or in metrics when it goes wrong?

## Risk

- Performance: new queries, loops over large sets, N+1, missing caches or indexes.
- Security: new input, new endpoints without login, new third parties or dependencies.
- Way back: can the change be reverted without data loss?
- Size: S, M or L, and whether it belongs in several PRs.

## Verdict

End the plan with one line: **Impact: none / low / medium / high**, and the single biggest risk.
