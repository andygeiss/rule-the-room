# SPEC

- **Job:** an agent skill that plans and builds a presentation with Jason Teteak's Rule the Room method: the user makes every decision, and the skill delivers speaker notes, coaching, slides and a handout.
- **Why:** most talks fail the audience in the first five minutes and never check whether anything landed; this skill puts the method's opener, engagement and checks into every deck without the presenter having to learn it first.
- **Guardrails:** the deliverables are self-contained HTML that works offline, with no build tool and no external resources except an optional font. The deck's JavaScript is the one deliberate exception to the baseline's "no JavaScript" rule, because a presentation runs from a file, not a server.
- **Done means:** the reference build in `examples/ship-on-friday/` passes its own `prompt.md` acceptance checks, and its `slides.html` steps through every beat and transition without console errors in Chromium, Firefox and WebKit.
