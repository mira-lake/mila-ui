package sessioncanvas_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func TestLaunchResetWhileActiveKeepsSessionVisible(t *testing.T) {
	var state sessioncanvas.LaunchState
	active := ui.NewSignal(false)
	ended := 0
	tt := panelTester(t, func() {
		sessioncanvas.LaunchCanvas(&state, sessioncanvas.LaunchCanvasOptions{
			Active:          active.Get,
			Title:           func() { ui.Text("Start") },
			SessionView:     func() { ui.Text("Session") },
			OnTransitionEnd: func() { ended++ },
		})
	}, 560, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})

	active.Set(true)
	tt.Advance(time.Second)
	if ended != 1 || tt.HasText("Start") || !tt.HasText("Session") {
		t.Fatalf("precondition failed: ended=%d hasStart=%v hasSession=%v", ended, tt.HasText("Start"), tt.HasText("Session"))
	}

	state.Reset()
	tt.Frame()
	tt.Advance(time.Second)
	if tt.HasText("Start") || !tt.HasText("Session") {
		t.Fatalf("Reset while Active=true froze launch surface over session: hasStart=%v hasSession=%v", tt.HasText("Start"), tt.HasText("Session"))
	}
}

func TestSessionCanvasBottomFadeRespectsScopedTokens(t *testing.T) {
	base := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens()
	custom := base
	custom.Surface.Canvas = s.Hex("#E020B0")
	tokensSig := ui.NewSignal(&custom)
	var state sessioncanvas.State
	tt := panelTester(t, func() {
		theme.WithTokens(tokensSig, func() {
			sessioncanvas.Canvas(&state, sessioncanvas.Options{
				Body: func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(1600), s.Background(s.Hex("#101010")))
				},
				BottomDock: func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(36))
				},
			})
		}).Style(s.Size(s.Fill))
	}, 480, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	img := tt.Image()
	found := false
	for y := 260; y < 325 && !found; y++ {
		for x := 60; x < 420; x += 20 {
			px := img.RGBAAt(x, y)
			if px.R > 160 && px.B > 110 && px.G < 80 {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("Canvas bottom fade ignored scoped Surface.Canvas token")
	}
}

func TestCompanionWorkerSecondaryHijackVeto(t *testing.T) {
	clicks := 0
	openSig := ui.NewSignal(true)
	workers := []sessioncanvas.WorkerItem{{
		ID:      "w1",
		Title:   "Worker beta",
		OnClick: func() { clicks++ },
	}}
	tt := panelTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			button.Button("Alpha trigger", button.Options{})
			sessioncanvas.CompanionCollabCard(openSig, workers, sessioncanvas.CompanionCollabCardOptions{})
		})
	}, 340, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	alpha, ok := tt.AccessByRole(ui.RoleButton, "Alpha trigger")
	if !ok {
		t.Fatal("missing Alpha trigger")
	}
	beta, ok := tt.AccessByRole(ui.RoleButton, "Worker beta")
	if !ok {
		t.Fatal("missing Worker beta button")
	}
	pa := alpha.Bounds.Center()
	pb := beta.Bounds.Center()
	tt.Press(pa, 0)
	tt.PressButton(pb, 1, 0)
	tt.Release(pb)
	tt.ReleaseButton(pb, 1)
	tt.Frame()
	if clicks != 0 {
		t.Fatalf("secondary-button hijack fired worker row click %d times", clicks)
	}
}

