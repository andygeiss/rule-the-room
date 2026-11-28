# Speaker notes: Ship on Friday Without Fear
Blueprint for Anna Berger · Training · 30 min · ~25 backend engineers and team leads

**Legend:** 🧍 stance or movement · 🗣 voice (↗ up, ↘ down, ⏸ pause, 🔉 softer, 🔊 louder) · 👀 eyes · ⟲ agree-and-see · ❓ prepared question · 😊 rapport or humor · ⏱ time check · 🅿 parking lot · `S5·b2` = slide 5, beat 2 (press → once per beat)

## One-screen overview

| Clock | Block | Slides |
|---|---|---|
| 00:00 | Open | S1 |
| 00:45 | Hook | S2 |
| 01:30 | Circle of knowledge | S3 |
| 04:00 | Takeaways | S4 |
| 05:00 | T1 Ship small changes every day | S5–S10 |
| 12:30 | T2 Roll back in one click | S11–S14 |
| 19:00 | T3 Watch three numbers after deploying | S15–S17 |
| 24:30 | Summary and Q&A | S18 |
| 27:30 | Close | S19 |
| 28:00 | Buffer | – |

**Takeaways:** T1 Ship small changes every day · T2 Roll back in one click · T3 Watch three numbers after deploying

**Circle of knowledge: listen for and cross off**
- small changes, code review, tests, CI → T1
- canary releases → T1 (S7) and T2
- easy rollback, feature flags → T2
- monitoring, alerts, dashboards → T3
- anything else you know → weave it in · otherwise 🅿

## 00:00–00:45 · Open · S1
**Stance:** 🧍 walk to the sweet spot, left of the screen · feet still for 10–30 s · hands at sides · fingers touch thumbs
**Say:** "Good morning, I'm Anna Berger." ↘
**Say:** "I help engineering teams ship changes without losing sleep."
**Voice:** even, confident · **Eyes:** 👀 everyone for half a second

## 00:45–01:30 · Hook · S2
**Say (slow, still):** "I'm going to show you how to deploy any day of the week without fear, so you get your evenings and weekends back." ↘ ⏸

## 01:30–04:00 · Circle of knowledge · S3
**Say:** "Before we get started, I want to know what you think. Take 30 seconds and write down the top three things that make a deploy feel safe."
- ⏱ 30 s · 👀 sweep, don't watch the clock
**Say:** "Now take 30 seconds and agree with your neighbor on your number-one answer. Pick a relayer."
**Say:** "Relayers, what did you come up with? Shout it out!"
- 🧍 to the flipchart · write every answer · their words, not yours
- back to the sweet spot

## 04:00–05:00 · Takeaways · S4
**Say:** "Here's what I'm going to show you today."
- ⏸ 5 s · let them read · don't read it aloud
**Say:** "I'm going to show you three habits that will let you deploy any day of the week."

## 05:00–12:30 · T1 Ship small changes every day · S5–S10
**Say (S5·b0):** "I'm going to show you why the smallest deploy is the safest one, so the day of the week stops mattering."
- cross off "small changes" on the flipchart
- S6·b0 claim · let it sit · 👀 sweep
- S6·b1 😊 4× · our own Q3 data, not a vendor number [your data]
- S6·b2 11 min · "that's a coffee, not a weekend"
- S7·b0 same claim, now the how
- S7·b1 Build · every merge · S7·b2 Canary · 5 % for 10 min · S7·b3 Everyone · automatic if green
**Say (S7·b3):** ❓ Q1 [Expertise] "On-call folks in the room, tell everyone else: what's the first thing you check when a deploy goes wrong?"
- ⟲ S8 agree-and-see · activity change
**Say (S8·b0):** "Take 30 seconds and write down your answer."
**Say (S8·b2):** ❓ Q2 [Leading] "Which deploy is riskier: 40 lines on Friday or 4,000 lines on Tuesday? Turn to the person next to you and AGREE on your answer. Pick a relayer."
**Say (S8·b3):** "Relayers, what did you come up with?" → answer: 4,000 lines on Tuesday · "Hey, you're getting this."
- 😊 brainteaser moment · enjoy the split room
**Say (S9·b0):** "Let's see if you understand this. Take 60 seconds and write down: explain why a smaller deploy is safer than a bigger one."
- 🧍 walk the room · find a right answer: fewer things can break, the cause is easy to find, the rollback is small
**Say (S9·b1):** "I see you got it right. Would you be willing to share your answer with the class?" · "Circle Yes or No on your handout, page 2. If you circled No, don't worry, it'll come. Let's talk at the break."
**Say (S10·b0):** "Let's see if you're getting this."
**Say (S10·b1):** ❓ Q3 [Recall] "What's the line count we aim to stay under?" → 200
**Say (S10·b2):** ❓ Q4 [Recall] "What share of traffic gets the canary, and for how long?" → 5 % for 10 minutes
**Say (S10·b3):** ❓ Q5 [Leading] "What happens to rollback time as the change gets bigger?" → it grows
**Say:** "Hey, you're getting this. What questions do you have about small changes?"
- 🔀 Glance-cover if lost: "Write that down." / "Look at your handout, page 1."
- ⏱ 12:30 → S11

