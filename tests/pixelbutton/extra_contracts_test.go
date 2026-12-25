package pixelbutton_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/pixelbutton"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func observePaints(count *int) {
	ui.Box().Style(s.Position(s.Absolute), s.Width(1), s.Height(1)).Draw(func(p *ui.Painter, _ ui.Rect) {
		*count++
		p.RepaintAfter(time.Hour)
	})
}

func TestPixelBusyFaceBlocksInputWithinClickableParent(t *testing.T) {
	busy := ui.NewSignal(false)
	lateDisabled := ui.NewSignal(false)
	parentCalls, calls := 0, 0
	tt := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Row().Style(s.Width(240), s.Height(64)).OnClick(func() { parentCalls++ }).Children(func() {
				pixelbutton.Button("Action", pixelbutton.Options{
					Style: button.Style{Busy: busy.Get},
				}).OnClick(func() { calls++ }).Disabled(lateDisabled)
			})
			ui.Button("Next")
		})
	}, testkit.WithSize(280, 120), testkit.WithMode(theme.AppearanceLight))
	r := tt.MustFind("Action")
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	busy.Set(true)
	tt.Frame()
	tt.Release(ui.Point{X: x, Y: y})
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyEnter)
	info, ok := tt.AccessByRole(ui.RoleButton, "Action")
	if !ok || !info.Disabled || !info.Busy {
		t.Fatalf("busy semantics: %+v, found=%t", info, ok)
	}
	for _, px := range []float32{r.X + 2, x, r.X + r.W - 2} {
		tt.ClickAt(ui.Point{X: px, Y: y})
	}
	if calls != 0 || parentCalls != 0 {
		t.Fatalf("busy action took input: calls=%d parent=%d", calls, parentCalls)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") {
		t.Fatal("busy action took a tab stop")
	}
	lateDisabled.Set(true)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "Action"); !ok || !info.Disabled || info.Focusable {
		t.Fatalf("explicitly disabled semantics: %+v, found=%t", info, ok)
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Action") {
		t.Fatal("disabled action took keyboard focus")
	}
}

func TestPixelSummaryGlyphPhaseAcrossEpoch(t *testing.T) {
	for name, at := range map[string]time.Time{"pre-epoch": time.Unix(-1, 0), "epoch": time.Unix(0, 0)} {
		t.Run(name, func(t *testing.T) {
			view := func() {
				style := button.Style{IconOnly: true, Busy: prop.True}
				pixelbutton.Button("Load", pixelbutton.Options{Style: style, SummaryGlyph: true})
			}
			positive := time.Unix(1092+at.Unix()%546, 0)
			before := testkit.New(t, view, testkit.WithSize(44, 44), testkit.WithMode(theme.AppearanceDark), testkit.WithNow(at))
			after := testkit.New(t, view, testkit.WithSize(44, 44), testkit.WithMode(theme.AppearanceDark), testkit.WithNow(positive))
			before.SetScale(3)
			after.SetScale(3)
			ink := before.Tokens().Peek().Text.Primary
			sample := func(tt *testkit.Harness) []byte {
				img := tt.Image()
				mask := make([]byte, 0, len(img.Pix)/4)
				for i := 0; i < len(img.Pix); i += 4 {
					var on byte
					if img.Pix[i] == ink.R && img.Pix[i+1] == ink.G && img.Pix[i+2] == ink.B {
						on = 1
					}
					mask = append(mask, on)
				}
				return mask
			}
			var initial []byte
			var moved bool
			for _, delta := range []time.Duration{0, 350 * time.Millisecond, 700 * time.Millisecond, 700 * time.Millisecond} {
				for _, tt := range []*testkit.Harness{before, after} {
					tt.Advance(delta)
					tt.Frame()
				}
				got, want := sample(before), sample(after)
				if !bytes.Equal(got, want) {
					t.Fatalf("render differs at equivalent phases %v and %v", before.Now(), after.Now())
				}
				if initial == nil {
					initial = bytes.Clone(got)
				} else if !bytes.Equal(initial, got) {
					moved = true
				}
			}
			if !moved {
				t.Fatal("marker stayed still for all sampled phases")
			}
		})
	}
}

