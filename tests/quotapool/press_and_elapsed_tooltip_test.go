package quotapool_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/quotapool"
)

func TestRailNonHoverPressKeepsPopoverOpen(t *testing.T) {
	pools := samplePools()
	var state quotapool.RailState
	defer state.Close()

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Background(c.Theme().Background).Children(func() {
			quotapool.Rail(c, &state, pools, quotapool.RailOptions{
				Variant:     quotapool.VariantSubmergedLogo,
				AlignBottom: true,
			})
			ui.Box(c).Grow(1).FillHeight().Label("Canvas")
		})
	}, 640, 480)
	tt.SetLocale("en")
	tt.Frame()

	// Move pointer far away from the rail, then focus a pool with Tab and
	// activate via Enter (without pointer hover, matching keyboard / semantic press).
	tt.Move(520, 240)
	codex, ok := tt.AccessByRole(ui.RoleButton, "Codex")
	if !ok {
		t.Fatal("missing Codex rail button")
	}
	for range 12 {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("Codex") {
			break
		}
	}
	if !tt.Focused("Codex") {
		t.Fatal("could not tab-focus Codex rail button")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if state.OpenID != "codex" || !state.Pinned {
		t.Fatalf("expected Codex popover open and pinned after non-hover activation (bounds=%+v): state=%+v", codex.Bounds, state)
	}

	// Advance well past hoverCloseDelay while pointer stays away: popover must remain open.
	tt.Advance(500 * time.Millisecond)
	if state.OpenID != "codex" || !state.Pinned {
		t.Fatalf("non-hover activated popover unexpectedly auto-closed: state=%+v", state)
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Codex"); !ok {
		t.Fatal("Codex detail dialog missing after non-hover activation")
	}
}

func TestDetailCardElapsedTickTooltipAndCleanPercentages(t *testing.T) {
	elapsed := 84.0
	pool := quotapool.Pool{
		ID:      "codex",
		Label:   "Codex",
		Primary: 8,
		Groups: []quotapool.Group{{
			ID: "main",
			Windows: []quotapool.Window{{
				ID:        "codex-5h",
				Label:     "5h window",
				Remaining: 8,
				Elapsed:   &elapsed,
				Meta:      "Resets in 48m",
			}},
		}},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(c.Theme().Background).Padding(24).Children(func() {
			quotapool.DetailCard(c, pool, quotapool.DetailCardOptions{
				DisplayMode: quotapool.DisplayUsed,
			})
		})
	}, 420, 260)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Default DetailCard plots Used (92%) with ZERO defensive "used" suffix text next to 92%.
	if !tt.HasText("92%") {
		t.Fatal("expected clean 92% used readout in DetailCard")
	}
	if tt.HasText("92% used") || tt.HasText("used 92%") || tt.HasText("已用 92%") || tt.HasText("92% 已用") {
		t.Fatal("DetailCard must not render defensive used suffix next to percentage")
	}

	// Hover directly over the 84% elapsed tick mark on the capacity bar to reveal the cycle tooltip.
	meter, ok := tt.AccessByRole(ui.RoleMeter, "")
	if !ok {
		t.Fatal("missing capacity bar meter")
	}
	tickX := meter.Bounds.X + meter.Bounds.W*0.84
	tickY := meter.Bounds.Y + meter.Bounds.H/2
	tt.Move(tickX, tickY)
	tt.Advance(600 * time.Millisecond)

	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || tip.Name != "84% elapsed" {
		t.Fatalf("expected concise elapsed-cycle tooltip on tick hover, got ok=%v name=%q", ok, tip.Name)
	}
	if strings.Contains(tip.Name, "Resets") {
		t.Fatalf("elapsed-cycle tooltip must not repeat reset meta: %q", tip.Name)
	}
}
