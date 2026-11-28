---
title: Freitags deployen ohne Angst
presenter: Anna Berger
lang: de
---

<!-- S1 · title · at 00:00 · transition: fade -->
Plattform-Training
# Freitags deployen ohne Angst
Anna Berger

Notes:
- [b0] 🧍 zum Sweet Spot, links vom Bildschirm · Füße still · „Guten Morgen, ich bin Anna Berger.“ ↘ · Credential

---

<!-- S2 · hook · at 00:45 · transition: still -->
## Ich zeige euch, wie ihr an jedem Wochentag ohne Angst deployt – damit ihr eure Abende und Wochenenden zurückbekommt.

Notes:
- [b0] 🗣 langsam · still · Hände unten · ↘ bei „zurückbekommt“

---

<!-- S3 · statement · at 01:30 · transition: still -->
Bevor wir starten
## Was sind die drei wichtigsten Dinge, die ein Deployment sicher machen?
30 s schreiben · 30 s einigen · Berichtende

Notes:
- [b0] „Nehmt euch 30 Sekunden …“ · Paare einigen sich · Berichtende rufen rein · Flipchart · auf T1–T3 hören

---

<!-- S4 · list · at 04:00 · transition: fade -->
Das zeige ich euch heute
1. Liefert täglich kleine Änderungen aus     {morph=t1}
2. Rollt mit einem Klick zurück              {morph=t2}
3. Beobachtet nach dem Deploy drei Zahlen    {morph=t3}

Notes:
- [b0] lesen lassen · nicht vorlesen · ⏸ 5 s · „Ich zeige euch drei Gewohnheiten …“

---

<!-- S5 · section · at 05:00 · transition: morph (t1) -->
Teil 1
## Liefert täglich kleine Änderungen aus       {morph=t1}
### Warum das kleinste Deployment das sicherste ist

Notes:
- [b0] Lektions-Hook T1 · „kleine Änderungen“ auf dem Flipchart abhaken

---

<!-- S6 · evidence · at 05:45 · transition: fade · beats: build -->
## Kleine Deployments scheitern seltener – und erholen sich schneller   {morph=claim}
- **4×** weniger fehlgeschlagene Deployments unter 200 Zeilen             {beat=1}
- **11 Min.** mittlere Wiederherstellung, vorher 3 Std.                    {beat=2}

Notes:
- [b0] Aussage · wirken lassen · 👀 Blick schweifen lassen
- [b1] 😊 überraschender Fakt · unsere eigenen Q3-Daten, keine Anbieterzahl [eure Daten]
- [b2] 11 Min. · „Das ist ein Kaffee, kein Wochenende.“

---

<!-- S7 · evidence · at 07:15 · transition: morph (claim) · beats: stack -->
## Kleine Deployments scheitern seltener – und erholen sich schneller   {morph=claim}
- Ablauf: Build (bei jedem Merge) → Canary 5 % (10 Minuten) → Alle (wenn alle drei grün bleiben)   {beat=1,2,3}

Notes:
- [b0] gleiche Aussage, jetzt das Wie
- [b1] Build · jeder Merge, dieselbe Pipeline
- [b2] Canary · 5 % des Traffics für 10 Minuten
- [b3] Alle · automatisch, wenn die drei Zahlen grün bleiben · ❓ Q1 [Expertise]

---

<!-- S8 · statement · at 09:00 · transition: still · beats: build -->
Einigt euch – und seht, ob ihr richtig liegt
## Welches Deployment ist riskanter: ==40 Zeilen am Freitag==(1) oder ==4.000 Zeilen am Dienstag==(2)?
30 s schreiben · 30 s einigen · Berichtende
**4.000 Zeilen am Dienstag.** Größe schlägt Kalender.   {beat=3}

Notes:
- [b0] ⟲ „Nehmt euch 30 Sekunden und schreibt eure Antwort auf.“
- [b1] Option A
- [b2] Option B · „Dreht euch zu eurem Nachbarn und EINIGT euch. Bestimmt, wer berichtet.“
- [b3] „Berichtende?“ · auflösen · „Ihr habt das wirklich drauf.“

---

<!-- S9 · statement · at 10:30 · transition: still · beats: build -->
Mal sehen, ob ihr das verstanden habt
## Erklärt, warum ein kleineres Deployment sicherer ist als ein großes.
60 s schreiben
Kreist auf Seite 2 eures Handouts **Ja** oder **Nein** ein   {beat=1}

Notes:
- [b0] „Nehmt euch 60 Sekunden und schreibt auf …“ · durch den Raum gehen · eine richtige Antwort finden
- [b1] „Magst du deine Antwort mit allen teilen?“ · Ja/Nein · „Wenn nicht: kein Problem, das kommt noch.“

---

<!-- S10 · list · at 11:30 · transition: fade · beats: focus -->
Mal sehen, ob es sitzt
1. Unter welcher Zeilenzahl wollen wir bleiben?                        {beat=1}
2. Welcher Anteil des Traffics geht an den Canary, und wie lange?      {beat=2}
3. Was passiert mit der Rollback-Zeit, wenn die Änderung größer wird?  {beat=3}