func TestPixelMotionStopsAndResumes(t *testing.T) {
	for _, kind := range []string{"pixel", "summary glyph", "summary field", "retry field"} {
		t.Run(kind, func(t *testing.T) {
			const clipW = 160
			explicit := ui.NewSignal(false)
			ancestor := ui.NewSignal(false)
			lateParent := ui.NewSignal(false)
			chained := ui.NewSignal(false)
			offset := ui.NewSignal[float32](0)
			paints := 0
			tt := testkit.New(t, func() {
				ui.Box().Style(s.Width(clipW), s.Height(64), s.Overflow(s.ScrollX)).Scrollbars(false).Children(func() {
					parent := ui.Box().Style(
						s.Position(s.Absolute),
						s.Width(clipW),
						s.Height(64),
						s.Dynamic(func() s.Attr { return s.Left(offset.Get()) }),
					).Disabled(func() bool { return ancestor.Get() || lateParent.Get() })
					parent.Children(func() {
						style := button.Style{Busy: prop.True}
						var b ui.Element
						switch kind {
						case "pixel", "summary glyph":
							b = pixelbutton.Button("Load", pixelbutton.Options{Style: style, SummaryGlyph: kind == "summary glyph"})
						case "summary field":
							b = ui.Button("Load")
							pixelbutton.SummaryField(b, true)
						case "retry field":
							b = ui.Button("Load")
							pixelbutton.RetryField(b)
						}
						b.Disabled(func() bool { return explicit.Get() || chained.Get() })
					})
				})
				observePaints(&paints)
			}, testkit.WithSize(clipW+64, 80))
			tt.Advance(time.Second)
			moving := func(t *testing.T) {
				t.Helper()
				frame := bytes.Clone(tt.Image().Pix)
				for range 48 {
					tt.Advance(100 * time.Millisecond)
					if !bytes.Equal(frame, tt.Image().Pix) {
						return
					}
				}
				t.Fatal("visible enabled control did not animate")
			}
			moving(t)
			for _, stop := range []string{"inactive", "hidden", "clip margin", "explicit", "ancestor", "late parent", "chained"} {
				t.Run(stop, func(t *testing.T) {
					switch stop {
					case "inactive":
						tt.SetWindowActive(false)
					case "hidden":
						tt.SetWindowHidden(true)
					case "clip margin":
						offset.Set(clipW + 2)
					case "explicit":
						explicit.Set(true)
					case "ancestor":
						ancestor.Set(true)
					case "late parent":
						lateParent.Set(true)
					case "chained":
						chained.Set(true)
					}
					tt.Frame()
					tt.Frame()
					count := paints
					tt.Advance(4 * time.Second)
					if tt.FrameRequested() || paints != count {
						t.Errorf("paused: frameRequested=%t extra paints=%d", tt.FrameRequested(), paints-count)
					}
					offset.Set(0)
					explicit.Set(false)
					ancestor.Set(false)
					lateParent.Set(false)
					chained.Set(false)
					tt.SetWindowActive(true)
					tt.SetWindowHidden(false)
					tt.Frame()
					moving(t)
				})
			}
		})
	}
}

func TestPixelButtonDisabledContract(t *testing.T) {
	busy := ui.NewSignal(false)
	fires := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return pixelbutton.Button("Compact", pixelbutton.Options{
				Style: button.Style{Busy: busy.Get},
			}).OnClick(func() { fires++ })
		},
		ChurnInternal: func(h *testkit.Harness) {
			busy.Set(true)
			h.Frame()
			busy.Set(false)
		},
		Trigger: func(h *testkit.Harness) { h.MustClick("Compact") },
		Fires:   func() int { return fires },
	})
}

