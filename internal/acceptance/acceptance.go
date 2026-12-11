// Package acceptance checks a presentation folder built by the rule-the-room skill
// against the acceptance checks of its own prompt.md.
//
// It covers what can be read from the files: the slide list, transitions, beats,
// cues, verbatim lines, questions, timing, offline HTML, emojis, inline font
// sizes, bullet lists and typed list marks. What only a browser can see (type
// sizes at each beat, the safe area) is the manual pass described in
// examples/README.md.
package acceptance

import (
	"cmp"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Files every complete build contains.
var Files = []string{
	"decisions.md", "speaker-notes.md", "speaker-notes.html", "coaching.md", "coaching.html",
	"slides.md", "slides.html", "handout.md", "handout.html", "prompt.md",
}

// A Slide is one row of the prompt.md slide table.
type Slide struct {
	ID         string
	Layout     string
	At         string
	Transition string
	Morph      []string // names shared with the previous slide, for a morph
	BeatMode   string   // "build" when the table says "–"
	Beats      int
}

// A Question is one row of the prompt.md engagement table.
type Question struct {
	ID, Type, Slide string
}

// Prompt is what the checks need from prompt.md.
type Prompt struct {
	Slides    []Slide
	Questions []Question
	Takeaways []string
	Hook      string
	Verbatim  []string // quoted lines of the sections before the timing plan
	Timing    [][2]string
}

var (
	slideRow    = regexp.MustCompile(`(?m)^\| (S\d+) \| (\w+) \| (\d\d:\d\d) \| (\w+)(?: \(([^)]*)\))? \| ([\w–]+) \| (\d+) \|`)
	questionRow = regexp.MustCompile(`(?m)^\| (Q\d+) \| (\[\w+\]) \| (S\d+) \|`)
	takeawayRow = regexp.MustCompile(`(?m)^\| T\d+ \| ([^|]+?) \|`)
	timingRow   = regexp.MustCompile(`(?m)^\| (\d\d:\d\d)–\d\d:\d\d \| [^|]+\| (S\d+(?:–S\d+)?|–) \|`)
	hookLine    = regexp.MustCompile(`(?m)^- Main hook: "([^"]+)"`)
	quoted      = regexp.MustCompile(`"([^"]{12,})"`)
)

// ParsePrompt reads the parts of a prompt.md that the checks compare against.
func ParsePrompt(text string) (Prompt, error) {
	var p Prompt
	for _, m := range slideRow.FindAllStringSubmatch(text, -1) {
		beats, err := strconv.Atoi(m[7])
		if err != nil {
			return p, fmt.Errorf("beats of %s: %w", m[1], err)
		}
		s := Slide{ID: m[1], Layout: m[2], At: m[3], Transition: m[4], BeatMode: m[6], Beats: beats}
		if s.BeatMode == "–" {
			s.BeatMode = "build"
		}
		if m[5] != "" {
			for name := range strings.SplitSeq(m[5], ",") {
				s.Morph = append(s.Morph, strings.TrimSpace(name))
			}
		}
		p.Slides = append(p.Slides, s)
	}
	if len(p.Slides) == 0 {
		return p, fmt.Errorf("no slide table found")
	}
	for _, m := range questionRow.FindAllStringSubmatch(text, -1) {
		p.Questions = append(p.Questions, Question{ID: m[1], Type: m[2], Slide: m[3]})
	}
	for _, m := range takeawayRow.FindAllStringSubmatch(text, -1) {
		if t := strings.TrimSpace(m[1]); t != "Takeaway (VERBATIM)" {
			p.Takeaways = append(p.Takeaways, t)
		}
	}
	if m := hookLine.FindStringSubmatch(text); m != nil {
		p.Hook = m[1]
	}
	head, _, _ := strings.Cut(text, "## Timing plan")
	for _, m := range quoted.FindAllStringSubmatch(head, -1) {
		p.Verbatim = append(p.Verbatim, m[1])
	}
	for _, m := range timingRow.FindAllStringSubmatch(text, -1) {
		p.Timing = append(p.Timing, [2]string{m[1], m[2]})
	}
	return p, nil
}

// A DeckSlide is one <section class="slide"> of slides.html.
type DeckSlide struct {
	Classes string
	Attrs   map[string]string
	Content string // the slide-inner part, without the notes
	Notes   string
}

var (
	sectionTag = regexp.MustCompile(`(?s)<section class="slide ([^"]*)"([^>]*)>(.*?)</section>`)
	dataAttr   = regexp.MustCompile(`data-([a-z-]+)="([^"]*)"`)
	beatAttr   = regexp.MustCompile(`data-beat="(\d+)"`)
	morphAttr  = regexp.MustCompile(`data-morph="([^"]+)"`)
	tags       = regexp.MustCompile(`<[^>]+>`)
	listTag    = regexp.MustCompile(`<[uo]l\b[^>]*>`)
	diagram    = regexp.MustCompile(`class="[^"]*\b(?:flow|timeline|steps)\b`)
	// listMark is a number ("1.", "2)") or a dash or bullet typed at the start of an element's text.
	listMark = regexp.MustCompile(`>\s*(?:\d+[.)]|[-–—•*])\s`)
)

// ParseDeck splits slides.html into its slides.
func ParseDeck(text string) []DeckSlide {
	var out []DeckSlide
	for _, m := range sectionTag.FindAllStringSubmatch(text, -1) {
		d := DeckSlide{Classes: m[1], Attrs: map[string]string{}}
		for _, a := range dataAttr.FindAllStringSubmatch(m[2], -1) {
			d.Attrs[a[1]] = a[2]
		}
		d.Content, d.Notes, _ = strings.Cut(m[3], `<aside class="notes">`)
		out = append(out, d)
	}
	return out
}

func beatsIn(s string) []int {
	var out []int
	for _, m := range beatAttr.FindAllStringSubmatch(s, -1) {
		n, err := strconv.Atoi(m[1])
		if err == nil { // the pattern only matches digits; a parse error is impossible
			out = append(out, n)
		}
	}
	return out
}

// hasBulletList reports a <ul> or <ol> in the slide's content that is neither a
// diagram (flow, timeline, steps) nor the takeaways list of a slide--list slide.
func hasBulletList(d DeckSlide) bool {
	if strings.Contains(" "+d.Classes+" ", " slide--list ") {
		return false
	}
	for _, tag := range listTag.FindAllString(d.Content, -1) {
		if !diagram.MatchString(tag) {
			return true
		}
	}
	return false
}

// isEmoji reports pictographs, dingbats and the emoji presentation selector.
func isEmoji(r rune) bool {
	return (r >= 0x1F300 && r <= 0x1FAFF) || (r >= 0x2600 && r <= 0x27BF) || r == 0xFE0F
}

// plain turns HTML into the text a reader sees.
func plain(s string) string { return html.UnescapeString(tags.ReplaceAllString(s, "")) }

// Check runs every acceptance check against the folder and returns one line per failure.
func Check(dir string) ([]string, error) {
	var fails []string
	fail := func(format string, a ...any) { fails = append(fails, fmt.Sprintf(format, a...)) }

	files := map[string]string{}
	for _, name := range Files {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			fail("missing file %s", name)
			continue
		}
		files[name] = string(b)
	}
	if _, ok := files["prompt.md"]; !ok {
		return fails, nil
	}
	p, err := ParsePrompt(files["prompt.md"])
	if err != nil {
		return nil, fmt.Errorf("read prompt.md: %w", err)
	}

	checkDeck(p, files, fail)
	checkText(p, files, fail)
	checkHTML(files, fail)
	return fails, nil
}

