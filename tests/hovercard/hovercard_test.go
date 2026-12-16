package hovercard_test

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoverOpenDelayAndEarlyLeaveCancel(t *testing.T) {
	var events []bool
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)), s.Padding(24)).Children(func() {
			b := ui.Button("router.go").Key("trigger")
			hovercard.HoverCard(b, hovercard.Options{
				ID:           "router",
				OnOpenChange: func(open bool) { events = append(events, open) },
			}, func() {
				hovercard.Summary(hovercard.SummaryOptions{
					Icon:      icons.Must("file-code"),
					Title:     prop.Str("router.go"),
					Subtitle:  prop.Str("internal/http/router.go"),
					Monospace: true,
					Body:      prop.Str("Mounts health, static asset, and session dispatch routes."),
				})
			})
		})
	}, testkit.WithSize(640, 420), testkit.WithMode(theme.AppearanceLight))

	info := h.MustAccessByRole(ui.RoleButton, "router.go")
	cx, cy := info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2

	// Leaving before DefaultOpenDelay cancels opening and leaves no pending frame loop.
	h.MoveTo(ui.Point{X: cx, Y: cy})
	h.Advance(hovercard.DefaultOpenDelay / 2)
	if _, open := h.AccessByRole(ui.RoleTooltip, ""); open {
		t.Fatal("hover card opened before DefaultOpenDelay")
	}
	h.MoveTo(ui.Point{X: 600, Y: 380})
	h.Advance(400 * time.Millisecond)
	if _, open := h.AccessByRole(ui.RoleTooltip, ""); open || len(events) != 0 {
		t.Fatalf("early leave still opened card: open=%v events=%v", open, events)
	}
	if h.FrameRequested() {
		t.Fatal("idle closed hover card still requests frames")
	}

	// Resting for DefaultOpenDelay opens the preview.
	h.MoveTo(ui.Point{X: cx, Y: cy})
	h.Advance(hovercard.DefaultOpenDelay - 36*time.Millisecond)
	if _, open := h.AccessByRole(ui.RoleTooltip, ""); open {
		t.Fatal("opened early")
	}
	h.Advance(50 * time.Millisecond)
	if _, open := h.AccessByRole(ui.RoleTooltip, ""); !open {
		t.Fatal("expected hover card to open after DefaultOpenDelay")
	}
	if len(events) != 1 || !events[0] {
		t.Fatalf("unexpected open events: %v", events)
	}
}

func TestPointerCorridorTriggerToCardAndBackWithoutFlicker(t *testing.T) {
	var events []bool
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)), s.Padding(24)).Children(func() {
			b := ui.Button("session-42").Key("trigger")
			hovercard.HoverCard(b, hovercard.Options{
				ID:           "session-42",
				OnOpenChange: func(open bool) { events = append(events, open) },
			}, func() {
				hovercard.Summary(hovercard.SummaryOptions{
					Icon:       icons.Must("terminal"),
					Title:      prop.Str("Refactor overlay lifecycle"),
					Subtitle:   prop.Str("branch · workspace/hover-card"),
					Body:       prop.Str("Verified Escape, focus leave, and scroll dismissal contracts."),
					Metrics:    []hovercard.Metric{{Value: "+184 / -12", Label: "Changes"}, {Value: "6 files", Label: "Touched"}},
					FooterIcon: icons.Must("clock"),
					Footer:     prop.Str("Updated 14m ago"),
				})
			})
		})
	}, testkit.WithSize(640, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	btn := h.MustAccessByRole(ui.RoleButton, "session-42")
	bx, by := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2

	h.MoveTo(ui.Point{X: bx, Y: by})
	h.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
	tip, ok := h.AccessByRole(ui.RoleTooltip, "")
	if !ok {
		t.Fatal("card did not open")
	}

	// Cross the gap between trigger and card within DefaultCloseDelay.
	gapY := (btn.Bounds.Y + btn.Bounds.H + tip.Bounds.Y) / 2
	h.MoveTo(ui.Point{X: bx, Y: gapY})
	h.Advance(60 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("card closed while crossing trigger-to-card gap")
	}

	// Enter the card and stay well beyond DefaultCloseDelay.
	px, py := tip.Bounds.X+tip.Bounds.W/2, tip.Bounds.Y+tip.Bounds.H/2
	h.MoveTo(ui.Point{X: px, Y: py})
	h.Advance(2 * time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("card closed while pointer rested inside card")
	}

	// Return across gap back onto trigger: must not flicker closed/open.
	h.MoveTo(ui.Point{X: bx, Y: gapY})
	h.Advance(40 * time.Millisecond)
	h.MoveTo(ui.Point{X: bx, Y: by})
	h.Advance(time.Second)
	if len(events) != 1 || !events[0] {
		t.Fatalf("returning from card to trigger flickered: events=%v", events)
	}

	// Leaving both trigger and card closes after DefaultCloseDelay with zero remaining timers.
	h.MoveTo(ui.Point{X: 610, Y: 390})
	h.Advance(hovercard.DefaultCloseDelay - 46*time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("card closed before DefaultCloseDelay expired")
	}
	h.Advance(60 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("card remained open after DefaultCloseDelay")
	}
	if len(events) != 2 || events[1] {
		t.Fatalf("expected single close transition, got %v", events)
	}
	if h.FrameRequested() {
		t.Fatal("closed hover card left pending frame/timer")
	}
}

