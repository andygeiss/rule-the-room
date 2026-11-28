# Entscheidungen: Freitags deployen ohne Angst
Sprache: Deutsch · Anrede: du/ihr · Format: Training (Präsenz) · Dauer: 30 Min. · Publikum: Backend-Entwicklerinnen, -Entwickler und Teamleads, ca. 25 · Vortragende: Anna Berger (fiktiv) · Persönlichkeit: Fascinator
Verhaltensänderung: vor nächstem Freitag mindestens eine Änderung unter 200 Zeilen hinter einem Feature-Flag ausliefern

Jeder Eintrag ist die Empfehlung des Skills, übernommen mit „nimm einfach deine Empfehlungen“ (Standard). Die Anrede du/ihr ist bewusst gewählt: Das Team duzt sich intern. Die Zahlen sind beispielhaft und gehören zum fiktiven Team; ersetze sie vor dem Vortrag durch eure eigenen.

## Rahmen (Runde 0)
- **Sprache:** Deutsch. Angeboten: English · gemischt.
- **Anrede:** du/ihr (internes Engineering-Team, das sich duzt). Angeboten: Sie.
- **Publikum:** Backend-Entwicklerinnen, -Entwickler und Teamleads einer Plattform-Organisation, 20–30 Personen, die höchstens wöchentlich deployen und Freitags-Deployments meiden (Standard: das engste Profil). Angeboten: CTOs mit Budgetentscheidung · Einsteiger auf einem Meetup.
  - Schmerzpunkte: große riskante Releases, Vorfälle am Wochenende, Rollbacks, die Stunden dauern, Change-Freezes vor Feiertagen.
  - Freudepunkte: entspannte Freitage, schnelles Feedback auf die eigene Arbeit, das Vertrauen, ausliefern zu dürfen.
- **Format:** Training, 30 Min., Besprechungsraum mit Bildschirm und Flipchart (Standard). Angeboten: Keynote 20 Min. beim All-Hands · Webinar 30 Min.
- **Vortragende:** „Ich präsentiere“ (Standard).

## Glaubwürdigkeit (Runde 1)
- **Persönlichkeit:** Fascinator (Standard aus dem Gespräch: plant gern, liebt Daten und überraschende Fakten). Angeboten: Inspirer · Energizer · Performer.
- **Credential:**
  > Ich helfe Engineering-Teams, Änderungen auszuliefern, ohne dabei Schlaf zu verlieren.

  Angeboten: „Ich helfe Teams, aus dem Release-Tag einen ganz normalen Tag zu machen.“ · „Ich helfe Menschen in Rufbereitschaft, ihre Wochenenden ohne Alarm zu verbringen.“
- **Eröffnung:** klassisch: Name → Credential → Hook → Wissenskreis (Standard).

## Haupt-Hook
> Ich zeige euch, wie ihr an jedem Wochentag ohne Angst deployt – damit ihr eure Abende und Wochenenden zurückbekommt.

Fünf-Kriterien-Check: Warum (Freiheit) ✓ · Was (an jedem Tag deployen) ✓ · WIIFM ✓ · vertraute Wörter ✓ · ein Satz ✓.
Angeboten: erfolgsorientiert „…doppelt so oft ausliefert, mit halb so vielen Vorfällen…“ · freudeorientiert „…euch wieder auf den Release-Tag freut…“.

## Wissenskreis
> Bevor wir starten, möchte ich wissen, was ihr denkt. Nehmt euch 30 Sekunden und schreibt die drei wichtigsten Dinge auf, die ein Deployment sicher machen.

Variante: Paare und Berichtende, Antworten auf dem Flipchart.
Erwartete Antworten → Takeaway: kleine Änderungen / gutes Review → T1 · Tests und CI → T1 · einfacher Rollback / Feature-Flags → T2 · Canary-Releases → T1, T2 · Monitoring und Alarme → T3.
Angeboten: „…die drei wichtigsten Eigenschaften eines guten Release-Prozesses?“ · weglassen.

## Takeaways
1. **T1** Liefert täglich kleine Änderungen aus (Konzept)
2. **T2** Rollt mit einem Klick zurück (Algorithmus)
3. **T3** Beobachtet nach dem Deploy drei Zahlen (Konvention)

Satz zur Enthüllung:
> Ich zeige euch drei Gewohnheiten, mit denen ihr an jedem Wochentag deployen könnt.

Reihenfolge: logisch (b), weil T2 und T3 auf kleinen Änderungen aus T1 aufbauen. Angeboten: nach Schmerzpunkt (Rollback zuerst) · schneller Erfolg zuerst (drei Zahlen zuerst).

Lektions-Hooks:
- **T1:** „Ich zeige euch, warum das kleinste Deployment das sicherste ist – damit der Wochentag keine Rolle mehr spielt.“
- **T2:** „Ich zeige euch, wie ihr ein schlechtes Deployment in unter zwei Minuten rückgängig macht, ohne jemanden um Erlaubnis zu fragen.“
- **T3:** „Ich zeige euch die drei Zahlen, die euch innerhalb von zehn Minuten sagen, ob ein Deployment gesund ist.“

## Engagement-Plan
Intensität: volle 7/20 (Standard für Trainings).

