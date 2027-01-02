package annotation_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestAnnotationReaderHeldEscapeIsolatedFromDialog(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		name := "popover"
		if embedded {
			name = "embedded"
		}
		t.Run(name, func(t *testing.T) {
			d := document(t, "v1")
			var st annotation.State
			st.Reset(d)
			dialogOpen := ui.NewSignal(true)

			h := testkit.New(t, func() {
				surface.Dialog(dialogOpen, surface.DialogOptions{Title: prop.Str("Annotate")}, func() {
					annotation.Reader(&st, d, annotation.ReaderOptions{Embedded: embedded})
				}, nil, nil)
			}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)

			if err := st.Select(d, selected("first", 0, 4)); err != nil {
				t.Fatal(err)
			}
			h.SettleFrames(2)

			h.KeyPress(0, ui.KeyEscape)
			h.Advance(250 * time.Millisecond)
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			h.Frame()

			if !dialogOpen.Peek() {
				t.Fatalf("%s: held Escape cancelling Reader draft leaked and closed outer surface.Dialog", name)
			}
			// After release, a fresh Escape closes the outer dialog.
			h.Key(0, ui.KeyEscape)
			h.Frame()
			if dialogOpen.Peek() {
				t.Fatalf("%s: fresh Escape did not close outer surface.Dialog", name)
			}
		})
	}
}