func TestScopedWarmHandoffAndSingleOpenExclusivity(t *testing.T) {
	var scope hovercard.Scope
	items := []string{"file-a.go", "file-b.go", "file-c.go"}
	h := testkit.New(t, func() {
		ui.Row().Style(
			s.Width(s.Percent(100)),
			s.Height(s.Percent(100)),
			s.Padding(24),
			s.Gap(12),
			s.Align(s.Start),
		).Children(func() {
			for _, name := range items {
				b := ui.Button(name).Key(name)
				hovercard.HoverCard(b, hovercard.Options{
					ID:    name,
					Scope: &scope,
				}, func() {
					hovercard.Summary(hovercard.SummaryOptions{
						Title: prop.Str("Preview " + name),
						Body:  prop.Str("Read-only summary for " + name),
					})
				})
			}
		})
	}, testkit.WithSize(720, 420), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

	centerOf := func(label string) ui.Point {
		info := h.MustAccessByRole(ui.RoleButton, label)
		return ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
	}

	pA := centerOf("file-a.go")
	pB := centerOf("file-b.go")
	pC := centerOf("file-c.go")

	// Cold open on A takes DefaultOpenDelay.
	h.MoveTo(pA)
	h.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
	if scope.ActiveID() != "file-a.go" || !scope.IsOpen() {
		t.Fatalf("expected file-a.go active, got %q", scope.ActiveID())
	}

	// Forward sweep A -> B -> C switches within DefaultWarmDelay and keeps a single tooltip.
	h.MoveTo(pB)
	h.Advance(hovercard.DefaultWarmDelay + 5*time.Millisecond)
	if scope.ActiveID() != "file-b.go" {
		t.Fatalf("expected warm handoff to file-b.go, got %q", scope.ActiveID())
	}
	if h.HasText("Preview file-a.go") {
		t.Fatal("previous sibling card file-a.go remained mounted alongside file-b.go")
	}
	if !h.HasText("Preview file-b.go") {
		t.Fatal("expected file-b.go preview text")
	}

	h.MoveTo(pC)
	h.Advance(hovercard.DefaultWarmDelay + 5*time.Millisecond)
	if scope.ActiveID() != "file-c.go" {
		t.Fatalf("expected warm handoff to file-c.go, got %q", scope.ActiveID())
	}

	// Reverse sweep C -> A (earlier sibling in build order) also hands off cleanly in one frame.
	h.MoveTo(pA)
	h.Advance(hovercard.DefaultWarmDelay + 5*time.Millisecond)
	if scope.ActiveID() != "file-a.go" {
		t.Fatalf("expected reverse warm handoff to file-a.go, got %q", scope.ActiveID())
	}
	if h.HasText("Preview file-c.go") {
		t.Fatal("later sibling card file-c.go remained mounted after reverse handoff")
	}

	// Cooling down past CloseDelay + WarmWindow restores cold OpenDelay.
	h.MoveTo(ui.Point{X: 700, Y: 400})
	h.Advance(hovercard.DefaultCloseDelay + hovercard.DefaultWarmWindow + 50*time.Millisecond)
	if scope.IsOpen() || scope.ActiveID() != "" {
		t.Fatalf("expected cooled closed scope, got open=%v id=%q", scope.IsOpen(), scope.ActiveID())
	}
	h.MoveTo(pB)
	h.Advance(hovercard.DefaultWarmDelay + 40*time.Millisecond)
	if scope.IsOpen() {
		t.Fatal("cooled scope opened at warm delay instead of full OpenDelay")
	}
}

func TestKeyboardFocusEscapeAndDescribedByWithoutFocusTheft(t *testing.T) {
	var scope hovercard.Scope
	h := testkit.New(t, func() {
		ui.Row().Style(
			s.Width(s.Percent(100)),
			s.Height(s.Percent(100)),
			s.Padding(24),
			s.Gap(16),
			s.Align(s.Start),
		).Children(func() {
			b1 := ui.Button("spec.md").Key("first")
			hovercard.HoverCard(b1, hovercard.Options{
				ID:    "spec",
				Scope: &scope,
			}, func() {
				hovercard.Summary(hovercard.SummaryOptions{
					Title:    prop.Str("Overlay specification"),
					Subtitle: prop.Str("ui/hovercard/summary.go"),
					Body:     prop.Str("Read-only preview anchored to inline references."),
				})
			})

			b2 := ui.Button("notes.md").Key("second")
			hovercard.HoverCard(b2, hovercard.Options{
				ID:    "notes",
				Scope: &scope,
			}, func() {
				hovercard.Summary(hovercard.SummaryOptions{
					Title: prop.Str("Architecture notes"),
					Body:  prop.Str("Layer 2 composition over floating surface tokens."),
				})
			})
		})
	}, testkit.WithSize(640, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	// Tab focuses first trigger and opens immediately without waiting for hover delay.
	h.Key(0, ui.KeyTab)
	if scope.ActiveID() != "spec" {
		t.Fatalf("Tab focus did not immediately open first hover card: active=%q", scope.ActiveID())
	}
	firstInfo := h.MustAccessByRole(ui.RoleButton, "spec.md")
	if !firstInfo.Focused {
		t.Fatalf("expected spec.md trigger to retain keyboard focus: %+v", firstInfo)
	}
	desc := firstInfo.Description + " " + strings.Join(firstInfo.DescribedBy, " ")
	if !strings.Contains(desc, "Overlay specification") || !strings.Contains(desc, "Read-only preview") {
		t.Fatalf("expected trigger Description/DescribedBy to expose HoverCard copy, got desc=%q describedBy=%v", firstInfo.Description, firstInfo.DescribedBy)
	}

	// Pressing inside the read-only card must NOT steal keyboard focus away from the trigger.
	tip := h.MustAccessByRole(ui.RoleTooltip, "")
	h.ClickAt(ui.Point{X: tip.Bounds.X + tip.Bounds.W/2, Y: tip.Bounds.Y + tip.Bounds.H/2})
	firstInfo = h.MustAccessByRole(ui.RoleButton, "spec.md")
	if !firstInfo.Focused || scope.ActiveID() != "spec" {
		t.Fatalf("clicking inside read-only card stole focus or closed card: focused=%v active=%q", firstInfo.Focused, scope.ActiveID())
	}

	// Escape dismisses immediately and suppresses re-opening while focus stays on the trigger.
	h.Key(0, ui.KeyEscape)
	if scope.IsOpen() {
		t.Fatal("Escape did not dismiss open hover card")
	}
	h.Advance(time.Second)
	if scope.IsOpen() {
		t.Fatal("dismissed hover card reopened without focus/pointer re-entry")
	}

	// Tab advances directly to the second trigger (never trapping inside the card) and opens it.
	h.Key(0, ui.KeyTab)
	if scope.ActiveID() != "notes" {
		t.Fatalf("expected Tab to focus second trigger and open its card, got %q", scope.ActiveID())
	}
	secondInfo := h.MustAccessByRole(ui.RoleButton, "notes.md")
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
	activePlacement := ui.NewSignal(hovercard.BottomStart)

	h := testkit.New(t, func() {
		ui.Column().Style(
			s.Width(s.Percent(100)),
			s.Height(s.Percent(100)),
			s.Padding(12),
			s.Align(s.End),
			s.Justify(s.End),
		).Children(func() {
			b := ui.Button("Open commit").Key("nav-trigger").OnClick(func() { clicks++ })
			ui.DynamicOn(activePlacement.Get, func(pl hovercard.Placement) {
				hovercard.HoverCard(b, hovercard.Options{
					ID:        "commit",
					Scope:     &scope,
					Placement: pl,
					Width:     340,
				}, func() {
					hovercard.Summary(hovercard.SummaryOptions{
						Title:    prop.Str("713dd05 · Reconcile catalog identities"),
						Subtitle: prop.Str("ui/hovercard/hovercard.go"),
						Body:     prop.Str("Preserves primary navigation and clamps card geometry inside narrow viewports."),
					})
				})
			})
		})
	}, testkit.WithSize(320, 280), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	btn := h.MustAccessByRole(ui.RoleButton, "Open commit")
	bPt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}

	for _, p := range placements {
		activePlacement.Set(p)
		scope.Dismiss()
		h.MoveTo(ui.Point{X: 10, Y: 10})
		h.MoveTo(bPt)
		h.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
		tip, ok := h.AccessByRole(ui.RoleTooltip, "")
		if !ok {
			t.Fatalf("placement %d failed to open", p)
		}
		if tip.Bounds.X < 11 || tip.Bounds.X+tip.Bounds.W > 309 || tip.Bounds.Y < 11 || tip.Bounds.Y+tip.Bounds.H > 269 {
			t.Fatalf("placement %d overflowed 320x280 viewport: bounds=%+v", p, tip.Bounds)
		}
	}

	// Clicking the trigger executes its primary OnClick handler unimpeded and dismisses the preview.
	h.ClickAt(bPt)
	if clicks != 1 {
		t.Fatalf("expected primary trigger click to fire once, got %d", clicks)
	}
	if scope.IsOpen() {
		t.Fatal("expected trigger click to dismiss floating preview")
	}

	// Touch-only devices (all pointers coarse and non-hover) never hijack taps or open on synthetic hover.
	h.SetPreferences(ui.Preferences{NoHover: true, NoAnyHover: true, Pointer: ui.PointerCoarse, AnyPointer: ui.PointerCoarse})
	h.MoveTo(ui.Point{X: 10, Y: 10})
	h.MoveTo(bPt)
	h.Advance(time.Second)
	if scope.IsOpen() {
		t.Fatal("NoHover touch environment unexpectedly opened HoverCard on pointer hover")
	}
	h.ClickAt(bPt)
	if clicks != 2 {
		t.Fatalf("expected direct tap activation under NoHover, got clicks=%d", clicks)
	}

	// Non-coarse headless/remote-desktop environments reporting NoHover with PointerNone or PointerFine still open on mouse rest.
	h.SetPreferences(ui.Preferences{NoHover: true, Pointer: ui.PointerNone})
	h.MoveTo(ui.Point{X: 10, Y: 10})
	h.MoveTo(bPt)
	h.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
	if !scope.IsOpen() {
		t.Fatal("non-coarse environment failed to open HoverCard on mouse rest")
	}
}

func TestScrollContainerDismissalInnerScrollWindowHiddenAndUnmount(t *testing.T) {
	var scope hovercard.Scope
	outerScroll := ui.NewScrollState()
	mounted := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.ScrollView().Style(
			s.Width(s.Percent(100)),
			s.Height(s.Percent(100)),
			s.Padding(16),
			s.Gap(24),
		).TrackScroll(outerScroll).Children(func() {
			ui.Show(mounted, func() {
				b := ui.Button("diagnostics.log").Key("mounted-trigger")
				hovercard.HoverCard(b, hovercard.Options{
					ID:        "diag",
					Scope:     &scope,
					MaxHeight: 140,
				}, func() {
					for i := range 14 {
						ui.Text(fmt.Sprintf("Line %02d · check passed in 12ms", i+1)).Key(i).Style(s.FontSize(13))
					}
				})
			})
			ui.Box().Style(s.Width(200), s.Height(900))
		})
	}, testkit.WithSize(480, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	btn := h.MustAccessByRole(ui.RoleButton, "diagnostics.log")
	bPt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
	h.MoveTo(bPt)
	h.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
	tip := h.MustAccessByRole(ui.RoleTooltip, "")

	// Scrolling inside the bounded read-only card scrolls its content and keeps the card open.
	tPt := ui.Point{X: tip.Bounds.X + tip.Bounds.W/2, Y: tip.Bounds.Y + tip.Bounds.H/2}
	h.MoveTo(tPt)
	h.Scroll(tPt, 0, 80)
	if !scope.IsOpen() {
		t.Fatal("scrolling inside scrollable HoverCard unexpectedly closed it")
	}

	// Scrolling the outer container so the trigger moves dismisses the open card cleanly.
	h.Scroll(ui.Point{X: 420, Y: 280}, 0, 120)
	h.Frame()
	h.Frame()
	if scope.IsOpen() {
		t.Fatal("outer scroll moving the trigger did not dismiss HoverCard")
	}

	// Scroll back, reopen, then test WindowHidden and trigger unmount cleanup.
	outerScroll.ScrollTo(0, 0)
	h.Frame()
	h.Frame()
	btn = h.MustAccessByRole(ui.RoleButton, "diagnostics.log")
	bPt = ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
	h.MoveTo(ui.Point{X: 10, Y: 300})
	h.MoveTo(bPt)
	h.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
	if scope.ActiveID() != "diag" {
		t.Fatalf("expected diag reopened, got %q", scope.ActiveID())
	}

	h.SetWindowHidden(true)
	h.Frame()
	if scope.IsOpen() || h.FrameRequested() {
		t.Fatalf("hidden window kept card open or left pending frames: open=%v pending=%v", scope.IsOpen(), h.FrameRequested())
	}
	h.SetWindowHidden(false)
	h.MoveTo(ui.Point{X: 10, Y: 300})
	h.MoveTo(bPt)
	h.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
	if scope.ActiveID() != "diag" {
		t.Fatalf("expected diag reopened after unhide, got %q", scope.ActiveID())
	}

	mounted.Set(false)
	h.Frame()
	if scope.IsOpen() || scope.ActiveID() != "" {
		t.Fatalf("unmounting trigger leaked Scope active state: open=%v id=%q", scope.IsOpen(), scope.ActiveID())
	}
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("unmounting trigger left overlay tooltip mounted")
	}
	if h.FrameRequested() {
		t.Fatal("unmounted trigger left pending frame/timer")
	}
}

func TestMultiWindowAndMultiScopeIsolation(t *testing.T) {
	var scopeA, scopeB hovercard.Scope
	buildWindow := func(scope *hovercard.Scope, id string) *testkit.Harness {
		return testkit.New(t, func() {
			b := ui.Button(id).Key(id)
			hovercard.HoverCard(b, hovercard.Options{
				ID:    id,
				Scope: scope,
			}, func() {
				hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Card " + id)})
			})
		}, testkit.WithSize(360, 240), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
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
	scopeA.Dismiss()
	winA.Frame()
	if scopeA.IsOpen() || scopeB.ActiveID() != "win-b" {
		t.Fatalf("closing scopeA affected scopeB: A=%q B=%q", scopeA.ActiveID(), scopeB.ActiveID())
	}
}

func TestMotionMidCloseReversalAndWarmCrossfade(t *testing.T) {
	var scope hovercard.Scope
	reduce := ui.NewSignal(false)

	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduce, func() {
			ui.Row().Style(s.Gap(16), s.Padding(16)).Children(func() {
				for _, id := range []string{"alpha", "beta"} {
					b := ui.Button(id).Key(id)
					hovercard.HoverCard(b, hovercard.Options{
						ID:    id,
						Scope: &scope,
					}, func() {
						hovercard.Summary(hovercard.SummaryOptions{
							Title: prop.Str("Preview " + id),
							Body:  prop.Str("Motion transition and mid-close reversal verification."),
						})
					})
				}
			})
		})
	}, testkit.WithSize(520, 320), testkit.WithMode(theme.AppearanceLight))

	alphaBtn := h.MustAccessByRole(ui.RoleButton, "alpha")
	betaBtn := h.MustAccessByRole(ui.RoleButton, "beta")
	pA := ui.Point{X: alphaBtn.Bounds.X + alphaBtn.Bounds.W/2, Y: alphaBtn.Bounds.Y + alphaBtn.Bounds.H/2}
	pB := ui.Point{X: betaBtn.Bounds.X + betaBtn.Bounds.W/2, Y: betaBtn.Bounds.Y + betaBtn.Bounds.H/2}

	// Cold open with normal motion schedules pure-paint transition frames and settles cleanly.
	h.MoveTo(pA)
	h.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
	if scope.ActiveID() != "alpha" {
		t.Fatalf("expected alpha open, got %q", scope.ActiveID())
	}
	h.AssertBudget("hovercard-open-pure-paint", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Advance(64 * time.Millisecond)
	})
	h.Advance(220 * time.Millisecond)
	if h.FrameRequested() {
		t.Fatal("open transition did not settle with zero idle animation loop")
	}

	// Pointer leaves briefly (< CloseDelay) and reverses back onto the trigger without closing or losing content.
	h.MoveTo(ui.Point{X: 480, Y: 280})
	h.Advance(hovercard.DefaultCloseDelay / 2)
	h.MoveTo(pA)
	h.Advance(hovercard.DefaultCloseDelay * 2)
	if scope.ActiveID() != "alpha" || !h.HasText("Preview alpha") {
		t.Fatalf("mid-close grace reversal dropped alpha card: active=%q", scope.ActiveID())
	}

	// Rapid switch to sibling uses immediate warm handoff (0ms), removes the prior card without double-card overlap, and settles cleanly.
	h.MoveTo(pB)
	if scope.ActiveID() != "beta" || !h.HasText("Preview beta") {
		t.Fatalf("immediate warm handoff failed to switch to beta on Move: active=%q", scope.ActiveID())
	}
	if h.HasText("Preview alpha") {
		t.Fatal("immediate warm handoff left prior card text visible concurrently (double-card ghosting)")
	}
	h.Advance(10 * time.Millisecond)
	if scope.ActiveID() != "beta" || !h.HasText("Preview beta") {
		t.Fatalf("warm handoff failed to switch to beta: active=%q", scope.ActiveID())
	}
	if h.HasText("Preview alpha") {
		t.Fatal("warm handoff left prior card text visible concurrently (double-card ghosting)")
	}
	h.Advance(200 * time.Millisecond)
	if h.FrameRequested() {
		t.Fatal("warm handoff left pending frames after settling")
	}

	// Dismiss and verify ReduceMotion settles immediately without scheduling transition frames.
	h.MoveTo(ui.Point{X: 480, Y: 280})
	h.Advance(hovercard.DefaultCloseDelay + 200*time.Millisecond)
	if scope.IsOpen() || h.FrameRequested() {
		t.Fatalf("closed card leaked active state or animation frames: open=%v pending=%v", scope.IsOpen(), h.FrameRequested())
	}

	reduce.Set(true)
	h.SetPreferences(ui.Preferences{ReduceMotion: true})
	h.Advance(hovercard.DefaultWarmWindow + 50*time.Millisecond)
	h.MoveTo(pA)
	h.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
	if scope.ActiveID() != "alpha" {
		t.Fatalf("expected alpha open under ReduceMotion, got %q", scope.ActiveID())
	}
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("ReduceMotion open scheduled extra animation frames")
	}
}

