package hovercard_test

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoverOpenDelayAndEarlyLeaveCancel(t *testing.T) {
	var events []bool
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(24).Children(func() {
			c.Key("trigger")
			b := button.Button(c, "router.go", button.Options{})
			hovercard.HoverCard(c, b, hovercard.Options{
				ID:           "router",
				OnOpenChange: func(open bool) { events = append(events, open) },
			}, func() {
				hovercard.Summary(c, hovercard.SummaryOptions{
					Icon:      icons.Must("file-code"),
					Title:     "router.go",
					Subtitle:  "internal/http/router.go",
					Monospace: true,
					Body:      "Mounts health, static asset, and session dispatch routes.",
				})
			})
		})
	}, 640, 420)

	info, ok := tt.AccessByRole(ui.RoleButton, "router.go")
	if !ok {
		t.Fatal("missing trigger button")
	}
	cx, cy := info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2

	// Leaving before DefaultOpenDelay cancels opening and leaves no pending frame loop.
	tt.Move(cx, cy)
	tt.Advance(hovercard.DefaultOpenDelay / 2)
	if _, open := tt.AccessByRole(ui.RoleTooltip, ""); open {
		t.Fatal("hover card opened before DefaultOpenDelay")
	}
	tt.Move(600, 380)
	tt.Advance(400 * time.Millisecond)
	if _, open := tt.AccessByRole(ui.RoleTooltip, ""); open || len(events) != 0 {
		t.Fatalf("early leave still opened card: open=%v events=%v", open, events)
	}
	if tt.FramePending() {
		t.Fatal("idle closed hover card still requests frames")
	}

	// Resting for DefaultOpenDelay opens the preview.
	tt.Move(cx, cy)
	tt.Advance(hovercard.DefaultOpenDelay - 20*time.Millisecond)
	if _, open := tt.AccessByRole(ui.RoleTooltip, ""); open {
		t.Fatal("opened 20ms early")
	}
	tt.Advance(25 * time.Millisecond)
	if _, open := tt.AccessByRole(ui.RoleTooltip, ""); !open {
		t.Fatal("expected hover card to open after DefaultOpenDelay")
	}
	if len(events) != 1 || !events[0] {
		t.Fatalf("unexpected open events: %v", events)
	}
}

func TestPointerCorridorTriggerToCardAndBackWithoutFlicker(t *testing.T) {
	var events []bool
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(24).Children(func() {
			c.Key("trigger")
			b := button.Button(c, "session-42", button.Options{})
			hovercard.HoverCard(c, b, hovercard.Options{
				ID:           "session-42",
				ReduceMotion: true,
				OnOpenChange: func(open bool) { events = append(events, open) },
			}, func() {
				hovercard.Summary(c, hovercard.SummaryOptions{
					Icon:       icons.Must("terminal"),
					Title:      "Refactor overlay lifecycle",
					Subtitle:   "branch · workspace/hover-card",
					Body:       "Verified Escape, focus leave, and scroll dismissal contracts.",
					Metrics:    []hovercard.Metric{{Value: "+184 / -12", Label: "Changes"}, {Value: "6 files", Label: "Touched"}},
					FooterIcon: icons.Must("clock"),
					Footer:     "Updated 14m ago",
				})
			})
		})
	}, 640, 420)

	btn, _ := tt.AccessByRole(ui.RoleButton, "session-42")
	bx, by := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2

	tt.Move(bx, by)
	tt.Advance(hovercard.DefaultOpenDelay + 10*time.Millisecond)
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok {
		t.Fatal("card did not open")
	}

	// Cross the gap between trigger and card within DefaultCloseDelay.
	gapY := (btn.Bounds.Y + btn.Bounds.H + tip.Bounds.Y) / 2
	tt.Move(bx, gapY)
	tt.Advance(60 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("card closed while crossing trigger-to-card gap")
	}

	// Enter the card and stay well beyond DefaultCloseDelay.
	px, py := tip.Bounds.X+tip.Bounds.W/2, tip.Bounds.Y+tip.Bounds.H/2
	tt.Move(px, py)
	tt.Advance(2 * time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("card closed while pointer rested inside card")
	}

	// Return across gap back onto trigger: must not flicker closed/open.
	tt.Move(bx, gapY)
	tt.Advance(40 * time.Millisecond)
	tt.Move(bx, by)
	tt.Advance(time.Second)
	if len(events) != 1 || !events[0] {
		t.Fatalf("returning from card to trigger flickered: events=%v", events)
	}

	// Leaving both trigger and card closes after DefaultCloseDelay with zero remaining timers.
	tt.Move(610, 390)
	tt.Advance(hovercard.DefaultCloseDelay - 30*time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("card closed before DefaultCloseDelay expired")
	}
	tt.Advance(40 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("card remained open after DefaultCloseDelay")
	}
	if len(events) != 2 || events[1] {
		t.Fatalf("expected single close transition, got %v", events)
	}
	if tt.FramePending() {
		t.Fatal("closed hover card left pending frame/timer")
	}
}

func TestScopedWarmHandoffAndSingleOpenExclusivity(t *testing.T) {
	var scope hovercard.Scope
	items := []string{"file-a.go", "file-b.go", "file-c.go"}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Fill().Padding(24).Gap(12).AlignItems(ui.Start).Children(func() {
			for _, name := range items {
				c.Key(name)
				b := button.Button(c, name, button.Options{Style: button.Style{Variant: button.Quiet}})
				hovercard.HoverCard(c, b, hovercard.Options{
					ID:           name,
					Scope:        &scope,
					ReduceMotion: true,
				}, func() {
					hovercard.Summary(c, hovercard.SummaryOptions{
						Title: "Preview " + name,
						Body:  "Read-only summary for " + name,
					})
				})
			}
		})
	}, 720, 420)

	centerOf := func(label string) (float32, float32) {
		info, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing button %s", label)
		}
		return info.Bounds.X + info.Bounds.W/2, info.Bounds.Y + info.Bounds.H/2
	}

	xA, yA := centerOf("file-a.go")
	xB, yB := centerOf("file-b.go")
	xC, yC := centerOf("file-c.go")

	// Cold open on A takes DefaultOpenDelay.
	tt.Move(xA, yA)
	tt.Advance(hovercard.DefaultOpenDelay + 5*time.Millisecond)
	if scope.ActiveID() != "file-a.go" || !scope.IsOpen() {
		t.Fatalf("expected file-a.go active, got %q", scope.ActiveID())
	}

	// Forward sweep A -> B -> C switches within DefaultWarmDelay and keeps a single tooltip.
	tt.Move(xB, yB)
	tt.Advance(hovercard.DefaultWarmDelay + 5*time.Millisecond)
	if scope.ActiveID() != "file-b.go" {
		t.Fatalf("expected warm handoff to file-b.go, got %q", scope.ActiveID())
	}
	if tt.HasText("Preview file-a.go") {
		t.Fatal("previous sibling card file-a.go remained mounted alongside file-b.go")
	}
	if !tt.HasText("Preview file-b.go") {
		t.Fatal("expected file-b.go preview text")
	}

	tt.Move(xC, yC)
	tt.Advance(hovercard.DefaultWarmDelay + 5*time.Millisecond)
	if scope.ActiveID() != "file-c.go" {
		t.Fatalf("expected warm handoff to file-c.go, got %q", scope.ActiveID())
	}

	// Reverse sweep C -> A (earlier sibling in build order) also hands off cleanly in one frame.
	tt.Move(xA, yA)
	tt.Advance(hovercard.DefaultWarmDelay + 5*time.Millisecond)
	if scope.ActiveID() != "file-a.go" {
		t.Fatalf("expected reverse warm handoff to file-a.go, got %q", scope.ActiveID())
	}
	if tt.HasText("Preview file-c.go") {
		t.Fatal("later sibling card file-c.go remained mounted after reverse handoff")
	}

	// Cooling down past CloseDelay + WarmWindow restores cold OpenDelay.
	tt.Move(700, 400)
	tt.Advance(hovercard.DefaultCloseDelay + hovercard.DefaultWarmWindow + 50*time.Millisecond)
	if scope.IsOpen() || scope.ActiveID() != "" {
		t.Fatalf("expected cooled closed scope, got open=%v id=%q", scope.IsOpen(), scope.ActiveID())
	}
	tt.Move(xB, yB)
	tt.Advance(hovercard.DefaultWarmDelay + 40*time.Millisecond)
	if scope.IsOpen() {
		t.Fatal("cooled scope opened at warm delay instead of full OpenDelay")
	}
}

