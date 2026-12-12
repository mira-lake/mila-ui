package inlineedit

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestProseReleasesMarkerBoxesOnDiscard(t *testing.T) {
	ui.TakeTurn(t)
	const count = 96
	source := strings.Repeat("old word ", count)
	var state State
	if err := state.Select(source, Selection{End: len(source)}); err != nil {
		t.Fatal(err)
	}
	state.SetInstruction("Replace")
	req, err := state.Begin()
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := textdiff.Compare(source, strings.Repeat("new word ", count), textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.Resolve(req, cmp); err != nil {
		t.Fatal(err)
	}
	var p *rangeLayout
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		v := documentView{Options: Options{Text: source}, state: &state}
		p = v.prose(theme.Style(v.readingStyle))
	}, 640, 480)
	defer tt.Close()
	if len(p.boxes) < count || len(p.boxes) != len(p.markers) {
		t.Fatalf("expected a large active diff, got %d boxes", len(p.boxes))
	}
	first := &p.boxes[0]
	p.layer.Relayout()
	tt.Frame()
	if &p.boxes[0] != first {
		t.Error("active diff reallocated its marker boxes")
	}
	state.Discard()
	tt.Frame()
	if p.boxes != nil || p.markers != nil || !p.layer.Valid() {
		t.Errorf("discarded diff retained %d box slots and %d markers, layer valid=%v", cap(p.boxes), len(p.markers), p.layer.Valid())
	}
	if len(tt.Untracked())+len(tt.StaticEffects())+len(tt.OwnedWrites())+len(tt.StoreWrites()) != 0 {
		t.Fatalf("reactivity issues: %v %v %v %v", tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites(), tt.StoreWrites())
	}
}
