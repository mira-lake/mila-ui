package icons_test

import (
	"bytes"
	"context"
	"image"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func morphScheduled(h *testkit.Harness) bool {
	return h.Animating() || h.FrameRequested() || h.Timers() > 0
}

func fixedColor(c s.Color) func() s.Color {
	if !c.IsSet() {
		return nil
	}
	return func() s.Color { return c }
}

func TestMorphVariantCatalogAndLookup(t *testing.T) {
	variants := icons.MorphVariants()
	wantNames := []string{"sidebar", "list", "grid", "compact", "menu", "search", "play", "check"}
	if len(variants) != len(wantNames) {
		t.Fatalf("len(MorphVariants()) = %d, want %d", len(variants), len(wantNames))
	}
	for i, v := range variants {
		if !v.Valid() {
			t.Fatalf("variant %d reports Valid() = false", i)
		}
		if v.String() != wantNames[i] {
			t.Fatalf("variant %d String() = %q, want %q", i, v.String(), wantNames[i])
		}
		got, ok := icons.MorphVariantByName("  " + wantNames[i] + " ")
		if !ok || got != v {
			t.Fatalf("MorphVariantByName(%q) = (%v, %v), want (%v, true)", wantNames[i], got, ok, v)
		}
	}

	// Mutating the returned slice must not affect subsequent calls.
	variants[0] = icons.MorphCheck
	if icons.MorphVariants()[0] != icons.MorphSidebar {
		t.Fatal("mutating MorphVariants() affected subsequent calls")
	}

	if _, ok := icons.MorphVariantByName("unknown"); ok {
		t.Fatal("MorphVariantByName(unknown) unexpectedly succeeded")
	}

	invalid := icons.MorphVariant(99)
	if invalid.Valid() || invalid.String() != "" {
		t.Fatalf("invalid variant Valid=%v String=%q, want false and empty", invalid.Valid(), invalid.String())
	}

	// Invalid variant must render nothing, schedule zero frames, and reset
	// any prior motion state (valid -> invalid -> valid).
	variant := ui.NewSignal(icons.MorphMenu)
	active := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.DynamicOn(variant.Get, func(v icons.MorphVariant) {
			icons.Morph(v, active, icons.MorphOptions{Size: 24})
		})
	}, testkit.WithSize(32, 32), testkit.WithMode(theme.AppearanceDark))

	if morphScheduled(h) {
		t.Fatal("initial valid mount scheduled idle frame")
	}
	variant.Set(invalid)
	active.Set(false)
	h.Frame()
	if morphScheduled(h) {
		t.Fatal("invalid variant scheduled frame")
	}
	// Returning to the original variant with active=false must mount freshly settled
	// rather than animating from the stale active=true state before invalidation.
	variant.Set(icons.MorphMenu)
	h.Frame()
	if morphScheduled(h) {
		t.Fatal("returning from invalid to prior variant reused stale motion state and animated")
	}
}

