# Plan: Stage 1, apps from the Gateway API (HTTPRoute)

Test list for the "go" loop (`agent-docs/workflow.md`). On "go", implement the **first unchecked test** in the first open block, only this one, then stop. The human commits. If a block is blocked by a step of the human (marked with 👤), "go" moves on to the next block. Structure and upkeep: `agent-docs/plans-and-adrs.md`.

Sources: `AGENTS.md` ("Goal", "Status", "Core domain rules"), ADR 0002, ADR 0003, `README.md`, `config.yaml.example`, [HTTPRoute v1](https://gateway-api.sigs.k8s.io/reference/api-types/httproute/), request in the original: [toboshii/hajimari#163](https://github.com/toboshii/hajimari/issues/163).

**Goal of the stage:** Hajimari also discovers apps through Gateway API HTTPRoutes (Envoy Gateway in our case), with the same `hajimari.io/*` annotations as for Ingresses, and thereby runs in our own cluster again (`home-ops`). Today Hajimari is archived there, because after the move from Traefik Ingress to Envoy Gateway the apps only have HTTPRoutes (25 with annotations, one Ingress).

**Scope of the stage:** only `HTTPRoute` from `gateway.networking.k8s.io/v1`. No GRPCRoute, TLSRoute or TCPRoute, no update of the Kubernetes libraries, no new features in the user interface.

**Decisions of the stage:**

- **C** (2026-12-05): without `hajimari.io/url` the scheme (`https://` or `http://`) comes from the listener of the Gateway the `parentRef` points to (`sectionName`). For this Hajimari reads Gateways (`get`, `list`). If the Gateway cannot be read, `https://` applies, with a warning in the log.
- **D** (2026-12-05): HTTPRoutes are discovered automatically when the CRD exists in the cluster. No new setting. If the CRD is missing, it is skipped without an error. For existing installations with `defaultEnable: true` all HTTPRoutes without `hajimari.io/enable: "false"` appear after the update, this goes into the changelog.
- **E** (2026-12-05): HTTPRoutes and Gateways are read through the dynamic client, like the CRD apps today, with small types of our own. No new dependency, no update of client-go in this stage.
- **F** (2026-12-05): the stage only ends with Hajimari running in `home-ops`: our own image in our own registry, chart with extended RBAC, Hajimari back from `archive/`.

## Overview

| # | Block | Reference | State |
| --- | --- | --- | --- |
| 1 | Fix known findings (`go vet`, `svelte-check`) | AGENTS.md "Status" | done |
| 2 | Check command `make check` | AGENTS.md "Definition of Done" | done |
| 3 | Helm chart buildable and publishable again | AGENTS.md "Status" | done |
| 4 | Characterization tests backend | ADR 0002 | done |
| 5 | Fix bugs before the extension | ADR 0003, review 2026-12-05 | done |
| 6 | Filters, replica status and groups independent of Ingress (Tidy First) | Preparation for 7 | done |
| 7 | HTTPRoutes as apps | Goal, decisions C, D, E, G, H | done, run against the cluster moved to 11 |
| 8 | Chart: RBAC for HTTPRoutes and Gateways | Goal, ADR 0003 | done, run against the cluster moved to 11 |
| 9 | CI for pull requests | ADR 0001 | done |
| 10 | Own namespace (module, image, chart) | ADR 0002, decision F | open, decision I made |
| 11 | Deployment in `home-ops` | Decision F | 👤 after 10, change in the repo `home-ops` |
| 12 | Security updates of dependencies | Decisions J, N | done |
| 13 | Dependency updates without migration | Review of the open PRs in the original, decision O | done |

**Order:** 1 and 2 first, so every further step can be checked with `make check`. 4 captures today's behavior, 5 fixes individual bugs in a targeted way (test first each time), 6 restructures without behavior change, 7 adds HTTPRoutes. 9 and 10 can run in parallel (remote since 2026-12-05, decision I). 12 and 13 before 10, so the published image no longer contains the known vulnerabilities. 11 last.

## Block 1: Fix known findings

**Goal:** `go vet`, `go test` and `svelte-check` run without findings, so a new finding stands out immediately.

**Scope:** no behavior change, no dependency updates. Only the reported places. Commits as `fix:` (log call) and `refactor:` or `fix:` (types in the frontend), separately.

### Tests

- [x] `go vet ./...` without findings: the message when decoding an `Application` in `internal/hajimari/crdapps/apps.go:72` names namespace and name with `Errorf`
- [x] `go test ./...` exits with 0 (still without tests of our own)
- [x] `npm run check --prefix frontend/` without errors (16 today). For this the API types live in one place, not in every component
- [x] Counter-check frontend: `npm run build` succeeds, and in the browser apps, bookmarks, search and saving a start page of your own show the same as before (with `MEMORY=true`, describe the run)

## Block 2: Check command `make check`

**Goal:** one command checks everything that can be checked locally without a cluster, and exits with an error code on any finding.

**Scope:** no chart lint (block 3), no CI (block 9).

**Decisions:**

- **B** (2026-12-05): `golangci-lint` and `govulncheck` are part of `make check`. Invoked through `go run <module>@<version>` with a fixed version in the `Makefile`, so no local installation is needed.
- **J** (2026-12-05): existing findings of the two tools, classified by the human. `golangci-lint` v2.15.0 (default linters, no configuration) reports 15 findings on `8569789`: `make check` runs it with `--new-from-rev=8569789`, so only new findings fail. The 7 `errcheck` findings go to block 5 (they change behavior, only after the characterization tests), the 8 `staticcheck` findings to block 6 (structure only). When both are fixed, the baseline is removed. `govulncheck` v1.10.0 reports 12 reachable vulnerabilities (9 in `golang.org/x/net`, 1 in `golang.org/x/text`, 2 in `github.com/go-chi/chi/v5`): they are fixed in block 12, until then `make check` shows them without failing.
  - **Corrected** (2026-12-05, decided by the human in block 5): the count above was too low. By default `golangci-lint` shows at most 3 findings with the same message (`max-same-issues`), so identical `errcheck` findings were hidden. Without the limits there are 30 findings on `8569789`: 21 `errcheck` (block 5) and 9 `staticcheck` (block 6). `make check` runs `golangci-lint` with `--max-same-issues=0 --max-issues-per-linter=0`, so nothing stays hidden.

### Tests

- [x] `make check` builds the frontend and runs `gofmt -l -s`, `go vet ./...`, `go test -cover ./...` and `npm run check`. On the state after block 1 it exits with 0
- [x] `make check` additionally runs `golangci-lint` and `govulncheck`, both with a fixed version in the `Makefile` (decision B). Existing findings of these two tools are reported beforehand and classified by the human, not silently fixed or switched off
- [x] Counter-check: a badly formatted Go file makes `make check` exit with an error code, and the output names the file
- [x] Counter-check: a failing Go test makes `make check` exit with an error code
- [x] Counter-check: a type error in a Svelte component makes `make check` exit with an error code
- [x] `AGENTS.md` ("Status", "Definition of Done") names `make check` instead of the command sequence, the known findings are removed

## Block 3: Helm chart buildable again

**Goal:** `helm lint` and `helm template` work again, so chart changes can be checked.

**Scope:** no new features in the chart, the rendered manifests stay the same in content.

**Decisions:**

- **A** (2026-12-05): the library `common` 0.2.2 now comes from `https://bjw-s-labs.github.io/helm-charts`, only the address in `Chart.yaml` changes. Basis, checked on 2026-12-05:
  - `https://bjw-s.github.io/helm-charts` returns 404. GitHub permanently redirects (301) `bjw-s/helm-charts` to `bjw-s-labs/helm-charts`: the repo was renamed.
  - `https://bjw-s-labs.github.io/helm-charts` lists `common` in 74 versions, including 0.2.2 (`library/common-0.2.2.tgz`, SHA-256 `f6291e195750b25c0d49ca611c9b61835bf683d61d3419e3a3cbc149dd5f11c0`). The package names the same maintainer (`bjw-s`).
  - Through OCI (`ghcr.io/bjw-s/helm/common`, `ghcr.io/bjw-s-labs/helm/common`) only 403 came back anonymously, not pursued further.
  - Trial with a changed `repository` line in a copy: `helm dependency build`, `helm lint` (0 errors) and `helm template` work, the ClusterRole stays at `get` and `list`.
  - A move to a newer major version (5.x today) changes the values and is a separate item under "Later".

### Tests

- [x] `helm dependency build charts/hajimari` loads `common` 0.2.2 from the source per decision A, the checksum matches the one in decision A
- [x] `helm lint charts/hajimari` without errors
- [x] `helm template` with `charts/hajimari/ci/ct-values.yaml` produces Deployment, Service, ServiceAccount, Ingress, PersistentVolumeClaim, ConfigMap, the CRD `applications.hajimari.io`, ClusterRoleBinding and a ClusterRole with only `get` and `list`
- [x] Chart version bumped (2.0.2 → 2.0.3), `charts/hajimari/README.md` regenerated from `README.md.gotmpl`: the dependency table names `https://bjw-s-labs.github.io/helm-charts`, no longer the old address
- [x] `make chart-check` runs the steps and exits with an error code on failure. In addition (decided by the human on 2026-12-05) it fails when `charts/hajimari/README.md` differs from the output of `helm-docs` with a fixed version

## Block 4: Characterization tests backend

**Goal:** today's behavior of app discovery, configuration and start pages is captured in tests before anything about it is changed (ADR 0002).

**Scope:** tests capture what happens today, even where it is questionable. No production code changes, except small `refactor:` steps that make it testable (for example exporting a function). Bugs noticed along the way go under "Later". Tests per `agent-docs/testing-principles.md`, Kubernetes only with fake clients.

### Tests

Filters (`internal/hajimari/ingressapps/filters.go`):

- [x] `defaultEnable: false`, Ingress without `hajimari.io/enable`: not shown
- [x] `defaultEnable: false`, `hajimari.io/enable: "true"`: shown
- [x] Counter-check: `defaultEnable: false`, `hajimari.io/enable: "True"`: not shown (today only exactly `"true"`)
- [x] `defaultEnable: true`, Ingress without annotation: shown. With `hajimari.io/enable: "false"`: not shown
- [x] `instanceName: a`, `hajimari.io/instance: "a,b"`: shown. `"b"`: not shown. Without annotation: not shown
- [x] Counter-check: `instanceName: a`, `hajimari.io/instance: "ab"`: not shown (whole entry, no substring)

Ingress to app (`internal/kube/wrappers/ingress.go`):

- [x] `hajimari.io/url: "https://x.example/path"`: the URL is exactly this
- [x] `hajimari.io/url` invalid (`"not a url"`): the URL is empty
- [x] TLS host `a.example`, rule path `/app/`: the URL is `https://a.example/app`
- [x] Without TLS, rule host `b.example`, without path: the URL is `http://b.example`
- [x] Without rules and without `hajimari.io/url`: the URL is empty
- [x] Name: `hajimari.io/appName` before the Ingress name. Group: `hajimari.io/group` before the namespace
- [x] `hajimari.io/statusCheckEnabled`: without annotation `true`, `"false"` gives `false`, an unreadable value gives `false`. `hajimari.io/targetBlank`: without annotation `false`

Namespaces (`internal/kube/util/namespaces.go`, fake client):

- [x] `namespaceSelector.any: true`: the result is exactly "all namespaces" (empty name)
- [x] `matchNames` with a duplicate (`[a, b, a]`): result `[a, b]`
- [x] `labelSelector` with `team: x` and additionally `matchNames: [c]`: the result is the namespaces with the label plus `c`, without duplicates. Counter-check: a namespace without the label is missing

Configuration (`internal/config`):

- [x] Without a configuration file after `SetDefaults`: `Title` is `Hajimari`, `DefaultSearchProvider` is `Google`, there are 6 search providers, `ShowAppStatus` is `true`, `DefaultEnable` is `false`
- [x] `config.yaml.example` can be read: `namespaceSelector.matchNames` is `[default, downloads, media]`, `defaultEnable` is `true`

Start pages (`internal/stores/memory.go`, `internal/handlers/startpage.go` with `httptest` and the memory store):

- [x] Create a new start page: response 201, the ID has 21 characters, afterwards `GET /startpage/<id>` returns it with the same bookmarks
- [x] `GET /startpage/<unknown>`: 404
- [x] `PUT /startpage/<id>` changes the name, a following `GET` returns the new name
- [x] `DELETE /startpage/<id>`, then `GET`: 404
- [x] `GET /startpage/` without ID: values from the configuration and the global bookmarks
- [x] Stored start page without `bookmarks`: `GET /startpage/<id>` returns `"bookmarks": []`, not `null` (`internal/services/startpage.go:39`). The frontend relies on it (`bookmarks.length` in `BookmarkList`)
- [x] `GET /bookmarks` without `globalBookmarks` in the configuration: the body is `[]`, not `null`. The frontend relies on it, like above
- [x] File store with the data directory as a parameter (`refactor:` before, the default stays `/data`): a start page in today's YAML format (sample file under `internal/stores/testdata/`, created with today's code) is read and written back unchanged

