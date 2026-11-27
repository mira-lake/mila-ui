package editabletext_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/editabletext"
)

// Clipboard completions let the tester deliver multiple inputs to one built view.
func (f *fixture) inputBatch(t *testing.T, tt *ui.Tester, events ...func()) {
	t.Helper()
	builds := 0
	delivered := 0
	f.afterView = func(c *ui.Context) {
		builds++
		if builds != 1 {
			return
		}
		for _, send := range events {
			c.WriteClipboardThen("", func(err error) {
				if err != nil || builds != 1 {
					t.Fatalf("input batch interrupted: builds=%d error=%v", builds, err)
				}
				delivered++
				send()
			})
		}
	}
	tt.Frame()
	f.afterView = nil
	if delivered != len(events) {
		t.Fatalf("delivered %d of %d input events", delivered, len(events))
	}
}

func (f *fixture) checkDraft(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	if !tt.Focused("First") || !f.state[0].Editing() || len(f.changes) != 0 || f.state[0].Draft() != want {
		t.Fatalf("focused=%t editing=%t changes=%+v draft=%q, want focused draft %q",
			tt.Focused("First"), f.state[0].Editing(), f.changes, f.state[0].Draft(), want)
	}
}

func (f *fixture) checkConfirmed(t *testing.T, tt *ui.Tester, value string) {
	t.Helper()
	want := editabletext.Change{ID: f.source[0].ID, Revision: f.source[0].Revision, Value: value}
	if f.state[0].Editing() || !tt.Focused("First") || len(f.changes) != 1 || f.changes[0] != want {
		t.Fatalf("editing=%t focused=%t changes=%+v, want one confirmation %+v",
			f.state[0].Editing(), tt.Focused("First"), f.changes, want)
	}
}

func confirmBounds(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	b, ok := tt.Find("Confirm text: First")
	if !ok {
		t.Fatal("missing confirm button")
	}
	return b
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
				f, tt := setup()
				f.multiline = tc.multiline
				tt.Frame()
				click(t, tt, "First")
				tt.Type("Draft")
				key := func() { tt.Key(tc.mods, tc.key) }
				f.inputBatch(t, tt, func() { tt.Compose("ni", 2) }, key)
				f.checkDraft(t, tt, "Draft")

				want := "Draft"
				finish := func() { tt.Compose("", 0) }
				switch end {
				case "commit":
					want += "你"
					finish = func() { tt.Type("你") }
				case "command":
					want += "ni"
					finish = func() { tt.Command("copy") }
				}
				f.inputBatch(t, tt, finish, key)
				switch {
				case tc.key == ui.KeyEscape:
					if f.state[0].Editing() || len(f.changes) != 0 || f.state[0].Draft() != f.source[0].Value || !tt.Focused("First") {
						t.Fatal("Escape after composition did not discard the draft and return focus")
					}
				case tc.multiline && tc.mods == 0:
					f.checkDraft(t, tt, want+"\n")
				default:
					f.checkConfirmed(t, tt, want)
				}
			})
		}
	}
}

func TestDeliveredCandidateKey(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
	}{
		{"enter", ui.KeyEnter},
		{"escape", ui.KeyEscape},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, tt := setup()
			click(t, tt, "First")
			tt.Type("Draft")
			sent, delivered := false, false
			f.afterView = func(c *ui.Context) {
				// Start composition after the platform filter delivers the
				// key, before the editor handles it. Painting keeps both
				// events on the committed view.
				c.Root().ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputKeyDown && ev.Key == tc.key {
						delivered = true
						tt.Compose("ni", 2)
					}
				}).DrawOver(func(*ui.Painter, ui.Rect) {
					if !sent {
						sent = true
						tt.Key(0, tc.key)
					}
				})
			}
			tt.Frame()
			f.afterView = nil
			if !delivered {
				t.Fatal("candidate key did not reach the control")
			}
			f.checkDraft(t, tt, "Draft")
		})
	}
}

func TestConfirmButtonComposition(t *testing.T) {
	for _, mode := range []string{"single", "multi"} {
		t.Run(mode, func(t *testing.T) {
			f, tt := setup()
			f.multiline = mode == "multi"
			tt.Frame()
			click(t, tt, "First")
			tt.Type("Draft")
			confirm := func() { click(t, tt, "Confirm text: First") }
			f.inputBatch(t, tt, func() { tt.Compose("ni", 2) }, confirm)
			f.checkDraft(t, tt, "Draft")
			f.inputBatch(t, tt, func() { tt.Type("你") }, confirm)
			f.checkConfirmed(t, tt, "Draft你")
		})
	}
}

