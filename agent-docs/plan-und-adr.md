<!-- Verwaltet von ai-development. Änderungen im Repo ai-development machen, nicht hier: ein Update überschreibt diese Datei. -->
# Plan, Testliste und Architekturentscheide

Wo was festgehalten wird, damit Menschen und KI-Werkzeuge über viele Sitzungen hinweg denselben Stand sehen.

## Abgrenzung

| Was | Wo | Hält fest | Lebensdauer |
| --- | --- | --- | --- |
| Testliste der laufenden Etappe | `plan.md` im Repo-Root | *was* als Nächstes gebaut wird, Test für Test | bis die Etappe fertig ist |
| Abgeschlossene Pläne | `docs/plan/` | was in einer Etappe gebaut und entschieden wurde | Archiv, wird nicht mehr geändert |
| Architekturentscheide (ADR) | `docs/adr/` | *warum* etwas so gelöst ist | dauerhaft |
| Übergaben und Notizen | `WIP/<thema>/` | Zwischenstand für eine neue Sitzung oder ein anderes Werkzeug | nicht versioniert |

Steht in einem Plan eine Begründung, die auch nach der Etappe wichtig ist, gehört sie in einen ADR. Der Plan verweist dann darauf.

## `plan.md`

`plan.md` liegt immer im Repo-Root, damit der Ablauf «go» (`arbeitsweise.md`) sie ohne Suche findet. Aufbau:

1. **Kopf:** Titel der Etappe, ein Satz zum Ablauf «go», Quellen (Fachgrundlage, Issues, ADRs).
2. **Übersicht:** Tabelle der Schritte oder Blöcke mit Nummer, Inhalt, Bezug (Issue, Feature) und Stand (`offen`, `in Arbeit`, `erledigt <Datum> (PR #n)`, `ausgelagert nach …`).
3. **Reihenfolge**, wenn sie entschieden wurde, mit Datum.
4. **Ein Abschnitt pro Block:**
   - **Ziel:** was danach geht, in zwei Sätzen.
   - **Grenze:** was ausdrücklich nicht dazugehört.
   - **Entscheide:** mit Buchstaben (A, B, C …) und Datum, damit Tests und Commits darauf verweisen können («Entscheid C»). Was über die Etappe hinaus gilt, zusätzlich als ADR.
   - **Tests:** Checkboxen `- [ ]`, vom einfachsten zum schwierigsten Fall. Jede Zeile beschreibt ein beobachtbares Verhalten (Eingabe und erwartetes Ergebnis), nicht eine Implementierung. Gegenproben und Grenzfälle als eigene Zeilen.
5. **Später (noch nicht für «go»):** Ideen und zurückgestellte Punkte. «go» nimmt nie etwas von hier.

Regeln:

- «go» nimmt den ersten nicht abgehakten Test im ersten offenen Block. Ist ein Block durch einen Schritt des Menschen blockiert, steht 👤 mit dem fehlenden Schritt am Block. «go» geht dann zum nächsten Block weiter und sagt das.
- Nur der Mensch nimmt neue Tests in die Liste auf. Ein Agent schlägt sie vor.
- Eine Testzeile wird erst abgehakt, wenn der Test grün ist und der Prüfbefehl aus `AGENTS.md` gelaufen ist.
- Erledigte und gemergte Blöcke dürfen schon während der Etappe ausgelagert werden, damit `plan.md` übersichtlich bleibt: nach `docs/plan/<etappe>-<bloecke>.md`, in der Übersicht bleibt eine Zeile mit Verweis.
- Ist die Etappe abgeschlossen, wandert der Rest nach `docs/plan/<etappe>-<thema>.md`, und `docs/plan/README.md` bekommt eine Zeile. Danach beginnt eine neue `plan.md`.

## ADR (Architecture Decision Record)

Ein kurzes Dokument zu einem Entscheid, den später jemand hinterfragen könnte: Architektur, Abhängigkeiten, Datenmodell, Schnittstellen, Sicherheit, fachliche Regeln mit Folgen für den Code. Kein ADR für Dinge, die der Code selbst erklärt.

- **Ablage:** `docs/adr/NNNN-kurzer-titel.md`, fortlaufend nummeriert, vierstellig, Titel in Kleinbuchstaben mit Bindestrichen.
- **Aufbau** (höchstens eine Seite):

  ```markdown
  # ADR NNNN: <Entscheid als Aussage>

  - **Status:** vorgeschlagen | angenommen | ersetzt durch NNNN
  - **Datum:** JJJJ-MM-TT

  ## Kontext
  Was ist die Lage, welche Kräfte wirken, warum muss entschieden werden?

  ## Entscheid
  Was gilt ab jetzt, als klare Aussagen.

  ## Folgen
  Was wird dadurch einfacher, was schwieriger, was ist noch offen? Verworfene Varianten mit einem Satz Begründung.
  ```

- **Nie umschreiben:** Einen angenommenen ADR nicht inhaltlich ändern. Ändert sich der Entscheid, einen neuen ADR anlegen und beim alten nur den Status auf «ersetzt durch NNNN» setzen. Kleine Präzisierungen als datierter Nachtrag am Ende.
- **Übersicht:** `docs/adr/README.md` führt eine Tabelle mit Nummer, Titel und Status. Wer einen ADR anlegt oder ersetzt, trägt ihn im selben Change ein.
- **Wer entscheidet:** Ein Agent schreibt ADRs nur als Entwurf mit Status «vorgeschlagen». «angenommen» setzt der Mensch.
- **Wann ein ADR nötig ist:** neue Abhängigkeit mit Gewicht (Framework, Datenbank, Dienst), Änderung an Schnittstelle oder Datenmodell, die andere betrifft, Abweichung von einer Regel in `AGENTS.md`, fachlicher Entscheid, der Code und Tests prägt. Im Zweifel fragen.
