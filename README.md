# rule-the-room

This is an agent skill. It plans and builds presentations with Jason Teteak's **Rule the Room** method.

The agent walks you through every decision. For each one it offers 2–4 tailored options and recommends one. The decisions are: language (German or English), target audience, format, presentation personality, hook, circle of knowledge, takeaways, engagement, understanding checks, close and design. Then it builds:

| File | What it is |
|---|---|
| `decisions.md` | Log of every choice. Revisions start here |
| `speaker-notes.md/.html` | The *blueprint*: timed cues, with only the must-land lines scripted |
| `coaching.md/.html` | Personal coaching: personality, voice map, body and eyes, Q&A, rehearsal plan |
| `slides.md/.html` | Self-contained deck that builds step by step with the speaker notes and morphs between related slides. Keys: ←/→ step, **N** notes, **P** presenter view, **T** theme, **F** fullscreen |
| `handout.md/.html` | Printable handout with takeaways, writing space, benchmark sheet and action plan |
| `prompt.md` | Self-contained rebuild prompt: every final decision and wording, for non-interactive runs |

Styling comes from the project's `DESIGN.md` when there is one. Otherwise the agent uses an Apple Liquid Glass–inspired default that supports light/dark mode, reduced transparency and clean print output.

## Layout

```
SKILL.md                  workflow (entry point)
SPEC.md                   what the skill is for and when it is done
main.go, internal/        `go run . <folder>`: checks a build against its prompt.md
Makefile                  `make check` runs the Go gates and checks the example
examples/                 reference build, also used to compare skill versions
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

### The checker (optional)

`rule-the-room` checks a finished build against the acceptance checks in its own `prompt.md`. It needs Go 1.27.4 or newer:

```sh
go install github.com/andygeiss/rule-the-room@latest
rule-the-room presentation-<slug>/     # one line per failed check, exit 1 if any failed
```

Pipeline mode doesn't write `prompt.md` into a rebuild, so copy it in before checking one. In a clone, `go run . <folder>` does the same, and `make check` runs it on the example.

## Example

[`examples/ship-on-friday/`](examples/ship-on-friday/) is a complete reference build: a 30-minute training with every deliverable, every transition and beat mode, and the `prompt.md` that rebuilds it. [`examples/ship-on-friday-de/`](examples/ship-on-friday-de/) is the same talk in German, with du/ihr. Open either `slides.html` and press → to step through, or **P** for the presenter view. [`examples/README.md`](examples/README.md) explains how to use them to compare two versions of the skill.

## Rebuild in a pipeline

Every run also writes `prompt.md`. It carries all final decisions and must-land lines, so a later run can rebuild the presentation without asking anything:

```sh
claude -p "$(cat presentation-<slug>/prompt.md)" --permission-mode acceptEdits
```

The skill sees the `<!-- rule-the-room:prompt -->` marker and switches to pipeline mode: no questions, verbatim lines kept exactly, acceptance checks run, and a report of the files and any open placeholders. The scripted lines, takeaways, questions, slide list, timing and design tokens are pinned. The cue words and connective prose can still vary slightly between runs. To change the talk, edit `prompt.md` (or revise interactively, which regenerates it) and rerun.

## Waived baseline rules

- **No hand-written JavaScript** (baseline-development, `stack/html.md`) — waived 2026-11-28 by Andy.
  A deck opened from a file needs keyboard stepping, beats, transitions and a synced presenter window, and there is no server to answer hypermedia requests.
  Scoped to the inline scripts in `assets/slides.html` (deck) and `assets/page.html` (theme toggle and print button): no build step, no dependencies, no network requests. The notes, coaching and handout pages read fully with scripts off; the deck does not.

## Sources

Based mainly on *Facilitate: Lead Valuable Group Discussions* (Rule the Room Public Speaking, 2016) and *Rule the Room* by Jason Teteak and Dale Burg. "Rule the Room" is Jason Teteak's method. This skill is an independent study aid and is not affiliated with him.

## License

[MIT](LICENSE). The license covers this skill's text, templates and styles. The Rule the Room method itself belongs to Jason Teteak.

## Choosing tests

Run `make ci-plan` to see the changed files, the previous green commit
and the Go packages that use them. Use `make test PKG=.` with a package
path for a local run. `make check` selects on the working tree. `make ci`
checks a fresh archive and records a new base only after every gate passes.
Both keep the race detector, shuffling and the other build checks.

Use `make ci-full` for production. A new checkout, changed build settings,
sensitive paths and unmapped changes also run the full suite. Keep
[the selector](scripts/testscope.go) in sync with the
[engineering baseline](https://github.com/engineering-baseline/dev/blob/v6.1.0/operations/ci.md#selecting-tests).
