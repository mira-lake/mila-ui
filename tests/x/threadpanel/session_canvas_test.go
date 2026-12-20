package threadpanel_test

import (
	"fmt"
	"math"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func almostEqual(a, b, tol float32) bool {
	return float32(math.Abs(float64(a-b))) <= tol
}

func sampleCompanionCards(envOpen, collabOpen *ui.Signal[bool], onWorkerClick func(string), onOpenPanel func()) []threadpanel.CompanionCard {
	return []threadpanel.CompanionCard{
		{
			ID:    "env",
			Title: "Environment",
			Icon:  icons.Monitor(),
			Render: func() {
				threadpanel.EnvironmentCard(envOpen, threadpanel.EnvironmentCardOptions{
					Environment: prop.Str("Worktree"),
					Node:        prop.Str("node-a"),
					Branch:      prop.Str("feat/canvas"),
					Model:       prop.Str("Pro-1"),
					Directory:   prop.Str("~/workspaces/demo"),
				}).Key("card-env")
			},
		},
		{
			ID:    "collab",
			Title: "Collaboration",
			Icon:  icons.Users(),
			Render: func() {
				threadpanel.CompanionCollabCard(collabOpen, []threadpanel.WorkerItem{
					{
						ID:           "w-1",
						Title:        "Layout geometry check",
						ProviderIcon: icons.Terminal(),
						Runtime:      session.RuntimeCLI,
						Duration:     "1m 12s",
						Tone:         session.Running,
					},
					{
						ID:        "w-2",
						Title:     "Gate verification",
						KindLabel: "Worker",
						Duration:  "38s",
						Tone:      session.Waiting,
					},
				}, threadpanel.CompanionCollabCardOptions{
					TotalWorkers:  func() int { return 4 },
					OnOpenPanel:   onOpenPanel,
					OnClickWorker: onWorkerClick,
				}).Key("card-collab")
			},
		},
	}
}

func TestSessionCanvasFarRightScrollbarAndSynchronizedTrack(t *testing.T) {
	var state threadpanel.SessionCanvasState
	var prefs threadpanel.CompanionPrefs
	envOpen, collabOpen := ui.NewSignal(false), ui.NewSignal(true)
	var canvasH, bodyH, dockH ui.Element

	tt := panelTester(t, func() {
		cards := sampleCompanionCards(envOpen, collabOpen, nil, nil)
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
				Prefs: &prefs,
				Cards: cards,
			},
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
	envOpen := ui.NewSignal(false)
	tt := panelTester(t, func() {
		cards := []threadpanel.CompanionCard{
			{
				ID:    "env",
				Title: "Environment",
				Icon:  icons.Monitor(),
				Render: func() {
					threadpanel.EnvironmentCard(envOpen, threadpanel.EnvironmentCardOptions{
						Environment: prop.Str("Local"),
						Branch:      prop.Str("main"),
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
				Prefs: &prefs,
				Cards: cards,
			},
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
				Prefs: &tallPrefs,
				Cards: tallCards,
			},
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
	envOpen, collabOpen := ui.NewSignal(false), ui.NewSignal(true)
	tt := panelTester(t, func() {
		cards := sampleCompanionCards(envOpen, collabOpen, nil, nil)
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
			Body: func() {
				ui.Text("Session content").Style(s.FontSize(theme.TokensOf().Peek().Typography.Body))
			},
			Companion: threadpanel.CompanionOptions{
				Prefs: &prefs,
				Cards: cards,
			},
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
	envOpen, collabOpen := ui.NewSignal(false), ui.NewSignal(false)
	prefsChanged := 0

	tt := panelTester(t, func() {
		cards := sampleCompanionCards(envOpen, collabOpen, nil, nil)
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
			Body: func() {
				ui.Text("Body text").Style(s.FontSize(theme.TokensOf().Peek().Typography.Body))
			},
			Companion: threadpanel.CompanionOptions{
				Prefs:         &prefs,
				Cards:         cards,
				OnPrefsChange: func(threadpanel.CompanionPrefs) { prefsChanged++ },
			},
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
	envOpen := ui.NewSignal(false)
	var canvasH, terminalH ui.Element

	tt := panelTester(t, func() {
		cards := []threadpanel.CompanionCard{
			{
				ID:    "env",
				Title: "Environment",
				Icon:  icons.Monitor(),
				Render: func() {
					threadpanel.EnvironmentCard(envOpen, threadpanel.EnvironmentCardOptions{
						Environment: prop.Str("Local"),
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
				Prefs: &prefs,
				Cards: cards,
			},
		}).Key("canvas").Ref(&canvasH)
	}, 1000, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	// No outer ui.ScrollView is mounted in FullBleed mode.
	if state.ScrollBounds().W != 0 || state.ScrollBounds().H != 0 || state.AtEnd() {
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
	envOpen := ui.NewSignal(false)
	var railH, bodyH ui.Element

	tt := panelTester(t, func() {
		cards := []threadpanel.CompanionCard{
			{
				ID:    "env",
				Title: "Environment",
				Icon:  icons.Monitor(),
				Render: func() {
					threadpanel.EnvironmentCard(envOpen, threadpanel.EnvironmentCardOptions{Environment: prop.Str("Local")}).Key("env-rail")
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
				Prefs: &prefs,
				Cards: cards,
			},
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
			envOpen, collabOpen := ui.NewSignal(true), ui.NewSignal(true)
			showRuntimeTags := ui.NewSignal(false)
			clickedWorker := ""
			openedPanel := false
			tt := panelTester(t, func() {
				theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
				ui.Column().Key("cards").Style(s.Width(280), s.Gap(theme.SpaceTight)).Children(func() {
					threadpanel.EnvironmentCard(envOpen, threadpanel.EnvironmentCardOptions{
						Environment: prop.Str("Worktree"),
						Node:        prop.Str("node-a"),
						Branch:      prop.Str("feat/session-canvas"),
						Model:       prop.Str("Pro-1"),
						Directory:   prop.Str("~/workspaces/demo"),
					}).Key("env")
					ui.DynamicOn(showRuntimeTags.Get, func(showTags bool) {
						threadpanel.CompanionCollabCard(collabOpen, []threadpanel.WorkerItem{
							{
								ID:           "w-cli",
								Title:        "Build verification",
								ProviderIcon: icons.Terminal(),
								Relation:     threadpanel.CollabRelationChildSession,
								Runtime:      session.RuntimeCLI,
								Duration:     "1m 05s",
								Tone:         session.Running,
							},
							{
								ID:        "w-bg",
								Title:     "Docs check",
								KindLabel: "Review",
								Duration:  "22s",
								Tone:      session.Waiting,
							},
							{
								ID:       "w-sub",
								Title:    "Lint pass",
								Relation: threadpanel.CollabRelationSubagent,
								Runtime:  session.RuntimeExec, // never shown for subagents
								Duration: "9s",
								Tone:     session.Running,
							},
						}, threadpanel.CompanionCollabCardOptions{
							ShowRuntimeTags: showTags,
							TotalWorkers:    func() int { return 3 },
							OnOpenPanel:     func() { openedPanel = true },
							OnClickWorker:   func(id string) { clickedWorker = id },
						}).Key("collab")
					})
				})
			}, 320, 640, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.Frame()

			if !tt.HasText("Worktree") || !tt.HasText("node-a") || !tt.HasText("feat/session-canvas") || !tt.HasText("Pro-1") {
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
