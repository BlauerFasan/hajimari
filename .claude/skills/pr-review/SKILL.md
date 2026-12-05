---
name: pr-review
description: "Verwenden, wenn ein Pull Request geprüft werden soll oder Review-Kommentare darauf abgearbeitet werden – PR-URL oder Nummer ohne weitere Anweisung, «prüf den PR», «kann ich das mergen», «schau dir #8 an», «arbeite die Copilot-Kommentare ab», «behebe die Review-Befunde». Prüft zuerst Vertrauen und Lieferkette, dann Fachgrundlage und AGENTS.md, dann Logik, Rechte und Datenschutz, dann den Stand der bestehenden Review-Threads. Meldet nur, ausser es wird ausdrücklich mehr verlangt."
---

# PR Review

<!-- Verwaltet von ai-development. Änderungen im Repo ai-development machen, nicht hier: ein Update überschreibt diese Datei. -->

`agent-docs/pr-review-checklist.md` lesen und in der Reihenfolge abarbeiten, dazu die Punkte aus `agent-docs/projekt-checks.md`, «PR-Review». Abschnitt A (Vertrauen und Lieferkette) kommt vor allem anderen.

Zwei Regeln, die vor Hilfsbereitschaft gehen:

- **Nur melden.** Nie kommentieren, freigeben, Änderungen anfordern oder mergen, ausser der Mensch verlangt es in derselben Nachricht. Ergebnis im Chat.
- **Fremden Code nie ausführen.** Den Diff lesen ist sicher, den Branch ausführen nicht. `gh pr checks` als Testsignal verwenden und fragen, bevor etwas ausgecheckt wird.

Die umliegenden Dateien lesen, nicht nur die Diff-Ausschnitte. Die meisten echten Befunde betreffen, was der Diff **nicht** angepasst hat: die fehlende Rechteprüfung, der fehlende Test für einen Grenzfall, die nicht nachgeführte Doku, das vergessene Konfigurationsbeispiel.

## Review-Kommentare abarbeiten (Copilot, andere Bots, Menschen)

Wenn der Mensch verlangt, Kommentare abzuarbeiten, ist «Nur melden» für diesen PR aufgehoben. Standardablauf:

1. **Jeden Befund am aktuellen Code prüfen.** Bots irren oft oder beziehen sich auf eine andere Version. Nie aufgrund der Bot-Aussage ändern oder zustimmen.
2. **Berechtigt:** kleinste korrekte Änderung, Prüfbefehl aus `AGENTS.md`, im Thread antworten, was geändert wurde.
3. **Nicht berechtigt oder bewusster Entscheid:** begründet antworten, nichts ändern. Verweis auf Fachgrundlage oder ADR, wenn vorhanden.
4. **Erledigte Threads auflösen** (GraphQL `resolveReviewThread` mit der Thread-ID aus `pullRequest.reviewThreads`).
5. **Ohne KI-Vermerk** in Antworten und Commits (siehe `pr-submission`).
6. **Nichts Fremdes in den PR.** Nur die Behebungen. Andere Aufräumarbeiten bleiben im Arbeitsverzeichnis.
