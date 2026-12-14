package sidebar_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestActionRowRetainsFocusAndInputGuards(t *testing.T) {
	hits := 0
	disabled, chained := ui.NewSignal(false), ui.NewSignal(false)
	subtree := ui.NewSignal[*ui.Theme](nil)
	h := testkit.New(t, func() {
		ui.Themed(subtree).Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
			ui.Box().Style(s.Width(s.Fill)).Disabled(disabled).Children(func() {
				sidebar.ActionRow("Open", nil, sidebar.ActionRowOptions{
					Height: 38, Count: func() int { return 7 },
					OnClick: func() { hits++ },
				}).Disabled(chained)
			})
			sidebar.ActionRow("Browse", nil, sidebar.ActionRowOptions{OnClick: func() { hits++ }})
		})
	}, testkit.WithSize(264, 110))
	row := h.MustAccessByRole(ui.RoleButton, "Open")
	if row.Bounds.W != 240 || row.Bounds.H != 38 || row.Value != "7" {
		t.Fatalf("unexpected initial action row %+v", row)
	}
	h.Key(0, ui.KeyTab)
	focused := bytes.Clone(h.Image().Pix)
	h.SetMode(theme.AppearanceDark)
	h.SetMode(theme.AppearanceBlack)
	h.SetMode(theme.AppearanceLight)
	if !h.Focused("Open") || !bytes.Equal(focused, h.Image().Pix) {
		t.Fatal("focused action row changed after restoring the original theme")
	}
	subtree.Set(theme.Resolve(theme.AppearanceDark, false).Native)
	h.SettleFrames(3)
	subtree.Set(nil)
	h.SettleFrames(3)
	if !h.Focused("Open") || !bytes.Equal(focused, h.Image().Pix) {
		t.Fatal("focused action row changed after removing a subtree theme")
	}
	a := h.MustAccessByRole(ui.RoleButton, "Browse").Bounds
	source := ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2}
	target := ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2}
	for _, other := range []int{1, 2} {
		h.PressButton(source, 0, 1)
		h.PressButton(target, other, 1)
		h.ReleaseButton(target, 0)
		h.ReleaseButton(target, other)
	}
	h.PressButton(target, 0, 1)
	chained.Set(true)
	h.ReleaseButton(target, 0)
	disabled.Set(true)
	chained.Set(false)
	h.ClickAt(target)
	if hits != 0 {
		t.Fatalf("blocked action fired %d times", hits)
	}
	disabled.Set(false)
	h.ClickAt(target)
	h.Key(0, ui.KeyEnter)
	if hits != 2 {
		t.Fatalf("got %d actions, want a click and a keyboard activation", hits)
	}
}
