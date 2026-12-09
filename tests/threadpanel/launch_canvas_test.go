package threadpanel_test

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/backdrop"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func cloneRGBA(src *image.RGBA) *image.RGBA {
	if src == nil {
		return nil
	}
	dst := image.NewRGBA(src.Bounds())
	copy(dst.Pix, src.Pix)
	return dst
}

func nonBackgroundPixels(img *image.RGBA) int {
	b := img.Bounds()
	bg := img.RGBAAt(b.Min.X, b.Min.Y)
	count := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			px := img.RGBAAt(x, y)
			if px.R != bg.R || px.G != bg.G || px.B != bg.B {
				count++
			}
		}
	}
	return count
}

func TestLaunchCanvasRestingSlotsCenteredAndIdle(t *testing.T) {
	var state threadpanel.LaunchState
	var composerH, titleH ui.Handle
	draft := ""

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		tok := theme.TokensOf(c)
		ui.Box(c).Fill().Background(tok.Surface.Canvas).Children(func() {
			c.Key("launch")
			threadpanel.LaunchCanvas(c, &state, threadpanel.LaunchCanvasOptions{
				Active:   false,
				Mode:     threadpanel.LaunchModeChat,
				MaxWidth: 760,
				Header: func(c *ui.Context) {
					ui.Text(c, "Mode Header")
				},
				Title: func(c *ui.Context) {
					ui.Text(c, "Start a new session").Bind(&titleH)
				},
				ContextBar: func(c *ui.Context) {
					ui.Text(c, "main · worktree")
				},
				Composer: func(c *ui.Context) {
					ui.TextInput(c.Key("prompt-input"), &draft).FillWidth().Height(88).Bind(&composerH)
				},
				Notice: func(c *ui.Context) {
					ui.Text(c, "Node version notice")
				},
				Footer: func(c *ui.Context) {
					ui.Text(c, "Press Enter to send")
				},
				SessionView: func(c *ui.Context) {
					ui.Text(c, "Active session body")
				},
			})
		})
	}, 1000, 720)

	for _, want := range []string{"Mode Header", "Start a new session", "main · worktree", "Node version notice", "Press Enter to send"} {
		if !tt.HasText(want) {
			t.Fatalf("resting LaunchCanvas missing %q; texts=%v", want, tt.Texts())
		}
	}
	if tt.HasText("Active session body") {
		t.Fatal("SessionView must not render while Active is false")
	}
	if tt.FramePending() {
		t.Fatal("resting LaunchCanvas must request zero idle animation frames")
	}

	// Verify centered column constraints and non-edge-touching geometry.
	titleBox, ok := tt.Find("Start a new session")
	if !ok {
		t.Fatal("missing Title bounds")
	}
	noticeBox, ok := tt.Find("Node version notice")
	if !ok {
		t.Fatal("missing Notice bounds")
	}
	if !(titleBox.Y > 100 && titleBox.Y < 400 && noticeBox.Y > titleBox.Y) {
		t.Fatalf("expected centered vertical launch stack: title=%+v notice=%+v", titleBox, noticeBox)
	}
	// Verify background honeycomb painted full-bleed up to all four perimeter edges.
	img := tt.Image()
	if nonBackgroundPixels(img) == 0 {
		t.Fatal("expected resting honeycomb pixels behind launch stack")
	}
	bg := img.RGBAAt(0, 0)
	b := img.Bounds()
	edgeStrips := map[string]image.Rectangle{
		"left":   image.Rect(0, 0, 24, b.Max.Y),
		"right":  image.Rect(b.Max.X-24, 0, b.Max.X, b.Max.Y),
		"top":    image.Rect(0, 0, b.Max.X, 24),
		"bottom": image.Rect(0, b.Max.Y-24, b.Max.X, b.Max.Y),
	}
	for side, rect := range edgeStrips {
		painted := 0
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				px := img.RGBAAt(x, y)
				if px.R != bg.R || px.G != bg.G || px.B != bg.B {
					painted++
				}
			}
		}
		if painted == 0 {
			t.Fatalf("expected full-bleed honeycomb seams in %s edge strip %v (no bald perimeter margin)", side, rect)
		}
	}

	// Verify narrow pane keeps horizontal margin and never clips outside container width.
	ttNarrow := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		tok := theme.TokensOf(c)
		ui.Box(c).Fill().Background(tok.Surface.Canvas).Children(func() {
			var narrowState threadpanel.LaunchState
			c.Key("launch-narrow")
			threadpanel.LaunchCanvas(c, &narrowState, threadpanel.LaunchCanvasOptions{
				MaxWidth: 760,
				Composer: func(c *ui.Context) {
					ui.Box(c.Key("narrow-comp")).FillWidth().Height(80).Label("NarrowComposer")
				},
			})
		})
	}, 420, 500)
	compBox, ok := ttNarrow.Find("NarrowComposer")
	if !ok {
		t.Fatal("missing NarrowComposer on narrow pane")
	}
	if compBox.X < 20 || compBox.X+compBox.W > 400 {
		t.Fatalf("narrow composer touched viewport edges: %+v in 420px pane", compBox)
	}
}