func TestMorphAllRecipesStatesMidpointsAndGuards(t *testing.T) {
	ink := s.RGB(235, 240, 248)
	blank := renderIconImage(t, 24, func(*ui.Painter, ui.Rect) {})
	nan := float32(math.NaN())
	pinf := float32(math.Inf(1))
	ninf := float32(math.Inf(-1))

	for _, variant := range icons.MorphVariants() {
		t.Run(variant.String(), func(t *testing.T) {
			for _, size := range []int{14, 16, 20, 24} {
				offImg := renderIconImage(t, size, func(p *ui.Painter, r ui.Rect) {
					icons.PaintMorph(p, r, variant, 0, ink)
				})
				midImg := renderIconImage(t, size, func(p *ui.Painter, r ui.Rect) {
					icons.PaintMorph(p, r, variant, 0.5, ink)
				})
				onImg := renderIconImage(t, size, func(p *ui.Painter, r ui.Rect) {
					icons.PaintMorph(p, r, variant, 1, ink)
				})

				if changed, _, _ := pixelDiffStats(offImg, onImg); changed == 0 {
					t.Errorf("%s at %d DIP: inactive and active frames are identical", variant, size)
				}
				if changed, _, _ := pixelDiffStats(offImg, midImg); changed == 0 {
					t.Errorf("%s at %d DIP: midpoint matches inactive frame", variant, size)
				}
				if changed, _, _ := pixelDiffStats(midImg, onImg); changed == 0 {
					t.Errorf("%s at %d DIP: midpoint matches active frame", variant, size)
				}
			}

			// Out-of-range finite progress clamps; non-finite falls back to 0.
			rest := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
				icons.PaintMorph(p, r, variant, 0, ink)
			})
			active := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
				icons.PaintMorph(p, r, variant, 1, ink)
			})
			for _, p0 := range []float32{-1.5, nan, pinf, ninf} {
				got := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
					icons.PaintMorph(p, r, variant, p0, ink)
				})
				if !bytes.Equal(rest.Pix, got.Pix) {
					t.Errorf("%s PaintMorph(progress=%v) did not match inactive pose", variant, p0)
				}
			}
			clampedHi := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
				icons.PaintMorph(p, r, variant, 2.5, ink)
			})
			if !bytes.Equal(active.Pix, clampedHi.Pix) {
				t.Errorf("%s PaintMorph(2.5) did not clamp to active pose", variant)
			}

			// Invalid rects and transparent color must be clean no-ops.
			for _, br := range []ui.Rect{
				{X: nan, Y: 0, W: 24, H: 24},
				{X: 0, Y: 0, W: 0, H: 24},
				{X: 0, Y: 0, W: 24, H: -2},
				{X: 0, Y: 0, W: pinf, H: 24},
			} {
				got := renderIconImage(t, 24, func(p *ui.Painter, _ ui.Rect) {
					icons.PaintMorph(p, br, variant, 0.5, ink)
				})
				if !bytes.Equal(blank.Pix, got.Pix) {
					t.Errorf("%s PaintMorph drew with invalid rect %+v", variant, br)
				}
			}
			transparent := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
				icons.PaintMorph(p, r, variant, 0.5, s.Transparent)
			})
			if !bytes.Equal(blank.Pix, transparent.Pix) {
				t.Errorf("%s PaintMorph drew with transparent color", variant)
			}
		})
	}
}

func TestMorphMidFlightReversalPaintBudgetAndZeroIdleFrames(t *testing.T) {
	ink := s.RGB(235, 240, 248)
	bg := s.RGB(18, 20, 24)
	ease := ui.CubicBezier(0.645, 0.045, 0.355, 1)
	midP := ease(0.5)
	revDur := time.Duration(math.Round(float64(300*time.Millisecond) * float64(midP)))
	// Tester.Frame() steps 16ms; verify exact continuous progress at 16ms and 48ms into reversal.
	step1P := midP + (0-midP)*ease(float32(16*time.Millisecond)/float32(revDur))
	step2P := midP + (0-midP)*ease(float32(48*time.Millisecond)/float32(revDur))

	for _, variant := range icons.MorphVariants() {
		t.Run(variant.String(), func(t *testing.T) {
			active := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Box().Style(s.Width(24), s.Height(24), s.Background(bg)).Children(func() {
					icons.Morph(variant, active, icons.MorphOptions{
						Size:  24,
						Color: fixedColor(ink),
					})
				})
			}, testkit.WithSize(24, 24), testkit.WithoutTheme())

			// 1. Initial mount settles with zero idle frames and matches progress=0.
			if morphScheduled(h) {
				t.Fatalf("%s scheduled idle frame on initial mount", variant)
			}
			inactiveRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
				icons.PaintMorph(p, r, variant, 0, ink)
			})
			midRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
				icons.PaintMorph(p, r, variant, midP, ink)
			})
			step1Ref := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
				icons.PaintMorph(p, r, variant, step1P, ink)
			})
			step2Ref := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
				icons.PaintMorph(p, r, variant, step2P, ink)
			})
			if !bytes.Equal(h.Image().Pix, inactiveRef.Pix) {
				t.Fatalf("%s initial frame did not match PaintMorph(0)", variant)
			}

			// 2. Flip active=true and advance 150ms (Advance(134ms) + trailing 16ms Frame = 150ms).
			active.Set(true)
			h.AssertBudget("morph-animate-paint-only", testkit.Budget{
				Made:     testkit.Zero,
				Measured: testkit.Zero,
				Arranged: testkit.Zero,
			}, func() {
				h.Advance(134 * time.Millisecond)
			})
			if !morphScheduled(h) {
				t.Fatalf("%s stopped animating prematurely at 150ms", variant)
			}
			if !bytes.Equal(h.Image().Pix, midRef.Pix) {
				t.Fatalf("%s at 150ms did not match PaintMorph(%v)", variant, midP)
			}

			// 3. Reverse mid-flight at 150ms: advancing 16ms and 48ms follows exact reversed curve.
			active.Set(false)
			h.Frame() // 16ms into reversal
			if !morphScheduled(h) {
				t.Fatalf("%s did not keep animating during mid-flight reversal", variant)
			}
			if !bytes.Equal(h.Image().Pix, step1Ref.Pix) {
				t.Fatalf("%s 16ms into reversal did not match PaintMorph(%v)", variant, step1P)
			}

			h.Advance(16 * time.Millisecond) // +32ms -> 48ms total into reversal
			if !bytes.Equal(h.Image().Pix, step2Ref.Pix) {
				t.Fatalf("%s 48ms into return did not match PaintMorph(%v)", variant, step2P)
			}

			// 4. Finish return and verify exact rest pose + zero idle frames/timers.
			h.Advance(220 * time.Millisecond)
			if !bytes.Equal(h.Image().Pix, inactiveRef.Pix) {
				t.Fatalf("%s did not settle back to inactive pose", variant)
			}
			if morphScheduled(h) {
				t.Fatalf("%s kept scheduling frames after settling (anim=%v req=%v timers=%d)",
					variant, h.Animating(), h.FrameRequested(), h.Timers())
			}
		})
	}
}