func TestSessionCanvasNilReceiverAndNonFiniteOptions(t *testing.T) {
	t.Run("session-canvas-nil-receiver", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("nil sessioncanvas.State panicked: %v", r)
			}
		}()
		var nilState *sessioncanvas.State
		nilState.FollowLatest()
		if r := nilState.ScrollBounds(); !r.Empty() {
			t.Fatalf("nil ScrollBounds = %+v, want empty", r)
		}
	})

	t.Run("companion-non-finite-options", func(t *testing.T) {
		inf := float32(math.Inf(1))
		nan := float32(math.NaN())
		m := sessioncanvas.ResolveCompanionMetrics(1200, nil, sessioncanvas.CompanionOptions{
			Width:        inf,
			RightInset:   inf,
			DockMinWidth: nan,
			OverlayWidth: inf,
		})
		if math.IsInf(float64(m.Width), 0) || math.IsNaN(float64(m.Width)) ||
			math.IsInf(float64(m.RightInset), 0) || math.IsNaN(float64(m.RightInset)) ||
			math.IsInf(float64(m.ReserveWidth), 0) || math.IsNaN(float64(m.ReserveWidth)) {
			t.Fatalf("ResolveCompanionMetrics leaked non-finite values: %+v", m)
		}
	})

	t.Run("session-canvas-non-finite-options", func(t *testing.T) {
		inf := float32(math.Inf(1))
		nan := float32(math.NaN())
		var state sessioncanvas.State
		tt := panelTester(t, func() {
			sessioncanvas.Canvas(&state, sessioncanvas.Options{
				MaxWidth:     inf,
				BodyPaddingX: nan,
				Body:         func() { ui.Text("Hello canvas") },
			})
		}, 640, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		r, ok := tt.Find("Hello canvas")
		if !ok || math.IsNaN(float64(r.X)) || math.IsInf(float64(r.X), 0) || r.W <= 0 {
			t.Fatalf("Canvas broke under non-finite options: ok=%v rect=%+v", ok, r)
		}
	})
}

func TestCompanionSecondaryRegressions(t *testing.T) {
	t.Run("companion-config-global-switch-syncs-refresh", func(t *testing.T) {
		var state sessioncanvas.CompanionState
		prefs := &sessioncanvas.CompanionPrefs{}
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			sessioncanvas.CompanionPane(&state, sessioncanvas.CompanionOptions{
				Prefs:           prefs,
				AvailableWidth:  func() float32 { return 640 },
				AvailableHeight: func() float32 { return 520 },
				Cards: []sessioncanvas.CompanionCard{{
					ID:     "collab",
					Title:  "Collaboration",
					Render: func() { ui.Text("Card body") },
				}},
			})
		}, 640, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		state.ConfigOpen = true
		state.Refresh()
		tt.Frame()
		sw, ok := tt.AccessByRole(ui.RoleSwitch, "Disable all companion cards")
		if !ok {
			for _, n := range tt.AccessAll() {
				if n.Role == ui.RoleSwitch {
					sw, ok = n, true
				}
			}
		}
		if !ok || sw.Checked {
			t.Fatalf("precondition failed: missing unchecked global switch: ok=%v checked=%v", ok, sw.Checked)
		}
		prefs.GlobalDisabled = true
		state.Refresh()
		tt.Frame()
		swAfter, ok := tt.AccessByRole(ui.RoleSwitch, sw.Name)
		if !ok || !swAfter.Checked {
			t.Fatalf("global disable switch did not sync after Refresh(): ok=%v checked=%v", ok, swAfter.Checked)
		}
	})

	t.Run("hovercard-toggle-disabled-without-remounting", func(t *testing.T) {
		makeWorkers := func(summary string) []sessioncanvas.WorkerItem {
			return []sessioncanvas.WorkerItem{{
				ID:      "w1",
				Title:   "Worker one",
				Tone:    session.Running,
				Summary: summary,
			}}
		}
		workersSig := ui.NewSignalFunc(makeWorkers(""), nil)
		openSig := ui.NewSignal(true)
		tt := panelTester(t, func() {
			theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			sessioncanvas.CompanionCollabCard(openSig, workersSig.Get, sessioncanvas.CompanionCollabCardOptions{})
		}, 320, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "Worker one")
		if !ok {
			t.Fatal("missing Worker one button")
		}
		// Toggle hover metadata off -> on -> off -> on and confirm no HoverCard remount churn.
		workersSig.Set(makeWorkers("First detail"))
		tt.Frame()
		workersSig.Set(makeWorkers(""))
		tt.Frame()
		before := tt.Stats()
		workersSig.Set(makeWorkers("Second detail"))
		tt.Frame()
		after := tt.Stats()
		if made := after.Made - before.Made; made > 0 {
			t.Fatalf("re-enabling hover metadata remounted HoverCard (created %d elements)", made)
		}
		tt.MoveTo(btn.Bounds.Center())
		tt.Advance(hovercard.SlowOpenDelay + 100*time.Millisecond)
		if !tt.HasText("Second detail") {
			t.Fatal("hovercard did not open after re-enabling metadata")
		}
		workersSig.Set(makeWorkers(""))
		tt.Frame()
		if tt.HasText("Second detail") {
			t.Fatal("clearing hover metadata did not disable/close hovercard")
		}
	})
}