func checkDeck(p Prompt, files map[string]string, fail func(string, ...any)) {
	deck := ParseDeck(files["slides.html"])
	if len(deck) != len(p.Slides) {
		fail("slides.html has %d slides, prompt.md lists %d", len(deck), len(p.Slides))
	}
	if n := strings.Count(files["slides.md"], "<!-- S"); n != len(p.Slides) {
		fail("slides.md has %d slides, prompt.md lists %d", n, len(p.Slides))
	}
	var prev []string
	for i, want := range p.Slides {
		if i >= len(deck) {
			break
		}
		got := deck[i]
		id := want.ID
		if got.Attrs["id"] != id {
			fail("slide %d is %q, want %s", i+1, got.Attrs["id"], id)
		}
		if got.Attrs["at"] != want.At {
			fail("%s data-at %q, want %s", id, got.Attrs["at"], want.At)
		}
		if got.Attrs["transition"] != want.Transition {
			fail("%s transition %q, want %s", id, got.Attrs["transition"], want.Transition)
		}
		if !strings.Contains(" "+got.Classes+" ", " slide--"+want.Layout+" ") {
			fail("%s layout %q, want slide--%s", id, got.Classes, want.Layout)
		}
		if mode := cmp.Or(got.Attrs["beat-mode"], "build"); mode != want.BeatMode {
			fail("%s beat mode %s, want %s", id, mode, want.BeatMode)
		}
		beats := beatsIn(got.Content)
		top := 0
		if len(beats) > 0 {
			top = slices.Max(beats)
		}
		if top != want.Beats {
			fail("%s has %d beats, want %d", id, top, want.Beats)
		}
		if top > 5 {
			fail("%s has %d beats, more than 5", id, top)
		}
		cues := beatsIn(got.Notes)
		wantCues := make([]int, top+1)
		for k := range wantCues {
			wantCues[k] = k
		}
		if !slices.Equal(cues, wantCues) {
			fail("%s cues %v, want one per beat %v", id, cues, wantCues)
		}
		var names []string
		for _, m := range morphAttr.FindAllStringSubmatch(got.Content, -1) {
			names = append(names, m[1])
		}
		if len(slices.Compact(slices.Sorted(slices.Values(names)))) != len(names) {
			fail("%s repeats a data-morph name", id)
		}
		if want.Transition == "morph" {
			var shared []string
			for _, n := range names {
				if slices.Contains(prev, n) {
					shared = append(shared, n)
				}
			}
			slices.Sort(shared)
			listed := slices.Sorted(slices.Values(want.Morph))
			if len(shared) == 0 {
				fail("%s morphs but shares no data-morph name with the slide before", id)
			} else if !slices.Equal(shared, listed) {
				fail("%s morph names %v, want %v", id, shared, listed)
			}
		}
		prev = names
		if strings.ContainsFunc(plain(got.Content), isEmoji) {
			fail("%s has an emoji on the slide", id)
		}
		if strings.Contains(got.Content, "font-size") {
			fail("%s sets a font size in slide content", id)
		}
		if hasBulletList(got) {
			fail("%s has a bullet list on the slide", id)
		}
		if listMark.MatchString(got.Content) {
			fail("%s starts a line with a number or dash as a list mark", id)
		}
	}
}

