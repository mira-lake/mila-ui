package toolcall_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestGroupRevealDuringPress(t *testing.T) {
	var g toolcall.GroupState
	request := ui.NewSignal(false)
	h := testkit.New(t, func() {
		toolcall.Group(&g, toolcall.GroupOptions{
			Header: toolcall.Options{
				Name:    prop.Str("Group"),
				Summary: prop.Str("Four calls"),
				Status:  prop.Str("Recorded"),
			},
			FollowingText: prop.True,
			Reveal:        request.Get,
			Rows:          func() { ui.Text("Body") },
		})
	}, testkit.WithSize(420, 200), testkit.WithReduceMotion(true))

	p := h.MustAccessByRole(
		ui.RoleDisclosure, "Group Four calls Recorded",
	).Bounds.Center()
	if g.Open() {
		t.Fatal("expected folded")
	}
	h.Press(p, 0)
	request.Set(true)
	h.Frame()
	if !g.Open() {
		t.Fatal("reveal failed")
	}
	h.Release(p)
	if !g.Open() {
		t.Fatal("request folded")
	}
	h.ClickAt(p)
	if g.Open() {
		t.Fatal("fresh click did not fold group")
	}
}

func TestTranslationChangeDuringPress(t *testing.T) {
	v := ui.NewSignal(toolcall.TranslationViewTranslated)
	calls := 0
	h := testkit.New(t, func() {
		toolcall.Thinking(nil, toolcall.ThinkingOptions{
			TranslationReady:    prop.True,
			View:                v.Get,
			Detail:              func(toolcall.TranslationView) { ui.Text("Body") },
			ShowOriginalLabel:   prop.Str("Original"),
			ShowTranslatedLabel: prop.Str("Translated"),
			OnViewChange: func(next toolcall.TranslationView) {
				calls++
				v.Set(next)
			},
		})
	}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))

	p := h.MustAccessByRole(
		ui.RoleToggleButton, "Original",
	).Bounds.Center()
	h.Press(p, 0)
	v.Set(toolcall.TranslationViewOriginal)
	h.Frame()
	h.Release(p)
	if calls != 0 {
		t.Fatalf("calls=%d view=%d", calls, v.Peek())
	}

	h.ClickAt(h.MustAccessByRole(ui.RoleToggleButton, "Translated").Bounds.Center())
	if calls != 1 || v.Peek() != toolcall.TranslationViewTranslated {
		t.Fatal("fresh click did not restore translation")
	}
}

func TestEscapeWhileHoldingDisclosure(t *testing.T) {
	open := ui.NewSignal(true)
	h := testkit.New(t, func() {
		toolcall.ToolCall(open, toolcall.Options{Name: prop.Str("Build"), Detail: func() { ui.Text("Log") }})
	}, testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.KeyPress(0, ui.KeySpace)
	h.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("Escape did not fold the card")
	}
	h.KeyRelease(0, ui.KeySpace)
	if open.Peek() {
		t.Fatal("Space reopened the card")
	}
	h.Key(0, ui.KeySpace)
	if !open.Peek() {
		t.Fatal("fresh Space did not open the card")
	}
}
