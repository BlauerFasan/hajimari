---
name: enhancement-plan
description: "Verwenden, wenn ein neues Feature, eine Etappe oder eine Verbesserung geplant, abgegrenzt oder entworfen werden soll – zum Beispiel «plane Etappe 2», «wie bauen wir X», «entwirf die Einstellungsseite», «plan für Issue #12», «lohnt sich X». Liest Fachgrundlage und Issue vollständig, prüft den bestehenden Code auf Wiederverwendbares, macht eine Auswirkungsanalyse und liefert einen Plan in Schritten mit den offenen Entscheiden. Nur Planung, keine Umsetzung ohne Auftrag. Für Fehler issue-plan verwenden."
---

# Enhancement Plan (Features und Etappen)

<!-- Verwaltet von ai-development. Änderungen im Repo ai-development machen, nicht hier: ein Update überschreibt diese Datei. -->

Zuerst `agent-docs/planning-ground-rules.md` lesen. Dort stehen die gemeinsamen Regeln aller Planungs-Skills. Diese Datei ergänzt nur die Schritte für Features. Projektbezogenes (Fachgrundlage, Prüfbefehl, Auswirkungsbereiche) steht in `AGENTS.md` und `agent-docs/project-checks.md`.

Was der Mensch bei jedem Feature erwartet, ohne es wiederholen zu müssen: verstehen, was fachlich gebraucht wird, es in das Bestehende einfügen statt ein Parallelsystem zu bauen, sicherstellen, dass nichts kaputtgeht, und einen Plan in kleinen, prüfbaren Schritten liefern, mit den Entscheiden klar ausgewiesen.

Regeln, die vor Hilfsbereitschaft gehen:

- **Fragen statt annehmen.** Fakten belegen (Abschnitt der Fachgrundlage, `datei:zeile`, URL). Entscheide (Verhalten, Standardwerte, Texte, Umfang) als Frage stellen, Empfehlung zuerst.
- **Nur planen.** Keinen Code ändern, nicht committen, nichts auf GitHub posten, ausser der Mensch verlangt es in derselben Nachricht.
- **Erst belegen, dann behaupten.**

## 1. Stand und Grundlage

- Mit dem Stand beginnen: nicht begonnen, teilweise umgesetzt oder erledigt in PR #N (dann nur den Rest planen). Prüfen mit `git log --oneline -S"<begriff>"`, `gh issue list/pr list --search ... --state all` und `docs/adr/`.
- Den betroffenen Teil der Fachgrundlage (in `AGENTS.md` genannt) vollständig lesen, dazu offene Punkte und vorhandene Testfälle.
- Bei einem Issue: `gh issue view <n> --comments`. Bedürfnis und vorgeschlagene Lösung trennen. Der Plan dient dem Bedürfnis.
- Ist eine Anforderung unklar, widersprüchlich oder fachlich falsch, das offen sagen und eine bessere Variante empfehlen.

## 2. Recherche (nur wenn nötig)

Für Teile, die von aussen abhängen (Bibliotheken, externe Dienste, Kubernetes, Browser-APIs): die offizielle Doku und das Changelog der eingesetzten Version lesen, mit URL belegen. Keine allgemeine Marktrecherche.

## 3. Code studieren

- `AGENTS.md` (Repo-Karte) und die betroffenen Module lesen.
- Was existiert schon und lässt sich erweitern (Typen, Funktionen, Handler, Komponenten, Konfigurationsfelder)? **Bestehendes erweitern statt duplizieren**, jedes neue Modul und jede neue Schnittstelle begründen.
- Wer darf was? Wo wird das serverseitig geprüft?
- Was macht es grösser, als es aussieht: Konfiguration und Abwärtskompatibilität, Zeitzonen, Datenschutz, Fehlerfälle, Doku, Deployment (Helm, Manifeste).

## 4. Auswirkungen

`agent-docs/impact-analysis-checklist.md` und `agent-docs/project-checks.md` («Auswirkungen») vollständig durchgehen.

## 5. Der Plan

Gegen `agent-docs/plan-review-checklist.md` prüfen und einmal selbst durchlesen, bevor er als fertig gilt. In dieser Reihenfolge:

1. **Stand und Zusammenfassung:** Stand in einer Zeile, dann 3 Zeilen in einfacher Sprache, was die Benutzer danach können.
2. **Ziel:** das Bedürfnis in zwei Sätzen, und was ausdrücklich nicht dazugehört.
3. **Vom Menschen zu prüfen:** Verhaltensänderungen, Datenmigrationen, Standardwerte, Texte, alles, was eine Freigabe braucht.
4. **Entwurf:** Datenmodell, Schnittstellen, Logik und Rechteprüfung, Oberfläche, Konfiguration und Deployment.
5. **Schritte:** geordnet, jeder einzeln lieferbar und prüfbar, Dateien pro Schritt (neu oder geändert), Vorschlag für die PR-Aufteilung.
6. **Auswirkungen:** Ergebnis pro Bereich und die Aussage, was für Bestehendes unverändert bleibt.
7. **Tests und Prüfung:** Tests pro Schicht (`agent-docs/testing-principles.md`), als Testliste im Format von `plan.md`, der Prüfbefehl aus `AGENTS.md`, Anpassungen an `AGENTS.md` und Doku, ein manueller Ablauf in einfacher Sprache.
8. **Offene Entscheide:** nur, was der Mensch entscheiden muss, jeweils mit Empfehlung.
   Entscheide, die über die Etappe hinaus gelten, als ADR-Entwurf vorschlagen (`agent-docs/plans-and-adrs.md`).
9. **Risiken und Zurückgestelltes.**

Vor jeder Änderung die Freigabe des Menschen einholen (Plan-Modus, Plan im Chat oder Plan-Dokument). Mit der Empfehlung beginnen, keine Aufzählung verworfener Varianten.

Soll in einem neuen Chat oder mit einem anderen Werkzeug umgesetzt werden, die eigenständige Übergabe aus `planning-ground-rules.md` nach `WIP/<thema>/` schreiben.
