package editabletext_test

import (
	"errors"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestKeyRepeatDoesNotReconfirmReopenOrOverwriteMultiline(t *testing.T) {
	t.Run("single-line-confirm-success", func(t *testing.T) {
		f, h := setup(t)
		h.MustClick("First")
		h.Type("Updated")
		h.KeyPress(0, ui.KeyEnter)
		for range 3 {
			h.KeyRepeat(0, ui.KeyEnter)
		}
		h.KeyRelease(0, ui.KeyEnter)
		if f.state[0].Editing() {
			t.Fatal("repeated Enter reopened editing after confirmation")
		}
		if len(f.changes) != 1 || f.changes[0].Value != "Updated" {
			t.Fatalf("changes = %+v, want one confirmation", f.changes)
		}
		if !h.Focused("First") {
			t.Fatal("confirmation did not keep focus on reader")
		}
		// Fresh press after release must still open editing.
		h.Key(0, ui.KeyEnter)
		if !f.state[0].Editing() {
			t.Fatal("fresh Enter after release did not open editing")
		}
	})

	t.Run("single-line-confirm-rejected", func(t *testing.T) {
		var st editabletext.State
		src := ui.NewSignal(editabletext.Source{ID: "item/1", Revision: 1, Value: "Alpha"})
		confirmCalls := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280)).Children(func() {
				editabletext.Text(&st, src.Get, editabletext.Options{
					Label: prop.Str("First"),
					OnConfirm: func(editabletext.Change) error {
						confirmCalls++
						return errors.New("rejected")
					},
				})
			})
		}, testkit.WithSize(340, 200))
		h.SetLocale("en")

		h.MustClick("First")
		h.Type("Beta")
		h.KeyPress(0, ui.KeyEnter)
		for range 3 {
			h.KeyRepeat(0, ui.KeyEnter)
		}
		h.KeyRelease(0, ui.KeyEnter)
		if confirmCalls != 1 {
			t.Fatalf("OnConfirm called %d times on held Enter, want 1", confirmCalls)
		}
		if !st.Editing() || st.Error() != "rejected" {
			t.Fatalf("state after rejected Enter: editing=%v err=%q", st.Editing(), st.Error())
		}
		// Fresh press after release retries confirmation once.
		h.Key(0, ui.KeyEnter)
		if confirmCalls != 2 {
			t.Fatalf("fresh Enter after release: OnConfirm called %d times, want 2", confirmCalls)
		}
	})

	t.Run("confirm-button-enter-repeat-rejected", func(t *testing.T) {
		var st editabletext.State
		src := ui.NewSignal(editabletext.Source{ID: "item/1", Revision: 1, Value: "Alpha"})
		confirmCalls := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280)).Children(func() {
				editabletext.Text(&st, src.Get, editabletext.Options{
					Label: prop.Str("First"),
					OnConfirm: func(editabletext.Change) error {
						confirmCalls++
						return errors.New("rejected")
					},
				})
			})
		}, testkit.WithSize(340, 200))
		h.SetLocale("en")

		h.MustClick("First")
		h.Type("Beta")
		h.Key(0, ui.KeyTab)
		if !h.Focused("Confirm text: First") {
			t.Fatal("Tab did not focus confirm button")
		}
		h.KeyPress(0, ui.KeyEnter)
		for range 3 {
			h.KeyRepeat(0, ui.KeyEnter)
		}
		h.KeyRelease(0, ui.KeyEnter)
		if confirmCalls != 1 {
			t.Fatalf("confirm button OnConfirm called %d times on held Enter, want 1", confirmCalls)
		}
	})

	for _, mod := range []struct {
		name string
		mods ui.Modifiers
	}{
		{"ctrl", ui.Ctrl},
		{"super", ui.Super},
	} {
		t.Run("multiline-"+mod.name+"-enter-repeat-rejected", func(t *testing.T) {
			var st editabletext.State
			src := ui.NewSignal(editabletext.Source{ID: "item/1", Revision: 1, Value: "Alpha"})
			confirmCalls := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(280)).Children(func() {
					editabletext.Text(&st, src.Get, editabletext.Options{
						Label:     prop.Str("First"),
						Multiline: true,
						OnConfirm: func(editabletext.Change) error {
							confirmCalls++
							return errors.New("rejected")
						},
					})
				})
			}, testkit.WithSize(340, 240))
			h.SetLocale("en")

			h.MustClick("First")
			h.Type("Beta")
			h.KeyPress(mod.mods, ui.KeyEnter)
			for range 3 {
				h.KeyRepeat(mod.mods, ui.KeyEnter)
			}
			h.KeyRelease(mod.mods, ui.KeyEnter)
			if confirmCalls != 1 {
				t.Fatalf("multiline %s+Enter OnConfirm called %d times, want 1", mod.name, confirmCalls)
			}
		})
	}

	t.Run("multiline-activate-enter-repeat-keeps-original-and-editing-hold-inserts-newlines", func(t *testing.T) {
		f, h := setup(t)
		f.multiline.Set(true)
		h.Frame()
		h.MustFocus("First")
		h.KeyPress(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		if !f.state[0].Editing() {
			t.Fatal("Enter did not activate multiline editing")
		}
		if got := f.state[0].Draft(); got != "First title" {
			t.Fatalf("held activation Enter overwrote draft: got %q, want %q", got, "First title")
		}
		// While already editing, a fresh held Enter must still insert repeated newlines.
		h.Key(0, ui.KeyRight)
		h.KeyPress(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		if got := f.state[0].Draft(); got != "First title\n\n" {
			t.Fatalf("held newline Enter inside editor: got %q, want %q", got, "First title\\n\\n")
		}
	})
}

func TestSameIDRevisionUpdateDoesNotStealExternalFocus(t *testing.T) {
	outsideCenter := func(t *testing.T, h *testkit.Harness) ui.Point {
		t.Helper()
		b := h.MustAccessNamed("Outside").Bounds
		return ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	}

	for _, tc := range []struct {
		name        string
		changeValue bool
		leave       func(t *testing.T, h *testkit.Harness, p ui.Point)
	}{
		{
			name:        "click-outside-value-changed",
			changeValue: true,
			leave: func(_ *testing.T, h *testkit.Harness, p ui.Point) {
				h.ClickAt(p)
				h.Frame()
				h.Frame()
			},
		},
		{
			name:        "click-outside-same-value",
			changeValue: false,
			leave: func(_ *testing.T, h *testkit.Harness, p ui.Point) {
				h.ClickAt(p)
				h.Frame()
				h.Frame()
			},
		},
		{
			name:        "press-frame-release-outside",
			changeValue: true,
			leave: func(_ *testing.T, h *testkit.Harness, p ui.Point) {
				h.Press(p, 0)
				h.Frame()
				h.Release(p)
				h.Frame()
			},
		},
		{
			name:        "focus-outside",
			changeValue: true,
			leave: func(_ *testing.T, h *testkit.Harness, _ ui.Point) {
				h.MustFocus("Outside")
				h.Frame()
				h.Frame()
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, h := setup(t)
			p := outsideCenter(t, h)
			h.MustClick("First")
			h.Type("Draft")
			cur := f.source[0].Peek()
			cur.Revision++
			wantVal := cur.Value
			if tc.changeValue {
				wantVal = "Updated remotely"
				cur.Value = wantVal
			}
			f.source[0].Set(cur)
			tc.leave(t, h, p)
			if f.state[0].Editing() {
				t.Fatalf("editor stayed open after leaving to Outside")
			}
			if !h.Focused("Outside") {
				t.Fatalf("editor stole focus from Outside")
			}
			if f.state[0].Draft() != wantVal {
				t.Fatalf("draft = %q, want %q", f.state[0].Draft(), wantVal)
			}
		})
	}

	t.Run("focus-kept-on-same-id-revision-update", func(t *testing.T) {
		f, h := setup(t)
		h.MustClick("First")
		h.Type("Draft")
		cur := f.source[0].Peek()
		cur.Revision++
		cur.Value = "Remote edit"
		f.source[0].Set(cur)
		h.Frame()
		if !f.state[0].Editing() || !h.Focused("First") || f.state[0].Draft() != "Remote edit" {
			t.Fatalf("same-ID update while focused: editing=%v focused=%v draft=%q",
				f.state[0].Editing(), h.Focused("First"), f.state[0].Draft())
		}
	})

	t.Run("replace-draft-from-external-button-focuses-editor", func(t *testing.T) {
		var st editabletext.State
		src := ui.NewSignal(editabletext.Source{ID: "doc/title", Revision: 1, Value: "Initial"})
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Gap(8)).Children(func() {
				editabletext.Text(&st, src.Get, editabletext.Options{
					Label:     prop.Str("Title"),
					OnConfirm: func(editabletext.Change) error { return nil },
				})
				ui.Button("Replace").OnClick(func() {
					st.ReplaceDraft(src.Peek().ID, "Generated")
				})
			})
		}, testkit.WithSize(340, 200))
		h.MustClick("Replace")
		if !st.Editing() || !h.Focused("Title") || st.Draft() != "Generated" {
			t.Fatalf("external ReplaceDraft: editing=%v focused=%v draft=%q", st.Editing(), h.Focused("Title"), st.Draft())
		}
	})
}

