# Sprechernotizen: Freitags deployen ohne Angst
Blaupause für Anna Berger · Training · 30 Min. · ca. 25 Backend-Entwicklerinnen, -Entwickler und Teamleads

**Legende:** 🧍 Haltung oder Bewegung · 🗣 Stimme (↗ hoch, ↘ runter, ⏸ Pause, 🔉 leiser, 🔊 lauter) · 👀 Blick · ⟲ einigen und prüfen · ❓ vorbereitete Frage · 😊 Rapport oder Humor · ⏱ Zeitcheck · 🅿 Parkplatz · `S5·b2` = Folie 5, Schritt 2 (→ einmal pro Schritt)

## Überblick

| Uhr | Block | Folien |
|---|---|---|
| 00:00 | Eröffnung | S1 |
| 00:45 | Hook | S2 |
| 01:30 | Wissenskreis | S3 |
| 04:00 | Takeaways | S4 |
| 05:00 | T1 Liefert täglich kleine Änderungen aus | S5–S10 |
| 12:30 | T2 Rollt mit einem Klick zurück | S11–S14 |
| 19:00 | T3 Beobachtet nach dem Deploy drei Zahlen | S15–S17 |
| 24:30 | Zusammenfassung und Fragen | S18 |
| 27:30 | Abschluss | S19 |
| 28:00 | Puffer | – |

**Takeaways:** T1 Liefert täglich kleine Änderungen aus · T2 Rollt mit einem Klick zurück · T3 Beobachtet nach dem Deploy drei Zahlen

**Wissenskreis: darauf hören und abhaken**
- kleine Änderungen, Code-Review, Tests, CI → T1
- Canary-Releases → T1 (S7) und T2
- einfacher Rollback, Feature-Flags → T2
- Monitoring, Alarme, Dashboards → T3
- alles andere, das du kennst → einbauen · sonst 🅿

## 00:00–00:45 · Eröffnung · S1
**Haltung:** 🧍 zum Sweet Spot, links vom Bildschirm · Füße 10–30 s still · Hände unten · Zeigefinger berühren die Daumen
**Sagen:** „Guten Morgen, ich bin Anna Berger.“ ↘
**Sagen:** „Ich helfe Engineering-Teams, Änderungen auszuliefern, ohne dabei Schlaf zu verlieren.“
**Stimme:** ruhig, sicher · **Blick:** 👀 jede Person eine halbe Sekunde

## 00:45–01:30 · Hook · S2
**Sagen (langsam, still):** „Ich zeige euch, wie ihr an jedem Wochentag ohne Angst deployt – damit ihr eure Abende und Wochenenden zurückbekommt.“ ↘ ⏸

## 01:30–04:00 · Wissenskreis · S3
**Sagen:** „Bevor wir starten, möchte ich wissen, was ihr denkt. Nehmt euch 30 Sekunden und schreibt die drei wichtigsten Dinge auf, die ein Deployment sicher machen.“
- ⏱ 30 s · 👀 Blick schweifen lassen, nicht auf die Uhr
**Sagen:** „Einigt euch jetzt in 30 Sekunden mit eurem Nachbarn auf eure Nummer eins. Bestimmt, wer berichtet.“
**Sagen:** „Und – was habt ihr? Ruft es einfach rein!“
- 🧍 zum Flipchart · jede Antwort aufschreiben · ihre Worte, nicht deine
- zurück zum Sweet Spot

## 04:00–05:00 · Takeaways · S4
**Sagen:** „Das zeige ich euch heute.“
- ⏸ 5 s · lesen lassen · nicht vorlesen
**Sagen:** „Ich zeige euch drei Gewohnheiten, mit denen ihr an jedem Wochentag deployen könnt.“

