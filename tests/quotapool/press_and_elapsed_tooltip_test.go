package quotapool_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/quotapool"
)

func TestRailNonHoverPressKeepsPopoverOpen(t *testing.T) {
	pools := samplePools()
	var state quotapool.RailState
	defer state.Close()

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{
				Variant:     quotapool.VariantSubmergedLogo,
				AlignBottom: true,
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill)).Label("Canvas")
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme())
	tt.SetLocale("en")
	tt.Frame()

	// Move pointer far away from the rail, then focus a pool with Tab and
	// activate via Enter (without pointer hover, matching keyboard / semantic press).
	tt.MoveTo(ui.Point{X: 520, Y: 240})
	beacon, ok := tt.AccessByRole(ui.RoleButton, "Beacon")
	if !ok {
		t.Fatal("missing Beacon rail button")
	}
	for range 12 {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("Beacon") {
			break
		}
	}
	if !tt.Focused("Beacon") {
		t.Fatal("could not tab-focus Beacon rail button")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if state.OpenID() != "beacon" || !state.Pinned() {
		t.Fatalf("expected Beacon popover open and pinned after non-hover activation (bounds=%+v): state=%+v", beacon.Bounds, state)
	}

	// Advance well past hoverCloseDelay while pointer stays away: popover must remain open.
	tt.Advance(500 * time.Millisecond)
	if state.OpenID() != "beacon" || !state.Pinned() {
		t.Fatalf("non-hover activated popover unexpectedly auto-closed: state=%+v", state)
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Beacon"); !ok {
		t.Fatal("Beacon detail dialog missing after non-hover activation")
	}
}

func TestDetailCardElapsedTickTooltipAndCleanPercentages(t *testing.T) {
	elapsed := 84.0
	pool := quotapool.Pool{
		ID:      "beacon",
		Label:   "Beacon",
		Primary: 8,
		Groups: []quotapool.Group{{
			ID: "main",
			Windows: []quotapool.Window{{
				ID:        "beacon-5h",
				Label:     "5h window",
				Remaining: 8,
				Elapsed:   &elapsed,
				Meta:      "Resets in 48m",
			}},
		}},
	}
	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(24)).Children(func() {
			quotapool.DetailCard(staticPool(pool), quotapool.DetailCardOptions{
				DisplayMode: staticDisplayMode(quotapool.DisplayUsed),
			})
		})
	}, testkit.WithSize(420, 260), testkit.WithoutTheme())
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
	tt.MoveTo(ui.Point{X: tickX, Y: tickY})
	tt.Advance(600 * time.Millisecond)

	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || tip.Name != "84% elapsed" {
		t.Fatalf("expected concise elapsed-cycle tooltip on tick hover, got ok=%v name=%q", ok, tip.Name)
	}
	if strings.Contains(tip.Name, "Resets") {
		t.Fatalf("elapsed-cycle tooltip must not repeat reset meta: %q", tip.Name)
	}
}
