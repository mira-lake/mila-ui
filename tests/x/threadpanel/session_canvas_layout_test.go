package threadpanel_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestCompanionCollabCardMinimalismCompletedAndSlowHoverCard(t *testing.T) {
	collabOpen := ui.NewSignal(true)
	var hoverScope hovercard.Scope
	var unreadLabel, errLabel string

	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		unreadLabel = session.StatusText(session.Unread)
		errLabel = session.StatusText(session.Error)
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Key("left-canvas").Style(s.Grow(1), s.Height(s.Fill))
			ui.Column().Key("b2-lane").Style(s.Width(280), s.Padding(theme.SpaceTight)).Children(func() {
				threadpanel.CompanionCollabCard(collabOpen, []threadpanel.WorkerItem{
					{
						ID:           "w-child",
						Title:        "Schema sync",
						Relation:     threadpanel.CollabRelationChildSession,
						Subscription: threadpanel.CollabSubscriptionSubscribed,
						DeliveryMode: threadpanel.CollabDeliveryQueued,
						Origin:       threadpanel.CollabOriginFork,
						Runtime:      session.RuntimeAgent,
						Worktree:     "wt/schema",
						Duration:     "2m 10s",
						Tone:         session.Running,
						Summary:      "Syncing API schema fields",
						UpdatedText:  "Started · 2m",
					},
					{
						ID:           "w-sub",
						Title:        "Quick vet",
						Relation:     threadpanel.CollabRelationSubagent,
						Subscription: threadpanel.CollabSubscriptionUnwatched, // forced Subscribed
						Runtime:      session.RuntimeExec,                     // stripped for Subagent
						Tone:         session.Unread,                          // sanitized to Idle
						Duration:     "14s",
						Summary:      "Running static analyzers",
						UpdatedText:  "Started · now",
					},
					{
						ID:            "w-done",
						Title:         "Settled audit",
						Relation:      threadpanel.CollabRelationChildSession,
						Subscription:  threadpanel.CollabSubscriptionUnwatched,
						Runtime:       session.RuntimeExec,
						Tone:          session.Idle,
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
						Tone:      session.Error,
						Completed: true,
					},
				}, threadpanel.CompanionCollabCardOptions{
					HoverScope:   &hoverScope,
					TotalWorkers: func() int { return 4 },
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
	hoverScope.Dismiss()
	tt.Frame()
	if tt.HasText("Audit completed cleanly") {
		t.Fatal("HoverScope.Close() did not dismiss B2 HoverCard")
	}
}

func TestCompanionStandalonePrefsDefaultHiddenAndDismissTransient(t *testing.T) {
	var state threadpanel.CompanionState
	var prefs threadpanel.CompanionPrefs
	collabOpen := ui.NewSignal(true)
	tt := panelTester(t, func() {
		cards := []threadpanel.CompanionCard{
			{
				ID:    "collab",
				Title: "Collaboration",
				Icon:  icons.Users(),
				Render: func() {
					threadpanel.CompanionCollabCard(collabOpen, []threadpanel.WorkerItem(nil), threadpanel.CompanionCollabCardOptions{
						TotalWorkers: func() int { return 5 },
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
				Prefs: &prefs,
				Cards: cards,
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
		envOpen, collabOpen := ui.NewSignal(false), ui.NewSignal(false)
		var canvasH, bodyH, dockH ui.Element

		tt := panelTester(t, func() {
			cards := sampleCompanionCards(envOpen, collabOpen, nil, nil)
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
				Body: func() {
					ui.Box().Key("body").Style(s.Width(s.Fill), s.Height(120)).Ref(&bodyH)
				},
				BottomDock: func() {
					ui.Box().Key("dock").Style(s.Width(s.Fill), s.Height(48)).Ref(&dockH)
				},
				Companion: threadpanel.CompanionOptions{
					Prefs:          &prefs,
					Cards:          cards,
					AvailableWidth: func() float32 { return 600 },
				},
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
		envOpen, collabOpen := ui.NewSignal(false), ui.NewSignal(false)
		var bodyH, dockH ui.Element

		tt := panelTester(t, func() {
			cards := sampleCompanionCards(envOpen, collabOpen, nil, nil)
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
				Body: func() {
					ui.Box().Key("body").Style(s.Width(s.Fill), s.Height(120)).Ref(&bodyH)
				},
				BottomDock: func() {
					ui.Box().Key("dock").Style(s.Width(s.Fill), s.Height(48)).Ref(&dockH)
				},
				Companion: threadpanel.CompanionOptions{
					Prefs:          &prefs,
					Cards:          cards,
					AvailableWidth: func() float32 { return 900 },
				},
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
				envOpen, collabOpen := ui.NewSignal(false), ui.NewSignal(false)
				tt := panelTester(t, func() {
					cards := sampleCompanionCards(envOpen, collabOpen, nil, nil)
					theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
					ui.Box().Key("host").Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						threadpanel.CompanionPane(&state, threadpanel.CompanionOptions{
							Prefs:          &prefs,
							Cards:          cards,
							AvailableWidth: func() float32 { return tc.explicitW },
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
					AvailableWidth: func() float32 { return 580 },
					Labels: threadpanel.CompanionLabels{
						Panel:         prop.Str("Left companion"),
						PeekTooltip:   prop.Str("Peek left"),
						SettingsTitle: prop.Str("Left settings"),
						CardsHeading:  prop.Str("Left cards heading"),
					},
				}).Key("companion-left")
			})
			ui.Box().Key("right-pane").Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
				threadpanel.CompanionPane(&rightState, threadpanel.CompanionOptions{
					Prefs:          &rightPrefs,
					Cards:          rightCards,
					AvailableWidth: func() float32 { return 580 },
					Labels: threadpanel.CompanionLabels{
						Panel:         prop.Str("Right companion"),
						PeekTooltip:   prop.Str("Peek right"),
						SettingsTitle: prop.Str("Right settings"),
						CardsHeading:  prop.Str("Right cards heading"),
					},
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
		envOpen, collabOpen := ui.NewSignal(false), ui.NewSignal(false)
		hidden := ui.NewSignal(false)
		availW := ui.NewSignal(float32(900))
		var otherBtn ui.Element

		tt := panelTester(t, func() {
			cards := sampleCompanionCards(envOpen, collabOpen, nil, nil)
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			ui.Column().Key("root").Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.ButtonBase().Key("other-btn").Style(s.Width(80), s.Height(28)).Label("Other control").Ref(&otherBtn)
				host := ui.Box().Key("pane-host").Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
					threadpanel.CompanionPane(&state, threadpanel.CompanionOptions{
						Prefs:          &prefs,
						Cards:          cards,
						AvailableWidth: availW.Get,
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
		envOpen, collabOpen := ui.NewSignal(false), ui.NewSignal(false)
		lateDisabled := ui.NewSignal(false)
		prefsChanged := 0

		tt := panelTester(t, func() {
			cards := sampleCompanionCards(envOpen, collabOpen, nil, nil)
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			host := ui.Box().Key("pane-host").Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				threadpanel.CompanionPane(&state, threadpanel.CompanionOptions{
					Prefs:         &prefs,
					Cards:         cards,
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

func TestExpandedSessionKeepsComposerCentered(t *testing.T) {
	var state threadpanel.SessionCanvasState
	var body, dock ui.Element
	tt := panelTester(t, func() {
		threadpanel.SessionCanvas(&state, threadpanel.SessionCanvasOptions{
			MaxWidth: 960, ExpandBody: true,
			Body:       func() { body = ui.Box().Style(s.Width(s.Fill), s.Height(72)) },
			BottomDock: func() { dock = ui.Box().Style(s.Width(s.Fill), s.Height(72)) },
		})
	}, 1550, 800)
	tt.Frame()
	main, input := body.Bounds(), dock.Bounds()
	if main.W < 1400 || !almostEqual(input.W, 960, 1) || !almostEqual(main.Center().X, input.Center().X, 1) {
		t.Fatalf("full-width transcript did not retain the centered composer: body=%+v dock=%+v", main, input)
	}
}