func TestKeyboardFocusEscapeAndDescribedByWithoutFocusTheft(t *testing.T) {
	var scope hovercard.Scope
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Fill().Padding(24).Gap(16).AlignItems(ui.Start).Children(func() {
			c.Key("first")
			b1 := button.Button(c, "spec.md", button.Options{})
			hovercard.HoverCard(c, b1, hovercard.Options{
				ID:           "spec",
				Scope:        &scope,
				ReduceMotion: true,
			}, func() {
				hovercard.Summary(c, hovercard.SummaryOptions{
					Title:    "Overlay specification",
					Subtitle: "ui/hovercard/summary.go",
					Body:     "Read-only preview anchored to inline references.",
				})
			})

			c.Key("second")
			b2 := button.Button(c, "notes.md", button.Options{})
			hovercard.HoverCard(c, b2, hovercard.Options{
				ID:           "notes",
				Scope:        &scope,
				ReduceMotion: true,
			}, func() {
				hovercard.Summary(c, hovercard.SummaryOptions{
					Title: "Architecture notes",
					Body:  "Layer 2 composition over floating surface tokens.",
				})
			})
		})
	}, 640, 420)

	// Tab focuses first trigger and opens immediately without waiting for hover delay.
	tt.Key(0, ui.KeyTab)
	if scope.ActiveID() != "spec" {
		t.Fatalf("Tab focus did not immediately open first hover card: active=%q", scope.ActiveID())
	}
	firstInfo, ok := tt.AccessByRole(ui.RoleButton, "spec.md")
	if !ok || !firstInfo.Focused {
		t.Fatalf("expected spec.md trigger to retain keyboard focus: %+v", firstInfo)
	}
	if !strings.Contains(firstInfo.Description, "Overlay specification") || !strings.Contains(firstInfo.Description, "Read-only preview") {
		t.Fatalf("expected trigger Description to expose HoverCard copy via DescribedBy, got %q", firstInfo.Description)
	}

	// Pressing inside the read-only card must NOT steal keyboard focus away from the trigger.
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok {
		t.Fatal("missing tooltip access node")
	}
	tt.ClickAt(tip.Bounds.X+tip.Bounds.W/2, tip.Bounds.Y+tip.Bounds.H/2)
	firstInfo, _ = tt.AccessByRole(ui.RoleButton, "spec.md")
	if !firstInfo.Focused || scope.ActiveID() != "spec" {
		t.Fatalf("clicking inside read-only card stole focus or closed card: focused=%v active=%q", firstInfo.Focused, scope.ActiveID())
	}

	// Escape dismisses immediately and suppresses re-opening while focus stays on the trigger.
	tt.Key(0, ui.KeyEscape)
	if scope.IsOpen() {
		t.Fatal("Escape did not dismiss open hover card")
	}
	tt.Advance(time.Second)
	if scope.IsOpen() {
		t.Fatal("dismissed hover card reopened without focus/pointer re-entry")
	}

	// Tab advances directly to the second trigger (never trapping inside the card) and opens it.
	tt.Key(0, ui.KeyTab)
	if scope.ActiveID() != "notes" {
		t.Fatalf("expected Tab to focus second trigger and open its card, got %q", scope.ActiveID())
	}
	secondInfo, _ := tt.AccessByRole(ui.RoleButton, "notes.md")
	if !secondInfo.Focused {
		t.Fatal("second trigger did not receive focus on Tab")
	}
}

func TestTriggerPrimaryClickTouchContractAndPlacementEdgeFlip(t *testing.T) {
	clicks := 0
	var scope hovercard.Scope
	placements := []hovercard.Placement{
		hovercard.BottomStart,
		hovercard.Bottom,
		hovercard.BottomEnd,
		hovercard.TopStart,
		hovercard.Top,
		hovercard.TopEnd,
		hovercard.EndStart,
		hovercard.End,
		hovercard.StartStart,
		hovercard.Start,
	}
	activePlacement := hovercard.BottomStart

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(12).AlignItems(ui.End).Justify(ui.End).Children(func() {
			c.Key("nav-trigger")
			b := button.Button(c, "Open commit", button.Options{Style: button.Style{Variant: button.Primary, ReduceMotion: true}})
			b.OnClick(func() { clicks++ })
			hovercard.HoverCard(c, b, hovercard.Options{
				ID:           "commit",
				Scope:        &scope,
				Placement:    activePlacement,
				Width:        340,
				ReduceMotion: true,
			}, func() {
				hovercard.Summary(c, hovercard.SummaryOptions{
					Title:    "713dd05 · Reconcile catalog identities",
					Subtitle: "ui/hovercard/hovercard.go",
					Body:     "Preserves primary navigation and clamps card geometry inside narrow viewports.",
				})
			})
		})
	}, 320, 280)

	btn, _ := tt.AccessByRole(ui.RoleButton, "Open commit")
	bx, by := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2

	for _, p := range placements {
		activePlacement = p
		scope.Close()
		tt.Move(10, 10)
		tt.Move(bx, by)
		tt.Advance(hovercard.DefaultOpenDelay + 10*time.Millisecond)
		tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
		if !ok {
			t.Fatalf("placement %d failed to open", p)
		}
		if tip.Bounds.X < 11 || tip.Bounds.X+tip.Bounds.W > 309 || tip.Bounds.Y < 11 || tip.Bounds.Y+tip.Bounds.H > 269 {
			t.Fatalf("placement %d overflowed 320x280 viewport: bounds=%+v", p, tip.Bounds)
		}
	}

	// Clicking the trigger executes its primary OnClick handler unimpeded and dismisses the preview.
	tt.ClickAt(bx, by)
	if clicks != 1 {
		t.Fatalf("expected primary trigger click to fire once, got %d", clicks)
	}
	if scope.IsOpen() {
		t.Fatal("expected trigger click to dismiss floating preview")
	}

	// Touch-only devices (all pointers coarse and non-hover) never hijack taps or open on synthetic hover.
	tt.SetPreferences(ui.Preferences{NoHover: true, NoAnyHover: true, Pointer: ui.PointerCoarse, AnyPointer: ui.PointerCoarse})
	tt.Move(10, 10)
	tt.Move(bx, by)
	tt.Advance(time.Second)
	if scope.IsOpen() {
		t.Fatal("NoHover touch environment unexpectedly opened HoverCard on pointer hover")
	}
	tt.ClickAt(bx, by)
	if clicks != 2 {
		t.Fatalf("expected direct tap activation under NoHover, got clicks=%d", clicks)
	}

	// Non-coarse headless/remote-desktop environments reporting NoHover with PointerNone or PointerFine still open on mouse rest.
	tt.SetPreferences(ui.Preferences{NoHover: true, Pointer: ui.PointerNone})
	tt.Move(10, 10)
	tt.Move(bx, by)
	tt.Advance(hovercard.DefaultOpenDelay + 10*time.Millisecond)
	if !scope.IsOpen() {
		t.Fatal("non-coarse environment failed to open HoverCard on mouse rest")
	}
}

