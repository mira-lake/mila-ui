package slideconfirm_test

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slideconfirm"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func cloneRGBA(src *image.RGBA) *image.RGBA {
	out := image.NewRGBA(src.Rect)
	copy(out.Pix, src.Pix)
	return out
}

func cropRGBA(img *image.RGBA, r ui.Rect, scale int) []byte {
	x0 := max(0, int(r.X)*scale)
	y0 := max(0, int(r.Y)*scale)
	x1 := min(img.Bounds().Dx(), int(r.X+r.W)*scale)
	y1 := min(img.Bounds().Dy(), int(r.Y+r.H)*scale)
	if x1 <= x0 || y1 <= y0 {
		return nil
	}
	out := make([]byte, 0, (x1-x0)*(y1-y0)*4)
	for y := y0; y < y1; y++ {
		off := y*img.Stride + x0*4
		out = append(out, img.Pix[off:off+(x1-x0)*4]...)
	}
	return out
}

func observePaints(count *int) {
	ui.Box().Style(s.Position(s.Absolute), s.Width(1), s.Height(1)).Draw(func(p *ui.Painter, _ ui.Rect) {
		*count++
		p.RepaintAfter(time.Hour)
	})
}

func TestSlideDoneStateDistinctFromDisabled(t *testing.T) {
	renderSlide := func(done, disabled bool) *image.RGBA {
		confirmed := ui.NewSignal(done)
		tt := testkit.New(t, func() {
			tokens := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Padding(12),
				s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
			).Children(func() {
				slideconfirm.Confirm(confirmed, "Slide to confirm", slideconfirm.Options{
					Variant: slideconfirm.Danger,
				}).Disabled(disabled)
			})
		}, testkit.WithSize(280, 64), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.Frame()
		return cloneRGBA(tt.Image())
	}
	if bytes.Equal(renderSlide(true, false).Pix, renderSlide(false, true).Pix) {
		t.Fatal("Confirm Done state reused Disabled appearance instead of semantic completion styling")
	}
}

func TestSlideBusyFaceBlocksInputWithinClickableParent(t *testing.T) {
	busy := ui.NewSignal(false)
	lateDisabled := ui.NewSignal(false)
	confirmed := ui.NewSignal(false)
	parentCalls, calls := 0, 0
	tt := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Row().Style(s.Width(240), s.Height(64)).OnClick(func() { parentCalls++ }).Children(func() {
				slideconfirm.Confirm(confirmed, "Action", slideconfirm.Options{
					Busy: busy.Get, BusyLabel: prop.Str("Action"), OnConfirm: func() { calls++ },
				}).Disabled(lateDisabled)
			})
			ui.Button("Next")
		})
	}, testkit.WithSize(280, 120), testkit.WithMode(theme.AppearanceLight))
	r := tt.MustAccessByRole(ui.RoleSlider, "Action").Bounds
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	busy.Set(true)
	tt.Frame()
	tt.Release(ui.Point{X: x, Y: y})
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyEnter)
	info, ok := tt.AccessByRole(ui.RoleSlider, "Action")
	if !ok || !info.Disabled || !info.Busy {
		t.Fatalf("busy semantics: %+v, found=%t", info, ok)
	}
	for _, px := range []float32{r.X + 2, x, r.X + r.W - 2} {
		tt.ClickAt(ui.Point{X: px, Y: y})
	}
	if calls != 0 || parentCalls != 0 || confirmed.Peek() {
		t.Fatalf("busy action took input: calls=%d parent=%d confirmed=%t", calls, parentCalls, confirmed.Peek())
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") {
		t.Fatal("busy action took a tab stop")
	}
	lateDisabled.Set(true)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleSlider, "Action"); !ok || !info.Disabled || info.Focusable {
		t.Fatalf("explicitly disabled semantics: %+v, found=%t", info, ok)
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Action") {
		t.Fatal("disabled action took keyboard focus")
	}
}

