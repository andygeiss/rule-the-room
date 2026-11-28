---
title: Ship on Friday Without Fear
presenter: Anna Berger
lang: en
---

<!-- S1 · title · at 00:00 · transition: fade -->
Platform training                       {morph=kicker}
# Ship on Friday Without Fear           {morph=title}
Anna Berger

Notes:
- [b0] 🧍 walk to sweet spot, left of screen · feet still · "Good morning, I'm Anna Berger." ↘ · credential

---

<!-- S2 · hook · at 00:45 · transition: still -->
## I'm going to show you how to deploy any day of the week without fear, so you get your evenings and weekends back.

Notes:
- [b0] 🗣 slow · still · hands at sides · ↘ on "back"

---

<!-- S3 · statement · at 01:30 · transition: still -->
Before we get started
## What are the top three things that make a deploy feel safe?
30 s write · 30 s agree · relayers

Notes:
- [b0] "Take 30 seconds and write down…" · pairs agree · relayers shout out · flipchart · listen for T1–T3 answers

---

<!-- S4 · list · at 04:00 · transition: fade -->
Here's what I'm going to show you today
1. Ship small changes every day          {morph=t1}
2. Roll back in one click                {morph=t2}
3. Watch three numbers after deploying   {morph=t3}

Notes:
- [b0] let them read · don't read it aloud · ⏸ 5 s · "I'm going to show you three habits…"

---

<!-- S5 · section · at 05:00 · transition: morph (t1) -->
Takeaway 1
## Ship small changes every day          {morph=t1}
### Why the smallest deploy is the safest one

Notes:
- [b0] lesson hook T1 · cross off "small changes" on the flipchart

---

<!-- S6 · evidence · at 05:45 · transition: fade · beats: build -->
## Small deploys fail less, and recover faster when they do   {morph=claim}
- **4×** fewer failed deploys under 200 lines               {beat=1 morph=stat}
- **11 min** median recovery, down from 3 h                  {beat=2}

Notes:
- [b0] claim · let it sit · 👀 sweep
- [b1] 😊 surprising fact · our own Q3 data, not a vendor number [your data]
- [b2] 11 min · "that's a coffee, not a weekend"

---

<!-- S7 · evidence · at 07:15 · transition: morph (claim) · beats: stack -->
## Small deploys fail less, and recover faster when they do   {morph=claim}
- Flow: Build (every merge) → Canary 5 % (10 minutes) → Everyone (if all three stay green)   {beat=1,2,3}

Notes:
- [b0] same claim, now the how
- [b1] Build · every merge, same pipeline
- [b2] Canary · 5 % of traffic for 10 minutes
- [b3] Everyone · automatic if the three numbers stay green · ❓ Q1 [Expertise]

---

<!-- S8 · statement · at 09:00 · transition: still · beats: build -->
Agree & see if you're right
## Which deploy is riskier: ==40 lines on Friday==(1) or ==4,000 lines on Tuesday==(2)?
30 s write · 30 s agree · relayers
**4,000 lines on Tuesday.** Size beats the calendar.   {beat=3}

Notes:
- [b0] ⟲ "Take 30 seconds and write down your answer."
- [b1] option A
- [b2] option B · "Turn to your neighbor and AGREE. Pick a relayer."
- [b3] "Relayers?" · reveal · "Hey, you're getting this."

---

<!-- S9 · statement · at 10:30 · transition: still · beats: build -->
Let's see if you understand this
## Explain why a smaller deploy is safer than a bigger one.
60 s write
Circle **Yes** or **No** on your handout, page 2   {beat=1}

Notes:
- [b0] "Take 60 seconds and write down…" · walk the room · find a right answer
- [b1] "Would you be willing to share your answer?" · Yes/No · "If you didn't, don't worry, it'll come."

---

<!-- S10 · list · at 11:30 · transition: fade · beats: focus -->
Let's see if you're getting this
1. What's the line count we aim to stay under?                 {beat=1}
2. What share of traffic gets the canary, and for how long?    {beat=2}
3. What happens to rollback time as the change gets bigger?    {beat=3}