## 05:00–12:30 · T1 Liefert täglich kleine Änderungen aus · S5–S10
**Sagen (S5·b0):** „Ich zeige euch, warum das kleinste Deployment das sicherste ist – damit der Wochentag keine Rolle mehr spielt.“
- „kleine Änderungen“ auf dem Flipchart abhaken
- S6·b0 Aussage · wirken lassen · 👀 Blick schweifen lassen
- S6·b1 😊 4× · unsere eigenen Q3-Daten, keine Anbieterzahl [eure Daten]
- S6·b2 11 Min. · „Das ist ein Kaffee, kein Wochenende.“
- S7·b0 gleiche Aussage, jetzt das Wie
- S7·b1 Build · jeder Merge · S7·b2 Canary · 5 % für 10 Min. · S7·b3 Alle · automatisch, wenn grün
**Sagen (S7·b3):** ❓ Q1 [Expertise] „Alle mit Rufbereitschaft: Was prüft ihr als Erstes, wenn ein Deployment schiefgeht? Erzählt es den anderen.“
- ⟲ S8 einigen und prüfen · Aktivitätswechsel
**Sagen (S8·b0):** „Nehmt euch 30 Sekunden und schreibt eure Antwort auf.“
**Sagen (S8·b2):** ❓ Q2 [Leitfrage] „Welches Deployment ist riskanter: 40 Zeilen am Freitag oder 4.000 Zeilen am Dienstag? Dreht euch zu eurem Nachbarn und EINIGT euch auf eine Antwort. Bestimmt, wer berichtet.“
**Sagen (S8·b3):** „Und – was habt ihr?“ → Antwort: 4.000 Zeilen am Dienstag · „Ihr habt das wirklich drauf.“
- 😊 Denksportaufgabe · den geteilten Raum genießen
**Sagen (S9·b0):** „Mal sehen, ob ihr das verstanden habt. Nehmt euch 60 Sekunden und schreibt auf: Erklärt, warum ein kleineres Deployment sicherer ist als ein großes.“
- 🧍 durch den Raum gehen · eine richtige Antwort finden: weniger kann kaputtgehen, die Ursache ist leicht zu finden, der Rollback ist klein
**Sagen (S9·b1):** „Ich sehe, du hast es richtig. Magst du deine Antwort mit allen teilen?“ · „Kreist auf Seite 2 eures Handouts Ja oder Nein ein. Wenn ihr Nein eingekreist habt: kein Problem, das kommt noch. Lasst uns in der Pause reden.“
**Sagen (S10·b0):** „Mal sehen, ob es sitzt.“
**Sagen (S10·b1):** ❓ Q3 [Erinnerung] „Unter welcher Zeilenzahl wollen wir bleiben?“ → 200
**Sagen (S10·b2):** ❓ Q4 [Erinnerung] „Welcher Anteil des Traffics geht an den Canary, und wie lange?“ → 5 % für 10 Minuten
**Sagen (S10·b3):** ❓ Q5 [Leitfrage] „Was passiert mit der Rollback-Zeit, wenn die Änderung größer wird?“ → sie wächst
**Sagen:** „Ihr habt das wirklich drauf. Welche Fragen habt ihr zu kleinen Änderungen?“
- 🔀 Blick-Ablenkung, falls verloren: „Schreibt das auf.“ / „Schaut auf Seite 1 eures Handouts.“
- ⏱ 12:30 → S11

## 12:30–19:00 · T2 Rollt mit einem Klick zurück · S11–S14
**Sagen (S11·b0):** „Ich zeige euch, wie ihr ein schlechtes Deployment in unter zwei Minuten rückgängig macht, ohne jemanden um Erlaubnis zu fragen.“
- „einfacher Rollback“ und „Feature-Flags“ abhaken
**Sagen (S12·b0):** „Schreibt euch diese vier Schritte auf.“
- 🧍 ein Schritt zum Bildschirm · einmal zeigen · zurück
- S12·b1 Erkennen · der Alarm verlinkt das Deployment
- S12·b2 Rollback auslösen · wer Rufbereitschaft hat · kein Ticket
- S12·b3 Prüfen · die drei Zahlen erholen sich
- S12·b4 Eine Zeile in den Team-Channel
**Sagen (S12·b4):** ❓ Q6 [Relevanz] „Wie lange würde ein Rollback bei eurem Service heute dauern?“
- 😊 S13 Geschichte mit gutem Ende [deine Geschichte] · 🔉 leiser · langsamer
- S13·b1 03:02 Deployment, 03:04 Alarm · S13·b2 03:06 ein Klick · S13·b3 03:13 grün · zurück ins Bett ↗ ↘
**Sagen (S14·b0):** „Mal sehen, ob es sitzt.“
**Sagen (S14·b1):** ❓ Q7 [Erinnerung] „Was ist der erste Schritt, wenn der Alarm kommt?“ → erkennen
**Sagen (S14·b2):** ❓ Q8 [Erinnerung] „Wer darf den Rollback auslösen?“ → wer Rufbereitschaft hat
**Sagen (S14·b3):** ❓ Q9 [Leitfrage] „Warum schreibt ihr danach eine Zeile in den Channel?“ → damit die Nächsten daraus lernen und jemand den Fix übernimmt
**Sagen:** „Ihr habt das wirklich drauf. Welche Fragen habt ihr zum Rollback?“
- ⏱ 19:00 → S15

