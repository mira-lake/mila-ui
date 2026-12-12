package threadpanel_test

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func almostEqual(a, b, tol float32) bool {
	return float32(math.Abs(float64(a-b))) <= tol
}

func sampleCompanionCards(envOpen, collabOpen *bool, onWorkerClick func(string), onOpenPanel func()) []threadpanel.CompanionCard {
	return []threadpanel.CompanionCard{
		{
			ID:    "env",
			Title: "Environment",
			Icon:  icons.Monitor(),
			Render: func() {
				threadpanel.EnvironmentCard(envOpen, threadpanel.EnvironmentCardOptions{
					Environment: "Worktree",
					Node:        "usw1",
					Branch:      "feat/canvas",
					Model:       "Pro-1",
					Directory:   "~/workspaces/demo",
				}).Key("card-env")
			},
		},
		{
			ID:    "collab",
			Title: "Collaboration",
			Icon:  icons.Users(),
			Render: func() {
				threadpanel.CompanionCollabCard(collabOpen, threadpanel.CompanionCollabCardOptions{
					Workers: []threadpanel.WorkerItem{
						{
							ID:           "w-1",
							Title:        "Layout geometry check",
							ProviderIcon: icons.Terminal(),
							Runtime:      status.RuntimeCLI,
							Duration:     "1m 12s",
							Tone:         status.SessionRunning,
						},
						{
							ID:        "w-2",
							Title:     "Gate verification",
							KindLabel: "Worker",
							Duration:  "38s",
							Tone:      status.SessionWaiting,
						},
					},
					TotalWorkers:  4,
					OnOpenPanel:   onOpenPanel,
					OnClickWorker: onWorkerClick,
					ReduceMotion:  true,
				}).Key("card-collab")
			},
		},
	}
}

func TestSessionCanvasFarRightScrollbarAndSynchronizedTrack(t *testing.T) {
	var state threadpanel.SessionCanvasState
	var prefs threadpanel.CompanionPrefs
	envOpen, collabOpen := false, true
	var canvasH, bodyH, dockH ui.Element

	tt := panelTester(t, func() {
		cards := sampleCompanionCards(&envOpen, &collabOpen, nil, nil)
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		el := threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
			Body: func() {
				ui.Column().Key("body-box").Style(s.Width(s.Fill), s.Gap(theme.SpaceTight)).Ref(&bodyH).Children(func() {
					for i := range 24 {
						ui.Textf("Turn %d message content", i).Key(fmt.Sprintf("turn-%d", i)).
							Style(s.FontSize(theme.TokensOf().Peek().Typography.Body))
					}
				})
			},
			BottomDock: func() {
				ui.Box().Key("dock-box").Style(s.Width(s.Fill), s.Height(64)).Ref(&dockH).Children(func() {
					ui.Text("Bottom dock composer").Style(s.FontSize(theme.TokensOf().Peek().Typography.Body))
				})
			},
			Companion: threadpanel.CompanionOptions{
				Prefs:        &prefs,
				Cards:        cards,
				ReduceMotion: true,
			},
			ReduceMotion: true,
		}).Key("canvas").Ref(&canvasH)
		_ = el
	}, 1100, 760, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	// Docked companion is open by default on wide canvas.
	if !prefs.IsUserOpen() || prefs.UserClosed {
		t.Fatal("expected zero-value CompanionPrefs to default IsUserOpen=true")
	}
	dockedComp, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel")
	if !ok {
		t.Fatal("expected docked companion complementary region at 1100 DIP")
	}
	anchorDocked, ok := tt.AccessByRole(ui.RoleButton, "Collapse companion panel")
	if !ok {
		t.Fatal("missing docked collapse anchor button")
	}

	// Critical rule 1: Scrollbar container spans 100% of canvas width when docked.
	if !almostEqual(state.ScrollBounds().X+state.ScrollBounds().W, canvasH.Bounds().X+canvasH.Bounds().W, 1) {
		t.Fatalf("docked scroll right edge = %.1f, want canvas right edge %.1f (scroll=%+v canvas=%+v)",
			state.ScrollBounds().X+state.ScrollBounds().W, canvasH.Bounds().X+canvasH.Bounds().W, state.ScrollBounds(), canvasH.Bounds())
	}
	if !almostEqual(state.ScrollBounds().X, canvasH.Bounds().X, 1) {
		t.Fatalf("docked scroll left edge = %.1f, want %.1f", state.ScrollBounds().X, canvasH.Bounds().X)
	}

	// Body and BottomDock share one synchronized track and never overlap docked companion.
	if !almostEqual(bodyH.Bounds().X, dockH.Bounds().X, 1) || !almostEqual(bodyH.Bounds().W, dockH.Bounds().W, 1) {
		t.Fatalf("body and dock misaligned while docked: body=%+v dock=%+v", bodyH.Bounds(), dockH.Bounds())
	}
	if bodyH.Bounds().X+bodyH.Bounds().W > dockedComp.Bounds.X+0.5 {
		t.Fatalf("body overlaps docked companion: bodyRight=%.1f dockedLeft=%.1f", bodyH.Bounds().X+bodyH.Bounds().W, dockedComp.Bounds.X)
	}
	if dockH.Bounds().X+dockH.Bounds().W > dockedComp.Bounds.X+0.5 {
		t.Fatalf("dock overlaps docked companion: dockRight=%.1f dockedLeft=%.1f", dockH.Bounds().X+dockH.Bounds().W, dockedComp.Bounds.X)
	}
	dockedBodyX := bodyH.Bounds().X

	// Collapse docked companion via anchor button.
	if err := tt.Click("Collapse companion panel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()

	if prefs.IsUserOpen() || !prefs.UserClosed {
		t.Fatal("expected UserClosed=true after collapsing docked companion")
	}
	if _, stillDocked := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); stillDocked {
		t.Fatal("docked companion should unmount when collapsed")
	}
	anchorCollapsed, ok := tt.AccessByRole(ui.RoleButton, "Expand companion panel")
	if !ok {
		t.Fatal("missing expand anchor button after collapse")
	}

	// Anchor button keeps exact 0px shift between docked and collapsed states.
	if !almostEqual(anchorDocked.Bounds.X, anchorCollapsed.Bounds.X, 0.5) || !almostEqual(anchorDocked.Bounds.Y, anchorCollapsed.Bounds.Y, 0.5) {
		t.Fatalf("anchor shifted across docked/collapsed: docked=%+v collapsed=%+v", anchorDocked.Bounds, anchorCollapsed.Bounds)
	}

	// Scroll container STILL spans 100% of canvas width when collapsed.
	if !almostEqual(state.ScrollBounds().X+state.ScrollBounds().W, canvasH.Bounds().X+canvasH.Bounds().W, 1) {
		t.Fatalf("collapsed scroll right edge = %.1f, want canvas right edge %.1f",
			state.ScrollBounds().X+state.ScrollBounds().W, canvasH.Bounds().X+canvasH.Bounds().W)
	}

	// Body and BottomDock re-center rightward together on one exact track.
	if !almostEqual(bodyH.Bounds().X, dockH.Bounds().X, 1) || !almostEqual(bodyH.Bounds().W, dockH.Bounds().W, 1) {
		t.Fatalf("body and dock misaligned while collapsed: body=%+v dock=%+v", bodyH.Bounds(), dockH.Bounds())
	}
	if bodyH.Bounds().X <= dockedBodyX+10 {
		t.Fatalf("expected body to re-center rightward when docked companion collapses: dockedX=%.1f collapsedX=%.1f", dockedBodyX, bodyH.Bounds().X)
	}
}

func TestSessionCanvasFloatingCompanionHeightAndPassthrough(t *testing.T) {
	var state threadpanel.SessionCanvasState
	var prefs threadpanel.CompanionPrefs
	envOpen := false
	tt := panelTester(t, func() {
		cards := []threadpanel.CompanionCard{
			{
				ID:    "env",
				Title: "Environment",
				Icon:  icons.Monitor(),
				Render: func() {
					threadpanel.EnvironmentCard(&envOpen, threadpanel.EnvironmentCardOptions{
						Environment: "Local",
						Branch:      "main",
					}).Key("env-short")
				},
			},
		}
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
			Body: func() {
				ui.Column().Key("tall-body").Style(s.Width(s.Fill), s.Gap(theme.SpaceControl)).Children(func() {
					for i := range 60 {
						ui.Textf("Transcript line %d", i).Key(fmt.Sprintf("line-%d", i)).
							Style(s.FontSize(theme.TokensOf().Peek().Typography.Body))
					}
				})
			},
			Companion: threadpanel.CompanionOptions{
				Prefs:        &prefs,
				Cards:        cards,
				ReduceMotion: true,
			},
			ReduceMotion: true,
		}).Key("canvas")
	}, 1000, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	dockedComp, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel")
	if !ok {
		t.Fatal("expected docked companion region")
	}
	// Single folded card (~42 DIP) must NOT stretch to full canvas height (800 DIP).
	if dockedComp.Bounds.H > 200 {
		t.Fatalf("docked companion stretched instead of natural content height: bounds=%+v", dockedComp.Bounds)
	}
	if state.Scroll.MaxY() <= 0 {
		t.Fatalf("expected scrollable canvas body, got MaxY=%.1f", state.Scroll.MaxY())
	}

	// Wheel directly beneath the docked companion stack must pass through to SessionCanvas scroll.
	belowX := dockedComp.Bounds.X + dockedComp.Bounds.W/2
	belowY := dockedComp.Bounds.Y + dockedComp.Bounds.H + 80
	if belowY >= 780 {
		t.Fatalf("unexpectedly small space below companion: %+v", dockedComp.Bounds)
	}
	tt.Wheel(ui.Point{X: belowX, Y: belowY}, 0, 180, false, 0)
	tt.Frame()
	if state.Scroll.Y() <= 0 {
		t.Fatalf("expected wheel below floating docked companion to scroll canvas, got Scroll.Y()=%.1f", state.Scroll.Y())
	}

	// Tall docked cards cap at availH - 56 instead of overflowing viewport.
	var tallState threadpanel.SessionCanvasState
	var tallPrefs threadpanel.CompanionPrefs
	tallTT := panelTester(t, func() {
		tallCards := []threadpanel.CompanionCard{
			{
				ID:    "tall",
				Title: "Tall card",
				Icon:  icons.Layers(),
				Render: func() {
					ui.Box().Key("tall-content").Style(s.Width(s.Fill), s.Height(1200))
				},
			},
		}
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.SessionCanvas(&tallState, threadpanel.SessionCanvasOptions{
			Body: func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(200))
			},
			Companion: threadpanel.CompanionOptions{
				Prefs:        &tallPrefs,
				Cards:        tallCards,
				ReduceMotion: true,
			},
			ReduceMotion: true,
		}).Key("tall-canvas")
	}, 1000, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tallTT.Frame()
	tallTT.Frame()
	tallDocked, ok := tallTT.AccessByRole(ui.RoleComplementary, "Companion panel")
	if !ok {
		t.Fatal("expected docked companion region for tall card")
	}
	wantCap := float32(600 - 56)
	if tallDocked.Bounds.H > wantCap+1 {
		t.Fatalf("tall docked companion height = %.1f, want <= %.1f", tallDocked.Bounds.H, wantCap)
	}
}

