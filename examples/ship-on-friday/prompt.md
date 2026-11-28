<!-- rule-the-room:prompt v1 -->
# Rebuild: Ship on Friday Without Fear

Use the `rule-the-room` skill in **pipeline mode**. Every decision below is final.
Don't ask questions, don't offer options and don't change any line marked VERBATIM.
Write all deliverables to `examples/ship-on-friday/`, overwriting existing files.

Generated: 2026-11-28 · Skill commit: 100f277

## Frame
Language: English · Address: – · Format: Training · Duration: 30 min · Setting: meeting room with a screen and a flipchart · Audience: backend engineers and team leads of one platform organization, 20–30 people, who deploy weekly or less and avoid Friday deploys
Presenter: Anna Berger (fictional) · Personality: Fascinator · Behavior change: ship at least one change under 200 lines, behind a flag, before next Friday
Pain points: big risky releases, weekend incidents, rollbacks that take hours, change freezes before holidays · Pleasure points: calm Fridays, fast feedback on their work, being trusted to ship
Opening move: classic (name → credential → hook → circle of knowledge)

## Verbatim lines
- Name: "Good morning, I'm Anna Berger."
- Credential: "I help engineering teams ship changes without losing sleep."
- Main hook: "I'm going to show you how to deploy any day of the week without fear, so you get your evenings and weekends back."
- Circle of knowledge: "Before we get started, I want to know what you think. Take 30 seconds and write down the top three things that make a deploy feel safe." (variant: pairs and relayers, flipchart) · Predicted answers → T#: small changes, code review, tests, CI → T1 · canary releases → T1, T2 · easy rollback, feature flags → T2 · monitoring, alerts, dashboards → T3
- Takeaway reveal: "I'm going to show you three habits that will let you deploy any day of the week."
- Benchmark B1 (S9): "Let's see if you understand this. Take 60 seconds and write down: explain why a smaller deploy is safer than a bigger one." · Answer: fewer things can break, the cause is easy to find, the rollback is small
- Close: "You have just learned three habits that will let you deploy any day of the week and get your evenings and weekends back." · Call to action: "Ship one change under 200 lines, behind a flag, before next Friday." · Question request: "What questions do you have about shipping without fear?" · End on time: "I promised you we'd end at half past, and it's half past. If you have more questions, I'll stick around." · Thank-you: "Thank you for your great questions." · Pleasantry: "Have a calm Friday."
- Contact line: "anna.berger@example.com"

## Takeaways
| ID | Takeaway (VERBATIM) | Shape | Lesson hook (VERBATIM) |
|---|---|---|---|
| T1 | Ship small changes every day | concept | "I'm going to show you why the smallest deploy is the safest one, so the day of the week stops mattering." |
| T2 | Roll back in one click | algorithm | "I'm going to show you how to undo a bad deploy in under two minutes, without asking anyone for permission." |
| T3 | Watch three numbers after deploying | convention | "I'm going to show you the three numbers that tell you within ten minutes whether a deploy is healthy." |

Order: logical, because T2 and T3 rely on small changes from T1.

## Engagement
Intensity: full 7/20 · Understanding checks: oral review after T1 (S10) and T2 (S14), benchmark B1 for T1 (S9), relevance question for T3 (S17), no independent assessment

| ID | Type | Slide | Question (VERBATIM) | Expected answer |
|---|---|---|---|---|
| Q1 | [Expertise] | S7 | "On-call folks in the room, tell everyone else: what's the first thing you check when a deploy goes wrong?" | logs, dashboards, "what changed?" |
| Q2 | [Leading] | S8 | "Which deploy is riskier: 40 lines on Friday or 4,000 lines on Tuesday?" | 4,000 lines on Tuesday |
| Q3 | [Recall] | S10 | "What's the line count we aim to stay under?" | 200 |
| Q4 | [Recall] | S10 | "What share of traffic gets the canary, and for how long?" | 5 % for 10 minutes |
| Q5 | [Leading] | S10 | "What happens to rollback time as the change gets bigger?" | it grows |
| Q6 | [Relevance] | S12 | "How long would a rollback take on your service today?" | (their answers) |
| Q7 | [Recall] | S14 | "What's the first step when the alert fires?" | spot it |
| Q8 | [Recall] | S14 | "Who is allowed to press rollback?" | whoever is on call |
| Q9 | [Leading] | S14 | "Why write one line in the channel afterwards?" | the next person learns and the fix gets owned |
| Q10 | [Relevance] | S17 | "Which of the three numbers would have caught your last incident?" | (their answers) |