func TestLaunchCanvasFullCanvasDissolveAllStylesAndModes(t *testing.T) {
	styles := []backdrop.HexagonExitStyle{
		backdrop.HexagonExitRipple,
		backdrop.HexagonExitZoomFade,
		backdrop.HexagonExitSweep,
	}
	modes := []threadpanel.LaunchMode{
		threadpanel.LaunchModeChat,
		threadpanel.LaunchModeCLI,
	}

	for _, mode := range modes {
		for _, style := range styles {
			t.Run(string(mode)+"/"+string(style), func(t *testing.T) {
				var state threadpanel.LaunchState
				active := false
				draft := "Start session"
				ended := 0
				sessionClicks := 0

				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
					tok := theme.TokensOf(c)
					ui.Box(c).Fill().Background(tok.Surface.Canvas).Children(func() {
						c.Key("launch-dissolve")
						threadpanel.LaunchCanvas(c, &state, threadpanel.LaunchCanvasOptions{
							Active:       active,
							Mode:         mode,
							ExitStyle:    style,
							ExitDuration: 340 * time.Millisecond,
							MaxWidth:     760,
							Header: func(c *ui.Context) {
								ui.Text(c, "Launch Header")
							},
							Title: func(c *ui.Context) {
								ui.Text(c, "New Session")
							},
							ContextBar: func(c *ui.Context) {
								ui.Text(c, "Workspace · main")
							},
							Composer: func(c *ui.Context) {
								ui.TextInput(c.Key("launch-input"), &draft).
									FillWidth().Height(92).Label("LaunchPrompt")
							},
							Notice: func(c *ui.Context) {
								ui.Text(c, "Optional drift notice")
							},
							Footer: func(c *ui.Context) {
								ui.Text(c, "Shift+Enter for newline")
							},
							SessionView: func(c *ui.Context) {
								ui.Column(c.Key("session-body")).Fill().Label("SessionBody").Children(func() {
									ui.Box(c).FillWidth().Height(36).Label("SessionTabBar").Children(func() {
										ui.Text(c, "Active Tab")
									})
									ui.Box(c).FillWidth().Grow(1).Children(func() {
										ui.Button(c.Key("session-cta"), "Inspect Session").OnClick(func() {
											sessionClicks++
										})
									})
								})
							},
							OnTransitionEnd: func() {
								ended++
							},
						})
					})
				}, 1000, 720)

				if tt.FramePending() {
					t.Fatal("resting launch canvas must be idle")
				}
				compLaunch, ok := tt.Find("LaunchPrompt")
				if !ok {
					t.Fatal("missing LaunchPrompt before transition")
				}

				// Trigger launch -> active full-canvas dissolve.
				active = true
				tt.Frame()
				if !tt.FramePending() {
					t.Fatal("launch dissolve transition must animate")
				}
				if ended != 0 {
					t.Fatalf("OnTransitionEnd fired prematurely at t=0 (%d)", ended)
				}

				// Early crossfade (~80ms, p~0.24): both outgoing launch stack and incoming SessionView coexist.
				// Outgoing composer dissolves upward in place (NEVER glides downward) and stays inert/access-hidden.
				tt.Advance(80 * time.Millisecond)
				if !tt.FramePending() {
					t.Fatal("transition should still be running at 80ms")
				}
				compMid, ok := tt.Find("LaunchPrompt")
				if !ok {
					t.Fatal("expected outgoing LaunchPrompt overlay to still be fading at 80ms")
				}
				if compMid.Y > compLaunch.Y+0.5 {
					t.Fatalf("launch composer moved downward during dissolve: launchY=%.1f midY=%.1f", compLaunch.Y, compMid.Y)
				}
				if !almostEqual(compMid.X, compLaunch.X, 1) || !almostEqual(compMid.W, compLaunch.W, 1) {
					t.Fatalf("outgoing composer shifted horizontally: launch=(%.1f, %.1f) mid=(%.1f, %.1f)",
						compLaunch.X, compLaunch.W, compMid.X, compMid.W)
				}
				// Outgoing overlay is AccessHidden so accessibility sees only the incoming session controls.
				for _, node := range tt.AccessAll() {
					if node.Name == "LaunchPrompt" {
						t.Fatal("outgoing LaunchPrompt overlay leaked into accessibility tree")
					}
				}
				sessionMid, ok := tt.Find("SessionBody")
				if !ok {
					t.Fatal("incoming SessionView must already be mounted mid-transition")
				}
				if !almostEqual(sessionMid.X, 0, 0.25) || !almostEqual(sessionMid.W, 1000, 1) ||
					!(sessionMid.Y > 0 && sessionMid.Y <= 6.1) || !almostEqual(sessionMid.Y+sessionMid.H, 720, 1) {
					t.Fatalf("incoming SessionView mid-transition bounds = %+v, want X=0 W=1000 subtle settle Y in (0, 6] bottom=720", sessionMid)
				}

				// Past 58% of 340ms (~220ms): outgoing launch layer has completely unmounted.
				tt.Advance(140 * time.Millisecond)
				if _, stillMounted := tt.Find("LaunchPrompt"); stillMounted {
					t.Fatal("outgoing launch composer should unmount once outAlpha reaches 0 (>58%)")
				}
				if tt.HasText("New Session") || tt.HasText("Optional drift notice") || tt.HasText("Launch Header") {
					t.Fatalf("outgoing launch chrome remained past 58%%: texts=%v", tt.Texts())
				}

				// At ~93% (315ms, past 90% session settle), SessionView is already at exact final (0, 0, 1000, 720).
				tt.Advance(95 * time.Millisecond)
				sessionPreHandoff, ok := tt.Find("SessionBody")
				if !ok {
					t.Fatal("missing SessionBody pre-handoff")
				}
				if !almostEqual(sessionPreHandoff.X, 0, 0.25) || !almostEqual(sessionPreHandoff.Y, 0, 0.25) ||
					!almostEqual(sessionPreHandoff.W, 1000, 0.25) || !almostEqual(sessionPreHandoff.H, 720, 0.25) {
					t.Fatalf("pre-handoff SessionBody = %+v, want exact (0, 0, 1000, 720)", sessionPreHandoff)
				}

				// Settle completely past 340ms.
				tt.Advance(85 * time.Millisecond)
				if tt.FramePending() {
					t.Fatal("settled LaunchCanvas must converge to FramePending() == false")
				}
				if ended != 1 {
					t.Fatalf("OnTransitionEnd count = %d, want 1", ended)
				}
				if _, ok := tt.Find("LaunchPrompt"); ok {
					t.Fatal("launch composer must be completely unmounted after settlement")
				}
				if tt.HasText("New Session") || tt.HasText("Optional drift notice") {
					t.Fatalf("launch chrome leaked after settlement: texts=%v", tt.Texts())
				}
				sessionSettled, ok := tt.Find("SessionBody")
				if !ok {
					t.Fatal("missing SessionBody after settlement")
				}
				if !almostEqual(sessionSettled.X, sessionPreHandoff.X, 0.01) ||
					!almostEqual(sessionSettled.Y, sessionPreHandoff.Y, 0.01) ||
					!almostEqual(sessionSettled.W, 1000, 0.01) ||
					!almostEqual(sessionSettled.H, 720, 0.01) {
					t.Fatalf("SessionView jumped at handoff: pre=%+v settled=%+v", sessionPreHandoff, sessionSettled)
				}

				// Incoming session controls are fully interactive after settle.
				if err := tt.Click("Inspect Session"); err != nil {
					t.Fatalf("click incoming session button: %v", err)
				}
				if sessionClicks != 1 {
					t.Fatalf("sessionClicks = %d, want 1", sessionClicks)
				}
			})
		}
	}
}