func TestScopedWithReducedMotionForPixelFields(t *testing.T) {
	reducedA := ui.NewSignal(true)
	reducedB := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Padding(12), s.Gap(24)).Children(func() {
			theme.WithReducedMotion(reducedA, func() {
				ui.Column().Style(s.Gap(8)).Children(func() {
					sumA := ui.Box().Style(s.Width(120), s.Height(28)).Label("SumA")
					pixelbutton.SummaryField(sumA, true)
					retryA := ui.Box().Style(s.Width(120), s.Height(28)).Label("RetryA")
					pixelbutton.RetryField(retryA)
				})
			})
			theme.WithReducedMotion(reducedB, func() {
				ui.Column().Style(s.Gap(8)).Children(func() {
					sumB := ui.Box().Style(s.Width(120), s.Height(28)).Label("SumB")
					pixelbutton.SummaryField(sumB, true)
					retryB := ui.Box().Style(s.Width(120), s.Height(28)).Label("RetryB")
					pixelbutton.RetryField(retryB)
				})
			})
		})
	}, testkit.WithSize(400, 120), testkit.WithMode(theme.AppearanceDark))

	scale := max(1, tt.Image().Bounds().Dx()/400)
	rSumA := tt.MustFind("SumA")
	rRetryA := tt.MustFind("RetryA")
	rSumB := tt.MustFind("SumB")
	rRetryB := tt.MustFind("RetryB")

	snap := func(r ui.Rect) []byte {
		sf := float32(scale)
		return testkit.CropRGBA(tt.Image(), ui.Rect{X: r.X * sf, Y: r.Y * sf, W: r.W * sf, H: r.H * sf}).Pix
	}

	tt.Frame()
	aSum0, aRetry0 := snap(rSumA), snap(rRetryA)
	bSum0, bRetry0 := snap(rSumB), snap(rRetryB)

	tt.Advance(250 * time.Millisecond)

	if !bytes.Equal(aSum0, snap(rSumA)) || !bytes.Equal(aRetry0, snap(rRetryA)) {
		t.Fatal("reduced scope A animated while theme.WithReducedMotion(true) was active")
	}
	if bytes.Equal(bSum0, snap(rSumB)) || bytes.Equal(bRetry0, snap(rRetryB)) {
		t.Fatal("animated sibling scope B froze when sibling scope A enabled WithReducedMotion")
	}

	reducedB.Set(true)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if testkit.MotionPending(tt) {
		t.Fatalf("reducing both scopes left pending motion: frame=%t anim=%t timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
	}

	reducedA.Set(false)
	tt.Frame()
	aSum1, aRetry1 := snap(rSumA), snap(rRetryA)
	bSum1 := snap(rSumB)
	tt.Advance(250 * time.Millisecond)
	if bytes.Equal(aSum1, snap(rSumA)) || bytes.Equal(aRetry1, snap(rRetryA)) {
		t.Fatal("clearing WithReducedMotion on scope A did not resume animations")
	}
	if !bytes.Equal(bSum1, snap(rSumB)) {
		t.Fatal("scope B animated while still under WithReducedMotion(true)")
	}
}

