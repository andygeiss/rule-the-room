# Design

All HTML deliverables share one token contract: the CSS custom properties defined at the top of `assets/glass.css`. The templates only use those variables, so changing the look means changing the variables, never the templates.

## 1. Find and read DESIGN.md

Search the working directory, then its parents up to the repo root, for `DESIGN.md` (case-insensitive; also check `docs/` and `.github/`). Read the whole file. A DESIGN.md is the project's statement of how things should look, so when one exists **it wins over the glass default**. Use the default only to fill gaps it leaves.

DESIGN.md files come in two common shapes. Handle both:

- **Token front matter** (YAML between `---` lines; Google's DESIGN.md format and similar): keys such as `colors`, `typography`, `rounded`/`radius`, `spacing`, `components`, `elevation`. Map them directly.
- **Prose / tables:** sections like "Colors", "Typography", "Components", "Do / Don't". Extract the values (hex codes, font names, sizes, radii) and follow the stated rules, such as "no gradients", "sharp corners" or "always use brand blue for primary actions".

### Mapping to the token contract

| Contract variable | Take from DESIGN.md |
|---|---|
| `--accent`, `--accent-contrast` | primary / brand color and its on-color |
| `--text`, `--text-muted` | on-surface / foreground, secondary text |
| `--bg` | background / canvas |
| `--mesh-1..3` | secondary, tertiary and accent tints. If DESIGN.md forbids gradients, set all three to `transparent` |
| `--surface`, `--surface-strong`, `--border`, `--highlight` | surface / card / container colors. If DESIGN.md defines opaque cards (no translucency), use solid colors and set `--blur: 0px` |
| `--radius-lg/md/sm` | rounded / radius scale |
| `--font-sans`, `--font-display`, `--font-mono` | typography families. Always keep a system fallback stack after them |
| `--space-*` | spacing scale |
| `--shadow` | elevation |
| `--type-focus`, `--type-title`, `--type-body` | the type scale, mapped to its three steps that best fit a slide: display, headline, body. Keep them in `cqh` so they scale with the slide, and keep focus > title > body |
| `--slide-pad-y`, `--slide-pad-x`, `--slide-gap*` | spacing or layout margins. Never smaller than the defaults: the safe area protects legibility on projectors that crop the edges |
| `--motion-*`, `--ease-*` | motion / animation durations and easing. If DESIGN.md says "no animation", set every `--motion-*` to `0ms`; beats still change state, just instantly |
| `--beat-past`, `--beat-dim` | rarely defined; keep the defaults unless DESIGN.md sets an emphasis or disabled-state opacity |

Also honor the DESIGN.md dark-mode values if it defines any, its component rules (button shape, list markers, heading case) and its voice and tone rules for any UI labels.

When DESIGN.md is partial, take what it defines and leave the glass defaults for the rest. Record in `decisions.md` which source each token group came from.

If the user chose option (b), "DESIGN.md colors with the glass material", keep the glass `--surface`, `--blur`, `--border` and `--highlight` formulas but derive their tints from the DESIGN.md palette.

## 2. Default: Apple Liquid Glass

This look is inspired by Apple's Liquid Glass material language: translucent, frosted layers that float over a soft, colourful backdrop, with specular edge highlights, generous continuous corner radii, the SF system typeface, and calm hierarchy. It is an evocation of the style, not a copy of Apple assets. Use no Apple logos, product imagery or trademarks.

Characteristics already implemented in `assets/glass.css`:
- **Material:** `backdrop-filter: blur(var(--blur)) saturate(180%)` over a semi-transparent fill, a 1px light border, an inner top highlight (`inset 0 1px 0`) and a soft, wide drop shadow.
- **Backdrop:** a layered radial-gradient "mesh" in blue, violet and teal (light mode is airy, dark mode is deep). Glass only reads as glass when something colourful sits behind it.
- **Type:** `-apple-system, BlinkMacSystemFont, "SF Pro Display", "SF Pro Text", "Inter", "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif`. Display headings use tight tracking (-0.02em) and weight 700. Body text is 17px/1.5.
- **Accent:** system blue `#0A84FF` (dark) / `#007AFF` (light).
- **Shapes:** radii of 28 / 18 / 12px. Pills for tags and buttons.
- **Light and dark:** automatic via `prefers-color-scheme`. Can be forced with `data-theme="light|dark"` on `<html>`, and the deck toggles it with **T**.
- **Motion:** duration grows with what moves: a beat 260 ms, a fade 360 ms, a morph 560 ms, a section change 720 ms. Entries ease out. Exits are faster than entries. Nothing bounces or spins.
- **Accessibility:** `prefers-reduced-transparency` swaps to opaque surfaces, and `prefers-reduced-motion` turns every movement into a short crossfade (state changes stay visible, nothing travels). Text contrast on glass is at least 4.5:1, because the fills are opaque enough (≥ 0.55 light, ≥ 0.5 dark).
- **Print:** glass, blur, mesh and shadows are removed. The output is black on white with hairline borders, which matters for the handout.
- **Fallback:** `@supports not (backdrop-filter: …)` uses more opaque fills, so text stays readable in browsers without backdrop-filter.

Variants from decision 4.2: **light only** sets `<html data-theme="light">`; **dark only** sets `<html data-theme="dark">`. An optional accent color overrides `--accent` in both themes. Pick the contrast color (`--accent-contrast`) as white or near-black based on the accent's luminance.

## 3. Rendering Markdown into the templates

There is no build tool. Write the HTML yourself from the Markdown you just wrote, using:

- `assets/page.html` for speaker notes, coaching and the handout. Replace `{{LANG}}`, `{{TITLE}}`, `{{SUBTITLE}}`, `{{DOC_KIND}}` and `{{CONTENT}}`, and replace the `/*{{CSS}}*/` placeholder with the full contents of `glass.css`, or with the DESIGN.md-derived CSS. Put each top-level `##` section into its own `<section class="card">`. Tables go in `<div class="table-wrap">`. Use `<details>` for the "likely questions" section in the speaker notes.
- **Speaker notes:** wrap each scripted line in `<p class="say">` so it stands out, and render the timing as `<span class="time">`.
- **Handout:** use `.write-lines` (lined space; set the number of lines with `style="--lines:4"`), `.box` for "Your top three", and `.yesno` for the benchmark sheet items. Add `class="handout"` to `<body>` so the print layout applies.
- `assets/slides.html` for the deck. Each slide is a `<section class="slide" data-id="S3" data-at="02:00" data-transition="fade">` containing the content and an `<aside class="notes"><ol class="cues">…</ol></aside>`. Add `data-beat-mode` when it isn't `build`. Use the layout classes `slide--title`, `slide--hook`, `slide--statement` (one big sentence), `slide--evidence` (assertion headline plus one visual in a `<div class="evidence">`), `slide--list`, `slide--steps` (an `<ol class="steps">`), `slide--section` (takeaway opener) and `slide--end`. For a single number use `<div class="stat"><b>4×</b><span>label</span></div>`. For a process use `<ol class="flow"><li data-beat="1"><b>Build</b><span>every merge</span></li>…</ol>`, and for events in time `<ol class="timeline"><li data-beat="1"><b>03:02</b><i></i><span>deploy</span></li>…</ol>` (add `class="ok"` or `class="warn"` to colour a dot). Put either inside `.evidence`. Use inline SVG only for shapes without text, with `var(--accent)`, `var(--accent-soft)` and `var(--text)` so it follows the theme. Never set a font size on slide content; the template's three type roles do it. The beat, morph and transition attributes are specified in `deliverables.md`. Inside each slide, put the content in a `<div class="slide-inner">`. Optional elements: `<p class="eyebrow">` for a small kicker above a headline (for example "Takeaway 2"), `<p class="timer">30 s write · 30 s agree · relayers</p>` for circle of knowledge and agree-and-see slides (no emojis on slides), and `<div class="placeholder">` for images the user still has to supply. Replace `{{LANG}}`, `{{TITLE}}`, `/*{{CSS}}*/` and `{{SLIDES}}`.

- **Translate the template chrome** for German: the footer („Basierend auf der Rule-the-Room-Methode von Jason Teteak“), the `Print` button („Drucken“), the deck help line („← → weiter · N Notizen · P Referentenansicht · T Hell/Dunkel · F Vollbild“), and the `L` strings at the top of the deck script (`Notizen`, `Weiter`, `Schritt`, `Ende`, `Plan`, `im Plan`, `zurück`, `voraus`) plus the presenter clock label („Verstrichen · R zurücksetzen“).
- **Forced theme:** if the user chose a fixed theme (light only or dark only), set `data-theme` on `<html>` and remove the theme toggle button and the `T` shortcut hint.

Escape `<`, `>` and `&` in the content. Keep the HTML semantic: headings in order, real lists, real tables. Set `lang` correctly on `<html>` (`de` or `en`) so hyphenation and screen readers work. German text gets `hyphens: auto`, which is already in the CSS.

After writing each HTML file, sanity-check it: no leftover `{{…}}` placeholders, and the slide count matches `slides.md`. For the deck, also check that every `morph` slide shares a `data-morph` name with the slide before it, that no `data-morph` name repeats within a slide, that each slide's cue list has one entry per beat, and that no emoji and no `font-size` appear in slide content. If a browser tool is available, open `slides.html` and one page file, check both themes, and fix anything clipped or unreadable. Step through the deck once with → to see every beat and transition, and open the presenter view with **P**. At each beat, confirm that the current element is the largest text and that nothing touches the card's edge.