func TestMorphSubMillisecondDurationBound(t *testing.T) {
	ink := s.RGB(235, 240, 248)
	bg := s.RGB(18, 20, 24)
	active := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(24), s.Height(24), s.Background(bg)).Children(func() {
			icons.Morph(icons.MorphSidebar, active, icons.MorphOptions{
				Size:     24,
				Color:    fixedColor(ink),
				Duration: 500 * time.Microsecond,
			})
		})
	}, testkit.WithSize(24, 24), testkit.WithoutTheme())
	activeRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
		icons.PaintMorph(p, r, icons.MorphSidebar, 1, ink)
	})
	active.Set(true)
	h.Frame()
	if morphScheduled(h) {
		t.Fatal("sub-millisecond custom duration did not settle")
	}
	if !bytes.Equal(h.Image().Pix, activeRef.Pix) {
		t.Fatal("sub-millisecond custom duration did not settle on active pose")
	}
}

func TestMorphReduceMotionAndInstant(t *testing.T) {
	ink := s.RGB(235, 240, 248)
	bg := s.RGB(18, 20, 24)
	activeRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
		icons.PaintMorph(p, r, icons.MorphMenu, 1, ink)
	})

	t.Run("scoped_reduce_motion", func(t *testing.T) {
		active := ui.NewSignal(false)
		h := testkit.New(t, func() {
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				ui.Box().Style(s.Width(24), s.Height(24), s.Background(bg)).Children(func() {
					icons.Morph(icons.MorphMenu, active, icons.MorphOptions{
						Size:  24,
						Color: fixedColor(ink),
					})
				})
			})
		}, testkit.WithSize(24, 24), testkit.WithoutTheme())
		active.Set(true)
		h.Frame()
		if morphScheduled(h) {
			t.Fatal("scoped ReduceMotion scheduled frames")
		}
		if !bytes.Equal(h.Image().Pix, activeRef.Pix) {
			t.Fatal("scoped ReduceMotion did not snap immediately to active pose")
		}
	})

	t.Run("system_reduce_motion_mid_flight", func(t *testing.T) {
		active := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(24), s.Height(24), s.Background(bg)).Children(func() {
				icons.Morph(icons.MorphMenu, active, icons.MorphOptions{
					Size:  24,
					Color: fixedColor(ink),
				})
			})
		}, testkit.WithSize(24, 24), testkit.WithoutTheme())
		active.Set(true)
		h.Frame()
		h.Advance(80 * time.Millisecond)
		if !morphScheduled(h) {
			t.Fatal("expected in-flight animation before ReduceMotion enabled")
		}
		h.SetReduceMotion(true)
		h.Frame()
		if morphScheduled(h) {
			t.Fatal("enabling system ReduceMotion mid-flight did not stop frames")
		}
		if !bytes.Equal(h.Image().Pix, activeRef.Pix) {
			t.Fatal("enabling system ReduceMotion mid-flight did not settle to target")
		}
	})
}