func TestMyGo1PixelContracts(t *testing.T) {
	t.Run("NilAndTypedNilSafe", func(t *testing.T) {
		var nilStrSig *ui.Signal[string]
		var nilBoolSig *ui.Signal[bool]
		var nilBoolMemo *ui.Memo[bool]
		var nilBoolAsync *ui.Async[bool]
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(6)).Children(func() {
				pixelbutton.Button(nilStrSig, pixelbutton.Options{})
				host := ui.Box().Style(s.Width(40), s.Height(24))
				pixelbutton.SummaryField(host, nilBoolSig)
				theme.WithReducedMotion(nilBoolAsync, func() {
					pixelbutton.SummaryField(host, nilBoolMemo)
					pixelbutton.RetryField(host)
				})
				host.Disabled(true)
				pixelbutton.SummaryField(ui.Element{}, true)
				pixelbutton.RetryField(ui.Element{})
			})
		}, testkit.WithSize(300, 140), testkit.WithReduceMotion(true))
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		if testkit.MotionPending(tt) {
			t.Fatalf("nil pixel controls left pending motion: frameReq=%v anim=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
	})

	t.Run("LiveThemeSwitch", func(t *testing.T) {
		lightNative := theme.Resolve(theme.AppearanceLight, false).Native
		darkNative := theme.Resolve(theme.AppearanceDark, false).Native
		blackNative := theme.Resolve(theme.AppearanceBlack, false).Native
		hcNative := theme.Resolve(theme.AppearanceLight, true).Native
		customNative := *darkNative
		customNative.Accent = s.Hex("#E11D48")
		customNative.Surface = s.Hex("#14101A")
		subTheme := ui.NewSignal[*ui.Theme](lightNative)
		tt := testkit.New(t, func() {
			ui.Themed(subTheme).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
					pixelbutton.Button("Compact", pixelbutton.Options{Style: button.Style{Busy: prop.True}})
				})
			})
		}, testkit.WithSize(300, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		snapshots := make(map[string][]byte)
		for _, step := range []struct {
			name string
			fn   func()
		}{
			{"light", func() { tt.SetMode(theme.AppearanceLight); subTheme.Set(lightNative) }},
			{"dark", func() { tt.SetMode(theme.AppearanceDark); subTheme.Set(darkNative) }},
			{"black", func() { tt.SetMode(theme.AppearanceBlack); subTheme.Set(blackNative) }},
			{"high-contrast", func() {
				tt.SetPreferences(ui.Preferences{HighContrast: true})
				tt.SetMode(theme.AppearanceLight)
				subTheme.Set(hcNative)
			}},
			{"unregistered-themed", func() {
				tt.SetPreferences(ui.Preferences{})
				tt.SetMode(theme.AppearanceDark)
				subTheme.Set(&customNative)
			}},
		} {
			step.fn()
			tt.Frame()
			pix := bytes.Clone(tt.Image().Pix)
			for prevName, prevPix := range snapshots {
				if bytes.Equal(prevPix, pix) {
					t.Errorf("theme %q rendered identical pixels to %q", step.name, prevName)
				}
			}
			snapshots[step.name] = pix
		}
	})

	t.Run("InitiallyOffscreenZeroIdleFrames", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			build func()
		}{
			{"PixelButton", func() {
				pixelbutton.Button("Compact", pixelbutton.Options{Style: button.Style{Busy: prop.True}})
			}},
			{"SummaryField", func() {
				el := button.Button("Summary", button.Options{})
				pixelbutton.SummaryField(el, true)
			}},
			{"RetryField", func() {
				el := button.Button("Retry", button.Options{})
				pixelbutton.RetryField(el)
			}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				left := ui.NewSignal[float32](500)
				tt := testkit.New(t, func() {
					ui.Box().Style(s.Width(400), s.Height(120), s.Overflow(s.Clip)).Children(func() {
						ui.Box().Style(
							s.Position(s.Absolute),
							s.Top(16),
							s.Dynamic(func() s.Attr { return s.Left(left.Get()) }),
						).Children(tc.build)
					})
				}, testkit.WithSize(400, 120))
				tt.Advance(100 * time.Millisecond)
				if testkit.MotionPending(tt) {
					t.Fatalf("%s initially offscreen left pending motion: frameReq=%v anim=%v timers=%d", tc.name, tt.FrameRequested(), tt.Animating(), tt.Timers())
				}
				left.Set(12)
				tt.Frame()
				if !testkit.MotionPending(tt) {
					t.Fatalf("%s did not resume animation when moved onscreen", tc.name)
				}
				left.Set(500)
				tt.Frame()
				tt.Advance(100 * time.Millisecond)
				if testkit.MotionPending(tt) {
					t.Fatalf("%s moved back offscreen left pending motion: frameReq=%v anim=%v timers=%d", tc.name, tt.FrameRequested(), tt.Animating(), tt.Timers())
				}
			})
		}
	})

	t.Run("PurePaintAnimationBudgets", func(t *testing.T) {
		zeroLayout := testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}
		tt := testkit.New(t, func() {
			pixelbutton.Button("Compact", pixelbutton.Options{Style: button.Style{Busy: prop.True}})
		}, testkit.WithSize(220, 80))
		tt.Frame()
		tt.AssertBudget("pixel field steady paint", zeroLayout, func() {
			tt.Advance(200 * time.Millisecond)
		})
	})

	t.Run("PixelFieldTargetsSafe", func(t *testing.T) {
		for _, kind := range []string{"summary", "retry"} {
			t.Run(kind, func(t *testing.T) {
				running := ui.NewSignal(true)
				reduced := ui.NewSignal(false)
				hostDraws := 0
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
						txt := ui.Text("Status").Style(s.Padding(4))
						btn := ui.Button("Run").Draw(func(*ui.Painter, ui.Rect) { hostDraws++ })
						theme.WithReducedMotion(reduced, func() {
							if kind == "summary" {
								pixelbutton.SummaryField(txt, running)
								pixelbutton.SummaryField(btn, running)
								pixelbutton.SummaryField(ui.Element{}, running)
							} else {
								pixelbutton.RetryField(txt)
								pixelbutton.RetryField(btn)
								pixelbutton.RetryField(ui.Element{})
							}
						})
					})
				}, testkit.WithSize(240, 120))
				tt.Frame()
				if !tt.HasText("Status") {
					t.Fatalf("%s: leaf ui.Text content disappeared", kind)
				}
				if hostDraws == 0 {
					t.Fatalf("%s: host Draw callback on ui.Button was clobbered", kind)
				}
				reduced.Set(true)
				running.Set(false)
				tt.Advance(50 * time.Millisecond)
			})
		}
	})

	t.Run("PixelFoldSleepCanceledImmediately", func(t *testing.T) {
		waitForSleep := func(t *testing.T, tt *testkit.Harness) {
			t.Helper()
			for range 250 {
				paintedBefore := tt.Stats().Painted
				tt.Advance(100 * time.Millisecond)
				if tt.Stats().Painted == paintedBefore && !tt.FrameRequested() && !tt.Animating() && tt.Timers() > 0 {
					return
				}
			}
			t.Fatalf("pixel field did not enter inter-burst sleep: painted=%d frameReq=%v anim=%v timers=%d",
				tt.Stats().Painted, tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
		assertNoFurtherPaints := func(t *testing.T, tt *testkit.Harness) {
			t.Helper()
			paintedBefore := tt.Stats().Painted
			tt.Advance(4 * time.Second)
			if tt.Stats().Painted != paintedBefore || tt.Timers() != 0 {
				t.Fatalf("canceled pixel fold timer still repainted or left timers: painted=%d->%d timers=%d",
					paintedBefore, tt.Stats().Painted, tt.Timers())
			}
		}

		t.Run("DisableMidSleep", func(t *testing.T) {
			disabled := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				pixelbutton.Button("S", pixelbutton.Options{
					Style: button.Style{Size: button.Mini, Busy: prop.True},
				}).Disabled(disabled)
			}, testkit.WithSize(120, 60))
			waitForSleep(t, tt)
			disabled.Set(true)
			tt.Frame()
			if tt.Timers() != 0 {
				t.Fatalf("disabling mid-sleep left %d timer(s) active", tt.Timers())
			}
			assertNoFurtherPaints(t, tt)
		})

		t.Run("UnmountMidSleep", func(t *testing.T) {
			mounted := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				ui.Show(mounted, func() {
					pixelbutton.Button("S", pixelbutton.Options{
						Style: button.Style{Size: button.Mini, Busy: prop.True},
					})
				})
			}, testkit.WithSize(120, 60))
			waitForSleep(t, tt)
			mounted.Set(false)
			tt.Frame()
			if tt.Timers() != 0 {
				t.Fatalf("unmounting mid-sleep left %d timer(s) active", tt.Timers())
			}
			assertNoFurtherPaints(t, tt)
		})

		t.Run("HideAndReduceMotionMidSleep", func(t *testing.T) {
			hidden := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Box().Hidden(hidden).Children(func() {
					pixelbutton.Button("S", pixelbutton.Options{
						Style: button.Style{Size: button.Mini, Busy: prop.True},
					})
				})
			}, testkit.WithSize(120, 60))
			waitForSleep(t, tt)
			hidden.Set(true)
			tt.Frame()
			if tt.Timers() != 0 {
				t.Fatalf("hiding mid-sleep left %d timer(s) active", tt.Timers())
			}
			assertNoFurtherPaints(t, tt)
		})
	})

	t.Run("SummaryFieldPreservesClickableParentRow", func(t *testing.T) {
		parentClicks := 0
		tt := testkit.New(t, func() {
			ui.Row().
				Style(s.Width(200), s.Height(56), s.Padding(8)).
				OnClick(func() { parentClicks++ }).
				Children(func() {
					box := ui.Box().Style(s.Width(120), s.Height(36)).Label("InnerBox")
					pixelbutton.SummaryField(box, false)
				})
		}, testkit.WithSize(240, 80), testkit.WithMode(theme.AppearanceLight))

		r := tt.MustFind("InnerBox")
		before := bytes.Clone(tt.Image().Pix)
		tt.ClickAt(r.Center())
		if parentClicks != 1 {
			t.Fatalf("SummaryField on inert Box stole click from clickable parent row: parentClicks=%d", parentClicks)
		}
		tt.Advance(40 * time.Millisecond)
		if bytes.Equal(before, tt.Image().Pix) {
			t.Fatal("SummaryField did not render click ripple feedback on inert Box")
		}
	})
}