Replica status (`internal/kube/util/replicastatusgetter.go`, `ingressapps`):

- [x] Ingress with a service of three endpoints, two ready: `replicas.total` 3, `replicas.available` 2, `replicas.pctReady` today **100**, because the ratio is rounded before `* 100`. Capture it, fix in block 5
- [x] Ingress with `hajimari.io/statusCheckEnabled: "false"`: app without status

Failure of a source (`internal/services/app.go`, fakes for all sources, necessary `refactor:` steps for constructor dependencies first):

- [x] Reading the Ingresses fails: today `/apps` returns **no** Kubernetes apps, not even `Application`s. Capture it, fix in block 5
- [x] Error on `List` of the dynamic fake client for `Application`: today a crash, because `internal/kube/lists/crdapps` accesses `apps.Items` of a `nil` list after the error. Capture it (the test expects the crash and refers to block 5), fix in block 5

## Block 5: Fix bugs before the extension

**Goal:** the bugs that HTTPRoutes would otherwise hit immediately in our own cluster are fixed, each with a test that fails before.

**Scope:** every line is a commit `fix:` of its own with a changelog entry. No restructuring except what the test needs (`refactor:` before, separate).

**Decision of the block:**

- **K** (2026-12-05): the changelog is `CHANGELOG.md` in the repo root, format [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), entries under `## [Unreleased]` (`Fixed`, `Changed`, `Added`). Every `fix:` commit adds its line there. The first fix creates the file.
- **L** (2026-12-05): `make check` runs the Go tests with the race detector (`CGO_ENABLED=1 go test -race -cover ./...`), so the cache test and later concurrency bugs are checked every time. This needs a C compiler (`gcc`) for cgo: a prerequisite in `AGENTS.md` ("Definition of Done"). The `Makefile` changes only once `gcc` is installed locally, together with the cache test.
- **M** (2026-12-05): if merging configuration and start page fails (`json.Marshal` or `json.Unmarshal` in `ConvertConfigToStartpage`), `GET /startpage/<id>` and `GET /startpage/` answer 500 and log the error with the start page ID. Realistic trigger: a stored start page with a value JSON cannot represent (for example `.inf` in `groups`). Before, the error was swallowed and the unmerged start page was served.

