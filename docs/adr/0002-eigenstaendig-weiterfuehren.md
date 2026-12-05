# ADR 0002: Hajimari als eigenständiges Projekt weiterführen

- **Status:** angenommen
- **Datum:** 2026-12-05

## Kontext

Dieses Repo ist ein Fork von `toboshii/hajimari`. Das Original wird nicht mehr gepflegt. Der letzte übernommene Stand ist `b07024d` (Mai 2023). Seitdem sind Abhängigkeiten veraltet (Go 1.19, SvelteKit-Vorabversion, Node 16 im Image), die Helm-Library `common` ist unter ihrer alten Adresse nicht mehr erreichbar, und es gibt keine Tests. Modulpfad, Container-Image und Chart zeigen weiter auf `toboshii`.

## Entscheid

1. Das Repo wird **eigenständig weitergeführt**. Der Remote `origin` auf das Original ist entfernt, Änderungen von dort werden nicht mehr erwartet.
2. **Modulpfad, Image, Chart-Quellen und Links** werden auf den eigenen Namespace umgestellt, in einem eigenen Schritt, sobald die neue Repo-Adresse feststeht (`plan.md`).
3. **Bestehendes Verhalten bleibt Vorgabe:** Konfiguration, Annotationen `hajimari.io/*`, API und gespeicherte Startseiten bleiben abwärtskompatibel, damit bestehende Installationen ohne Anpassung weiterlaufen.
4. **Vor Änderungen am bestehenden Code kommen Charakterisierungstests**, die das heutige Verhalten festhalten.
5. Die Lizenz (`LICENSE`) und der Hinweis auf das Original bleiben erhalten.

## Folgen

- Fehlerbehebungen und Updates liegen allein in diesem Repo.
- Der Name der API-Gruppe `hajimari.io` und die Annotationen bleiben, auch wenn die Domain nicht mehr zum Projekt gehört. Eine Umbenennung würde jede bestehende Installation brechen.
- Die ersten Etappen gehen in Tests, Prüfbefehl und CI, bevor neue Funktionen kommen.
