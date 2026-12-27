package badge_test

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBadgeHelpersOutsideWindow(t *testing.T) {
	if got := badge.PresenceText(badge.PresenceNone); got != "" {
		t.Fatalf("PresenceText(PresenceNone) = %q, want empty", got)
	}
	if got := badge.PresenceText(badge.PresenceOnline); got == "" {
		t.Fatal("PresenceText(PresenceOnline) outside window returned empty")
	}
	if got := badge.AccessibleSummary(badge.Item{Dot: true}); got == "" {
		t.Fatal("AccessibleSummary(dot) outside window returned empty")
	}
	if got := badge.AccessibleSummary(badge.Item{Presence: badge.PresenceBusy}); got != badge.PresenceText(badge.PresenceBusy) {
		t.Fatalf("AccessibleSummary(presence) = %q, want %q", got, badge.PresenceText(badge.PresenceBusy))
	}
}

func TestBadgeSettlesOnLateParentDisabled(t *testing.T) {
	count := ui.NewSignal(9)
	lateDisabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		row := ui.Row().Style(s.Padding(24), s.Gap(20))
		row.Children(func() {
			badge.Box(count.Get, badge.Options{Tone: toneConst(badge.Brand)}, func() {
				ui.Box().Style(s.Width(32), s.Height(32))
			})
			badge.Count(count.Get, badge.Options{Tone: toneConst(badge.Neutral)})
		})
		row.Disabled(lateDisabled.Get)
	}, testkit.WithSize(260, 100), testkit.WithMode(theme.AppearanceDark))

	count.Set(10)
	h.Frame()
	if !h.FrameRequested() {
		t.Fatal("badge count transition did not start")
	}
	lateDisabled.Set(true)
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("late parent Disabled after Children did not settle badge animations")
	}
}

func TestDotExitUnderLateDisabledAncestor(t *testing.T) {
	hidden := ui.NewSignal(false)
	h := testkit.New(t, func() {
		row := ui.Row().Style(s.Padding(12))
		row.Children(func() {
			badge.Box(-1, badge.Options{Dot: true, Invisible: hidden.Get}, func() { ui.Box().Style(s.Width(32), s.Height(32)) })
		})
		row.Disabled(hidden.Get)
	}, testkit.WithSize(80, 80))

	hidden.Set(true)
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("disabled dot exit continued animating")
	}
}