func TestScrollContainerDismissalInnerScrollWindowHiddenAndUnmount(t *testing.T) {
	var scope hovercard.Scope
	var outerScroll ui.ScrollState
	mounted := true

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Scroll(c).Fill().TrackScroll(&outerScroll).Padding(16).Gap(24).Children(func() {
			if mounted {
				c.Key("mounted-trigger")
				b := button.Button(c, "diagnostics.log", button.Options{Style: button.Style{ReduceMotion: true}})
				hovercard.HoverCard(c, b, hovercard.Options{
					ID:        "diag",
					Scope:     &scope,
					MaxHeight: 140,
				}, func() {
					for i := range 14 {
						c.Key(i)
						ui.Text(c, fmt.Sprintf("Line %02d · check passed in 12ms", i+1)).FontSize(13)
					}
				})
			}
			ui.Box(c).Size(200, 900)
		})
	}, 480, 320)

	tt.SetPreferences(ui.Preferences{ReduceMotion: true})

	btn, _ := tt.AccessByRole(ui.RoleButton, "diagnostics.log")
	bx, by := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
	tt.Move(bx, by)
	tt.Advance(hovercard.DefaultOpenDelay + 10*time.Millisecond)
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok {
		t.Fatal("expected diagnostics card open")
	}

	// Scrolling inside the bounded read-only card scrolls its content and keeps the card open.
	tx, ty := tip.Bounds.X+tip.Bounds.W/2, tip.Bounds.Y+tip.Bounds.H/2
	tt.Move(tx, ty)
	tt.Scroll(tx, ty, 0, 80)
	if !scope.IsOpen() {
		t.Fatal("scrolling inside scrollable HoverCard unexpectedly closed it")
	}

	// Scrolling the outer container so the trigger moves dismisses the open card cleanly.
	tt.Scroll(420, 280, 0, 120)
	tt.Frame()
	if scope.IsOpen() {
		t.Fatal("outer scroll moving the trigger did not dismiss HoverCard")
	}

	// Scroll back, reopen, then test WindowHidden and trigger unmount cleanup.
	outerScroll.Y = 0
	tt.Frame()
	btn, _ = tt.AccessByRole(ui.RoleButton, "diagnostics.log")
	bx, by = btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
	tt.Move(10, 300)
	tt.Move(bx, by)
	tt.Advance(hovercard.DefaultOpenDelay + 10*time.Millisecond)
	if scope.ActiveID() != "diag" {
		t.Fatalf("expected diag reopened, got %q", scope.ActiveID())
	}

	tt.SetWindowHidden(true)
	tt.Frame()
	if scope.IsOpen() || tt.FramePending() {
		t.Fatalf("hidden window kept card open or left pending frames: open=%v pending=%v", scope.IsOpen(), tt.FramePending())
	}
	tt.SetWindowHidden(false)
	tt.Move(10, 300)
	tt.Move(bx, by)
	tt.Advance(hovercard.DefaultOpenDelay + 10*time.Millisecond)
	if scope.ActiveID() != "diag" {
		t.Fatalf("expected diag reopened after unhide, got %q", scope.ActiveID())
	}

	mounted = false
	tt.Frame()
	if scope.IsOpen() || scope.ActiveID() != "" {
		t.Fatalf("unmounting trigger leaked Scope active state: open=%v id=%q", scope.IsOpen(), scope.ActiveID())
	}
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("unmounting trigger left overlay tooltip mounted")
	}
	if tt.FramePending() {
		t.Fatal("unmounted trigger left pending frame/timer")
	}
}

func TestMultiWindowAndMultiScopeIsolation(t *testing.T) {
	var scopeA, scopeB hovercard.Scope
	buildWindow := func(scope *hovercard.Scope, id string) *ui.Tester {
		return ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			c.Key(id)
			b := button.Button(c, id, button.Options{Style: button.Style{ReduceMotion: true}})
			hovercard.HoverCard(c, b, hovercard.Options{
				ID:           id,
				Scope:        scope,
				ReduceMotion: true,
			}, func() {
				hovercard.Summary(c, hovercard.SummaryOptions{Title: "Card " + id})
			})
		}, 360, 240)
	}

	winA := buildWindow(&scopeA, "win-a")
	winB := buildWindow(&scopeB, "win-b")

	winA.Key(0, ui.KeyTab)
	if scopeA.ActiveID() != "win-a" || scopeB.IsOpen() {
		t.Fatalf("opening winA affected winB: A=%q B=%q", scopeA.ActiveID(), scopeB.ActiveID())
	}
	winB.Key(0, ui.KeyTab)
	if scopeA.ActiveID() != "win-a" || scopeB.ActiveID() != "win-b" {
		t.Fatalf("independent windows interfered: A=%q B=%q", scopeA.ActiveID(), scopeB.ActiveID())
	}
	scopeA.Close()
	winA.Frame()
	if scopeA.IsOpen() || scopeB.ActiveID() != "win-b" {
		t.Fatalf("closing scopeA affected scopeB: A=%q B=%q", scopeA.ActiveID(), scopeB.ActiveID())
	}
}

func TestMotionMidCloseReversalAndWarmCrossfade(t *testing.T) {
	var scope hovercard.Scope
	reduce := false

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Gap(16).Padding(16).Children(func() {
			for _, id := range []string{"alpha", "beta"} {
				c.Key(id)
				b := button.Button(c, id, button.Options{})
				hovercard.HoverCard(c, b, hovercard.Options{
					ID:           id,
					Scope:        &scope,
					ReduceMotion: reduce,
				}, func() {
					hovercard.Summary(c, hovercard.SummaryOptions{
						Title: "Preview " + id,
						Body:  "Motion transition and mid-close reversal verification.",
					})
				})
			}
		})
	}, 520, 320)

	alphaBtn, _ := tt.AccessByRole(ui.RoleButton, "alpha")
	betaBtn, _ := tt.AccessByRole(ui.RoleButton, "beta")
	ax, ay := alphaBtn.Bounds.X+alphaBtn.Bounds.W/2, alphaBtn.Bounds.Y+alphaBtn.Bounds.H/2
	bx, by := betaBtn.Bounds.X+betaBtn.Bounds.W/2, betaBtn.Bounds.Y+betaBtn.Bounds.H/2

	// Cold open with normal motion schedules transition frames and settles cleanly.
	tt.Move(ax, ay)
	tt.Advance(hovercard.DefaultOpenDelay + 10*time.Millisecond)
	if scope.ActiveID() != "alpha" {
		t.Fatalf("expected alpha open, got %q", scope.ActiveID())
	}
	tt.Advance(220 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("open transition did not settle with zero idle animation loop")
	}

	// Pointer leaves briefly (< CloseDelay) and reverses back onto the trigger without closing or losing content.
	tt.Move(480, 280)
	tt.Advance(hovercard.DefaultCloseDelay / 2)
	tt.Move(ax, ay)
	tt.Advance(hovercard.DefaultCloseDelay * 2)
	if scope.ActiveID() != "alpha" || !tt.HasText("Preview alpha") {
		t.Fatalf("mid-close grace reversal dropped alpha card: active=%q", scope.ActiveID())
	}

	// Rapid switch to sibling uses immediate warm handoff (0ms), removes the prior card without double-card overlap, and settles cleanly.
	tt.Move(bx, by)
	if scope.ActiveID() != "beta" || !tt.HasText("Preview beta") {
		t.Fatalf("immediate warm handoff failed to switch to beta on Move: active=%q", scope.ActiveID())
	}
	if tt.HasText("Preview alpha") {
		t.Fatal("immediate warm handoff left prior card text visible concurrently (double-card ghosting)")
	}
	tt.Advance(10 * time.Millisecond)
	if scope.ActiveID() != "beta" || !tt.HasText("Preview beta") {
		t.Fatalf("warm handoff failed to switch to beta: active=%q", scope.ActiveID())
	}
	if tt.HasText("Preview alpha") {
		t.Fatal("warm handoff left prior card text visible concurrently (double-card ghosting)")
	}
	tt.Advance(200 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("warm handoff left pending frames after settling")
	}

	// Dismiss and verify ReduceMotion settles immediately without scheduling transition frames.
	tt.Move(480, 280)
	tt.Advance(hovercard.DefaultCloseDelay + 200*time.Millisecond)
	if scope.IsOpen() || tt.FramePending() {
		t.Fatalf("closed card leaked active state or animation frames: open=%v pending=%v", scope.IsOpen(), tt.FramePending())
	}

	reduce = true
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(hovercard.DefaultWarmWindow + 50*time.Millisecond)
	tt.Move(ax, ay)
	tt.Advance(hovercard.DefaultOpenDelay + 10*time.Millisecond)
	if scope.ActiveID() != "alpha" {
		t.Fatalf("expected alpha open under ReduceMotion, got %q", scope.ActiveID())
	}
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("ReduceMotion open scheduled extra animation frames")
	}
}

