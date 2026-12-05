# ADR 0003: Apps aus HTTPRoutes der Gateway API

- **Status:** angenommen
- **Datum:** 2026-12-05

## Kontext

Hajimari findet Apps nur über Ingresses und die eigene CRD `Application`. Der eigene Cluster (`home-ops`) ist von Traefik-Ingress auf Envoy Gateway umgestellt: 25 HTTPRoutes tragen Annotationen `hajimari.io/*`, es gibt noch einen Ingress. Hajimari zeigt dort fast nichts mehr an und liegt deshalb im Archiv. Im Original ist derselbe Wunsch offen ([toboshii/hajimari#163](https://github.com/toboshii/hajimari/issues/163)).

Eine HTTPRoute ([Spezifikation v1](https://gateway-api.sigs.k8s.io/reference/api-types/httproute/)) enthält Hostnamen, Pfade und Ziel-Services, aber nicht, ob der Zugang über HTTPS läuft. Das steht im Listener des Gateways, an den die Route über `parentRefs` und `sectionName` gebunden ist. Die Kubernetes-Bibliotheken im Projekt sind alt (client-go 0.25), das Modul `sigs.k8s.io/gateway-api` würde ein Update erzwingen.

## Entscheid

1. Hajimari liest **HTTPRoutes aus `gateway.networking.k8s.io/v1`** in den gewählten Namespaces und behandelt sie wie Ingresses: dieselben Annotationen, dieselben Filter (`enable`, `instance`), derselbe Replica-Status über die Services in `backendRefs`.
2. **URL:** `hajimari.io/url`, sonst Schema aus dem Protokoll des Listeners (`HTTPS` → `https://`, `HTTP` → `http://`), erster Hostname der Route, erster Pfad. Ohne `sectionName` zählen nur Listener, deren Hostname zur Route passt, mit `HTTPS` vor `HTTP`. Ist der Gateway nicht lesbar oder passt kein Listener, gilt `https://`.

   *Nachtrag 2026-12-05:* Regel ohne `sectionName` präzisiert nach externem Review (Entscheid H in `plan.md`). Der Listener muss zu dem Hostnamen passen, der in die URL kommt (der erste der Route), nicht zu irgendeinem Hostnamen der Route.
3. **Automatisch:** Gesucht wird immer. Fehlt die CRD, ist das kein Fehler. Es gibt keine neue Einstellung.
4. **Dynamischer Client** mit eigenen kleinen Typen, wie bei `Application`. Kein neues Modul, kein Update der Kubernetes-Bibliotheken dafür.
5. **RBAC** im Chart erweitert um `get` und `list` auf `httproutes` und `gateways` in `gateway.networking.k8s.io`. Weiterhin nur lesend.
6. **Fehler einer Quelle verdrängen die anderen nicht:** Ingress-, HTTPRoute- und `Application`-Apps erscheinen unabhängig voneinander.
7. **Gruppen gleichen Namens** aus verschiedenen Quellen werden zu einer Gruppe zusammengeführt.

## Folgen

- Bestehende Installationen mit `defaultEnable: true` und HTTPRoutes zeigen nach dem Update zusätzliche Apps. Das steht im Changelog.
- Hajimari kann zusätzlich Gateways im ganzen Cluster lesen. Gateways enthalten Hostnamen und Namen von TLS-Secrets, aber nicht deren Inhalt.
- Nur HTTPRoute. GRPCRoute, TLSRoute, Routen in andere Namespaces (ReferenceGrant) und eine Auswahl nach Gateway sind zurückgestellt (`plan.md`, «Später»).
- Verworfen: immer `https://` ohne Gateway zu lesen (falsch für reine HTTP-Listener), Einstellung mit Standard «aus» (das Ziel wäre ohne zusätzliche Konfiguration nicht erreicht), typisierter Client (erzwingt das Update der Kubernetes-Bibliotheken in dieser Etappe).