func TestLaunchCanvasMidTransitionCancelRestoresRestingState(t *testing.T) {
	var state threadpanel.LaunchState
	active := false
	ended := 0

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
		tok := theme.TokensOf(c)
		ui.Box(c).Fill().Background(tok.Surface.Canvas).Children(func() {
			threadpanel.LaunchCanvas(c.Key("cancel-test"), &state, threadpanel.LaunchCanvasOptions{
				Active:       active,
				Mode:         threadpanel.LaunchModeCLI,
				ExitStyle:    backdrop.HexagonExitZoomFade,
				ExitDuration: 340 * time.Millisecond,
				Title: func(c *ui.Context) {
					ui.Text(c, "Launch Title")
				},
				Composer: func(c *ui.Context) {
					ui.Box(c.Key("cancel-comp")).FillWidth().Height(84).Label("CancelComposer")
				},
				SessionView: func(c *ui.Context) {
					ui.Box(c.Key("cancel-session")).Fill().Label("CancelSession")
				},
				OnTransitionEnd: func() {
					ended++
				},
			})
		})
	}, 900, 600)

	active = true
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if !tt.FramePending() {
		t.Fatal("expected active animation at 100ms")
	}

	// Flip Active back to false mid-dissolve: restores resting launch immediately without firing OnTransitionEnd.
	active = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("cancelling mid-dissolve must stop animation frames immediately")
	}
	if ended != 0 {
		t.Fatalf("cancelled dissolve must not fire OnTransitionEnd, got %d", ended)
	}
	if !tt.HasText("Launch Title") {
		t.Fatal("resting launch title did not return after cancellation")
	}
	if _, ok := tt.Find("CancelSession"); ok {
		t.Fatal("SessionView remained mounted after cancelling back to Active=false")
	}
}

