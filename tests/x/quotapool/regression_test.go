package quotapool_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/quotapool"
)

func TestQuotaPoolRailSubtreeRTLPopoverSide(t *testing.T) {
	pools := []quotapool.Pool{
		{ID: "a", Label: "Pool A", Primary: 80},
		{ID: "b", Label: "Pool B", Primary: 60},
	}
	var st quotapool.RailState
	h := testkit.New(t, func() {
		// Place the vertical rail horizontally centered inside an RTL subtree so both
		// SideLeft and SideRight have room, then resize while open to re-evaluate placement.
		ui.Row().Direction(ui.RightToLeft).Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
			quotapool.Rail(&st, pools, quotapool.RailOptions{CardWidth: 200})
		})
	}, testkit.WithSize(720, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	btn := h.MustAccessByRole(ui.RoleButton, "Pool A")
	h.ClickAt(testkit.AccessCenter(btn))
	h.SettleFrames(3)

	// Resize height so layout.EffMaxHeight changes and DynamicOn re-evaluates
	// outside synchronous build; subtree RTL must persist.
	h.Resize(640, 220)
	h.SettleFrames(4)
	btn = h.MustAccessByRole(ui.RoleButton, "Pool A")
	dlg := h.MustAccessByRole(ui.RoleDialog, "Pool A")
	if dlg.Bounds.X >= btn.Bounds.X {
		t.Fatalf("RTL subtree vertical Rail popover flipped to right after resize: railX=%.1f popX=%.1f", btn.Bounds.X, dlg.Bounds.X)
	}
}

func TestQuotaPoolDynamicSubtreeThemeRefreshButton(t *testing.T) {
	light := *theme.Resolve(theme.AppearanceLight, false).Native
	darkTok := theme.Resolve(theme.AppearanceDark, false)
	dark := *darkTok.Native
	subTheme := ui.NewSignal(&light)

	h := testkit.New(t, func() {
		ui.Themed(subTheme).Style(s.Width(360), s.Padding(8)).Children(func() {
			quotapool.DetailCard(
				func() quotapool.Pool {
					return quotapool.Pool{ID: "p1", Label: "Plan", Primary: 80}
				},
				quotapool.DetailCardOptions{
					OnRefresh: func() {},
				},
			)
		})
	}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)

	subTheme.Set(&dark)
	h.SettleFrames(4)

	refreshNode := h.MustAccessByRole(ui.RoleButton, "Refresh quota")
	b := refreshNode.Bounds
	img := h.Image()
	var maxLum int
	for y := int(b.Y + 3); y < int(b.Y+b.H-3); y++ {
		for x := int(b.X + 3); x < int(b.X+b.W-3); x++ {
			p := img.RGBAAt(x, y)
			lum := (int(p.R) + int(p.G) + int(p.B)) / 3
			if lum > maxLum {
				maxLum = lum
			}
		}
	}
	wantLum := (int(darkTok.Text.Muted.R) + int(darkTok.Text.Muted.G) + int(darkTok.Text.Muted.B)) / 3
	if maxLum < wantLum-30 {
		t.Fatalf("Refresh quota icon ink stayed dark under dynamic dark ui.Themed subtree: maxLum=%d want>=%d (dark Text.Muted=%v)", maxLum, wantLum-30, darkTok.Text.Muted)
	}
}

func TestQuotaPoolMultiGroupEmptyHeaderNoGhostGap(t *testing.T) {
	firstWindowY := func(groups []quotapool.Group) float32 {
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(340), s.Padding(8)).Children(func() {
				quotapool.DetailCard(func() quotapool.Pool {
					return quotapool.Pool{
						ID:      "p1",
						Label:   "Plan",
						Primary: 70,
						Groups:  groups,
					}
				}, quotapool.DetailCardOptions{})
			})
		}, testkit.WithSize(380, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)
		r := h.MustFind("Primary Window")
		return r.Y
	}

	singleY := firstWindowY([]quotapool.Group{
		{ID: "g1", Windows: []quotapool.Window{{ID: "w1", Label: "Primary Window", Remaining: 70}}},
	})
	multiY := firstWindowY([]quotapool.Group{
		{ID: "g1", Windows: []quotapool.Window{{ID: "w1", Label: "Primary Window", Remaining: 70}}},
		{ID: "g2", Title: "Secondary", Windows: []quotapool.Window{{ID: "w2", Label: "Other Window", Remaining: 50}}},
	})
	if multiY != singleY {
		t.Fatalf("empty group header in multi-group card shifted first window down: multiY=%.1f singleY=%.1f", multiY, singleY)
	}
}

func TestQuotaPoolRefreshingWithoutOnRefreshSkipsTabStop(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(340), s.Padding(8)).Children(func() {
			quotapool.DetailCard(func() quotapool.Pool {
				return quotapool.Pool{ID: "p1", Label: "Plan", Primary: 65, Refreshing: true}
			}, quotapool.DetailCardOptions{})
		})
	}, testkit.WithSize(380, 280), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	if _, ok := h.AccessByRole(ui.RoleStatus, "Refreshing…"); !ok {
		t.Fatal("expected Refreshing status indicator")
	}
	for range 6 {
		h.Key(0, ui.KeyTab)
		h.Frame()
		if h.Focused("Refresh quota") {
			t.Fatal("Tab traversal landed on no-op Refresh quota button when OnRefresh is nil")
		}
	}
}

func TestQuotaPoolIdenticalPoolUpdateSkipsWindowRebinding(t *testing.T) {
	measureHeaderUpdate := func(groups []quotapool.Group) int {
		updated := ui.NewSignal("just now")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(340), s.Padding(8)).Children(func() {
				quotapool.DetailCard(func() quotapool.Pool {
					return quotapool.Pool{
						ID:      "p1",
						Label:   "Plan",
						Updated: updated.Get(),
						Primary: 65,
						Groups:  groups,
					}
				}, quotapool.DetailCardOptions{})
			})
		}, testkit.WithSize(380, 520), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		before := h.Stats()
		updated.Set("1m ago")
		h.Frame()
		return h.Stats().Bindings - before.Bindings
	}

	oneWin := measureHeaderUpdate([]quotapool.Group{
		{ID: "g1", Title: "Core", Windows: []quotapool.Window{{ID: "w1", Label: "5h", Remaining: 80}}},
	})
	sixWins := measureHeaderUpdate([]quotapool.Group{
		{
			ID: "g1", Title: "Core",
			Windows: []quotapool.Window{
				{ID: "w1", Label: "5h", Remaining: 80},
				{ID: "w2", Label: "7d", Remaining: 65},
				{ID: "w3", Label: "30d", Remaining: 90},
			},
		},
		{
			ID: "g2", Title: "Burst",
			Windows: []quotapool.Window{
				{ID: "w4", Label: "1m", Remaining: 95},
				{ID: "w5", Label: "15m", Remaining: 85},
				{ID: "w6", Label: "1h", Remaining: 75},
			},
		},
	})
	t.Logf("header-only DetailCard update bindings: 1 window=%d, 6 windows=%d", oneWin, sixWins)
	if sixWins != oneWin {
		t.Fatalf("header-only DetailCard update scaled with unchanged windows: 1 window=%d, 6 windows=%d", oneWin, sixWins)
	}
}
