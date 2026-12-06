# Project-specific checks

Adds what applies only to this project to the general checklists (`impact-analysis-checklist.md`, `plan-review-checklist.md`, `pr-review-checklist.md`) and the skill `issue-plan`.

## Impact areas

Every plan states per area "changed", "not affected (why)" or "needs follow-up":

**App discovery (Ingress, HTTPRoute and Gateway, CRD, custom apps), configuration (`config.yaml`, defaults), API (`/apps`, `/bookmarks`, `/startpage`), saved start pages (`/data`), frontend, Helm chart (values, templates, CRD, RBAC), image and CI, docs (`README.md`, chart README, `config.yaml.example`).**

## Impact

Additional questions to `impact-analysis-checklist.md`:

- **Existing installations:** does an existing `config.yaml` keep working unchanged? After the update, do the same apps appear as before (filters `enable` and `instance`, namespace selection)?
- **Saved start pages:** can YAML files in `/data` from the previous version still be read and written back unchanged? The format has lowercase keys without separators (`lighttheme`, `showappgroups`), because `models.Startpage` has no `yaml` tags. Adding `yaml` tags breaks saved start pages. Test: `internal/stores/file_test.go` with `testdata/startpage.yaml`.
- **Helm:** do existing values keep working unchanged? Chart version bumped? Does the CRD change (then `helm upgrade` alone is not enough, Helm does not update CRDs)?
- **RBAC:** does the change need new permissions in the cluster? If so: justify, keep minimal, ADR.
- **Load on the Kubernetes API server:** new list or watch calls, shorter intervals, calls per request instead of from the cache?
- **Publicly visible:** Hajimari has no login. What does the change make visible or changeable for everyone?
- **Hot reload:** does a configuration change take effect without a restart (viper `WatchConfig`), or only at startup?

## Typical causes

Common causes of bugs in this project, for the skill `issue-plan`:

- **Annotation or filter:** an app is missing because `defaultEnable`, `hajimari.io/enable` or `hajimari.io/instance` do not fit together (`internal/hajimari/ingressapps/filters.go`), or because the namespace is not in `namespaceSelector`.
- **HTTPRoute missing or URL wrong:** HTTPRoute CRD not installed, route in a namespace outside `namespaceSelector`, RBAC without `httproutes` or `gateways`, `sectionName` points to a listener that does not exist, wildcard hostname without `hajimari.io/url`.
- **Unknown annotation:** `hajimari.io/description` does not exist, `hajimari.io/info` is meant. Typos in annotations are silently ignored.
- **URL wrong:** order `hajimari.io/url` → TLS host → rule host, only the first rule and the first path count (`internal/kube/wrappers/ingress.go`).
- **Apps of one source missing:** listing that source failed (RBAC, CRD missing, API server). The other sources still appear. The log names source, namespace and cause (`Could not read all Ingress apps …`, `Could not read all HTTPRoute apps …`, `Could not read all Application apps …`). If several namespaces fail, only the last error per source is logged.
- **All Kubernetes apps missing, custom apps there:** no readable Kubernetes configuration (not in a cluster, `KUBECONFIG` missing or unreadable, log `Kubernetes apps are not shown: …`), or the namespace selection failed (log `An error occurred while populating namespaces`).
- **`Application` appears despite `instanceName`:** `Application`s are not filtered by `hajimari.io/instance` (`plan.md`, "Later").
- **Start page 404 although the file exists:** the ID is not 21 characters from `A-Za-z0-9_-`, `isValidStartpageID` rejects it before the store (`internal/handlers/startpage.go`).
- **Start page 500:** merging configuration and start page failed, for example a value JSON cannot represent (`.inf`) in a stored YAML file. The error names the start page ID (decision M).
- **Stale state:** the Kubernetes apps come from a cache reloaded every 60 s (`internal/services/app.go`). Changes in the cluster appear with a delay.
- **Error swallowed:** many errors are only logged and not returned, for example render errors of a response that was already started (`renderResponse`).
- **Configuration:** viper reads keys case-insensitively. A typo in `config.yaml` silently falls back to the default.
- **Frontend and API out of sync:** field names in `internal/models` (JSON tags) and in the Svelte components diverge.
- **Gateway missing in a test with the dynamic fake client:** the fake guesses the resource from the kind and turns `Gateway` into `gatewaies`. Objects passed to `NewSimpleDynamicClientWithCustomListKinds` are therefore not found under `gateways`. Add Gateways with `client.Tracker().Create(gatewayResource, …)` (see `listApps` in `internal/hajimari/httprouteapps/apps_test.go`).
- **Embed:** `go build` or `go vet` fail with `pattern all:build: no matching files found` when the frontend is not built.
- **Chart:** the bjw-s library `common` is old (0.2.2) and comes from `https://bjw-s-labs.github.io/helm-charts` (the old `bjw-s.github.io` address returns 404). `helm dependency build` fails with "no repository definition" once a local `Chart.lock` exists, `make chart-check` therefore uses `helm dependency update`.

## Plan review

Additional items to `plan-review-checklist.md`:

- Does a change to existing code start with characterization tests that capture today's behavior?
- New configuration keys: default in `SetDefaults`, entry in `config.yaml.example`, in the chart (`values.yaml`, ConfigMap) and in the docs?
- Changed API fields: frontend updated in the same plan?
- Chart changed: chart version, `README.md.gotmpl`, `ct lint`?

## PR review

Additional items to `pr-review-checklist.md`, sections B to D:

- **B:** do configuration keys, annotations, Helm values and API fields stay backward compatible? If not: transition and changelog?
- **B:** new code with dependencies through the constructor instead of package variables and global viper?
- **C:** Ingress without rules, without TLS, without path, with an empty annotation, with several instances in `hajimari.io/instance`?
- **C:** errors returned instead of only logged? logrus with `Errorf` instead of `Error` with placeholders?
- **D:** new endpoints: what can strangers read or change with them? Is input from the URL or body used in file paths?
- **D:** RBAC in the chart unchanged at `get` and `list`? New fields in the API that expose cluster internals?

## Typical mistakes in code

- ❌ **Input as file path:** `fmt.Sprintf("/data/%s.yaml", id)` with an ID from the URL. ✅ Check the ID against the expected format (nanoid: `[A-Za-z0-9_-]{21}`), otherwise 404.
- ❌ **Only logging errors:** `logger.Error("Could not unmarshall object: %s/", name, namespace)` and carrying on. ✅ Return the error, or skip the entry deliberately and say so in the log with `Errorf` and all placeholders.
- ❌ **Global state:** package variables for cache and mutex, goroutine in the constructor. ✅ State in the service object, interval and clock as parameters, goroutine stoppable with `context`.
- ❌ **viper directly in code:** `viper.GetBool("memory")` deep in a handler. ✅ Read the configuration once and pass it as a value.
- ❌ **Index without check:** `Spec.TLS[0].Hosts[0]` without checking whether `Hosts` is empty. ✅ Check the length, test for the empty case.
