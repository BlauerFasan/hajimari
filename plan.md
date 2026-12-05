# Plan: Etappe 1, Fundament für die Weiterentwicklung

Testliste für den Ablauf «go» (`agent-docs/arbeitsweise.md`). Bei «go» den **ersten nicht abgehakten Test** im ersten offenen Block umsetzen, nur diesen, dann stoppen. Der Mensch committet. Ist ein Block durch einen Schritt des Menschen blockiert (markiert mit 👤), geht «go» zum nächsten Block weiter. Aufbau und Pflege: `agent-docs/plan-und-adr.md`.

Quellen: `AGENTS.md` («Stand», «Fachliche Kernregeln»), ADR 0002, `README.md`, `config.yaml.example`.

**Ziel der Etappe:** Bevor neue Funktionen kommen, lässt sich jede Änderung prüfen: ein Prüfbefehl ohne Befund, Tests für das heutige Verhalten, CI auf jedem Pull Request, eigener Namespace für Modul, Image und Chart.

## Übersicht

| # | Block | Bezug | Stand |
| --- | --- | --- | --- |
| 1 | Bekannte Befunde beheben (`go vet`, `svelte-check`) | AGENTS.md «Stand» | offen |
| 2 | Prüfbefehl `make check` | AGENTS.md «Definition of Done» | offen |
| 3 | Helm-Chart wieder baubar | AGENTS.md «Stand» | offen, Entscheid A gefallen |
| 4 | Charakterisierungstests Backend | ADR 0002 | offen |
| 5 | CI für Pull Requests | ADR 0001 | 👤 GitHub-Remote fehlt |
| 6 | Eigener Namespace (Modul, Image, Chart) | ADR 0002 | 👤 Repo-Adresse und Registry fehlen |

**Reihenfolge:** 1 und 2 zuerst, damit jeder weitere Schritt mit `make check` geprüft werden kann. 4 vor jeder Änderung am Verhalten.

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

**Grenze:** Kein Lint des Charts (Block 3), keine CI (Block 5).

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

## Block 5: CI für Pull Requests

👤 **Blockiert:** Das Repo hat keinen GitHub-Remote. Sobald es einen gibt, diesen Block freigeben.

**Ziel:** Jeder Pull Request zeigt, ob `make check` grün ist, und `main` ist mit einem Ruleset geschützt.

**Grenze:** Image-Build und Release bleiben, wie sie sind, bis Block 6.

### Tests

- [ ] Workflow für Pull Requests führt `make check` aus. Ein PR mit Formatierungsfehler wird rot, ein sauberer PR grün
- [ ] Bei Änderungen in `charts/hajimari/**` läuft zusätzlich `make chart-check`
- [ ] Actions mit fester Version oder Commit-SHA, `permissions:` minimal (`contents: read`)
- [ ] Ruleset auf `main`: Pull Request und grüner Check verlangt, kein Force-Push

## Block 6: Eigener Namespace

👤 **Blockiert:** Neue Repo-Adresse und Container-Registry fehlen (zum Beispiel `github.com/<konto>/hajimari`, `ghcr.io/<konto>/hajimari`).

**Ziel:** Nichts im Repo verweist mehr auf `toboshii`, ausser dem Hinweis auf das Original (ADR 0002).

**Grenze:** API-Gruppe `hajimari.io` und Annotationen bleiben (ADR 0002).

### Tests

- [ ] `go.mod` und alle Imports mit neuem Modulpfad, `make check` grün
- [ ] `grep -rn toboshii` findet nur noch den Hinweis auf das Original in `README.md` und `LICENSE`
- [ ] `ci.yaml` und `release.yaml` pushen nach der neuen Registry, `Dockerfile` hat die neue `org.opencontainers.image.source`
- [ ] `Chart.yaml` (`home`, `sources`, `icon`, `maintainers`) und `values.yaml` (`image.repository`) zeigen auf die neue Adresse, Chart-Version erhöht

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