func TestMorphDormancyHiddenOffscreenInactiveAndDisabled(t *testing.T) {
	ink := s.RGB(235, 240, 248)
	bg := s.RGB(18, 20, 24)

	t.Run("hidden_route_immediate_settle_on_return", func(t *testing.T) {
		hidden := ui.NewSignal(false)
		active := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(24), s.Height(24), s.Background(bg)).Children(func() {
				ui.Box().Style(s.Width(24), s.Height(24)).Hidden(hidden).Children(func() {
					icons.Morph(icons.MorphGrid, active, icons.MorphOptions{Size: 24, Color: fixedColor(ink)})
				})
			})
		}, testkit.WithSize(24, 24), testkit.WithoutTheme())
		activeRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
			icons.PaintMorph(p, r, icons.MorphGrid, 1, ink)
		})

		hidden.Set(true)
		h.Frame()
		active.Set(true)
		h.Frame()
		if morphScheduled(h) {
			t.Fatal("hidden ancestor route scheduled animation frames")
		}
		hidden.Set(false)
		h.Frame()
		if morphScheduled(h) {
			t.Fatal("returning from hidden route resumed animation instead of settling immediately")
		}
		if !bytes.Equal(h.Image().Pix, activeRef.Pix) {
			t.Fatal("returning from hidden route did not show settled target pose")
		}

		// Also verify hiding mid-flight settles immediately when revealed back.
		active.Set(false)
		h.Frame()
		h.Advance(80 * time.Millisecond)
		if !morphScheduled(h) {
			t.Fatal("expected active animation before hiding")
		}
		hidden.Set(true)
		h.Frame()
		if morphScheduled(h) {
			t.Fatal("hiding mid-flight did not halt frames")
		}
		hidden.Set(false)
		h.Frame()
		if morphScheduled(h) {
			t.Fatal("revealing after mid-flight hide resumed stale animation")
		}
		inactiveRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
			icons.PaintMorph(p, r, icons.MorphGrid, 0, ink)
		})
		if !bytes.Equal(h.Image().Pix, inactiveRef.Pix) {
			t.Fatal("revealing after mid-flight hide did not settle at target pose")
		}
	})

	t.Run("offscreen_clip_immediate_settle_on_return", func(t *testing.T) {
		spacer := ui.NewSignal(float32(0))
		active := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(24), s.Height(24), s.Overflow(s.Clip), s.Background(bg)).Children(func() {
				ui.Box().Style(s.Width(24), s.Height(spacer), s.NoShrink(true))
				icons.Morph(icons.MorphPlay, active, icons.MorphOptions{Size: 24, Color: fixedColor(ink)})
			})
		}, testkit.WithSize(24, 24), testkit.WithoutTheme())
		activeRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
			icons.PaintMorph(p, r, icons.MorphPlay, 1, ink)
		})

		spacer.Set(240)
		h.Frame()
		active.Set(true)
		h.Frame()
		if morphScheduled(h) {
			t.Fatal("offscreen clipped Morph scheduled animation frames")
		}
		spacer.Set(0)
		h.Frame()
		if morphScheduled(h) {
			t.Fatal("returning from offscreen clip resumed animation instead of settling")
		}
		if !bytes.Equal(h.Image().Pix, activeRef.Pix) {
			t.Fatal("returning from offscreen clip did not render settled target pose")
		}
	})

	t.Run("inactive_and_hidden_window", func(t *testing.T) {
		active := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(24), s.Height(24), s.Background(bg)).Children(func() {
				icons.Morph(icons.MorphSidebar, active, icons.MorphOptions{Size: 24, Color: fixedColor(ink)})
			})
		}, testkit.WithSize(24, 24), testkit.WithoutTheme())
		activeRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
			icons.PaintMorph(p, r, icons.MorphSidebar, 1, ink)
		})
		inactiveRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
			icons.PaintMorph(p, r, icons.MorphSidebar, 0, ink)
		})

		h.SetWindowActive(false)
		active.Set(true)
		h.Frame()
		if morphScheduled(h) {
			t.Fatal("inactive window scheduled animation frames")
		}
		if !bytes.Equal(h.Image().Pix, activeRef.Pix) {
			t.Fatal("inactive window did not settle to active pose")
		}

		h.SetWindowActive(true)
		h.SetWindowHidden(true)
		active.Set(false)
		h.Frame()
		if morphScheduled(h) {
			t.Fatal("hidden window scheduled animation frames")
		}
		h.SetWindowHidden(false)
		h.Frame()
		if morphScheduled(h) {
			t.Fatal("unhiding window resumed stale animation")
		}
		if !bytes.Equal(h.Image().Pix, inactiveRef.Pix) {
			t.Fatal("unhiding window did not show settled inactive pose")
		}
	})

	t.Run("disabled_ancestor_early_and_late", func(t *testing.T) {
		active := ui.NewSignal(false)
		earlyDisabled := ui.NewSignal(false)
		lateDisabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			outer := ui.Box().Style(s.Width(24), s.Height(24), s.Background(bg)).Disabled(earlyDisabled).DimDisabled(false)
			outer.Children(func() {
				wrap := ui.Box().Style(s.Width(24), s.Height(24)).DimDisabled(false).Children(func() {
					icons.Morph(icons.MorphCheck, active, icons.MorphOptions{Size: 24, Color: fixedColor(ink)})
				})
				wrap.Disabled(lateDisabled)
			})
		}, testkit.WithSize(24, 24), testkit.WithoutTheme())
		activeRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
			icons.PaintMorph(p, r, icons.MorphCheck, 1, ink)
		})
		inactiveRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
			icons.PaintMorph(p, r, icons.MorphCheck, 0, ink)
		})

		// Early Disabled(true).
		earlyDisabled.Set(true)
		h.Frame()
		active.Set(true)
		h.Frame()
		if morphScheduled(h) {
			t.Fatal("early-disabled ancestor scheduled animation frames")
		}
		if !bytes.Equal(h.Image().Pix, activeRef.Pix) {
			t.Fatal("early-disabled ancestor did not settle to active pose")
		}

		// Late Disabled(true).
		earlyDisabled.Set(false)
		lateDisabled.Set(true)
		h.Frame()
		active.Set(false)
		h.Frame()
		if morphScheduled(h) {
			t.Fatal("late-disabled ancestor scheduled animation frames")
		}
		if !bytes.Equal(h.Image().Pix, inactiveRef.Pix) {
			t.Fatal("late-disabled ancestor did not settle to inactive pose")
		}

		// Mid-flight late-disable must immediately halt animation and settle.
		lateDisabled.Set(false)
		h.Frame()
		active.Set(true)
		h.Frame()
		if !morphScheduled(h) {
			t.Fatal("expected active animation after re-enabling")
		}
		h.Advance(80 * time.Millisecond)
		lateDisabled.Set(true)
		h.Frame()
		if morphScheduled(h) {
			t.Fatal("late-disabling mid-flight did not halt animation frames")
		}
		if !bytes.Equal(h.Image().Pix, activeRef.Pix) {
			t.Fatal("late-disabling mid-flight did not settle to active pose")
		}
	})
}