func TestSessionCanvasWideNarrowBreakpointAndTransientDismissal(t *testing.T) {
	var state threadpanel.SessionCanvasState
	var prefs threadpanel.CompanionPrefs
	envOpen, collabOpen := false, true
	tt := panelTester(t, func() {
		cards := sampleCompanionCards(&envOpen, &collabOpen, nil, nil)
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
			Body: func() {
				ui.Text("Session content").Style(s.FontSize(theme.TokensOf().Peek().Typography.Body))
			},
			Companion: threadpanel.CompanionOptions{
				Prefs:        &prefs,
				Cards:        cards,
				ReduceMotion: true,
			},
			ReduceMotion: true,
		}).Key("canvas")
	}, 960, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	// Wide (>= 880 DIP): docked companion is open.
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); !ok {
		t.Fatal("expected docked companion at 960 DIP")
	}

	// Open right-click config popover in wide mode, then narrow across 880 DIP breakpoint.
	if err := tt.RightClick("Collapse companion panel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !state.Companion.ConfigOpen {
		t.Fatal("expected config popover to open on right-click")
	}

	// Narrow (< 880 DIP): docked companion auto-collapses without overwriting UserClosed,
	// and transient config popover dismisses cleanly.
	tt.Resize(800, 720)
	tt.Frame()
	tt.Frame()

	if !prefs.IsUserOpen() || prefs.UserClosed {
		t.Fatal("auto-collapse in narrow mode must preserve prefs.IsUserOpen()=true")
	}
	if state.Companion.ConfigOpen {
		t.Fatal("expected config popover to dismiss across wide->narrow transition")
	}
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); ok {
		t.Fatal("docked companion must auto-collapse below 880 DIP")
	}

	// Click anchor in narrow mode -> opens 296-DIP floating overlay popover.
	if err := tt.Click("Open companion panel overlay"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !state.Companion.OverlayOpen {
		t.Fatal("expected narrow overlay popover to open on click")
	}
	overlayRect, ok := tt.Find("Companion panel")
	if !ok {
		t.Fatal("expected narrow overlay panel in accessibility/layout tree")
	}
	if !almostEqual(overlayRect.W, threadpanel.CompanionDefaultOverlayWidth, 2) {
		t.Fatalf("narrow overlay width = %.1f, want %.1f", overlayRect.W, threadpanel.CompanionDefaultOverlayWidth)
	}

	// Escape dismisses narrow overlay.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if state.Companion.OverlayOpen {
		t.Fatal("expected Escape to dismiss narrow overlay")
	}

	// Re-open narrow overlay, then widen back to >= 880 DIP: overlay auto-dismisses and docked restores.
	if err := tt.Click("Open companion panel overlay"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !state.Companion.OverlayOpen {
		t.Fatal("expected narrow overlay open before widening")
	}

	tt.Resize(960, 720)
	tt.Frame()
	tt.Frame()

	if state.Companion.OverlayOpen {
		t.Fatal("expected narrow overlay to auto-dismiss when widening >= 880 DIP")
	}
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); !ok {
		t.Fatal("expected docked companion to auto-restore when widening >= 880 DIP")
	}
}

func TestCompanionConfigPopoverReorderToggleAndGlobalDisable(t *testing.T) {
	var state threadpanel.SessionCanvasState
	var prefs threadpanel.CompanionPrefs
	envOpen, collabOpen := false, false
	prefsChanged := 0

	tt := panelTester(t, func() {
		cards := sampleCompanionCards(&envOpen, &collabOpen, nil, nil)
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
			Body: func() {
				ui.Text("Body text").Style(s.FontSize(theme.TokensOf().Peek().Typography.Body))
			},
			Companion: threadpanel.CompanionOptions{
				Prefs:         &prefs,
				Cards:         cards,
				ReduceMotion:  true,
				OnPrefsChange: func(threadpanel.CompanionPrefs) { prefsChanged++ },
			},
			ReduceMotion: true,
		}).Key("canvas")
	}, 1000, 740, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	// Open right-click config popover.
	if err := tt.RightClick("Collapse companion panel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !state.Companion.ConfigOpen {
		t.Fatal("expected config popover open")
	}
	if !slices.Equal(prefs.Order, []string{"env", "collab"}) {
		t.Fatalf("initial order = %v, want [env collab]", prefs.Order)
	}

	// Reorder Collaboration above Environment via pointer drag on HandleRow.
	envRow, ok := tt.Find("Environment")
	if !ok {
		t.Fatal("missing Environment text")
	}
	// Find row bounds inside the config popover (which is higher Z and contains "Collaboration" switch).
	envSw, ok := tt.AccessByRole(ui.RoleSwitch, "Environment")
	if !ok {
		t.Fatal("missing Environment switch in config popover")
	}
	collabSw, ok := tt.AccessByRole(ui.RoleSwitch, "Collaboration")
	if !ok {
		t.Fatal("missing Collaboration switch in config popover")
	}
	_ = envRow
	dragX := collabSw.Bounds.X - 60
	startY := collabSw.Bounds.Y + collabSw.Bounds.H/2
	endY := envSw.Bounds.Y + envSw.Bounds.H/2 - 6
	tt.Press(ui.Point{X: dragX, Y: startY}, 0)
	tt.MoveTo(ui.Point{X: dragX, Y: startY - 10})
	tt.MoveTo(ui.Point{X: dragX, Y: endY})
	tt.Release(ui.Point{X: dragX, Y: endY})
	tt.Frame()
	tt.Frame()

	if !slices.Equal(prefs.Order, []string{"collab", "env"}) {
		t.Fatalf("order after drag reorder = %v, want [collab env]", prefs.Order)
	}

	// Toggle per-card visibility switch for Environment -> hides Environment card.
	envSw, ok = tt.AccessByRole(ui.RoleSwitch, "Environment")
	if !ok {
		t.Fatal("missing Environment switch after reorder")
	}
	tt.ClickAt(ui.Point{X: envSw.Bounds.X + envSw.Bounds.W/2, Y: envSw.Bounds.Y + envSw.Bounds.H/2})
	tt.Frame()
	tt.Frame()

	if prefs.IsVisible("env") {
		t.Fatal("expected Environment card hidden after toggling switch off")
	}

	// Toggle global disable switch -> collapses docked stack while keeping anchor button visible.
	globalSw, ok := tt.AccessByRole(ui.RoleSwitch, "Disable docked panel globally")
	if !ok {
		t.Fatal("missing global disable switch")
	}
	tt.ClickAt(ui.Point{X: globalSw.Bounds.X + globalSw.Bounds.W/2, Y: globalSw.Bounds.Y + globalSw.Bounds.H/2})
	tt.Frame()
	tt.Frame()

	if !prefs.GlobalDisabled {
		t.Fatal("expected prefs.GlobalDisabled=true after toggling global switch")
	}
	if !prefs.IsUserOpen() || prefs.UserClosed {
		t.Fatal("global disable must preserve prefs.IsUserOpen()=true")
	}
	if _, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); ok {
		t.Fatal("docked companion must collapse when GlobalDisabled=true")
	}
	if prefsChanged == 0 {
		t.Fatal("expected OnPrefsChange callback to fire")
	}

	// Dismiss config popover, verify faint anchor button remains visible and opens 296-DIP overlay.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if state.Companion.ConfigOpen {
		t.Fatal("expected Escape to dismiss config popover")
	}
	if err := tt.Click("Open companion panel overlay"); err != nil {
		t.Fatalf("anchor button must stay visible and clickable when globally disabled: %v", err)
	}
	tt.Frame()
	if !state.Companion.OverlayOpen {
		t.Fatal("expected clicking anchor while globally disabled to open floating overlay")
	}
}

func TestSessionCanvasFullBleedMode(t *testing.T) {
	var state threadpanel.SessionCanvasState
	var prefs threadpanel.CompanionPrefs
	envOpen := false
	var canvasH, terminalH ui.Element

	tt := panelTester(t, func() {
		cards := []threadpanel.CompanionCard{
			{
				ID:    "env",
				Title: "Environment",
				Icon:  icons.Monitor(),
				Render: func() {
					threadpanel.EnvironmentCard(&envOpen, threadpanel.EnvironmentCardOptions{
						Environment: "Local",
					}).Key("env-fb")
				},
			},
		}
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
			FullBleed: true,
			Body: func() {
				ui.Box().Key("terminal-viewport").Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&terminalH).Children(func() {
					ui.Text("Terminal PTY viewport").Style(s.FontSize(theme.TokensOf().Peek().Typography.Body))
				})
			},
			Companion: threadpanel.CompanionOptions{
				Prefs:        &prefs,
				Cards:        cards,
				ReduceMotion: true,
			},
			ReduceMotion: true,
		}).Key("canvas").Ref(&canvasH)
	}, 1000, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	// No outer ui.ScrollView is mounted in FullBleed mode.
	if state.ScrollBounds().W != 0 || state.ScrollBounds().H != 0 {
		t.Fatalf("expected no outer ui.ScrollView in FullBleed mode, got state.ScrollBounds()=%+v", state.ScrollBounds())
	}

	// Body fills full canvas height and reserves right space for the docked companion.
	if !almostEqual(terminalH.Bounds().H, canvasH.Bounds().H, 1) {
		t.Fatalf("full-bleed height = %.1f, want canvas height %.1f", terminalH.Bounds().H, canvasH.Bounds().H)
	}
	dockedComp, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel")
	if !ok {
		t.Fatal("expected docked companion in FullBleed wide mode")
	}
	if terminalH.Bounds().X+terminalH.Bounds().W > dockedComp.Bounds.X+0.5 {
		t.Fatalf("full-bleed viewport overlaps docked companion: termRight=%.1f dockedLeft=%.1f",
			terminalH.Bounds().X+terminalH.Bounds().W, dockedComp.Bounds.X)
	}

	// Collapsing docked companion lets full-bleed viewport reclaim full canvas width.
	if err := tt.Click("Collapse companion panel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !almostEqual(terminalH.Bounds().W, canvasH.Bounds().W, 1) {
		t.Fatalf("full-bleed collapsed width = %.1f, want full canvas width %.1f", terminalH.Bounds().W, canvasH.Bounds().W)
	}
}

