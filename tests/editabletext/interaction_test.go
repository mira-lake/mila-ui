package editabletext_test

import (
	"math"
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

func TestDraftRetiresWhenFieldBecomesUnavailable(t *testing.T) {
	for _, reason := range []string{"window hidden", "route hidden", "ancestor disabled", "ancestor disabled after children", "unmounted", "state replaced"} {
		t.Run(reason, func(t *testing.T) {
			var original, replacement editabletext.State
			state := &original
			source := editabletext.Source{ID: "project/name", Value: "Original"}
			var hidden, disabled, disabledAfter, removed bool
			var confirms int
			tt := ui.NewTester(func(c *ui.Context) {
				parent := ui.Column(c).Hidden(hidden).Disabled(disabled)
				parent.Children(func() {
					if !removed {
						editabletext.Text(c.Key("name"), state, source, editabletext.Options{
							Label: "Name", OnConfirm: func(editabletext.Change) error { confirms++; return nil },
						})
					}
				})
				if disabledAfter {
					parent.Disabled(true)
				}
			}, 360, 320)
			click(t, tt, "Name")
			tt.Type("Unconfirmed")
			tt.Compose("partial", 7)
			switch reason {
			case "window hidden":
				tt.SetWindowHidden(true)
			case "route hidden":
				hidden = true
			case "ancestor disabled":
				disabled = true
			case "ancestor disabled after children":
				disabledAfter = true
			case "unmounted":
				removed = true
			case "state replaced":
				state = &replacement
			}
			for range 3 {
				tt.Frame()
			}
			if original.Editing() || original.Draft() != source.Value || confirms != 0 {
				t.Errorf("draft survived %s: editing=%v draft=%q confirmations=%d", reason, original.Editing(), original.Draft(), confirms)
			}
			hidden, disabled, disabledAfter, removed = false, false, false, false
			tt.SetWindowHidden(false)
			tt.Frame()
			click(t, tt, "Name")
			tt.Type("Fresh")
			tt.Key(0, ui.KeyEnter)
			if confirms != 1 || state.Editing() {
				t.Errorf("reopened field did not confirm once: confirmations=%d editing=%v", confirms, state.Editing())
			}
		})
	}
}

func TestPendingConfirmPressCannotCrossStateSwap(t *testing.T) {
	var first, second editabletext.State
	state := &first
	source := editabletext.Source{ID: "project/title", Value: "Project"}
	confirms := 0
	tt := ui.NewTester(func(c *ui.Context) {
		editabletext.Text(c, state, source, editabletext.Options{Label: "Title",
			OnConfirm: func(editabletext.Change) error { confirms++; return nil },
		})
	}, 360, 200)
	tt.SetLocale("en")
	state = &second
	tt.Frame()
	state = &first
	tt.Frame()
	first.ReplaceDraft(source.ID, "First draft")
	tt.Frame()
	action, ok := tt.Find("Confirm text: Title")
	if !ok {
		t.Fatal("missing confirm button")
	}
	x, y := action.X+action.W/2, action.Y+action.H/2
	tt.Press(x, y)
	second.ReplaceDraft(source.ID, "Second draft")
	state = &second
	tt.Frame()
	tt.Release(x, y)
	if confirms != 0 {
		t.Fatalf("first field's press confirmed the second field: %d", confirms)
	}
	click(t, tt, "Confirm text: Title")
	if confirms != 1 || second.Editing() || first.Editing() {
		t.Fatalf("fresh confirmation did not belong to the second field: confirmations=%d first=%v second=%v", confirms, first.Editing(), second.Editing())
	}
}

func TestEditableTextInvalidFontSizeUsesDefaultGeometry(t *testing.T) {
	var state editabletext.State
	size := float32(0)
	tt := ui.NewTester(func(c *ui.Context) {
		editabletext.Text(c, &state, editabletext.Source{ID: "name", Value: "Project"}, editabletext.Options{
			Label: "Name", FontSize: size, OnConfirm: func(editabletext.Change) error { return nil },
		})
	}, 360, 220)
	before, ok := tt.Find("Name")
	if !ok {
		t.Fatal("missing default reader")
	}
	for _, size = range []float32{-1, float32(math.NaN()), float32(math.Inf(-1)), float32(math.Inf(1))} {
		tt.Frame()
		after, ok := tt.Find("Name")
		if !ok || before != after {
			t.Errorf("invalid font size %g changed the reader geometry: %v -> %v", size, before, after)
		}
	}
}

func TestDraftReplacementCannotOpenInsideHiddenRoute(t *testing.T) {
	for _, mount := range []string{"visible", "hidden"} {
		t.Run(mount, func(t *testing.T) {
			var state editabletext.State
			source := editabletext.Source{ID: "project/name", Value: "Project"}
			hidden := mount == "hidden"
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Hidden(hidden).Children(func() {
					editabletext.Text(c, &state, source, editabletext.Options{
						Label: "Name", OnConfirm: func(editabletext.Change) error { return nil },
					})
				})
			}, 360, 240)
			hidden = true
			tt.Frame()
			if !state.ReplaceDraft(source.ID, "Unconfirmed") {
				t.Fatal("replacement did not address the current source")
			}
			tt.Frame()
			if state.Editing() || state.Draft() != source.Value {
				t.Errorf("hidden route retained a draft: editing=%v draft=%q", state.Editing(), state.Draft())
			}
			hidden = false
			tt.Frame()
			if tt.Focused("Name") {
				t.Fatal("returning to the route applied the hidden editor's stale focus request")
			}
		})
	}
}