## 19:00–24:30 · T3 Beobachtet nach dem Deploy drei Zahlen · S15–S17
**Sagen (S15·b0):** „Ich zeige euch die drei Zahlen, die euch innerhalb von zehn Minuten sagen, ob ein Deployment gesund ist.“
- „Monitoring“ abhaken
**Sagen (S16·b0):** „Schreibt euch diese drei auf.“
- S16·b1 Fehler · bewegen sich als Erstes
- S16·b2 Latenz · die langsamen Ausreißer, nicht der Durchschnitt
- S16·b3 Auslastung · CPU, Speicher, Queues · „Schaut euch das an … ziemlich praktisch, oder?“
**Sagen (S17·b0):** ❓ Q10 [Relevanz] „Welche der drei Zahlen hätte euren letzten Vorfall gezeigt?“
- drei Antworten sammeln · zurück zum Hook: Abende und Wochenenden

## 24:30–27:30 · Zusammenfassung und Fragen · S18
- S18·b0 auf dieser Folie bleiben · lesen lassen
**Sagen (S18·b1, langsam):** „Ihr habt gerade drei Gewohnheiten gelernt, mit denen ihr an jedem Wochentag deployen könnt – und eure Abende und Wochenenden zurückbekommt.“ ↘
**Sagen:** „Liefert vor nächstem Freitag eine Änderung unter 200 Zeilen aus, hinter einem Feature-Flag.“
**Sagen:** „Welche Fragen habt ihr zum angstfreien Deployen?“
- ⏸ volle 7 s warten · 🧍 still · 👀 Blick schweifen lassen
- jede Frage: ein Schritt zur fragenden Person · umformulieren · dem ganzen Raum antworten · „Hilft dir das?“
- zurück zu den 🅿-Themen

## 27:30–28:00 · Abschluss · S19
**Sagen:** „Ich habe euch versprochen, dass wir um halb enden – es ist halb. Wer noch Fragen hat: Ich bleibe gern noch da.“
**Sagen:** „Danke für eure tollen Fragen.“ 🔉 gleichmäßiges Tempo
**Sagen:** „Ich wünsche euch einen entspannten Freitag.“
- 🧍 vom Sweet Spot weggehen · Applaus

## Wahrscheinliche Fragen
- **„Ohne Change-Board dürfen wir nicht deployen.“** → mit Flags anfangen: dunkel deployen, mit dem Board freigeben · das Board genehmigt das Release, nicht das Deployment
- **„Unsere Tests dauern eine Stunde.“** → kleine Änderungen verkleinern, was getestet werden muss · die langsame Suite nach dem Canary laufen lassen
- **„Was ist mit Datenbank-Migrationen?“** → erst erweitern, dann verkleinern: zuerst hinzufügen, später entfernen, jeder Schritt klein und umkehrbar
- **„Sind 200 Zeilen nicht willkürlich?“** → ja, es ist unsere Grenze · findet eure aus euren eigenen fehlgeschlagenen Deployments
- **„Wer entscheidet, ob der Canary gesund ist?“** → die drei Zahlen, automatisch · Menschen schauen sich die Ausnahmen an
- **„Heißt das nicht mehr Deployments, die man beaufsichtigen muss?“** → jedes braucht weniger Aufsicht · die Pipeline schaut hin, ihr bekommt den Alarm
- **„Was, wenn der Rollback selbst fehlschlägt?“** → mit einer kleinen Änderung nach vorn reparieren · und den Rollback an einem ruhigen Dienstag üben
- **Parkplatz-Satz:** „Danke für die Frage. Sie liegt etwas außerhalb des heutigen Themas, deshalb parke ich sie hier, und ich komme vor dem Ende darauf zurück.“