func TestSessionCanvasLeftRailTopLeftAndAutoHide(t *testing.T) {
	var state threadpanel.SessionCanvasState
	var prefs threadpanel.CompanionPrefs
	envOpen := false
	var railH, bodyH ui.Element

	tt := panelTester(t, func() {
		cards := []threadpanel.CompanionCard{
			{
				ID:    "env",
				Title: "Environment",
				Icon:  icons.Monitor(),
				Render: func() {
					threadpanel.EnvironmentCard(&envOpen, threadpanel.EnvironmentCardOptions{Environment: "Local"}).Key("env-rail")
				},
			},
		}
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
			LeftRail: func() {
				ui.Box().Key("rail-probe").Style(s.Width(28), s.Height(120)).Role(ui.RoleNavigation).Label("Turn rail").Ref(&railH)
			},
			Body: func() {
				ui.Box().Key("body-probe").Style(s.Width(s.Fill), s.Height(400)).Ref(&bodyH).Children(func() {
					ui.Text("Primary transcript").Style(s.FontSize(theme.TokensOf().Peek().Typography.Body))
				})
			},
			Companion: threadpanel.CompanionOptions{
				Prefs:        &prefs,
				Cards:        cards,
				ReduceMotion: true,
			},
			ReduceMotion: true,
		}).Key("canvas")
	}, 1100, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	// Wide primary column (1100 - 294 = 806 >= 440): LeftRail mounts strictly at top-left without overlapping Body.
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Turn rail"); !ok {
		t.Fatal("expected LeftRail visible when primary width >= 440 DIP")
	}
	if !almostEqual(railH.Bounds().X, threadpanel.SessionCanvasDefaultLeftRailLeft, 1) ||
		!almostEqual(railH.Bounds().Y, threadpanel.SessionCanvasDefaultLeftRailTop, 1) {
		t.Fatalf("left rail bounds = %+v, want top-left near (%.1f, %.1f)",
			railH.Bounds(), threadpanel.SessionCanvasDefaultLeftRailLeft, threadpanel.SessionCanvasDefaultLeftRailTop)
	}
	if railH.Bounds().X+railH.Bounds().W > bodyH.Bounds().X+0.5 {
		t.Fatalf("left rail overlaps body: railRight=%.1f bodyLeft=%.1f", railH.Bounds().X+railH.Bounds().W, bodyH.Bounds().X)
	}

	// Standard docked 796 DIP desktop canvas (primaryW = 796 - 294 = 502 >= 440): LeftRail stays visible cleanly.
	tt.Resize(796, 720)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Turn rail"); !ok {
		t.Fatal("expected LeftRail visible at standard 796 DIP docked canvas (primaryW=502 >= 440)")
	}

	// Narrow canvas below 440 DIP without companion: LeftRail auto-hides cleanly.
	tt.Resize(420, 720)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Turn rail"); ok {
		t.Fatal("expected LeftRail to auto-hide when primary width drops below 440 DIP")
	}

	// Widening back to 500 DIP (>= 440, still < 880 so companion stays undocked): LeftRail reappears.
	tt.Resize(500, 720)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Turn rail"); !ok {
		t.Fatal("expected LeftRail to reappear once primary width >= 440 DIP")
	}
}

func TestCompanionCardsLayoutAlignmentAndThemes(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		t.Run(fmt.Sprintf("mode-%v", mode), func(t *testing.T) {
			envOpen, collabOpen := true, true
			showRuntimeTags := ui.NewSignal(false)
			clickedWorker := ""
			openedPanel := false
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
				ui.Column().Key("cards").Style(s.Width(280), s.Gap(theme.SpaceTight)).Children(func() {
					threadpanel.EnvironmentCard(&envOpen, threadpanel.EnvironmentCardOptions{
						Environment: "Worktree",
						Node:        "usw1",
						Branch:      "feat/session-canvas",
						Model:       "Pro-1",
						Directory:   "~/workspaces/demo",
					}).Key("env")
					ui.DynamicOn(showRuntimeTags.Get, func(showTags bool) {
						threadpanel.CompanionCollabCard(&collabOpen, threadpanel.CompanionCollabCardOptions{
							ShowRuntimeTags: showTags,
							Workers: []threadpanel.WorkerItem{
								{
									ID:           "w-cli",
									Title:        "Build verification",
									ProviderIcon: icons.Terminal(),
									Relation:     threadpanel.CollabRelationChildSession,
									Runtime:      status.RuntimeCLI,
									Duration:     "1m 05s",
									Tone:         status.SessionRunning,
								},
								{
									ID:        "w-bg",
									Title:     "Docs check",
									KindLabel: "Review",
									Duration:  "22s",
									Tone:      status.SessionWaiting,
								},
								{
									ID:       "w-sub",
									Title:    "Lint pass",
									Relation: threadpanel.CollabRelationSubagent,
									Runtime:  status.RuntimeExec, // never shown for subagents
									Duration: "9s",
									Tone:     status.SessionRunning,
								},
							},
							TotalWorkers:  3,
							OnOpenPanel:   func() { openedPanel = true },
							OnClickWorker: func(id string) { clickedWorker = id },
							ReduceMotion:  true,
						}).Key("collab")
					})
				})
			}, 320, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			if !tt.HasText("Worktree") || !tt.HasText("usw1") || !tt.HasText("feat/session-canvas") || !tt.HasText("Pro-1") {
				t.Fatal("expected EnvironmentCard metadata rows to render")
			}
			// Default ShowRuntimeTags=false hides runtime/kind pills while showing active durations.
			if tt.HasText("CLI") || tt.HasText("Review") || tt.HasText("Exec") {
				t.Fatalf("runtime/kind pills must stay hidden by default on CompanionCollabCard, texts=%v", tt.Texts())
			}
			if !tt.HasText("1m 05s") || !tt.HasText("22s") {
				t.Fatal("expected CompanionCollabCard active durations to render")
			}

			// Opting in via ShowRuntimeTags=true reveals non-subagent tags while keeping subagents free of Exec.
			showRuntimeTags.Set(true)
			tt.Frame()
			if !tt.HasText("CLI") || !tt.HasText("Review") {
				t.Fatalf("expected CLI and Review tags when ShowRuntimeTags=true, texts=%v", tt.Texts())
			}
			if tt.HasText("Exec") {
				t.Fatalf("native subagent must never show Exec even when ShowRuntimeTags=true, texts=%v", tt.Texts())
			}

			// Verify trailing status dot sits strictly to the RIGHT of the row title and duration.
			titleBounds, ok := tt.Find("Build verification")
			if !ok {
				t.Fatal("missing worker title bounds")
			}
			runtimeBounds, ok := tt.Find("CLI")
			if !ok {
				t.Fatal("missing worker runtime tag bounds")
			}
			durationBounds, ok := tt.Find("1m 05s")
			if !ok {
				t.Fatal("missing worker duration bounds")
			}
			runningDotBounds, ok := tt.Find("Running")
			if !ok {
				t.Fatal("missing trailing Running status dot")
			}
			if runtimeBounds.X <= titleBounds.X {
				t.Fatalf("expected runtime tag right of title: runtime=%+v title=%+v", runtimeBounds, titleBounds)
			}
			if runningDotBounds.X <= titleBounds.X {
				t.Fatalf("expected trailing status dot right of title: dot=%+v title=%+v", runningDotBounds, titleBounds)
			}
			if runningDotBounds.X < durationBounds.X+durationBounds.W-1 {
				t.Fatalf("expected status dot trailing after duration: dot=%+v duration=%+v", runningDotBounds, durationBounds)
			}

			// Clicking worker row fires OnClickWorker; clicking header arrow fires OnOpenPanel.
			if err := tt.Click("Build verification"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if clickedWorker != "w-cli" {
				t.Fatalf("clickedWorker = %q, want %q", clickedWorker, "w-cli")
			}
			if err := tt.Click("Open collaboration panel"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !openedPanel {
				t.Fatal("expected OnOpenPanel callback to fire")
			}
		})
	}
}