func TestPendingUnmountScopeSwitchAndOpenUnmountCallbacks(t *testing.T) {
	t.Run("PendingTriggerUnmountAndOpenUnmount", func(t *testing.T) {
		var scope hovercard.Scope
		var eventsA, eventsB []bool
		mountA := true
		mountB := true

		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Row(c).Padding(24).Gap(16).Children(func() {
				ui.Box(c.Key("slot-a")).Width(120).Height(36).Children(func() {
					if mountA {
						bA := button.Button(c, "trigger-a", button.Options{Style: button.Style{ReduceMotion: true}})
						hovercard.HoverCard(c, bA, hovercard.Options{
							ID:           "a",
							Scope:        &scope,
							ReduceMotion: true,
							OnOpenChange: func(open bool) { eventsA = append(eventsA, open) },
						}, func() {
							hovercard.Summary(c, hovercard.SummaryOptions{Title: "Card A"})
						})
					}
				})
				if mountB {
					c.Key("slot-b")
					bB := button.Button(c, "trigger-b", button.Options{Style: button.Style{ReduceMotion: true}})
					hovercard.HoverCard(c, bB, hovercard.Options{
						ID:           "b",
						Scope:        &scope,
						ReduceMotion: true,
						OnOpenChange: func(open bool) { eventsB = append(eventsB, open) },
					}, func() {
						hovercard.Summary(c, hovercard.SummaryOptions{Title: "Card B"})
					})
				}
			})
		}, 520, 300)

		btnA, _ := tt.AccessByRole(ui.RoleButton, "trigger-a")
		tt.Move(btnA.Bounds.X+btnA.Bounds.W/2, btnA.Bounds.Y+btnA.Bounds.H/2)
		tt.Advance(100 * time.Millisecond)
		if scope.IsOpen() || len(eventsA) != 0 {
			t.Fatalf("expected pending-only A before OpenDelay, got open=%v eventsA=%v", scope.IsOpen(), eventsA)
		}

		// Unmount pending trigger A, move pointer away, and advance past A's original cold-open due time.
		mountA = false
		tt.Frame()
		tt.Move(480, 260)
		tt.Advance(hovercard.DefaultOpenDelay)

		// Opening B via keyboard focus must fire OnOpenChange(true) once and never be preempted by stale A pending state.
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		if scope.ActiveID() != "b" {
			t.Fatalf("expected B active after pending A unmount, got %q", scope.ActiveID())
		}
		if len(eventsA) != 0 || !slices.Equal(eventsB, []bool{true}) {
			t.Fatalf("unexpected callback history after pending unmount: A=%v B=%v", eventsA, eventsB)
		}

		// Unmounting open trigger B releases Scope and delivers paired OnOpenChange(false).
		mountB = false
		tt.Frame()
		if scope.IsOpen() || scope.ActiveID() != "" {
			t.Fatalf("expected empty Scope after open B unmount, got open=%v id=%q", scope.IsOpen(), scope.ActiveID())
		}
		if !slices.Equal(eventsB, []bool{true, false}) {
			t.Fatalf("expected paired [true false] callbacks on open unmount, got %v", eventsB)
		}
	})

	t.Run("PendingScopeSwitchReleasesOldScope", func(t *testing.T) {
		var scope1, scope2 hovercard.Scope
		var eventsA, eventsB []bool
		aScope := &scope1

		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Row(c).Padding(24).Gap(16).Children(func() {
				c.Key("a")
				bA := button.Button(c, "switch-a", button.Options{Style: button.Style{ReduceMotion: true}})
				hovercard.HoverCard(c, bA, hovercard.Options{
					ID:           "a",
					Scope:        aScope,
					ReduceMotion: true,
					OnOpenChange: func(open bool) { eventsA = append(eventsA, open) },
				}, func() {
					hovercard.Summary(c, hovercard.SummaryOptions{Title: "Card A"})
				})

				c.Key("b")
				bB := button.Button(c, "stay-b", button.Options{Style: button.Style{ReduceMotion: true}})
				hovercard.HoverCard(c, bB, hovercard.Options{
					ID:           "b",
					Scope:        &scope1,
					ReduceMotion: true,
					OnOpenChange: func(open bool) { eventsB = append(eventsB, open) },
				}, func() {
					hovercard.Summary(c, hovercard.SummaryOptions{Title: "Card B"})
				})
			})
		}, 520, 300)

		btnA, _ := tt.AccessByRole(ui.RoleButton, "switch-a")
		tt.Move(btnA.Bounds.X+btnA.Bounds.W/2, btnA.Bounds.Y+btnA.Bounds.H/2)
		tt.Advance(100 * time.Millisecond)

		// Move A to scope2 while still pending, move pointer away, and advance past original due time.
		aScope = &scope2
		tt.Frame()
		tt.Move(480, 260)
		tt.Advance(hovercard.DefaultOpenDelay)

		// Focus B (second button) in scope1; stale pending token from A must not preempt B.
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		if scope1.ActiveID() != "b" || !slices.Equal(eventsB, []bool{true}) {
			t.Fatalf("stale pending after Scope switch corrupted scope1: active=%q eventsA=%v eventsB=%v", scope1.ActiveID(), eventsA, eventsB)
		}
	})
}

func TestKeyboardFocusAndPointerHoverHandoffWithoutScopeContention(t *testing.T) {
	for _, reverseOrder := range []bool{false, true} {
		name := "OrderAB"
		if reverseOrder {
			name = "OrderBA"
		}
		t.Run(name, func(t *testing.T) {
			var scope hovercard.Scope
			var eventsA, eventsB []bool

			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				buildA := func() {
					c.Key("a")
					bA := button.Button(c, "focus-a", button.Options{Style: button.Style{ReduceMotion: true}})
					hovercard.HoverCard(c, bA, hovercard.Options{
						ID:           "a",
						Scope:        &scope,
						ReduceMotion: true,
						OnOpenChange: func(open bool) { eventsA = append(eventsA, open) },
					}, func() {
						hovercard.Summary(c, hovercard.SummaryOptions{Title: "Preview A"})
					})
				}
				buildB := func() {
					c.Key("b")
					bB := button.Button(c, "hover-b", button.Options{Style: button.Style{ReduceMotion: true}})
					hovercard.HoverCard(c, bB, hovercard.Options{
						ID:           "b",
						Scope:        &scope,
						ReduceMotion: true,
						OnOpenChange: func(open bool) { eventsB = append(eventsB, open) },
					}, func() {
						hovercard.Summary(c, hovercard.SummaryOptions{Title: "Preview B"})
					})
				}
				ui.Row(c).Padding(24).Gap(20).Children(func() {
					if reverseOrder {
						buildB()
						buildA()
					} else {
						buildA()
						buildB()
					}
				})
			}, 560, 320)

			// Focus A via Tab so A opens immediately.
			tt.Key(0, ui.KeyTab)
			if reverseOrder {
				tt.Key(0, ui.KeyTab)
				eventsB = nil
			}
			if scope.ActiveID() != "a" || !slices.Equal(eventsA, []bool{true}) {
				t.Fatalf("expected A focused and open once, got active=%q eventsA=%v", scope.ActiveID(), eventsA)
			}

			// Keep keyboard focus on A while hovering sibling B across DefaultWarmDelay.
			btnB, _ := tt.AccessByRole(ui.RoleButton, "hover-b")
			bx, by := btnB.Bounds.X+btnB.Bounds.W/2, btnB.Bounds.Y+btnB.Bounds.H/2
			tt.Move(bx, by)
			tt.Advance(hovercard.DefaultWarmDelay + 10*time.Millisecond)
			tt.Frame()
			tt.Advance(120 * time.Millisecond)

			if scope.ActiveID() != "b" || !tt.HasText("Preview B") || tt.HasText("Preview A") {
				t.Fatalf("hovering B while A stayed focused failed to hold B: active=%q hasA=%v hasB=%v", scope.ActiveID(), tt.HasText("Preview A"), tt.HasText("Preview B"))
			}
			if !slices.Equal(eventsA, []bool{true, false}) || !slices.Equal(eventsB, []bool{true}) {
				t.Fatalf("expected single clean handoff A=[true false] B=[true], got A=%v B=%v", eventsA, eventsB)
			}

			// Leaving B with the pointer closes B cleanly without A reclaiming Scope from stale focus.
			tt.Move(520, 280)
			tt.Advance(hovercard.DefaultCloseDelay + 30*time.Millisecond)
			if scope.IsOpen() || scope.ActiveID() != "" {
				t.Fatalf("expected Scope closed after pointer left B, got open=%v id=%q", scope.IsOpen(), scope.ActiveID())
			}
			if !slices.Equal(eventsA, []bool{true, false}) || !slices.Equal(eventsB, []bool{true, false}) {
				t.Fatalf("unexpected callbacks after pointer leave: A=%v B=%v", eventsA, eventsB)
			}

			// Moving keyboard focus off A and back onto A re-enables immediate focus activation.
			if reverseOrder {
				tt.Key(ui.Shift, ui.KeyTab)
				tt.Key(0, ui.KeyTab)
			} else {
				tt.Key(0, ui.KeyTab)
				tt.Key(ui.Shift, ui.KeyTab)
			}
			if scope.ActiveID() != "a" || !slices.Equal(eventsA, []bool{true, false, true}) {
				t.Fatalf("expected focus re-entry on A to reopen A cleanly, got active=%q eventsA=%v", scope.ActiveID(), eventsA)
			}
		})
	}
}

