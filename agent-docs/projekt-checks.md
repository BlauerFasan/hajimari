# Projektbezogene Prüfpunkte

Ergänzt die allgemeinen Checklisten aus `ai-development` (`impact-analysis-checklist.md`, `plan-review-checklist.md`, `pr-review-checklist.md`) und den Skill `issue-plan` um das, was nur in diesem Projekt gilt. Diese Datei gehört dem Projekt und wird bei einem Update von `ai-development` nicht überschrieben.

## Auswirkungsbereiche

Jeder Plan sagt pro Bereich «geändert», «nicht betroffen (warum)» oder «braucht Nacharbeit»:

**App-Erkennung (Ingress, HTTPRoute und Gateway, CRD, Custom Apps), Konfiguration (`config.yaml`, Standardwerte), API (`/apps`, `/bookmarks`, `/startpage`), gespeicherte Startseiten (`/data`), Frontend, Helm-Chart (Values, Templates, CRD, RBAC), Image und CI, Doku (`README.md`, Chart-README, `config.yaml.example`).**

## Auswirkungen

Zusätzliche Fragen zu `impact-analysis-checklist.md`:

- **Bestehende Installationen:** Läuft eine bestehende `config.yaml` unverändert weiter? Erscheinen nach dem Update dieselben Apps wie vorher (Filter `enable` und `instance`, Namespace-Auswahl)?
- **Gespeicherte Startseiten:** Lassen sich YAML-Dateien in `/data` aus der Vorversion noch lesen und unverändert zurückschreiben?
- **Helm:** Funktionieren bestehende Values unverändert? Chart-Version erhöht? Ändert sich die CRD (dann ist ein Upgrade mit `helm upgrade` allein nicht genug, CRDs aktualisiert Helm nicht)?
- **RBAC:** Braucht die Änderung neue Rechte im Cluster? Wenn ja: begründen, minimal halten, ADR.
- **Last auf dem Kubernetes-API-Server:** neue Listen- oder Watch-Aufrufe, kürzere Intervalle, Aufrufe pro Anfrage statt im Cache?
- **Öffentlich sichtbar:** Hajimari hat kein Login. Was wird durch die Änderung für alle sichtbar oder änderbar?
- **Hot Reload:** Wirkt eine Konfigurationsänderung ohne Neustart (viper `WatchConfig`), oder nur beim Start?

## Typische Ursachen

Häufige Fehlerursachen in diesem Projekt, für den Skill `issue-plan`:

- **Annotation oder Filter:** App fehlt, weil `defaultEnable`, `hajimari.io/enable` oder `hajimari.io/instance` nicht zusammenpassen (`internal/hajimari/ingressapps/filters.go`), oder weil der Namespace nicht im `namespaceSelector` steht.
- **HTTPRoute fehlt oder URL falsch:** HTTPRoute-CRD nicht installiert, Route in einem Namespace ausserhalb von `namespaceSelector`, RBAC ohne `httproutes` oder `gateways`, `sectionName` zeigt auf einen Listener, den es nicht gibt, Wildcard-Hostname ohne `hajimari.io/url`.
- **Unbekannte Annotation:** `hajimari.io/description` gibt es nicht, gemeint ist `hajimari.io/info`. Tippfehler in Annotationen werden still ignoriert.
- **URL falsch:** Reihenfolge `hajimari.io/url` → TLS-Host → Rule-Host, nur die erste Rule und der erste Pfad zählen (`internal/kube/wrappers/ingress.go`).
- **Absturz beim Lesen der `Application`s:** Nach einem Fehler beim `List` greift `internal/kube/lists/crdapps` auf `apps.Items` einer `nil`-Liste zu. Behebung in `plan.md` Block 5.
- **Fehler verschwindet bei `instanceName`:** Der Instanz-Filter in `ingressapps.Populate` und `crdapps.Populate` überschreibt den Fehler aus dem `List`.
- **Alle Apps weg:** `getKubeApps` in `internal/services/app.go` gibt bei einem Fehler irgendeiner Quelle gar keine Apps zurück.
- **Status falsch:** `GetRatio` rundet den Anteil, bevor `* 100` gerechnet wird (2 von 3 ergibt 100 %). Behebung in `plan.md` Block 5.
- **Absturz beim Start:** keine lesbare Kubernetes-Konfiguration, der Client wird mit `nil` gebaut.
- **Sporadisch falsche Apps:** Der App-Cache wird ohne Lesesperre gelesen, während der Updater ihn ersetzt (`go test -race`).
- **Veralteter Stand:** Die Kubernetes-Apps kommen aus einem Cache, der alle 60 s neu geladen wird (`internal/services/app.go`). Änderungen im Cluster erscheinen verzögert.
- **Fehler verschluckt:** Viele Fehler werden nur geloggt und nicht zurückgegeben. In `ingressapps.Populate` überschreibt der Instanz-Filter einen Fehler aus dem ersten Schritt.
- **Konfiguration:** viper liest Schlüssel ohne Rücksicht auf Gross- und Kleinschreibung. Ein Tippfehler in `config.yaml` fällt still auf den Standardwert zurück.
- **Frontend und API passen nicht:** Feldnamen in `internal/models` (JSON-Tags) und in den Svelte-Komponenten auseinander.
- **Embed:** `go build` oder `go vet` scheitern mit `pattern all:build: no matching files found`, wenn das Frontend nicht gebaut ist.
- **Chart:** Die Library `common` von bjw-s ist alt (0.2.2), ihre Repository-Adresse liefert 404.

