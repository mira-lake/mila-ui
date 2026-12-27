package inlineedit_test

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/inlineedit"
)

func TestRemountChecksProposalSource(t *testing.T) {
	var s inlineedit.State
	source := ui.NewSignal("old")
	shown := ui.NewSignal(true)
	selectText(t, &s, source.Peek(), 0, 3)
	resolve(t, &s, begin(t, &s), "better")
	proposal := s.Proposal()
	h := testkit.New(t, func() {
		ui.Show(shown, func() { inlineedit.View(&s, source, inlineedit.Options{}) })
	}, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	remount := func(text string) {
		shown.Set(false)
		h.Frame()
		source.Set(text)
		shown.Set(true)
		h.SettleFrames(2)
	}
	remount("old")
	if s.Proposal() != proposal || s.Phase() != inlineedit.Review {
		t.Fatal("same source lost its proposal")
	}
	h.MustAccessNamed("Edit instruction")
	remount("new document")
	if s.Phase() != inlineedit.Idle || s.Proposal() != nil {
		t.Errorf("stale proposal after remount: phase=%v", s.Phase())
	}
	h.MustClick(source.Peek())
	h.Key(ui.Ctrl, ui.KeyA)
	h.Key(ui.Ctrl, ui.KeyK)
	h.SettleFrames(2)
	if s.Phase() != inlineedit.Prompt {
		t.Fatalf("new document blocked: phase=%v", s.Phase())
	}
}

func TestReadOnlyMountStopsHostRequest(t *testing.T) {
	var s inlineedit.State
	selectText(t, &s, actionDocument, 0, 5)
	r := begin(t, &s)
	var canceled []inlineedit.Request
	h := testkit.New(t, func() {
		inlineedit.View(&s, actionDocument, inlineedit.Options{ReadOnly: prop.True, OnCancel: func(req inlineedit.Request) { canceled = append(canceled, req) }})
	})
	h.SettleFrames(2)
	if s.Phase() != inlineedit.Prompt || len(canceled) != 1 || canceled[0] != r {
		t.Fatalf("phase=%v canceled=%v", s.Phase(), canceled)
	}
}

func TestReentrantCancelChecksReplacementSource(t *testing.T) {
	var s inlineedit.State
	selectText(t, &s, actionDocument, 0, 5)
	begin(t, &s)
	source := ui.NewSignal(actionDocument)
	h := testkit.New(t, func() {
		inlineedit.View(&s, source, inlineedit.Options{OnCancel: func(inlineedit.Request) {
			selectText(t, &s, actionDocument, 6, 12)
		}})
	})
	source.Set("changed")
	h.SettleFrames(2)
	if s.Phase() != inlineedit.Idle {
		t.Fatalf("obsolete reentrant selection survived: phase=%v", s.Phase())
	}
}

func TestInterruptedDragCannotOpenPrompt(t *testing.T) {
	for _, embedded := range []bool{true, false} {
		for _, cause := range []string{"root", "ancestor", "window"} {
			t.Run(fmt.Sprintf("embedded=%v/%s", embedded, cause), func(t *testing.T) {
				var s inlineedit.State
				disabled := ui.NewSignal(false)
				h := testkit.New(t, func() {
					parent := ui.Column().Style(st.Width(440))
					if cause == "ancestor" {
						parent.Disabled(disabled)
					}
					parent.Children(func() {
						root := inlineedit.View(&s, actionDocument, inlineedit.Options{Embedded: embedded})
						if cause == "root" {
							root.Disabled(disabled)
						}
					})
				}, testkit.WithReduceMotion(true))
				r, ok := h.Find(actionDocument)
				if !ok {
					t.Fatal("missing prose")
				}
				start := ui.Point{X: r.X + 1, Y: r.Y + r.H/2}
				end := ui.Point{X: r.X + 75, Y: start.Y}
				drag := func() { h.Press(start, 0); h.MoveTo(end) }
				drag()
				for _, off := range []bool{true, false} {
					if cause == "window" {
						h.SetWindowHidden(off)
					} else {
						disabled.Set(off)
					}
					h.Frame()
				}
				h.Release(end)
				h.SettleFrames(2)
				if s.Phase() != inlineedit.Idle {
					t.Fatal("interrupted selection opened prompt")
				}
				drag()
				h.Release(end)
				h.SettleFrames(2)
				if s.Phase() != inlineedit.Prompt {
					t.Fatal("fresh selection did not open prompt")
				}
			})
		}
	}
}

func TestFloatingPanelHeightTracksAnchor(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, longError := range []bool{false, true} {
			t.Run(fmt.Sprintf("direction=%v/error=%v", direction, longError), func(t *testing.T) {
				var s inlineedit.State
				selectText(t, &s, actionDocument, 0, 5)
				var presets []inlineedit.Preset
				if longError {
					s.Fail(begin(t, &s), strings.Repeat("long message ", 120))
				} else {
					for range 36 {
						presets = append(presets, inlineedit.Preset{Label: "Rewrite this sentence", Instruction: "rewrite"})
					}
				}
				top := ui.NewSignal(float32(180))
				h := testkit.New(t, func() {
					ui.Column().Direction(direction).Style(st.Width(440), st.PaddingTop(top)).Children(func() {
						inlineedit.View(&s, actionDocument, inlineedit.Options{Presets: presets})
					})
				}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))
				height := func(y float32) float32 {
					top.Set(y)
					h.SettleFrames(2)
					return h.MustAccessByRole(ui.RolePopup, "").Bounds.H
				}
				center, edge, back := height(180), height(5), height(180)
				if edge-center < 150 || math.Abs(float64(back-center)) > 1 {
					t.Fatalf("panel heights %g -> %g -> %g", center, edge, back)
				}
			})
		}
	}
}