func TestPendingSuccessorCancelledAtMaturityKeepsScopeConsistent(t *testing.T) {
	modes := []string{"disabled", "nil-content", "unmounted"}
	for _, reverseOrder := range []bool{false, true} {
		for _, mode := range modes {
			orderName := "AB"
			if reverseOrder {
				orderName = "BA"
			}
			t.Run(orderName+"_"+mode, func(t *testing.T) {
				var scope hovercard.Scope
				var eventsA, eventsB []bool
				cancelB := false

				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					buildA := func() {
						c.Key("a")
						bA := button.Button(c, "item-a", button.Options{Style: button.Style{ReduceMotion: true}})
						hovercard.HoverCard(c, bA, hovercard.Options{
							ID:           "a",
							Scope:        &scope,
							ReduceMotion: true,
							OnOpenChange: func(open bool) { eventsA = append(eventsA, open) },
						}, func() {
							hovercard.Summary(c, hovercard.SummaryOptions{Title: "Summary A"})
						})
					}
					buildB := func() {
						ui.Box(c.Key("slot-b")).Width(120).Height(36).Children(func() {
							if cancelB && mode == "unmounted" {
								return
							}
							bB := button.Button(c, "item-b", button.Options{Style: button.Style{ReduceMotion: true}})
							var content func()
							if !(cancelB && mode == "nil-content") {
								content = func() {
									hovercard.Summary(c, hovercard.SummaryOptions{Title: "Summary B"})
								}
							}
							hovercard.HoverCard(c, bB, hovercard.Options{
								ID:           "b",
								Scope:        &scope,
								WarmDelay:    60 * time.Millisecond,
								Disabled:     cancelB && mode == "disabled",
								ReduceMotion: true,
								OnOpenChange: func(open bool) { eventsB = append(eventsB, open) },
							}, content)
						})
					}
					ui.Row(c).Padding(24).Gap(20).Children(func() {
						if reverseOrder {
							buildB()
							buildA()
						} else {
							buildA()
							buildB()
						}
					})
				}, 560, 320)

				btnA, _ := tt.AccessByRole(ui.RoleButton, "item-a")
				btnB, _ := tt.AccessByRole(ui.RoleButton, "item-b")
				tt.Move(btnA.Bounds.X+btnA.Bounds.W/2, btnA.Bounds.Y+btnA.Bounds.H/2)
				tt.Advance(hovercard.DefaultOpenDelay + 10*time.Millisecond)
				if scope.ActiveID() != "a" {
					t.Fatalf("expected A open initially, got %q", scope.ActiveID())
				}

				// Move pointer to B to arm warm pending handoff, then cancel B right before maturity.
				const warmDelay = 60 * time.Millisecond
				tt.Move(btnB.Bounds.X+btnB.Bounds.W/2, btnB.Bounds.Y+btnB.Bounds.H/2)
				tt.Advance(warmDelay / 2)
				cancelB = true
				tt.Advance(warmDelay)

				_, hasTip := tt.AccessByRole(ui.RoleTooltip, "")
				if hasTip != scope.IsOpen() {
					t.Fatalf("Scope.IsOpen()=%v ActiveID=%q out of sync with visible tooltip=%v (eventsA=%v eventsB=%v)", scope.IsOpen(), scope.ActiveID(), hasTip, eventsA, eventsB)
				}
				if !hasTip && scope.ActiveID() != "" {
					t.Fatalf("orphan ActiveID=%q with no visible tooltip", scope.ActiveID())
				}
				if len(eventsB) != 0 {
					t.Fatalf("cancelled pending successor B should never emit OnOpenChange, got %v", eventsB)
				}

				// Advance past CloseDelay to ensure everything settles cleanly with zero orphan state.
				tt.Advance(hovercard.DefaultCloseDelay + 50*time.Millisecond)
				_, hasTip = tt.AccessByRole(ui.RoleTooltip, "")
				if hasTip || scope.IsOpen() || scope.ActiveID() != "" {
					t.Fatalf("expected settled empty Scope, got tip=%v open=%v id=%q", hasTip, scope.IsOpen(), scope.ActiveID())
				}
				if !slices.Equal(eventsA, []bool{true, false}) {
					t.Fatalf("expected A callbacks [true false], got %v", eventsA)
				}
			})
		}
	}
}

func TestTinyViewportsObeyTwelveDIPEdgeMargins(t *testing.T) {
	viewports := []struct {
		w, h int
	}{
		{140, 180},
		{240, 100},
		{136, 92},
	}
	placements := []hovercard.Placement{
		hovercard.BottomStart,
		hovercard.Bottom,
		hovercard.BottomEnd,
		hovercard.TopStart,
		hovercard.Top,
		hovercard.TopEnd,
		hovercard.EndStart,
		hovercard.End,
		hovercard.StartStart,
		hovercard.Start,
	}

	for _, vp := range viewports {
		for _, pl := range placements {
			t.Run(fmt.Sprintf("%dx%d_p%d", vp.w, vp.h, pl), func(t *testing.T) {
				var scope hovercard.Scope
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					ui.Column(c).Fill().Padding(10).AlignItems(ui.Start).Children(func() {
						c.Key("tiny-trigger")
						b := button.Button(c, "ref", button.Options{
							Style: button.Style{Size: button.Small, ReduceMotion: true},
						})
						hovercard.HoverCard(c, b, hovercard.Options{
							ID:           "tiny",
							Scope:        &scope,
							Placement:    pl,
							ReduceMotion: true,
						}, func() {
							hovercard.Summary(c, hovercard.SummaryOptions{
								Title:    "Compact viewport check",
								Subtitle: "ui/hovercard/hovercard.go",
								Body:     "Verifies 12 DIP edge margins on both width-constrained and height-constrained windows.",
							})
						})
					})
				}, vp.w, vp.h)

				tt.Key(0, ui.KeyTab)
				tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
				if !ok {
					t.Fatal("expected tooltip mounted")
				}
				const eps = 0.5
				maxRight := float32(vp.w) - 12 + eps
				maxBottom := float32(vp.h) - 12 + eps
				if tip.Bounds.W <= 0 || tip.Bounds.H <= 0 {
					t.Fatalf("non-positive tooltip size: %+v", tip.Bounds)
				}
				if tip.Bounds.X < 12-eps || tip.Bounds.X+tip.Bounds.W > maxRight || tip.Bounds.Y < 12-eps || tip.Bounds.Y+tip.Bounds.H > maxBottom {
					t.Fatalf("tooltip %+v violated 12 DIP margin inside %dx%d viewport", tip.Bounds, vp.w, vp.h)
				}
			})
		}
	}

	// Degenerate < 24 DIP viewport must never panic or pass negative dimensions.
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		c.Key("deg")
		b := button.Button(c, "x", button.Options{Style: button.Style{Size: button.Small, ReduceMotion: true}})
		hovercard.HoverCard(c, b, hovercard.Options{ID: "deg", ReduceMotion: true}, func() {
			hovercard.Summary(c, hovercard.SummaryOptions{Title: "Degenerate"})
		})
	}, 18, 18)
	tt.Key(0, ui.KeyTab)
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || tip.Bounds.W <= 0 || tip.Bounds.H <= 0 {
		t.Fatalf("expected non-negative tooltip in degenerate 18x18 window, got ok=%v bounds=%+v", ok, tip.Bounds)
	}
}