func TestSlidePrimaryPuckAndWakeContrast(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	// A solid center samples the glyph ink without antialiasing thin strokes.
	glyph := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M5 5H19V19H5Z"/></svg>`))
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			for _, accent := range []s.Color{s.Transparent, s.Hex("#d928bc")} {
				o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast, Accent: accent}
				t.Run(fmt.Sprintf("%s/hc=%t/accent=%v", preset.Name, highContrast, accent), func(t *testing.T) {
					confirmed := ui.NewSignal(false)
					busy := ui.NewSignal(false)
					const label, ready, working = "Slide to confirm", "Ready", "Working"
					tt := testkit.New(t, func() {
						tokens := theme.TokensOf()
						ui.Box().Style(
							s.Width(s.Fill), s.Height(s.Fill),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
						).Children(func() {
							glyphFn := func() *ui.SVG { return glyph }
							slideconfirm.Confirm(confirmed, label, slideconfirm.Options{
								Variant: slideconfirm.Primary, Icon: glyphFn, ArmedIcon: glyphFn, Threshold: .98,
								ArmedLabel: prop.Str(ready), BusyLabel: prop.Str(working), Busy: busy.Get,
							})
						})
					}, testkit.WithSize(360, 100), testkit.WithAppearanceOptions(o), testkit.WithHighContrast(highContrast))
					tok := tt.Tokens().Peek()
					el := tt.MustAccessByRole(ui.RoleSlider, label)
					r := el.Bounds
					y := int(r.Y + r.H/2)
					const puckCenterInset = 33
					checkPuck := func(blend float32, x float32) s.Color {
						t.Helper()
						img := tt.Image()
						ink, face := img.RGBAAt(int(x), y), img.RGBAAt(int(x)-15, y)
						col := s.RGB(ink.R, ink.G, ink.B)
						floor := theme.ContrastNonText
						if highContrast {
							floor = theme.ContrastNormalText
						}
						if ratio := theme.ContrastRatio(col, s.RGB(face.R, face.G, face.B)); ratio < floor-.06 {
							t.Errorf("armed blend %.2f: glyph contrast %.2f < %.2f (%v / %v)", blend, ratio, floor, ink, face)
						}
						return col
					}
					x := r.X + puckCenterInset
					rest := checkPuck(0, x)
					if o.DarkPreset == theme.PresetQuietNoir && accent.A == 0 && max(rest.R, rest.G, rest.B)-min(rest.R, rest.G, rest.B) > 3 {
						t.Errorf("monochrome theme has a tinted slide glyph: %v", rest)
					}
					if accent.A != 0 && (rest.R <= rest.G || rest.B <= rest.G) {
						t.Errorf("custom magenta accent lost its hue: %v", rest)
					}

					tt.Press(ui.Point{X: x, Y: float32(y)}, 0)
					tt.MoveTo(ui.Point{X: x + .975*(r.W-2*puckCenterInset), Y: float32(y)})
					tt.MoveTo(ui.Point{X: r.X + r.W - 5, Y: float32(y)})
					var elapsed time.Duration
					for _, blend := range []float32{0, .25, .35, .4, .5, .55, .75, 1} {
						at := time.Duration(float64(theme.DurationFast) * (1 - math.Cbrt(1-float64(blend))))
						tt.Advance(at - elapsed)
						tt.Frame()
						checkPuck(blend, r.X+r.W-puckCenterInset-3)
						elapsed = at
					}
					tt.Advance(theme.DurationNormal)
					checkLabel := func(text string) {
						t.Helper()
						b := tt.MustFind(text)
						img := tt.Image()
						crest := img.RGBAAt(int(r.X+r.W)-68, int(r.Y)+13)
						crestColor := s.RGB(crest.R, crest.G, crest.B)
						if ratio := theme.ContrastRatio(tok.Action.OnPrimary, crestColor); ratio < theme.ContrastNormalText-.07 {
							t.Errorf("wake label %q has %.2f contrast against the crest", text, ratio)
						}
						if o.DarkPreset == theme.PresetQuietNoir && accent.A == 0 && max(crest.R, crest.G, crest.B)-min(crest.R, crest.G, crest.B) > 3 {
							t.Errorf("monochrome theme has a tinted wake crest: %v", crest)
						}
						if accent.A != 0 && (crest.R <= crest.G || crest.B <= crest.G) {
							t.Errorf("custom magenta crest lost its hue: %v", crest)
						}
						best := 1.0
						for sx := int(b.X); sx < int(b.X+b.W); sx++ {
							bg := img.RGBAAt(sx, int(r.Y)+13)
							for sy := int(b.Y); sy < int(b.Y+b.H); sy++ {
								p := img.RGBAAt(sx, sy)
								best = max(best, theme.ContrastRatio(s.RGB(p.R, p.G, p.B), s.RGB(bg.R, bg.G, bg.B)))
							}
						}
						if best < theme.ContrastNormalText-.07 {
							t.Errorf("wake label %q contrast %.2f", text, best)
						}
					}
					checkLabel(ready)
					tt.CancelPress()
					busy.Set(true)
					tt.Frame()
					tt.Advance(theme.DurationNormal)
					checkLabel(working)
				})
			}
		}
	}
}

