# ADR 0003: Apps from Gateway API HTTPRoutes

- **Status:** accepted
- **Date:** 2026-12-05

## Context

Hajimari discovers apps only through Ingresses and its own CRD `Application`. Our own cluster (`home-ops`) has moved from Traefik Ingress to Envoy Gateway: 25 HTTPRoutes carry `hajimari.io/*` annotations, one Ingress is left. Hajimari shows almost nothing there anymore and has therefore been archived. The same request is open in the original ([toboshii/hajimari#163](https://github.com/toboshii/hajimari/issues/163)).

An HTTPRoute ([specification v1](https://gateway-api.sigs.k8s.io/reference/api-types/httproute/)) contains hostnames, paths and target services, but not whether access goes through HTTPS. That is in the listener of the Gateway the route is bound to through `parentRefs` and `sectionName`. The Kubernetes libraries in the project are old (client-go 0.25), the module `sigs.k8s.io/gateway-api` would force an update.

## Decision

1. Hajimari reads **HTTPRoutes from `gateway.networking.k8s.io/v1`** in the selected namespaces and treats them like Ingresses: the same annotations, the same filters (`enable`, `instance`), the same replica status through the services in `backendRefs`.
2. **URL:** `hajimari.io/url`, otherwise the scheme from the listener protocol (`HTTPS` → `https://`, `HTTP` → `http://`), the first hostname of the route, the first path. Without `sectionName` only listeners whose hostname matches the route count, with `HTTPS` before `HTTP`. If the Gateway cannot be read or no listener matches, `https://` applies.

   *Addendum 2026-12-05:* rule without `sectionName` clarified after external review (decision H in `plan.md`). The listener must match the hostname that goes into the URL (the first one of the route), not any hostname of the route.
3. **Automatic:** discovery always runs. A missing CRD is not an error. There is no new setting.
4. **Dynamic client** with small types of our own, as for `Application`. No new module, no update of the Kubernetes libraries for this.
5. **RBAC** in the chart extended by `get` and `list` on `httproutes` and `gateways` in `gateway.networking.k8s.io`. Still read-only.
6. **An error in one source does not suppress the others:** Ingress, HTTPRoute and `Application` apps appear independently of each other.
7. **Groups with the same name** from different sources are merged into one group.

## Consequences

- Existing installations with `defaultEnable: true` and HTTPRoutes show additional apps after the update. This goes into the changelog.
- Hajimari can additionally read Gateways in the whole cluster. Gateways contain hostnames and names of TLS secrets, but not their content.
- HTTPRoute only. GRPCRoute, TLSRoute, routes into other namespaces (ReferenceGrant) and a selection by Gateway are deferred (`plan.md`, "Later").
- Rejected: always `https://` without reading the Gateway (wrong for plain HTTP listeners), a setting defaulting to "off" (the goal would not be reached without extra configuration), typed client (forces the update of the Kubernetes libraries in this stage).

## Addendum 2026-12-05 (translation)

Translated from German to English together with all other documents in the repo. The content is unchanged.