## 12:30–19:00 · T2 Roll back in one click · S11–S14
**Say (S11·b0):** "I'm going to show you how to undo a bad deploy in under two minutes, without asking anyone for permission."
- cross off "easy rollback" and "feature flags"
**Say (S12·b0):** "Write these four steps down."
- 🧍 step to the screen · point once · back
- S12·b1 Spot it · the alert links the deploy
- S12·b2 Press rollback · whoever is on call · no ticket
- S12·b3 Confirm · the three numbers recover
- S12·b4 One line in the team channel
**Say (S12·b4):** ❓ Q6 [Relevance] "How long would a rollback take on your service today?"
- 😊 S13 story with a happy ending [your story] · 🔉 softer · slower
- S13·b1 03:02 deploy, 03:04 alert · S13·b2 03:06 one click · S13·b3 03:13 green · back to sleep ↗ ↘
**Say (S14·b0):** "Let's see if you're getting this."
**Say (S14·b1):** ❓ Q7 [Recall] "What's the first step when the alert fires?" → spot it
**Say (S14·b2):** ❓ Q8 [Recall] "Who is allowed to press rollback?" → whoever is on call
**Say (S14·b3):** ❓ Q9 [Leading] "Why write one line in the channel afterwards?" → so the next person learns and the fix gets owned
**Say:** "Hey, you're getting this. What questions do you have about rollbacks?"
- ⏱ 19:00 → S15

## 19:00–24:30 · T3 Watch three numbers after deploying · S15–S17
**Say (S15·b0):** "I'm going to show you the three numbers that tell you within ten minutes whether a deploy is healthy."
- cross off "monitoring"
**Say (S16·b0):** "Write these three down."
- S16·b1 errors · the first to move
- S16·b2 latency · the slow tail, not the average
- S16·b3 saturation · CPU, memory, queue · "Take a look at this… pretty neat, huh?"
**Say (S17·b0):** ❓ Q10 [Relevance] "Which of the three numbers would have caught your last incident?"
- take three answers · tie back to the hook: evenings and weekends

## 24:30–27:30 · Summary and Q&A · S18
- S18·b0 stay on this slide · let them read
**Say (S18·b1, slow):** "You have just learned three habits that will let you deploy any day of the week and get your evenings and weekends back." ↘
**Say:** "Ship one change under 200 lines, behind a flag, before next Friday."
**Say:** "What questions do you have about shipping without fear?"
- ⏸ wait the full 7 s · 🧍 still · 👀 swivel
- each question: step toward the asker · paraphrase · answer to the room · "Does that help?"
- go back to the 🅿 items

## 27:30–28:00 · Close · S19
**Say:** "I promised you we'd end at half past, and it's half past. If you have more questions, I'll stick around."
**Say:** "Thank you for your great questions." 🔉 even pace
**Say:** "Have a calm Friday."
- 🧍 step away from the sweet spot · applause

## Likely questions
- **"We can't deploy without a change board."** → start with flags: deploy dark, release with the board · the board approves the release, not the deploy
- **"Our tests take an hour."** → small changes shorten what needs testing · run the slow suite after the canary
- **"What about database migrations?"** → expand, then contract: add first, remove later, each step small and reversible
- **"Isn't 200 lines arbitrary?"** → yes, it's our line · pick yours from your own failed-deploy data
- **"Who decides when the canary is healthy?"** → the three numbers, automatically · humans look at the exceptions
- **"Doesn't this mean more deploys to babysit?"** → each one needs less babysitting · the pipeline watches, you get the alert
- **"What if rollback itself fails?"** → fix forward with a small change · and practise rollback on a quiet Tuesday
- **Parking lot line:** "Thank you for that question. It's a bit outside today's topic, so I'm putting it in the parking lot, and I'll come back to it before we finish."