func TestCompanionCollabCardMinimalismCompletedAndSlowHoverCard(t *testing.T) {
	collabOpen := true
	var hoverScope hovercard.Scope
	var unreadLabel, errLabel string

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		unreadLabel = status.SessionStatusText(status.SessionUnread)
		errLabel = status.SessionStatusText(status.SessionError)
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Key("left-canvas").Style(s.Grow(1), s.Height(s.Fill))
			ui.Column().Key("b2-lane").Style(s.Width(280), s.Padding(theme.SpaceTight)).Children(func() {
				threadpanel.CompanionCollabCard(&collabOpen, threadpanel.CompanionCollabCardOptions{
					HoverScope: &hoverScope,
					Workers: []threadpanel.WorkerItem{
						{
							ID:           "w-child",
							Title:        "Schema sync",
							Relation:     threadpanel.CollabRelationChildSession,
							Subscription: threadpanel.CollabSubscriptionSubscribed,
							DeliveryMode: threadpanel.CollabDeliveryQueued,
							Origin:       threadpanel.CollabOriginFork,
							Runtime:      status.RuntimeAgent,
							Worktree:     "wt/schema",
							Duration:     "2m 10s",
							Tone:         status.SessionRunning,
							Summary:      "Syncing API schema fields",
							UpdatedText:  "Started · 2m",
						},
						{
							ID:           "w-sub",
							Title:        "Quick vet",
							Relation:     threadpanel.CollabRelationSubagent,
							Subscription: threadpanel.CollabSubscriptionUnwatched, // forced Subscribed
							Runtime:      status.RuntimeExec,                      // stripped for Subagent
							Tone:         status.SessionUnread,                    // sanitized to Idle
							Duration:     "14s",
							Summary:      "Running static analyzers",
							UpdatedText:  "Started · now",
						},
						{
							ID:            "w-done",
							Title:         "Settled audit",
							Relation:      threadpanel.CollabRelationChildSession,
							Subscription:  threadpanel.CollabSubscriptionUnwatched,
							Runtime:       status.RuntimeExec,
							Tone:          status.SessionIdle,
							Completed:     true,
							Duration:      "9m 99s", // hidden on main row when completed
							TotalDuration: "1m 42s",
							Summary:       "Audit completed cleanly",
							UpdatedText:   "Finished · 5m",
						},
						{
							ID:        "w-err",
							Title:     "Broken check",
							Relation:  threadpanel.CollabRelationSubagent,
							Tone:      status.SessionError,
							Completed: true,
						},
					},
					TotalWorkers: 4,
					ReduceMotion: true,
				}).Key("collab")
			})
		})
	}, 860, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Zero unread indicators anywhere; SessionUnread sanitized to SessionIdle.
	if _, found := tt.Find(unreadLabel); found {
		t.Fatalf("CompanionCollabCard must sanitize SessionUnread to SessionIdle, found %q", unreadLabel)
	}
	// Completed row hides active Duration on main row and shows quiet Completed CircleCheck;
	// completed error row keeps error dot.
	if tt.HasText("9m 99s") {
		t.Fatal("completed B2 worker must hide main-row Duration")
	}
	if _, ok := tt.Find("Completed"); !ok {
		t.Fatal("completed non-error B2 worker missing quiet Completed CircleCheck indicator")
	}
	if _, ok := tt.Find(errLabel); !ok {
		t.Fatalf("completed error B2 worker missing %q status dot", errLabel)
	}

	// Slow HoverCard on B2 row stays closed right before SlowOpenDelay, opens strictly to the LEFT after SlowOpenDelay.
	childRow, ok := tt.Find("Schema sync")
	if !ok {
		t.Fatal("missing Schema sync B2 worker row")
	}
	tt.MoveTo(ui.Point{X: childRow.X + 24, Y: childRow.Y + childRow.H/2})
	tt.Advance(hovercard.SlowOpenDelay - 50*time.Millisecond)
	if tt.HasText("Syncing API schema fields") {
		t.Fatal("B2 slow HoverCard opened before SlowOpenDelay elapsed")
	}
	tt.Advance(80 * time.Millisecond)
	for _, want := range []string{
		"Syncing API schema fields",
		"Watched · Queued",
		"Fork",
		"Agent",
		"wt/schema",
		"2m 10s",
		"Started · 2m",
	} {
		if !tt.HasText(want) {
			t.Fatalf("B2 child HoverCard missing %q, texts=%v", want, tt.Texts())
		}
	}
	sumRect, ok := tt.Find("Syncing API schema fields")
	if !ok || sumRect.X+sumRect.W > childRow.X {
		t.Fatalf("expected B2 StartStart HoverCard left of row (row.X=%.1f), got %+v", childRow.X, sumRect)
	}

	// Subagent B2 HoverCard enforces Subscribed · Immediate and strips Exec.
	subRow, ok := tt.Find("Quick vet")
	if !ok {
		t.Fatal("missing Quick vet B2 worker row")
	}
	tt.MoveTo(ui.Point{X: subRow.X + 24, Y: subRow.Y + subRow.H/2})
	tt.Advance(hovercard.SlowWarmDelay + 40*time.Millisecond)
	if !tt.HasText("Running static analyzers") || !tt.HasText("Watched · Immediate") {
		t.Fatalf("B2 subagent HoverCard missing expected immediate subscription details, texts=%v", tt.Texts())
	}
	if tt.HasText("Exec") || tt.HasText("Unwatched") {
		t.Fatalf("B2 subagent HoverCard must never show Exec or Unwatched, texts=%v", tt.Texts())
	}

	// Completed B2 HoverCard shows TotalDuration, Exec (non-subagent), Finished · 5m, and Summary.
	doneRow, ok := tt.Find("Settled audit")
	if !ok {
		t.Fatal("missing Settled audit B2 worker row")
	}
	tt.MoveTo(ui.Point{X: doneRow.X + 24, Y: doneRow.Y + doneRow.H/2})
	tt.Advance(hovercard.SlowWarmDelay + 40*time.Millisecond)
	for _, want := range []string{"Audit completed cleanly", "Exec", "1m 42s", "Finished · 5m"} {
		if !tt.HasText(want) {
			t.Fatalf("B2 completed HoverCard missing %q, texts=%v", want, tt.Texts())
		}
	}

	// Shared HoverScope.Close() dismisses the active B2 HoverCard cleanly.
	hoverScope.Close()
	tt.Frame()
	if tt.HasText("Audit completed cleanly") {
		t.Fatal("HoverScope.Close() did not dismiss B2 HoverCard")
	}
}

func TestCompanionStandalonePrefsDefaultHiddenAndDismissTransient(t *testing.T) {
	var state threadpanel.CompanionState
	var prefs threadpanel.CompanionPrefs
	collabOpen := true
	tt := panelTester(t, func() {
		cards := []threadpanel.CompanionCard{
			{
				ID:    "collab",
				Title: "Collaboration",
				Icon:  icons.Users(),
				Render: func() {
					threadpanel.CompanionCollabCard(&collabOpen, threadpanel.CompanionCollabCardOptions{
						TotalWorkers: 5,
						ReduceMotion: true,
					}).Key("settled-collab")
				},
			},
			{
				ID:            "plan",
				Title:         "Execution plan",
				Icon:          icons.ListTodo(),
				DefaultHidden: true,
				Render: func() {
					ui.Text("Hidden plan card body")
				},
			},
		}
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Box().Key("host").Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			threadpanel.CompanionPane(&state, threadpanel.CompanionOptions{
				Prefs:        &prefs,
				Cards:        cards,
				ReduceMotion: true,
			}).Key("standalone-companion")
		})
	}, 900, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	if !prefs.IsUserOpen() || prefs.UserClosed {
		t.Fatal("expected standalone CompanionPane to default IsUserOpen=true")
	}
	if !prefs.IsVisible("collab") || prefs.IsVisible("plan") {
		t.Fatalf("unexpected default visibility: collab=%v plan=%v", prefs.IsVisible("collab"), prefs.IsVisible("plan"))
	}
	if !tt.HasText("All settled (5 total related workers)") {
		t.Fatal("expected all-settled collaboration message")
	}
	if tt.HasText("Hidden plan card body") {
		t.Fatal("default-hidden card must not render initially")
	}

	if err := tt.RightClick("Collapse companion panel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !state.ConfigOpen {
		t.Fatal("expected ConfigOpen=true after right-click")
	}
	state.DismissTransient()
	tt.Frame()
	if state.ConfigOpen || state.OverlayOpen {
		t.Fatal("expected DismissTransient to clear ConfigOpen and OverlayOpen")
	}
}

func TestSessionCanvasExplicitWidthOverrideAndConvergence(t *testing.T) {
	t.Run("canvas-explicit-narrow-in-wide-window", func(t *testing.T) {
		var state threadpanel.SessionCanvasState
		var prefs threadpanel.CompanionPrefs
		envOpen, collabOpen := false, false
		var canvasH, bodyH, dockH ui.Element

		tt := panelTester(t, func() {
			cards := sampleCompanionCards(&envOpen, &collabOpen, nil, nil)
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
				Body: func() {
					ui.Box().Key("body").Style(s.Width(s.Fill), s.Height(120)).Ref(&bodyH)
				},
				BottomDock: func() {
					ui.Box().Key("dock").Style(s.Width(s.Fill), s.Height(48)).Ref(&dockH)
				},
				Companion: threadpanel.CompanionOptions{
					Prefs:           &prefs,
					Cards:           cards,
					AvailableWidth:  600,
					AvailableHeight: 0,
					ReduceMotion:    true,
				},
				ReduceMotion: true,
			}).Key("canvas").Ref(&canvasH)
		}, 900, 700, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		tt.Frame()
		tt.Frame()

		if _, docked := tt.AccessByRole(ui.RoleComplementary, "Companion panel"); docked {
			t.Fatal("expected narrow overlay mode when explicit AvailableWidth=600 < 880")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Open companion panel overlay"); !ok {
			t.Fatal("expected narrow overlay anchor button when explicit AvailableWidth=600")
		}
		leftMargin := bodyH.Bounds().X - canvasH.Bounds().X
		rightMargin := (canvasH.Bounds().X + canvasH.Bounds().W) - (bodyH.Bounds().X + bodyH.Bounds().W)
		if !almostEqual(leftMargin, rightMargin, 2) {
			t.Fatalf("expected symmetric body margins with zero docked reservation: left=%.1f right=%.1f body=%+v canvas=%+v",
				leftMargin, rightMargin, bodyH.Bounds(), canvasH.Bounds())
		}
		if !almostEqual(bodyH.Bounds().X, dockH.Bounds().X, 1) || !almostEqual(bodyH.Bounds().W, dockH.Bounds().W, 1) {
			t.Fatalf("body and dock misaligned: body=%+v dock=%+v", bodyH.Bounds(), dockH.Bounds())
		}
		if tt.FrameRequested() {
			t.Fatal("SessionCanvas with explicit AvailableWidth=600 and AvailableHeight=0 failed to converge (FrameRequested=true)")
		}
	})

	t.Run("canvas-explicit-wide-in-narrow-window", func(t *testing.T) {
		var state threadpanel.SessionCanvasState
		var prefs threadpanel.CompanionPrefs
		envOpen, collabOpen := false, false
		var bodyH, dockH ui.Element

		tt := panelTester(t, func() {
			cards := sampleCompanionCards(&envOpen, &collabOpen, nil, nil)
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
				Body: func() {
					ui.Box().Key("body").Style(s.Width(s.Fill), s.Height(120)).Ref(&bodyH)
				},
				BottomDock: func() {
					ui.Box().Key("dock").Style(s.Width(s.Fill), s.Height(48)).Ref(&dockH)
				},
				Companion: threadpanel.CompanionOptions{
					Prefs:           &prefs,
					Cards:           cards,
					AvailableWidth:  900,
					AvailableHeight: 0,
					ReduceMotion:    true,
				},
				ReduceMotion: true,
			}).Key("canvas")
		}, 600, 700, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		tt.Frame()
		tt.Frame()

		dockedComp, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel")
		if !ok {
			t.Fatal("expected docked companion when explicit AvailableWidth=900 >= 880")
		}
		if bodyH.Bounds().X+bodyH.Bounds().W > dockedComp.Bounds.X+0.5 {
			t.Fatalf("body overlaps docked companion under explicit AvailableWidth=900: body=%+v docked=%+v", bodyH.Bounds(), dockedComp.Bounds)
		}
		if dockH.Bounds().X+dockH.Bounds().W > dockedComp.Bounds.X+0.5 {
			t.Fatalf("dock overlaps docked companion under explicit AvailableWidth=900: dock=%+v docked=%+v", dockH.Bounds(), dockedComp.Bounds)
		}
		if tt.FrameRequested() {
			t.Fatal("SessionCanvas with explicit AvailableWidth=900 and AvailableHeight=0 failed to converge (FrameRequested=true)")
		}
	})

	t.Run("standalone-explicit-width-auto-height-converges", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			winW       int
			explicitW  float32
			wantDocked bool
		}{
			{name: "narrow-override-in-wide-win", winW: 900, explicitW: 600, wantDocked: false},
			{name: "wide-override-in-narrow-win", winW: 600, explicitW: 900, wantDocked: true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var state threadpanel.CompanionState
				var prefs threadpanel.CompanionPrefs
				envOpen, collabOpen := false, false
				tt := panelTester(t, func() {
					cards := sampleCompanionCards(&envOpen, &collabOpen, nil, nil)
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
					ui.Box().Key("host").Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						threadpanel.CompanionPane(&state, threadpanel.CompanionOptions{
							Prefs:           &prefs,
							Cards:           cards,
							AvailableWidth:  tc.explicitW,
							AvailableHeight: 0,
							ReduceMotion:    true,
						}).Key("standalone")
					})
				}, float32(tc.winW), 700, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.Frame()
				tt.Frame()
				tt.Frame()

				_, docked := tt.AccessByRole(ui.RoleComplementary, "Companion panel")
				if docked != tc.wantDocked {
					t.Fatalf("docked = %v, want %v (winW=%d explicitW=%.0f)", docked, tc.wantDocked, tc.winW, tc.explicitW)
				}
				if tt.FrameRequested() {
					t.Fatalf("standalone CompanionPane failed to converge (FrameRequested=true) for %s", tc.name)
				}
			})
		}
	})
}