func TestLaunchCanvasReduceMotionAndInitialActive(t *testing.T) {
	// 1. Initial Active=true settles immediately without firing OnTransitionEnd.
	var initState threadpanel.LaunchState
	initEnded := 0
	ttInit := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
		tok := theme.TokensOf(c)
		ui.Box(c).Fill().Background(tok.Surface.Canvas).Children(func() {
			threadpanel.LaunchCanvas(c.Key("init-active"), &initState, threadpanel.LaunchCanvasOptions{
				Active: true,
				Mode:   threadpanel.LaunchModeCLI,
				SessionView: func(c *ui.Context) {
					ui.Box(c.Key("existing")).Fill().Label("ExistingSession")
				},
				OnTransitionEnd: func() {
					initEnded++
				},
			})
		})
	}, 640, 400)
	if ttInit.FramePending() || initEnded != 0 {
		t.Fatalf("initial Active=true: pending=%v ended=%d, want false and 0", ttInit.FramePending(), initEnded)
	}
	if nonBackgroundPixels(ttInit.Image()) != 0 {
		t.Fatal("initial Active=true should not paint honeycomb backdrop")
	}
	if box, ok := ttInit.Find("ExistingSession"); !ok || !almostEqual(box.W, 640, 1) || !almostEqual(box.H, 400, 1) {
		t.Fatalf("initial Active=true SessionView bounds = %+v ok=%v, want 640x400", box, ok)
	}

	// 2. Window motion.Policy{ReduceMotion: true} settles false->true immediately with zero extra frames.
	var rmState threadpanel.LaunchState
	active := false
	rmEnded := 0
	ttRM := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		motion.Adopt(c, motion.Policy{ReduceMotion: true})
		tok := theme.TokensOf(c)
		ui.Box(c).Fill().Background(tok.Surface.Canvas).Children(func() {
			threadpanel.LaunchCanvas(c.Key("rm-launch"), &rmState, threadpanel.LaunchCanvasOptions{
				Active: active,
				Mode:   threadpanel.LaunchModeChat,
				Title: func(c *ui.Context) {
					ui.Text(c, "Reduced Launch")
				},
				Composer: func(c *ui.Context) {
					ui.Box(c.Key("rm-comp")).FillWidth().Height(80).Label("RMComposer")
				},
				SessionView: func(c *ui.Context) {
					ui.Box(c.Key("rm-session")).Fill().Label("RMSessionBox").Children(func() {
						ui.Text(c, "RM Session")
					})
				},
				OnTransitionEnd: func() {
					rmEnded++
				},
			})
		})
	}, 800, 540)

	active = true
	ttRM.Frame()
	if ttRM.FramePending() {
		t.Fatal("ReduceMotion transition must settle with zero pending frames")
	}
	if rmEnded != 1 {
		t.Fatalf("ReduceMotion OnTransitionEnd = %d, want 1", rmEnded)
	}
	if !ttRM.HasText("RM Session") || ttRM.HasText("Reduced Launch") {
		t.Fatalf("unexpected texts after ReduceMotion transition: %v", ttRM.Texts())
	}
	if _, ok := ttRM.Find("RMComposer"); ok {
		t.Fatal("launch composer must unmount immediately under ReduceMotion")
	}
	if box, ok := ttRM.Find("RMSessionBox"); !ok || !almostEqual(box.W, 800, 1) || !almostEqual(box.H, 540, 1) {
		t.Fatalf("ReduceMotion SessionView bounds = %+v ok=%v, want 800x540", box, ok)
	}
}

