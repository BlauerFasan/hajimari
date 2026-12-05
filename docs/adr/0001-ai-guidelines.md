# ADR 0001: Anleitungen für KI-Werkzeuge kommen aus ai-development

- **Status:** angenommen
- **Datum:** 2026-12-05

## Kontext

An diesem Repo arbeiten Menschen und mehrere KI-Werkzeuge (Claude Code, GitHub Copilot). Jedes Werkzeug liest andere Dateien. Ohne gemeinsame Anleitung widersprechen sich die Regeln, und dieselben Fehler wiederholen sich: direkte Pushes auf `main`, angepasste Tests, «fertig» ohne Beleg, geratene fachliche Entscheide. Dieselben allgemeinen Regeln gelten in mehreren Projekten.

## Entscheid

1. **`AGENTS.md` ist die kanonische Anleitung** für alle Werkzeuge. `CLAUDE.md` und `.github/copilot-instructions.md` verweisen darauf.
2. **Allgemeine Regeln, Checklisten und Skills kommen aus dem Repo `ai-development`** und werden mit `install.sh` eingespielt. Dateien mit dem Vermerk «Verwaltet von ai-development» werden hier nicht geändert, sondern dort.
3. **Projektbezogenes** steht in `AGENTS.md` und `agent-docs/project-checks.md`.
4. **Arbeitsweise:** Testgetrieben im Ablauf «go» mit der Testliste `plan.md`, Tidy First, Entscheide mit Bestand als ADR in `docs/adr/`.
5. **Push auf `main` ist gesperrt:** Regel, lokaler `pre-push`-Hook und Sperre in `.claude/settings.json`. Das Repo hat noch keinen GitHub-Remote. Sobald es einen gibt, schützt zusätzlich ein Ruleset `main` (Pull Request und grüne Checks verlangt).

## Folgen

- Jedes Werkzeug findet dieselben Regeln, Verbesserungen erreichen alle Projekte über ein Update.
- Allgemeine Regeln lassen sich nicht im Projekt anpassen. Abweichungen gehören als Regel in `AGENTS.md`, die bei Widerspruch vorgeht.
- Die Anleitungen müssen mit dem Code mitgeführt werden. Eine veraltete Anleitung ist schlimmer als keine.

## Nachtrag 2026-12-05

Der GitHub-Remote existiert: `origin` ist `github.com/BlauerFasan/hajimari` (`plan.md`, Entscheid I). Das Ruleset auf `main` gehört zu `plan.md`, Block 9.