func TestBadgeIconSubtleAutoAnchorAndUnknownPreset(t *testing.T) {
	t.Run("Icon pure and with count or text", func(t *testing.T) {
		if !badge.Visible(badge.Item{Icon: icons.Check()}) {
			t.Fatal("BadgeVisible must be true for non-nil Icon")
		}
		if badge.Visible(badge.Item{Icon: icons.Check(), Invisible: true}) {
			t.Fatal("BadgeVisible must be false when Invisible is true")
		}
		showIcon := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12), s.Align(s.Center)).Children(func() {
				badge.Badge(badge.Options{
					Icon:  iconConst(icons.Check()),
					Tone:  toneConst(badge.Success),
					Label: prop.Str("Verified"),
				})
				badge.Count(7, badge.Options{
					Icon:  iconConst(icons.Bell()),
					Tone:  toneConst(badge.Danger),
					Label: prop.Str("7 alerts"),
				})
				badge.Text("PRO", badge.Options{
					Icon: iconConst(icons.Star()),
					Tone: toneConst(badge.Brand),
				})
				badge.Box(-1, badge.Options{
					Icon:      iconConst(icons.Check()),
					Invisible: func() bool { return !showIcon.Get() },
					Tone:      toneConst(badge.Success),
					Label:     prop.Str("Corner verified"),
				}, func() {
					ui.Box().Style(s.Width(32), s.Height(32))
				})
			})
		}, testkit.WithSize(360, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		pure := h.MustAccessNamed("Verified")
		if math.Abs(float64(pure.Bounds.W-pure.Bounds.H)) > 0.5 || math.Abs(float64(pure.Bounds.H-18)) > 0.5 {
			t.Fatalf("pure-icon badge bounds = %+v, want 18x18 circle", pure.Bounds)
		}
		if pure.Description != "" {
			t.Fatalf("pure-icon badge repeats its name in description: %q", pure.Description)
		}
		h.MoveTo(pure.Bounds.Center())
		h.Advance(time.Second)
		h.MustAccessByRole(ui.RoleTooltip, "Verified")
		withCount := h.MustAccessNamed("7 alerts")
		if !h.HasText("7") || withCount.Bounds.W <= pure.Bounds.W {
			t.Fatalf("icon+count badge missing or did not widen: bounds=%+v", withCount.Bounds)
		}
		if !h.HasText("PRO") {
			t.Fatal("icon+text badge missing text")
		}
		h.MustAccessNamed("Corner verified")
		showIcon.Set(false)
		h.Frame()
		if _, ok := h.AccessNamed("Corner verified"); ok {
			t.Fatal("BadgeBox with Icon did not hide when Invisible toggled")
		}
	})

	t.Run("Subtle uses tone Surface Text Border across Light Dark OLED", func(t *testing.T) {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			t.Run(string(mode), func(t *testing.T) {
				h := testkit.New(t, func() {
					tokens := theme.TokensOf()
					ui.Row().Style(
						s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12),
						s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
					).Children(func() {
						badge.Text("BETA", badge.Options{
							Tone:   toneConst(badge.Brand),
							Subtle: true,
							Label:  prop.Str("Subtle badge"),
						})
					})
				}, testkit.WithSize(200, 64), testkit.WithMode(mode))

				tok := h.Tokens().Peek()
				b := h.MustFind("Subtle badge")
				img := h.Image()
				wantBg := theme.Composite(tok.Accent.Brand.Surface, tok.Surface.Canvas)
				wantBgRGBA := color.RGBA{R: wantBg.R, G: wantBg.G, B: wantBg.B, A: 255}
				wantEdge := theme.Composite(tok.Accent.Brand.Border, wantBg)
				wantEdgeRGBA := color.RGBA{R: wantEdge.R, G: wantEdge.G, B: wantEdge.B, A: 255}
				within1 := func(a, b color.RGBA) bool {
					return a.A == b.A &&
						int(max(a.R, b.R))-int(min(a.R, b.R)) <= 1 &&
						int(max(a.G, b.G))-int(min(a.G, b.G)) <= 1 &&
						int(max(a.B, b.B))-int(min(a.B, b.B)) <= 1
				}
				topEdge := img.RGBAAt(int(b.X+b.W/2), int(b.Y))
				innerBg := img.RGBAAt(int(b.X+b.W/2), int(b.Y)+2)
				if !within1(topEdge, wantEdgeRGBA) {
					t.Fatalf("%s subtle border = %v, want tone.Border %v", mode, topEdge, wantEdgeRGBA)
				}
				if !within1(innerBg, wantBgRGBA) {
					t.Fatalf("%s subtle surface = %v, want tone.Surface %v", mode, innerBg, wantBgRGBA)
				}
				if ratio := theme.ContrastRatio(tok.Accent.Brand.Text, wantBg); ratio < theme.ContrastNormalText {
					t.Fatalf("%s subtle text contrast = %.2f < %.1f", mode, ratio, theme.ContrastNormalText)
				}
			})
		}
	})

	t.Run("BadgeAnchorAuto defaults and explicit TopEnd override on presence", func(t *testing.T) {
		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(32)).Children(func() {
				badge.Box(3, badge.Options{Label: prop.Str("CountAuto")}, func() {
					ui.Box().Style(s.Width(36), s.Height(36)).Label("HostA")
				})
				badge.Box(-1, badge.Options{Presence: presenceConst(badge.PresenceOnline), Label: prop.Str("PresenceAuto")}, func() {
					ui.Box().Style(s.Width(36), s.Height(36)).Label("HostB")
				})
				badge.Box(-1, badge.Options{Presence: presenceConst(badge.PresenceOnline), Anchor: badge.TopEnd, Label: prop.Str("PresenceTop")}, func() {
					ui.Box().Style(s.Width(36), s.Height(36)).Label("HostC")
				})
			})
		}, testkit.WithSize(320, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		hostA := h.MustFind("HostA")
		countAuto := h.MustFind("CountAuto")
		if countAuto.Y+countAuto.H/2 > hostA.Y+hostA.H/2 {
			t.Fatalf("CountAuto placed at bottom instead of top-end: host=%+v badge=%+v", hostA, countAuto)
		}
		hostB := h.MustFind("HostB")
		presAuto := h.MustFind("PresenceAuto")
		if presAuto.Y+presAuto.H/2 < hostB.Y+hostB.H/2 {
			t.Fatalf("PresenceAuto placed at top instead of bottom-end: host=%+v badge=%+v", hostB, presAuto)
		}
		hostC := h.MustFind("HostC")
		presTop := h.MustFind("PresenceTop")
		if presTop.Y+presTop.H/2 > hostC.Y+hostC.H/2 {
			t.Fatalf("explicit BadgeTopEnd on presence did not stay at top-end: host=%+v badge=%+v", hostC, presTop)
		}
	})

	t.Run("Accent badge with custom unknown preset and mode renders safely", func(t *testing.T) {
		for i := range 20 {
			o := theme.AppearanceOptions{
				Mode:        theme.AppearanceMode(fmt.Sprintf("custom-mode-%d", i)),
				LightPreset: theme.PresetID(fmt.Sprintf("custom-preset-%d", i)),
				DarkPreset:  theme.PresetID(fmt.Sprintf("custom-preset-%d", i)),
			}
			h := testkit.New(t, func() {
				badge.Count(i+1, badge.Options{Tone: toneConst(badge.Accent)})
			}, testkit.WithSize(80, 40), testkit.WithAppearanceOptions(o), testkit.WithReduceMotion(true))
			if !h.HasText(strconv.Itoa(i + 1)) {
				t.Fatalf("custom preset %d badge missing count", i)
			}
		}
	})
}