func TestLaunchCanvasResetCloseAndUnmountLifecycle(t *testing.T) {
	// Safe nil and repeated Close/Reset calls.
	var nilState *threadpanel.LaunchState
	nilState.Reset()
	nilState.Close()

	var state threadpanel.LaunchState
	state.Close()
	state.Close()

	mounted := true
	active := false
	ended := 0
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		tok := theme.TokensOf(c)
		ui.Box(c).Fill().Background(tok.Surface.Canvas).Children(func() {
			if !mounted {
				ui.Text(c, "Unmounted")
				return
			}
			threadpanel.LaunchCanvas(c.Key("lifecycle"), &state, threadpanel.LaunchCanvasOptions{
				Active:       active,
				Mode:         threadpanel.LaunchModeChat,
				ExitDuration: 200 * time.Millisecond,
				Title: func(c *ui.Context) {
					ui.Text(c, "Fresh Launch")
				},
				Composer: func(c *ui.Context) {
					ui.Box(c.Key("lc-comp")).FillWidth().Height(80).Label("LCComposer")
				},
				SessionView: func(c *ui.Context) {
					ui.Text(c, "Live Session")
				},
				OnTransitionEnd: func() {
					ended++
				},
			})
		})
	}, 800, 540)

	restImg := cloneRGBA(tt.Image())

	// First transition completes.
	active = true
	tt.Frame()
	tt.Advance(240 * time.Millisecond)
	if tt.FramePending() || ended != 1 {
		t.Fatalf("first launch: pending=%v ended=%d", tt.FramePending(), ended)
	}

	// Reset and switch back to Active=false re-arms cleanly with zero idle frames.
	dismissedImg := cloneRGBA(tt.Image())
	state.Reset()
	active = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("re-armed LaunchCanvas after Reset must be idle")
	}
	if !tt.HasText("Fresh Launch") {
		t.Fatal("re-armed LaunchCanvas missing Title")
	}
	// Compare an empty top-left background crop (free of foreground text) so
	// foreground labels cannot mask a missing honeycomb grid.
	bgCrop := image.Rect(16, 16, 220, 140)
	if diffCountInRect(dismissedImg, tt.Image(), bgCrop) == 0 {
		t.Fatal("re-armed LaunchCanvas missing resting honeycomb in background crop")
	}
	if diffCountInRect(restImg, tt.Image(), bgCrop) != 0 {
		t.Fatal("re-armed LaunchCanvas background crop did not match resting honeycomb")
	}

	// Second transition after Reset animates and fires OnTransitionEnd again.
	active = true
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("second launch after Reset must animate")
	}
	tt.Advance(240 * time.Millisecond)
	if tt.FramePending() || ended != 2 {
		t.Fatalf("second launch after Reset: pending=%v ended=%d", tt.FramePending(), ended)
	}

	// Unmounting fires mount.Bind -> state.Close safely, and remounting works cleanly.
	mounted = false
	tt.Frame()
	if !tt.HasText("Unmounted") || tt.FramePending() {
		t.Fatalf("unmount failed: texts=%v pending=%v", tt.Texts(), tt.FramePending())
	}
	active = false
	mounted = true
	tt.Frame()
	if !tt.HasText("Fresh Launch") || tt.FramePending() {
		t.Fatalf("remount after Close failed: texts=%v pending=%v", tt.Texts(), tt.FramePending())
	}

	// Nil state panics with a clear contract message.
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("LaunchCanvas(nil state) should panic")
		}
	}()
	ui.NewTester(func(c *ui.Context) {
		threadpanel.LaunchCanvas(c, nil, threadpanel.LaunchCanvasOptions{})
	}, 200, 200)
}