func TestConfirmPressAcrossComposition(t *testing.T) {
	for _, start := range []string{"before-press", "before-release"} {
		t.Run(start, func(t *testing.T) {
			f, tt := setup()
			click(t, tt, "First")
			tt.Type("Draft")
			b := confirmBounds(t, tt)
			x, y := b.X+b.W/2, b.Y+b.H/2
			if start == "before-press" {
				tt.Compose("ni", 2)
			}
			tt.Press(x, y)
			f.checkDraft(t, tt, "Draft")
			commit := func() { tt.Type("你") }
			release := func() { tt.Release(x, y) }
			if start == "before-press" {
				tt.Move(b.X-8, y)
				tt.Move(x, y)
				f.inputBatch(t, tt, commit, release)
			} else {
				f.inputBatch(t, tt, func() { tt.Compose("ni", 2) }, release, commit)
			}
			f.checkDraft(t, tt, "Draft你")
			click(t, tt, "Confirm text: First")
			f.checkConfirmed(t, tt, "Draft你")
		})
	}
}

func TestConfirmBeforeNextComposition(t *testing.T) {
	f, tt := setup()
	click(t, tt, "First")
	tt.Type("Draft")
	b := confirmBounds(t, tt)
	x, y := b.X+b.W/2, b.Y+b.H/2
	f.inputBatch(t, tt, func() { tt.Press(x, y) }, func() { tt.Release(x, y) }, func() { tt.Compose("ni", 2) })
	f.checkConfirmed(t, tt, "Draft")
}

func TestNativeCommitDoesNotClearMarkedPress(t *testing.T) {
	f, tt := setup()
	click(t, tt, "First")
	tt.Type("Draft")
	tt.Compose("你", 1)
	b := confirmBounds(t, tt)
	x, y := b.X+b.W/2, b.Y+b.H/2
	// The native edit command commits the mark without a text or compose
	// event. The rebuild delivering the click sees a clear editor.
	f.inputBatch(t, tt, func() { tt.Press(x, y) }, func() { tt.Release(x, y) }, func() { tt.Command("selectAll") })
	f.checkDraft(t, tt, "Draft你")
	click(t, tt, "Confirm text: First")
	f.checkConfirmed(t, tt, "Draft你")
}

func TestConfirmAfterNativeCommand(t *testing.T) {
	f, tt := setup()
	click(t, tt, "First")
	tt.Type("Draft")
	tt.Compose("你", 1)
	f.inputBatch(t, tt, func() { tt.Command("selectAll") }, func() { click(t, tt, "Confirm text: First") })
	f.checkConfirmed(t, tt, "Draft你")
}

func TestQueuedConfirmCannotCrossSource(t *testing.T) {
	f, tt := setup()
	click(t, tt, "First")
	tt.Type("Old draft")
	tt.Compose("ni", 2)
	b := confirmBounds(t, tt)
	x, y := b.X+b.W/2, b.Y+b.H/2
	f.inputBatch(t, tt, func() { tt.Press(x, y) }, func() { tt.Release(x, y) }, func() { f.source[0].ID = "other" })
	if f.state[0].Editing() || f.state[0].Draft() != f.source[0].Value || len(f.changes) != 0 {
		t.Fatal("replacement inherited a pending confirmation")
	}
	click(t, tt, "First")
	tt.Type("New draft")
	click(t, tt, "Confirm text: First")
	f.checkConfirmed(t, tt, "New draft")
}

func TestCanceledConfirmPressLeavesKeyboardAction(t *testing.T) {
	f, tt := setup()
	click(t, tt, "First")
	tt.Type("Draft")
	tt.Compose("ni", 2)
	b := confirmBounds(t, tt)
	tt.Press(b.X+b.W/2, b.Y+b.H/2)
	tt.CancelPress()
	tt.Type("你")
	f.checkDraft(t, tt, "Draft你")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Confirm text: First") {
		t.Fatal("Tab did not focus confirm")
	}
	tt.Key(0, ui.KeyEnter)
	f.checkConfirmed(t, tt, "Draft你")
}

func TestModifiedEscapeLeavesDraft(t *testing.T) {
	f, tt := setup()
	click(t, tt, "First")
	tt.Type("Draft")
	for _, mods := range []ui.Modifiers{ui.Shift, ui.Ctrl} {
		tt.Key(mods, ui.KeyEscape)
		f.checkDraft(t, tt, "Draft")
	}
	tt.Key(0, ui.KeyEscape)
	if f.state[0].Editing() || f.state[0].Draft() != f.source[0].Value || len(f.changes) != 0 {
		t.Fatal("plain Escape did not cancel")
	}
}