func TestBadgeAccentFollowsRawLiveThemeAccentSeed(t *testing.T) {
	rawSeed := s.Hex("#f5d742")
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			customNative := *app.Theme
			customNative.Accent = rawSeed
			app.Theme = &customNative
			tok := app.Tokens()
			if tok.AccentSeed() != rawSeed {
				t.Fatalf("mode=%s AccentSeed = %v, want %v", mode, tok.AccentSeed(), rawSeed)
			}
			if mode == theme.AppearanceLight && tok.Action.Primary == rawSeed {
				t.Fatalf("expected Light Action.Primary to be contrast-fitted away from %v", rawSeed)
			}
			wantTone := tok.ToneFromSeed(rawSeed)
			wantFill := color.RGBA{R: wantTone.Fill.R, G: wantTone.Fill.G, B: wantTone.Fill.B, A: 255}

			h := testkit.New(t, func() {
				theme.AdoptAppearance(app)
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Align(s.Center), s.Justify(s.Center), s.Background(tok.Surface.Canvas)).Children(func() {
					badge.Text("88", badge.Options{
						Label: prop.Str("LiveAccentBadge"),
						Tone:  toneConst(badge.Accent),
					})
				})
			}, testkit.WithSize(160, 72), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			bounds := h.MustFind("LiveAccentBadge")
			got := h.Image().RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y)+2)
			if got != wantFill {
				t.Fatalf("mode=%s BadgeAccent fill = %v, want ToneFromSeed(rawSeed) %v (Action.Primary=%v)", mode, got, wantFill, tok.Action.Primary)
			}
		})
	}
}

func TestBadgeDynamicCountSkipsFramesWhenOffscreenOrHidden(t *testing.T) {
	t.Run("initially offscreen and scrolled out", func(t *testing.T) {
		count := ui.NewSignal(1)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(200), s.Height(100), s.Overflow(s.Scroll), s.Gap(0)).Children(func() {
				ui.Box().Style(s.Width(200), s.Height(400), s.NoShrink(true))
				badge.Count(count.Get, badge.Options{})
			})
		}, testkit.WithSize(220, 120))

		// Update while initially offscreen: must not schedule animation frames.
		count.Set(5)
		h.Frame()
		if h.FrameRequested() {
			t.Fatal("initially offscreen badge started animation frames on Count update")
		}

		// Scroll badge into view (positive dy scrolls down) and confirm final number displays immediately.
		h.Scroll(ui.Point{X: 100, Y: 50}, 0, 500)
		h.Frame()
		if !h.HasText("5") {
			t.Fatal("badge missing updated count 5 upon entering viewport")
		}

		// Scroll back out of view, then update Count again: zero frames.
		h.Scroll(ui.Point{X: 100, Y: 50}, 0, -500)
		h.Frame()
		count.Set(12)
		h.Frame()
		if h.FrameRequested() {
			t.Fatal("scrolled-out badge started animation frames on Count update")
		}
		h.Scroll(ui.Point{X: 100, Y: 50}, 0, 500)
		h.Frame()
		if !h.HasText("12") {
			t.Fatal("badge missing final count 12 upon re-entering viewport")
		}
	})

	t.Run("inside hidden ancestor", func(t *testing.T) {
		count := ui.NewSignal(3)
		hidden := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Hidden(hidden.Get).Style(s.Padding(16)).Children(func() {
				badge.Count(count.Get, badge.Options{})
			})
		}, testkit.WithSize(160, 80))

		if !h.HasText("3") {
			t.Fatal("initial visible badge missing count 3")
		}
		hidden.Set(true)
		h.Frame()
		count.Set(27)
		h.Frame()
		if h.FrameRequested() {
			t.Fatal("badge inside hidden ancestor started animation frames on Count update")
		}
		hidden.Set(false)
		h.Frame()
		if !h.HasText("27") || h.FrameRequested() {
			t.Fatalf("unhidden badge should show final count 27 immediately: has27=%v pending=%v", h.HasText("27"), h.FrameRequested())
		}
	})
}

