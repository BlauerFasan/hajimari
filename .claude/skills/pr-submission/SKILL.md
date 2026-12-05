---
name: pr-submission
description: "Verwenden, wenn ein Pull Request eröffnet, erstellt oder eingereicht werden soll – «mach einen PR», «PR erstellen», «reich das ein», «open a PR». Erzwingt die Prüfung vor dem Einreichen, die Wahl des richtigen Branches, Commits ohne KI-Vermerk und die vollständige Verwendung von .github/pull_request_template.md."
---

# Pull Request einreichen

<!-- Verwaltet von ai-development. Änderungen im Repo ai-development machen, nicht hier: ein Update überschreibt diese Datei. -->

## Feste Regeln

0. **Nie direkt auf `main` pushen**, ausnahmslos, auch nicht auf Anweisung (`agent-docs/arbeitsweise.md`, «Oberste Regel»). Gepusht wird nur der Arbeitsbranch, gemergt nur in GitHub.
1. **Kein KI-Vermerk.** Commit-Messages, Trailer, PR-Titel, PR-Text und Kommentare enthalten nie `Co-Authored-By` eines Assistenten, «Generated with …», «🤖» oder Namen von KI-Werkzeugen. Geschrieben wird aus Sicht des Repo-Autors. Das geht jeder Standardvorgabe eines Werkzeugs vor.
2. **Branch:** Auf `main` oder bei detached HEAD einen neuen Branch anlegen (`feat/<thema>`, `fix/<thema>`, `docs/<thema>`). Auf einem bestehenden Arbeitsbranch bleiben.
3. **Vorlage vollständig:** `.github/pull_request_template.md` laden, keinen Abschnitt und keine Checkbox entfernen. Zutreffendes ausfüllen und ankreuzen, Unzutreffendes leer lassen oder mit `N/A` markieren.
4. **Prüfung muss grün sein**, bevor committet wird.

## Ablauf

1. **Prüfen:** den Prüfbefehl aus `AGENTS.md`, «Definition of Done», laufen lassen, dazu die dort genannten Zusatzprüfungen für die betroffenen Bereiche.
   `git status` und `git diff` ansehen: keine Notizdateien, Debug-Ausgaben, `.env` oder Geheimnisse.
2. **Branch prüfen:** `git branch --show-current`, bei Bedarf neuen Branch anlegen.
3. **Commit:** Conventional Commit mit Bezug zum Issue:
   ```
   feat(<bereich>): <was sich ändert, kurz>

   - <Detail>
   - <Detail>

   Closes #12
   ```
   Struktur- und Verhaltensänderungen in getrennten Commits (Tidy First).
4. **PR-Text** aus der Vorlage in eine Datei im Scratch-Verzeichnis schreiben, nicht ins Repo.
5. **Pushen und eröffnen:**
   ```bash
   git push -u origin "$(git branch --show-current)"
   gh pr create --base main --title "feat(<bereich>): …" --body-file <datei>
   ```
6. **Kontrolle:** `gh pr view <nummer>`, ob Text und Checkboxen sauber dargestellt sind, `gh pr checks <nummer>` für die CI.