func TestNarrowHoverCardKeepsNativeGapAndLogicalPlacement(t *testing.T) {
	const w, h = 220, 148
	for _, tc := range []struct {
		name      string
		direction ui.Direction
		x         float32
		y         float32
		width     float32
		side      string
	}{
		{"LTR end", ui.LeftToRight, 24, 30, 90, "right"},
		{"LTR flips end", ui.LeftToRight, 152, 30, 90, "left"},
		{"RTL end", ui.RightToLeft, 152, 30, 90, "left"},
		{"RTL flips end", ui.RightToLeft, 24, 30, 90, "right"},
		{"RTL falls back above", ui.RightToLeft, 90, 100, 150, "above"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			y := tc.y
			tt := ui.NewTester(func(c *ui.Context) {
				anchor := ui.Button(c, "Ref").Absolute().Left(tc.x).Top(y).Size(44, 24)
				hovercard.HoverCard(c, anchor, hovercard.Options{
					Label: "Preview", Placement: hovercard.EndStart, Width: tc.width, ReduceMotion: true,
				}, func() {
					ui.Text(c, "First preview line")
					ui.Box(c).Height(300)
				})
			}, w, h)
			tt.SetDirection(tc.direction)
			tt.Key(0, ui.KeyTab)
			if tc.side == "above" {
				// Reflow the trigger while the card is open. Placement and
				// sizing must use the same current-frame bounds.
				y -= 10
				tt.Frame()
			}
			tip, ok := tt.AccessByRole(ui.RoleTooltip, "Preview")
			anchor, anchorOK := tt.AccessByRole(ui.RoleButton, "Ref")
			if !ok || !anchorOK {
				t.Fatal("missing preview or trigger")
			}
			a := anchor.Bounds
			r := tip.Bounds
			if r.X < 12 || r.X+r.W > w-12 || r.Y < 12 || r.Y+r.H > h-12 || r.H <= 0 || r.W != tc.width {
				t.Fatalf("preview outside the available window: %+v", r)
			}
			const gap = 6
			onSide := false
			switch tc.side {
			case "left":
				onSide = r.X+r.W == a.X-gap
			case "right":
				onSide = r.X == a.X+a.W+gap
			case "above":
				onSide = r.Y+r.H == a.Y-gap
			}
			if !onSide {
				t.Fatalf("expected preview %s of trigger with a %d DIP gap: preview=%+v trigger=%+v", tc.side, gap, r, a)
			}
			before, beforeOK := tt.Find("First preview line")
			tt.Scroll(r.X+r.W/2, r.Y+r.H/2, 0, 100)
			after, afterOK := tt.Find("First preview line")
			if !beforeOK || !afterOK || after.Y >= before.Y {
				t.Fatalf("overflowing preview did not scroll: before=%+v after=%+v", before, after)
			}
		})
	}
}

func TestHybridTouchWithFinePointerSupportsHoverWhilePureTouchSkips(t *testing.T) {
	clicks := 0
	var scope hovercard.Scope
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(24).Children(func() {
			c.Key("hybrid-trigger")
			b := button.Button(c, "session.go", button.Options{Style: button.Style{ReduceMotion: true}})
			b.OnClick(func() { clicks++ })
			hovercard.HoverCard(c, b, hovercard.Options{
				ID:           "hybrid",
				Scope:        &scope,
				ReduceMotion: true,
			}, func() {
				hovercard.Summary(c, hovercard.SummaryOptions{Title: "Hybrid input preview"})
			})
		})
	}, 420, 260)

	btn, _ := tt.AccessByRole(ui.RoleButton, "session.go")
	bx, by := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2

	// Some platforms report hover capability without primary pointer accuracy.
	tt.SetPreferences(ui.Preferences{NoAnyHover: true})
	tt.Move(bx, by)
	tt.Advance(time.Second)
	if scope.IsOpen() {
		t.Fatal("NoAnyHover with unspecified pointer accuracy opened the preview")
	}
	tt.Move(380, 220)

	// Pure touch device (all pointers coarse and non-hover) skips hover and activates tap directly.
	tt.SetPreferences(ui.Preferences{
		NoHover:    true,
		NoAnyHover: true,
		Pointer:    ui.PointerCoarse,
		AnyPointer: ui.PointerCoarse,
	})
	tt.Move(bx, by)
	tt.Advance(time.Second)
	if scope.IsOpen() {
		t.Fatal("pure touch device unexpectedly opened HoverCard on hover")
	}
	tt.ClickAt(bx, by)
	if clicks != 1 {
		t.Fatalf("expected pure touch tap to fire OnClick once, got %d", clicks)
	}

	// Hybrid touch-primary device with an attached fine mouse/trackpad opens on hover and preserves click.
	tt.SetPreferences(ui.Preferences{
		NoHover:    true,
		NoAnyHover: false,
		Pointer:    ui.PointerCoarse,
		AnyPointer: ui.PointerFine,
	})
	tt.Move(380, 220)
	tt.Move(bx, by)
	tt.Advance(hovercard.DefaultOpenDelay + 10*time.Millisecond)
	if scope.ActiveID() != "hybrid" {
		t.Fatalf("hybrid touch+mouse device failed to open HoverCard on hover: active=%q", scope.ActiveID())
	}
	tt.ClickAt(bx, by)
	if clicks != 2 || scope.IsOpen() {
		t.Fatalf("expected click on hybrid device to trigger action and close preview: clicks=%d open=%v", clicks, scope.IsOpen())
	}
}

func TestMountedPreviewKeepsOpaqueFaceAndNormalFade(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceLight, HighContrast: true},
		{Mode: theme.AppearanceDark, HighContrast: true},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s/highContrast=%t", options.Mode, options.HighContrast), func(t *testing.T) {
			options.PanelMaterial = theme.PanelTranslucent
			app := theme.NewAppearance(options)
			tok := app.Tokens()
			backdrop := color.RGBA{R: 95, G: 126, B: 152, A: 255}
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Background(ui.RGB(backdrop.R, backdrop.G, backdrop.B)).Padding(24).Children(func() {
					anchor := ui.Button(c.Key("ref"), "reference")
					hovercard.HoverCard(c, anchor, hovercard.Options{OpenDelay: -1, Label: "Preview"},
						func() { ui.Box(c).Size(80, 40) })
				})
			}, 500, 320)
			moveToHoverTrigger(t, tt, "reference")
			tt.Advance(time.Second)
			panel, ok := tt.AccessByRole(ui.RoleTooltip, "Preview")
			if !ok {
				t.Fatal("missing preview")
			}
			x, y := int(panel.Bounds.X+panel.Bounds.W/2), int(panel.Bounds.Y+panel.Bounds.H/2)
			img := tt.Image()
			face := img.RGBAAt(x, y)
			overlay := tok.Surface.Overlay
			want := color.RGBA{R: overlay.R, G: overlay.G, B: overlay.B, A: 255}
			outside := img.RGBAAt(x, int(panel.Bounds.Y+panel.Bounds.H)+6)
			if options.Mode == theme.AppearanceBlack {
				want = color.RGBA{A: 255}
				if outside != backdrop {
					t.Errorf("OLED shadow outside preview = %v, want backdrop %v", outside, backdrop)
				}
			} else if outside == backdrop {
				t.Error("Light/Dark preview did not cast an elevation shadow")
			}
			if face != want {
				t.Fatalf("opaque face = %v, want %v", face, want)
			}
			if options.HighContrast {
				edge := tok.Border.Floating
				if tok.Mode == theme.AppearanceBlack {
					edge = tok.OLEDFrameBorder(theme.OLEDFrameRest)
				}
				want := color.RGBA{R: edge.R, G: edge.G, B: edge.B, A: 255}
				if got := img.RGBAAt(int(panel.Bounds.X), y); got != want {
					t.Errorf("high-contrast perimeter = %v, want %v", got, want)
				}
			}
			tt.Move(490, 310)
			tt.Advance(hovercard.DefaultCloseDelay + 55*time.Millisecond)
			fading := tt.Image().RGBAAt(x, y)
			tt.Advance(120 * time.Millisecond)
			page := tt.Image().RGBAAt(x, y)
			if fading == face || fading == page || page != backdrop {
				t.Fatalf("mounted exit: face=%v fading=%v page=%v", face, fading, page)
			}
		})
	}
}

