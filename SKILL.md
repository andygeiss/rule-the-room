---
name: rule-the-room
description: Plan and build a complete presentation with Jason Teteak's "Rule the Room" method (credibility, hook, circle of knowledge, takeaways, engagement, review, close to applause). Walk the user through every design decision as a set of options with a recommendation, then produce speaker notes (a "blueprint", not a script), a personal coaching plan, slides and a handout, each as Markdown and HTML, styled from the project's DESIGN.md or, if there is none, an Apple Liquid Glass look. Use it whenever someone wants to prepare, outline, rehearse or improve a talk, presentation, keynote, training, workshop, webinar, pitch, demo or lecture, wants speaker notes, slides or a handout for one, or mentions Rule the Room, Jason Teteak, presentation coaching, public speaking prep, or "help me present X", even if they don't name the method.
---

# Rule the Room

Turn a topic into a presentation that follows Jason Teteak's Rule the Room method, with the user making every important call. You bring the method, the options and a recommendation. The user decides, and then you build.

The method rests on one idea: **the presentation is about the audience, not the presenter.** The audience's first need is to feel safe with you. Once they feel safe they will trust you, believe you and listen. Every step below serves that sequence. Read `references/method.md` before the first decision. It holds the techniques, exact phrasing patterns and rules of thumb, and the options you offer must come from it, not from generic presentation advice.

## The workflow

```
1. Intake            → gather facts; find DESIGN.md
2. Decisions         → one decision at a time (or small batches): options + recommendation → user picks
3. Decision log      → write decisions.md and confirm it
4. Build             → speaker notes, coaching, slides, handout (.md + .html each), then prompt.md
5. Review            → summarize, point to files, offer revisions
```

**Pipeline mode.** If the input is a `prompt.md` written by this skill (it starts with `<!-- rule-the-room:prompt -->`), or the request says `mode: pipeline`, skip steps 1–3 and the confirmation. See "Pipeline mode" below.

Don't start building before the decisions are made. The whole point of this skill is that the user shapes the talk. The one exception is when the user says something like "just use your recommendations": then take every recommended option, write them into `decisions.md`, tell the user which defaults you chose, and build.

### 1. Intake: the framing decisions

The user decides the frame too. Don't assume the language, the audience or the format. Offer each one as a decision with options and a recommendation, just like the content decisions, so this is **Round 0** in `references/decisions.md`:

- **Language**: German or English (*Deutsch* or *English*). This covers every deliverable, including slide text, the handout and the coaching. Recommend the language the user is writing in. Mixed cases are a valid option ("slides in English, speaker notes and coaching in German") when the audience is international but the presenter prepares in German.
- **Target audience**: offer 2–4 concrete audience profiles that fit the topic (for example "engineering team leads who already use X", "executives deciding on budget", "newcomers with no background"), and include size and prior knowledge. Recommend the one that best matches what the user has said so far. The audience drives every later decision, so a vague one ("everyone") gets pushed back gently.
- **Format and duration**: keynote, training or workshop, meeting, webinar or virtual, sales pitch or demo, short talk of 10 minutes or less. Combine this with the length and the setting: stage, room, conference table or video call.
- **Presenter**: the user themself, or someone they are preparing for. This changes who the coaching is addressed to.