Notes:
- [b0] „Mal sehen, ob es sitzt.“ · leichteste zuerst
- [b1] ❓ Q3 [Erinnerung] Geschenkfrage · 200
- [b2] ❓ Q4 [Erinnerung] · 5 % für 10 Min.
- [b3] ❓ Q5 [Leitfrage] · sie wächst · „Ihr habt das wirklich drauf.“ · „Welche Fragen habt ihr zu kleinen Änderungen?“

---

<!-- S11 · section · at 12:30 · transition: section -->
Teil 2
## Rollt mit einem Klick zurück
### Ein schlechtes Deployment in unter zwei Minuten rückgängig machen

Notes:
- [b0] Lektions-Hook T2 · „einfacher Rollback“ und „Feature-Flags“ abhaken

---

<!-- S12 · steps · at 13:15 · transition: fade · beats: build -->
## Rollback ist ein Knopf, kein Projekt
1. Erkennen: Der Alarm nennt euer Deployment      {beat=1}
2. Rollback auslösen, ohne Freigabe               {beat=2}
3. Prüfen, ob sich die drei Zahlen erholen        {beat=3}
4. Eine Zeile in den Team-Channel schreiben       {beat=4}

Notes:
- [b0] 🧍 zum Bildschirm · „Schreibt euch diese vier Schritte auf.“
- [b1] erkennen · der Alarm verlinkt das Deployment
- [b2] auslösen · wer Rufbereitschaft hat · kein Ticket
- [b3] prüfen · in Minuten wieder grün
- [b4] eine Zeile · ❓ Q6 [Relevanz] · zurück zum Sweet Spot

---

<!-- S13 · evidence · at 15:30 · transition: fade · beats: stack -->
## Der Rollback um 3 Uhr nachts dauerte elf Minuten, kein Wochenende
- Zeitleiste: 03:02 Deployment · 03:04 Alarm · 03:06 ein Klick · 03:13 alles grün   {beat=1,1,2,3}

Notes:
- [b0] 😊 Geschichte mit gutem Ende [deine Geschichte] · 🔉 leiser
- [b1] 03:02 Deployment, 03:04 Alarm
- [b2] 03:06 Rollback · ein Klick
- [b3] 03:13 grün · zurück ins Bett · ↗ dann ↘

---

<!-- S14 · list · at 17:30 · transition: fade · beats: focus -->
Mal sehen, ob es sitzt
1. Was ist der erste Schritt, wenn der Alarm kommt?      {beat=1}
2. Wer darf den Rollback auslösen?                       {beat=2}
3. Warum schreibt ihr danach eine Zeile in den Channel?  {beat=3}

Notes:
- [b0] „Mal sehen, ob es sitzt.“
- [b1] ❓ Q7 [Erinnerung] Geschenkfrage · erkennen
- [b2] ❓ Q8 [Erinnerung] · wer Rufbereitschaft hat
- [b3] ❓ Q9 [Leitfrage] · die Nächsten lernen daraus · „Welche Fragen habt ihr zum Rollback?“

---

<!-- S15 · section · at 19:00 · transition: section -->
Teil 3
## Beobachtet nach dem Deploy drei Zahlen
### In zehn Minuten wissen, ob ein Deployment gesund ist

Notes:
- [b0] Lektions-Hook T3 · „Monitoring“ abhaken

---

<!-- S16 · evidence · at 19:45 · transition: fade · beats: focus -->
## Drei Zahlen zeigen, ob ein Deployment gesund ist
- **Fehler** Anteil fehlgeschlagener Requests     {beat=1}
- **Latenz** die langsamsten 5 % der Requests     {beat=2}
- **Auslastung** wie voll der Service ist        {beat=3}

Notes:
- [b0] „Schreibt euch diese drei auf.“ · erst alle drei zeigen
- [b1] Fehler · bewegen sich als Erstes
- [b2] Latenz · auf die langsamen Ausreißer schauen, nicht auf den Durchschnitt
- [b3] Auslastung · CPU, Speicher, Queues · „Ziemlich praktisch, oder?“

---

<!-- S17 · statement · at 23:00 · transition: still -->
## Welche der drei Zahlen hätte euren letzten Vorfall gezeigt?

Notes:
- [b0] ❓ Q10 [Relevanz] · drei Antworten sammeln · zurück zum Hook

---

<!-- S18 · list · at 24:30 · transition: section · beats: build -->
1. Liefert täglich kleine Änderungen aus     {morph=t1}
2. Rollt mit einem Klick zurück              {morph=t2}
3. Beobachtet nach dem Deploy drei Zahlen    {morph=t3}
Ihr habt gerade drei Gewohnheiten gelernt, mit denen ihr an jedem Wochentag deployen könnt – und eure Abende und Wochenenden zurückbekommt.   {beat=1}

Notes:
- [b0] auf dieser Folie bleiben · lesen lassen
- [b1] Abschlusssatz · ↘ bei „zurückbekommt“ · „Welche Fragen habt ihr zum angstfreien Deployen?“ · 7 s warten

---

<!-- S19 · end · at 27:30 · transition: fade -->
## Danke
anna.berger@example.com

Notes:
- [b0] „Danke für eure tollen Fragen.“ · „Ich wünsche euch einen entspannten Freitag.“ · vom Sweet Spot weggehen
