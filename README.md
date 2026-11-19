# rule-the-room

This is an agent skill. It plans and builds presentations with Jason Teteak's **Rule the Room** method.

The agent walks you through every decision. For each one it offers 2–4 tailored options and recommends one. The decisions are: language (German or English), target audience, format, presentation personality, hook, circle of knowledge, takeaways, engagement, understanding checks, close and design. Then it builds:

| File | What it is |
|---|---|
| `decisions.md` | Log of every choice. Revisions start here |
| `speaker-notes.md/.html` | The *blueprint*: timed cues, with only the must-land lines scripted |
| `coaching.md/.html` | Personal coaching: personality, voice map, body and eyes, Q&A, rehearsal plan |
| `slides.md/.html` | Self-contained deck. Keys: ←/→, **N** notes, **T** theme, **F** fullscreen |
| `handout.md/.html` | Printable handout with takeaways, writing space, benchmark sheet and action plan |

Styling comes from the project's `DESIGN.md` when there is one. Otherwise the agent uses an Apple Liquid Glass–inspired default that supports light/dark mode, reduced transparency and clean print output.

## Layout

```
SKILL.md                  workflow (entry point)
references/method.md      the method, condensed, with an EN/DE phrase bank
references/decisions.md   decision catalogue: options, recommendation rules, format applicability
references/deliverables.md structure of each output file
references/design.md      DESIGN.md mapping and the glass default
assets/glass.css          default design tokens and styles
assets/page.html          template for notes, coaching and handout
assets/slides.html        deck template
```

## Install

```sh
ln -s "$PWD" ~/.claude/skills/rule-the-room   # all projects
# or, per project:
mkdir -p .claude/skills && ln -s /path/to/rule-the-room .claude/skills/rule-the-room
```

Then ask something like *"Help me prepare a 30-minute talk about our new deployment pipeline for the engineering all-hands."*

## Sources

Based mainly on *Facilitate: Lead Valuable Group Discussions* (Rule the Room Public Speaking, 2016) and *Rule the Room* by Jason Teteak and Dale Burg. "Rule the Room" is Jason Teteak's method. This skill is an independent study aid and is not affiliated with him.

## License

[MIT](LICENSE). The license covers this skill's text, templates and styles. The Rule the Room method itself belongs to Jason Teteak.
