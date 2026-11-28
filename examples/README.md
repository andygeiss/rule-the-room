# Examples

Each folder is a complete build by the skill: the decision log, all four deliverables as Markdown and HTML, and the `prompt.md` that rebuilds it. Open the HTML files straight from disk; they work offline.

## ship-on-friday

A 30-minute training for backend engineers: *Ship on Friday Without Fear*. The presenter, Anna Berger, and every number in it are fictional. It was built with the skill's recommended defaults and covers every feature:

| Feature | Where |
|---|---|
| Credential, hook, circle of knowledge, takeaways reveal | S1–S4 |
| Morph: agenda item → section headline | S4 → S5 |
| Morph: the claim stays while the evidence changes to a flow | S6 → S7 |
| Section transitions for a new takeaway and the summary | S11, S15, S18 |
| Still slides for the hook and the activities | S2, S3, S8, S9, S17 |
| Beats in `build` mode | S6, S12, S18 |
| Beats in `stack` mode (HTML flow and timeline) | S7, S13 |
| Beats in `focus` mode (oral reviews, the three numbers) | S10, S14, S16 |
| Highlighted phrases with `<mark>`, answer as the last beat | S8 (agree-and-see) |
| Benchmark check with a Yes/No sheet | S9, handout |
| Presenter view with clock against the timing plan | press **P** in `slides.html` |

`slides.md` uses the slide format from `references/deliverables.md`, and the speaker notes reference every beat as `S7·b3`.

## ship-on-friday-de

The same training in German, with du/ihr as the form of address (the handout says du to each reader). It has the same 19 slides, timing, transitions, beats and question IDs as `ship-on-friday`, so the two decks show what the skill changes for German:

- German quotes („…“), a non-breaking space before units (30 s, 5 %) and before a dash, numbers as 4.000
- takeaways as imperatives that start with the verb: „Rollt mit einem Klick zurück“
- question tags in German: `[Erinnerung]`, `[Leitfrage]`, `[Relevanz]`, `[Expertise]`
- all template chrome in German: the help line, the notes and presenter labels, the print button, the footer
- `<html lang="de">`, so screen readers use German; slides never hyphenate, the notes and pages do

`prompt.md` stays in English, because it addresses the agent; its VERBATIM lines are German.

## Compare two versions of the skill

The committed files are the reference output of the skill at the commit named in `prompt.md`. To see what a newer version changes:

1. **Rebuild into a scratch folder** with the version you want to test installed:

   ```sh
   claude -p "$(cat examples/ship-on-friday/prompt.md)

   Write to /tmp/rtr-new/ instead of the folder named above." --permission-mode acceptEdits
   ```

2. **Run the acceptance checks** on the new build. They are the checks listed in `prompt.md`, as a Go program in this repository. Pipeline mode never rewrites `prompt.md`, so copy it in first:

   ```sh
   cp examples/ship-on-friday/prompt.md /tmp/rtr-new/
   go run . /tmp/rtr-new
   ```

   It prints one line per failed check and exits 1 if any failed. `make check` runs the same program on this example, so the reference build can never drift from its own prompt.

3. **Compare the structure.** These parts are pinned by the prompt and should match exactly. A difference here is a real change in the skill:

   ```sh
   diff <(grep -o 'data-[a-z-]*="[^"]*"' examples/ship-on-friday/slides.html) \
        <(grep -o 'data-[a-z-]*="[^"]*"' /tmp/rtr-new/slides.html)
   ```

   This covers slide IDs, timing marks, transitions, morph names and beats.

4. **Compare the content.** Run `diff -u` on each `.md` file. Every VERBATIM line from `prompt.md` must be identical. Cue words and connecting prose may vary from run to run; that variation alone is not a regression.

5. **Look at it.** Open both `slides.html` files side by side and step through with →. At every beat, the current element must be the largest text, the slide must use only three type sizes, and nothing may touch the card's edge. Check the transitions and the presenter view too. This browser pass is manual: the Go checks read files, not rendered pages.

When a skill change is intended, rebuild the example in place (drop the "Write to …" line) and commit the new reference output together with the skill change, so the diff of that commit shows its effect.