func TestHoverCardFloatingPerimeterAndIconWellAppearance(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Background(tok.Surface.Base).Padding(24).Children(func() {
					anchor := ui.Button(c.Key("ref"), "router.go")
					hovercard.HoverCard(c, anchor, hovercard.Options{
						OpenDelay:    -1,
						ReduceMotion: true,

						Label: "Router preview",
					}, func() {
						hovercard.Summary(c, hovercard.SummaryOptions{
							Icon:      icons.Must("file-code"),
							IconColor: tok.Brand.Primary,
							Title:     "HTTP Router",
							Subtitle:  "internal/http/router.go",
							Monospace: true,
							Body:      "Routes requests across middleware groups.",
						})
					})
				})
			}, 520, 360)
			moveToHoverTrigger(t, tt, "router.go")
			tt.Advance(time.Second)

			panel, ok := tt.AccessByRole(ui.RoleTooltip, "Router preview")
			if !ok {
				t.Fatal("missing preview panel")
			}
			img := tt.Image()
			b := panel.Bounds
			topEdge := img.RGBAAt(int(b.X+b.W/2), int(b.Y))
			topSheen := img.RGBAAt(int(b.X+b.W/2), int(b.Y+1))
			// Icon well sits at padX=16, padY=16 inside the 1-DIP border -> (b.X+17, b.Y+17) size 36x36.
			wellTopEdge := img.RGBAAt(int(b.X+17+18), int(b.Y+17))
			wellFill := img.RGBAAt(int(b.X+17+18), int(b.Y+17+4))

			switch mode {
			case theme.AppearanceDark:
				wantEdge := color.RGBA{R: 0x50, G: 0x50, B: 0x4b, A: 255}
				if topEdge != wantEdge {
					t.Errorf("dark top border = #%02x%02x%02x, want #%02x%02x%02x", topEdge.R, topEdge.G, topEdge.B, wantEdge.R, wantEdge.G, wantEdge.B)
				}
				// 1-DIP top inner highlight must sit visibly brighter than #2a2a27 face.
				if topSheen.R <= 0x2a || topSheen.G <= 0x2a || topSheen.B <= 0x27 {
					t.Errorf("dark top inner highlight = #%02x%02x%02x, want brighter than #2a2a27 face", topSheen.R, topSheen.G, topSheen.B)
				}
				if wellFill.R <= wellFill.B+8 {
					t.Errorf("dark icon well lost warm brand tint: #%02x%02x%02x", wellFill.R, wellFill.G, wellFill.B)
				}
			case theme.AppearanceBlack:
				edge := app.Tokens().OLEDFrameBorder(theme.OLEDFrameRest)
				wantEdge := color.RGBA{R: edge.R, G: edge.G, B: edge.B, A: 255}
				if topEdge != wantEdge {
					t.Errorf("OLED top border = #%02x%02x%02x, want #%02x%02x%02x", topEdge.R, topEdge.G, topEdge.B, wantEdge.R, wantEdge.G, wantEdge.B)
				}
				// OLED icon well must keep subtle warm clay fill (#23130e) and quiet rim (#4a291e),
				// never pure black interior with glaring bright #dd8568 stroke.
				if wellFill.R < 20 || wellFill.R > 55 || wellFill.R <= wellFill.B {
					t.Errorf("OLED icon well fill = #%02x%02x%02x, want subtle warm dark tint near #23130e", wellFill.R, wellFill.G, wellFill.B)
				}
				if wellTopEdge.R > 110 || wellTopEdge.R <= wellFill.R {
					t.Errorf("OLED icon well border = #%02x%02x%02x, want restrained dark clay rim near #4a291e (not bright neon)", wellTopEdge.R, wellTopEdge.G, wellTopEdge.B)
				}
			default:
				// Light mode: floating card casts shadow below its bottom edge and keeps warm icon well tint.
				below := img.RGBAAt(int(b.X+b.W/2), int(b.Y+b.H+6))
				basePx := color.RGBA{R: tok.Surface.Base.R, G: tok.Surface.Base.G, B: tok.Surface.Base.B, A: 255}
				if below == basePx {
					t.Error("light floating preview did not cast elevation shadow over Base backdrop")
				}
				if wellFill.R <= wellFill.B {
					t.Errorf("light icon well lost warm brand tint: #%02x%02x%02x", wellFill.R, wellFill.G, wellFill.B)
				}
			}
		})
	}
}

func TestHoverTimingAlignedWithQuotaPoolAndImmediateWarmSwitch(t *testing.T) {
	if hovercard.DefaultOpenDelay != 160*time.Millisecond {
		t.Fatalf("DefaultOpenDelay = %v, want 160ms", hovercard.DefaultOpenDelay)
	}
	if hovercard.DefaultCloseDelay != 150*time.Millisecond {
		t.Fatalf("DefaultCloseDelay = %v, want 150ms", hovercard.DefaultCloseDelay)
	}
	if hovercard.DefaultWarmDelay != 0 {
		t.Fatalf("DefaultWarmDelay = %v, want 0 (immediate warm switch)", hovercard.DefaultWarmDelay)
	}

	// Verify immediate warm handoff in both forward and reverse build orders with normal motion enabled.
	var scope hovercard.Scope
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Row(c).Fill().Padding(24).Gap(16).AlignItems(ui.Start).Children(func() {
			for _, name := range []string{"first", "second"} {
				c.Key(name)
				b := button.Button(c, name, button.Options{})
				hovercard.HoverCard(c, b, hovercard.Options{
					ID:    name,
					Scope: &scope,
				}, func() {
					hovercard.Summary(c, hovercard.SummaryOptions{Title: "Card " + name})
				})
			}
		})
	}, 520, 320)

	moveToHoverTrigger(t, tt, "first")
	tt.Advance(hovercard.DefaultOpenDelay + 5*time.Millisecond)
	if scope.ActiveID() != "first" || !tt.HasText("Card first") {
		t.Fatalf("expected first open after 160ms, got active=%q", scope.ActiveID())
	}

	// Forward immediate switch (first -> second) with zero extra Advance.
	moveToHoverTrigger(t, tt, "second")
	if scope.ActiveID() != "second" || !tt.HasText("Card second") || tt.HasText("Card first") {
		t.Fatalf("forward immediate switch failed: active=%q hasFirst=%v hasSecond=%v", scope.ActiveID(), tt.HasText("Card first"), tt.HasText("Card second"))
	}

	// Reverse immediate switch (second -> first, earlier sibling in build order) with zero extra Advance.
	moveToHoverTrigger(t, tt, "first")
	if scope.ActiveID() != "first" || !tt.HasText("Card first") || tt.HasText("Card second") {
		t.Fatalf("reverse immediate switch failed: active=%q hasFirst=%v hasSecond=%v", scope.ActiveID(), tt.HasText("Card first"), tt.HasText("Card second"))
	}

	// Leaving trigger starts 150ms leave grace followed by 110ms fade-out, settling with zero pending frames.
	tt.Move(480, 290)
	tt.Advance(hovercard.DefaultCloseDelay + 150*time.Millisecond)
	if scope.IsOpen() || tt.FramePending() {
		t.Fatalf("expected closed idle state after close grace + exit fade, got open=%v pending=%v", scope.IsOpen(), tt.FramePending())
	}
}

func TestWarmSwitchDuringPriorExitFadeNeverGhosts(t *testing.T) {
	for _, reverseOrder := range []bool{false, true} {
		for _, afterClose := range []time.Duration{16 * time.Millisecond, 55 * time.Millisecond} {
			name := fmt.Sprintf("reverse=%v/afterClose=%dms", reverseOrder, afterClose/time.Millisecond)
			t.Run(name, func(t *testing.T) {
				var scope hovercard.Scope
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, app)
					buildA := func() {
						c.Key("a")
						b := button.Button(c, "item-a", button.Options{})
						hovercard.HoverCard(c, b, hovercard.Options{
							ID:    "a",
							Scope: &scope,
							Width: 180,
						}, func() {
							hovercard.Summary(c, hovercard.SummaryOptions{Title: "Preview A", Body: "First card body"})
						})
					}
					buildB := func() {
						c.Key("b")
						b := button.Button(c, "item-b", button.Options{})
						hovercard.HoverCard(c, b, hovercard.Options{
							ID:    "b",
							Scope: &scope,
							Width: 180,
						}, func() {
							hovercard.Summary(c, hovercard.SummaryOptions{Title: "Preview B", Body: "Second card body"})
						})
					}
					ui.Row(c).Fill().Padding(24).Gap(220).AlignItems(ui.Start).Background(app.Theme.Background).Children(func() {
						if reverseOrder {
							buildB()
							buildA()
						} else {
							buildA()
							buildB()
						}
					})
				}, 680, 360)

				baseImg := tt.Image()
				btnA, _ := tt.AccessByRole(ui.RoleButton, "item-a")
				btnB, _ := tt.AccessByRole(ui.RoleButton, "item-b")

				// Open A and settle so we capture A's exact panel geometry.
				tt.Move(btnA.Bounds.X+btnA.Bounds.W/2, btnA.Bounds.Y+btnA.Bounds.H/2)
				tt.Advance(hovercard.DefaultOpenDelay + 200*time.Millisecond)
				tipA, ok := tt.AccessByRole(ui.RoleTooltip, "")
				if !ok || scope.ActiveID() != "a" {
					t.Fatalf("setup: expected card A open, ok=%v active=%q", ok, scope.ActiveID())
				}
				probeX := int(tipA.Bounds.X + tipA.Bounds.W/2)
				probeY := int(tipA.Bounds.Y + tipA.Bounds.H/2)
				bgPix := color.NRGBAModel.Convert(baseImg.At(probeX, probeY)).(color.NRGBA)
				openPix := color.NRGBAModel.Convert(tt.Image().At(probeX, probeY)).(color.NRGBA)
				if openPix == bgPix {
					t.Fatalf("setup: probe pixel (%d,%d) inside card A did not change from background %+v", probeX, probeY, bgPix)
				}

				// Leave A so close grace expires and A enters its 110ms exit fade.
				tt.Move(640, 330)
				tt.Advance(hovercard.DefaultCloseDelay + afterClose)
				if scope.IsOpen() {
					t.Fatalf("setup: expected A closed after leave grace, active=%q", scope.ActiveID())
				}

				// Enter B while A is still mid-exit fade: B opens immediately and A's exit layer must vanish with zero ghosting.
				tt.Move(btnB.Bounds.X+btnB.Bounds.W/2, btnB.Bounds.Y+btnB.Bounds.H/2)
				tt.Frame()
				if scope.ActiveID() != "b" {
					t.Fatalf("expected immediate warm open of B, got active=%q", scope.ActiveID())
				}
				img := tt.Image()
				gotA := color.NRGBAModel.Convert(img.At(probeX, probeY)).(color.NRGBA)
				if gotA != bgPix {
					t.Fatalf("card A ghosted at (%d,%d) after B opened: got %+v, want background %+v", probeX, probeY, gotA, bgPix)
				}
			})
		}
	}
}

