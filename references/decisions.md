# Decision catalogue

Every decision is offered as 2–4 tailored options with the **recommendation first**. The rounds group decisions that the user can judge together. With `AskUserQuestion`, one round is one call of up to 4 questions. Put the full candidate text in each option's `description` (or in `preview` when comparing longer text, such as a hook sentence or a takeaway set), and keep the `label` to 1–5 words.

Applicability key: **K** keynote · **T** training/workshop · **M** meeting · **V** virtual/webinar · **P** pitch/demo · **S** short talk (≤ 10 min). "all" means every format.

Before each round, give the user a two-line orientation: what this round decides and why it matters in the method. After each round, echo the choices in one line.

---

## Round 0: Frame (all)

Topic and behavior change are the only open questions (see SKILL.md, Intake). Then:

### 0.1 Language
- **Options:** English · Deutsch · mixed (for example slides in English, notes and coaching in German) · other, if the user asks.
- **Recommend:** the language the user writes in. Recommend mixed only if the user said the audience is international but the presenter works in German.

### 0.2 Form of address (only if German is in play)
- **Options:** Sie (formal) · du/ihr (informal).
- **Recommend** Sie for corporate, executive, public-sector, customer-facing and mixed or unknown audiences. Recommend du/ihr for tech communities, meetups, startups, internal teams that already use du, and students.
- Applies consistently to slides, the handout and every scripted line.

### 0.3 Target audience
- **Options:** 2–4 concrete profiles derived from the topic. Each gives a role, prior knowledge, rough size, and what they care about. For example: (a) "Team leads already using Kubernetes, 20–40 people, want less on-call pain" · (b) "CTOs deciding whether to adopt, 8–12 people, care about cost and risk" · (c) "Developers new to the topic, 100+ at a meetup, want a working start".
- **Recommend:** the profile closest to what the user has said. If several fit, recommend the narrowest one, because a hook can only hit one set of pain points.
- **Follow-up (same round, if unknown):** pain and pleasure points. Offer two or three candidate sets based on Teteak's interview questions (worries, challenges, problems caused → pain; ideal outcome, what it would do for them → pleasure). The user can tick, add or replace. If the user can interview or survey real audience members, suggest it, and give them the five questions from `method.md` §4.1.

### 0.4 Format and duration
- **Options:** the format list (K/T/M/V/P/S) combined with plausible lengths. For example "Training, 90 min, in-person room, ~20 people" versus "Keynote, 30 min, stage, 300 people".
- **Recommend:** whatever the user's wording implies. If the topic is skill-building and longer than 45 minutes, recommend training, because then the oral review, benchmarks and practice apply.
- Duration drives the number of takeaways (§2.2) and the engagement schedule (§3.2).

### 0.5 Presenter
- **Options:** I'm presenting · someone else is (name or role) · co-presenters.
- **Recommend:** "I'm presenting" unless the user said otherwise. The coaching is addressed to whoever presents.

---

## Round 1: Credibility and voice of the talk

### 1.1 Presentation personality (all)
- **Options:** Fascinator · Inspirer · Energizer · Performer. Each option description gives the endearing trait and two typical moves from `method.md` §5.2. Add "Not sure, help me find out" as a fourth option if needed, then ask the two axis questions (Thinker or Feeler, Responder or Leader, answered as their nine-year-old self) and map the answers.
- **Recommend:** base it on evidence in the conversation (how the user writes, what they say they enjoy). If there is none, recommend "help me find out". Never recommend based on what would suit the topic. The rule is to be yourself.
- **Drives:** the rapport and humor moments (§3.3), the coaching tone, and slide imagery suggestions.

### 1.2 Credential line (all)
- **Options:** 2–3 elevator-pitch lines that state how the presenter **helps** this audience, each from a different angle (the pain point relieved, the pleasure point enhanced, the result for people like them). Avoid titles and years.
- **Recommend:** the line that most directly relieves the audience's top pain point.
- If the presenter is known to the room (for example in an internal meeting), offer the "brief welcome" variant as an option.

