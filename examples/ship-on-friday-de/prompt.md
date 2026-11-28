<!-- rule-the-room:prompt v1 -->
# Rebuild: Freitags deployen ohne Angst

Use the `rule-the-room` skill in **pipeline mode**. Every decision below is final.
Don't ask questions, don't offer options and don't change any line marked VERBATIM.
Write all deliverables to `examples/ship-on-friday-de/`, overwriting existing files.

Generated: 2026-11-28 · Skill commit: 1aeb4a2

## Frame
Language: Deutsch · Address: du/ihr (the handout addresses each reader as du) · Format: Training · Duration: 30 min · Setting: meeting room with a screen and a flipchart · Audience: backend engineers and team leads of one platform organization, 20–30 people, who deploy weekly or less and avoid Friday deploys; the team uses du internally
Presenter: Anna Berger (fictional) · Personality: Fascinator · Behavior change: vor nächstem Freitag mindestens eine Änderung unter 200 Zeilen hinter einem Feature-Flag ausliefern
Pain points: große riskante Releases, Vorfälle am Wochenende, Rollbacks, die Stunden dauern, Change-Freezes vor Feiertagen · Pleasure points: entspannte Freitage, schnelles Feedback auf die eigene Arbeit, das Vertrauen, ausliefern zu dürfen
Opening move: classic (name → credential → hook → circle of knowledge)
Typography: German quotes „…“, a non-breaking space before units (30 s, 5 %, 11 Min.), numbers as 4.000

## Verbatim lines
- Name: "Guten Morgen, ich bin Anna Berger."
- Credential: "Ich helfe Engineering-Teams, Änderungen auszuliefern, ohne dabei Schlaf zu verlieren."
- Main hook: "Ich zeige euch, wie ihr an jedem Wochentag ohne Angst deployt – damit ihr eure Abende und Wochenenden zurückbekommt."
- Circle of knowledge: "Bevor wir starten, möchte ich wissen, was ihr denkt. Nehmt euch 30 Sekunden und schreibt die drei wichtigsten Dinge auf, die ein Deployment sicher machen." (variant: pairs and relayers, flipchart) · Predicted answers → T#: kleine Änderungen, Code-Review, Tests, CI → T1 · Canary-Releases → T1, T2 · einfacher Rollback, Feature-Flags → T2 · Monitoring, Alarme, Dashboards → T3
- Takeaway reveal: "Ich zeige euch drei Gewohnheiten, mit denen ihr an jedem Wochentag deployen könnt."
- Benchmark B1 (S9): "Mal sehen, ob ihr das verstanden habt. Nehmt euch 60 Sekunden und schreibt auf: Erklärt, warum ein kleineres Deployment sicherer ist als ein großes." · Answer: weniger kann kaputtgehen, die Ursache ist leicht zu finden, der Rollback ist klein
- Close: "Ihr habt gerade drei Gewohnheiten gelernt, mit denen ihr an jedem Wochentag deployen könnt – und eure Abende und Wochenenden zurückbekommt." · Call to action: "Liefert vor nächstem Freitag eine Änderung unter 200 Zeilen aus, hinter einem Feature-Flag." · Question request: "Welche Fragen habt ihr zum angstfreien Deployen?" · End on time: "Ich habe euch versprochen, dass wir um halb enden – es ist halb. Wer noch Fragen hat: Ich bleibe gern noch da." · Thank-you: "Danke für eure tollen Fragen." · Pleasantry: "Ich wünsche euch einen entspannten Freitag."
- Contact line: "anna.berger@example.com"

## Takeaways
| ID | Takeaway (VERBATIM) | Shape | Lesson hook (VERBATIM) |
|---|---|---|---|
| T1 | Liefert täglich kleine Änderungen aus | concept | "Ich zeige euch, warum das kleinste Deployment das sicherste ist – damit der Wochentag keine Rolle mehr spielt." |
| T2 | Rollt mit einem Klick zurück | algorithm | "Ich zeige euch, wie ihr ein schlechtes Deployment in unter zwei Minuten rückgängig macht, ohne jemanden um Erlaubnis zu fragen." |
| T3 | Beobachtet nach dem Deploy drei Zahlen | convention | "Ich zeige euch die drei Zahlen, die euch innerhalb von zehn Minuten sagen, ob ein Deployment gesund ist." |

