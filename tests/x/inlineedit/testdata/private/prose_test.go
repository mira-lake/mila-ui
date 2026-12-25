package inlineedit

import (
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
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
		v := documentView{
			readText: func() string { return source },
			state:    &state,
			tokens:   theme.TokensOf(),
		}
		p = v.prose(theme.Style(func(tok *theme.Tokens) st.Attr {
			return readingStyleAttr(v.FontSize, v.LineHeight, tok)
		}))
	}, 640, 480)
	defer tt.Close()
	if len(p.markers) < count {
		t.Fatalf("expected a large active diff, got %d markers", len(p.markers))
	}
	first := p.markers[0]
	p.layer.Relayout()
	tt.Frame()
	if len(p.markers) == 0 || p.markers[0] != first {
		t.Error("active diff reallocated its marker boxes")
	}
	state.Discard()
	tt.Frame()
	if p.markers != nil || !p.layer.Valid() {
		t.Errorf("discarded diff retained %d markers, layer valid=%v", len(p.markers), p.layer.Valid())
	}
	if len(tt.Untracked())+len(tt.StaticEffects())+len(tt.OwnedWrites())+len(tt.StoreWrites()) != 0 {
		t.Fatalf("reactivity issues: %v %v %v %v", tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites(), tt.StoreWrites())
	}
}