### 1.3 Opening move (all; affects the first 60 seconds)
- **Options:**
  - (a) **Classic:** name, then credential, then hook, then circle of knowledge. This is the workbook sequence.
  - (b) **Hook first:** walk in, deliver the hook, then name and credential. Useful with strong energy, but it departs from the workbook.
  - (c) **Brief welcome** for a known group, then the hook.
- **Recommend** (a), unless the presenter is already known (then c).

---

## Round 2: The hook and what they want to know

### 2.1 Main hook (all)
- **Options:** three candidate one-sentence hooks. Each starts with "I'm going to show you…" (or the German form), leads with the why (happiness, success or freedom), then gives the what, in audience vocabulary. Vary them by which universal goal leads. For example: success-led "…close more deals in less time…", freedom-led "…stop working weekends…", happiness-led "…enjoy client calls again…".
- **Recommend:** the one whose why matches the strongest pain or pleasure point from 0.3. Note the five-criteria check (why, what, WIIFM, familiar words, one sentence) next to each option.

### 2.2 Circle of knowledge question (K T M V; optional for S and P)
- **Options:** three candidate questions in the form "What are the top three [qualities/things/features] that make a great [X]?". All of them must be positive, open-ended and expertise-revealing. Add a fourth option: "Skip the circle of knowledge". Recommend skipping only for S and P under 10 minutes, or audiences over about 1,000 without a way to pair up.
- **Format variant** (same question if useful): in person, pairs and relayers shouting out · virtual, type in the chat or use breakout pairs · large hall, write, then take five shout-outs without pairs.
- **Recommend:** the question whose likely answers overlap most with the planned takeaways. That overlap is what makes the reveal feel "psychic".

### 2.3 Takeaway set (all)
- **Options:** 2–3 different *cuts* of the content into takeaways. Each takeaway starts with an action verb, has seven words or fewer and uses no jargon. For example, (a) a set organised by the audience's workflow steps, (b) a set organised by their pain points, (c) a set organised by quick win → deep skill.
- **How many:** S, 1–3 · 20–30 min, 3 · 45–60 min, 3–5 · 90+ min training, 5–7, or one per lesson.
- **Recommend:** the cut that mirrors the predicted circle of knowledge answers and has the clearest first quick win.
- Show the one-sentence summary that goes with each set ("I'm going to show you five ways to…").

### 2.4 Order and lesson hooks (K T V P; light version for S)
- **Options:** the order of takeaways: (a) quick win first, (b) logical or workflow order, (c) biggest pain first. Show the lesson hook sentence for each takeaway under the recommended order.
- **Recommend** (a) quick win first, so the audience feels success early, unless the content has hard dependencies (then b).

---

## Round 3: Engagement, verification and rapport

### 3.1 Content shape per takeaway (T K V)
- For each takeaway, classify its main objective as convention, algorithm or concept, and propose how to teach it: definition and example; step visual; or lead-to-discovery with the thesis at the end. Present this as one table, and offer "Looks right" or "Adjust" rather than separate questions.

### 3.2 Engagement intensity (all)
- **Options:**
  - (a) **Full 7/20:** a prepared question every ~7 minutes, an activity change every ~20, and agree-and-see-if-you're-right once per takeaway (at most 3 per hour).
  - (b) **Light:** one question per takeaway, plus agree-and-see twice in the whole talk.
  - (c) **Keynote mode:** relevance and recall questions answered by show of hands or shout-out, plus one agree-and-see.
- **Recommend:** (a) for T, (c) for K over 100 people, (b) for M, P and S.
- Prepared questions per hour, by type: recall 1–3, leading 1–3, relevance 1–3, expertise 1–3 (an expertise question only if there are identifiable experts in the room).