func TestSlideCompactMiniFloorHeight(t *testing.T) {
	confirmedCompact := ui.NewSignal(false)
	confirmedMini := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			slideconfirm.Confirm(confirmedCompact, "Compact slide", slideconfirm.Options{Size: theme.ControlCompact})
			slideconfirm.Confirm(confirmedMini, "Mini slide", slideconfirm.Options{Size: theme.ControlMini})
		})
	}, testkit.WithSize(420, 220), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	if slideC, ok := tt.AccessByRole(ui.RoleSlider, "Compact slide"); !ok || slideC.Bounds.H != 48 {
		t.Fatalf("Compact Confirm bounds = %+v, ok=%v, want Small floor H=48", slideC.Bounds, ok)
	}
	if slideM, ok := tt.AccessByRole(ui.RoleSlider, "Mini slide"); !ok || slideM.Bounds.H != 48 {
		t.Fatalf("Mini Confirm bounds = %+v, ok=%v, want Small floor H=48", slideM.Bounds, ok)
	}
}

func TestSlideBusyMotionStopsAndResumes(t *testing.T) {
	const clipW = 160
	explicit := ui.NewSignal(false)
	ancestor := ui.NewSignal(false)
	lateParent := ui.NewSignal(false)
	chained := ui.NewSignal(false)
	confirmed := ui.NewSignal(false)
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
				slideconfirm.Confirm(confirmed, "Load", slideconfirm.Options{Busy: prop.True}).
					Disabled(func() bool { return explicit.Get() || chained.Get() })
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
}

func TestSlideBusyOrbitalClippedWithinTrack(t *testing.T) {
	confirmed := ui.NewSignal(false)
	left := ui.NewSignal[float32](0)
	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(180), s.Height(64), s.Overflow(s.ScrollX)).Scrollbars(false).Children(func() {
			slideconfirm.Confirm(confirmed, "Confirm", slideconfirm.Options{Busy: prop.True}).
				Style(s.Position(s.Absolute), s.Width(160), s.Dynamic(func() s.Attr { return s.Left(left.Get()) }))
		})
	}, testkit.WithSize(240, 80))
	tt.Advance(time.Second)
	left.Set(100)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	painted := tt.Stats().Painted
	clippedSnap := bytes.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() > 0 || tt.Stats().Painted != painted || !bytes.Equal(clippedSnap, tt.Image().Pix) {
		t.Fatalf("clipped orbital: frameRequested=%t timers=%d extra paints=%d", tt.FrameRequested(), tt.Timers(), tt.Stats().Painted-painted)
	}
	left.Set(0)
	tt.Frame()
	painted = tt.Stats().Painted
	visibleSnap := bytes.Clone(tt.Image().Pix)
	tt.Advance(time.Second)
	if tt.Stats().Painted == painted || bytes.Equal(visibleSnap, tt.Image().Pix) {
		t.Fatal("visible orbital did not resume")
	}
}

func TestSlideConfirmDisabledContract(t *testing.T) {
	confirmed := ui.NewSignal(false)
	fires := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return slideconfirm.Confirm(confirmed, "Confirm", slideconfirm.Options{
				OnConfirm: func() {
					fires++
					confirmed.Set(false)
				},
			})
		},
		Trigger: func(h *testkit.Harness) {
			r := h.MustAccessByRole(ui.RoleSlider, "Confirm").Bounds
			start := slideHandleCenter(r, false)
			end := ui.Point{X: r.X + r.W - 12, Y: start.Y}
			h.Press(start, 0)
			h.MoveTo(end)
			h.Release(end)
		},
		Fires: func() int { return fires },
	})
}

