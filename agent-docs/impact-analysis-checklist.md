<!-- Verwaltet von ai-development. Änderungen im Repo ai-development machen, nicht hier: ein Update überschreibt diese Datei. -->
# Checkliste Auswirkungen

Für die Skills `enhancement-plan` und `issue-plan`, zusammen mit `planning-ground-rules.md`. Jeden Punkt im Plan beantworten. «Nicht zutreffend» braucht eine Begründung in einer Zeile. Danach die projektbezogenen Fragen aus `project-checks.md`, «Auswirkungen».

## Bestehende Daten und Konfiguration

- **Bestehende Daten:** Werden gespeicherte Daten geändert, neu gedeutet oder müssen sie nachgetragen werden? Ist der Standardwert für alte Einträge sicher?
- **Bestehende Konfiguration:** Funktionieren vorhandene Konfigurationsdateien, Umgebungsvariablen, Helm-Values oder Manifeste unverändert weiter? Braucht es eine Migration oder einen Hinweis im Changelog?
- **Schnittstellen:** Ändert sich eine API, ein Dateiformat, ein CLI-Argument oder ein Event, das andere nutzen? Ist das abwärtskompatibel?

## Rechte und Rollen

- Wer darf das? Wird es serverseitig geprüft?
- Kann jemand dadurch mehr sehen oder ändern als vorher?

## Datenschutz

- Werden neue personenbezogene Daten erfasst, angezeigt oder geloggt?
- Personendaten oder Geheimnisse in Logs, Fehlermeldungen, Exporten?

## Betrieb

- Neue Umgebungsvariablen oder Secrets: dokumentiert, nie im Image?
- Rollout-Reihenfolge: Funktioniert der alte Code mit neuen Daten oder Konfigurationen während des Rollouts und umgekehrt?
- Ressourcen: mehr Speicher, CPU, Netzwerkzugriffe, neue externe Dienste?
- Beobachtbarkeit: Sieht man im Log oder in Metriken, wenn es schiefgeht?

## Risiko

- Leistung: neue Abfragen, Schleifen über grosse Mengen, N+1, fehlende Caches oder Indizes.
- Sicherheit: neue Eingaben, neue Endpunkte ohne Login, neue Drittanbieter oder Abhängigkeiten.
- Rückweg: Lässt sich die Änderung ohne Datenverlust zurücknehmen?
- Grösse: S, M oder L, und ob sie in mehrere PRs gehört.

## Urteil

Den Plan mit einer Zeile beenden: **Auswirkung: keine / gering / mittel / hoch**, und das grösste einzelne Risiko.