func TestMorphThemesDPIAndCheckmarkContrast(t *testing.T) {
	modes := []theme.AppearanceMode{
		theme.AppearanceLight,
		theme.AppearanceDark,
		theme.AppearanceBlack,
	}
	for _, mode := range modes {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			for _, scale := range []float32{1, 2} {
				h := testkit.New(t, func() {
					tok := theme.TokensOf()
					ui.Row().Style(
						s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
						s.Padding(8), s.Gap(8),
					).Children(func() {
						for _, v := range icons.MorphVariants() {
							icons.Morph(v, true, icons.MorphOptions{Size: 20})
						}
					})
				}, testkit.WithSize(260, 48), testkit.WithMode(mode))
				h.SetScale(scale)
				if morphScheduled(h) {
					t.Fatalf("%s scale=%g kept frames pending at rest", mode, scale)
				}
				h.Close()

				// Verify active MorphCheck renders a visible checkmark cutout vs plain solid filled box.
				for _, tc := range []struct {
					label string
					color s.Color
				}{
					{"inherited_text", s.Color{}},
					{"on_primary", app.Tokens().Action.OnPrimary},
				} {
					ink := tc.color
					if !ink.IsSet() {
						ink = app.Theme.Resolve(app.Theme.Text)
					}
					checkOn := renderThemeIconScaled(t, app.Theme, 24, scale, func() {
						icons.Morph(icons.MorphCheck, true, icons.MorphOptions{Size: 24, Color: fixedColor(tc.color)})
					})
					solidBox := renderThemeIconScaled(t, app.Theme, 24, scale, func() {
						ui.Box().Style(s.Width(24), s.Height(24)).Draw(func(p *ui.Painter, r ui.Rect) {
							p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: 16, H: 16}, ink, 4)
							p.Border(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: 16, H: 16}, ink, 2, 4)
						})
					})
					changed, maxDelta, _ := pixelDiffStats(solidBox, checkOn)
					if changed < int(10*scale) || maxDelta < 40 {
						t.Errorf("%s %s scale=%g: MorphCheck checkmark cutout not clearly visible over solid fill (changed=%d maxDelta=%d)",
							mode, tc.label, scale, changed, maxDelta)
					}
				}
			}
		})
	}

	// Custom theme with transparent Background, white Text, and dark Surface.
	t.Run("transparent_background_theme", func(t *testing.T) {
		customTheme := ui.DarkTheme()
		customTheme.Background = s.Transparent
		customTheme.Text = s.RGB(255, 255, 255)
		customTheme.Surface = s.RGB(24, 26, 30)

		checkOn := renderThemeIconScaled(t, customTheme, 24, 1, func() {
			icons.Morph(icons.MorphCheck, true, icons.MorphOptions{Size: 24, Color: fixedColor(customTheme.Text)})
		})
		solidBox := renderThemeIconScaled(t, customTheme, 24, 1, func() {
			ui.Box().Style(s.Width(24), s.Height(24)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: 16, H: 16}, customTheme.Text, 4)
				p.Border(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: 16, H: 16}, customTheme.Text, 2, 4)
			})
		})
		changed, maxDelta, _ := pixelDiffStats(solidBox, checkOn)
		if changed < 10 || maxDelta < 80 {
			t.Fatalf("transparent-background theme dropped MorphCheck checkmark (changed=%d maxDelta=%d)", changed, maxDelta)
		}
	})

	// Theme with all three candidate colors transparent: falls back by fill luminance.
	t.Run("all_transparent_theme_candidates_fallback", func(t *testing.T) {
		emptyTheme := &ui.Theme{}
		for _, tc := range []struct {
			name    string
			ink     s.Color
			wantMax bool
		}{
			{"dark_ink_gets_white_mark", s.RGB(20, 24, 30), true},
			{"light_ink_gets_black_mark", s.RGB(235, 240, 248), false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				checkOn := renderThemeIconScaled(t, emptyTheme, 24, 1, func() {
					ui.Box().Style(s.Width(24), s.Height(24)).Draw(func(p *ui.Painter, r ui.Rect) {
						icons.PaintMorph(p, r, icons.MorphCheck, 1, tc.ink)
					})
				})
				solidBox := renderThemeIconScaled(t, emptyTheme, 24, 1, func() {
					ui.Box().Style(s.Width(24), s.Height(24)).Draw(func(p *ui.Painter, r ui.Rect) {
						p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: 16, H: 16}, tc.ink, 4)
						p.Border(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: 16, H: 16}, tc.ink, 2, 4)
					})
				})
				changed, maxDelta, _ := pixelDiffStats(solidBox, checkOn)
				if changed < 10 || maxDelta < 180 {
					t.Fatalf("%s: checkmark not clearly visible (changed=%d maxDelta=%d)", tc.name, changed, maxDelta)
				}
				absDelta := func(a, b uint8) int {
					if a > b {
						return int(a - b)
					}
					return int(b - a)
				}
				strokeCount := 0
				strokeMinR := uint8(255)
				strokeMaxR := uint8(0)
				for y := 6; y < 18; y++ {
					for x := 6; x < 18; x++ {
						px := checkOn.RGBAAt(x, y)
						sb := solidBox.RGBAAt(x, y)
						dr := absDelta(px.R, sb.R)
						dg := absDelta(px.G, sb.G)
						db := absDelta(px.B, sb.B)
						if max(dr, max(dg, db)) >= 100 {
							strokeCount++
							strokeMinR = min(strokeMinR, px.R)
							strokeMaxR = max(strokeMaxR, px.R)
						}
					}
				}
				if strokeCount < 10 {
					t.Fatalf("%s: expected >= 10 high-contrast checkmark stroke pixels, got %d", tc.name, strokeCount)
				}
				if tc.wantMax {
					if strokeMaxR < 220 {
						t.Fatalf("%s: expected light fallback checkmark stroke (max R>=220), got max R=%d", tc.name, strokeMaxR)
					}
				} else {
					if strokeMinR > 35 || strokeMaxR >= 200 {
						t.Fatalf("%s: expected dark fallback checkmark stroke (min R<=35, max R<200), got R in [%d, %d]", tc.name, strokeMinR, strokeMaxR)
					}
				}
			})
		}
	})
}