func TestCompanionPaneTwoInstancesIndependentOverlayKeys(t *testing.T) {
	var leftState, rightState threadpanel.CompanionState
	var leftPrefs, rightPrefs threadpanel.CompanionPrefs
	tt := panelTester(t, func() {
		leftCards := []threadpanel.CompanionCard{
			{ID: "l-card", Title: "Left card", Icon: icons.Monitor(), Render: func() { ui.Text("Left card body") }},
		}
		rightCards := []threadpanel.CompanionCard{
			{ID: "r-card", Title: "Right card", Icon: icons.Users(), Render: func() { ui.Text("Right card body") }},
		}
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Row().Key("split-host").Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Key("left-pane").Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
				threadpanel.CompanionPane(&leftState, threadpanel.CompanionOptions{
					Prefs:          &leftPrefs,
					Cards:          leftCards,
					AvailableWidth: 580,
					Labels: threadpanel.CompanionLabels{
						Panel:         "Left companion",
						PeekTooltip:   "Peek left",
						SettingsTitle: "Left settings",
						CardsHeading:  "Left cards heading",
					},
					ReduceMotion: true,
				}).Key("companion-left")
			})
			ui.Box().Key("right-pane").Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
				threadpanel.CompanionPane(&rightState, threadpanel.CompanionOptions{
					Prefs:          &rightPrefs,
					Cards:          rightCards,
					AvailableWidth: 580,
					Labels: threadpanel.CompanionLabels{
						Panel:         "Right companion",
						PeekTooltip:   "Peek right",
						SettingsTitle: "Right settings",
						CardsHeading:  "Right cards heading",
					},
					ReduceMotion: true,
				}).Key("companion-right")
			})
		})
	}, 1160, 700, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	// Both narrow overlays open simultaneously without colliding on overlay keys.
	leftState.OverlayOpen = true
	leftState.Refresh()
	rightState.OverlayOpen = true
	rightState.Refresh()
	tt.Frame()
	if !tt.HasText("Left card body") || !tt.HasText("Right card body") {
		t.Fatalf("expected both narrow overlays rendered independently, texts=%v", tt.Texts())
	}

	// Closing left overlay leaves right overlay open; Escape then closes right overlay.
	leftState.OverlayOpen = false
	leftState.Refresh()
	tt.Frame()
	if tt.HasText("Left card body") || !tt.HasText("Right card body") {
		t.Fatalf("expected only right overlay open after closing left, texts=%v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if rightState.OverlayOpen {
		t.Fatal("expected Escape to dismiss remaining right overlay")
	}

	// Both config popovers open simultaneously without colliding on overlay keys.
	leftState.ConfigOpen = true
	leftState.Refresh()
	rightState.ConfigOpen = true
	rightState.Refresh()
	tt.Frame()
	if !tt.HasText("Left cards heading") || !tt.HasText("Right cards heading") {
		t.Fatalf("expected both config popovers rendered independently, texts=%v", tt.Texts())
	}

	// Closing right config popover leaves left config popover active; Escape then closes left.
	rightState.ConfigOpen = false
	rightState.Refresh()
	tt.Frame()
	if !tt.HasText("Left cards heading") || tt.HasText("Right cards heading") {
		t.Fatalf("expected only left config popover open after closing right, texts=%v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if leftState.ConfigOpen {
		t.Fatal("expected Escape to dismiss remaining left config popover")
	}
}

func TestCompanionPaneHiddenAndLateDisabledRetiresPopovers(t *testing.T) {
	t.Run("retained-but-hidden-and-recovery", func(t *testing.T) {
		var state threadpanel.CompanionState
		var prefs threadpanel.CompanionPrefs
		envOpen, collabOpen := false, false
		hidden := ui.NewSignal(false)
		availW := ui.NewSignal(float32(900))
		var otherBtn ui.Element

		tt := panelTester(t, func() {
			cards := sampleCompanionCards(&envOpen, &collabOpen, nil, nil)
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			ui.Column().Key("root").Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.ButtonBase().Key("other-btn").Style(s.Width(80), s.Height(28)).Label("Other control").Ref(&otherBtn)
				host := ui.Box().Key("pane-host").Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
					threadpanel.CompanionPane(&state, threadpanel.CompanionOptions{
						Prefs:              &prefs,
						Cards:              cards,
						AvailableWidthFunc: availW.Get,
						ReduceMotion:       true,
					}).Key("companion")
				})
				host.Hidden(hidden)
			})
		}, 900, 700, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		tt.Frame()

		// Open config popover, then hide the host while keeping CompanionPane built.
		if err := tt.RightClick("Collapse companion panel"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !state.ConfigOpen {
			t.Fatal("expected config popover open before hiding")
		}
		hidden.Set(true)
		tt.Frame()
		tt.Frame()
		if state.ConfigOpen {
			t.Fatal("expected retained-but-hidden host to retire ConfigOpen")
		}
		if _, ok := tt.AccessByRole(ui.RoleSwitch, "Environment"); ok {
			t.Fatal("config popover switches must not remain active while host is hidden")
		}

		// Recover visibility, switch to narrow mode, open overlay, hide again -> OverlayOpen retires.
		hidden.Set(false)
		availW.Set(600)
		tt.Frame()
		tt.Frame()
		if err := tt.Click("Open companion panel overlay"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !state.OverlayOpen {
			t.Fatal("expected narrow overlay open after recovery")
		}
		hidden.Set(true)
		tt.Frame()
		tt.Frame()
		if state.OverlayOpen {
			t.Fatal("expected retained-but-hidden host to retire OverlayOpen")
		}

		// Recover again: anchor works normally and Escape returns focus to anchor when visible.
		hidden.Set(false)
		tt.Frame()
		tt.Frame()
		if err := tt.RightClick("Open companion panel overlay"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !state.ConfigOpen {
			t.Fatal("expected config popover to reopen after recovery")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if state.ConfigOpen {
			t.Fatal("expected Escape to dismiss recovered config popover")
		}
		if anchor, ok := tt.AccessByRole(ui.RoleButton, "Open companion panel overlay"); !ok || !anchor.Focused {
			t.Fatalf("expected Escape to return focus to visible anchor after recovery, anchor=%+v ok=%v", anchor, ok)
		}
	})

	t.Run("late-disabled-blocks-switch-side-effects-and-recovers", func(t *testing.T) {
		var state threadpanel.CompanionState
		var prefs threadpanel.CompanionPrefs
		envOpen, collabOpen := false, false
		lateDisabled := ui.NewSignal(false)
		prefsChanged := 0

		tt := panelTester(t, func() {
			cards := sampleCompanionCards(&envOpen, &collabOpen, nil, nil)
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			host := ui.Box().Key("pane-host").Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				threadpanel.CompanionPane(&state, threadpanel.CompanionOptions{
					Prefs:         &prefs,
					Cards:         cards,
					ReduceMotion:  true,
					OnPrefsChange: func(threadpanel.CompanionPrefs) { prefsChanged++ },
				}).Key("companion")
			})
			host.Disabled(lateDisabled)
		}, 900, 700, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		tt.Frame()

		if err := tt.RightClick("Collapse companion panel"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		envSw, ok := tt.AccessByRole(ui.RoleSwitch, "Environment")
		if !ok {
			t.Fatal("missing Environment switch before late disable")
		}

		// Flip late Disabled(true) and click the switch in the same frame: zero prefs mutation and popover retires.
		lateDisabled.Set(true)
		tt.ClickAt(ui.Point{X: envSw.Bounds.X + envSw.Bounds.W/2, Y: envSw.Bounds.Y + envSw.Bounds.H/2})
		tt.Frame()
		tt.Frame()
		if !prefs.IsVisible("env") || prefs.GlobalDisabled || prefsChanged != 0 {
			t.Fatalf("late Disabled must block config switch side effects: envVisible=%v globalDisabled=%v prefsChanged=%d",
				prefs.IsVisible("env"), prefs.GlobalDisabled, prefsChanged)
		}
		if state.ConfigOpen {
			t.Fatal("expected late Disabled to retire ConfigOpen")
		}

		// Re-enable host and verify config popover and switches work normally again.
		lateDisabled.Set(false)
		tt.Frame()
		tt.Frame()
		if err := tt.RightClick("Collapse companion panel"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		envSw, ok = tt.AccessByRole(ui.RoleSwitch, "Environment")
		if !ok {
			t.Fatal("missing Environment switch after re-enabling")
		}
		tt.ClickAt(ui.Point{X: envSw.Bounds.X + envSw.Bounds.W/2, Y: envSw.Bounds.Y + envSw.Bounds.H/2})
		tt.Frame()
		tt.Frame()
		if prefs.IsVisible("env") || prefsChanged == 0 {
			t.Fatalf("expected switch to work after recovery: envVisible=%v prefsChanged=%d", prefs.IsVisible("env"), prefsChanged)
		}
	})
}

func TestCompanionCollabCardKeyNamespacesDedupAndAnonymousCallbacks(t *testing.T) {
	collabOpen := true
	var hoverScope hovercard.Scope
	var clickedIDs []string
	var anonOwnClicks, panelOpens int
	onOpenPanel := func() { panelOpens++ }
	includeLeading := true
	version := ui.NewSignal(0)
	var anonClickFn func()

	makeWorkers := func() []threadpanel.WorkerItem {
		var list []threadpanel.WorkerItem
		if includeLeading {
			list = append(list, threadpanel.WorkerItem{
				ID:       "lead",
				Title:    "Leading worker",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     status.SessionRunning,
				Summary:  "Leading worker summary",
			})
		}
		list = append(list,
			threadpanel.WorkerItem{
				ID:       "",
				Title:    "Anon worker",
				Relation: threadpanel.CollabRelationSubagent,
				Tone:     status.SessionRunning,
				Summary:  "Anonymous worker summary",
				OnClick:  anonClickFn,
			},
			threadpanel.WorkerItem{
				ID:       "idx-0",
				Title:    "Real idx-0",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     status.SessionRunning,
				Summary:  "Real idx-0 summary",
			},
			threadpanel.WorkerItem{
				ID:       "anon-0",
				Title:    "Real anon-0",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     status.SessionRunning,
				Summary:  "Real anon-0 summary",
			},
			threadpanel.WorkerItem{
				ID:       "same-1",
				Title:    "Duplicate title",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     status.SessionRunning,
				Summary:  "First duplicate title summary",
			},
			threadpanel.WorkerItem{
				ID:       "same-2",
				Title:    "Duplicate title",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     status.SessionWaiting,
				Summary:  "Second duplicate title summary",
			},
			threadpanel.WorkerItem{
				ID:       "same-1",
				Title:    "Duplicate ID ignored",
				Relation: threadpanel.CollabRelationChildSession,
				Tone:     status.SessionError,
			},
		)
		return list
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Key("left").Style(s.Grow(1), s.Height(s.Fill))
			ui.Column().Key("right").Style(s.Width(280), s.Padding(theme.SpaceTight)).Children(func() {
				ui.DynamicOn(version.Get, func(int) {
					threadpanel.CompanionCollabCard(&collabOpen, threadpanel.CompanionCollabCardOptions{
						Workers:       makeWorkers(),
						HoverScope:    &hoverScope,
						OnClickWorker: func(id string) { clickedIDs = append(clickedIDs, id) },
						OnOpenPanel:   onOpenPanel,
						ReduceMotion:  true,
					}).Key("collab")
				})
			})
		})
	}, 860, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	// Duplicate non-empty ID is skipped first-wins; duplicate titles with distinct IDs both mount.
	if tt.HasText("Duplicate ID ignored") {
		t.Fatal("duplicate non-empty worker ID should be deduplicated first-wins")
	}
	var dupBtns []ui.AccessInfo
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleButton && node.Name == "Duplicate title" {
			dupBtns = append(dupBtns, node)
		}
	}
	if len(dupBtns) != 2 {
		t.Fatalf("expected 2 buttons with duplicate title and distinct IDs, got %d", len(dupBtns))
	}
	for _, b := range dupBtns {
		tt.ClickAt(ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2})
		tt.Frame()
	}
	if !slices.Equal(clickedIDs, []string{"same-1", "same-2"}) {
		t.Fatalf("duplicate title clicks = %v, want [same-1 same-2]", clickedIDs)
	}

	// Anonymous row without OnClick falls back to OnOpenPanel and NEVER calls OnClickWorker("").
	if err := tt.Click("Anon worker"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if panelOpens != 1 || slices.Contains(clickedIDs, "") {
		t.Fatalf("expected anonymous row without OnClick to call OnOpenPanel only: panelOpens=%d clickedIDs=%v", panelOpens, clickedIDs)
	}

	// Anonymous row with OnClick invokes its own callback and never calls OnClickWorker("").
	anonClickFn = func() { anonOwnClicks++ }
	version.Set(1)
	tt.Frame()
	if err := tt.Click("Anon worker"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if anonOwnClicks != 1 || slices.Contains(clickedIDs, "") {
		t.Fatalf("expected anonymous row OnClick to fire without empty OnClickWorker: anonOwnClicks=%d clickedIDs=%v", anonOwnClicks, clickedIDs)
	}

	// Move pointer away after click so HoverCard's post-click suppression clears, then
	// hover anonymous worker (currently index 1), open its HoverCard, and delete the
	// preceding row so the anonymous worker shifts to index 0 alongside real "idx-0" and "anon-0".
	tt.MoveTo(ui.Point{X: 10, Y: 10})
	tt.Frame()
	anonBtn, ok := tt.AccessByRole(ui.RoleButton, "Anon worker")
	if !ok {
		t.Fatal("missing Anon worker button")
	}
	tt.MoveTo(ui.Point{X: anonBtn.Bounds.X + 20, Y: anonBtn.Bounds.Y + anonBtn.Bounds.H/2})
	tt.Advance(hovercard.SlowOpenDelay + 40*time.Millisecond)
	if !tt.HasText("Anonymous worker summary") {
		t.Fatalf("expected anonymous worker HoverCard open before deletion, texts=%v", tt.Texts())
	}

	includeLeading = false
	version.Set(2)
	tt.Frame()
	tt.Frame()
	if tt.HasText("Anonymous worker summary") {
		t.Fatal("expected previous anonymous hover card to close when preceding item deletion shifts index")
	}
	// Real idx-0 and anon-0 rows still mount cleanly alongside index-0 anonymous row and dispatch real IDs.
	if err := tt.Click("Real idx-0"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Real anon-0"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Equal(clickedIDs[len(clickedIDs)-2:], []string{"idx-0", "anon-0"}) {
		t.Fatalf("real idx-0 / anon-0 clicks = %v", clickedIDs)
	}
}

func TestCompanionPrefsNormalizePreservesOrderAndDefaults(t *testing.T) {
	cards := []threadpanel.CompanionCard{
		{ID: "env", Title: "Environment"},
		{ID: "plan", Title: "Plan", DefaultHidden: true},
		{ID: "collab", Title: "Collaboration"},
	}
	prefs := threadpanel.CompanionPrefs{
		Order: []string{"custom-unknown", "env", "", "env", "collab"},
	}
	prefs.Normalize(cards)
	if !prefs.IsUserOpen() || prefs.UserClosed {
		t.Fatal("expected Normalize to default IsUserOpen=true on first use")
	}
	if !slices.Equal(prefs.Order, []string{"custom-unknown", "env", "collab", "plan"}) {
		t.Fatalf("normalized order = %v, want [custom-unknown env collab plan]", prefs.Order)
	}
	if prefs.IsVisible("plan") || !prefs.IsVisible("env") {
		t.Fatalf("expected first-run DefaultHidden applied to plan only: plan=%v env=%v", prefs.IsVisible("plan"), prefs.IsVisible("env"))
	}

	// Steady-state Normalize must not replace the Order backing slice.
	firstElemPtr := &prefs.Order[0]
	prefs.Normalize(cards)
	if &prefs.Order[0] != firstElemPtr {
		t.Fatal("steady-state Normalize replaced already-normalized Order backing slice")
	}
}

func TestCompanionPrefsJSONRoundTripPreservesClosedAndVisibleOverrides(t *testing.T) {
	cards := []threadpanel.CompanionCard{
		{ID: "env", Title: "Environment"},
		{ID: "collab", Title: "Collaboration"},
		{ID: "plan", Title: "Plan", DefaultHidden: true},
	}

	var saved threadpanel.CompanionPrefs
	saved.EnsureDefaults(cards)
	saved.SetUserOpen(false)
	saved.Order = []string{"collab", "plan", "env"}
	saved.SetVisible("plan", true)
	saved.SetVisible("env", false)

	raw, err := json.Marshal(saved)
	if err != nil {
		t.Fatalf("marshal CompanionPrefs: %v", err)
	}

	var restored threadpanel.CompanionPrefs
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatalf("unmarshal CompanionPrefs: %v", err)
	}
	restored.EnsureDefaults(cards)

	if restored.IsUserOpen() || !restored.UserClosed {
		t.Fatal("expected restored CompanionPrefs to preserve UserClosed=true after EnsureDefaults")
	}
	if !slices.Equal(restored.Order, []string{"collab", "plan", "env"}) {
		t.Fatalf("restored order = %v, want [collab plan env]", restored.Order)
	}
	if !restored.IsVisible("plan") || restored.IsVisible("env") || !restored.IsVisible("collab") {
		t.Fatalf("restored visibility mismatch: plan=%v env=%v collab=%v", restored.IsVisible("plan"), restored.IsVisible("env"), restored.IsVisible("collab"))
	}
	metrics := threadpanel.ResolveCompanionMetrics(1000, &restored, threadpanel.CompanionOptions{})
	if !metrics.CanDock || metrics.Docked || metrics.ReserveWidth != 0 {
		t.Fatalf("restored closed prefs should not dock: %+v", metrics)
	}
}