### Tests

- [x] Each source fails individually (Ingress, `Application`), triggered **at the fake client** on `List` (reactor), not through a simulated source in the app service: `/apps` returns the apps of the other source and the custom apps, without a crash, the error is in the log with source and namespace (ADR 0003, point 6). The characterization tests from block 4 are deliberately adjusted for this, with a reference to this line
- [x] The same with `instanceName` set: the error from `List` is not lost because the instance filter overwrites it (today in `ingressapps.Populate` and `crdapps.Populate`)
- [x] Status with three endpoints, two ready: `replicas.pctReady` is **67**. With zero endpoints: 0, without division by zero
- [x] Concurrent reading and updating of the app cache: a test with several reading goroutines during an update runs with `go test -race` without findings
- [x] Present but invalid `startpageID` (`..`, `%2e%2e%2fx`, 200 characters, special characters): 404, the store is not called (the fake store counts calls). Valid nanoid IDs (21 characters from `A-Za-z0-9_-`) work as before, including the sample IDs from `memory.go`
- [x] Counter-check: `GET /startpage/` without ID still returns 200 with the default page (route of its own, test from block 4 stays green). The empty ID is tested directly on the check function: rejected
- [x] Startup without a readable Kubernetes configuration (no cluster, `KUBECONFIG` points nowhere): the server starts and serves the start page and custom apps, the Kubernetes apps stay empty, an error message explains why. Today: crash with `nil pointer dereference`
- [x] Errors of `json.Unmarshal` when merging configuration and start page (`internal/services/startpage.go:63`, `:66`, `:84`) are no longer ignored (`errcheck`, decision J). What should happen on such an error (log and keep the unmerged start page, or 500) is decided by the human before the test
- [x] Errors of `render.Render` (all handlers in `internal/handlers`, 17 calls, see the correction of decision J) and of `f.Close` (`internal/handlers/notfound.go:22`) are logged (`errcheck`, decision J). Afterwards `golangci-lint` without baseline and without issue limits reports no `errcheck` finding
- [x] `AGENTS.md` ("Develop and check locally", "Status") and `project-checks.md` ("Typical causes") describe the new behavior

## Block 6: Filters, replica status and groups independent of Ingress

**Goal:** the parts that HTTPRoutes share with Ingresses no longer depend on the type `Ingress`, so block 7 reuses them instead of copying them.

**Scope:** only `refactor:`, no behavior change. The tests from block 4 (with the adjustments from block 5) stay green unchanged, that is the evidence.

### Tests

- [x] The filters `enable` and `instance` work on the annotations (`map[string]string`) and the configuration instead of `v1.Ingress`. The filter tests from block 4 run unchanged
- [x] The replica status takes namespace and service name instead of an Ingress. Test with a fake client: service `web` with three endpoints, two of them ready, gives total 3 and available 2
- [x] Counter-check replica status: a service without an EndpointSlice gives 0 and 0, without a crash
- [x] The 9 `staticcheck` findings from decision J are fixed (comparison to `true` in `replicastatusgetter.go:72`, `ObjectMeta.` selectors in `wrappers/app.go:29` and `wrappers/ingress.go:37`, `:42`, the capitalized error string and the selector in `replicastatusgetter.go` already went away with the replica status refactoring, `nil` check before `len` in `wrappers/ingress.go:111`, `:126`, `:139`). Afterwards `golangci-lint` without baseline reports no finding, and the baseline in the `Makefile` is removed
- [x] Sorting an app into its group is one shared function instead of a copy each in `ingressapps` and `crdapps` (rule of two). Test: two apps of the same group and one of another give two groups in the order of their first appearance
- [x] Two Ingresses, the first without endpoints, the second with two ready endpoints: the second shows total 2 and available 2 (today 0/0, because the replica status keeps the error of the previous app). Exception to the scope of the block: a commit `fix:` of its own with a changelog entry, found during the replica status refactoring
- [x] An endpoint without `conditions.ready` (`nil`, allowed by the API, means "unknown, interpret as ready"): counts as ready, without a crash (today `nil pointer dereference` in `replicastatusgetter.go`). Exception to the scope of the block: a commit `fix:` of its own with a changelog entry

## Block 7: HTTPRoutes as apps

**Goal:** every HTTPRoute in the selected namespaces appears as an app by the same rules as an Ingress, with URL, name, group, icon, info and status.

**Scope:** only `gateway.networking.k8s.io/v1`, kind `HTTPRoute`. Read through the dynamic client (decision E). No user interface, no new setting (decision D).

**Decisions:**

- **H** (2026-12-05, clarified on the same day after review): if the `parentRef` has **no** `sectionName`, only the listeners count whose hostname matches **the hostname that goes into the URL** (the first one of the route, equal, wildcard or listener without hostname), as in the Gateway API's own matching. If one of them is `HTTPS`, `https://` applies, otherwise `http://`. If none matches: `https://` with a warning, as for a Gateway that cannot be read (decision C).
- **G** (2026-12-05): groups with the same name from different sources (Ingress, HTTPRoute, CRD `Application`) are merged into one group. Today they appear separately, because the lists in `internal/services/app.go` are only concatenated. This changes the behavior for Ingress and `Application` with the same group too, commit `fix:` of its own, changelog entry.

### Tests

All with fake clients (dynamic for HTTPRoute and Gateway, typed for EndpointSlices). Sample route following the pattern in `home-ops`: hostname `angou.example`, `parentRef` to Gateway `envoy-external` in namespace `network` with `sectionName: https`, rule with `PathPrefix /`, `backendRef` to service `vaultwarden`.

Discovery:

