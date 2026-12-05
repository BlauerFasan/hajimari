# agent-docs

Wissen für KI-Werkzeuge und Menschen, damit niemand 20 Dateien durchsuchen muss. Skills sind nur Auslöser und verweisen hierher. Das Wissen steht einmal, hier.

Dateien mit dem Vermerk «Verwaltet von ai-development» kommen aus dem Repo `ai-development` und werden bei einem Update überschrieben. Projektbezogenes gehört in `project-checks.md` und `AGENTS.md`.

| Dokument | Wann lesen | Kernaussage |
| --- | --- | --- |
| [workflow.md](workflow.md) | Vor jeder Arbeit | Nie auf `main` pushen, Commits nur auf Anweisung, kein KI-Vermerk, Tests nie passend machen, Ablauf «go» |
| [planning-ground-rules.md](planning-ground-rules.md) | Vor jedem Plan | Fakten belegen, Entscheide dem Menschen überlassen, mit dem Stand beginnen |
| [impact-analysis-checklist.md](impact-analysis-checklist.md) | In jedem Plan | Fragen zu Daten, Rechten, Datenschutz, Betrieb, Risiko |
| [plan-review-checklist.md](plan-review-checklist.md) | Bevor ein Plan als fertig gilt | Selbstprüfung des Plans |
| [plans-and-adrs.md](plans-and-adrs.md) | Beim Planen, bei «go», bei Entscheiden | `plan.md` als Testliste, ADRs für das Warum, Archiv in `docs/plan/` |
| [testing-principles.md](testing-principles.md) | Beim Schreiben von Tests | Test zuerst, deterministisch, abgelehnter Fall, keine echten Daten |
| [pr-review-checklist.md](pr-review-checklist.md) | Beim Prüfen eines PR | Vertrauen zuerst, dann Fachgrundlage, Logik, Threads |
| [project-checks.md](project-checks.md) | Zusammen mit den Checklisten | Was nur in diesem Projekt gilt |

## Für KI-Werkzeuge

- **Beim Start:** `AGENTS.md` und `workflow.md` lesen.
- **Bei «go»:** Ablauf «go» in `workflow.md`, Testliste in `plan.md`, Aufbau in `plans-and-adrs.md`.
- **Bei einem Entscheid mit Bestand:** ADR-Entwurf nach `plans-and-adrs.md`.
- **Fachliche Frage:** in der Fachgrundlage nachschlagen (in `AGENTS.md` genannt), nicht raten.
- **Beim Review:** `pr-review-checklist.md` und `project-checks.md`.

## Konventionen

- Skills liegen nur in `.claude/skills/<name>/SKILL.md`. Claude Code und GitHub Copilot lesen beide dort. Keine Kopien in `.agents/skills/` oder `.github/skills/` anlegen, sonst sieht Copilot jeden Skill doppelt. `name:` gleich dem Ordnernamen, `description:` sagt, was der Skill tut und wann er greift.
- Stimmt ein Dokument nicht mit dem Code überein, im selben Change korrigieren.
