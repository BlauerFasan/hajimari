# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Changed

- Helm chart 2.2.1 uses the image `ghcr.io/blauerfasan/hajimari:v0.4.0` by default, the first release under the new address.
- From Helm chart 2.2.2 the chart is also published as OCI artifact: `oci://ghcr.io/blauerfasan/charts/hajimari`.

## [0.4.0] - 2026-12-06

### Added

- Apps are also discovered from Gateway API HTTPRoutes (`gateway.networking.k8s.io/v1`), with the same `hajimari.io/*` annotations, filters and `namespaceSelector` as Ingresses. **With `defaultEnable: true`, every HTTPRoute without `hajimari.io/enable: "false"` now appears.** Set `hajimari.io/enable: "false"` on routes that should stay hidden.
- Helm chart 2.1.0: the ClusterRole allows `get` and `list` on `httproutes` and `gateways` (`gateway.networking.k8s.io`), so Hajimari can read the routes and the listeners of their Gateways. Nothing else changes in the RBAC.

### Changed

- The image is published as `ghcr.io/blauerfasan/hajimari` instead of `ghcr.io/toboshii/hajimari`. Helm chart 2.2.0 uses the new image by default and points to `github.com/BlauerFasan/hajimari`. If you set `image.repository` yourself, change it to the new address.
- The image is built with Go 1.26 instead of 1.20, needed for the dependency updates below.
- The runtime image is based on Alpine 3.25 instead of 3.17 (end of life), the frontend is built with Node 24 instead of 16.
- JSON responses of the API send `Content-Type: application/json` instead of `application/json; charset=utf-8` (`github.com/go-chi/render` v1.0.3). JSON is always UTF-8, the frontend does not read the header.

### Fixed

- Dependencies with known vulnerabilities are updated: `github.com/go-chi/chi/v5` v5.3.0 (GO-2026-5777, GO-2026-5775), `golang.org/x/net` v0.60.0 and `golang.org/x/text` v0.42.0. `govulncheck` reports no reachable vulnerability anymore.
- More dependency updates with known vulnerabilities: `github.com/sirupsen/logrus` v1.9.3, `golang.org/x/net` v0.62.0, `golang.org/x/oauth2` v0.27.0, `google.golang.org/protobuf` v1.33.0, `github.com/go-chi/chi/v5` v5.4.0, in the frontend `svelte` 3.59.2, `js-yaml` 4.3.2 and the fixes of `npm audit fix` without major updates. The remaining `npm audit` findings need the migration to a newer SvelteKit and are listed in `AGENTS.md`.
- Further updates without a major jump: `github.com/go-chi/render` v1.0.3, `github.com/go-chi/cors` v1.2.2, `github.com/matoous/go-nanoid/v2` v2.1.0, `github.com/chi-middleware/logrus-logger` v0.3.0, `github.com/onrik/logrus` v0.11.0, `github.com/spf13/viper` v1.21.0, `github.com/fsnotify/fsnotify` v1.10.1, in the frontend `tslib`, `@types/js-yaml`, `svelte-portal`, `@iconify/svelte`, `@fontsource/roboto`, `codemirror` (stays on 5).
- The GitHub links on the error page and in the footer of the settings, and the sample `Application` of the chart, point to the maintained repo `github.com/BlauerFasan/hajimari` instead of the original, which no longer takes issues.
- Client headers (`X-Forwarded-For`, `X-Real-IP`, `True-Client-IP`) no longer change the remote IP in the request log. Before, any client could write an arbitrary IP into the log with such a header (GO-2026-5777). Behind a proxy such as Envoy the log now shows the address of the proxy instead of the browser, the proxy's own access log has the client IP.
- An error while reading one source of apps no longer hides the others: if listing the Ingresses or the `Application`s fails, `/apps` still shows the apps of the other source and the custom apps. Before, a failing Ingress list removed all Kubernetes apps, and a failing `Application` list crashed Hajimari. The error is logged with the source and the namespace.
- With `instanceName` set, an error while listing Ingresses or `Application`s is no longer lost: the instance filter no longer overwrites it, so it appears in the log.
- The share of ready replicas (`replicas.pctReady`) is no longer rounded to 0 or 100 %: 2 of 3 ready endpoints now show 67 % instead of 100 %.
- The cache of the Kubernetes apps is read under a read lock. Before, a request to `/apps` could read the cache while the update every 60 s replaced it.
- `/startpage/<id>` only accepts IDs in the format Hajimari creates (21 characters from `A-Za-z0-9_-`). Any other ID, for example with `..` or `/`, gets 404 and no longer reaches the file store, which builds the file path from it.
- Without a readable Kubernetes configuration Hajimari no longer crashes at startup: it serves the start page, the bookmarks and the custom apps, and logs why the Kubernetes apps are missing.
- If a stored start page cannot be merged with the configuration (for example because of a value JSON cannot represent, such as `.inf`), `/startpage/<id>` answers 500 with an error that names the start page, and the error is logged. Before, the error was swallowed.
- Errors while writing an API response or closing a frontend file are logged instead of silently ignored.
- The replica status of an app no longer depends on the app before it. Before, once an Ingress without endpoints was listed, all following apps showed 0 of 0 replicas, even when they were ready.
- An endpoint without a ready condition no longer crashes the replica status. As the Kubernetes API defines, it counts as ready.
- Apps of the same group from different sources (Ingress, HTTPRoute, `Application`) appear in one group, in the order Ingress, HTTPRoute, `Application`. Before, an Ingress and an `Application` with the same group showed two groups of that name.
