package acceptance

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const example = "../../examples/ship-on-friday"

func TestCheck_ReferenceExamplePasses(t *testing.T) {
	t.Parallel()
	fails, err := Check(example)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(fails) > 0 {
		t.Errorf("the reference example fails its own checks:\n%s", strings.Join(fails, "\n"))
	}
}

// copyExample copies the reference build into a temp folder and replaces every old with new in one file.
func copyExample(t *testing.T, file, old, new string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range Files {
		b, err := os.ReadFile(filepath.Join(example, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		s := string(b)
		if name == file {
			if !strings.Contains(s, old) {
				t.Fatalf("%s does not contain %q", name, old)
			}
			s = strings.ReplaceAll(s, old, new)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(s), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return dir
}

func TestCheck_CatchesEachBreak(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, file, old, new, want string
	}{
		{"a changed transition", "slides.html", `data-id="S11" data-at="12:30" data-transition="section"`, `data-id="S11" data-at="12:30" data-transition="fade"`, "S11 transition"},
		{"a moved timing mark", "slides.html", `data-at="07:15"`, `data-at="07:30"`, "S7 data-at"},
		{"a timing row out of step", "speaker-notes.md", "| 12:30 | T2 Roll back in one click | S11–S14 |", "| 12:30 | T2 Roll back in one click | S11–S13 |", "timing row 12:30 S11–S14"},
		{"a missing cue", "slides.html", `<li data-beat="2">option B`, `<li>option B`, "S8 cues"},
		{"an extra beat", "slides.html", `<li data-beat="3">What happens to rollback time`, `<li data-beat="4">What happens to rollback time`, "S10 has 4 beats"},
		{"a morph with no partner", "slides.html", `<h2 data-morph="t1">Ship small changes every day</h2>`, `<h2 data-morph="x1">Ship small changes every day</h2>`, "S5 morphs but shares no"},
		{"an emoji on a slide", "slides.html", `<p class="timer">60 s write</p>`, `<p class="timer">60 s ✍️</p>`, "S9 has an emoji"},
		{"an inline font size", "slides.html", `<h2>Rollback is a button, not a project</h2>`, `<h2 style="font-size:2em">Rollback is a button, not a project</h2>`, "S12 sets a font size"},
		{"a bullet list on a slide", "slides.html", `<div class="stat" data-beat="1"><b>4×</b><span>fewer failed deploys under 200 lines</span></div>`, `<ul><li data-beat="1">4× fewer failed deploys under 200 lines</li></ul>`, "S6 has a bullet list"},
		{"a number as a list mark", "slides.html", `<li data-morph="t1">Ship small changes every day</li>`, `<li data-morph="t1">1. Ship small changes every day</li>`, "S4 starts a line with a number or dash"},
		{"a dash as a list mark", "slides.html", `<li data-beat="1">Spot it: the alert names your deploy</li>`, `<li data-beat="1">– Spot it: the alert names your deploy</li>`, "S12 starts a line with a number or dash"},
		{"a reworded takeaway", "handout.md", "Roll back in one click", "Roll back with one click", `takeaway "Roll back in one click" missing from handout.md`},
		{"a reworded hook", "handout.md", "so you get your evenings and weekends back.", "so you get your weekends back.", "main hook missing from handout.md"},
		{"a question without its tag", "speaker-notes.md", "❓ Q6 [Relevance]", "❓ Q6", "Q6 [Relevance] missing"},
		{"an external stylesheet", "coaching.html", "<head>", `<head><link href="https://example.com/x.css" rel="stylesheet">`, "coaching.html loads an external resource"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fails, err := Check(copyExample(t, tt.file, tt.old, tt.new))
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			if !slices.ContainsFunc(fails, func(f string) bool { return strings.Contains(f, tt.want) }) {
				t.Errorf("no failure mentions %q; got:\n%s", tt.want, strings.Join(fails, "\n"))
			}
		})
	}
}

func TestParsePrompt(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile(filepath.Join(example, "prompt.md"))
	if err != nil {
		t.Fatalf("read prompt.md: %v", err)
	}
	p, err := ParsePrompt(string(b))
	if err != nil {
		t.Fatalf("ParsePrompt: %v", err)
	}
	if got, want := len(p.Slides), 19; got != want {
		t.Errorf("slides: got %d, want %d", got, want)
	}
	if got, want := len(p.Questions), 10; got != want {
		t.Errorf("questions: got %d, want %d", got, want)
	}
	if got, want := p.Takeaways, []string{"Ship small changes every day", "Roll back in one click", "Watch three numbers after deploying"}; !slices.Equal(got, want) {
		t.Errorf("takeaways: got %v, want %v", got, want)
	}
	if s := p.Slides[4]; s.Transition != "morph" || !slices.Equal(s.Morph, []string{"t1"}) || s.BeatMode != "build" {
		t.Errorf("S5: got %+v, want a morph sharing t1 in build mode", s)
	}
	if s := p.Slides[9]; s.BeatMode != "focus" || s.Beats != 3 {
		t.Errorf("S10: got %+v, want focus mode with 3 beats", s)
	}
	if !strings.HasPrefix(p.Hook, "I'm going to show you how to deploy") {
		t.Errorf("hook: got %q", p.Hook)
	}
	if len(p.Timing) != 10 {
		t.Errorf("timing rows: got %d, want 10", len(p.Timing))
	}
	if _, err := ParsePrompt("no table here"); err == nil {
		t.Error("ParsePrompt without a slide table: got nil error")
	}
}