func TestWarmHandoffNormalExitUsesFull110msFade(t *testing.T) {
	var scope hovercard.Scope
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Row(c).Fill().Padding(24).Gap(220).AlignItems(ui.Start).Background(app.Theme.Background).Children(func() {
			for _, name := range []string{"first", "second"} {
				c.Key(name)
				b := button.Button(c, name, button.Options{})
				hovercard.HoverCard(c, b, hovercard.Options{
					ID:    name,
					Scope: &scope,
					Width: 180,
				}, func() {
					hovercard.Summary(c, hovercard.SummaryOptions{Title: "Card " + name, Body: "Exit timing probe"})
				})
			}
		})
	}, 680, 360)

	baseImg := tt.Image()
	moveToHoverTrigger(t, tt, "first")
	tt.Advance(hovercard.DefaultOpenDelay + 200*time.Millisecond)
	moveToHoverTrigger(t, tt, "second")
	tt.Advance(140 * time.Millisecond)

	tipB, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || scope.ActiveID() != "second" {
		t.Fatalf("setup: expected second card open, ok=%v active=%q", ok, scope.ActiveID())
	}
	probeX := int(tipB.Bounds.X + tipB.Bounds.W/2)
	probeY := int(tipB.Bounds.Y + tipB.Bounds.H/2)
	bgPix := color.NRGBAModel.Convert(baseImg.At(probeX, probeY)).(color.NRGBA)

	// Leave card B: after 100ms close grace + 95ms fade (past old 90ms warmExit, before 110ms), B must still be fading.
	tt.Move(640, 330)
	tt.Advance(hovercard.DefaultCloseDelay + 95*time.Millisecond)
	midPix := color.NRGBAModel.Convert(tt.Image().At(probeX, probeY)).(color.NRGBA)
	if midPix == bgPix {
		t.Fatalf("warm-switched card finished exiting before 110ms (already background %+v at +95ms)", bgPix)
	}

	// Past 110ms fade, background must be restored with zero pending frames.
	tt.Advance(40 * time.Millisecond)
	endPix := color.NRGBAModel.Convert(tt.Image().At(probeX, probeY)).(color.NRGBA)
	if endPix != bgPix {
		t.Fatalf("warm-switched card did not finish exiting after 110ms: got %+v, want %+v", endPix, bgPix)
	}
	if tt.FramePending() {
		t.Fatal("warm-switched card left pending frames after 110ms exit fade")
	}
}

func TestHoverCardNonFiniteOptionsUseDefaults(t *testing.T) {
	var value float32
	tt := ui.NewTester(func(c *ui.Context) {
		anchor := ui.Button(c, "Reference").Absolute().Top(40).Left(60).Size(90, 28)
		hovercard.HoverCard(c, anchor, hovercard.Options{
			Label: "Preview", Width: value, MaxHeight: value, Offset: value, ReduceMotion: true,
		}, func() { ui.Box(c).Height(640) })
	}, 700, 650)
	tt.Key(0, ui.KeyTab)
	want, ok := tt.AccessByRole(ui.RoleTooltip, "Preview")
	if !ok || want.Bounds.W != 320 {
		t.Fatalf("default preview did not open at 320 DIP: %+v", want)
	}
	for _, invalid := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		value = float32(invalid)
		tt.Frame()
		got, ok := tt.AccessByRole(ui.RoleTooltip, "Preview")
		if !ok || got.Bounds != want.Bounds {
			t.Fatalf("options %v: got %+v, want %+v", value, got.Bounds, want.Bounds)
		}
	}
}

func TestHoverCardTooltipDelayScalingAndAntiFlickerFloor(t *testing.T) {
	cases := []struct {
		name         string
		tooltipDelay time.Duration
		openDelay    time.Duration
		before       time.Duration
		after        time.Duration
	}{
		{name: "brisk-300ms", tooltipDelay: 300 * time.Millisecond, before: 60 * time.Millisecond, after: 30 * time.Millisecond},
		{name: "calm-1000ms", tooltipDelay: 1000 * time.Millisecond, before: 240 * time.Millisecond, after: 40 * time.Millisecond},
		{name: "negative-anti-flicker-floor", tooltipDelay: -1, before: 60 * time.Millisecond, after: 30 * time.Millisecond},
		{name: "explicit-immediate-open", tooltipDelay: 1000 * time.Millisecond, openDelay: -1, before: 0, after: time.Millisecond},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			app.Theme.TooltipDelay = tc.tooltipDelay
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(24).Children(func() {
					c.Key("trigger")
					b := button.Button(c, "delay-target", button.Options{})
					hovercard.HoverCard(c, b, hovercard.Options{
						ID:           "delay-card",
						OpenDelay:    tc.openDelay,
						ReduceMotion: true,
					}, func() {
						hovercard.Summary(c, hovercard.SummaryOptions{
							Title: "Scaled preview",
							Body:  "Checks tooltip delay scaling and floor behavior.",
						})
					})
				})
			}, 640, 360)

			info, ok := tt.AccessByRole(ui.RoleButton, "delay-target")
			if !ok {
				t.Fatal("missing trigger button")
			}
			tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
			if tc.before > 0 {
				tt.Advance(tc.before)
				if _, open := tt.AccessByRole(ui.RoleTooltip, ""); open {
					t.Fatalf("opened early at %v for tooltipDelay=%v", tc.before, tc.tooltipDelay)
				}
			}
			tt.Advance(tc.after)
			if _, open := tt.AccessByRole(ui.RoleTooltip, ""); !open {
				t.Fatalf("did not open after %v for tooltipDelay=%v openDelay=%v", tc.before+tc.after, tc.tooltipDelay, tc.openDelay)
			}
		})
	}
}

func BenchmarkClosedRows(b *testing.B) {
	var scope hovercard.Scope
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			for i := range 100 {
				anchor := ui.Box(c.Key(i)).Size(20, 20)
				hovercard.HoverCard(c, anchor, hovercard.Options{Scope: &scope}, func() {})
			}
		})
	}, 400, 300)
	for b.Loop() {
		tt.Frame()
	}
}

func TestHoverCardZeroPlacementDefaultsToBottomStart(t *testing.T) {
	openBounds := func(placement hovercard.Placement) ui.Rect {
		t.Helper()
		var scope hovercard.Scope
		var cardBounds ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(24).Children(func() {
				c.Key("trigger")
				b := button.Button(c, "Inspect", button.Options{Style: button.Style{ReduceMotion: true}})
				el := hovercard.HoverCard(c, b, hovercard.Options{
					ID:           "default-placement",
					Scope:        &scope,
					Placement:    placement,
					ReduceMotion: true,
				}, func() {
					ui.Text(c, "Preview body")
				})
				if el.Valid() {
					cardBounds = el.Bounds()
				}
			})
		}, 640, 420)
		btn, ok := tt.AccessByRole(ui.RoleButton, "Inspect")
		if !ok {
			t.Fatal("missing Inspect trigger")
		}
		tt.Move(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
		tt.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
		tt.Frame()
		if cardBounds.W <= 0 || cardBounds.Y < btn.Bounds.Y+btn.Bounds.H {
			t.Fatalf("expected hovercard below trigger=%+v, got card=%+v", btn.Bounds, cardBounds)
		}
		return cardBounds
	}

	autoBounds := openBounds(hovercard.PlacementAuto)
	bottomStartBounds := openBounds(hovercard.BottomStart)
	if autoBounds != bottomStartBounds {
		t.Fatalf("zero PlacementAuto bounds %+v != explicit BottomStart bounds %+v", autoBounds, bottomStartBounds)
	}
}