func TestBadgeConstantClosureProducesZeroStaticEffects(t *testing.T) {
	for _, reduce := range []bool{true, false} {
		t.Run(fmt.Sprintf("reduce=%t", reduce), func(t *testing.T) {
			h := testkit.New(t, func() {
				theme.WithReducedMotion(ui.NewSignal(reduce), func() {
					ui.Row().Style(s.Padding(16), s.Gap(12)).Children(func() {
						badge.Count(func() int { return 1 }, badge.Options{})
						badge.Count(func() int { return 2 }, badge.Options{}).Disabled(true)
					})
				})
			}, testkit.WithSize(200, 80))

			if !h.HasText("1") || !h.HasText("2") {
				t.Fatal("constant-closure count badges missing rendered text")
			}
			// testkit.New also enforces StaticEffects == 0 at cleanup; check directly too.
			if got := h.StaticEffects(); len(got) != 0 {
				t.Fatalf("unexpected StaticEffects for reduce=%t: %q", reduce, got)
			}
		})
	}
}

func TestBadgeSourceTypesAndDisabledContract(t *testing.T) {
	countSig := ui.NewSignal(4)
	nameSig := ui.NewSignal("Node A")
	nameMemo := ui.NewMemo(func() string { return nameSig.Get() + "!" })

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(12), s.Gap(8)).Children(func() {
			badge.Count(1, badge.Options{})
			badge.Count(func() int { return 2 }, badge.Options{})
			badge.Count(countSig.Get, badge.Options{})
			badge.Text("NEW", badge.Options{Text: prop.Str("ignored")})
			badge.Text(nameSig, badge.Options{})
			badge.Text(nameMemo, badge.Options{})
			badge.PresenceAvatar("Static", badge.PresenceAvatarOptions{Presence: presenceConst(badge.PresenceOnline)})
			badge.PresenceAvatar(nameSig, badge.PresenceAvatarOptions{Presence: presenceConst(badge.PresenceOnline)})
		})
	}, testkit.WithSize(480, 100))

	for _, want := range []string{"1", "2", "4", "NEW", "Node A", "Node A!"} {
		if !h.HasText(want) {
			t.Fatalf("missing expected badge text %q", want)
		}
	}

	t.Run("BadgeBox with interactive target", func(t *testing.T) {
		unread := ui.NewSignal(3)
		clicks := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return badge.Box(unread.Get, badge.Options{Tone: toneConst(badge.Accent), Decorative: true}, func() {
					ui.Button("Inbox").OnClick(func() { clicks++ })
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				unread.Set(unread.Peek() + 1)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				h.MustClickAccess("Inbox")
			},
			Fires: func() int { return clicks },
		})
	})

	t.Run("StatusBadge", func(t *testing.T) {
		tone := ui.NewSignal(badge.Success)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return badge.StatusBadge("Worker", badge.Options{Tone: tone.Get, Label: prop.Str("Worker status")})
			},
			ChurnInternal: func(h *testkit.Harness) {
				tone.Set(badge.Warning)
				h.Frame()
			},
		})
	})

	t.Run("PresenceAvatar", func(t *testing.T) {
		bg := ui.NewSignal(s.Hex("#3366cc"))
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return badge.PresenceAvatar("Node", badge.PresenceAvatarOptions{
					Presence:   presenceConst(badge.PresenceOnline),
					Background: bg.Get,
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				bg.Set(s.Hex("#228855"))
				h.Frame()
			},
		})
	})
}

