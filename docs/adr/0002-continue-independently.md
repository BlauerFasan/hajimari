# ADR 0002: Continue Hajimari as an independent project

- **Status:** accepted
- **Date:** 2026-12-05

## Context

This repo is a fork of `toboshii/hajimari`. The original is no longer maintained. The last adopted state is `b07024d` (May 2023). Since then dependencies have become outdated (Go 1.19, SvelteKit pre-release, Node 16 in the image), the Helm library `common` is no longer reachable at its old address, and there are no tests. Module path, container image and chart still point to `toboshii`.

## Decision

1. The repo is **continued independently**. The remote `origin` pointing to the original has been removed, no changes are expected from there.
2. **Module path, image, chart sources and links** are switched to our own namespace, in a separate step, once the new repo address is settled (`plan.md`).
3. **Existing behavior remains the reference:** configuration, `hajimari.io/*` annotations, API and saved start pages stay backward compatible, so existing installations keep running without changes.
4. **Characterization tests come before changes to existing code**, capturing today's behavior.
5. The license (`LICENSE`) and the reference to the original are kept.

## Consequences

- Bug fixes and updates live in this repo alone.
- The name of the API group `hajimari.io` and the annotations stay, even though the domain no longer belongs to the project. Renaming them would break every existing installation.
- The first stages go into tests, check command and CI before new features come.

## Addendum 2026-12-05

The new address is settled: repo and module path `github.com/BlauerFasan/hajimari`, image `ghcr.io/blauerfasan/hajimari` (`plan.md`, decision I). The repo is a former fork on GitHub. It has been detached from the fork network of the original, `main` has been reset to `b07024d`. The last adopted state therefore remains `b07024d`. Earlier, unreviewed changes in the fork live on `archiv/fork-2026-04` and are not adopted.

## Addendum 2026-12-05 (translation)

Translated from German to English together with all other documents in the repo. The content is unchanged.
