package inlineedit

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPresetsSkipEqualUpdates(t *testing.T) {
	var s State
	rev := s.presetsRevision()
	s.SetPresets([]Preset{})
	if rev.Peek() == 0 {
		t.Fatal("empty override did not hide defaults")
	}
	items := []Preset{{Label: "Edit", Instruction: "Revise"}}
	s.SetPresets(items)
	before := rev.Peek()
	s.SetPresets(items)
	items[0].Label = "Changed"
	if rev.Peek() != before || s.presets[0].Label != "Edit" {
		t.Fatal("equal update republished or aliased the caller's list")
	}
	s.SetPresets(nil)
	if rev.Peek() == before || s.hasPresets {
		t.Fatal("nil did not restore defaults")
	}
}

func BenchmarkPresetSyncAndRead(b *testing.B) {
	var s State
	a := controls{documentView: &documentView{state: &s}}
	items := make([]Preset, 100)
	s.SetPresets(items)
	b.ReportAllocs()
	for b.Loop() {
		s.SetPresets(items)
		if len(a.presets()) != len(items) {
			b.Fatal("missing presets")
		}
	}
}

func BenchmarkReviewWidth(b *testing.B) {
	before := "Some prose "
	cmp, err := textdiff.Compare("old", "new", textdiff.Words)
	if err != nil {
		b.Fatal(err)
	}
	var p rangeLayout
	tt := ui.NewTester(func() {
		c := ui.Current()
		tok := theme.TokensOf().Peek()
		a := &prosePassage{before: before, selected: "old", after: strings.Repeat("sample prose ", 3700), cmp: cmp}
		var builder diffBuilder
		d := builder.build(cmp, tok, before, a.after, false)
		d.fontSize, _ = resolveReadingTypography(0, 0, tok)
		d.style = readingStyleAttr(0, 0, tok)
		p = rangeLayout{c: c, v: &documentView{tokens: ui.NewSignal(tok)}, part: ui.NewMemo(func() *prosePassage { return a }), diff: ui.NewMemo(func() *inlineDiff { return d })}
	}, 600, 400)
	defer tt.Close()
	tt.Frame()
	w := float32(510)
	b.ReportAllocs()
	for b.Loop() {
		p.syncCache(w)
		w = 1030 - w
		if !p.cache.hasStartX || len(p.cache.draws) == 0 || !p.cache.draws[0].Valid {
			b.Fatal("missing anchor or marker")
		}
	}
}

func BenchmarkReviewDimming(b *testing.B) {
	cmp, err := textdiff.Compare(strings.Repeat("old word ", 100), strings.Repeat("new word ", 100), textdiff.Words)
	if err != nil {
		b.Fatal(err)
	}
	var tok *theme.Tokens
	tt := ui.NewTester(func() { tok = theme.TokensOf().Peek() }, 600, 400)
	defer tt.Close()
	tt.Frame()
	var builder diffBuilder
	dim := false
	b.ReportAllocs()
	for b.Loop() {
		dim = !dim
		builder.build(cmp, tok, "", "", dim)
	}
}

func TestReviewDimmingReusesSegments(t *testing.T) {
	first, err := textdiff.Compare("old word", "new word", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	second := *first
	var tok *theme.Tokens
	tt := ui.NewTester(func() { tok = theme.TokensOf().Peek() }, 600, 400)
	defer tt.Close()
	tt.Frame()
	measure := func(other *textdiff.Comparison) float64 {
		var builder diffBuilder
		dim := false
		return testing.AllocsPerRun(20, func() {
			dim = !dim
			cmp := first
			if dim {
				cmp = other
			}
			builder.build(cmp, tok, "", "", dim)
		})
	}
	stable, changed := measure(first), measure(&second)
	if stable >= changed {
		t.Fatalf("same comparison allocations %g, replacement %g", stable, changed)
	}
}