## Plan-Prüfung

Zusätzliche Punkte zu `plan-review-checklist.md`:

- Beginnt eine Änderung an bestehendem Code mit Charakterisierungstests, die das heutige Verhalten festhalten?
- Neue Konfigurationsschlüssel: Standardwert in `SetDefaults`, Eintrag in `config.yaml.example`, im Chart (`values.yaml`, ConfigMap) und in der Doku?
- Geänderte API-Felder: Frontend im selben Plan angepasst?
- Chart geändert: Chart-Version, `README.md.gotmpl`, `ct lint`?

## PR-Review

Zusätzliche Punkte zu `pr-review-checklist.md`, Abschnitte B bis D:

- **B:** Bleiben Konfigurationsschlüssel, Annotationen, Helm-Values und API-Felder abwärtskompatibel? Wenn nicht: Übergang und Changelog?
- **B:** Neuer Code mit Abhängigkeiten per Konstruktor statt Paketvariablen und globalem viper?
- **C:** Ingress ohne Rules, ohne TLS, ohne Pfad, mit leerer Annotation, mit mehreren Instanzen in `hajimari.io/instance`?
- **C:** Fehler zurückgegeben statt nur geloggt? logrus mit `Errorf` statt `Error` mit Platzhaltern?
- **D:** Neue Endpunkte: Was können Unbekannte damit lesen oder ändern? Werden Eingaben aus URL oder Body in Dateipfade übernommen?
- **D:** RBAC im Chart unverändert bei `get` und `list`? Neue Felder in der API, die Cluster-Interna zeigen?

## Typische Fehler im Code

- ❌ **Eingabe als Dateipfad:** `fmt.Sprintf("/data/%s.yaml", id)` mit einer ID aus der URL. ✅ ID gegen das erwartete Format prüfen (nanoid: `[A-Za-z0-9_-]{21}`), sonst 404.
- ❌ **Fehler nur loggen:** `logger.Error("Could not unmarshall object: %s/", name, namespace)` und weitermachen. ✅ Fehler zurückgeben oder den Eintrag bewusst überspringen und das im Log mit `Errorf` und allen Platzhaltern sagen.
- ❌ **Globaler Zustand:** Paketvariablen für Cache und Mutex, Goroutine im Konstruktor. ✅ Zustand im Service-Objekt, Intervall und Uhr als Parameter, Goroutine mit `context` beendbar.
- ❌ **viper direkt im Code:** `viper.GetBool("memory")` tief in einem Handler. ✅ Konfiguration einmal lesen und als Wert übergeben.
- ❌ **Index ohne Prüfung:** `Spec.TLS[0].Hosts[0]` ohne Prüfung, ob `Hosts` leer ist. ✅ Länge prüfen, Test für den leeren Fall.