func TestAnnotationReviewHeldEscapeIsolatedFromDialog(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	if _, err := st.Add(selected("first", 0, 4), "Note one"); err != nil {
		t.Fatal(err)
	}
	dialogOpen := ui.NewSignal(true)

	h := testkit.New(t, func() {
		surface.Dialog(dialogOpen, surface.DialogOptions{Title: prop.Str("Review")}, func() {
			annotation.Review(&st, d, annotation.ReviewOptions{})
		}, nil, nil)
	}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	h.MustFocus("Annotation 1")
	h.Key(0, ui.KeyEnter)
	h.Frame()

	h.KeyPress(0, ui.KeyEscape)
	h.Advance(250 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	h.Frame()

	if !dialogOpen.Peek() {
		t.Fatal("held Escape finishing Review note edit leaked and closed outer surface.Dialog")
	}
	if !h.Focused("Annotation 1") {
		t.Fatal("Escape did not return focus to reading button")
	}

	h.Key(0, ui.KeyEscape)
	h.Frame()
	if dialogOpen.Peek() {
		t.Fatal("fresh Escape did not close outer surface.Dialog")
	}
}

func TestAnnotationReviewHeldEscapeSurvivesLastCardRemovalInDialog(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	n1, err := st.Add(selected("first", 0, 4), "Note one")
	if err != nil {
		t.Fatal(err)
	}
	dialogOpen := ui.NewSignal(true)

	h := testkit.New(t, func() {
		surface.Dialog(dialogOpen, surface.DialogOptions{Title: prop.Str("Review")}, func() {
			annotation.Review(&st, d, annotation.ReviewOptions{})
		}, nil, nil)
	}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	h.MustFocus("Annotation 1")
	h.Key(0, ui.KeyEnter)
	h.Frame()

	// Press Escape to exit edit, hold it while the only card is removed and focus
	// falls back to Overall feedback, then deliver Escape repeat.
	h.KeyPress(0, ui.KeyEscape)
	h.Advance(250 * time.Millisecond)
	st.Remove(n1.ID)
	h.Frame()
	if !dialogOpen.Peek() || !h.Focused("Overall feedback") {
		t.Fatalf("after removing last card during held Escape: dialog=%v overallFocused=%v", dialogOpen.Peek(), h.Focused("Overall feedback"))
	}
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	h.Frame()

	if !dialogOpen.Peek() {
		t.Fatal("held Escape repeat after removing last Review card leaked and closed outer surface.Dialog")
	}
	// Fresh Escape after release closes the outer dialog.
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if dialogOpen.Peek() {
		t.Fatal("fresh Escape did not close outer surface.Dialog")
	}
}

func TestAnnotationReviewHeldEnterOnEditAndDone(t *testing.T) {
	d := document(t, "v1")
	var st annotation.State
	st.Reset(d)
	if _, err := st.Add(selected("first", 0, 4), "Note one"); err != nil {
		t.Fatal(err)
	}

	h := testkit.New(t, func() {
		annotation.Review(&st, d, annotation.ReviewOptions{})
	}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	// Held Enter on reading button opens edit without leaking newline into TextArea.
	h.MustFocus("Annotation 1")
	h.KeyPress(0, ui.KeyEnter)
	h.Frame()
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	h.Frame()

	if got := st.Notes()[0].Comment; got != "Note one" {
		t.Fatalf("held Enter opening edit leaked newline into comment: %q", got)
	}

	// A fresh Enter inside TextArea inserts a newline normally.
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if got := st.Notes()[0].Comment; got == "Note one" {
		t.Fatalf("fresh Enter in comment editor did not insert newline: %q", got)
	}

	// Held Enter on Done finishes editing and returns to reading without re-opening edit.
	h.MustFocus("Done")
	h.KeyPress(0, ui.KeyEnter)
	h.Frame()
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	h.Frame()

	if !h.Focused("Annotation 1") {
		t.Fatal("Done did not return focus to reading button")
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Done"); ok {
		t.Fatal("held Enter on Done re-opened edit mode via inherited repeat")
	}
}

func TestAnnotationReviewRemovalHandsOffFocus(t *testing.T) {
	t.Run("sibling-and-last-note", func(t *testing.T) {
		d := document(t, "v1")
		var st annotation.State
		st.Reset(d)
		if _, err := st.Add(selected("first", 0, 4), "First"); err != nil {
			t.Fatal(err)
		}
		if _, err := st.Add(selected("second", 0, 4), "Second"); err != nil {
			t.Fatal(err)
		}

		h := testkit.New(t, func() {
			annotation.Review(&st, d, annotation.ReviewOptions{})
		}, testkit.WithSize(720, 560), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		// Remove first note via held Enter on Remove annotation.
		h.MustFocus("Remove annotation")
		h.KeyPress(0, ui.KeyEnter)
		h.Frame()
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		h.Frame()

		if len(st.Notes()) != 1 {
			t.Fatalf("expected 1 remaining note after held Enter on Remove, got %d", len(st.Notes()))
		}
		if !h.Focused("Annotation 1") && !h.Focused("Remove annotation") && !h.Focused("Locate source for annotation 1") {
			t.Fatal("removing focused note card did not hand focus to remaining sibling card")
		}

		// Remove the last note via held Enter; focus falls back to overall feedback without leaking newline.
		h.MustFocus("Remove annotation")
		h.KeyPress(0, ui.KeyEnter)
		h.Frame()
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		h.Frame()

		if len(st.Notes()) != 0 {
			t.Fatalf("expected 0 notes, got %d", len(st.Notes()))
		}
		if !h.Focused("Overall feedback") {
			t.Fatal("removing last focused note card did not fall back to Overall feedback")
		}
		if st.Message() != "" {
			t.Fatalf("held Enter removing last note leaked into Overall feedback: %q", st.Message())
		}
	})

	t.Run("respects-host-blur-and-external-focus", func(t *testing.T) {
		for _, mode := range []string{"host-blur", "external-focus", "inactive", "hidden"} {
			t.Run(mode, func(t *testing.T) {
				d := document(t, "v1")
				var st annotation.State
				st.Reset(d)
				n1, err := st.Add(selected("first", 0, 4), "First")
				if err != nil {
					t.Fatal(err)
				}
				if _, err := st.Add(selected("second", 0, 4), "Second"); err != nil {
					t.Fatal(err)
				}
				var c *ui.Context
				var outside ui.Element
				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Column().Children(func() {
						outside = ui.Button("Outside")
						annotation.Review(&st, d, annotation.ReviewOptions{})
					})
				}, testkit.WithSize(720, 560), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.SettleFrames(2)

				switch mode {
				case "external-focus":
					outside.Focus()
					h.Frame()
					st.Remove(n1.ID)
					h.Frame()
					if !outside.Focused() {
						t.Fatal("removing unfocused Review card stole external focus")
					}
				case "host-blur":
					h.MustFocus("Remove annotation")
					h.Frame()
					st.Remove(n1.ID)
					ui.Flush()
					c.Blur()
					h.SettleFrames(2)
					if ui.Untrack(c.Root().FocusWithin) {
						t.Fatal("Review removal handoff overrode host Blur")
					}
				case "inactive":
					h.MustFocus("Remove annotation")
					h.Frame()
					h.SetWindowActive(false)
					st.Remove(n1.ID)
					h.SettleFrames(2)
					if h.Focused("Annotation 1") {
						t.Fatal("Review removal handed off focus while window was inactive")
					}
				case "hidden":
					h.MustFocus("Remove annotation")
					h.Frame()
					h.SetWindowHidden(true)
					st.Remove(n1.ID)
					h.SettleFrames(2)
					if h.Focused("Annotation 1") {
						t.Fatal("Review removal handed off focus while window was hidden")
					}
				}
			})
		}
	})
}

func TestAnnotationReaderMarkerRemovalHandsOffFocus(t *testing.T) {
	t.Run("sibling-marker-then-reader-scope", func(t *testing.T) {
		d := document(t, "v1")
		var st annotation.State
		st.Reset(d)
		n1, err := st.Add(selected("first", 0, 4), "First")
		if err != nil {
			t.Fatal(err)
		}
		n2, err := st.Add(selected("second", 0, 4), "Second")
		if err != nil {
			t.Fatal(err)
		}
		var c *ui.Context
		h := testkit.New(t, func() {
			c = ui.Current()
			annotation.Reader(&st, d, annotation.ReaderOptions{})
		}, testkit.WithSize(720, 480), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		h.MustFocus("Open annotation 1")
		h.Frame()
		st.Remove(n1.ID)
		h.Frame()

		// Remaining note becomes annotation 1 and must receive focus across paragraphs.
		if !h.Focused("Open annotation 1") {
			t.Fatal("removing focused margin marker did not hand focus to remaining sibling marker")
		}

		// Removing the last marker falls back to reader scope.
		st.Remove(n2.ID)
		h.Frame()
		if !ui.Untrack(c.Root().FocusWithin) {
			t.Fatal("removing last focused margin marker dropped window focus completely")
		}
	})

	t.Run("respects-host-blur-and-external-focus", func(t *testing.T) {
		for _, mode := range []string{"host-blur", "external-focus", "inactive", "hidden"} {
			t.Run(mode, func(t *testing.T) {
				d := document(t, "v1")
				var st annotation.State
				st.Reset(d)
				n1, err := st.Add(selected("first", 0, 4), "First")
				if err != nil {
					t.Fatal(err)
				}
				if _, err := st.Add(selected("second", 0, 4), "Second"); err != nil {
					t.Fatal(err)
				}
				var c *ui.Context
				var outside ui.Element
				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						outside = ui.Button("Outside")
						annotation.Reader(&st, d, annotation.ReaderOptions{})
					})
				}, testkit.WithSize(720, 480), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.SettleFrames(2)

				switch mode {
				case "external-focus":
					outside.Focus()
					h.Frame()
					st.Remove(n1.ID)
					h.Frame()
					if !outside.Focused() {
						t.Fatal("removing unfocused margin marker stole external focus")
					}
				case "host-blur":
					h.MustFocus("Open annotation 1")
					h.Frame()
					st.Remove(n1.ID)
					ui.Flush()
					c.Blur()
					h.SettleFrames(2)
					if ui.Untrack(c.Root().FocusWithin) {
						t.Fatal("margin marker handoff overrode host Blur")
					}
				case "inactive":
					h.MustFocus("Open annotation 1")
					h.Frame()
					h.SetWindowActive(false)
					st.Remove(n1.ID)
					h.SettleFrames(2)
					if h.Focused("Open annotation 1") {
						t.Fatal("margin marker handoff moved focus while window was inactive")
					}
				case "hidden":
					h.MustFocus("Open annotation 1")
					h.Frame()
					h.SetWindowHidden(true)
					st.Remove(n1.ID)
					h.SettleFrames(2)
					if h.Focused("Open annotation 1") {
						t.Fatal("margin marker handoff moved focus while window was hidden")
					}
				}
			})
		}
	})
}