func diffCountInRect(a, b *image.RGBA, r image.Rectangle) int {
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				n++
			}
		}
	}
	return n
}

func TestLaunchCanvasExitPreservesSurfaceIdentityAndDeferredNotify(t *testing.T) {
	var state threadpanel.LaunchState
	active := false
	disabled := false
	localInits := 0
	ended := 0
	var localVal *int

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Box(c).Fill().Disabled(disabled).Children(func() {
			threadpanel.LaunchCanvas(c.Key("id-check"), &state, threadpanel.LaunchCanvasOptions{
				Active:       active,
				ExitDuration: 240 * time.Millisecond,
				Composer: func(c *ui.Context) {
					box := ui.Box(c.Key("probe-composer")).FillWidth().Height(64)
					localVal = ui.Local(box, "probe", func() int {
						localInits++
						return 42
					})
				},
				SessionView: func(c *ui.Context) {
					ui.Text(c, "Session")
				},
				OnTransitionEnd: func() { ended++ },
			})
		})
	}, 720, 480)

	if localInits != 1 || localVal == nil || *localVal != 42 {
		t.Fatalf("initial mount: localInits=%d val=%v", localInits, localVal)
	}
	*localVal = 99

	// First outgoing frame must reuse the same launch-surface identity without remounting Composer.
	active = true
	tt.Frame()
	if localInits != 1 {
		t.Fatalf("outgoing frame 1 remounted launch surface: localInits=%d, want 1", localInits)
	}
	if *localVal != 99 {
		t.Fatalf("outgoing frame 1 lost ui.Local state: got %d, want 99", *localVal)
	}

	// Disable ancestor mid-exit -> settles silently and holds OnTransitionEnd until re-enabled.
	disabled = true
	tt.Frame()
	if ended != 0 {
		t.Fatalf("OnTransitionEnd must not fire while ancestor disabled, got %d", ended)
	}
	disabled = false
	tt.Frame()
	if ended != 1 || tt.FramePending() {
		t.Fatalf("after re-enable: ended=%d pending=%v, want 1 and false", ended, tt.FramePending())
	}
}

func TestLaunchCanvasDynamicTallHeaderConvergesWithoutIdleFrames(t *testing.T) {
	var state threadpanel.LaunchState
	headerH := float32(40)
	var titleY float32

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		threadpanel.LaunchCanvas(c.Key("tall-hdr"), &state, threadpanel.LaunchCanvasOptions{
			Active:       false,
			ReduceMotion: true,
			Header: func(c *ui.Context) {
				ui.Box(c.Key("hdr")).FillWidth().Height(headerH)
			},
			Title: func(c *ui.Context) {
				titleEl := ui.Box(c.Key("ttl")).FillWidth().Height(24).Label("LaunchTitle")
				titleY = titleEl.LayoutBounds().Y
			},
			Composer: func(c *ui.Context) {
				ui.Box(c.Key("cmp")).FillWidth().Height(80)
			},
		})
	}, 640, 260)

	// Grow header dynamically on a constrained viewport; canvas invalidates once and settles.
	headerH = 110
	tt.Frame()
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("tall header convergence left idle frames pending")
	}
	if titleY < headerH {
		t.Fatalf("title overlapped dynamic tall header: titleY=%.1f headerH=%.1f", titleY, headerH)
	}
}
