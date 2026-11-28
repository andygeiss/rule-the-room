# rule-the-room

An agent skill (`SKILL.md` is the entry point) plus a small Go checker (`main.go`, `internal/acceptance/`). `SPEC.md` says what it is for and when work is done.

## Commits

Use Conventional Commits: `type(scope): summary`, with `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `build`, `ci`, `perf` or `style`. Mark a breaking change with `!` after the type or a `BREAKING CHANGE:` footer. The body says why.

The type decides the next version: `fix` is a patch, `feat` a minor, `!` a major. A breaking change includes a new `prompt.md` format, a changed checker exit code or output, or a deck rule that makes an existing build fail its checks.

## Before every commit

- `make check` is green. It runs the Go gates and checks `examples/ship-on-friday/` against its own `prompt.md`.
- A change to `assets/` or `references/` that changes what the skill builds also updates the example, so the commit shows its effect. Commit the skill change first, then the example, with `Skill commit:` in its `prompt.md` naming the first commit.
- Deck changes get the manual browser pass in `examples/README.md`: at every beat, three type sizes, the current beat strictly the largest text, nothing crossing the safe area.

## Releases

`make ci && git tag -a vX.Y.Z -m "…" && git push --atomic origin HEAD:main vX.Y.Z`, then a GitHub release with notes. Still v0: no compatibility promise yet.