func TestMorphHostButtonCompositionAndVariantChange(t *testing.T) {
	toggled := ui.NewSignal(false)
	variant := ui.NewSignal(icons.MorphPlay)
	h := testkit.New(t, func() {
		ui.ButtonBase().Style(
			s.Width(36), s.Height(36), s.Align(s.Center), s.Justify(s.Center),
		).Label("Toggle playback").OnClick(func() {
			toggled.Set(!toggled.Peek())
		}).Children(func() {
			ui.DynamicOn(variant.Get, func(v icons.MorphVariant) {
				icons.Morph(v, toggled, icons.MorphOptions{Size: 16})
			})
		})
	}, testkit.WithSize(48, 48), testkit.WithMode(theme.AppearanceDark))

	h.MustClick("Toggle playback")
	if !toggled.Peek() {
		t.Fatal("host button click did not toggle state")
	}
	if !morphScheduled(h) {
		t.Fatal("expected morph animation after host button toggle")
	}
	// Switching variant mid-flight snaps cleanly without leaking stale progress.
	h.Advance(80 * time.Millisecond)
	variant.Set(icons.MorphMenu)
	h.Frame()
	if morphScheduled(h) {
		t.Fatal("switching variant mid-flight did not settle cleanly")
	}
}

func TestMorphNonFiniteSizeAndStrokeFallback(t *testing.T) {
	nan := float32(math.NaN())
	pinf := float32(math.Inf(1))
	want := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
		icons.PaintMorph(p, ui.Rect{X: 0, Y: 0, W: 16, H: 16}, icons.MorphSearch, 1, s.RGB(235, 240, 248))
	})
	for _, bad := range []float32{nan, pinf, -5, 0} {
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(24), s.Height(24), s.Background(s.RGB(18, 20, 24))).Children(func() {
				icons.Morph(icons.MorphSearch, true, icons.MorphOptions{
					Size:        bad,
					StrokeWidth: bad,
					Color:       fixedColor(s.RGB(235, 240, 248)),
				})
			})
		}, testkit.WithSize(24, 24), testkit.WithoutTheme())
		if !bytes.Equal(want.Pix, h.Image().Pix) {
			t.Fatalf("Morph with Size=%v StrokeWidth=%v did not fall back to 16 DIP / 2 stroke", bad, bad)
		}
		h.Close()
	}
}

