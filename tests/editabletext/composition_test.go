package editabletext_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/editabletext"
)

func (f *fixture) checkDraft(t *testing.T, h *testkit.Harness, want string) {
	t.Helper()
	if !h.Focused("First") || !f.state[0].Editing() || len(f.changes) != 0 || f.state[0].Draft() != want {
		t.Fatalf("focused=%t editing=%t changes=%+v draft=%q, want focused draft %q",
			h.Focused("First"), f.state[0].Editing(), f.changes, f.state[0].Draft(), want)
	}
}

func (f *fixture) checkConfirmed(t *testing.T, h *testkit.Harness, value string) {
	t.Helper()
	src := f.source[0].Peek()
	want := editabletext.Change{ID: src.ID, Revision: src.Revision, Value: value}
	if f.state[0].Editing() || !h.Focused("First") || len(f.changes) != 1 || f.changes[0] != want {
		t.Fatalf("editing=%t focused=%t changes=%+v, want one confirmation %+v",
			f.state[0].Editing(), h.Focused("First"), f.changes, want)
	}
}

func confirmCenter(t *testing.T, h *testkit.Harness) ui.Point {
	t.Helper()
	b := h.MustFind("Confirm text: First")
	return ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
}

func TestCompositionBatchKeys(t *testing.T) {
	for _, tc := range []struct {
		name      string
		multiline bool
		mods      ui.Modifiers
		key       ui.Key
	}{
		{"single/enter", false, 0, ui.KeyEnter},
		{"single/escape", false, 0, ui.KeyEscape},
		{"multi/newline", true, 0, ui.KeyEnter},
		{"multi/ctrl-enter", true, ui.Ctrl, ui.KeyEnter},
		{"multi/command-enter", true, ui.Super, ui.KeyEnter},
		{"multi/escape", true, 0, ui.KeyEscape},
	} {
		for _, end := range []string{"commit", "clear", "command"} {
			t.Run(tc.name+"/"+end, func(t *testing.T) {
				f, h := setup(t)
				f.multiline.Set(tc.multiline)
				h.Frame()
				h.MustClick("First")
				h.Type("Draft")
				h.Compose("ni", 2)
				h.Key(tc.mods, tc.key)
				f.checkDraft(t, h, "Draft")

				want := "Draft"
				switch end {
				case "commit":
					want += "你"
					h.Type("你")
				case "clear":
					h.Compose("", 0)
				case "command":
					h.Command("selectAll")
				}
				if end == "command" && tc.multiline && tc.mods == 0 {
					// selectAll selected all text; move caret to end before inserting newline.
					h.Key(0, ui.KeyRight)
				}
				h.Key(tc.mods, tc.key)
				switch {
				case tc.key == ui.KeyEscape:
					if f.state[0].Editing() || len(f.changes) != 0 || f.state[0].Draft() != f.source[0].Peek().Value || !h.Focused("First") {
						t.Fatal("Escape after composition did not discard the draft and return focus")
					}
				case tc.multiline && tc.mods == 0:
					f.checkDraft(t, h, want+"\n")
				default:
					f.checkConfirmed(t, h, want)
				}
			})
		}
	}
}

func TestDeliveredCandidateKey(t *testing.T) {
	for _, mode := range []struct {
		name      string
		multiline bool
		mods      ui.Modifiers
	}{
		{"single", false, 0},
		{"multi", true, ui.Ctrl},
	} {
		for _, tc := range []struct {
			name string
			key  ui.Key
			mods ui.Modifiers
		}{
			{"enter", ui.KeyEnter, mode.mods},
			{"escape", ui.KeyEscape, 0},
		} {
			t.Run(mode.name+"/"+tc.name, func(t *testing.T) {
				f, h := setup(t)
				f.multiline.Set(mode.multiline)
				h.Frame()
				h.MustClick("First")
				h.Type("Draft")
				delivered := false
				f.root.ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputKeyDown && ev.Key == tc.key && !delivered {
						delivered = true
						h.Compose("ni", 2)
					}
				})
				h.Key(tc.mods, tc.key)
				if !delivered {
					t.Fatal("candidate key did not reach the control")
				}
				f.checkDraft(t, h, "Draft")
			})
		}
	}
}