func TestSessionCanvasRTLCompanionAndBodyDoNotOverlap(t *testing.T) {
	for _, fullBleed := range []bool{false, true} {
		name := "standard"
		if fullBleed {
			name = "fullbleed"
		}
		t.Run(name, func(t *testing.T) {
			var state threadpanel.SessionCanvasState
			var prefs threadpanel.CompanionPrefs
			envOpen, collabOpen := false, true
			var canvasH, bodyH, dockH, railH ui.Element

			tt := panelTester(t, func() {
				cards := sampleCompanionCards(&envOpen, &collabOpen, nil, nil)
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
					FullBleed: fullBleed,
					LeftRail: func() {
						ui.Box().Key("rail-box").Style(s.Width(32), s.Height(80)).Ref(&railH)
					},
					Body: func() {
						ui.Column().Key("body-box").Style(s.Width(s.Fill), s.Gap(theme.SpaceTight)).Ref(&bodyH).Children(func() {
							ui.Text("RTL body content").Key("turn-0").Style(s.FontSize(theme.TokensOf().Peek().Typography.Body))
						})
					},
					BottomDock: func() {
						ui.Box().Key("dock-box").Style(s.Width(s.Fill), s.Height(48)).Ref(&dockH).Children(func() {
							ui.Text("RTL bottom dock").Style(s.FontSize(theme.TokensOf().Peek().Typography.Body))
						})
					},
					Companion: threadpanel.CompanionOptions{
						Prefs:        &prefs,
						Cards:        cards,
						ReduceMotion: true,
					},
					ReduceMotion: true,
				}).Key("canvas-rtl").Ref(&canvasH)
			}, 1100, 760, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetDirection(ui.RightToLeft)
			tt.Frame()
			tt.Frame()

			dockedComp, ok := tt.AccessByRole(ui.RoleComplementary, "Companion panel")
			if !ok {
				t.Fatal("expected docked companion complementary region in RTL")
			}
			anchor, ok := tt.AccessByRole(ui.RoleButton, "Collapse companion panel")
			if !ok {
				t.Fatal("missing docked companion anchor button in RTL")
			}

			// In RTL, End is on the left side, so docked companion and its top-right
			// capsule controls sit near canvas left edge and body/dock stay to their right without overlap.
			if dockedComp.Bounds.X > canvasH.Bounds().X+40 {
				t.Fatalf("expected RTL docked companion near left (End) edge, got %+v in canvas %+v", dockedComp.Bounds, canvasH.Bounds())
			}
			settingsBtn, ok := tt.AccessByRole(ui.RoleButton, "Companion panel settings")
			if !ok {
				t.Fatal("missing companion settings button in RTL")
			}
			if settingsBtn.Bounds.X > canvasH.Bounds().X+40 {
				t.Fatalf("expected RTL companion settings near left (End) edge, got %+v in canvas %+v", settingsBtn.Bounds, canvasH.Bounds())
			}
			if anchor.Bounds.X > canvasH.Bounds().X+72 {
				t.Fatalf("expected RTL companion anchor inside left-aligned capsule, got %+v in canvas %+v", anchor.Bounds, canvasH.Bounds())
			}
			if bodyH.Bounds().X < dockedComp.Bounds.X+dockedComp.Bounds.W-0.5 {
				t.Fatalf("RTL body overlaps docked companion: bodyLeft=%.1f companionRight=%.1f", bodyH.Bounds().X, dockedComp.Bounds.X+dockedComp.Bounds.W)
			}
			if dockH.Bounds().X < dockedComp.Bounds.X+dockedComp.Bounds.W-0.5 {
				t.Fatalf("RTL dock overlaps docked companion: dockLeft=%.1f companionRight=%.1f", dockH.Bounds().X, dockedComp.Bounds.X+dockedComp.Bounds.W)
			}
			// LeftRail uses Start, so in RTL it sits near the right edge and clears the body.
			if railH.Bounds().W > 0 {
				if railH.Bounds().X+railH.Bounds().W < canvasH.Bounds().X+canvasH.Bounds().W-40 {
					t.Fatalf("expected RTL start rail near right edge, got %+v in canvas %+v", railH.Bounds(), canvasH.Bounds())
				}
				if !fullBleed && bodyH.Bounds().X+bodyH.Bounds().W > railH.Bounds().X+0.5 {
					t.Fatalf("RTL body overlaps start rail: bodyRight=%.1f railLeft=%.1f", bodyH.Bounds().X+bodyH.Bounds().W, railH.Bounds().X)
				}
			}
		})
	}
}

