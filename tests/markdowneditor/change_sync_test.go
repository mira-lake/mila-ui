package markdowneditor_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSourceChangeAbsorbsHostReset(t *testing.T) {
	var state markdowneditor.State
	state.SetMode(markdowneditor.ModeSource)
	state.SetMarkdown("abc")
	calls := 0
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{Label: prop.Str("Document"), OnChange: func(md string) {
		calls++
		if calls < 5 {
			state.SourceState().Buffer.Reset(md)
		}
	}}, 940, 500)
	focus(t, tt, "Document")
	tt.Type("X")
	tt.Frame()
	if calls != 1 || state.Markdown() != "Xabc" {
		t.Fatalf("changes %d, text %q", calls, state.Markdown())
	}
}

func TestRichChangeFollowsShortcut(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("abc")
	calls := 0
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{Label: prop.Str("Document"), OnChange: func(md string) {
		calls++
		if calls == 2 {
			d := state.Document()
			d.SetSelection(0, d.Text().Len())
			d.InsertText("NEW")
		}
	}}, 940, 500)
	focus(t, tt, "Document")
	tt.Type("#")
	tt.Frame()
	tt.Type(" ")
	tt.Frame()
	if got := state.Document().Text().PlainText(); got != "NEW" {
		t.Fatalf("changes %d, text %q", calls, got)
	}
}

func TestSourceObservesReplacementAfterRetries(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("abc")
	old := state.Document()
	state.SetMode(markdowneditor.ModeSource)
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{Label: prop.Str("Document"), Leading: func() {
		ui.Watch(old.Version, func(_, _ uint64) { state.SourceState().Insert("y") })
	}}, 940, 500)
	src := state.SourceState()
	src.Insert("X")
	current := state.Document()
	if current == old {
		t.Fatal("expected document replacement")
	}
	tt.Frame()
	state.Document().InsertText("Z")
	tt.Frame()
	src.Insert("K")
	if got := state.Markdown(); !strings.Contains(got, "Z") || !strings.Contains(got, "K") {
		t.Fatalf("lost host edit: %q", got)
	}
}

func TestSourceHostResetRefreshesBindings(t *testing.T) {
	var state markdowneditor.State
	state.SetMode(markdowneditor.ModeSource)
	var observed string
	var words, calls int
	var dirty bool
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{Label: prop.Str("Document"), Leading: func() {
		ui.Effect(func() { observed = state.Markdown(); words = state.WordCount(); dirty = state.Dirty() })
	}, OnChange: func(md string) {
		if state.Composing() {
			return
		}
		calls++
		ui.Flush()
		state.SourceState().Buffer.Reset("")
	}}, 940, 500)
	focus(t, tt, "Document")
	tt.Compose("pin", 3)
	tt.TextInputState().Client.UnmarkText()
	tt.Frame()
	if calls != 1 || observed != "" || words != 0 || dirty || state.Markdown() != "" {
		t.Fatalf("calls %d observed %q words %d dirty %v text %q", calls, observed, words, dirty, state.Markdown())
	}
}