func renderThemeIconScaled(t *testing.T, th *ui.Theme, size int, scale float32, build func()) *image.RGBA {
	t.Helper()
	bg := th.Resolve(th.Background)
	if bg.A == 0 {
		bg = s.RGB(18, 20, 24)
	}
	h := testkit.New(t, func() {
		ui.Current().SetTheme(th)
		ui.Box().Style(s.Width(float32(size)), s.Height(float32(size)), s.Background(bg)).Children(build)
	}, testkit.WithSize(float32(size), float32(size)), testkit.WithoutTheme())
	h.SetScale(scale)
	img := cloneRGBA(h.Image())
	h.Close()
	return img
}

func cloneRGBA(src *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	copy(dst.Pix, src.Pix)
	return dst
}

func TestMorphNamedBoolAsyncAndLatePolicyAdopt(t *testing.T) {
	type toggleFlag bool
	bg := s.RGB(18, 20, 24)
	ink := s.RGB(235, 240, 248)
	activeRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
		icons.PaintMorph(p, r, icons.MorphPlay, 1, ink)
	})
	inactiveRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
		icons.PaintMorph(p, r, icons.MorphPlay, 0, ink)
	})

	t.Run("named-bool", func(t *testing.T) {
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(24), s.Height(24), s.Background(bg)).Children(func() {
				icons.Morph(icons.MorphPlay, toggleFlag(true), icons.MorphOptions{Size: 24, Color: fixedColor(ink)})
			})
		}, testkit.WithSize(24, 24), testkit.WithoutTheme())
		if !bytes.Equal(h.Image().Pix, activeRef.Pix) {
			t.Fatal("Morph dropped named bool type instead of rendering active pose")
		}
	})

	t.Run("async-bool-pending-to-ready", func(t *testing.T) {
		release := make(chan bool, 1)
		h := testkit.New(t, func() {
			asyncActive := ui.NewAsync[struct{}, bool](nil, func(_ context.Context, _ struct{}) (bool, error) {
				return <-release, nil
			})
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				ui.Box().Style(s.Width(24), s.Height(24), s.Background(bg)).Children(func() {
					icons.Morph(icons.MorphPlay, asyncActive, icons.MorphOptions{
						Size:  24,
						Color: fixedColor(ink),
					})
				})
			})
		}, testkit.WithSize(24, 24), testkit.WithoutTheme())

		if !bytes.Equal(h.Image().Pix, inactiveRef.Pix) {
			t.Fatal("pending Async Morph did not start at inactive pose")
		}
		release <- true
		deadline := time.Now().Add(2 * time.Second)
		for !bytes.Equal(h.Image().Pix, activeRef.Pix) && time.Now().Before(deadline) {
			time.Sleep(5 * time.Millisecond)
			h.Frame()
		}
		if !bytes.Equal(h.Image().Pix, activeRef.Pix) {
			t.Fatal("Async Morph did not update to active pose after resolve")
		}
	})

	t.Run("follows-late-adopt-and-provider-remount", func(t *testing.T) {
		active := ui.NewSignal(false)
		showPolicy := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(24), s.Height(24), s.Background(bg)).Children(func() {
				icons.Morph(icons.MorphPlay, active, icons.MorphOptions{Size: 24, Color: fixedColor(ink)})
				ui.Show(showPolicy.Get, func() {
					motion.Adopt(motion.Policy{ReduceMotion: true})
				})
			})
		}, testkit.WithSize(24, 24), testkit.WithoutTheme())

		// Mount provider late -> active flip snaps immediately with zero frames.
		showPolicy.Set(true)
		h.Frame()
		active.Set(true)
		h.Frame()
		if morphScheduled(h) || !bytes.Equal(h.Image().Pix, activeRef.Pix) {
			t.Fatal("Morph did not honor late Adopt ReduceMotion")
		}

		// Unmount provider -> motion resumes; remount provider -> snaps immediately again.
		showPolicy.Set(false)
		h.Frame()
		active.Set(false)
		h.Frame()
		if !morphScheduled(h) {
			t.Fatal("Morph did not resume animation after Adopt provider unmounted")
		}
		showPolicy.Set(true)
		h.Frame()
		if morphScheduled(h) || !bytes.Equal(h.Image().Pix, inactiveRef.Pix) {
			t.Fatal("Morph disconnected after Adopt provider unmount and remount")
		}
	})
}