- [x] `defaultEnable: false`, sample route with `hajimari.io/enable: "true"`: appears as an app
- [x] Same filter rules as for Ingress: `defaultEnable: true` without annotation appears, `hajimari.io/enable: "false"` does not appear, `instanceName` with `hajimari.io/instance` as in block 4
- [x] Route in a namespace outside `namespaceSelector`: does not appear
- [x] The HTTPRoute CRD is missing in the cluster (the list returns "not found"): Ingress apps and `Application` apps appear unchanged, no error in the log (decision D)
- [x] Counter-check: another error when reading the HTTPRoutes (for example "forbidden") is logged with the namespace, Ingress and `Application` apps still appear
- [x] Each of the three sources (Ingress, HTTPRoute, `Application`) fails individually at the fake client, with and without `instanceName`: `/apps` shows the apps of the other two, no crash

URL (decision C):

- [x] Sample route, listener `https` with protocol `HTTPS`: URL `https://angou.example`
- [x] Listener with protocol `HTTP`: the URL starts with `http://`
- [x] First path `PathPrefix /app/`: URL `https://angou.example/app`. Rule without `matches`: URL without path
- [x] `parentRef` without `namespace`: Gateway in the namespace of the route
- [x] `parentRef` with a `sectionName` that does not exist in the Gateway: `https://` with a warning (decision C)
- [x] Mixed Gateway without `sectionName` in the `parentRef`: listener `HTTP` for `a.example`, listener `HTTPS` for `b.example`. Route with hostname `a.example`: `http://a.example`. Route with hostname `b.example`: `https://b.example` (decision H)
- [x] Without `sectionName`, two matching listeners (`HTTP` and `HTTPS` for the same host, typically ports 80 and 443): `https://` (decision H)
- [x] Without `sectionName`, no listener matches the hostname of the route: `https://` with a warning (decision H)
- [x] A route with `hostnames: [a.example, b.example]`, mixed Gateway without `sectionName` (`HTTP` only for `a.example`, `HTTPS` only for `b.example`): URL `http://a.example`, not `https://a.example` (listener and URL belong to the same host)
- [x] Without `sectionName`, listener with wildcard `*.example` and protocol `HTTPS`: a route with `c.example` gets `https://c.example`
- [x] Without `sectionName`, a listener without hostname and protocol `HTTP`: a route with `d.example` gets `http://d.example` (decision H, a listener without hostname matches every host)
- [x] Gateway missing or not readable: URL with `https://`, warning in the log with namespace and name of the Gateway
- [x] `hajimari.io/url` set: exactly this URL, an invalid value gives an empty URL (as for Ingress)
- [x] Without `hostnames`: the hostname of the listener, if set and without wildcard. Otherwise and for wildcard hostnames (`*.example`): URL empty
- [x] Without `hostnames` and without `sectionName` in the `parentRef`: URL empty, no listener is guessed (decided 2026-12-06, `hajimari.io/url` sets the URL for such routes)

Display and status:

- [x] Name from `hajimari.io/appName`, otherwise the name of the route. Group from `hajimari.io/group`, otherwise the namespace. Icon, info and `targetBlank` from the annotations as for Ingress
- [x] Status: `backendRef` `vaultwarden` with two endpoints, one ready: total 2, available 1. With `hajimari.io/statusCheckEnabled: "false"`: without status
- [x] `backendRef` into another namespace or to something other than a service: does not count for the status, the app still appears. A route without a counting `backendRef` (for example only a redirect): no status and no error in the log
- [x] `GET /apps` with an Ingress and an HTTPRoute in different groups: both apps in their groups
- [x] Ingress, HTTPRoute and `Application` with the same group `home`: exactly one group `home` with all three apps, order Ingress, HTTPRoute, `Application` (decision G)
- [x] Counter-check: groups `home` and `Home` stay separate (case matters, as today)

## Block 8: Chart: RBAC for HTTPRoutes and Gateways

**Goal:** the chart gives Hajimari read permissions for the Gateway API, nothing else in addition.

**Scope:** only `get` and `list`. No `watch`, no writing (ADR 0003).

### Tests

- [x] `helm template`: the ClusterRole additionally contains `apiGroups: ["gateway.networking.k8s.io"]`, `resources: ["httproutes", "gateways"]`, `verbs: ["get", "list"]`. All other rules unchanged
- [x] Counter-check: no verb other than `get` and `list` in the ClusterRole
- [x] Chart version bumped (2.0.3 → 2.1.0), `appVersion` matches the image, `README.md` generated from `README.md.gotmpl`
- [x] `make chart-check` green

## Block 9: CI for pull requests

Remote: `github.com/BlauerFasan/hajimari` (decision I). The human sets up the ruleset on GitHub, the agent only checks it.

**Goal:** every pull request shows whether `make check` is green, and `main` is protected by a ruleset.

**Scope:** image build and release stay as they are until block 10.

### Tests