func TestConfirmButtonComposition(t *testing.T) {
	for _, mode := range []string{"single", "multi"} {
		t.Run(mode, func(t *testing.T) {
			f, h := setup(t)
			f.multiline.Set(mode == "multi")
			h.Frame()
			h.MustClick("First")
			h.Type("Draft")
			h.Compose("ni", 2)
			h.MustClick("Confirm text: First")
			f.checkDraft(t, h, "Draft")
			h.Type("你")
			h.MustClick("Confirm text: First")
			f.checkConfirmed(t, h, "Draft你")
		})
	}
}

func TestConfirmPressAcrossComposition(t *testing.T) {
	for _, start := range []string{"before-press", "before-release"} {
		t.Run(start, func(t *testing.T) {
			f, h := setup(t)
			h.MustClick("First")
			h.Type("Draft")
			b := h.MustFind("Confirm text: First")
			p := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
			if start == "before-press" {
				h.Compose("ni", 2)
			}
			h.Press(p, 0)
			f.checkDraft(t, h, "Draft")
			if start == "before-press" {
				h.MoveTo(ui.Point{X: b.X - 8, Y: p.Y})
				h.MoveTo(p)
				h.Type("你")
				h.Release(p)
			} else {
				h.Compose("ni", 2)
				h.Release(p)
				h.Type("你")
			}
			f.checkDraft(t, h, "Draft你")
			h.MustClick("Confirm text: First")
			f.checkConfirmed(t, h, "Draft你")
		})
	}
}

func TestConfirmBeforeNextComposition(t *testing.T) {
	f, h := setup(t)
	h.MustClick("First")
	h.Type("Draft")
	p := confirmCenter(t, h)
	h.Press(p, 0)
	h.Release(p)
	h.Compose("ni", 2)
	f.checkConfirmed(t, h, "Draft")
}

func TestNativeCommandDoesNotClearMarkedPress(t *testing.T) {
	f, h := setup(t)
	h.MustClick("First")
	h.Type("Draft")
	h.Compose("你", 1)
	p := confirmCenter(t, h)
	h.Press(p, 0)
	h.Release(p)
	h.Command("selectAll")
	f.checkDraft(t, h, "Draft")
	h.MustClick("Confirm text: First")
	f.checkConfirmed(t, h, "Draft")
}

func TestConfirmAfterNativeCommand(t *testing.T) {
	f, h := setup(t)
	h.MustClick("First")
	h.Type("Draft")
	h.Compose("你", 1)
	h.Command("selectAll")
	h.MustClick("Confirm text: First")
	f.checkConfirmed(t, h, "Draft")
}

func TestQueuedConfirmCannotCrossSource(t *testing.T) {
	f, h := setup(t)
	h.MustClick("First")
	h.Type("Old draft")
	h.Compose("ni", 2)
	p := confirmCenter(t, h)
	h.Press(p, 0)
	cur := f.source[0].Peek()
	cur.ID = "other"
	f.source[0].Set(cur)
	h.Frame()
	h.Release(p)
	if f.state[0].Editing() || f.state[0].Draft() != f.source[0].Peek().Value || len(f.changes) != 0 {
		t.Fatal("replacement inherited a pending confirmation")
	}
	h.MustClick("First")
	h.Type("New draft")
	h.MustClick("Confirm text: First")
	f.checkConfirmed(t, h, "New draft")
}

func TestCanceledConfirmPressLeavesKeyboardAction(t *testing.T) {
	f, h := setup(t)
	h.MustClick("First")
	h.Type("Draft")
	h.Compose("ni", 2)
	p := confirmCenter(t, h)
	h.Press(p, 0)
	h.CancelPress()
	h.Type("你")
	f.checkDraft(t, h, "Draft你")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Confirm text: First") {
		t.Fatal("Tab did not focus confirm")
	}
	h.Key(0, ui.KeyEnter)
	f.checkConfirmed(t, h, "Draft你")
}

func TestModifiedEscapeLeavesDraft(t *testing.T) {
	f, h := setup(t)
	h.MustClick("First")
	h.Type("Draft")
	for _, mods := range []ui.Modifiers{ui.Shift, ui.Ctrl} {
		h.Key(mods, ui.KeyEscape)
		f.checkDraft(t, h, "Draft")
	}
	h.Key(0, ui.KeyEscape)
	if f.state[0].Editing() || f.state[0].Draft() != f.source[0].Peek().Value || len(f.changes) != 0 {
		t.Fatal("plain Escape did not cancel")
	}
}
