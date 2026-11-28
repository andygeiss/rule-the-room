# SPEC

- **Job:** an agent skill that plans and builds a presentation with Jason Teteak's Rule the Room method: the user makes every decision, and the skill delivers speaker notes, coaching, slides and a handout.
- **Why:** most talks fail the audience in the first five minutes and never check whether anything landed; this skill puts the method's opener, engagement and checks into every deck without the presenter having to learn it first.
- **Guardrails:** the deliverables are self-contained HTML that works offline, with no build tool and no external resources except an optional font. Waivers: see *Waived baseline rules* in the README.
- **Done means:** `make ci` is green, which includes the reference build in `examples/ship-on-friday/` passing its own `prompt.md` acceptance checks, and the manual browser pass in `examples/README.md` holds in Chromium, Firefox and WebKit.