- [x] A workflow for pull requests runs `make check`. A PR with a formatting error turns red, a clean PR green (`check.yaml`. Green on #10, red on the throwaway PR #12 with `gofmt` on `cmd/hajimari/main.go`)
- [x] On changes in `charts/hajimari/**`, `make chart-check` runs additionally (`check-chart.yaml`. Ran and green on #10, did not start on #12 without a chart change)
- [x] Actions with a fixed version or commit SHA, minimal `permissions:` (`contents: read`). Applies to the two new PR workflows (`check.yaml`, `check-chart.yaml`), the old workflows stay as they are until block 10
- [x] Ruleset on `main`: pull request and green check required, no force push (ruleset `main`, checked 2026-12-06 with `gh api`: active, no bypass actors, rules `deletion`, `non_fast_forward`, `pull_request`, required check `check` from GitHub Actions)

## Block 10: Own namespace

**Decisions:**

- **I** (2026-12-05): the repo is `github.com/BlauerFasan/hajimari` (former fork), module path `github.com/BlauerFasan/hajimari`, image `ghcr.io/blauerfasan/hajimari` (GHCR requires lowercase). `main` has been reset to `b07024d`. On GitHub the repo has been detached from the fork network of the original (no longer a fork). The earlier state in the fork (Renovate updates, move to SvelteKit 2, Vite 5, TypeScript 6, Node 25, new Actions, up to `a9bcc0c`) is not adopted and stays on the branch `archiv/fork-2026-04` as a template for later updates.

- **P** (2026-12-06, decided by the human): the reference to the original is a new line in `README.md`. History documents (`docs/adr/`, `docs/plan/`, `plan.md`, the description of the original in `AGENTS.md`) keep naming `toboshii/hajimari`, ADRs are not rewritten. `CHANGELOG.md` names the old image address, so that users know what to change (added 2026-12-06). `LICENSE` contains no `toboshii` and stays as it is. All GitHub links in the app, the README and the chart point to `github.com/BlauerFasan/hajimari`. `maintainers` in `Chart.yaml`: `name: BlauerFasan`, `url: https://github.com/BlauerFasan`, no email address. The `grep` test is the final check of the block, after the tests for the workflows and the chart. The tests for the release and for `helm template` with the published tag come after the workflow tests, because the release needs working workflows (reordered 2026-12-06).

**Goal:** nothing in the repo points to `toboshii` anymore, except the reference to the original (ADR 0002).

**Scope:** the API group `hajimari.io` and the annotations stay (ADR 0002).

### Tests

- [x] `go.mod` and all imports with the new module path, `make check` green
- [x] `ci.yaml` and `release.yaml` push to the new registry, `Dockerfile` has the new `org.opencontainers.image.source`
- [x] `Chart.yaml` (`home`, `sources`, `icon`, `maintainers`) and `values.yaml` (`image.repository`) point to the new address, chart version bumped
- [x] `grep -rn toboshii` only finds the reference to the original (decision P): a new line in `README.md` ("continued from `toboshii/hajimari`", ADR 0002), `docs/adr/`, `docs/plan/`, `plan.md`, the description of the original in `AGENTS.md` and the old image address in `CHANGELOG.md`. Everything else points to `BlauerFasan`: links in the frontend (`+error.svelte`, `Modal.svelte`), CI badge in `README.md`, sample `Application` in `README.md` and the chart, `.github/CODEOWNERS` (`@BlauerFasan`), the status in `AGENTS.md`
- [x] `ci.yaml` and `release.yaml` run on `ubuntu-latest` (found 2026-12-06: the runner `ubuntu-20.04` no longer exists, the runs of `ci.yaml` after the merges of #10, #11 and #13 stay `queued`, original PR #146). A push to `main` builds the image. Done: run 47643097390 after the merge of #17 (`910ee93`), attempt 3 green on 2026-12-06, image `ghcr.io/blauerfasan/hajimari:main-910ee93`, digest `sha256:d36981295af854203036eb8ae035f8c3e5ac08097676c7f68386832dae142aec`. Attempts 1 and 2 failed with `denied: permission_denied: write_package` although the token had `Packages: write`, fixed by the human in the settings of the package. The arm64 build under QEMU takes about 12 minutes
- [x] The actions in `ci.yaml`, `release.yaml` and `release-chart.yaml` on their current major version, pinned to the commit SHA (original PRs #216 to #219 `docker/*`, #235 `checkout`, #221 `setup-helm`, #157 `chart-releaser`), `set-output` replaced by `$GITHUB_OUTPUT`, minimal `permissions:`. Done: `checkout` v7.0.1, `setup-qemu-action` v4.4.0, `setup-buildx-action` v4.4.1 (without the removed input `install`), `login-action` v4.8.0, `build-push-action` v7.4.0, `setup-helm` v5.1.0, `chart-releaser-action` v1.9.0, versions and SHAs from the GitHub API on 2026-12-06. `ci.yaml` and `release.yaml` with `contents: read` and `packages: write`, the permissions of `release-chart.yaml` follow in the next test. The runs on GitHub are checked after the merge
- [x] `release-chart.yaml` with `permissions: contents: write`: the chart release is created (found 2026-12-06: after the merge of #10 `403 Resource not accessible by integration` when creating `hajimari-helm-chart-2.1.0`). Done: run 47643097482 after the merge of #17 green, release `hajimari-helm-chart-2.2.0` with `hajimari-2.2.0.tgz`, version 2.2.0 in `index.yaml` on `gh-pages`
- [x] A **published GitHub release** (trigger of `release.yaml`: `release: published`, a tag alone is not enough) builds and publishes the image with HTTPRoute support, the digest of the image index and the digests of the platform manifests (`linux/amd64`, `linux/arm64`) are noted in the release. `image.tag` in `values.yaml` and `appVersion` in `Chart.yaml` name exactly this tag (fixed at `v0.3.1` today). Done: release [`v0.4.0`](https://github.com/BlauerFasan/hajimari/releases/tag/v0.4.0) on `3fe5e81`, run 47650104119, image index `sha256:56742d4717a00556ff20974fc2929e6f54d2a61c4d8a56c5c913f038bc153d8d` (also `:latest`), `linux/amd64` `sha256:31d166a44e290b4428e1c8eae344f943e01d03da83a97488258d278123ae9cb2`, `linux/arm64` `sha256:c399751ea2691f2b171a3761060cf502f430fa90aea996c9fbfcc35a7e2f0b8e`, read anonymously from GHCR and noted in the release. `image.tag` and `appVersion` `v0.4.0`, chart 2.2.1
- [x] `helm template` with the defaults: the Deployment references exactly `<new registry>/hajimari:<published tag>`. Done: `image: "ghcr.io/blauerfasan/hajimari:v0.4.0"`

## Block 11: Deployment in `home-ops`

👤 **Blocked:** after block 10. The change lives in the repo `home-ops` and goes through a branch and pull request of its own there.

**Decisions:**

- **Q** (2026-12-06, decided by the human): `home-ops` gets the chart as OCI artifact through an `OCIRepository`, like the other apps there. The chart repo on `gh-pages` is not reachable (GitHub Pages is off, `https://blauerfasan.github.io/hajimari/index.yaml` gives 404). `release-chart.yaml` additionally pushes the chart to `oci://ghcr.io/blauerfasan/charts` (`oci_registry_url` of `chart-releaser-action` v1.9.0), GitHub release and `index.yaml` stay.

**Goal:** Hajimari runs in the cluster again and shows the annotated HTTPRoutes.

**Scope:** only Hajimari itself and the annotations. Do not restructure other apps.

### Tests

- [ ] In the repo `hajimari` (decision Q): `release-chart.yaml` pushes the chart to `oci://ghcr.io/blauerfasan/charts` with `permissions: packages: write`, chart version bumped so that the workflow runs. After the merge `helm show chart oci://ghcr.io/blauerfasan/charts/hajimari --version <version>` works without login
- [ ] `home-ops/archive/hajimari/` is back under `kubernetes/apps/`, with our own chart and our own image (block 10), values taken from the archived HelmRelease
- [ ] Rendered from the values of the HelmRelease in `home-ops` (`helm template` with these values), the Deployment references exactly the published image with HTTPRoute support, as tag or digest (target state, does not yet prove what is running)
- [ ] Rollout awaited (`kubectl rollout status deploy/hajimari` successful). Only the **ready pods of the current ReplicaSet** of the Deployment are checked (selector of the Deployment plus `pod-template-hash` of the newest ReplicaSet), and in them only the **container `hajimari`**, not all pods and containers in the namespace
- [ ] The `imageID` of this container belongs to the published image, **matching the node's platform**: for amd64 and arm64 the release digest denotes the image index, the runtime may report the index digest or the digest of the platform manifest. Acceptance: architecture of the node (`.status.nodeInfo.architecture` of the node from `.spec.nodeName`), list the platform manifests of the index (for example `docker buildx imagetools inspect <image>@<index-digest>`), then the reported `imageID` is either the index digest or the digest of the manifest for `linux/<architecture>`. Any other digest counts as a failure. Record commands and output in the `home-ops` PR
- [ ] Run against the real cluster (moved from blocks 7 and 8 on 2026-12-06, decided by the human): the pod of the rollout has the RBAC from the chart (block 8), `/apps` of the running Hajimari shows the annotated HTTPRoutes with the correct URL (scheme from the Gateway listener, decisions C and H), no `forbidden` and no Gateway warning in the pod log. Show the output of `/apps` and the log. Read-only, as in the cluster
- [ ] After the rollout the page shows the routes with `hajimari.io/enable: "true"` with the correct URL, the routes with `"false"` not (create the list of expected apps from `home-ops` beforehand)
- [ ] 👤 The two routes with `hajimari.io/description` (`erp/odoo`, `services/it-tools`) use `hajimari.io/info`, which Hajimari knows. The human fixes this in `home-ops`, here it is only checked

## Block 12: Security updates of dependencies

**Goal:** `govulncheck` reports no reachable vulnerability, and `make check` fails again on any finding of it (decision J).

**Scope:** only the modules with reachable vulnerabilities, each raised to the lowest version that fixes them. No other updates. If a module cannot be raised without updating client-go or the Go version, stop and ask: decision E excludes a client-go update in this stage, the human decides.

**Decision:**

- **N** (2026-12-06): the fixed versions need a newer Go than `go 1.19` (`chi` v5.3.0: 1.23, `golang.org/x/text` v0.39.0: 1.25.0, `golang.org/x/net` v0.60.0: 1.26.0, from their `go.mod` on `proxy.golang.org`). Block 12 raises `go.mod` to `go 1.26.0` and the build image in the `Dockerfile` to Go 1.26, in a commit of its own before the module updates. client-go stays at 0.25.2 (decision E).

### Tests

- [x] `go.mod` with `go 1.26.0`, `Dockerfile` builds with Go 1.26 (decision N). `make check` green, the image builds (`docker build`), no other module changes
- [x] Request log without spoofable client IP (decided by the human on 2026-12-06): `chi` v5.3.0 does not fix `middleware.RealIP`, it only deprecates it (`SA1019` in `golangci-lint`), and `RealIP` still copies `X-Forwarded-For`, `X-Real-IP` and `True-Client-IP` into `r.RemoteAddr` unchecked. Only the request log reads `r.RemoteAddr`. `RealIP` is removed, a request with one of these headers logs the address of the direct peer. Commit `fix:` of its own with a changelog entry, before the update of `chi`
- [x] `github.com/go-chi/chi/v5` raised from v5.0.8 to at least v5.3.0 (GO-2026-5777, `X-Forwarded-For` spoofing in `middleware.RealIP`, used in `internal/handlers/handler.go:26`, and GO-2026-5775). `make check` green, the tests from block 4 unchanged
- [x] `golang.org/x/net` raised to at least v0.60.0 and `golang.org/x/text` to at least v0.39.0 (10 vulnerabilities, reached through client-go). `make check` green. Result: `x/net` v0.60.0, `x/text` v0.42.0, `x/sys` v0.48.0, `x/term` v0.46.0, the lowest versions `x/net` v0.60.0 allows (it requires `x/text` v0.42.0). client-go stays at 0.25.2
- [x] `govulncheck` reports no reachable vulnerability. The leading `-` before `govulncheck` in the `Makefile` is removed, so `make check` fails on any finding
- [x] Counter-check: run against the old `go.mod` and `go.sum` (`git stash` of the updates), `make check` exits with an error code (done with `go.mod` and `go.sum` of `7d80816`, before the module updates: `Your code is affected by 10 vulnerabilities from 2 modules.`, `make: *** [Makefile:59: check] Error 1`, exit code 2)
- [x] Changelog entry for the updates. `AGENTS.md` ("Status", "Definition of Done") no longer names the vulnerabilities

## Block 13: Dependency updates without migration

**Goal:** the dependencies that can be raised without a migration are current, so the runtime image published in block 10 contains no known vulnerability that can be fixed without a migration: neither in the Go binary, nor in the embedded frontend, nor in the Alpine packages. Node is only a build tool in the build stage, not part of the runtime image.

**Scope:** Go modules without client-go (decision E), frontend packages without a major jump, the base images in the `Dockerfile`. No SvelteKit, Svelte, Vite or TypeScript major (separate stage, "Later"), no client-go. Each line raises one dependency (or one group that only works together) to the version the line names, `make check` green, a commit `fix(deps):` of its own. If an update pulls client-go or needs a major jump of another package: stop and ask.

**Decision:**

- **O** (2026-12-06, review of the 51 open PRs in `toboshii/hajimari`, all recommendations accepted by the human): only updates without a migration now. The frontend migration (SvelteKit 2 or later, Svelte 5, Vite, TypeScript) is a separate stage afterwards, template `archiv/fork-2026-04` (decision I). All Go updates without client-go. Node in the build stage of the `Dockerfile`: 24 (LTS, the version of CI and of the local check). Base image: Alpine 3.25. Renovate runs as GitHub App (#15). Original PRs that are done or obsolete: #201 and #123 (block 12), #121, #131, #136, #237, #238 (workflows removed in #11), #128, #148, #204, #207, #254 (workflows removed in #15), #40 (favicon for the old `web/` structure, `frontend/static/favicon.png` exists).

### Tests

Go (each: `make check` green, `govulncheck` without finding):

- [x] `github.com/sirupsen/logrus` v1.9.2 → v1.9.3 (GO-2025-4188, original PR #212)
- [x] `golang.org/x/net` v0.60.0 → v0.62.0 (GO-2026-6866, GO-2026-6860, not reachable today). Afterwards GO-2025-4188, GO-2026-6866 and GO-2026-6860 no longer appear in `govulncheck -show verbose`. Every remaining finding is documented with module, version, reachable or not, and the reason it is deferred. A finding that is new since the review is classified, not only compared against this list. Result: `x/net` v0.62.0 (with `x/sys` v0.49.0, `x/term` v0.47.0, `x/text` v0.43.0 as `x/net` requires), remaining only GO-2025-3488 (`oauth2`) and GO-2024-2611 (`protobuf`), both on module level, not reachable, handled in the next two lines
- [x] `golang.org/x/oauth2` → v0.27.0 (GO-2025-3488, indirect through client-go, not reachable). Can be raised without a client-go update (trial on 2026-12-06: client-go stays at 0.25.2, `go vet` and all tests green, decided by the human: own line instead of deferring). Afterwards GO-2025-3488 no longer appears in `govulncheck -show verbose`
- [x] `google.golang.org/protobuf` → v1.33.0 (GO-2024-2611, indirect through client-go, not reachable), as the line above. Afterwards `govulncheck -show verbose` lists no finding
- [x] `github.com/go-chi/render` → v1.0.3 (#145): the API tests of `/startpage`, `/bookmarks` and `/apps` unchanged. Visible change: JSON responses send `Content-Type: application/json` instead of `application/json; charset=utf-8` (`responder.go` in render v1.0.3). Neither the tests nor the frontend read the header, JSON is UTF-8 by RFC 8259. Goes into the changelog entry of the block
- [x] `github.com/go-chi/cors` → v1.2.2 (#202): first a characterization test on the current version, a preflight request (`OPTIONS` with `Origin` and `Access-Control-Request-Method: PUT`) gets the same `Access-Control-Allow-*` headers as before (configuration in `internal/handlers/handler.go`), then the update with the test unchanged. Done: `internal/handlers/cors_test.go` (preflight, simple request, counter-check for a `chrome-extension://` origin), checked by mutation (`MaxAge` 600, `AllowedOrigins` `*`). Change in v1.2.2 (`cors.go`): an `OPTIONS` request with `Access-Control-Request-Method` but without an `Origin` header is no longer handled as a preflight, browsers always send `Origin`
- [x] `github.com/matoous/go-nanoid/v2` → v2.1.0 (#174): a new start page still gets an ID with 21 characters from `A-Za-z0-9_-`, the sample IDs from `memory.go` work. Done: characterization test `internal/stores/id_test.go` on v2.0.0 first (200 IDs each from the memory and the file store, checked by mutation with 20 characters), the sample IDs through `TestStartpageID_ValidNanoid_IsLoadedFromTheStore`. The library code is identical in v2.1.0, only its `go.mod` changes
- [x] `github.com/chi-middleware/logrus-logger` → v0.3.0 (#156): the request log keeps its fields (the test from block 12 for `remote_ip` unchanged). Done: characterization test `internal/handlers/requestlog_internal_test.go` on v0.2.0 first (level info, message, the field names and the values of `category`, `method`, `proto`, `remote_ip`, `status_code`, checked by mutation with the category `other`). v0.3.0 only adds `LoggerWithLevel`, `Logger` logs at info as before. `_source` is not in the entry the test hook sees, it is checked with `onrik/logrus` in the next line
- [x] `github.com/onrik/logrus` → v0.11.0 (#103): log lines keep `_source`. Done: characterization test `internal/log/log_test.go` on v0.9.0 first (the line of `log.New()` contains `_source="log/log_test.go:<line>"`, checked by mutation without the filename hook). `filename/filename.go` is identical in v0.11.0. The update also raises `github.com/pelletier/go-toml/v2` v2.0.5 → v2.0.8 (used by viper) and `github.com/tidwall/gjson` v1.14.3 → v1.14.4 as minimum versions, the configuration tests from block 4 stay green
- [x] `github.com/fsnotify/fsnotify` → v1.10.1 (#78) and `github.com/spf13/viper` → v1.21.0 (#98): the configuration tests from block 4 unchanged, a changed `config.yaml` is reloaded while the server runs (manual run, describe it). Done: characterization test `internal/config/golden_test.go` on viper v1.13.0 first (the complete `GetConfig()` of the defaults and of `config.yaml.example` as golden files in `internal/config/testdata/`, regenerate with `go test ./internal/config/ -update`, plus an environment variable overriding a key of the file). The golden files are unchanged after the update. viper now decodes with `github.com/go-viper/mapstructure/v2`, new indirect modules (`locafero`, `conc`, `go.yaml.in/yaml/v3`) and newer `afero`, `cast`, `pflag`, `gotenv`, `go-toml/v2`. client-go stays at 0.25.2. Manual run: binary with `MEMORY=true` and a copy of `config.yaml.example`, `title` changed to `Reloaded` while running, the log shows `Reloading config: …/config.yaml`, `/startpage/` returns `Reloaded` instead of `Hajimari`

Frontend, without a major jump (each: `make check` green):

- [x] `svelte` 3.50.1 → 3.59.2 (XSS, last version of Svelte 3). Run in the browser with `MEMORY=true`: apps, bookmarks, search, saving a start page of your own and the YAML editor of the settings work as before. Result: fixes GHSA-gw32-9rmw-qwww (XSS with `textarea bind:value`, high). Remaining for `svelte`, all moderate, fixed only in Svelte 4.2.19 or 5.x (frontend migration, decision O): GHSA-crpf-4hrx-3jrp, GHSA-f7gr-6p89-r883, GHSA-m56q-vw4c-c2cp, GHSA-phwv-c562-gvmh, GHSA-pr6f-5x2q-rwfp (SSR, with `adapter-static` only at build time without user data), GHSA-8266-84wp-wv5c (mXSS through HTML escaping), GHSA-rcqx-6q8c-2c42 (DOM clobbering, runtime in the browser). Svelte 3.59 adds the A11y rule `a11y-click-events-have-key-events`: the background of the settings modal is suppressed with a reason (Escape through `svelte:window` and the close link already close it). Browser run by the human on 2026-12-06: passed
- [x] `js-yaml` 4.1.0 → 4.3.2 (prototype pollution, #233, used in the YAML editor of the settings, `frontend/src/lib/Modal/Modal.svelte`). Run in the browser: open the settings, change a value in the YAML, save, reload: the value stays. Result: GHSA-mh29-5h37-fv8m, GHSA-h67p-54hq-rp68, GHSA-52cp-r559-cp3m, GHSA-5p4m-2wfm-xmqj, GHSA-2883-xcg3-v3hh gone, `js-yaml` no longer in `npm audit`. Browser run by the human on 2026-12-06: passed
- [x] `npm audit fix` without `--force`: only `package-lock.json` changes. Acceptance: the advisories with a fix without a major jump no longer appear in `npm audit`. Every remaining finding is documented in "Status" in `AGENTS.md` with package, version, build time or runtime (part of the embedded frontend or only of the build tooling) and the reason it is deferred (today expected: `@sveltejs/kit` with `devalue` and `cookie`, `vite`, `rollup`, `esbuild`, the chain of `svelte-preprocess`, all need the frontend migration). A finding that is new since the review is classified, not only compared against this list. Result: `brace-expansion`, `braces`, `micromatch`, `minimatch`, `nanoid`, `picomatch`, `postcss`, `source-map-js` gone (23 → 17 packages, high 12 → 6). New and classified: `@fastify/busboy` 2.1.1 (comes with `undici` 5.29.0, build tooling of SvelteKit), `svelte-hmr` (listed only through `svelte`). The build differs only in the build timestamp and the CommonJS wrapper of the `codemirror` chunk. Browser run of the YAML editor by the human on 2026-12-06: passed. The table of the remaining findings goes into `AGENTS.md` with the last line of the block
- [x] `tslib` 2.9.1 (#94), `@types/js-yaml` 4.0.9 (#153), `svelte-portal` 2.2.1 (#164), `@iconify/svelte` 3.1.6 (#125), `@fontsource/roboto` 5.3.0 (#139), `codemirror` 5.65.21 (#102, stays on 5, `.github/renovate/allowedVersions.json5`): run in the browser as above. Done in one step, `package.json` and lockfile only touch these six packages. Two `refactor:` commits before, each checked on the old versions first: `svelte-portal` 2.2.1 has an `exports` field without `./src/Portal.svelte`, `Modal.svelte` imports `portal` from `svelte-portal`. `@iconify/svelte` 3.1.6 types `icon` without `undefined`, `Search.svelte` renders the icon only when it is set (no icon before either, when `defaultSearchProvider` names no known provider). Browser run by the human on 2026-12-06: passed

Images (`Dockerfile`):

- [x] Runtime image `alpine` 3.17 → 3.25 (3.17 is end of life, #129) and build stage `node` 16 → 24: `docker build` succeeds, the container starts with `MEMORY=true` and a mounted `config.yaml`, `curl /apps` and `/startpage/` answer 200, the process runs as user `hajimari`. Done: `alpine:3.25` (3.25.0) and `node:24.13-alpine` (v24.13.1). `docker build` exit code 0 (the two known style warnings of the `Dockerfile`), container with `MEMORY=true` and `config.yaml` mounted read-only at `/config`: `/apps`, `/startpage/`, `/` 200, `tini` and `hajimari` run as `uid=100(hajimari)`
- [x] `github.com/go-chi/chi/v5` v5.3.0 → v5.4.0 (CVE-2026-114437, found by the image scan on 2026-12-06, not by `govulncheck`: `middleware.ClientIPFromXFF` trusts a proxy address in `X-Forwarded-For` without checking `r.RemoteAddr`. Hajimari does not use it, but the trusted-proxy variant under "Later" would). v5.4.0 needs Go 1.24. `make check` green, the tests of the request log and of CORS unchanged. Done: `make check` green, the handler tests unchanged, the container answers `/`, `/apps`, `/bookmarks`, `/startpage/`, a sample ID and `POST /startpage/` as before
- [x] The built runtime image is scanned for known vulnerabilities in the OS packages and the binary (scanner with a fixed version, run through `docker`, command and version in the `Makefile` or documented in `AGENTS.md`). Acceptance as for the audits below: no finding with a fix that block 13 can apply, every remaining finding documented. Done: `make image-scan` (Trivy v0.76.2 pinned by digest, the image as `docker save` tar without the docker socket, first every finding, then exit code 1 for findings with a fix). Result on 2026-12-06: Alpine 3.25.0 0, `usr/local/bin/hajimari` 0, after the update of `chi` to v5.4.0 (before: CVE-2026-114437). No remaining finding to document
- [x] Changelog entry for the updates. `AGENTS.md` ("Stack", "Status") names the new versions and the remaining findings of `govulncheck`, `npm audit` and the image scan, each with the reason it is deferred

## Later (not yet for "go")

- Spotify search in the defaults and in `config.yaml.example`: `searchUrl` starts with `hhttps://`
- `ingress.go`: a TLS entry without `hosts` leads to a crash (`Spec.TLS[0].Hosts[0]`)
- `crdapps.Populate`: with `instanceName` set, `Application`s are not filtered by `hajimari.io/instance` (the "instance filter" only builds the list again, without a filter). Ingresses are filtered. Intended or a bug? Decision of the human, before block 7 (HTTPRoutes get the Ingress rules)
- `StartpageCtx`: with an empty ID, `err.Error()` is called on `nil`
- `services/app.go`: cache and mutex as package variables, goroutine without end, interval fixed at 60 s (block 5 fixes the missing read lock)
- Stage of its own (decision O): frontend migration to a stable SvelteKit (2 or later) with Svelte 5, Vite, TypeScript, `svelte-check`, `svelte-preprocess`, `@sveltejs/adapter-static`, `@iconify/svelte` 5, `codemirror` 6 (original PRs #75, #99, #124, #138, #176, #179, #180, #190, #199, #236, #252). Fixes the remaining `npm audit` findings. An unreviewed earlier attempt lives on `archiv/fork-2026-04` (decision I, SvelteKit 2.8.3, Svelte 4), only as a template, do not adopt it unreviewed
- Update client-go (original PR #81, `k8s.io/*` v0.37), afterwards `golang.org/x/oauth2` and `google.golang.org/protobuf` without known vulnerabilities (decision E). Go 1.27 for the build image (original PR #123 names 1.27.4)
- Horizontal scrollbar in Chrome (original issue #88, PR #101): `width: 100vw` on `html` and `body` in `frontend/src/app.css:41` includes the width of the vertical scrollbar. First a check in the browser (Chrome and Firefox, with many apps and long URLs), then `100%` as in #101
- Tests for the frontend (Vitest)
- Raise the Helm library `common` from 0.2.2 to the current major version (5.x), adjust values, transition for existing installations
- Add `agent-docs/`, `.claude/`, `plan.md` to `.dockerignore`
- More Gateway API routes (GRPCRoute, TLSRoute)
- Consider `backendRefs` into other namespaces with ReferenceGrant for the status
- Only show routes of certain Gateways (for example only `envoy-internal`)
- Ingress and HTTPRoute for the same app: detect duplicate entries
- Update the Kubernetes libraries, afterwards possibly a typed Gateway API client instead of the dynamic one
- `handlers/apps.go` (found 2026-12-06, from reading the code, not yet proven by a test): `copy` of the cached groups is shallow, so `append` to `kubeApps[i].Apps` can write into the backing array of the cache. Two concurrent `GET /apps` would race there. First a test that fails with `go test -race`
- `handlers/apps.go` (found 2026-12-06, not yet proven by a test): the merge of the custom apps removes entries from `customApps` while ranging over it, custom groups can be skipped or handled twice
- `handlers/apps.go` (found 2026-12-06, not yet proven by a test): after an error from the custom apps the handler renders the error and then still the list (missing `return`)
- `watch` instead of polling every 60 s
- `make check` fails sporadically with a data race in the log hook `onrik/logrus/filename` (found 2026-12-06 in block 10, 1 of 5 runs of `go test -race ./internal/handlers/` on `ff21193`): `Hook.Fire` writes to a package variable and `entry.Logger.Formatter` without a lock, triggered by the background cache updater in `services/app.go` logging at the same time as a test. Fix or replace the hook
- Discord links in `README.md`, `+error.svelte` and `Modal.svelte` still point to the Discord of the original (`discord.gg/HWGZSWJsA8`, found 2026-12-06 in block 10). Keep, remove or replace: decision of the human
- `ci.yaml` and `release.yaml` build with `driver-opts: image=moby/buildkit:master`, an unstable BuildKit build (found 2026-12-06 in block 10). Pin a released BuildKit version or use the default of `setup-buildx-action`
- `release-chart.yaml` installs Helm `v3.6.3` (2021, found 2026-12-06 in block 10). Raise to a current Helm 3 release
- The arm64 image is built under QEMU emulation, the Go build alone takes about 12 minutes (run 47643097390). Build with `--platform=$BUILDPLATFORM` in the `Dockerfile` and let Go cross-compile with `GOOS` and `GOARCH`
- Real client IP in the request log behind a proxy (found 2026-12-06 in block 12): chi's `ClientIPFromXFFTrustedProxies` with a new setting for the proxy address ranges (default: none, so behavior as after block 12), the request log reads the IP from `GetClientIP` instead of `r.RemoteAddr`. New key: default in `SetDefaults`, `config.yaml.example`, chart