func TestMorphUnmountDuringTransition(t *testing.T) {
	mounted := ui.NewSignal(true)
	active := ui.NewSignal(false)
	policy := ui.NewSignal(motion.Policy{})
	h := testkit.New(t, func() {
		motion.Adopt(policy)
		ui.Show(mounted, func() {
			icons.Morph(icons.MorphPlay, active, icons.MorphOptions{Size: 32})
		})
	}, testkit.WithSize(40, 40))
	for range 2 {
		start := bytes.Clone(h.Image().Pix)
		active.Set(!active.Peek())
		h.Frame()
		if got, ok := h.NextTimer(); !ok || got != time.Second/60 || h.Timers() != 1 {
			t.Fatalf("interactive timer: count=%d delay=%v", h.Timers(), got)
		}
		h.Advance(70 * time.Millisecond)
		if bytes.Equal(start, h.Image().Pix) || h.Timers() != 1 {
			t.Fatal("expected a moving icon")
		}
		policy.Set(motion.Policy{MaxFPS: 5})
		h.Frame()
		if got, ok := h.NextTimer(); !ok || got != time.Second/5 || h.Timers() != 1 {
			t.Fatalf("changed rate: count=%d delay=%v", h.Timers(), got)
		}
		mounted.Set(false)
		h.Frame()
		if morphScheduled(h) {
			t.Fatalf("unmounted icon left work: timers=%d requested=%t", h.Timers(), h.FrameRequested())
		}
		policy.Set(motion.Policy{})
		mounted.Set(true)
		h.Frame()
		if morphScheduled(h) {
			t.Fatal("remounted icon replayed the old transition")
		}
	}
}