Notes:
- [b0] "Let's see if you're getting this." · easiest first
- [b1] ❓ Q3 [Recall] gimme · 200
- [b2] ❓ Q4 [Recall] · 5 % for 10 min
- [b3] ❓ Q5 [Leading] · it grows · "Hey, you're getting this." · "What questions do you have about small changes?"

---

<!-- S11 · section · at 12:30 · transition: section -->
Takeaway 2
## Roll back in one click
### Undo a bad deploy in under two minutes

Notes:
- [b0] lesson hook T2 · cross off "easy rollback" and "feature flags"

---

<!-- S12 · steps · at 13:15 · transition: fade · beats: build -->
## Rollback is a button, not a project
1. Spot it: the alert names your deploy        {beat=1}
2. Press rollback, no approval needed          {beat=2}
3. Confirm the three numbers recover           {beat=3}
4. Write one line in the team channel          {beat=4}

Notes:
- [b0] 🧍 step to the screen · "Write these four steps down."
- [b1] spot · the alert links the deploy
- [b2] press · whoever is on call · no ticket
- [b3] confirm · back to green within minutes
- [b4] one line · ❓ Q6 [Relevance] · return to sweet spot

---

<!-- S13 · evidence · at 15:30 · transition: fade · beats: stack -->
## The 3 a.m. rollback took eleven minutes, not a weekend
- Timeline: 03:02 deploy · 03:04 alert · 03:06 one click · 03:13 all green   {beat=1,1,2,3}

Notes:
- [b0] 😊 story with a happy ending [your story] · 🔉 softer
- [b1] 03:02 deploy, 03:04 alert
- [b2] 03:06 rollback · one click
- [b3] 03:13 green · back to sleep · ↗ then ↘

---

<!-- S14 · list · at 17:30 · transition: fade · beats: focus -->
Let's see if you're getting this
1. What's the first step when the alert fires?    {beat=1}
2. Who is allowed to press rollback?              {beat=2}
3. Why write one line in the channel afterwards?  {beat=3}

Notes:
- [b0] "Let's see if you're getting this."
- [b1] ❓ Q7 [Recall] gimme · spot it
- [b2] ❓ Q8 [Recall] · whoever is on call
- [b3] ❓ Q9 [Leading] · the next person learns · "What questions do you have about rollbacks?"

---

<!-- S15 · section · at 19:00 · transition: section -->
Takeaway 3
## Watch three numbers after deploying
### Know within ten minutes whether a deploy is healthy

Notes:
- [b0] lesson hook T3 · cross off "monitoring"

---

<!-- S16 · evidence · at 19:45 · transition: fade · beats: focus -->
## Three numbers tell you if a deploy is healthy
- **Errors** share of failed requests        {beat=1}
- **Latency** slowest 5 % of requests        {beat=2}
- **Saturation** how full the service is     {beat=3}

Notes:
- [b0] "Write these three down." · all three visible first
- [b1] errors · the first to move
- [b2] latency · watch the slow tail, not the average
- [b3] saturation · CPU, memory, queue · "pretty neat, huh?"

---

<!-- S17 · statement · at 23:00 · transition: still -->
## Which of the three numbers would have caught your last incident?

Notes:
- [b0] ❓ Q10 [Relevance] · take 3 answers · tie back to the hook

---

<!-- S18 · list · at 24:30 · transition: section · beats: build -->
1. Ship small changes every day          {morph=t1}
2. Roll back in one click                {morph=t2}
3. Watch three numbers after deploying   {morph=t3}
You have just learned three habits that will let you deploy any day of the week and get your evenings and weekends back.   {beat=1}

Notes:
- [b0] stay on this slide · let them read
- [b1] close sentence · ↘ on "back" · "What questions do you have about shipping without fear?" · wait 7 s

---

<!-- S19 · end · at 27:30 · transition: fade -->
## Thank you
anna.berger@example.com

Notes:
- [b0] "Thank you for your great questions." · "Have a calm Friday." · step away from the sweet spot
