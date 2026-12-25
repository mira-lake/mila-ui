package floatingpanel_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTextPanelBusyRowReservesHeightWithoutShiftingActions(t *testing.T) {
	var state floatingpanel.State
	src := ui.NewSignal(floatingpanel.Source{ID: "session-1", Revision: 1, Value: "Initial title"})
	busy := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(24)).Children(func() {
			floatingpanel.Trigger(&state, "Rename session", floatingpanel.TriggerOptions{
				OnOpen: func() {
					state.OpenDraft(state.Anchor(), src.Peek())
				},
			})
			floatingpanel.TextPanel(&state, src.Get, floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title: prop.Str("Rename session"),
					Width: 400,
				},
				Label:       prop.Str("Session name"),
				SubmitLabel: prop.Str("Save name"),
				Busy:        busy.Get,
				BusyText:    prop.Str("Suggesting a title from context…"),
				Actions: func() {
					button.Button("Suggest title", button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					}).Disabled(busy.Get).OnClick(func() {
						busy.Set(true)
					})
				},
				OnConfirm: func(ch floatingpanel.Change) error {
					cur := src.Peek()
					cur.Value = ch.Value
					cur.Revision++
					src.Set(cur)
					return nil
				},
			})
		})
	}, testkit.WithSize(840, 560), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	h.MustClick("Rename session")
	if h.HasText("Suggesting a title from context…") {
		t.Fatal("busy text should remain hidden while idle")
	}

	dlgIdle := h.MustAccessByRole(ui.RoleDialog, "Rename session")
	saveIdle := h.MustAccessByRole(ui.RoleButton, "Save name")

	h.MustClick("Suggest title")
	if !h.HasText("Suggesting a title from context…") {
		t.Fatal("busy text did not appear while busy")
	}
	dlgBusy := h.MustAccessByRole(ui.RoleDialog, "Rename session")
	saveBusy := h.MustAccessByRole(ui.RoleButton, "Save name")

	if math.Abs(float64(dlgBusy.Bounds.H-dlgIdle.Bounds.H)) > 0.5 || math.Abs(float64(saveBusy.Bounds.Y-saveIdle.Bounds.Y)) > 0.5 {
		t.Fatalf("busy indicator shifted panel geometry: dlgH %.1f->%.1f saveY %.1f->%.1f",
			dlgIdle.Bounds.H, dlgBusy.Bounds.H, saveIdle.Bounds.Y, saveBusy.Bounds.Y)
	}
	if !saveBusy.Disabled {
		t.Fatal("Save name should stay disabled while busy")
	}

	busy.Set(false)
	h.Advance(time.Second)
	if h.HasText("Suggesting a title from context…") {
		t.Fatal("busy indicator did not clear cleanly")
	}
	saveAfter := h.MustAccessByRole(ui.RoleButton, "Save name")
	if math.Abs(float64(saveAfter.Bounds.Y-saveIdle.Bounds.Y)) > 0.5 {
		t.Fatalf("Save name shifted after busy completed: idle=%.1f after=%.1f", saveIdle.Bounds.Y, saveAfter.Bounds.Y)
	}
	h.Key(0, ui.KeyEscape)
	h.Advance(time.Second)
	if h.MotionPending() || h.Timers() != 0 {
		t.Fatalf("closed panel left motion/timers active: motion=%t timers=%d", h.MotionPending(), h.Timers())
	}
}