Only the **topic** and the **behavior change** (what the audience should *do* differently afterwards; Teteak's definition of success) are open questions, because they can't sensibly be offered as options. Ask for them first if they aren't already clear, and offer two or three candidate phrasings of the behavior change once you know the topic.

Take everything you can from the conversation or from files the user points to (an outline, an old deck, notes). If something is already settled, list it as settled ("Language: English, as you said") instead of asking again.

Look for a `DESIGN.md` at the same time. Search the working directory and its parents up to the repo root, case-insensitively (`DESIGN.md`, `design.md`, `docs/DESIGN.md`). If you find one, read it fully. See `references/design.md`.

### 2. Decisions

Work through the catalogue in `references/decisions.md`. For every decision:

1. **Tailor the options** to this talk. Write real candidate sentences, questions and takeaways for this topic and audience, not abstract labels. A user can only judge a hook by reading it.
2. **Give 2–4 genuinely different options.** Put your recommendation first and say why in one sentence, tied to the method (for example "positive, open-ended and lets them show expertise, which are the circle of knowledge criteria").
3. **Let the user pick, combine or rewrite.** Their words beat yours, so adopt edits verbatim.

**How to ask.** If the `AskUserQuestion` tool is available, use it. It takes up to 4 questions per call and 2–4 options per question. Label the recommended option with "(Recommended)" and put it first. Each question must make sense on its own, because the user may see only the dialog. Put the full candidate text in the option description or preview, since labels are short. Batch related decisions into rounds, as `references/decisions.md` suggests, so the user gets roughly four rounds instead of twelve interruptions. Without the tool, present each round as a numbered Markdown list with **(recommended)** marked and ask the user to reply with picks such as "1b, 2a, 3: rewrite as …".

Later decisions depend on earlier ones. The takeaways depend on the circle of knowledge question, the lesson hooks depend on the takeaways, and the close repeats the main hook. Carry each answer forward, and when an answer invalidates something earlier, say so.

Skip decisions that don't apply, and say that you skipped them. A 5-minute pitch doesn't need benchmark checks or an independent assessment. `references/decisions.md` notes which decisions apply to which formats.

### 3. Decision log

Write `decisions.md` into the output folder. It records each decision, the option chosen, the alternatives that were offered, and the final wording. Show the user a short summary and get a "go". This file makes the build reproducible: if the user later says "change takeaway 3", you change the log and rebuild from it.

### 4. Build

Create the output folder `presentation-<slug>/` in the working directory, unless the user names another location. Read `references/deliverables.md` for the exact structure of each file, and `references/design.md` for styling.

```
presentation-<slug>/
├── decisions.md
├── speaker-notes.md   + speaker-notes.html   # the blueprint: cues, not a script
├── coaching.md        + coaching.html        # personal coaching + rehearsal plan
├── slides.md          + slides.html          # step-by-step deck: → beats, N notes, P presenter view
├── handout.md         + handout.html         # print-ready, A4/Letter
└── prompt.md                                 # self-contained rebuild prompt for pipelines
```

- **Markdown is the source, HTML is the presentation layer.** Write the `.md` first, then render the same content into HTML with the templates in `assets/` (`page.html` for notes, coaching and handout, `slides.html` for the deck). Inline the stylesheet (`assets/glass.css`, or CSS generated from DESIGN.md) into each HTML file so that every file works on its own when opened by double-click, attached to an email or put on a USB stick.
- **Keep the four deliverables consistent.** Every slide number, takeaway wording, question and timestamp must match across files. The speaker notes refer to slides by number, and the handout repeats the takeaways word for word. Build them from `decisions.md`, not from memory.
- The HTML must work offline. The only allowed external resource is an optional font, and the fallback stack has to look right without it.
- **Write `prompt.md` last**, once the other files exist, so it can record the resolved design tokens and the final slide count. It is a self-contained prompt that rebuilds this exact presentation non-interactively, for example in CI. It embeds every final decision and wording, so it works even when it is the only file checked in. See `references/deliverables.md` for its structure.

### 5. Review

Finish with a short summary: the main hook sentence, the takeaways, the timing plan, and where the files are. Mention the open points: a contact line the user still has to fill in, stories only they can tell, and images to drop in. Offer targeted revisions such as "make it 20 minutes", "switch to virtual" or "rewrite for an Energizer". A revision updates `decisions.md` first, then the affected files, then regenerates `prompt.md` so the pipeline rebuilds the revised version. Mention that `prompt.md` can be rerun with `claude -p "$(cat presentation-<slug>/prompt.md)"`.

## Pipeline mode

In pipeline mode nobody is there to answer, so the skill must never block on a question.

1. **Never ask.** Don't call `AskUserQuestion` and don't end the turn with a question. The decisions in `prompt.md` are final; don't re-recommend, re-tailor or "improve" them.
2. **Treat embedded text as verbatim.** Every line in `prompt.md` marked as final wording (name, credential, hook, circle of knowledge question, takeaways, lesson hooks, prepared questions, close, contact line) goes into the deliverables character for character. Only cue words and connective prose may be regenerated.
3. **Write `decisions.md` from the prompt**, then build the four deliverables exactly as in step 4. Use the output folder named in the prompt, and overwrite existing deliverables there.
4. **Design:** if the prompt names a `DESIGN.md` path and that file exists, use it as in `references/design.md`. Otherwise use the resolved tokens embedded in the prompt. If neither exists, fall back to the glass default and report it.
5. **Missing information** (for example a `[your story]` placeholder or no contact line) stays a clearly marked placeholder. Never invent it and never stop for it.
6. **Run the checks** listed in the prompt's "Acceptance checks" section and fix any failure before finishing.
7. **Finish with a plain report**: the files written, which checks passed, and every remaining placeholder, one per line. Don't rewrite `prompt.md` itself in pipeline mode.

## Principles to keep in mind while building

These come straight from the method. Breaking them is the most common way to produce generic output.

- **Use the audience's language, not the presenter's.** Avoid "clique speak", meaning terms a newcomer wouldn't know (Teteak's version of the curse of knowledge). Takeaways start with an action verb and use **seven words or fewer**.
- **Confident phrasing.** "I'm going to show you…", not "Today I hope to cover…". The opener never apologizes, never fiddles ("Can everybody hear me?") and never starts with "So, um…".
- **Credentials say how you help, not what you are.** "I help teams ship software people enjoy using", not "I'm a senior engineer with 12 years…".
- **Write a blueprint, not a script.** The goal is 90/10: 90% of attention on the audience, 10% on content. Notes are cue words. Write out word for word only the lines that must land exactly: name, credential, hook, circle of knowledge question, takeaway summary, directionals, prepared questions, closing sentence.
- **Re-engage on a schedule.** Ask a question roughly every 7 minutes and change the activity every 20 minutes (the 7/20 rule). Prepare every question in advance and tag it by type: Recall, Leading, Relevance or Expertise.
- **Directionals start with an action verb.** "Write that down." "Turn to page 3." "Discuss that with your neighbor."
- **The deck follows the speaker.** Each cue in the notes is a beat on the slide: the element being talked about appears or lights up, covered ones step back, and nothing is on screen before its moment. Slides connect through a small grammar of transitions (morph for continuity, fade within a takeaway, section for a new takeaway, still for the moments the presenter stands still), chosen from how two slides relate, never for decoration.
- **Fewer elements.** One assertion and one piece of evidence per slide, at most 5 beats. The scripted sentences live in the notes, not on the slides.
- **No bullet points.** A slide never carries a list of sentences: a list is the presenter's notes projected on the wall, and it breaks the picture. The evidence is one picture: a number, a diagram, a flow, an image, or two to four key words with a caption each. The only list in a deck is the takeaways, and no list on a slide shows a number or a dash as its mark.
- **Three type sizes, and the focus is the largest.** Focus, title and body are the only sizes on a slide; whatever the presenter is talking about right now is the biggest text, and nothing crosses the card's safe area. No emojis on slides.
- **Never ask "Any questions?".** Always ask "What questions do you have about [topic]?", then wait a full seven seconds.
- **The close mirrors the hook.** "You have just learned [N] [things] that will [why]." The why goes last, then a specific thank-you, then a pleasantry and a step away from the sweet spot.
- **Be yourself.** Humor and rapport techniques come from the presenter's own personality type (Fascinator, Inspirer, Energizer or Performer), never a borrowed one.

## Reference files

- `references/method.md`: the Rule the Room method in full. Read it first.
- `references/decisions.md`: the decision catalogue, with options, recommendation heuristics and format applicability.
- `references/deliverables.md`: the structure and content rules for each output file, including `prompt.md`.
- `references/design.md`: DESIGN.md handling and the default Apple Liquid Glass design.
- `assets/glass.css`, `assets/page.html`, `assets/slides.html`: the default stylesheet and HTML templates.