func TestPendingUnmountScopeSwitchAndOpenUnmountCallbacks(t *testing.T) {
	t.Run("PendingTriggerUnmountAndOpenUnmount", func(t *testing.T) {
		var scope hovercard.Scope
		var eventsA, eventsB []bool
		mountA := ui.NewSignal(true)
		mountB := ui.NewSignal(true)

		h := testkit.New(t, func() {
			ui.Row().Style(s.Padding(24), s.Gap(16)).Children(func() {
				ui.Box().Key("slot-a").Style(s.Width(120), s.Height(36)).Children(func() {
					ui.Show(mountA, func() {
						bA := ui.Button("trigger-a")
						hovercard.HoverCard(bA, hovercard.Options{
							ID:           "a",
							Scope:        &scope,
							OnOpenChange: func(open bool) { eventsA = append(eventsA, open) },
						}, func() {
							hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Card A")})
						})
					})
				})
				ui.Show(mountB, func() {
					bB := ui.Button("trigger-b").Key("slot-b")
					hovercard.HoverCard(bB, hovercard.Options{
						ID:           "b",
						Scope:        &scope,
						OnOpenChange: func(open bool) { eventsB = append(eventsB, open) },
					}, func() {
						hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Card B")})
					})
				})
			})
		}, testkit.WithSize(520, 300), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		btnA := h.MustAccessByRole(ui.RoleButton, "trigger-a")
		h.MoveTo(ui.Point{X: btnA.Bounds.X + btnA.Bounds.W/2, Y: btnA.Bounds.Y + btnA.Bounds.H/2})
		h.Advance(84 * time.Millisecond)
		if scope.IsOpen() || len(eventsA) != 0 {
			t.Fatalf("expected pending-only A before OpenDelay, got open=%v eventsA=%v", scope.IsOpen(), eventsA)
		}

		// Unmount pending trigger A, move pointer away, and advance past A's original cold-open due time.
		mountA.Set(false)
		h.Frame()
		h.MoveTo(ui.Point{X: 480, Y: 260})
		h.Advance(hovercard.DefaultOpenDelay)

		// Opening B via keyboard focus must fire OnOpenChange(true) once and never be preempted by stale A pending state.
		h.Key(0, ui.KeyTab)
		h.Frame()
		h.Advance(100 * time.Millisecond)
		if scope.ActiveID() != "b" {
			t.Fatalf("expected B active after pending A unmount, got %q", scope.ActiveID())
		}
		if len(eventsA) != 0 || !slices.Equal(eventsB, []bool{true}) {
			t.Fatalf("unexpected callback history after pending unmount: A=%v B=%v", eventsA, eventsB)
		}

		// Unmounting open trigger B releases Scope and delivers paired OnOpenChange(false).
		mountB.Set(false)
		h.Frame()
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
		aScope := ui.NewSignal(&scope1)

		h := testkit.New(t, func() {
			ui.Row().Style(s.Padding(24), s.Gap(16)).Children(func() {
				bA := ui.Button("switch-a").Key("a")
				ui.DynamicOn(aScope.Get, func(sc *hovercard.Scope) {
					hovercard.HoverCard(bA, hovercard.Options{
						ID:           "a",
						Scope:        sc,
						OnOpenChange: func(open bool) { eventsA = append(eventsA, open) },
					}, func() {
						hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Card A")})
					})
				})

				bB := ui.Button("stay-b").Key("b")
				hovercard.HoverCard(bB, hovercard.Options{
					ID:           "b",
					Scope:        &scope1,
					OnOpenChange: func(open bool) { eventsB = append(eventsB, open) },
				}, func() {
					hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Card B")})
				})
			})
		}, testkit.WithSize(520, 300), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		btnA := h.MustAccessByRole(ui.RoleButton, "switch-a")
		h.MoveTo(ui.Point{X: btnA.Bounds.X + btnA.Bounds.W/2, Y: btnA.Bounds.Y + btnA.Bounds.H/2})
		h.Advance(84 * time.Millisecond)

		// Move A to scope2 while still pending, move pointer away, and advance past original due time.
		aScope.Set(&scope2)
		h.Frame()
		h.MoveTo(ui.Point{X: 480, Y: 260})
		h.Advance(hovercard.DefaultOpenDelay)

		// Focus B (second button) in scope1; stale pending token from A must not preempt B.
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyTab)
		h.Frame()
		h.Advance(100 * time.Millisecond)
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

			h := testkit.New(t, func() {
				buildA := func() {
					bA := ui.Button("focus-a").Key("a")
					hovercard.HoverCard(bA, hovercard.Options{
						ID:           "a",
						Scope:        &scope,
						OnOpenChange: func(open bool) { eventsA = append(eventsA, open) },
					}, func() {
						hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Preview A")})
					})
				}
				buildB := func() {
					bB := ui.Button("hover-b").Key("b")
					hovercard.HoverCard(bB, hovercard.Options{
						ID:           "b",
						Scope:        &scope,
						OnOpenChange: func(open bool) { eventsB = append(eventsB, open) },
					}, func() {
						hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Preview B")})
					})
				}
				ui.Row().Style(s.Padding(24), s.Gap(20)).Children(func() {
					if reverseOrder {
						buildB()
						buildA()
					} else {
						buildA()
						buildB()
					}
				})
			}, testkit.WithSize(560, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

			// Focus A via Tab so A opens immediately.
			h.Key(0, ui.KeyTab)
			if reverseOrder {
				h.Key(0, ui.KeyTab)
				eventsB = nil
			}
			if scope.ActiveID() != "a" || !slices.Equal(eventsA, []bool{true}) {
				t.Fatalf("expected A focused and open once, got active=%q eventsA=%v", scope.ActiveID(), eventsA)
			}

			// Keep keyboard focus on A while hovering sibling B across DefaultWarmDelay.
			btnB := h.MustAccessByRole(ui.RoleButton, "hover-b")
			h.MoveTo(ui.Point{X: btnB.Bounds.X + btnB.Bounds.W/2, Y: btnB.Bounds.Y + btnB.Bounds.H/2})
			h.Advance(hovercard.DefaultWarmDelay + 10*time.Millisecond)
			h.Frame()
			h.Advance(120 * time.Millisecond)

			if scope.ActiveID() != "b" || !h.HasText("Preview B") || h.HasText("Preview A") {
				t.Fatalf("hovering B while A stayed focused failed to hold B: active=%q hasA=%v hasB=%v", scope.ActiveID(), h.HasText("Preview A"), h.HasText("Preview B"))
			}
			if !slices.Equal(eventsA, []bool{true, false}) || !slices.Equal(eventsB, []bool{true}) {
				t.Fatalf("expected single clean handoff A=[true false] B=[true], got A=%v B=%v", eventsA, eventsB)
			}

			// Leaving B with the pointer closes B cleanly without A reclaiming Scope from stale focus.
			h.MoveTo(ui.Point{X: 520, Y: 280})
			h.Advance(hovercard.DefaultCloseDelay + 30*time.Millisecond)
			if scope.IsOpen() || scope.ActiveID() != "" {
				t.Fatalf("expected Scope closed after pointer left B, got open=%v id=%q", scope.IsOpen(), scope.ActiveID())
			}
			if !slices.Equal(eventsA, []bool{true, false}) || !slices.Equal(eventsB, []bool{true, false}) {
				t.Fatalf("unexpected callbacks after pointer leave: A=%v B=%v", eventsA, eventsB)
			}

			// Moving keyboard focus off A and back onto A re-enables immediate focus activation.
			if reverseOrder {
				h.Key(ui.Shift, ui.KeyTab)
				h.Key(0, ui.KeyTab)
			} else {
				h.Key(0, ui.KeyTab)
				h.Key(ui.Shift, ui.KeyTab)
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
				cancelB := ui.NewSignal(false)

				h := testkit.New(t, func() {
					buildA := func() {
						bA := ui.Button("item-a").Key("a")
						hovercard.HoverCard(bA, hovercard.Options{
							ID:           "a",
							Scope:        &scope,
							OnOpenChange: func(open bool) { eventsA = append(eventsA, open) },
						}, func() {
							hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Summary A")})
						})
					}
					buildB := func() {
						ui.Box().Key("slot-b").Style(s.Width(120), s.Height(36)).Children(func() {
							switch mode {
							case "unmounted":
								ui.Show(func() bool { return !cancelB.Get() }, func() {
									bB := ui.Button("item-b")
									hovercard.HoverCard(bB, hovercard.Options{
										ID:           "b",
										Scope:        &scope,
										WarmDelay:    60 * time.Millisecond,
										OnOpenChange: func(open bool) { eventsB = append(eventsB, open) },
									}, func() {
										hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Summary B")})
									})
								})
							case "nil-content":
								bB := ui.Button("item-b")
								ui.DynamicOn(cancelB.Get, func(cancelled bool) {
									var content func()
									if !cancelled {
										content = func() {
											hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Summary B")})
										}
									}
									hovercard.HoverCard(bB, hovercard.Options{
										ID:           "b",
										Scope:        &scope,
										WarmDelay:    60 * time.Millisecond,
										OnOpenChange: func(open bool) { eventsB = append(eventsB, open) },
									}, content)
								})
							default:
								bB := ui.Button("item-b")
								hovercard.HoverCard(bB, hovercard.Options{
									ID:           "b",
									Scope:        &scope,
									WarmDelay:    60 * time.Millisecond,
									Disabled:     cancelB.Get,
									OnOpenChange: func(open bool) { eventsB = append(eventsB, open) },
								}, func() {
									hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Summary B")})
								})
							}
						})
					}
					ui.Row().Style(s.Padding(24), s.Gap(20)).Children(func() {
						if reverseOrder {
							buildB()
							buildA()
						} else {
							buildA()
							buildB()
						}
					})
				}, testkit.WithSize(560, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

				btnA := h.MustAccessByRole(ui.RoleButton, "item-a")
				btnB := h.MustAccessByRole(ui.RoleButton, "item-b")
				h.MoveTo(ui.Point{X: btnA.Bounds.X + btnA.Bounds.W/2, Y: btnA.Bounds.Y + btnA.Bounds.H/2})
				h.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
				if scope.ActiveID() != "a" {
					t.Fatalf("expected A open initially, got %q", scope.ActiveID())
				}

				// Move pointer to B to arm warm pending handoff, then cancel B right before maturity.
				const warmDelay = 60 * time.Millisecond
				h.MoveTo(ui.Point{X: btnB.Bounds.X + btnB.Bounds.W/2, Y: btnB.Bounds.Y + btnB.Bounds.H/2})
				h.Advance(20 * time.Millisecond)
				cancelB.Set(true)
				h.Advance(warmDelay)

				_, hasTip := h.AccessByRole(ui.RoleTooltip, "")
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
				h.Advance(hovercard.DefaultCloseDelay + 50*time.Millisecond)
				_, hasTip = h.AccessByRole(ui.RoleTooltip, "")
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
				h := testkit.New(t, func() {
					ui.Column().Style(
						s.Width(s.Percent(100)),
						s.Height(s.Percent(100)),
						s.Padding(10),
						s.Align(s.Start),
					).Children(func() {
						b := ui.Button("ref").Key("tiny-trigger")
						hovercard.HoverCard(b, hovercard.Options{
							ID:        "tiny",
							Scope:     &scope,
							Placement: pl,
						}, func() {
							hovercard.Summary(hovercard.SummaryOptions{
								Title:    prop.Str("Compact viewport check"),
								Subtitle: prop.Str("ui/hovercard/hovercard.go"),
								Body:     prop.Str("Verifies 12 DIP edge margins on both width-constrained and height-constrained windows."),
							})
						})
					})
				}, testkit.WithSize(float32(vp.w), float32(vp.h)), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

				h.Key(0, ui.KeyTab)
				tip, ok := h.AccessByRole(ui.RoleTooltip, "")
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
	h := testkit.New(t, func() {
		b := ui.Button("x").Key("deg")
		hovercard.HoverCard(b, hovercard.Options{ID: "deg"}, func() {
			hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Degenerate")})
		})
	}, testkit.WithSize(18, 18), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	if tip, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok || tip.Bounds.W <= 0 || tip.Bounds.H <= 0 {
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
			ySig := ui.NewSignal(tc.y)
			th := testkit.New(t, func() {
				anchor := ui.Button("Ref").Style(
					s.Position(s.Absolute),
					s.Left(tc.x),
					s.Dynamic(func() s.Attr { return s.Top(ySig.Get()) }),
					s.Width(44),
					s.Height(24),
				)
				hovercard.HoverCard(anchor, hovercard.Options{
					Label: prop.Str("Preview"), Placement: hovercard.EndStart, Width: tc.width,
				}, func() {
					ui.Text("First preview line")
					ui.Box().Style(s.Height(300))
				})
			}, testkit.WithSize(w, h), testkit.WithReduceMotion(true))
			th.SetDirection(tc.direction)
			th.Frame()
			th.Key(0, ui.KeyTab)
			if tc.side == "above" {
				// Reflow the trigger while the card is open. Placement and
				// sizing must use the same current-frame bounds.
				ySig.Set(tc.y - 10)
				th.Frame()
			}
			tip, ok := th.AccessByRole(ui.RoleTooltip, "Preview")
			anchor, anchorOK := th.AccessByRole(ui.RoleButton, "Ref")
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
			before, beforeOK := th.Find("First preview line")
			th.Scroll(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0, 100)
			after, afterOK := th.Find("First preview line")
			if !beforeOK || !afterOK || after.Y >= before.Y {
				t.Fatalf("overflowing preview did not scroll: before=%+v after=%+v", before, after)
			}
		})
	}
}

func TestHybridTouchWithFinePointerSupportsHoverWhilePureTouchSkips(t *testing.T) {
	clicks := 0
	var scope hovercard.Scope
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(24)).Children(func() {
			b := ui.Button("session.go").Key("hybrid-trigger").OnClick(func() { clicks++ })
			hovercard.HoverCard(b, hovercard.Options{
				ID:    "hybrid",
				Scope: &scope,
			}, func() {
				hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Hybrid input preview")})
			})
		})
	}, testkit.WithSize(420, 260), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	btn := h.MustAccessByRole(ui.RoleButton, "session.go")
	bPt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}

	// Some platforms report hover capability without primary pointer accuracy.
	h.SetPreferences(ui.Preferences{NoAnyHover: true})
	h.MoveTo(bPt)
	h.Advance(time.Second)
	if scope.IsOpen() {
		t.Fatal("NoAnyHover with unspecified pointer accuracy opened the preview")
	}
	h.MoveTo(ui.Point{X: 380, Y: 220})

	// Pure touch device (all pointers coarse and non-hover) skips hover and activates tap directly.
	h.SetPreferences(ui.Preferences{
		NoHover:    true,
		NoAnyHover: true,
		Pointer:    ui.PointerCoarse,
		AnyPointer: ui.PointerCoarse,
	})
	h.MoveTo(bPt)
	h.Advance(time.Second)
	if scope.IsOpen() {
		t.Fatal("pure touch device unexpectedly opened HoverCard on hover")
	}
	h.ClickAt(bPt)
	if clicks != 1 {
		t.Fatalf("expected pure touch tap to fire OnClick once, got %d", clicks)
	}

	// Hybrid touch-primary device with an attached fine mouse/trackpad opens on hover and preserves click.
	h.SetPreferences(ui.Preferences{
		NoHover:    true,
		NoAnyHover: false,
		Pointer:    ui.PointerCoarse,
		AnyPointer: ui.PointerFine,
	})
	h.MoveTo(ui.Point{X: 380, Y: 220})
	h.MoveTo(bPt)
	h.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
	if scope.ActiveID() != "hybrid" {
		t.Fatalf("hybrid touch+mouse device failed to open HoverCard on hover: active=%q", scope.ActiveID())
	}
	h.ClickAt(bPt)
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
			h := testkit.New(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(
					s.Width(s.Percent(100)),
					s.Height(s.Percent(100)),
					s.Background(s.RGB(backdrop.R, backdrop.G, backdrop.B)),
					s.Padding(24),
				).Children(func() {
					anchor := ui.Button("reference").Key("ref")
					hovercard.HoverCard(anchor, hovercard.Options{OpenDelay: -1, Label: prop.Str("Preview")},
						func() { ui.Box().Style(s.Width(80), s.Height(40)) })
				})
			}, testkit.WithSize(500, 320))
			moveToHoverTrigger(t, h, "reference")
			h.Advance(time.Second)
			panel := h.MustAccessByRole(ui.RoleTooltip, "Preview")
			x, y := int(panel.Bounds.X+panel.Bounds.W/2), int(panel.Bounds.Y+panel.Bounds.H/2)
			img := h.Image()
			face := img.RGBAAt(x, y)
			ov := tok.Surface.Overlay
			want := color.RGBA{R: ov.R, G: ov.G, B: ov.B, A: 255}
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
				wantEdge := color.RGBA{R: edge.R, G: edge.G, B: edge.B, A: 255}
				if got := img.RGBAAt(int(panel.Bounds.X), y); got != wantEdge {
					t.Errorf("high-contrast perimeter = %v, want %v", got, wantEdge)
				}
			}
			h.MoveTo(ui.Point{X: 490, Y: 310})
			h.Advance(hovercard.DefaultCloseDelay + 45*time.Millisecond)
			fading := h.Image().RGBAAt(x, y)
			h.Advance(140 * time.Millisecond)
			page := h.Image().RGBAAt(x, y)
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
			h := testkit.New(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(
					s.Width(s.Percent(100)),
					s.Height(s.Percent(100)),
					s.Background(tok.Surface.Base),
					s.Padding(24),
				).Children(func() {
					anchor := ui.Button("router.go").Key("ref")
					hovercard.HoverCard(anchor, hovercard.Options{
						OpenDelay: -1,
						Label:     prop.Str("Router preview"),
					}, func() {
						hovercard.Summary(hovercard.SummaryOptions{
							Icon:      icons.Must("file-code"),
							IconColor: tok.Brand.Primary,
							Title:     prop.Str("HTTP Router"),
							Subtitle:  prop.Str("internal/http/router.go"),
							Monospace: true,
							Body:      prop.Str("Routes requests across middleware groups."),
						})
					})
				})
			}, testkit.WithSize(520, 360), testkit.WithReduceMotion(true))
			moveToHoverTrigger(t, h, "router.go")
			h.Advance(time.Second)

			panel := h.MustAccessByRole(ui.RoleTooltip, "Router preview")
			img := h.Image()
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
				if wellFill.R < 20 || wellFill.R > 55 || wellFill.R <= wellFill.B {
					t.Errorf("OLED icon well fill = #%02x%02x%02x, want subtle warm dark tint near #23130e", wellFill.R, wellFill.G, wellFill.B)
				}
				if wellTopEdge.R > 110 || wellTopEdge.R <= wellFill.R {
					t.Errorf("OLED icon well border = #%02x%02x%02x, want restrained dark clay rim near #4a291e", wellTopEdge.R, wellTopEdge.G, wellTopEdge.B)
				}
			default:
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

	var scope hovercard.Scope
	h := testkit.New(t, func() {
		ui.Row().Style(
			s.Width(s.Percent(100)),
			s.Height(s.Percent(100)),
			s.Padding(24),
			s.Gap(16),
			s.Align(s.Start),
		).Children(func() {
			for _, name := range []string{"first", "second"} {
				b := ui.Button(name).Key(name)
				hovercard.HoverCard(b, hovercard.Options{
					ID:    name,
					Scope: &scope,
				}, func() {
					hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Card " + name)})
				})
			}
		})
	}, testkit.WithSize(520, 320), testkit.WithMode(theme.AppearanceLight))

	moveToHoverTrigger(t, h, "first")
	h.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
	if scope.ActiveID() != "first" || !h.HasText("Card first") {
		t.Fatalf("expected first open after 160ms, got active=%q", scope.ActiveID())
	}

	// Forward immediate switch (first -> second) with zero extra Advance.
	moveToHoverTrigger(t, h, "second")
	if scope.ActiveID() != "second" || !h.HasText("Card second") || h.HasText("Card first") {
		t.Fatalf("forward immediate switch failed: active=%q hasFirst=%v hasSecond=%v", scope.ActiveID(), h.HasText("Card first"), h.HasText("Card second"))
	}

	// Reverse immediate switch (second -> first, earlier sibling in build order) with zero extra Advance.
	moveToHoverTrigger(t, h, "first")
	if scope.ActiveID() != "first" || !h.HasText("Card first") || h.HasText("Card second") {
		t.Fatalf("reverse immediate switch failed: active=%q hasFirst=%v hasSecond=%v", scope.ActiveID(), h.HasText("Card first"), h.HasText("Card second"))
	}

	// Leaving trigger starts 150ms leave grace followed by 110ms fade-out, settling with zero pending frames.
	h.MoveTo(ui.Point{X: 480, Y: 290})
	h.Advance(hovercard.DefaultCloseDelay + 150*time.Millisecond)
	if scope.IsOpen() || h.FrameRequested() {
		t.Fatalf("expected closed idle state after close grace + exit fade, got open=%v pending=%v", scope.IsOpen(), h.FrameRequested())
	}
}

func TestWarmSwitchDuringPriorExitFadeNeverGhosts(t *testing.T) {
	for _, reverseOrder := range []bool{false, true} {
		for _, afterClose := range []time.Duration{16 * time.Millisecond, 55 * time.Millisecond} {
			name := fmt.Sprintf("reverse=%v/afterClose=%dms", reverseOrder, afterClose/time.Millisecond)
			t.Run(name, func(t *testing.T) {
				var scope hovercard.Scope
				app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
				h := testkit.New(t, func() {
					theme.AdoptAppearance(app)
					buildA := func() {
						b := ui.Button("item-a").Key("a")
						hovercard.HoverCard(b, hovercard.Options{
							ID:    "a",
							Scope: &scope,
							Width: 180,
						}, func() {
							hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Preview A"), Body: prop.Str("First card body")})
						})
					}
					buildB := func() {
						b := ui.Button("item-b").Key("b")
						hovercard.HoverCard(b, hovercard.Options{
							ID:    "b",
							Scope: &scope,
							Width: 180,
						}, func() {
							hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Preview B"), Body: prop.Str("Second card body")})
						})
					}
					ui.Row().Style(
						s.Width(s.Percent(100)),
						s.Height(s.Percent(100)),
						s.Padding(24),
						s.Gap(220),
						s.Align(s.Start),
						s.Background(app.Theme.Background),
					).Children(func() {
						if reverseOrder {
							buildB()
							buildA()
						} else {
							buildA()
							buildB()
						}
					})
				}, testkit.WithSize(680, 360))

				baseImg := h.Image()
				btnA := h.MustAccessByRole(ui.RoleButton, "item-a")
				btnB := h.MustAccessByRole(ui.RoleButton, "item-b")

				// Open A and settle so we capture A's exact panel geometry.
				h.MoveTo(ui.Point{X: btnA.Bounds.X + btnA.Bounds.W/2, Y: btnA.Bounds.Y + btnA.Bounds.H/2})
				h.Advance(hovercard.DefaultOpenDelay + 200*time.Millisecond)
				tipA, ok := h.AccessByRole(ui.RoleTooltip, "")
				if !ok || scope.ActiveID() != "a" {
					t.Fatalf("setup: expected card A open, ok=%v active=%q", ok, scope.ActiveID())
				}
				probeX := int(tipA.Bounds.X + tipA.Bounds.W/2)
				probeY := int(tipA.Bounds.Y + tipA.Bounds.H/2)
				bgPix := color.NRGBAModel.Convert(baseImg.At(probeX, probeY)).(color.NRGBA)
				openPix := color.NRGBAModel.Convert(h.Image().At(probeX, probeY)).(color.NRGBA)
				if openPix == bgPix {
					t.Fatalf("setup: probe pixel (%d,%d) inside card A did not change from background %+v", probeX, probeY, bgPix)
				}

				// Leave A so close grace expires and A enters its 110ms exit fade.
				h.MoveTo(ui.Point{X: 640, Y: 330})
				h.Advance(hovercard.DefaultCloseDelay + afterClose)
				if scope.IsOpen() {
					t.Fatalf("setup: expected A closed after leave grace, active=%q", scope.ActiveID())
				}

				// Enter B while A is still mid-exit fade: B opens immediately and A's exit layer must vanish with zero ghosting.
				h.MoveTo(ui.Point{X: btnB.Bounds.X + btnB.Bounds.W/2, Y: btnB.Bounds.Y + btnB.Bounds.H/2})
				h.Frame()
				if scope.ActiveID() != "b" {
					t.Fatalf("expected immediate warm open of B, got active=%q", scope.ActiveID())
				}
				img := h.Image()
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
	h := testkit.New(t, func() {
		theme.AdoptAppearance(app)
		ui.Row().Style(
			s.Width(s.Percent(100)),
			s.Height(s.Percent(100)),
			s.Padding(24),
			s.Gap(220),
			s.Align(s.Start),
			s.Background(app.Theme.Background),
		).Children(func() {
			for _, name := range []string{"first", "second"} {
				b := ui.Button(name).Key(name)
				hovercard.HoverCard(b, hovercard.Options{
					ID:    name,
					Scope: &scope,
					Width: 180,
				}, func() {
					hovercard.Summary(hovercard.SummaryOptions{Title: prop.Str("Card " + name), Body: prop.Str("Exit timing probe")})
				})
			}
		})
	}, testkit.WithSize(680, 360))

	baseImg := h.Image()
	moveToHoverTrigger(t, h, "first")
	h.Advance(hovercard.DefaultOpenDelay + 200*time.Millisecond)
	moveToHoverTrigger(t, h, "second")
	h.Advance(140 * time.Millisecond)

	tipB, ok := h.AccessByRole(ui.RoleTooltip, "")
	if !ok || scope.ActiveID() != "second" {
		t.Fatalf("setup: expected second card open, ok=%v active=%q", ok, scope.ActiveID())
	}
	probeX := int(tipB.Bounds.X + tipB.Bounds.W/2)
	probeY := int(tipB.Bounds.Y + tipB.Bounds.H/2)
	bgPix := color.NRGBAModel.Convert(baseImg.At(probeX, probeY)).(color.NRGBA)

	// Leave card B: MoveTo (+16ms) + Advance(DefaultCloseDelay + 60ms) + trailing 16ms frame
	// lands at +92ms into the 110ms fade (past 90ms, before 110ms), so B must still be fading.
	h.MoveTo(ui.Point{X: 640, Y: 330})
	h.Advance(hovercard.DefaultCloseDelay + 60*time.Millisecond)
	midPix := color.NRGBAModel.Convert(h.Image().At(probeX, probeY)).(color.NRGBA)
	if midPix == bgPix {
		t.Fatalf("warm-switched card finished exiting before 110ms (already background %+v at +95ms)", bgPix)
	}

	// Past 110ms fade, background must be restored with zero pending frames.
	h.Advance(40 * time.Millisecond)
	endPix := color.NRGBAModel.Convert(h.Image().At(probeX, probeY)).(color.NRGBA)
	if endPix != bgPix {
		t.Fatalf("warm-switched card did not finish exiting after 110ms: got %+v, want %+v", endPix, bgPix)
	}
	if h.FrameRequested() {
		t.Fatal("warm-switched card left pending frames after 110ms exit fade")
	}
}

func TestHoverCardNonFiniteOptionsUseDefaults(t *testing.T) {
	openBounds := func(v float32) ui.Rect {
		t.Helper()
		h := testkit.New(t, func() {
			anchor := ui.Button("Reference").Style(
				s.Position(s.Absolute),
				s.Top(40),
				s.Left(60),
				s.Width(90),
				s.Height(28),
			)
			hovercard.HoverCard(anchor, hovercard.Options{
				Label: prop.Str("Preview"), Width: v, MaxHeight: v, Offset: v,
			}, func() { ui.Box().Style(s.Height(640)) })
		}, testkit.WithSize(700, 650), testkit.WithReduceMotion(true))
		h.Key(0, ui.KeyTab)
		got, ok := h.AccessByRole(ui.RoleTooltip, "Preview")
		if !ok {
			t.Fatalf("options %v: preview did not open", v)
		}
		return got.Bounds
	}
	want := openBounds(0)
	if want.W != 320 {
		t.Fatalf("default preview did not open at 320 DIP: %+v", want)
	}
	for _, invalid := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		got := openBounds(float32(invalid))
		if got != want {
			t.Fatalf("options %v: got %+v, want %+v", invalid, got, want)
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
		{name: "brisk-300ms", tooltipDelay: 300 * time.Millisecond, before: 44 * time.Millisecond, after: 45 * time.Millisecond},
		{name: "calm-1000ms", tooltipDelay: 1000 * time.Millisecond, before: 224 * time.Millisecond, after: 55 * time.Millisecond},
		{name: "negative-anti-flicker-floor", tooltipDelay: -1, before: 44 * time.Millisecond, after: 45 * time.Millisecond},
		{name: "explicit-immediate-open", tooltipDelay: 1000 * time.Millisecond, openDelay: -1, before: 0, after: time.Millisecond},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			app.Theme.TooltipDelay = tc.tooltipDelay
			h := testkit.New(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)), s.Padding(24)).Children(func() {
					b := ui.Button("delay-target").Key("trigger")
					hovercard.HoverCard(b, hovercard.Options{
						ID:        "delay-card",
						OpenDelay: tc.openDelay,
					}, func() {
						hovercard.Summary(hovercard.SummaryOptions{
							Title: prop.Str("Scaled preview"),
							Body:  prop.Str("Checks tooltip delay scaling and floor behavior."),
						})
					})
				})
			}, testkit.WithSize(640, 360), testkit.WithReduceMotion(true))

			info := h.MustAccessByRole(ui.RoleButton, "delay-target")
			h.MoveTo(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
			if tc.before > 0 {
				h.Advance(tc.before)
				if _, open := h.AccessByRole(ui.RoleTooltip, ""); open {
					t.Fatalf("opened early at %v for tooltipDelay=%v", tc.before, tc.tooltipDelay)
				}
			}
			h.Advance(tc.after)
			if _, open := h.AccessByRole(ui.RoleTooltip, ""); !open {
				t.Fatalf("did not open after %v for tooltipDelay=%v openDelay=%v", tc.before+tc.after, tc.tooltipDelay, tc.openDelay)
			}
		})
	}
}

func BenchmarkClosedRows(b *testing.B) {
	var scope hovercard.Scope
	h := testkit.New(b, func() {
		ui.Column().Children(func() {
			for i := range 100 {
				anchor := ui.Box().Key(i).Style(s.Width(20), s.Height(20))
				hovercard.HoverCard(anchor, hovercard.Options{Scope: &scope}, func() {})
			}
		})
	}, testkit.WithSize(400, 300))
	for b.Loop() {
		h.Frame()
	}
}

func TestHoverCardZeroPlacementDefaultsToBottomStart(t *testing.T) {
	openBounds := func(placement hovercard.Placement) ui.Rect {
		t.Helper()
		var scope hovercard.Scope
		var panelReader ui.Reader[ui.Element]
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)), s.Padding(24)).Children(func() {
				b := ui.Button("Inspect").Key("trigger")
				panelReader = hovercard.HoverCard(b, hovercard.Options{
					ID:        "default-placement",
					Scope:     &scope,
					Placement: placement,
				}, func() {
					ui.Text("Preview body")
				})
			})
		}, testkit.WithSize(640, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		btn := h.MustAccessByRole(ui.RoleButton, "Inspect")
		h.MoveTo(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
		h.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
		h.Frame()
		cardBounds := panelReader.Peek().Bounds()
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