func checkText(p Prompt, files map[string]string, fail func(string, ...any)) {
	notes, decisions := files["speaker-notes.md"], files["decisions.md"]
	slidesText := plain(files["slides.html"])
	for _, v := range p.Verbatim {
		if !strings.Contains(notes, v) && !strings.Contains(decisions, v) {
			fail("verbatim line missing from speaker-notes.md and decisions.md: %q", v)
		}
	}
	for _, t := range p.Takeaways {
		for name, text := range map[string]string{"slides.html": slidesText, "slides.md": files["slides.md"], "speaker-notes.md": notes, "handout.md": files["handout.md"]} {
			if !strings.Contains(text, t) {
				fail("takeaway %q missing from %s", t, name)
			}
		}
	}
	if p.Hook == "" {
		fail("prompt.md has no main hook line")
	}
	for name, text := range map[string]string{"slides.html": slidesText, "handout.md": files["handout.md"], "speaker-notes.md": notes} {
		if p.Hook != "" && !strings.Contains(text, p.Hook) {
			fail("main hook missing from %s", name)
		}
	}
	blocks := strings.Split(notes, "\n## ")
	for _, q := range p.Questions {
		tag := q.ID + " " + q.Type
		i := slices.IndexFunc(blocks, func(b string) bool { return strings.Contains(b, tag) })
		if i < 0 {
			fail("%s missing from speaker-notes.md", tag)
			continue
		}
		if !strings.Contains(blocks[i], q.Slide) {
			fail("%s is not in the block that covers %s", q.ID, q.Slide)
		}
	}
	for _, row := range p.Timing {
		found := false
		for line := range strings.Lines(notes) {
			if strings.HasPrefix(line, "| "+row[0]) && strings.Contains(line, "| "+row[1]+" |") {
				found = true
				break
			}
		}
		if !found {
			fail("timing row %s %s missing from speaker-notes.md", row[0], row[1])
		}
	}
}

func checkHTML(files map[string]string, fail func(string, ...any)) {
	for _, name := range []string{"slides.html", "speaker-notes.html", "coaching.html", "handout.html"} {
		text, ok := files[name]
		if !ok {
			continue
		}
		if strings.Contains(text, `src="http`) || strings.Contains(text, `href="http`) {
			fail("%s loads an external resource", name)
		}
		if strings.Contains(text, "{{") {
			fail("%s has a leftover {{…}} placeholder", name)
		}
	}
}