Order: logical, because T2 and T3 rely on small changes from T1.

## Engagement
Intensity: full 7/20 · Understanding checks: oral review after T1 (S10) and T2 (S14), benchmark B1 for T1 (S9), relevance question for T3 (S17), no independent assessment

| ID | Type | Slide | Question (VERBATIM) | Expected answer |
|---|---|---|---|---|
| Q1 | [Expertise] | S7 | "Alle mit Rufbereitschaft: Was prüft ihr als Erstes, wenn ein Deployment schiefgeht? Erzählt es den anderen." | Logs, Dashboards, „Was hat sich geändert?“ |
| Q2 | [Leitfrage] | S8 | "Welches Deployment ist riskanter: 40 Zeilen am Freitag oder 4.000 Zeilen am Dienstag?" | 4.000 Zeilen am Dienstag |
| Q3 | [Erinnerung] | S10 | "Unter welcher Zeilenzahl wollen wir bleiben?" | 200 |
| Q4 | [Erinnerung] | S10 | "Welcher Anteil des Traffics geht an den Canary, und wie lange?" | 5 % für 10 Minuten |
| Q5 | [Leitfrage] | S10 | "Was passiert mit der Rollback-Zeit, wenn die Änderung größer wird?" | sie wächst |
| Q6 | [Relevanz] | S12 | "Wie lange würde ein Rollback bei eurem Service heute dauern?" | (ihre Antworten) |
| Q7 | [Erinnerung] | S14 | "Was ist der erste Schritt, wenn der Alarm kommt?" | erkennen |
| Q8 | [Erinnerung] | S14 | "Wer darf den Rollback auslösen?" | wer Rufbereitschaft hat |
| Q9 | [Leitfrage] | S14 | "Warum schreibt ihr danach eine Zeile in den Channel?" | damit die Nächsten daraus lernen und jemand den Fix übernimmt |
| Q10 | [Relevanz] | S17 | "Welche der drei Zahlen hätte euren letzten Vorfall gezeigt?" | (ihre Antworten) |

Agree-and-see: S8 on Q2, answer as the last beat · Rapport moments (Fascinator): surprising fact S6 b1 („4× weniger fehlgeschlagene Deployments unter 200 Zeilen“, [eure Daten]) · brainteaser S8 · analytical story with a happy ending S13, the 3 a.m. rollback that took eleven minutes [deine Geschichte]

## Timing plan
| Clock | Block | Slides |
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

## Slides
Density: balanced · Count: 19
| ID | Layout | at | Transition (morph names) | Beat mode | Beats | Headline (VERBATIM if scripted) |
|---|---|---|---|---|---|---|
| S1 | title | 00:00 | fade | – | 0 | Freitags deployen ohne Angst (kicker „Plattform-Training“) |
| S2 | hook | 00:45 | still | – | 0 | the main hook |
| S3 | statement | 01:30 | still | – | 0 | Was sind die drei wichtigsten Dinge, die ein Deployment sicher machen? |
| S4 | list | 04:00 | fade | – | 0 | T1–T3 (morph names t1, t2, t3) |
| S5 | section | 05:00 | morph (t1) | – | 0 | Liefert täglich kleine Änderungen aus |
| S6 | evidence | 05:45 | fade | build | 2 | Kleine Deployments scheitern seltener – und erholen sich schneller · b1 „4×“ weniger fehlgeschlagene Deployments unter 200 Zeilen · b2 „11 Min.“ mittlere Wiederherstellung, vorher 3 Std. |
| S7 | evidence | 07:15 | morph (claim) | stack | 3 | same claim · flow Build (bei jedem Merge) → Canary 5 % (10 Minuten) → Alle (wenn alle drei grün bleiben) |
| S8 | statement | 09:00 | still | build | 3 | Welches Deployment ist riskanter: [b1 mark] 40 Zeilen am Freitag oder [b2 mark] 4.000 Zeilen am Dienstag? · b3 „4.000 Zeilen am Dienstag. Größe schlägt Kalender.“ |
| S9 | statement | 10:30 | still | build | 1 | Erklärt, warum ein kleineres Deployment sicherer ist als ein großes. · b1 „Kreist auf Seite 2 eures Handouts Ja oder Nein ein“ |
| S10 | list | 11:30 | fade | focus | 3 | oral review Q3–Q5 |
| S11 | section | 12:30 | section | – | 0 | Rollt mit einem Klick zurück |
| S12 | steps | 13:15 | fade | build | 4 | Rollback ist ein Knopf, kein Projekt · Erkennen: Der Alarm nennt euer Deployment · Rollback auslösen, ohne Freigabe · Prüfen, ob sich die drei Zahlen erholen · Eine Zeile in den Team-Channel schreiben |
| S13 | evidence | 15:30 | fade | stack | 3 | Der Rollback um 3 Uhr nachts dauerte elf Minuten, kein Wochenende · timeline 03:02 Deployment, 03:04 Alarm (b1) · 03:06 ein Klick (b2) · 03:13 alles grün (b3) |
| S14 | list | 17:30 | fade | focus | 3 | oral review Q7–Q9 |
| S15 | section | 19:00 | section | – | 0 | Beobachtet nach dem Deploy drei Zahlen |
| S16 | evidence | 19:45 | fade | focus | 3 | Drei Zahlen zeigen, ob ein Deployment gesund ist · Fehler / Latenz / Auslastung |
| S17 | statement | 23:00 | still | – | 0 | Q10 |
| S18 | list | 24:30 | section | build | 1 | T1–T3 (t1, t2, t3) · b1 the close sentence |
| S19 | end | 27:30 | fade | – | 0 | Danke · contact line |

