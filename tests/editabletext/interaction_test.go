package editabletext_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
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
			f, h := setup(t)
			f.multiline.Set(tc.multiline)
			h.Frame()
			h.MustClick("First")
			h.Type("Prefix ")
			h.Compose("zhong", 5)
			h.Key(tc.mods, ui.KeyEnter)
			if !f.state[0].Editing() || len(f.changes) != 0 || f.state[0].Error() != "" || f.state[0].Draft() != "Prefix " {
				t.Fatalf("composition Enter changed the field: editing=%v draft=%q error=%q changes=%+v", f.state[0].Editing(), f.state[0].Draft(), f.state[0].Error(), f.changes)
			}
			h.Type("中")
			mods := ui.Modifiers(0)
			if tc.multiline {
				mods = ui.Ctrl
			}
			h.Key(mods, ui.KeyEnter)
			if len(f.changes) != 1 || f.changes[0].Value != "Prefix 中" {
				t.Fatalf("after IME commit: %+v", f.changes)
			}
		})
	}
}

func TestPendingConfirmPressCannotActivateReplacement(t *testing.T) {
	f, h := setup(t)
	h.MustClick("First")
	h.Type("Draft for old object")
	action := h.MustAccessNamed("Confirm text: First")
	p := ui.Point{X: action.Bounds.X + action.Bounds.W/2, Y: action.Bounds.Y + action.Bounds.H/2}
	h.Press(p, 0)
	f.source[0].Set(editabletext.Source{ID: "thread-3/title", Revision: 1, Value: "New object"})
	h.Frame()
	h.Release(p)
	if f.state[0].Editing() || f.state[0].Draft() != "New object" || len(f.changes) != 0 {
		t.Fatalf("press from old object acted on replacement: editing=%v draft=%q changes=%+v", f.state[0].Editing(), f.state[0].Draft(), f.changes)
	}
}

func TestDraftRetiresWhenFieldBecomesUnavailable(t *testing.T) {
	for _, reason := range []string{"window hidden", "route hidden", "ancestor disabled", "ancestor disabled after children", "unmounted", "state replaced"} {
		t.Run(reason, func(t *testing.T) {
			var original, replacement editabletext.State
			stateSig := ui.NewSignal(&original)
			source := editabletext.Source{ID: "project/name", Value: "Original"}
			hiddenSig := ui.NewSignal(false)
			disabledSig := ui.NewSignal(false)
			disabledAfterSig := ui.NewSignal(false)
			removedSig := ui.NewSignal(false)
			var confirms int
			h := testkit.New(t, func() {
				parent := ui.Column().Hidden(hiddenSig).Disabled(func() bool {
					return disabledSig.Get() || disabledAfterSig.Get()
				})
				parent.Children(func() {
					ui.Show(func() bool { return !removedSig.Get() }, func() {
						ui.DynamicOn(stateSig.Get, func(cur *editabletext.State) {
							editabletext.Text(cur, source, editabletext.Options{
								Label:     prop.Str("Name"),
								OnConfirm: func(editabletext.Change) error { confirms++; return nil },
							})
						})
					})
				})
			}, testkit.WithSize(360, 320))
			h.MustClick("Name")
			h.Type("Unconfirmed")
			h.Compose("partial", 7)
			switch reason {
			case "window hidden":
				h.SetWindowHidden(true)
			case "route hidden":
				hiddenSig.Set(true)
			case "ancestor disabled":
				disabledSig.Set(true)
			case "ancestor disabled after children":
				disabledAfterSig.Set(true)
			case "unmounted":
				removedSig.Set(true)
			case "state replaced":
				stateSig.Set(&replacement)
			}
			h.SettleFrames(3)
			if original.Editing() || original.Draft() != source.Value || confirms != 0 {
				t.Errorf("draft survived %s: editing=%v draft=%q confirmations=%d", reason, original.Editing(), original.Draft(), confirms)
			}
			hiddenSig.Set(false)
			disabledSig.Set(false)
			disabledAfterSig.Set(false)
			removedSig.Set(false)
			h.SetWindowHidden(false)
			h.SettleFrames(2)
			h.MustClick("Name")
			h.Type("Fresh")
			h.Key(0, ui.KeyEnter)
			if confirms != 1 || stateSig.Peek().Editing() {
				t.Errorf("reopened field did not confirm once: confirmations=%d editing=%v", confirms, stateSig.Peek().Editing())
			}
		})
	}
}

