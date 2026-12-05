> Vor dem Einreichen lokal den Prüfbefehl aus `AGENTS.md` laufen lassen. Titel mit Typ beginnen: `feat:`, `fix:`, `docs:`, `refactor:`, `chore:`, `ci:`, `security:`. Kurz und von Hand formuliert, keine eingefügten Rohzusammenfassungen.

## Beschreibung

**Welches Problem löst dieser PR?**
(1–2 Sätze)

**Wie ist es umgesetzt?**
(Kurz, technisch)

**Bezug:** Closes #
<!-- Nur ein Teil? "Part of #" verwenden. -->

## So testen

1. …
2. …

## Art

- [ ] Fehlerbehebung
- [ ] Neues Feature
- [ ] Refactoring
- [ ] Abhängigkeiten
- [ ] Doku oder Agent-Anleitungen

## Checkliste

**Alle PRs:**

- [ ] Prüfbefehl aus `AGENTS.md` lokal grün
- [ ] Keine Geheimnisse, keine echten Personendaten
- [ ] Struktur- und Verhaltensänderungen in getrennten Commits

**Neue oder geänderte Schnittstellen und Konfiguration:**

- [ ] Für alle ohne Login erreichbar: geprüft, was dadurch sichtbar oder änderbar wird
- [ ] Eingaben validiert, Test für den abgelehnten Fall
- [ ] Abwärtskompatibel oder Bruch im PR-Text beschrieben
- [ ] Doku und Beispiele nachgeführt

**Oberfläche:**

- [ ] Screenshots oder Aufnahme angehängt

**Struktur oder Konventionen geändert:**

- [ ] `AGENTS.md` und `agent-docs/` nachgeführt

**Konfiguration, Annotationen, API:**

- [ ] Bestehende `config.yaml`, Annotationen `hajimari.io/*` und gespeicherte Startseiten funktionieren unverändert
- [ ] Neue Schlüssel mit Standardwert in `SetDefaults`, in `config.yaml.example` und im Chart
- [ ] API-Felder geändert: Frontend im selben PR angepasst

**Helm-Chart:**

- [ ] Chart-Version erhöht
- [ ] `README.md` über `README.md.gotmpl` erzeugt
- [ ] RBAC unverändert bei `get` und `list`, oder Erweiterung im PR-Text begründet

## Nachweis

<details>
<summary>Aufklappen</summary>

Screenshots, Testausgabe oder Request-Ausgabe.

</details>

## Hinweise für das Review

(Optional: Zielkonflikte, offene Fragen, Bereiche für gezieltes Feedback)
