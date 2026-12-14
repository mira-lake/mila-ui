package filedrag_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/filedrag"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestComposerRevalidatesFilePayloadAtRelease(t *testing.T) {
	var state composer.State
	t.Cleanup(state.Close)
	valid, checks := true, 0
	payload := filedrag.Payload{
		Items: []filedrag.Entry{{ID: "file", Name: "note.txt", Ref: filedrag.SourceRef{Path: "note.txt"}}},
		Valid: func() bool { checks++; return valid },
	}
	ui.TakeTurn(t)
	ready := ui.NewSignal(false)
	tt := ui.NewTesterWith(func() {
		ui.Show(ready.Get, func() {
			ui.Current().SetTheme(theme.Theme(false))
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Justify(s.End)).Children(func() {
				ui.Box().Style(s.Width(90), s.Height(28)).Label("Drag file").Drag(payload)
				composer.Composer(&state, composer.Options{Label: prop.Str("Drop here")})
			})
		})
	}, 680, 480, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	defer func() {
		if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects())+len(tt.StoreWrites()) != 0 {
			t.Errorf("unexpected input diagnostics %v %v %v %v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(), tt.StoreWrites())
		}
	}()
	tt.SetLocale("en")
	ready.Set(true)
	tt.Frame()
	tt.Frame()
	from, ok := tt.Find("Drag file")
	if !ok {
		t.Fatal("missing drag source")
	}
	to, ok := tt.Find("Drop here")
	if !ok {
		t.Fatal("missing drop target")
	}
	start := ui.Point{X: from.X + 24, Y: from.Y + 12}
	end := ui.Point{X: to.X + 32, Y: to.Y + to.H/2}
	tt.Press(start, 0)
	tt.MoveTo(ui.Point{X: start.X + 16, Y: start.Y})
	tt.MoveTo(end)
	if checks == 0 {
		t.Fatal("hover did not validate the file payload")
	}
	valid = false
	before := checks
	tt.Release(end)
	if checks <= before || state.Text != "" || len(state.References()) != 0 {
		t.Fatalf("invalid drop at release: checks %d to %d, draft %q", before, checks, state.Text)
	}
	valid = true
	fx, fy := from.X+min(from.W/2, 60), from.Y+from.H/2
	tx, ty := to.X+to.W/2, to.Y+to.H/2
	tt.Press(ui.Point{X: fx, Y: fy}, 0)
	tt.MoveTo(ui.Point{X: fx + 12, Y: fy})
	tt.MoveTo(ui.Point{X: tx, Y: ty})
	tt.Release(ui.Point{X: tx, Y: ty})
	if state.Text != "@note.txt " || len(state.References()) != 1 {
		t.Fatalf("valid drop rejected: %q", state.Text)
	}
}
