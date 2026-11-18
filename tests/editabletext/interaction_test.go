package editabletext_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/editabletext"
)

func TestCompositionDoesNotConfirmDraft(t *testing.T) {
	for _, tc := range []struct {
		name      string
		multiline bool
		mods      ui.Modifiers
	}{
		{name: "single-line"},
		{name: "multiline-plain", multiline: true},
		{name: "multiline-control", multiline: true, mods: ui.Ctrl},
		{name: "multiline-command", multiline: true, mods: ui.Super},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, tt := setup()
			f.multiline = tc.multiline
			tt.Frame()
			click(t, tt, "First")
			tt.Type("Prefix ")
			tt.Compose("zhong", 5)
			tt.Key(tc.mods, ui.KeyEnter)
			if !f.state[0].Editing() || len(f.changes) != 0 || f.state[0].Error() != "" || f.state[0].Draft() != "Prefix " {
				t.Fatalf("composition Enter changed the field: editing=%v draft=%q error=%q changes=%+v", f.state[0].Editing(), f.state[0].Draft(), f.state[0].Error(), f.changes)
			}
			tt.Type("中")
			mods := ui.Modifiers(0)
			if tc.multiline {
				mods = ui.Ctrl
			}
			tt.Key(mods, ui.KeyEnter)
			if len(f.changes) != 1 || f.changes[0].Value != "Prefix 中" {
				t.Fatalf("after IME commit: %+v", f.changes)
			}
		})
	}
}

func TestPendingConfirmPressCannotActivateReplacement(t *testing.T) {
	f, tt := setup()
	click(t, tt, "First")
	tt.Type("Draft for old object")
	action, ok := tt.Access("Confirm text: First")
	if !ok {
		t.Fatal("missing confirm button")
	}
	x, y := action.Bounds.X+action.Bounds.W/2, action.Bounds.Y+action.Bounds.H/2
	tt.Press(x, y)
	f.source[0] = editabletext.Source{ID: "thread-3/title", Revision: 1, Value: "New object"}
	tt.Frame()
	tt.Release(x, y)
	if f.state[0].Editing() || f.state[0].Draft() != "New object" || len(f.changes) != 0 {
		t.Fatalf("press from old object acted on replacement: editing=%v draft=%q changes=%+v", f.state[0].Editing(), f.state[0].Draft(), f.changes)
	}
}