func TestReadModeDragSelectionPreservesSelectionAndPlainClickEdits(t *testing.T) {
	for _, tc := range []struct {
		name      string
		multiline bool
		splitDrag bool
	}{
		{"single-drag", false, false},
		{"single-split-drag", false, true},
		{"multi-drag", true, false},
		{"multi-split-drag", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, h := setup(t)
			f.multiline.Set(tc.multiline)
			h.Frame()

			b := h.MustAccessNamed("First").Bounds
			from := ui.Point{X: b.X + 8, Y: b.Y + b.H/2}
			to := ui.Point{X: b.X + 43, Y: b.Y + b.H/2}

			h.SetClipboard("")
			if tc.splitDrag {
				h.Press(from, 0)
				h.MoveTo(to)
				h.Frame()
				h.Release(to)
			} else {
				h.Drag(from, to)
			}
			if f.state[0].Editing() {
				t.Fatal("drag selection inside reader box activated editing")
			}
			h.Key(ui.Cmd, ui.KeyC)
			got := h.Clipboard()
			if got == "" || got == "First title" || !strings.HasPrefix("First title", got) {
				t.Fatalf("drag selection copied %q, want strict prefix of %q", got, "First title")
			}

			// Plain click afterwards must still enter editing with full text selected.
			h.MustClick("First")
			if !f.state[0].Editing() {
				t.Fatal("plain click after drag selection did not enter editing")
			}
			h.Type("Replaced")
			if f.state[0].Draft() != "Replaced" {
				t.Fatalf("plain click did not select all text: draft=%q", f.state[0].Draft())
			}
		})
	}
}