func TestCompanionConfigPopoverScrollsInShortWindowAndReturnsFocus(t *testing.T) {
	var state threadpanel.CompanionState
	var prefs threadpanel.CompanionPrefs
	const globalLabel = "Hide companion everywhere"

	makeCards := func() []threadpanel.CompanionCard {
		cards := make([]threadpanel.CompanionCard, 0, 6)
		for i := range 6 {
			id := fmt.Sprintf("card-%d", i+1)
			title := fmt.Sprintf("Companion Card %d", i+1)
			cards = append(cards, threadpanel.CompanionCard{
				ID:    id,
				Title: title,
				Icon:  icons.Layers(),
				Render: func() {
					ui.Text(title)
				},
			})
		}
		return cards
	}

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.CompanionPane(&state, threadpanel.CompanionOptions{
			Prefs: &prefs,
			Cards: makeCards(),
			Labels: threadpanel.CompanionLabels{
				GlobalDisable: globalLabel,
			},
			AvailableWidth:  420,
			AvailableHeight: 190,
			ReduceMotion:    true,
		}).Key("comp-short")
	}, 420, 190, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	const anchorLabel = "Open companion panel overlay"
	anchor, ok := tt.AccessByRole(ui.RoleButton, anchorLabel)
	if !ok {
		t.Fatal("missing narrow companion anchor button")
	}
	tt.RightClickAt(ui.Point{X: anchor.Bounds.X + anchor.Bounds.W/2, Y: anchor.Bounds.Y + anchor.Bounds.H/2})
	tt.Frame()
	tt.Frame()

	if !state.ConfigOpen {
		t.Fatal("expected ConfigOpen=true after right-clicking companion anchor")
	}

	// Scroll the config popover down inside the short 190-DIP window to reach the trailing global switch.
	globalSw, ok := tt.AccessByRole(ui.RoleSwitch, globalLabel)
	if !ok {
		t.Fatal("missing trailing global disable switch in companion config popover")
	}
	if globalSw.Bounds.Y+globalSw.Bounds.H > 184 {
		tt.Wheel(ui.Point{X: anchor.Bounds.X - 40, Y: anchor.Bounds.Y + anchor.Bounds.H + 40}, 0, 320, false, 0)
		tt.Frame()
		globalSw, ok = tt.AccessByRole(ui.RoleSwitch, globalLabel)
		if !ok {
			t.Fatal("global disable switch disappeared after scrolling config popover")
		}
	}
	if globalSw.Bounds.Y < 0 || globalSw.Bounds.Y+globalSw.Bounds.H > 190 {
		t.Fatalf("global disable switch remains clipped outside short window after scroll: %+v", globalSw.Bounds)
	}

	// Toggle the switch on, then back off so the popover stays open for the Escape focus test.
	tt.ClickAt(ui.Point{X: globalSw.Bounds.X + globalSw.Bounds.W/2, Y: globalSw.Bounds.Y + globalSw.Bounds.H/2})
	tt.Frame()
	if !prefs.GlobalDisabled {
		t.Fatal("expected GlobalDisabled=true after clicking scrolled global switch")
	}
	tt.ClickAt(ui.Point{X: globalSw.Bounds.X + globalSw.Bounds.W/2, Y: globalSw.Bounds.Y + globalSw.Bounds.H/2})
	tt.Frame()
	if prefs.GlobalDisabled {
		t.Fatal("expected GlobalDisabled=false after toggling global switch back")
	}

	// Escape closes the config popover and returns focus to the companion anchor button.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if state.ConfigOpen {
		t.Fatal("expected ConfigOpen=false after Escape")
	}
	anchor, ok = tt.AccessByRole(ui.RoleButton, anchorLabel)
	if !ok || !anchor.Focused {
		t.Fatalf("expected focus returned to companion anchor after Escape, got ok=%v focused=%v", ok, anchor.Focused)
	}
}

func TestCompanionDirectSettingsButtonAndEscapeFocus(t *testing.T) {
	var state threadpanel.CompanionState
	var prefs threadpanel.CompanionPrefs
	envOpen, collabOpen := false, true

	tt := panelTester(t, func() {
		cards := sampleCompanionCards(&envOpen, &collabOpen, nil, nil)
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.CompanionPane(&state, threadpanel.CompanionOptions{
			Prefs:           &prefs,
			Cards:           cards,
			AvailableWidth:  960,
			AvailableHeight: 680,
			ReduceMotion:    true,
		}).Key("comp-settings")
	}, 960, 680, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	// Left-clicking the dedicated settings button opens the config popover directly.
	if err := tt.Click("Companion panel settings"); err != nil {
		t.Fatalf("click settings button: %v", err)
	}
	tt.Frame()
	if !state.ConfigOpen {
		t.Fatal("expected ConfigOpen=true after clicking settings button")
	}
	if !tt.HasText("Companion cards") {
		t.Fatalf("expected config popover contents, texts=%v", tt.Texts())
	}

	// Escape closes the config popover and returns focus to the settings button.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if state.ConfigOpen {
		t.Fatal("expected ConfigOpen=false after Escape")
	}
	settingsBtn, ok := tt.AccessByRole(ui.RoleButton, "Companion panel settings")
	if !ok || !settingsBtn.Focused {
		t.Fatalf("expected focus returned to settings button after Escape, got ok=%v focused=%v", ok, settingsBtn.Focused)
	}
}