No image placeholders: S7 is a `.flow` and S13 a `.timeline`, both HTML so their labels keep the three type sizes.

## Design
Source: glass auto (no DESIGN.md)
Resolved tokens: the defaults in `assets/glass.css` at the skill commit above, unchanged (light and dark).
Template chrome in German: help line „← → weiter · N Notizen · P Referentenansicht · T Hell/Dunkel · F Vollbild“, notes „Notizen“, presenter labels („Weiter“, „Schritt“, „Ende“, „im Plan“, „zurück“, „voraus“, „Verstrichen · R zurücksetzen“), print button „Drucken“, footer „Basierend auf der Rule-the-Room-Methode von Jason Teteak“.

## Deliverables
All four as MD + HTML · Handout paper: A4

## Source material
- The team's numbers (illustrative, fictional): deploys under 200 lines fail 4× less often; median recovery fell from 3 h to 11 min after one-click rollback was introduced.
- Pipeline: build on every merge → canary on 5 % of traffic for 10 minutes → everyone, automatically, if errors, latency and saturation stay green.
- Rollback steps: Erkennen (the alert names the deploy) → Rollback auslösen (whoever is on call, no approval) → Prüfen (the three numbers recover) → one line in the team channel.
- Three numbers: Fehler (share of failed requests), Latenz (the slowest 5 % of requests), Auslastung (CPU, memory, queues).
- The 3 a.m. story: deploy 03:02, alert 03:04, rollback 03:06, all green 03:13 [deine Geschichte].
- Likely questions to prepare: change boards, slow tests, database migrations (expand, then contract), "200 lines is arbitrary", who decides canary health, deploy babysitting, failed rollbacks.

## Acceptance checks
- [ ] Files exist: decisions.md, speaker-notes.md/.html, coaching.md/.html, slides.md/.html, handout.md/.html
- [ ] slides.md has exactly 19 slides, numbered S1…S19 as listed above
- [ ] Each slide has the transition, beat mode, beat count and `data-at` listed above; every `morph` slide shares at least one `data-morph` name with the slide before it, and no name repeats within a slide
- [ ] Every slide's notes have one cue per beat (`data-beat` 0…n) and no slide exceeds 5 beats; the takeaways and hook slides have none
- [ ] No scripted sentence from the speaker notes appears on a slide, except the hook, the takeaways, questions the audience must read and the close sentence on the summary slide
- [ ] At every beat of every slide: at most three font sizes, the current beat is the largest text, no emoji, and no element or line of text crosses the safe area
- [ ] Every VERBATIM line appears unchanged in the files that carry it (takeaways in slides, notes and handout)
- [ ] Every Q# appears in the speaker notes with its type tag and slide number
- [ ] The timing table in the speaker notes matches the one above
- [ ] Each HTML file opens offline: stylesheet inlined, no external resource except an optional font
- [ ] All template chrome is German, `<html lang="de">` is set, and the handout prints its Yes/No line on page 2
- [ ] Remaining placeholders are listed in the final report