func TestSourceGetterReadsAvoidRedundantSampling(t *testing.T) {
	var st editabletext.State
	src := ui.NewSignal(editabletext.Source{ID: "doc/1", Revision: 1, Value: "Alpha"})
	reads := 0
	readSrc := func() editabletext.Source {
		reads++
		return src.Get()
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280)).Children(func() {
			editabletext.Text(&st, readSrc, editabletext.Options{
				Label: prop.Str("First"),
				OnConfirm: func(q editabletext.Change) error {
					cur := src.Peek()
					cur.Value = q.Value
					cur.Revision++
					src.Set(cur)
					return nil
				},
			})
		})
	}, testkit.WithSize(340, 200))
	h.SetLocale("en")
	mountReads := reads

	reads = 0
	for range 100 {
		h.Frame()
	}
	idleReads := reads

	reads = 0
	h.MustClick("First")
	clickReads := reads

	reads = 0
	h.Type("B")
	typeReads := reads

	reads = 0
	h.Key(0, ui.KeyEnter)
	confirmReads := reads

	t.Logf("source getter reads: mount=%d idle100=%d click=%d type=%d confirm=%d",
		mountReads, idleReads, clickReads, typeReads, confirmReads)
	if idleReads != 0 {
		t.Fatalf("idle 100 frames called source getter %d times, want 0", idleReads)
	}
	if mountReads > 4 {
		t.Fatalf("mount called source getter %d times, want <= 4", mountReads)
	}
	if clickReads > 10 {
		t.Fatalf("click-to-edit called source getter %d times, want <= 10", clickReads)
	}
	if confirmReads > 8 {
		t.Fatalf("Enter confirm called source getter %d times, want <= 8", confirmReads)
	}
}