func TestCachePolicyControlSplitToggleAndMenu(t *testing.T) {
	// Nil state must panic clearly.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic on nil *CachePolicyState")
			}
		}()
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.CachePolicyControl(nil, threadpanel.CachePolicyOptions{}).Key("nil-cache")
		}, 320, 120)
		tt.Frame()
	}()

	for _, appearance := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprintf("appearance-%v", appearance), func(t *testing.T) {
			var canvasState threadpanel.SessionCanvasState
			var prefs threadpanel.CompanionPrefs
			var cacheState threadpanel.CachePolicyState
			mode := threadpanel.CachePolicyOff
			policy := ui.NewSignal(mode)
			envOpen, collabOpen := false, true

			tt := panelTester(t, func() {
				cards := sampleCompanionCards(&envOpen, &collabOpen, nil, nil)
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: appearance}))
				threadpanel.SessionCanvas(&canvasState, threadpanel.SessionCanvasOptions{
					Body: func() {
						ui.Text("Session content").Style(s.FontSize(theme.TokensOf().Peek().Typography.Body))
					},
					Companion: threadpanel.CompanionOptions{
						Prefs: &prefs,
						Cards: cards,
						LeadingActions: func() {
							threadpanel.CachePolicyControl(&cacheState, threadpanel.CachePolicyOptions{
								ModeFunc:     policy.Get,
								ReduceMotion: true,
								OnChange: func(next threadpanel.CachePolicyMode) {
									mode = next
									policy.Set(next)
								},
							}).Key("cache-policy")
						},
						ReduceMotion: true,
					},
					ReduceMotion: true,
				}).Key("canvas")
			}, 1040, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			tt.Frame()

			groupOff, ok := tt.AccessByRole(ui.RoleGroup, "Cache policy")
			if !ok {
				t.Fatal("missing Cache policy group in companion capsule")
			}
			anchorOff, ok := tt.AccessByRole(ui.RoleButton, "Collapse companion panel")
			if !ok {
				t.Fatal("missing companion collapse toggle")
			}

			// 1. Click main toggle from Off -> activates default AutoCompact without opening menu.
			if err := tt.Click("Enable auto compact"); err != nil {
				t.Fatalf("click main toggle from off: %v", err)
			}
			tt.Frame()
			if mode != threadpanel.CachePolicyAutoCompact {
				t.Fatalf("mode after first toggle click = %q, want %q", mode, threadpanel.CachePolicyAutoCompact)
			}
			if cacheState.MenuOpen {
				t.Fatal("main toggle click must not open the mode menu")
			}
			groupCompact, ok := tt.AccessByRole(ui.RoleGroup, "Cache policy")
			if !ok || !almostEqual(groupCompact.Bounds.W, groupOff.Bounds.W, 0.5) {
				t.Fatalf("expected fixed icon-only width across Off/AutoCompact: off=%+v compact=%+v", groupOff.Bounds, groupCompact.Bounds)
			}
			anchorCompact, ok := tt.AccessByRole(ui.RoleButton, "Collapse companion panel")
			if !ok || !almostEqual(anchorCompact.Bounds.X, anchorOff.Bounds.X, 0.5) {
				t.Fatalf("companion toggle shifted horizontally: off=%+v compact=%+v", anchorOff.Bounds, anchorCompact.Bounds)
			}

			// 2. Click main toggle again -> disables back to Off.
			if err := tt.Click("Disable cache policy"); err != nil {
				t.Fatalf("click main toggle to disable: %v", err)
			}
			tt.Frame()
			if mode != threadpanel.CachePolicyOff {
				t.Fatalf("mode after second toggle click = %q, want %q", mode, threadpanel.CachePolicyOff)
			}

			// 3. From Off, click caret -> open 2-item pure-text menu and select KeepWarm directly.
			if err := tt.Click("Choose cache policy"); err != nil {
				t.Fatalf("open cache policy menu: %v", err)
			}
			tt.Frame()
			if !cacheState.MenuOpen {
				t.Fatal("expected cache policy menu open after clicking caret")
			}
			if !tt.HasText("Auto compact") || !tt.HasText("Keep warm") {
				t.Fatalf("missing expected pure-text menu entries; texts=%v", tt.Texts())
			}
			if err := tt.Click("Keep warm"); err != nil {
				t.Fatalf("select Keep warm: %v", err)
			}
			tt.Frame()
			if mode != threadpanel.CachePolicyKeepWarm {
				t.Fatalf("mode after menu selection = %q, want %q", mode, threadpanel.CachePolicyKeepWarm)
			}
			if cacheState.MenuOpen {
				t.Fatal("expected cache policy menu closed after selecting mode")
			}
			groupWarm, ok := tt.AccessByRole(ui.RoleGroup, "Cache policy")
			if !ok || !almostEqual(groupWarm.Bounds.W, groupOff.Bounds.W, 0.5) {
				t.Fatalf("expected fixed icon-only width in KeepWarm: off=%+v warm=%+v", groupOff.Bounds, groupWarm.Bounds)
			}

			// 4. Disable from KeepWarm -> sticky strategy remains KeepWarm; re-enabling reactivates KeepWarm.
			if err := tt.Click("Disable cache policy"); err != nil {
				t.Fatalf("disable Keep warm: %v", err)
			}
			tt.Frame()
			if mode != threadpanel.CachePolicyOff {
				t.Fatalf("mode after disabling KeepWarm = %q, want %q", mode, threadpanel.CachePolicyOff)
			}
			if err := tt.Click("Enable keep warm"); err != nil {
				t.Fatalf("re-enable sticky Keep warm via main toggle: %v", err)
			}
			tt.Frame()
			if mode != threadpanel.CachePolicyKeepWarm {
				t.Fatalf("re-enabling via main toggle must preserve sticky KeepWarm, got %q", mode)
			}

			// 5. Switch back to AutoCompact via menu -> sticky strategy updates to AutoCompact.
			if err := tt.Click("Choose cache policy"); err != nil {
				t.Fatalf("open menu to switch back to AutoCompact: %v", err)
			}
			tt.Frame()
			if err := tt.Click("Auto compact"); err != nil {
				t.Fatalf("select Auto compact: %v", err)
			}
			tt.Frame()
			if mode != threadpanel.CachePolicyAutoCompact {
				t.Fatalf("mode after switching back to AutoCompact = %q, want %q", mode, threadpanel.CachePolicyAutoCompact)
			}
			if err := tt.Click("Disable cache policy"); err != nil {
				t.Fatalf("disable AutoCompact: %v", err)
			}
			tt.Frame()
			if err := tt.Click("Enable auto compact"); err != nil {
				t.Fatalf("re-enable sticky AutoCompact: %v", err)
			}
			tt.Frame()
			if mode != threadpanel.CachePolicyAutoCompact {
				t.Fatalf("re-enabling after switching back must use AutoCompact, got %q", mode)
			}

			// 6. DismissTransient closes menu without altering mode or sticky strategy.
			if err := tt.Click("Choose cache policy"); err != nil {
				t.Fatalf("re-open menu for DismissTransient: %v", err)
			}
			tt.Frame()
			if !cacheState.MenuOpen {
				t.Fatal("expected menu open before DismissTransient")
			}
			cacheState.DismissTransient()
			tt.Frame()
			if cacheState.MenuOpen {
				t.Fatal("expected DismissTransient to close menu")
			}
			if mode != threadpanel.CachePolicyAutoCompact {
				t.Fatalf("DismissTransient must preserve mode, got %q", mode)
			}
		})
	}
}

func TestSessionCanvasBottomScrollFade(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
	for _, m := range modes {
		t.Run(m.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode})
			tok := app.Tokens()
			var canvasState threadpanel.SessionCanvasState
			tt := panelTester(t, func() {
				theme.AdoptAppearance(app)
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas)).Children(func() {
					threadpanel.SessionCanvas(&canvasState, threadpanel.SessionCanvasOptions{
						MaxWidth:          500,
						BodyPaddingTop:    4,
						BodyPaddingBottom: 4,
						ReduceMotion:      true,
						Body: func() {
							// Tall high-contrast solid block so bottom scroll clipping is measurable.
							ui.Box().Key("tall-block").Style(s.Width(s.Fill), s.Height(900), s.Background(tok.Text.Primary))
						},
						BottomDock: func() {
							ui.Box().Key("dock").Style(s.Width(s.Fill), s.Height(50), s.Background(tok.Surface.Raised))
						},
					}).Key("canvas")
				})
			}, 640, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			tt.Frame()

			if canvasState.Scroll.MaxY() <= 2 {
				t.Fatalf("expected scrollable overflow, got MaxY=%.1f", canvasState.Scroll.MaxY())
			}
			// Sample inside the 24-DIP bottom fade band (viewport y ∈ [0,250)) yet
			// strictly above BodyPaddingBottom=4 (y < 246) so the pixel belongs to
			// tall-block at both scroll top and scroll bottom.
			sampleY := int(canvasState.ScrollBounds().Y+canvasState.ScrollBounds().H) - 10
			imgOverflow := tt.Image()
			edgePx := imgOverflow.RGBAAt(320, sampleY)
			midPx := imgOverflow.RGBAAt(320, 120)
			if edgePx == midPx {
				t.Fatalf("expected bottom scroll fade when content overflows below: edge=%+v mid=%+v", edgePx, midPx)
			}

			// Scrolling all the way to the bottom clears the fade so bottom content stays crisp.
			for range 8 {
				tt.Wheel(ui.Point{X: 320, Y: 120}, 0, 400, false, 0)
				tt.Frame()
			}
			if canvasState.Scroll.Y() < canvasState.Scroll.MaxY()-2 {
				t.Fatalf("failed to scroll to bottom: Y=%.1f MaxY=%.1f", canvasState.Scroll.Y(), canvasState.Scroll.MaxY())
			}
			tt.Frame()
			imgBottom := tt.Image()
			bottomEdgePx := imgBottom.RGBAAt(320, sampleY)
			if bottomEdgePx != midPx {
				t.Fatalf("expected bottom fade to clear at scroll end: edge=%+v mid=%+v", bottomEdgePx, midPx)
			}
		})
	}
}

func TestSessionCanvasDefaultTopPaddingClearsFloatingCompanionCapsule(t *testing.T) {
	var state threadpanel.SessionCanvasState
	var prefs threadpanel.CompanionPrefs
	envOpen, collabOpen := false, false
	var firstMsgH ui.Element

	tt := panelTester(t, func() {
		cards := sampleCompanionCards(&envOpen, &collabOpen, nil, nil)
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
			Body: func() {
				ui.Box().Key("first-msg").Style(s.Width(s.Fill), s.Height(60)).Ref(&firstMsgH)
			},
			Companion: threadpanel.CompanionOptions{
				Prefs:        &prefs,
				Cards:        cards,
				ReduceMotion: true,
			},
			ReduceMotion: true,
		}).Key("canvas")
	}, 760, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	tt.Frame()

	anchor, ok := tt.AccessByRole(ui.RoleButton, "Open companion panel overlay")
	if !ok {
		t.Fatal("expected narrow-mode companion overlay button at 760 DIP")
	}
	if firstMsgH.Bounds().Y < anchor.Bounds.Y+anchor.Bounds.H+2 {
		t.Fatalf("first message Y=%.1f overlaps top-right companion capsule bottom=%.1f",
			firstMsgH.Bounds().Y, anchor.Bounds.Y+anchor.Bounds.H)
	}
}

func TestCompanionConfigBreakpointReturnsFocusToInvokingControl(t *testing.T) {
	for _, tc := range []struct {
		name      string
		openVia   string
		wantFocus string
	}{
		{name: "settings-button", openVia: "settings", wantFocus: "Companion panel settings"},
		{name: "layers-right-click", openVia: "right-click", wantFocus: "Open companion panel overlay"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state threadpanel.SessionCanvasState
			var prefs threadpanel.CompanionPrefs
			envOpen, collabOpen := false, false

			tt := panelTester(t, func() {
				cards := sampleCompanionCards(&envOpen, &collabOpen, nil, nil)
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
					Body: func() {
						ui.Box().Key("body").Style(s.Width(s.Fill), s.Height(120))
					},
					Companion: threadpanel.CompanionOptions{
						Prefs:        &prefs,
						Cards:        cards,
						ReduceMotion: true,
					},
					ReduceMotion: true,
				}).Key("canvas")
			}, 960, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			tt.Frame()

			if tc.openVia == "settings" {
				if err := tt.Click("Companion panel settings"); err != nil {
					t.Fatalf("click settings button: %v", err)
				}
			} else {
				if err := tt.RightClick("Collapse companion panel"); err != nil {
					t.Fatalf("right-click layers button: %v", err)
				}
			}
			tt.Frame()
			if !state.Companion.ConfigOpen {
				t.Fatal("expected config popover open before crossing breakpoint")
			}

			// Narrow across 880-DIP docking breakpoint: popover dismisses and focus
			// returns to the button that opened it (settings gear vs layers toggle).
			tt.Resize(800, 720)
			tt.Frame()
			tt.Frame()
			if state.Companion.ConfigOpen {
				t.Fatal("expected config popover dismissed across 880-DIP breakpoint")
			}
			if !tt.Focused(tc.wantFocus) {
				t.Fatalf("expected focus on %q after breakpoint dismissal", tc.wantFocus)
			}
		})
	}
}
