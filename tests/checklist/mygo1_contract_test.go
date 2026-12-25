package checklist_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTaskChecklistZeroFrameKeepFocusAndSecondaryButtonCapture(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			ancDis := ui.NewSignal(false)
			var calls []string
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(360), s.Padding(12), s.Gap(8)).Children(func() {
					ui.Button("FocusHost")
					ui.Column().KeepFocus().Disabled(ancDis).Children(func() {
						checklist.TaskChecklist(
							[]checklist.TaskChecklistItem{
								{ID: "a", Title: "Alpha", ActionLabel: "Run", State: status.Pending},
								{ID: "b", Title: "Beta", ActionLabel: "Run", State: status.Pending},
							},
							checklist.TaskChecklistOptions{
								OnAction: func(id string) { calls = append(calls, id) },
							},
						)
					})
				})
			}, testkit.WithSize(400, 260), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			h.Key(0, ui.KeyTab)
			if !h.Focused("FocusHost") {
				t.Fatal("FocusHost did not take focus")
			}
			ra := h.MustFind("Run: Alpha")
			rb := h.MustFind("Run: Beta")
			pa := ui.Point{X: ra.X + ra.W/2, Y: ra.Y + ra.H/2}
			pb := ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}

			// Secondary/middle button press capture on Beta while primary is held on Alpha.
			h.Press(pa, 0)
			h.PressButton(pb, btn, 0)
			h.Release(pb)
			h.ReleaseButton(pb, btn)
			if len(calls) != 0 {
				t.Fatalf("button=%d capture activated Beta: %v", btn, calls)
			}
			if !h.Focused("FocusHost") {
				t.Fatalf("button=%d capture disturbed FocusHost", btn)
			}

			// Zero-frame ancestor disable under KeepFocus.
			h.Press(pa, 0)
			ancDis.Set(true)
			h.Release(pa)
			if len(calls) != 0 {
				t.Fatalf("zero-frame KeepFocus ancestor disable fired OnAction: %v", calls)
			}
			if !h.Focused("FocusHost") {
				t.Fatal("KeepFocus action stole focus from FocusHost")
			}
		})
	}
}

func TestChecklistDynamicThemedSubtreeAndConstantClosures(t *testing.T) {
	sub := ui.NewSignal(theme.Theme(false))
	h := testkit.New(t, func() {
		ui.Themed(sub).Children(func() {
			ui.Column().Style(s.Width(320), s.Padding(12), s.Gap(8)).Children(func() {
				checklist.TaskChecklist(
					func() []checklist.TaskChecklistItem {
						return []checklist.TaskChecklistItem{{ID: "1", Title: "One", State: status.Done}}
					},
					checklist.TaskChecklistOptions{
						Title:       prop.Str("Static Title"),
						ShowSummary: true,
					},
				)
			})
		})
	}, testkit.WithSize(360, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	lightPix := bytes.Clone(h.Image().Pix)
	sub.Set(theme.Theme(true))
	h.Frame()
	h.Frame()
	if bytes.Equal(lightPix, h.Image().Pix) {
		t.Fatal("dynamic ui.Themed subtree did not update TaskChecklist appearance")
	}
	h.Advance(time.Second)
	if testkit.MotionPending(h) {
		t.Fatal("settled themed checklist left frames/timers pending")
	}
}