### 3.3 Rapport and humor moments (all)
- **Options:** 3–4 concrete moments drawn from the chosen personality's five ways (`method.md` §5.2), tailored to the topic. For example, for an Energizer: "Show-of-hands challenge slide: which config is faster?"; for an Inspirer: "Story: the night the pager went off 14 times". The user picks 1–3. Stories the user has to supply are marked **[your story]**.
- **Recommend:** the moment that sits right after the first takeaway lands. People laugh when they feel good, and they feel good after a win.

### 3.4 Understanding checks (T fully; K V light; M P S usually skip)
- **Options:**
  - (a) An oral review after each takeaway, plus benchmark checks for the 1–2 hardest concepts, plus an independent assessment at the end (training).
  - (b) An oral review after each takeaway only.
  - (c) One oral review before the close.
  - (d) Skip.
- **Recommend:** (a) for training with a go-live or hands-on outcome, (b) for other T and V, (c) for K, (d) for P and S.
- If benchmarks are chosen, the handout gets a benchmark sheet.

### 3.5 Breaks and timing (only if over 60 minutes)
- **Options:** break placement every 60–75 minutes, offered to the audience as a choice ("now, or in 10 minutes?"). Show a timing plan table with the opener within 5 minutes, one block per takeaway, reviews, Q&A and the close.
- **Recommend** a plan that leaves about 10% of the time as buffer, so the talk ends on time.

---

## Round 4: Close, design and deliverables

### 4.1 Close sentence and final ask (all)
- **Options:** 2–3 versions of "You have just learned [N] [things] that will [why from the main hook]", plus an optional single call to action (the behavior change from intake). Include the specific thank-you reason options: "for being such a warm audience", "for your great questions", "for your feedback".
- **Recommend:** the version that repeats the main hook's why most faithfully.

### 4.2 Design source (all)
- **If a DESIGN.md was found:** (a) use DESIGN.md (**recommended**), (b) DESIGN.md colors with the glass material, (c) the Apple Liquid Glass default instead. Mention which file you found and summarise its key tokens in one line.
- **If none was found:** (a) Apple Liquid Glass, auto light/dark (**recommended**), (b) Liquid Glass, light only (best for projectors in bright rooms), (c) Liquid Glass, dark only (stage or dim rooms). Optionally ask for one accent color or brand color.
- See `design.md`.

### 4.3 Slide density (all)
- **Options:**
  - (a) **Minimal:** one idea per slide, large type, an image or a single number, words only for takeaways and steps.
  - (b) **Balanced:** a sentence headline plus one picture of up to four parts: numbers, key words with a caption each, or a flow.
  - (c) **Reference deck:** denser, intended to be read later.
- **Recommend** (a) for K and S, (b) for T, M, V and P. Steer away from (c), since the handout exists to carry the detail. No option has bullet points: a bullet list is never offered and never built (`deliverables.md`, "No bullet points"). In any option, the takeaways slide is shown and **not read aloud**.
- **Not a decision: transitions and beats.** You choose them while building, from the relationship between slides and the cues in the speaker notes (`deliverables.md`, "Beats" and "Transitions"). Don't ask the user to pick effects. Mention in the review that the deck builds step by step with → and that they can ask for "calmer" (fewer morphs, fades only) or "no builds" (every slide complete on arrival, `focus` mode where a highlight is still useful).

### 4.4 Deliverables and contact (all)
- **Options:** all four as MD and HTML (**recommended**) · a subset · MD only. Ask for the contact line for the final slide and the handout (name, email or URL), or leave a clearly marked placeholder.
- Paper size for the handout: A4 (recommend for German or EU) or US Letter.

---

## When the user says "just decide"

Take every recommendation above and apply format applicability. Write all of it to `decisions.md` with "(default)" next to each entry, list the five most consequential defaults (language, audience, hook, takeaways, design) in your reply so the user can override them cheaply, and proceed to build.
