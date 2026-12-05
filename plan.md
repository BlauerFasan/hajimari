# Plan: Etappe 1, Apps aus der Gateway API (HTTPRoute)

Testliste für den Ablauf «go» (`agent-docs/arbeitsweise.md`). Bei «go» den **ersten nicht abgehakten Test** im ersten offenen Block umsetzen, nur diesen, dann stoppen. Der Mensch committet. Ist ein Block durch einen Schritt des Menschen blockiert (markiert mit 👤), geht «go» zum nächsten Block weiter. Aufbau und Pflege: `agent-docs/plan-und-adr.md`.

Quellen: `AGENTS.md` («Ziel», «Stand», «Fachliche Kernregeln»), ADR 0002, ADR 0003 (Entwurf), `README.md`, `config.yaml.example`, [HTTPRoute v1](https://gateway-api.sigs.k8s.io/reference/api-types/httproute/), Wunsch im Original: [toboshii/hajimari#163](https://github.com/toboshii/hajimari/issues/163).

**Ziel der Etappe:** Hajimari findet Apps auch über HTTPRoutes der Gateway API (bei uns Envoy Gateway), mit denselben Annotationen `hajimari.io/*` wie bei Ingresses, und läuft damit wieder im eigenen Cluster (`home-ops`). Heute liegt Hajimari dort im Archiv, weil die Apps nach dem Wechsel von Traefik-Ingress auf Envoy Gateway nur noch HTTPRoutes haben (25 mit Annotationen, ein Ingress).

**Grenze der Etappe:** Nur `HTTPRoute` aus `gateway.networking.k8s.io/v1`. Kein GRPCRoute, TLSRoute oder TCPRoute, kein Update der Kubernetes-Bibliotheken, keine neuen Funktionen in der Oberfläche.

**Entscheide der Etappe:**

- **C** (2026-12-05): Ohne `hajimari.io/url` kommt das Schema (`https://` oder `http://`) aus dem Listener des Gateways, auf den der `parentRef` zeigt (`sectionName`). Hajimari liest dafür Gateways (`get`, `list`). Ist der Gateway nicht lesbar, gilt `https://`, mit Warnung im Log.
- **D** (2026-12-05): HTTPRoutes werden automatisch gesucht, wenn die CRD im Cluster existiert. Keine neue Einstellung. Fehlt die CRD, wird das ohne Fehler übersprungen. Für bestehende Installationen mit `defaultEnable: true` erscheinen nach dem Update alle HTTPRoutes ohne `hajimari.io/enable: "false"`, das steht im Changelog.
- **E** (2026-12-05): HTTPRoutes und Gateways werden über den dynamischen Client gelesen, wie heute die CRD-Apps, mit eigenen kleinen Typen. Keine neue Abhängigkeit, kein Update von client-go in dieser Etappe.
- **F** (2026-12-05): Die Etappe endet erst mit Hajimari im Einsatz in `home-ops`: eigenes Image in eigener Registry, Chart mit erweitertem RBAC, Hajimari aus `archive/` zurück.

## Übersicht

| # | Block | Bezug | Stand |
| --- | --- | --- | --- |
| 1 | Bekannte Befunde beheben (`go vet`, `svelte-check`) | AGENTS.md «Stand» | offen |
| 2 | Prüfbefehl `make check` | AGENTS.md «Definition of Done» | offen |
| 3 | Helm-Chart wieder baubar | AGENTS.md «Stand» | offen, Entscheid A gefallen |
| 4 | Charakterisierungstests Backend | ADR 0002 | offen |
| 5 | Filter, Replica-Status und Gruppen unabhängig vom Ingress (Tidy First) | Vorbereitung für 6 | offen |
| 6 | HTTPRoutes als Apps | Ziel, Entscheide C, D, E | offen |
| 7 | Chart: RBAC für HTTPRoutes und Gateways | Ziel, ADR 0003 | offen |
| 8 | CI für Pull Requests | ADR 0001 | 👤 GitHub-Remote fehlt |
| 9 | Eigener Namespace (Modul, Image, Chart) | ADR 0002, Entscheid F | 👤 Repo-Adresse und Registry fehlen |
| 10 | Einsatz in `home-ops` | Entscheid F | 👤 nach 9, Änderung im Repo `home-ops` |

**Reihenfolge:** 1 und 2 zuerst, damit jeder weitere Schritt mit `make check` geprüft werden kann. 4 vor 5, weil 5 die getesteten Teile umbaut. 5 vor 6. 8 und 9 können parallel laufen, sobald der Remote existiert. 10 zuletzt.

## Block 1: Bekannte Befunde beheben

**Ziel:** `go vet`, `go test` und `svelte-check` laufen ohne Befund, damit ein neuer Befund sofort auffällt.

**Grenze:** Keine Verhaltensänderung, keine Updates von Abhängigkeiten. Nur die gemeldeten Stellen. Commits als `fix:` (Log-Aufruf) und `refactor:` oder `fix:` (Typen im Frontend), getrennt.

### Tests

- [ ] `go vet ./...` ohne Befund: Die Meldung beim Dekodieren einer `Application` in `internal/hajimari/crdapps/apps.go:72` nennt Namespace und Name mit `Errorf`
- [ ] `go test ./...` endet mit 0 (noch ohne eigene Tests)
- [ ] `npm run check --prefix frontend/` ohne Fehler (heute 16). Die API-Typen stehen dafür an einer Stelle, nicht in jeder Komponente
- [ ] Gegenprobe Frontend: `npm run build` erfolgreich, und im Browser zeigen Apps, Lesezeichen, Suche und das Speichern einer eigenen Startseite dasselbe wie vorher (mit `MEMORY=true`, Durchlauf beschreiben)

## Block 2: Prüfbefehl `make check`

**Ziel:** Ein Befehl prüft alles, was lokal ohne Cluster prüfbar ist, und endet mit Fehlercode bei jedem Befund.

**Grenze:** Kein Lint des Charts (Block 3), keine CI (Block 8).

**Entscheide:**

- **B** (2026-12-05): `golangci-lint` und `govulncheck` gehören zu `make check`. Aufruf über `go run <modul>@<version>` mit fester Version im `Makefile`, damit keine lokale Installation nötig ist.

### Tests

- [ ] `make check` baut das Frontend und führt `gofmt -l -s`, `go vet ./...`, `go test -cover ./...` und `npm run check` aus. Auf dem Stand nach Block 1 endet es mit 0
- [ ] `make check` führt zusätzlich `golangci-lint` und `govulncheck` aus, beide mit fester Version im `Makefile` (Entscheid B). Bestehende Befunde dieser beiden Werkzeuge werden vorher gemeldet und vom Menschen eingeordnet, nicht stillschweigend behoben oder abgeschaltet
- [ ] Gegenprobe: Eine falsch formatierte Go-Datei lässt `make check` mit Fehlercode enden, und die Ausgabe nennt die Datei
- [ ] Gegenprobe: Ein fehlschlagender Go-Test lässt `make check` mit Fehlercode enden
- [ ] Gegenprobe: Ein Typfehler in einer Svelte-Komponente lässt `make check` mit Fehlercode enden
- [ ] `AGENTS.md` («Stand», «Definition of Done») nennt `make check` statt der Befehlsfolge, die bekannten Befunde sind gestrichen

## Block 3: Helm-Chart wieder baubar

**Ziel:** `helm lint` und `helm template` laufen wieder, damit Änderungen am Chart prüfbar sind.

**Grenze:** Keine neuen Funktionen im Chart, gerenderte Manifeste bleiben inhaltlich gleich.

**Entscheide:**

- **A** (2026-12-05): Die Library `common` 0.2.2 kommt neu von `https://bjw-s-labs.github.io/helm-charts`, nur die Adresse in `Chart.yaml` ändert sich. Grundlage, Prüfung vom 2026-12-05:
  - `https://bjw-s.github.io/helm-charts` liefert 404. GitHub leitet `bjw-s/helm-charts` dauerhaft (301) auf `bjw-s-labs/helm-charts` um: Das Repo wurde umbenannt.
  - `https://bjw-s-labs.github.io/helm-charts` führt `common` in 74 Versionen, darunter 0.2.2 (`library/common-0.2.2.tgz`, SHA-256 `f6291e195750b25c0d49ca611c9b61835bf683d61d3419e3a3cbc149dd5f11c0`). Das Paket nennt denselben Maintainer (`bjw-s`).
  - Über OCI (`ghcr.io/bjw-s/helm/common`, `ghcr.io/bjw-s-labs/helm/common`) kam anonym nur 403 zurück, nicht weiter verfolgt.
  - Probe mit geänderter `repository`-Zeile in einer Kopie: `helm dependency build`, `helm lint` (0 Fehler) und `helm template` laufen, die ClusterRole bleibt bei `get` und `list`.
  - Ein Wechsel auf eine neuere Major-Version (heute 5.x) ändert die Values und ist ein eigener Punkt unter «Später».

### Tests

- [ ] `helm dependency build charts/hajimari` lädt `common` 0.2.2 aus der Quelle nach Entscheid A, die Prüfsumme stimmt mit der in Entscheid A überein
- [ ] `helm lint charts/hajimari` ohne Fehler
- [ ] `helm template` mit `charts/hajimari/ci/ct-values.yaml` erzeugt Deployment, Service, ServiceAccount, Ingress, PersistentVolumeClaim, ConfigMap, die CRD `applications.hajimari.io`, ClusterRoleBinding und eine ClusterRole nur mit `get` und `list`
- [ ] `make chart-check` führt die drei Schritte aus und endet bei einem Fehler mit Fehlercode

## Block 4: Charakterisierungstests Backend

**Ziel:** Das heutige Verhalten der App-Erkennung, der Konfiguration und der Startseiten ist mit Tests festgehalten, bevor etwas daran geändert wird (ADR 0002).

**Grenze:** Tests halten fest, was heute passiert, auch wo es fragwürdig ist. Kein Produktionscode ändert sich, ausser kleinen `refactor:`-Schritten, die Testbarkeit herstellen (zum Beispiel eine Funktion exportieren). Fehler, die dabei auffallen, kommen unter «Später». Tests nach `agent-docs/testing-grundsaetze.md`, Kubernetes nur mit Fake-Clients.

### Tests

Filter (`internal/hajimari/ingressapps/filters.go`):

- [ ] `defaultEnable: false`, Ingress ohne `hajimari.io/enable`: nicht angezeigt
- [ ] `defaultEnable: false`, `hajimari.io/enable: "true"`: angezeigt
- [ ] Gegenprobe: `defaultEnable: false`, `hajimari.io/enable: "True"`: nicht angezeigt (heute nur genau `"true"`)
- [ ] `defaultEnable: true`, Ingress ohne Annotation: angezeigt. Mit `hajimari.io/enable: "false"`: nicht angezeigt
- [ ] `instanceName: a`, `hajimari.io/instance: "a,b"`: angezeigt. `"b"`: nicht angezeigt. Ohne Annotation: nicht angezeigt
- [ ] Gegenprobe: `instanceName: a`, `hajimari.io/instance: "ab"`: nicht angezeigt (ganzer Eintrag, kein Teilstring)

Ingress zu App (`internal/kube/wrappers/ingress.go`):

- [ ] `hajimari.io/url: "https://x.example/pfad"`: URL ist genau diese
- [ ] `hajimari.io/url` ungültig (`"kein url"`): URL ist leer
- [ ] TLS-Host `a.example`, Rule-Pfad `/app/`: URL ist `https://a.example/app`
- [ ] Ohne TLS, Rule-Host `b.example`, ohne Pfad: URL ist `http://b.example`
- [ ] Ohne Rules und ohne `hajimari.io/url`: URL ist leer
- [ ] Name: `hajimari.io/appName` vor Ingress-Name. Gruppe: `hajimari.io/group` vor Namespace
- [ ] `hajimari.io/statusCheckEnabled`: ohne Annotation `true`, `"false"` ergibt `false`, unlesbarer Wert ergibt `false`. `hajimari.io/targetBlank`: ohne Annotation `false`

Namespaces (`internal/kube/util/namespaces.go`, Fake-Client):

- [ ] `namespaceSelector.any: true`: Ergebnis ist genau «alle Namespaces» (leerer Name)
- [ ] `matchNames` mit Doppeltem (`[a, b, a]`): Ergebnis `[a, b]`
- [ ] `labelSelector` mit `team: x` und zusätzlich `matchNames: [c]`: Ergebnis sind die Namespaces mit dem Label und `c`, ohne Doppeltes. Gegenprobe: Namespace ohne Label fehlt

Konfiguration (`internal/config`):

- [ ] Ohne Konfigurationsdatei nach `SetDefaults`: `Title` ist `Hajimari`, `DefaultSearchProvider` ist `Google`, es gibt 6 Suchanbieter, `ShowAppStatus` ist `true`, `DefaultEnable` ist `false`
- [ ] `config.yaml.example` lässt sich lesen: `namespaceSelector.matchNames` ist `[default, downloads, media]`, `defaultEnable` ist `true`

Startseiten (`internal/stores/memory.go`, `internal/handlers/startpage.go` mit `httptest` und Memory-Store):

- [ ] Neue Startseite anlegen: Antwort 201, die ID hat 21 Zeichen, danach liefert `GET /startpage/<id>` sie mit denselben Lesezeichen zurück
- [ ] `GET /startpage/<unbekannt>`: 404
- [ ] `PUT /startpage/<id>` ändert den Namen, ein folgendes `GET` liefert den neuen Namen
- [ ] `DELETE /startpage/<id>`, danach `GET`: 404
- [ ] `GET /startpage/` ohne ID: Werte aus der Konfiguration und die globalen Lesezeichen

## Block 5: Filter, Replica-Status und Gruppen unabhängig vom Ingress

**Ziel:** Die Teile, die HTTPRoutes mit Ingresses teilen, hängen nicht mehr am Typ `Ingress`, damit Block 6 sie wiederverwendet statt kopiert.

**Grenze:** Nur `refactor:`, keine Verhaltensänderung. Die Tests aus Block 4 bleiben unverändert grün, das ist der Beleg.

### Tests

- [ ] Die Filter `enable` und `instance` arbeiten auf den Annotationen (`map[string]string`) und der Konfiguration statt auf `v1.Ingress`. Die Filtertests aus Block 4 laufen unverändert
- [ ] Der Replica-Status nimmt Namespace und Service-Namen statt eines Ingress. Test mit Fake-Client: Service `web` mit drei Endpunkten, zwei davon bereit, ergibt gesamt 3 und verfügbar 2
- [ ] Gegenprobe Replica-Status: Service ohne EndpointSlice ergibt 0 und 0, ohne Absturz
- [ ] Das Einsortieren einer App in ihre Gruppe ist eine gemeinsame Funktion statt je einer Kopie in `ingressapps` und `crdapps` (Regel der Zwei). Test: zwei Apps derselben Gruppe und eine einer anderen ergeben zwei Gruppen in der Reihenfolge ihres ersten Auftretens

## Block 6: HTTPRoutes als Apps

**Ziel:** Jede HTTPRoute in den gewählten Namespaces erscheint nach denselben Regeln wie ein Ingress als App, mit URL, Name, Gruppe, Icon, Info und Status.

**Grenze:** Nur `gateway.networking.k8s.io/v1`, Kind `HTTPRoute`. Gelesen über den dynamischen Client (Entscheid E). Keine Oberfläche, keine neue Einstellung (Entscheid D).

**Entscheide:**

- **G** (2026-12-05): Gruppen gleichen Namens aus verschiedenen Quellen (Ingress, HTTPRoute, CRD `Application`) werden zu einer Gruppe zusammengeführt. Heute erscheinen sie getrennt, weil die Listen in `internal/services/app.go` nur aneinandergehängt werden. Das ändert das Verhalten auch für Ingress und `Application` mit derselben Gruppe, eigener Commit `fix:`, Eintrag im Changelog.

### Tests

Alle mit Fake-Clients (dynamisch für HTTPRoute und Gateway, typisiert für EndpointSlices). Beispielroute nach dem Muster in `home-ops`: Hostname `angou.example`, `parentRef` auf Gateway `envoy-external` im Namespace `network` mit `sectionName: https`, Regel mit `PathPrefix /`, `backendRef` auf Service `vaultwarden`.

Erkennung:

- [ ] `defaultEnable: false`, Beispielroute mit `hajimari.io/enable: "true"`: erscheint als App
- [ ] Gleiche Filterregeln wie beim Ingress: `defaultEnable: true` ohne Annotation erscheint, `hajimari.io/enable: "false"` erscheint nicht, `instanceName` mit `hajimari.io/instance` wie in Block 4
- [ ] Route in einem Namespace ausserhalb von `namespaceSelector`: erscheint nicht
- [ ] Die HTTPRoute-CRD fehlt im Cluster (Liste liefert «not found»): Ingress-Apps und `Application`-Apps erscheinen unverändert, kein Fehler im Log (Entscheid D)
- [ ] Gegenprobe: Ein anderer Fehler beim Lesen der HTTPRoutes (zum Beispiel «forbidden») wird mit Namespace geloggt, Ingress- und `Application`-Apps erscheinen trotzdem

URL (Entscheid C):

- [ ] Beispielroute, Listener `https` mit Protokoll `HTTPS`: URL `https://angou.example`
- [ ] Listener mit Protokoll `HTTP`: URL beginnt mit `http://`
- [ ] Erster Pfad `PathPrefix /app/`: URL `https://angou.example/app`. Regel ohne `matches`: URL ohne Pfad
- [ ] `parentRef` ohne `namespace`: Gateway im Namespace der Route. `parentRef` ohne `sectionName`: `https://`, wenn der Gateway einen Listener mit Protokoll `HTTPS` hat, sonst `http://`
- [ ] Gateway nicht vorhanden oder nicht lesbar: URL mit `https://`, Warnung im Log mit Namespace und Name des Gateways
- [ ] `hajimari.io/url` gesetzt: genau diese URL, ungültiger Wert ergibt eine leere URL (wie beim Ingress)
- [ ] Ohne `hostnames`: Hostname des Listeners, wenn gesetzt und ohne Wildcard. Sonst und bei Wildcard-Hostnamen (`*.example`): URL leer

Anzeige und Status:

- [ ] Name aus `hajimari.io/appName`, sonst Name der Route. Gruppe aus `hajimari.io/group`, sonst Namespace. Icon, Info und `targetBlank` aus den Annotationen wie beim Ingress
- [ ] Status: `backendRef` `vaultwarden` mit zwei Endpunkten, einer bereit: gesamt 2, verfügbar 1. Mit `hajimari.io/statusCheckEnabled: "false"`: ohne Status
- [ ] `backendRef` in einen anderen Namespace oder auf etwas anderes als einen Service: zählt nicht für den Status, die App erscheint trotzdem
- [ ] `GET /apps` mit einem Ingress und einer HTTPRoute in verschiedenen Gruppen: beide Apps in ihren Gruppen
- [ ] Ingress, HTTPRoute und `Application` mit derselben Gruppe `home`: genau eine Gruppe `home` mit allen drei Apps, Reihenfolge Ingress, HTTPRoute, `Application` (Entscheid G)
- [ ] Gegenprobe: Gruppen `home` und `Home` bleiben getrennt (Gross- und Kleinschreibung zählt, wie heute)
- [ ] Durchlauf gegen einen echten Cluster mit Envoy Gateway (lokal mit `KUBECONFIG`, nur lesend): die annotierten Routen aus `home-ops` erscheinen mit korrekter URL, Ausgabe von `curl localhost:3000/apps` zeigen

## Block 7: Chart: RBAC für HTTPRoutes und Gateways

**Ziel:** Das Chart gibt Hajimari die Leserechte für die Gateway API, sonst nichts zusätzlich.

**Grenze:** Nur `get` und `list`. Kein `watch`, kein Schreiben (ADR 0003).

### Tests

- [ ] `helm template`: Die ClusterRole enthält zusätzlich `apiGroups: ["gateway.networking.k8s.io"]`, `resources: ["httproutes", "gateways"]`, `verbs: ["get", "list"]`. Alle anderen Regeln unverändert
- [ ] Gegenprobe: Kein Verb ausser `get` und `list` in der ClusterRole
- [ ] Chart-Version erhöht, `appVersion` passt zum Image, `README.md` aus `README.md.gotmpl` erzeugt
- [ ] `make chart-check` grün

## Block 8: CI für Pull Requests

👤 **Blockiert:** Das Repo hat keinen GitHub-Remote. Sobald es einen gibt, diesen Block freigeben.

**Ziel:** Jeder Pull Request zeigt, ob `make check` grün ist, und `main` ist mit einem Ruleset geschützt.

**Grenze:** Image-Build und Release bleiben, wie sie sind, bis Block 9.

### Tests

- [ ] Workflow für Pull Requests führt `make check` aus. Ein PR mit Formatierungsfehler wird rot, ein sauberer PR grün
- [ ] Bei Änderungen in `charts/hajimari/**` läuft zusätzlich `make chart-check`
- [ ] Actions mit fester Version oder Commit-SHA, `permissions:` minimal (`contents: read`)
- [ ] Ruleset auf `main`: Pull Request und grüner Check verlangt, kein Force-Push

## Block 9: Eigener Namespace

👤 **Blockiert:** Neue Repo-Adresse und Container-Registry fehlen (zum Beispiel `github.com/<konto>/hajimari`, `ghcr.io/<konto>/hajimari`).

**Ziel:** Nichts im Repo verweist mehr auf `toboshii`, ausser dem Hinweis auf das Original (ADR 0002).

**Grenze:** API-Gruppe `hajimari.io` und Annotationen bleiben (ADR 0002).

### Tests

- [ ] `go.mod` und alle Imports mit neuem Modulpfad, `make check` grün
- [ ] `grep -rn toboshii` findet nur noch den Hinweis auf das Original in `README.md` und `LICENSE`
- [ ] `ci.yaml` und `release.yaml` pushen nach der neuen Registry, `Dockerfile` hat die neue `org.opencontainers.image.source`
- [ ] `Chart.yaml` (`home`, `sources`, `icon`, `maintainers`) und `values.yaml` (`image.repository`) zeigen auf die neue Adresse, Chart-Version erhöht

## Block 10: Einsatz in `home-ops`

👤 **Blockiert:** nach Block 9. Die Änderung liegt im Repo `home-ops` und läuft dort über einen eigenen Branch und Pull Request.

**Ziel:** Hajimari läuft wieder im Cluster und zeigt die annotierten HTTPRoutes.

**Grenze:** Nur Hajimari selbst und die Annotationen. Keine anderen Apps umbauen.

### Tests

- [ ] `home-ops/archive/hajimari/` ist zurück unter `kubernetes/apps/`, mit eigenem Chart und eigenem Image (Block 9), Werte aus der archivierten HelmRelease übernommen
- [ ] Nach dem Rollout zeigt die Seite die Routen mit `hajimari.io/enable: "true"` mit korrekter URL, die Routen mit `"false"` nicht (Liste der erwarteten Apps vorher aus `home-ops` erstellen)
- [ ] 👤 Die zwei Routen mit `hajimari.io/description` (`erp/odoo`, `services/it-tools`) nutzen `hajimari.io/info`, die Hajimari kennt. Korrigiert der Mensch in `home-ops`, hier nur prüfen

## Später (noch nicht für «go»)

- Spotify-Suche in den Standardwerten und in `config.yaml.example`: `searchUrl` beginnt mit `hhttps://`
- `ingress.go`: Ein TLS-Eintrag ohne `hosts` führt zu einem Absturz (`Spec.TLS[0].Hosts[0]`)
- `ingressapps.Populate`: Der Instanz-Filter überschreibt einen Fehler aus dem ersten Schritt
- `startpageID` aus der URL ungeprüft im Dateipfad (`internal/stores/file.go`), Format prüfen
- `StartpageCtx`: Bei leerer ID wird `err.Error()` auf `nil` aufgerufen
- `services/app.go`: Cache und Mutex als Paketvariablen, Goroutine ohne Ende, Intervall fest auf 60 s
- Updates: Go-Version, SvelteKit stabil, Node im Image (heute 16), Alpine, client-go
- Tests für das Frontend (Vitest)
- Helm-Library `common` von 0.2.2 auf die aktuelle Major-Version (5.x) heben, Values anpassen, Übergang für bestehende Installationen
- `.dockerignore` um `agent-docs/`, `.claude/`, `plan.md` ergänzen
- Weitere Routen der Gateway API (GRPCRoute, TLSRoute)
- `backendRefs` in andere Namespaces mit ReferenceGrant für den Status berücksichtigen
- Nur Routen bestimmter Gateways anzeigen (zum Beispiel nur `envoy-internal`)
- Ingress und HTTPRoute für dieselbe App: doppelte Einträge erkennen
- Kubernetes-Bibliotheken aktualisieren, danach eventuell typisierter Gateway-API-Client statt dynamischem
- `watch` statt Abfrage alle 60 s