func TestSummaryGlyphFollowsScopedReducedMotionAndTokens(t *testing.T) {
	reduced := ui.NewSignal(true)
	baseTok := theme.Resolve(theme.AppearanceLight, false)
	tokSig := ui.NewSignal(baseTok)

	tt := testkit.New(t, func() {
		theme.WithTokens(tokSig, func() {
			theme.WithReducedMotion(reduced, func() {
				pixelbutton.Button("Working", pixelbutton.Options{
					SummaryGlyph: true,
					Style:        button.Style{Variant: button.Neutral, IconOnly: true, Busy: prop.True},
				})
			})
		})
	}, testkit.WithSize(120, 80), testkit.WithMode(theme.AppearanceLight))
	tt.Frame()
	tt.Advance(200 * time.Millisecond)

	// Switch scoped Accent via public AppearanceOptions (changes Action.InlineText
	// used by summaryGlyph's lit dots on Light Neutral while surface/text stay equal).
	r := tt.MustAccessByRole(ui.RoleButton, "Working").Bounds
	before := testkit.CloneRGBA(tt.Image())

	accentTok := theme.ResolveOptions(theme.AppearanceOptions{
		Mode:   theme.AppearanceLight,
		Accent: s.RGB(240, 20, 20),
	}, false)
	tokSig.Set(accentTok)
	tt.Frame()
	after := tt.Image()

	diffs := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
				diffs++
			}
		}
	}
	if diffs == 0 {
		t.Fatal("summaryGlyph did not repaint when scoped Accent changed")
	}

	// While reduced motion remains true, advancing time must keep the glyph static.
	staticSnap := testkit.CloneRGBA(tt.Image())
	tt.Advance(240 * time.Millisecond)
	if !bytes.Equal(staticSnap.Pix, tt.Image().Pix) {
		t.Fatal("summaryGlyph animated while scoped reduced motion was true")
	}

	// Switching scoped reduced motion from true to false must resume animation.
	reduced.Set(false)
	tt.Frame()
	beforeAnim := testkit.CloneRGBA(tt.Image())
	animDiffs := 0
	for range 6 {
		tt.Advance(80 * time.Millisecond)
		cur := tt.Image()
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if beforeAnim.RGBAAt(x, y) != cur.RGBAAt(x, y) {
					animDiffs++
				}
			}
		}
		if animDiffs > 0 {
			break
		}
	}
	if animDiffs == 0 {
		t.Fatal("summaryGlyph did not resume animating after scoped reduced motion switched from true to false")
	}
}
