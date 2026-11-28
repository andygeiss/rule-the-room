# Decisions: Ship on Friday Without Fear
Language: English · Address: – · Format: Training (in-person room) · Duration: 30 min · Audience: backend engineers and team leads, ~25 · Presenter: Anna Berger (fictional) · Personality: Fascinator
Behavior change: ship at least one change under 200 lines, behind a flag, before next Friday

Every entry is the skill's recommendation, taken with "just use your recommendations" (default). The numbers in the evidence are illustrative and belong to the fictional team; replace them with your own data before presenting.

## Frame (Round 0)
- **Language:** English (default). Alternatives offered: Deutsch · mixed.
- **Audience:** backend engineers and team leads of one platform organization, 20–30 in the room, who deploy weekly or less and avoid Friday deploys (default: the narrowest profile). Alternatives offered: CTOs deciding on budget · newcomers at a meetup.
  - Pain points: big risky releases, weekend incidents, rollbacks that take hours, change freezes before holidays.
  - Pleasure points: calm Fridays, fast feedback on their work, being trusted to ship.
- **Format:** training, 30 min, meeting room with a screen and a flipchart (default). Alternatives offered: keynote 20 min at the all-hands · webinar 30 min.
- **Presenter:** "I'm presenting" (default).

## Credibility (Round 1)
- **Personality:** Fascinator (default from the conversation: a planner who loves data and surprising facts). Alternatives offered: Inspirer · Energizer · Performer.
- **Credential:**
  > I help engineering teams ship changes without losing sleep.

  Alternatives offered: "I help teams turn release day into a non-event." · "I help on-call engineers spend their weekends off call."
- **Opening move:** classic: name → credential → hook → circle of knowledge (default).

## Main hook
> I'm going to show you how to deploy any day of the week without fear, so you get your evenings and weekends back.

Five-criteria check: why (freedom) ✓ · what (deploy any day) ✓ · WIIFM ✓ · familiar words ✓ · one sentence ✓.
Alternatives offered: success-led "…ship twice as often with half the incidents…" · happiness-led "…enjoy release day again…".

## Circle of knowledge
> Before we get started, I want to know what you think. Take 30 seconds and write down the top three things that make a deploy feel safe.

Variant: pairs and relayers, answers on the flipchart.
Predicted answers → takeaway: small changes / good review → T1 · tests and CI → T1 · easy rollback / feature flags → T2 · canary releases → T1, T2 · monitoring and alerts → T3.
Alternatives offered: "…the top three qualities of a great release process?" · skip.

## Takeaways
1. **T1** Ship small changes every day (concept)
2. **T2** Roll back in one click (algorithm)
3. **T3** Watch three numbers after deploying (convention)

Reveal sentence:
> I'm going to show you three habits that will let you deploy any day of the week.

Order: logical (b), because T2 and T3 rely on small changes from T1. Alternatives offered: by pain point (rollback first) · quick win first (three numbers first).

Lesson hooks:
- **T1:** "I'm going to show you why the smallest deploy is the safest one, so the day of the week stops mattering."
- **T2:** "I'm going to show you how to undo a bad deploy in under two minutes, without asking anyone for permission."
- **T3:** "I'm going to show you the three numbers that tell you within ten minutes whether a deploy is healthy."

## Engagement plan
Intensity: full 7/20 (default for training).

| ID | Type | Slide | Question | Expected answer |
|---|---|---|---|---|
| Q1 | [Expertise] | S7 | "On-call folks in the room, tell everyone else: what's the first thing you check when a deploy goes wrong?" | logs, dashboards, "what changed?" |
| Q2 | [Leading] | S8 | "Which deploy is riskier: 40 lines on Friday or 4,000 lines on Tuesday?" | 4,000 lines on Tuesday |
| Q3 | [Recall] | S10 | "What's the line count we aim to stay under?" | 200 |
| Q4 | [Recall] | S10 | "What share of traffic gets the canary, and for how long?" | 5 % for 10 minutes |
| Q5 | [Leading] | S10 | "What happens to rollback time as the change gets bigger?" | it grows, because more can break and more must be undone |
| Q6 | [Relevance] | S12 | "How long would a rollback take on your service today?" | (their answers) |
| Q7 | [Recall] | S14 | "What's the first step when the alert fires?" | Spot it: confirm the alert is about your deploy |
| Q8 | [Recall] | S14 | "Who is allowed to press rollback?" | whoever is on call, no approval needed |
| Q9 | [Leading] | S14 | "Why write one line in the channel afterwards?" | so the next person learns and the fix gets owned |
| Q10 | [Relevance] | S17 | "Which of the three numbers would have caught your last incident?" | (their answers) |

Agree-and-see: once, on Q2 (S8). Activity changes: circle of knowledge (01:30), agree-and-see (09:00), benchmark (10:30), Q&A (24:30).

## Rapport moments (Fascinator)
1. **Surprising fact** on S6: the team's own numbers, not a vendor's ("4× fewer failed deploys under 200 lines").
2. **Analytical story with a happy ending** on S13: the 3 a.m. rollback that took eleven minutes **[your story]**.
3. **Brainteaser** on S8: the 40-versus-4,000-lines question.

## Understanding checks
Oral review after T1 (S10) and T2 (S14), one benchmark check for the T1 concept (S9), relevance question for T3 (S17) instead of a third review, because the summary follows immediately. No independent assessment (30 minutes). Alternatives offered: oral review per takeaway only · one review before the close.

Benchmark B1 (S9):
> Let's see if you understand this. Take 60 seconds and write down: explain why a smaller deploy is safer than a bigger one.

Answer to look for: fewer things can break, the cause is easy to find, and the rollback is small.

## Close
> You have just learned three habits that will let you deploy any day of the week and get your evenings and weekends back.

- Call to action: "Ship one change under 200 lines, behind a flag, before next Friday."
- Question request: "What questions do you have about shipping without fear?"
- End on time: "I promised you we'd end at half past, and it's half past. If you have more questions, I'll stick around."
- Thank-you: "Thank you for your great questions." Pleasantry: "Have a calm Friday."
- Alternatives offered: "…three habits that make release day a non-event." · thank-you "for being such a warm audience".

## Design
- Source: Apple Liquid Glass default, automatic light and dark (default; no DESIGN.md in this repository).
- Density: balanced (b), the default for training.
- Type: three roles, focus > title > body; the current beat is always the largest text. No emojis on slides.
- Transitions and beats: chosen while building (not a user decision). Two morph chains (S4 → S5, S6 → S7), three section changes (S11, S15, S18), five still slides (S2, S3, S8, S9, S17), all three beat modes.

## Deliverables
All four as Markdown and HTML (default). Handout paper: A4. Contact line: anna.berger@example.com.

## Timing plan
| Clock | Block | Slides |
|---|---|---|
| 00:00–00:45 | Open: name, credential | S1 |
| 00:45–01:30 | Main hook | S2 |
| 01:30–04:00 | Circle of knowledge | S3 |
| 04:00–05:00 | Takeaways reveal | S4 |
| 05:00–12:30 | T1 Ship small changes every day | S5–S10 |
| 12:30–19:00 | T2 Roll back in one click | S11–S14 |
| 19:00–24:30 | T3 Watch three numbers after deploying | S15–S17 |
| 24:30–27:30 | Summary and Q&A | S18 |
| 27:30–28:00 | Close | S19 |
| 28:00–30:00 | Buffer (end on time) | – |