func TestMyGo1SlideConfirmContracts(t *testing.T) {
	t.Run("NilAndTypedNilSafe", func(t *testing.T) {
		var nilStrSig *ui.Signal[string]
		var nilBoolSig *ui.Signal[bool]
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(6)).Children(func() {
				slideconfirm.Confirm(nil, nilStrSig, slideconfirm.Options{})
				slideconfirm.Confirm(nilBoolSig, "SlideTypedNil", slideconfirm.Options{})
			})
		}, testkit.WithSize(420, 200), testkit.WithReduceMotion(true))
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		if motionPending(tt) {
			t.Fatalf("nil slideconfirm left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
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
		slideConfirmed := ui.NewSignal(false)

		tt := testkit.New(t, func() {
			ui.Themed(subTheme).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
					slideconfirm.Confirm(slideConfirmed, "Slide", slideconfirm.Options{Variant: slideconfirm.Primary})
				})
			})
		}, testkit.WithSize(400, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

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
		left := ui.NewSignal[float32](500)
		tt := testkit.New(t, func() {
			ui.Box().Style(s.Width(400), s.Height(120), s.Overflow(s.Clip)).Children(func() {
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Top(16),
					s.Dynamic(func() s.Attr { return s.Left(left.Get()) }),
				).Children(func() {
					slideconfirm.Confirm(ui.NewSignal(false), "Slide", slideconfirm.Options{Busy: prop.True})
				})
			})
		}, testkit.WithSize(400, 120))
		tt.Advance(100 * time.Millisecond)
		if motionPending(tt) {
			t.Fatalf("initially offscreen left pending motion: frameReq=%v anim=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
		left.Set(12)
		tt.Frame()
		if !motionPending(tt) {
			t.Fatal("did not resume animation when moved onscreen")
		}
		left.Set(500)
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		if motionPending(tt) {
			t.Fatalf("moved back offscreen left pending motion: frameReq=%v anim=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
	})

	t.Run("PurePaintAnimationBudgets", func(t *testing.T) {
		zeroLayout := testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}
		confirmed := ui.NewSignal(false)
		busy := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				slideconfirm.Confirm(confirmed, "Slide to deploy", slideconfirm.Options{Busy: busy.Get})
			})
		}, testkit.WithSize(400, 120))
		r := tt.MustAccessByRole(ui.RoleSlider, "Slide to deploy").Bounds
		h := slideHandleCenter(r, false)
		mid := ui.Point{X: r.X + r.W*0.65, Y: h.Y}
		tt.Press(h, 0)
		tt.MoveTo(mid)
		tt.Release(mid)
		tt.Frame()
		tt.AssertBudget("slide spring return steady paint", zeroLayout, func() {
			tt.Advance(150 * time.Millisecond)
		})
		busy.Set(true)
		tt.Advance(300 * time.Millisecond)
		tt.AssertBudget("slide busy orbital steady paint", zeroLayout, func() {
			tt.Advance(200 * time.Millisecond)
		})
	})

	t.Run("DragUnderTransformedAncestor", func(t *testing.T) {
		confirmed := ui.NewSignal(false)
		calls := 0
		tt := testkit.New(t, func() {
			ui.Box().Style(s.Padding(16), s.Translate(48, 24), s.Scale(0.8)).Children(func() {
				slideconfirm.Confirm(confirmed, "Slide transformed", slideconfirm.Options{
					ArmedLabel: prop.Str("Release transformed"),
					OnConfirm:  func() { calls++ },
				})
			})
		}, testkit.WithSize(520, 220))
		tt.SetLocale("en")
		tt.Frame()
		r := tt.MustAccessByRole(ui.RoleSlider, "Slide transformed").Bounds
		start := ui.Point{X: r.X + r.H*0.5, Y: r.Y + r.H/2}
		end := ui.Point{X: r.X + r.W - r.H*0.3, Y: r.Y + r.H/2}
		tt.Press(start, 0)
		tt.MoveTo(end)
		if !tt.HasText("Release transformed") {
			t.Fatalf("drag under transformed ancestor did not arm (bounds=%+v)", r)
		}
		tt.Release(end)
		if !confirmed.Peek() || calls != 1 {
			t.Fatalf("drag under transformed ancestor did not confirm: confirmed=%v calls=%d", confirmed.Peek(), calls)
		}
	})

	t.Run("NonClobberingCallerSlots", func(t *testing.T) {
		var drawCalls, drawOverCalls, hoverCalls, observeCalls int
		confirmedSlide := ui.NewSignal(false)
		var slideEl ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				slideEl = slideconfirm.Confirm(confirmedSlide, "SlideSlot", slideconfirm.Options{})
				slideEl.Draw(func(*ui.Painter, ui.Rect) { drawCalls++ })
				slideEl.DrawOver(func(*ui.Painter, ui.Rect) { drawOverCalls++ })
				slideEl.OnHover(func(bool) { hoverCalls++ })
				slideEl.ObserveInput(func(ui.InputEvent) { observeCalls++ })
			})
		}, testkit.WithSize(420, 120))
		tt.Frame()
		if drawCalls == 0 || drawOverCalls == 0 {
			t.Fatalf("caller Draw/DrawOver slots were clobbered: draw=%d drawOver=%d", drawCalls, drawOverCalls)
		}
		sr := tt.MustAccessByRole(ui.RoleSlider, "SlideSlot").Bounds
		tt.MoveTo(sr.Center())
		tt.ClickAt(sr.Center())
		if hoverCalls == 0 || observeCalls == 0 {
			t.Fatalf("caller OnHover/ObserveInput slots were clobbered: hover=%d observe=%d", hoverCalls, observeCalls)
		}
		slideEl.Draw(nil).DrawOver(nil).OnHover(nil).ObserveInput(nil)
		tt.Frame()
		sh := slideHandleCenter(sr, false)
		se := ui.Point{X: sr.X + sr.W - 12, Y: sh.Y}
		tt.Press(sh, 0)
		tt.MoveTo(se)
		tt.Release(se)
		if !confirmedSlide.Peek() {
			t.Fatal("clearing caller slots broke Confirm drag")
		}
	})

	t.Run("PressThenAncestorDisableReleaseGuard", func(t *testing.T) {
		parentDis := ui.NewSignal(false)
		confirmed := ui.NewSignal(false)
		calls := 0
		tt := testkit.New(t, func() {
			ui.Box().Disabled(parentDis).Children(func() {
				slideconfirm.Confirm(confirmed, "Slide guard", slideconfirm.Options{
					OnConfirm: func() { calls++ },
				})
			})
		}, testkit.WithSize(400, 100))
		r := tt.MustAccessByRole(ui.RoleSlider, "Slide guard").Bounds
		h := slideHandleCenter(r, false)
		end := ui.Point{X: r.X + r.W - 12, Y: h.Y}
		tt.Press(h, 0)
		tt.MoveTo(end)
		parentDis.Set(true)
		tt.Frame()
		tt.Release(end)
		if confirmed.Peek() || calls != 0 {
			t.Fatalf("Confirm confirmed after ancestor disabled mid-drag: confirmed=%v calls=%d", confirmed.Peek(), calls)
		}
	})

	t.Run("ReleaseCoordinateProjection", func(t *testing.T) {
		confirmed := ui.NewSignal(false)
		calls := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(20)).Children(func() {
				slideconfirm.Confirm(confirmed, "Quick flick", slideconfirm.Options{
					OnConfirm: func() { calls++ },
				})
			})
		}, testkit.WithSize(420, 120))
		r := tt.MustAccessByRole(ui.RoleSlider, "Quick flick").Bounds
		h := slideHandleCenter(r, false)
		end := ui.Point{X: r.X + r.W - 12, Y: h.Y}
		tt.Press(h, 0)
		tt.Release(end)
		if !confirmed.Peek() || calls != 1 {
			t.Fatalf("release coordinate projection failed: confirmed=%v calls=%d", confirmed.Peek(), calls)
		}
	})

	t.Run("ReactivePropTransitions", func(t *testing.T) {
		confirmed := ui.NewSignal(false)
		dis := ui.NewSignal(false)
		busy := ui.NewSignal(false)
		red := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
				theme.WithReducedMotion(red, func() {
					slideconfirm.Confirm(confirmed, "Deploy", slideconfirm.Options{
						BusyLabel: prop.Str("Deploying"),
						Busy:      busy.Get,
					}).Disabled(dis)
				})
				ui.Button("Next")
			})
		}, testkit.WithSize(400, 140))

		info := tt.MustAccessByRole(ui.RoleSlider, "Deploy")
		if info.Disabled || info.Busy || !info.Focusable {
			t.Fatalf("initial enabled state wrong: %+v", info)
		}
		busy.Set(true)
		tt.Frame()
		info = tt.MustAccessByRole(ui.RoleSlider, "Deploying")
		if !info.Busy || !info.Disabled {
			t.Fatalf("Busy=true missing busy semantics: %+v", info)
		}
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Next") {
			t.Fatal("Busy=true remained a Tab stop")
		}
		if !motionPending(tt) {
			t.Fatal("expected busy motion while reduced=false")
		}
		red.Set(true)
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		if motionPending(tt) {
			t.Fatal("WithReducedMotion=true left pending frames")
		}
	})

	t.Run("ReactiveIconsRepaint", func(t *testing.T) {
		confirmed := ui.NewSignal(false)
		restIcon := ui.NewSignal(icons.ChevronsRight())
		armedIcon := ui.NewSignal(icons.LockOpen())
		doneIcon := ui.NewSignal(icons.Check())
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(20)).Children(func() {
				slideconfirm.Confirm(confirmed, "Slide icon swap", slideconfirm.Options{
					Icon:          restIcon.Get,
					ArmedIcon:     armedIcon.Get,
					ConfirmedIcon: doneIcon.Get,
				})
			})
		}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		scale := max(1, tt.Image().Bounds().Dx()/420)
		r := tt.MustAccessByRole(ui.RoleSlider, "Slide icon swap").Bounds

		before := cropRGBA(tt.Image(), r, scale)
		restIcon.Set(icons.ArrowRight())
		tt.Frame()
		if bytes.Equal(before, cropRGBA(tt.Image(), r, scale)) {
			t.Fatal("swapping Icon while idle did not repaint")
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnd)
		tt.Frame()
		before = cropRGBA(tt.Image(), r, scale)
		armedIcon.Set(icons.ShieldAlert())
		tt.Frame()
		if bytes.Equal(before, cropRGBA(tt.Image(), r, scale)) {
			t.Fatal("swapping ArmedIcon while key-armed did not repaint")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		before = cropRGBA(tt.Image(), r, scale)
		doneIcon.Set(icons.Sparkles())
		tt.Frame()
		if bytes.Equal(before, cropRGBA(tt.Image(), r, scale)) {
			t.Fatal("swapping ConfirmedIcon while confirmed did not repaint")
		}
	})

	t.Run("SymbolicPaletteColorsMatchResolved", func(t *testing.T) {
		base := *theme.Resolve(theme.AppearanceLight, false)
		native := base.Native
		symTok := base
		symTok.Action.Primary = s.Palette.Accent
		symTok.Action.OnPrimary = s.Palette.AccentText
		symTok.Disabled.Surface = s.Palette.Surface
		symTok.Disabled.Border = s.Palette.Border
		resTok := base
		resTok.Action.Primary = native.Resolve(s.Palette.Accent)
		resTok.Action.OnPrimary = native.Resolve(s.Palette.AccentText)
		resTok.Disabled.Surface = native.Resolve(s.Palette.Surface)
		resTok.Disabled.Border = native.Resolve(s.Palette.Border)
		symSig := ui.NewSignal(&symTok)
		resSig := ui.NewSignal(&resTok)
		build := func(tokSig *ui.Signal[*theme.Tokens]) {
			theme.WithTokens(tokSig, func() {
				ui.Box().Style(s.Padding(12)).Children(func() {
					slideconfirm.Confirm(ui.NewSignal(false), "Slide", slideconfirm.Options{
						Variant: slideconfirm.Primary,
					}).Disabled(true)
				})
			})
		}
		now := time.Unix(1_700_000_000, 0)
		ttSym := testkit.New(t, func() { build(symSig) }, testkit.WithSize(400, 100), testkit.WithNow(now), testkit.WithReduceMotion(true))
		ttRes := testkit.New(t, func() { build(resSig) }, testkit.WithSize(400, 100), testkit.WithNow(now), testkit.WithReduceMotion(true))
		if !bytes.Equal(ttSym.Image().Pix, ttRes.Image().Pix) {
			t.Fatal("symbolic s.Palette.* tokens rendered differently from resolved concrete colors")
		}
	})

	t.Run("InitiallyOffscreenBusyToggle", func(t *testing.T) {
		confirmed := ui.NewSignal(false)
		busy := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Box().Style(s.Width(200), s.Height(100), s.Overflow(s.Clip)).Children(func() {
				ui.Box().Style(s.Position(s.Absolute), s.Left(500), s.Top(10)).Children(func() {
					slideconfirm.Confirm(confirmed, "Offscreen", slideconfirm.Options{Busy: busy.Get})
				})
			})
		}, testkit.WithSize(200, 100))
		busy.Set(true)
		tt.Frame()
		if motionPending(tt) {
			t.Fatalf("initially offscreen Busy=true left pending motion: frameReq=%v anim=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
		busy.Set(false)
		tt.Frame()
		if motionPending(tt) {
			t.Fatalf("initially offscreen Busy=false left pending motion: frameReq=%v anim=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
	})
}