func TestBadgeSuppressesAnimationsWhileWindowInactive(t *testing.T) {
	boxCount := ui.NewSignal(0)
	pillCount := ui.NewSignal(5)

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(24), s.Gap(24), s.Align(s.Center)).Children(func() {
			badge.Box(boxCount.Get, badge.Options{Tone: toneConst(badge.Accent)}, func() {
				ui.Box().Style(s.Size(36))
			})
			badge.Count(pillCount.Get, badge.Options{Tone: toneConst(badge.Accent)})
		})
	}, testkit.WithSize(280, 120))
	h.SettleFrames(2)

	// Deactivate window: enter, count width transition, and exit must all settle
	// immediately with zero animation frames.
	h.SetWindowActive(false)
	h.Frame()

	boxCount.Set(4)
	pillCount.Set(999)
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("badge started animation frames while window was inactive (0->4 / 5->999)")
	}
	if !h.HasText("4") || !h.HasText("99+") {
		t.Fatalf("inactive badge transitions did not settle to final text: texts=%v", h.Texts())
	}

	boxCount.Set(0)
	pillCount.Set(1)
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("badge exit/shrink animated while window was inactive")
	}
	if h.HasText("4") || !h.HasText("1") {
		t.Fatalf("inactive badge exit did not settle immediately: texts=%v", h.Texts())
	}

	// Re-activate window, start a live badge enter animation, then deactivate mid-flight.
	h.SetWindowActive(true)
	h.Frame()
	boxCount.Set(7)
	h.Frame()
	if !h.Animating() && !h.FrameRequested() {
		t.Fatal("expected active window badge enter to animate")
	}

	h.SetWindowActive(false)
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("deactivating window mid-animation did not settle badge immediately")
	}
	if !h.HasText("7") {
		t.Fatalf("settled badge missing text 7 after mid-flight deactivation: texts=%v", h.Texts())
	}
	h.AssertClean()
}

func TestBadgeBoxNaNOffsetDoesNotChurn(t *testing.T) {
	run := func(offset [2]float32) (bindings, painted, made int, snap *testkit.Harness) {
		count := ui.NewSignal(5)
		tick := ui.NewSignal(0)
		h := testkit.New(t, func() {
			ui.Row().Style(s.Padding(20)).Children(func() {
				badge.Box(count.Get, badge.Options{
					Offset: offset,
					Tone: func() badge.Tone {
						_ = tick.Get()
						return badge.Brand
					},
				}, func() {
					ui.Box().Style(s.Width(32), s.Height(32))
				})
			})
		}, testkit.WithSize(160, 100), testkit.WithMode(theme.AppearanceLight))

		testkit.Settle(t, h, 30)
		before := h.Stats()
		for i := 1; i <= 5; i++ {
			tick.Set(i)
			h.Frame()
		}
		after := h.Stats()
		testkit.AssertZeroIdleRepaints(t, h, 30)
		h.AssertClean()
		return after.Bindings - before.Bindings, after.Painted - before.Painted, after.Made - before.Made, h
	}

	nan := float32(math.NaN())
	negZero := float32(math.Copysign(0, -1))
	zeroB, zeroP, zeroM, zeroH := run([2]float32{0, 0})
	nanB, nanP, nanM, nanH := run([2]float32{nan, negZero})

	// Normalized NaN/-0 offsets must execute the exact same binding/paint work as {0, 0}
	// rather than tripping NaN != NaN watcher churn on every re-evaluation.
	if nanB != zeroB || nanP != zeroP || nanM != zeroM || nanM != 0 {
		t.Fatalf("NaN/-0 offset caused extra watcher churn: got (bindings=%d painted=%d made=%d), want (%d, %d, 0)",
			nanB, nanP, nanM, zeroB, zeroP)
	}
	if !testkit.ImagesEqual(nanH.Image(), zeroH.Image()) {
		t.Fatal("NaN/-0 offset badge rendered differently from zero offset")
	}
}