func TestPendingConfirmPressCannotCrossStateSwap(t *testing.T) {
	var first, second editabletext.State
	stateSig := ui.NewSignal(&first)
	source := editabletext.Source{ID: "project/title", Value: "Project"}
	confirms := 0
	h := testkit.New(t, func() {
		ui.DynamicOn(stateSig.Get, func(cur *editabletext.State) {
			editabletext.Text(cur, source, editabletext.Options{
				Label:     prop.Str("Title"),
				OnConfirm: func(editabletext.Change) error { confirms++; return nil },
			})
		})
	}, testkit.WithSize(360, 200))
	h.SetLocale("en")
	stateSig.Set(&second)
	h.Frame()
	stateSig.Set(&first)
	h.Frame()
	first.ReplaceDraft(source.ID, "First draft")
	h.Frame()
	action := h.MustFind("Confirm text: Title")
	p := ui.Point{X: action.X + action.W/2, Y: action.Y + action.H/2}
	h.Press(p, 0)
	second.ReplaceDraft(source.ID, "Second draft")
	stateSig.Set(&second)
	h.Frame()
	h.Release(p)
	if confirms != 0 {
		t.Fatalf("first field's press confirmed the second field: %d", confirms)
	}
	h.MustClick("Confirm text: Title")
	if confirms != 1 || second.Editing() || first.Editing() {
		t.Fatalf("fresh confirmation did not belong to the second field: confirmations=%d first=%v second=%v", confirms, first.Editing(), second.Editing())
	}
}

func TestEditableTextInvalidFontSizeUsesDefaultGeometry(t *testing.T) {
	var state editabletext.State
	sizeSig := ui.NewSignal(float32(0))
	h := testkit.New(t, func() {
		ui.DynamicOn(sizeSig.Get, func(sz float32) {
			editabletext.Text(&state, editabletext.Source{ID: "name", Value: "Project"}, editabletext.Options{
				Label:     prop.Str("Name"),
				FontSize:  sz,
				OnConfirm: func(editabletext.Change) error { return nil },
			})
		})
	}, testkit.WithSize(360, 220))
	before := h.MustFind("Name")
	for _, size := range []float32{-1, float32(math.NaN()), float32(math.Inf(-1)), float32(math.Inf(1))} {
		sizeSig.Set(size)
		h.Frame()
		after := h.MustFind("Name")
		if before != after {
			t.Errorf("invalid font size %g changed the reader geometry: %v -> %v", size, before, after)
		}
	}
}

func TestDraftReplacementCannotOpenInsideHiddenRoute(t *testing.T) {
	for _, mountMode := range []string{"visible", "hidden"} {
		t.Run(mountMode, func(t *testing.T) {
			var state editabletext.State
			source := editabletext.Source{ID: "project/name", Value: "Project"}
			hiddenSig := ui.NewSignal(mountMode == "hidden")
			h := testkit.New(t, func() {
				ui.Column().Hidden(hiddenSig).Children(func() {
					editabletext.Text(&state, source, editabletext.Options{
						Label:     prop.Str("Name"),
						OnConfirm: func(editabletext.Change) error { return nil },
					})
				})
			}, testkit.WithSize(360, 240))
			hiddenSig.Set(true)
			h.Frame()
			if !state.ReplaceDraft(source.ID, "Unconfirmed") {
				t.Fatal("replacement did not address the current source")
			}
			h.Frame()
			if state.Editing() || state.Draft() != source.Value {
				t.Errorf("hidden route retained a draft: editing=%v draft=%q", state.Editing(), state.Draft())
			}
			hiddenSig.Set(false)
			h.Frame()
			if h.Focused("Name") {
				t.Fatal("returning to the route applied the hidden editor's stale focus request")
			}
		})
	}
}
