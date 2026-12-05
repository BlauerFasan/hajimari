<!-- Verwaltet von ai-development. Änderungen im Repo ai-development machen, nicht hier: ein Update überschreibt diese Datei. -->
# Checkliste Plan-Prüfung

Bevor ein Plan als fertig gilt, gegen diese Fragen prüfen und Lücken schliessen. Danach die projektbezogenen Punkte aus `project-checks.md`, «Plan-Prüfung».

- **Quelle:** Ist jede fachliche Aussage mit einem Abschnitt der Fachgrundlage, einem ADR oder `datei:zeile` belegt? Sind offene Punkte als Frage formuliert statt angenommen?
- **Stand:** Ist geprüft, was schon erledigt oder in Arbeit ist (Git-Geschichte, offene PRs, Issues)?
- **Umfang:** Bleibt der Plan in den Modulen, die er braucht? Ist ausdrücklich gesagt, was nicht dazugehört?
- **Bestehendes:** Wird Bestehendes erweitert statt ein Parallelsystem gebaut? Ist jedes neue Modul, jede neue Schnittstelle begründet?
- **Regel der Zwei:** Würde nicht triviale Logik ein zweites Mal geschrieben? Dann auslagern.
- **Schnittstellen:** Bei geänderten Anfragen, Antworten, Konfigurationen oder Formaten: alle Stellen, die sie lesen oder schreiben, und die Doku?
- **Rechte und Sicherheit:** Wer darf das? Wird es serverseitig geprüft? Neue Eingaben validiert? Neue Geheimnisse nur über Umgebung oder Secret?
- **Zustand:** Liegt alles, was über Anfragen hinweg gilt, an einem dauerhaften Ort und wird atomar geprüft und geändert?
- **Tests:** Endet der Plan mit konkreten Tests pro Schicht und dem Prüfbefehl aus `AGENTS.md`?
- **Minimal:** Wird funktionierender Code gezielt angepasst statt neu geschrieben?
- **Schritte:** Ist jeder Schritt einzeln lieferbar und prüfbar? Sind Struktur- und Verhaltensänderungen getrennt (Tidy First)?
- **Anleitungen:** Neue Module oder Konventionen in `AGENTS.md` und `agent-docs/` nachgeführt? Wichtige Entscheide als ADR?