func TestSubmitWithoutProviderIsDisabled(t *testing.T) {
	var s inlineedit.State
	selectText(t, &s, actionDocument, 0, 5)
	h := testkit.New(t, func() { inlineedit.View(&s, actionDocument, inlineedit.Options{}) })
	h.SetLocale("en")
	if !h.MustAccessByRole(ui.RoleButton, "Rewrite").Disabled {
		t.Fatal("submit enabled without request handler")
	}
}

func TestInvalidPreviewEndsAttempt(t *testing.T) {
	var s inlineedit.State
	selectText(t, &s, actionDocument, 0, 5)
	var r inlineedit.Request
	var canceled []inlineedit.Request
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			inlineedit.View(&s, actionDocument, inlineedit.Options{Embedded: true, OnRequest: func(req inlineedit.Request) { r = req }, OnCancel: func(req inlineedit.Request) { canceled = append(canceled, req) }})
		})
	}, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Make shorter")
	if r.ID == 0 {
		t.Fatal("missing request")
	}
	if err := s.Preview(r, comparison(t, "wrong", "new")); err == nil || s.Error() != "" || s.Phase() != inlineedit.Failed {
		t.Fatalf("validation failure: %v, message=%q phase=%v", err, s.Error(), s.Phase())
	}
	mounted.Set(false)
	h.SettleFrames(2)
	for range 2 {
		if err := s.Preview(r, comparison(t, r.Text, "late")); !errors.Is(err, inlineedit.ErrStaleRequest) {
			t.Fatalf("late publication: %v", err)
		}
	}
	if len(canceled) != 1 || canceled[0] != r {
		t.Fatalf("cancel notifications: %v", canceled)
	}
}

func TestDisabledViewSettles(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		var s inlineedit.State
		selectText(t, &s, actionDocument, 0, 5)
		h := testkit.New(t, func() { inlineedit.View(&s, actionDocument, inlineedit.Options{Embedded: embedded}).Disabled(true) }, testkit.WithReduceMotion(true))
		h.SettleFrames(2)
		testkit.AssertZeroIdleRepaints(t, h, 10)
	}
}