| ID | Typ | Folie | Frage | Erwartete Antwort |
|---|---|---|---|---|
| Q1 | [Expertise] | S7 | „Alle mit Rufbereitschaft: Was prüft ihr als Erstes, wenn ein Deployment schiefgeht? Erzählt es den anderen.“ | Logs, Dashboards, „Was hat sich geändert?“ |
| Q2 | [Leitfrage] | S8 | „Welches Deployment ist riskanter: 40 Zeilen am Freitag oder 4.000 Zeilen am Dienstag?“ | 4.000 Zeilen am Dienstag |
| Q3 | [Erinnerung] | S10 | „Unter welcher Zeilenzahl wollen wir bleiben?“ | 200 |
| Q4 | [Erinnerung] | S10 | „Welcher Anteil des Traffics geht an den Canary, und wie lange?“ | 5 % für 10 Minuten |
| Q5 | [Leitfrage] | S10 | „Was passiert mit der Rollback-Zeit, wenn die Änderung größer wird?“ | sie wächst, weil mehr kaputtgehen und mehr zurückgenommen werden muss |
| Q6 | [Relevanz] | S12 | „Wie lange würde ein Rollback bei eurem Service heute dauern?“ | (ihre Antworten) |
| Q7 | [Erinnerung] | S14 | „Was ist der erste Schritt, wenn der Alarm kommt?“ | Erkennen: prüfen, ob der Alarm euer Deployment betrifft |
| Q8 | [Erinnerung] | S14 | „Wer darf den Rollback auslösen?“ | wer Rufbereitschaft hat, ohne Freigabe |
| Q9 | [Leitfrage] | S14 | „Warum schreibt ihr danach eine Zeile in den Channel?“ | damit die Nächsten daraus lernen und jemand den Fix übernimmt |
| Q10 | [Relevanz] | S17 | „Welche der drei Zahlen hätte euren letzten Vorfall gezeigt?“ | (ihre Antworten) |

Einigen und prüfen: einmal, bei Q2 (S8). Aktivitätswechsel: Wissenskreis (01:30), Einigen und prüfen (09:00), Benchmark (10:30), Fragen (24:30).

## Rapport-Momente (Fascinator)
1. **Überraschender Fakt** auf S6: die eigenen Zahlen des Teams, nicht die eines Anbieters („4× weniger fehlgeschlagene Deployments unter 200 Zeilen“).
2. **Analytische Geschichte mit gutem Ende** auf S13: der Rollback um 3 Uhr nachts, der elf Minuten dauerte **[deine Geschichte]**.
3. **Denksportaufgabe** auf S8: 40 gegen 4.000 Zeilen.

## Verständnis-Checks
Mündliche Wiederholung nach T1 (S10) und T2 (S14), ein Benchmark-Check für das Konzept aus T1 (S9), eine Relevanzfrage zu T3 (S17) statt einer dritten Wiederholung, weil die Zusammenfassung direkt folgt. Keine eigenständige Prüfung (30 Minuten). Angeboten: nur mündliche Wiederholung pro Takeaway · eine Wiederholung vor dem Abschluss.

Benchmark B1 (S9):
> Mal sehen, ob ihr das verstanden habt. Nehmt euch 60 Sekunden und schreibt auf: Erklärt, warum ein kleineres Deployment sicherer ist als ein großes.

Gesuchte Antwort: Weniger kann kaputtgehen, die Ursache ist leicht zu finden, und der Rollback ist klein.

## Abschluss
> Ihr habt gerade drei Gewohnheiten gelernt, mit denen ihr an jedem Wochentag deployen könnt – und eure Abende und Wochenenden zurückbekommt.

- Handlungsaufforderung: „Liefert vor nächstem Freitag eine Änderung unter 200 Zeilen aus, hinter einem Feature-Flag.“
- Fragenaufruf: „Welche Fragen habt ihr zum angstfreien Deployen?“
- Pünktlich enden: „Ich habe euch versprochen, dass wir um halb enden – es ist halb. Wer noch Fragen hat: Ich bleibe gern noch da.“
- Dank: „Danke für eure tollen Fragen.“ Verabschiedung: „Ich wünsche euch einen entspannten Freitag.“
- Angeboten: „…drei Gewohnheiten, die den Release-Tag zu einem ganz normalen Tag machen.“ · Dank „…dafür, dass ihr so ein großartiges Publikum wart“.

## Design
- Quelle: Apple-Liquid-Glass-Standard, automatisch hell und dunkel (Standard; keine DESIGN.md in diesem Repository).
- Dichte: ausgewogen (b), der Standard für Trainings.
- Schrift: drei Rollen, Fokus > Titel > Fließtext; der aktuelle Schritt ist immer der größte Text. Keine Emojis auf Folien.
- Übergänge und Schritte: beim Bauen gewählt (keine Nutzerentscheidung). Zwei Morph-Ketten (S4 → S5, S6 → S7), drei Abschnittswechsel (S11, S15, S18), fünf ruhige Folien (S2, S3, S8, S9, S17), alle drei Schrittmodi.

## Lieferumfang
Alle vier als Markdown und HTML (Standard). Handout-Papier: A4. Kontaktzeile: anna.berger@example.com.

## Zeitplan
| Uhr | Block | Folien |
|---|---|---|
| 00:00–00:45 | Eröffnung: Name, Credential | S1 |
| 00:45–01:30 | Haupt-Hook | S2 |
| 01:30–04:00 | Wissenskreis | S3 |
| 04:00–05:00 | Takeaways enthüllen | S4 |
| 05:00–12:30 | T1 Liefert täglich kleine Änderungen aus | S5–S10 |
| 12:30–19:00 | T2 Rollt mit einem Klick zurück | S11–S14 |
| 19:00–24:30 | T3 Beobachtet nach dem Deploy drei Zahlen | S15–S17 |
| 24:30–27:30 | Zusammenfassung und Fragen | S18 |
| 27:30–28:00 | Abschluss | S19 |
| 28:00–30:00 | Puffer (pünktlich enden) | – |
