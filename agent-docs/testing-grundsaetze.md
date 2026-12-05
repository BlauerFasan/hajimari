<!-- Verwaltet von ai-development. Änderungen im Repo ai-development machen, nicht hier: ein Update überschreibt diese Datei. -->
# Testgrundsätze

Allgemeine Regeln für Tests, in jeder Sprache. Werkzeuge, Befehle und Muster des Projekts stehen in `AGENTS.md` und `projekt-checks.md`.

## Vorgehen

- **Test zuerst.** Neues Verhalten und jede Fehlerbehebung beginnen mit einem Test, der fehlschlägt, und zwar aus dem erwarteten Grund. Bei einem Fehler ist das der Regressionstest, der den Fehler nachstellt.
- **Ein Verhalten pro Test.** Der Name sagt, was geprüft wird, so dass man ihn der Testzeile in `plan.md` oder der Fachgrundlage zuordnen kann.
- **Verhalten prüfen, nicht Implementierung.** Über die öffentliche Schnittstelle testen. Ein Refactoring ohne Verhaltensänderung darf keinen Test brechen.
- **Tests nie passend machen** (`arbeitsweise.md`). Ein falscher Test wird gemeldet, nicht stillschweigend geändert.

## Was jeder Test abdecken sollte

- Den Normalfall, die Grenzfälle (leer, eins, Grenze, Grenze ± 1, Maximum) und den Fehlerfall.
- Bei Berechtigungen immer auch den **abgelehnten** Fall.
- Bei Eingaben auch ungültige und bösartige Werte (zu lang, falscher Typ, Sonderzeichen, Pfade mit `..`).
- Gegenproben: Ein Test, der nur «Treffer» prüft, besteht auch, wenn alles trifft.

## Deterministisch

- **Zeit und Zufall als Parameter** (Uhr, Zufallsquelle mit festem Seed), nie direkt die Systemzeit oder globalen Zufall im geprüften Code.
- **Kein Warten mit `sleep`.** Auf ein Ereignis warten (Kanal, Callback, Polling mit Timeout) oder eine Fake-Uhr verwenden.
- Keine Abhängigkeit von der Reihenfolge der Tests, von Netzwerk ins Internet oder von lokalen Dateien ausserhalb des Repos.
- Ein Test, der manchmal fehlschlägt, ist ein Fehler. Melden, nicht wiederholen, bis er grün ist.

## Daten

- **Keine echten Personendaten** in Tests, Fixtures oder Snapshots. Erfundene Werte verwenden.
- Keine Geheimnisse, auch keine «nur für Tests». Testschlüssel kommen aus der Umgebung oder sind offensichtlich unecht.
- Testdaten so klein wie möglich und im Test selbst sichtbar. Tabellentests für viele ähnliche Fälle.

## Schichten

- **Reine Logik:** Unit-Tests ohne Mocks, möglichst als Tabellentest.
- **Mit Abhängigkeiten:** kleine handgeschriebene Fakes statt Mock-Frameworks, wo das reicht.
- **Datenbank, Dateisystem, Kubernetes-API:** Integrationstests gegen die echte Sache oder einen offiziellen Fake (zum Beispiel einen Fake-Client der Bibliothek), getrennt markiert, damit sie gezielt laufen.
- **Oberfläche:** Komponententests für Logik und Zustände, dazu ein manueller oder automatisierter Durchlauf im Browser für den Ablauf.

## Prüfen

- Vor «fertig» den Prüfbefehl aus `AGENTS.md` laufen lassen und die Ausgabe zeigen.
- Grüne CI nicht lokal wiederholen, rote CI zuerst lesen (`gh pr checks`, Log des fehlgeschlagenen Jobs).