Agree-and-see: S8 on Q2, answer as the last beat · Rapport moments (Fascinator): surprising fact S6 b1 ("4× fewer failed deploys under 200 lines", [your data]) · brainteaser S8 · analytical story with a happy ending S13, the 3 a.m. rollback that took eleven minutes [your story]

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

## Slides
Density: balanced · Count: 19
| ID | Layout | at | Transition (morph names) | Beat mode | Beats | Headline (VERBATIM if scripted) |
|---|---|---|---|---|---|---|
| S1 | title | 00:00 | fade | – | 0 | Ship on Friday Without Fear (kicker "Platform training") |
| S2 | hook | 00:45 | still | – | 0 | the main hook |
| S3 | statement | 01:30 | still | – | 0 | What are the top three things that make a deploy feel safe? |
| S4 | list | 04:00 | fade | – | 0 | T1–T3 (morph names t1, t2, t3) |
| S5 | section | 05:00 | morph (t1) | – | 0 | Ship small changes every day |
| S6 | evidence | 05:45 | fade | build | 2 | Small deploys fail less, and recover faster when they do · b1 "4×" fewer failed deploys under 200 lines · b2 "11 min" median recovery, down from 3 h |
| S7 | evidence | 07:15 | morph (claim) | stack | 3 | same claim · flow Build (every merge) → Canary 5 % (10 minutes) → Everyone (if all three stay green) |
| S8 | statement | 09:00 | still | build | 3 | Which deploy is riskier: [b1 mark] 40 lines on Friday or [b2 mark] 4,000 lines on Tuesday? · b3 "4,000 lines on Tuesday. Size beats the calendar." |
| S9 | statement | 10:30 | still | build | 1 | Explain why a smaller deploy is safer than a bigger one. · b1 "Circle Yes or No on your handout, page 2" |
| S10 | list | 11:30 | fade | focus | 3 | oral review Q3–Q5 |
| S11 | section | 12:30 | section | – | 0 | Roll back in one click |
| S12 | steps | 13:15 | fade | build | 4 | Rollback is a button, not a project · Spot it: the alert names your deploy · Press rollback, no approval needed · Confirm the three numbers recover · Write one line in the team channel |
| S13 | evidence | 15:30 | fade | stack | 3 | The 3 a.m. rollback took eleven minutes, not a weekend · timeline 03:02 deploy, 03:04 alert (b1) · 03:06 one click (b2) · 03:13 all green (b3) |
| S14 | list | 17:30 | fade | focus | 3 | oral review Q7–Q9 |
| S15 | section | 19:00 | section | – | 0 | Watch three numbers after deploying |
| S16 | evidence | 19:45 | fade | focus | 3 | Three numbers tell you if a deploy is healthy · Errors / Latency / Saturation |
| S17 | statement | 23:00 | still | – | 0 | Q10 |
| S18 | list | 24:30 | section | build | 1 | T1–T3 (t1, t2, t3) · b1 the close sentence |
| S19 | end | 27:30 | fade | – | 0 | Thank you · contact line |

No image placeholders: S7 is a `.flow` and S13 a `.timeline`, both HTML so their labels keep the three type sizes.

## Design
Source: glass auto (no DESIGN.md)
Resolved tokens: the defaults in `assets/glass.css` at the skill commit above, unchanged (light and dark).

## Deliverables
All four as MD + HTML · Handout paper: A4

## Source material
- The team's numbers (illustrative, fictional): deploys under 200 lines fail 4× less often; median recovery fell from 3 h to 11 min after one-click rollback was introduced.
- Pipeline: build on every merge → canary on 5 % of traffic for 10 minutes → everyone, automatically, if errors, latency and saturation stay green.
- Rollback steps: spot it (the alert names the deploy) → press rollback (whoever is on call, no approval) → confirm the three numbers recover → write one line in the team channel.
- Three numbers: errors (share of failed requests), latency (the slowest 5 % of requests), saturation (CPU, memory, queues).
- The 3 a.m. story: deploy 03:02, alert 03:04, rollback 03:06, all green 03:13 [your story].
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
- [ ] Remaining placeholders are listed in the final report
