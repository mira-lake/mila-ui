package icons_test

import (
	"bytes"
	"image"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
	// any prior local state on the same key (valid -> invalid -> valid).
	variant := icons.MorphMenu
	active := true
	tt := ui.NewTester(func(c *ui.Context) {
		icons.Morph(c.Key("slot"), variant, active, icons.MorphOptions{Size: 24})
	}, 32, 32)
	if tt.FramePending() {
		t.Fatal("initial valid mount scheduled idle frame")
	}
	variant = invalid
	active = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("invalid variant scheduled frame")
	}
	// Returning to the original variant with active=false must mount freshly settled
	// rather than animating from the stale active=true state before invalidation.
	variant = icons.MorphMenu
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("returning from invalid to prior variant reused stale local state and animated")
	}
}

func TestMorphAllRecipesStatesMidpointsAndGuards(t *testing.T) {
	ink := ui.RGB(235, 240, 248)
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

			// Invalid rects and zero alpha must be clean no-ops.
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
				icons.PaintMorph(p, r, variant, 0.5, ui.Color{})
			})
			if !bytes.Equal(blank.Pix, transparent.Pix) {
				t.Errorf("%s PaintMorph drew with transparent color", variant)
			}
		})
	}
}

func TestMorphMidFlightReversalSeamlessAndZeroIdleFrames(t *testing.T) {
	ink := ui.RGB(235, 240, 248)
	bg := ui.RGB(18, 20, 24)
	ease := ui.CubicBezier(0.645, 0.045, 0.355, 1)
	midP := ease(0.5)
	revDur := time.Duration(math.Round(float64(300*time.Millisecond) * float64(midP)))
	// 50ms aligns cleanly with 3 x 60Hz tester frames; compute exact expected return progress.
	returnStep := 50 * time.Millisecond
	returnP := midP + (0-midP)*ease(float32(returnStep)/float32(revDur))

	for _, variant := range icons.MorphVariants() {
		t.Run(variant.String(), func(t *testing.T) {
			active := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Size(24, 24).Background(bg).Children(func() {
					icons.Morph(c.Key("icon"), variant, active, icons.MorphOptions{
						Size:  24,
						Color: ink,
					})
				})
			}, 24, 24)

			// 1. Initial mount settles with zero idle frames and matches progress=0.
			if tt.FramePending() {
				t.Fatalf("%s scheduled idle frame on initial mount", variant)
			}
			inactiveRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
				icons.PaintMorph(p, r, variant, 0, ink)
			})
			midRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
				icons.PaintMorph(p, r, variant, midP, ink)
			})
			returnRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
				icons.PaintMorph(p, r, variant, returnP, ink)
			})
			if !bytes.Equal(tt.Image().Pix, inactiveRef.Pix) {
				t.Fatalf("%s initial frame did not match PaintMorph(0)", variant)
			}

			// 2. Flip active=true and advance 150ms (exact midpoint of 300ms curve).
			active = true
			tt.Frame()
			if !tt.FramePending() {
				t.Fatalf("%s did not schedule animation frames after active=true", variant)
			}
			tt.Advance(150 * time.Millisecond)
			tt.Frame() // Sample at exact t=150ms before reversing.
			if !tt.FramePending() {
				t.Fatalf("%s stopped animating prematurely at 150ms", variant)
			}
			beforeReversal := cloneRGBA(tt.Image())
			if !bytes.Equal(beforeReversal.Pix, midRef.Pix) {
				t.Fatalf("%s at 150ms did not match PaintMorph(%v)", variant, midP)
			}

			// 3. Reverse mid-flight at 150ms: the reversal frame must stay continuous (no jump/flash).
			active = false
			tt.Frame()
			if !tt.FramePending() {
				t.Fatalf("%s did not keep animating during mid-flight reversal", variant)
			}
			atReversal := cloneRGBA(tt.Image())
			if !bytes.Equal(beforeReversal.Pix, atReversal.Pix) {
				t.Fatalf("%s jumped on mid-flight reversal frame", variant)
			}

			// 4. Advance 50ms into the proportional return and verify exact reversed progress.
			tt.Advance(returnStep)
			tt.Frame()
			if !bytes.Equal(tt.Image().Pix, returnRef.Pix) {
				t.Fatalf("%s 50ms into return did not match PaintMorph(%v)", variant, returnP)
			}

			// 5. Finish return and verify exact rest pose + zero idle frames.
			tt.Advance(200 * time.Millisecond)
			if !bytes.Equal(tt.Image().Pix, inactiveRef.Pix) {
				t.Fatalf("%s did not settle back to inactive pose", variant)
			}
			if tt.FramePending() {
				t.Fatalf("%s kept scheduling frames after settling", variant)
			}
		})
	}
}

func TestMorphSubMillisecondDurationBound(t *testing.T) {
	ink := ui.RGB(235, 240, 248)
	bg := ui.RGB(18, 20, 24)
	active := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(24, 24).Background(bg).Children(func() {
			icons.Morph(c.Key("fast"), icons.MorphSidebar, active, icons.MorphOptions{
				Size:     24,
				Color:    ink,
				Duration: 500 * time.Microsecond,
			})
		})
	}, 24, 24)
	activeRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
		icons.PaintMorph(p, r, icons.MorphSidebar, 1, ink)
	})
	active = true
	tt.Frame()
	// Advance past 500us; short custom duration must settle cleanly without
	// being stretched to 1ms.
	tt.Advance(20 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("sub-millisecond custom duration did not settle")
	}
	if !bytes.Equal(tt.Image().Pix, activeRef.Pix) {
		t.Fatal("sub-millisecond custom duration did not settle on active pose")
	}
}

func TestMorphReduceMotionAndInstant(t *testing.T) {
	ink := ui.RGB(235, 240, 248)
	bg := ui.RGB(18, 20, 24)
	activeRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
		icons.PaintMorph(p, r, icons.MorphMenu, 1, ink)
	})

	t.Run("option_reduce_motion", func(t *testing.T) {
		active := false
		reduce := true
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Size(24, 24).Background(bg).Children(func() {
				icons.Morph(c.Key("menu"), icons.MorphMenu, active, icons.MorphOptions{
					Size:         24,
					Color:        ink,
					ReduceMotion: reduce,
				})
			})
		}, 24, 24)
		active = true
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("option ReduceMotion scheduled frames")
		}
		if !bytes.Equal(tt.Image().Pix, activeRef.Pix) {
			t.Fatal("option ReduceMotion did not snap immediately to active pose")
		}
	})

	t.Run("system_reduce_motion_mid_flight", func(t *testing.T) {
		active := false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Size(24, 24).Background(bg).Children(func() {
				icons.Morph(c.Key("menu"), icons.MorphMenu, active, icons.MorphOptions{
					Size:  24,
					Color: ink,
				})
			})
		}, 24, 24)
		active = true
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		if !tt.FramePending() {
			t.Fatal("expected in-flight animation before ReduceMotion enabled")
		}
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		if tt.FramePending() {
			t.Fatal("enabling system ReduceMotion mid-flight did not stop frames")
		}
		if !bytes.Equal(tt.Image().Pix, activeRef.Pix) {
			t.Fatal("enabling system ReduceMotion mid-flight did not settle to target")
		}
	})

	t.Run("context_instant", func(t *testing.T) {
		active := false
		instantFrame := false
		tt := ui.NewTester(func(c *ui.Context) {
			if instantFrame {
				c.DisableAnimations()
			}
			ui.Box(c).Size(24, 24).Background(bg).Children(func() {
				icons.Morph(c.Key("menu"), icons.MorphMenu, active, icons.MorphOptions{
					Size:  24,
					Color: ink,
				})
			})
		}, 24, 24)
		active = true
		instantFrame = true
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("c.Instant() scheduled animation frames")
		}
		if !bytes.Equal(tt.Image().Pix, activeRef.Pix) {
			t.Fatal("c.Instant() did not snap immediately to active pose")
		}
	})
}

func TestMorphDormancyHiddenOffscreenInactiveAndDisabled(t *testing.T) {
	ink := ui.RGB(235, 240, 248)
	bg := ui.RGB(18, 20, 24)

	t.Run("hidden_route_immediate_settle_on_return", func(t *testing.T) {
		hidden := false
		active := false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Size(24, 24).Background(bg).Children(func() {
				ui.Box(c).Size(24, 24).Hidden(hidden).Children(func() {
					icons.Morph(c.Key("m"), icons.MorphGrid, active, icons.MorphOptions{Size: 24, Color: ink})
				})
			})
		}, 24, 24)
		activeRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
			icons.PaintMorph(p, r, icons.MorphGrid, 1, ink)
		})

		// Hide route, flip active, then immediately reveal at the exact same timestamp:
		// must already be settled at target with zero pending frames.
		hidden = true
		tt.Frame()
		active = true
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("hidden ancestor route scheduled animation frames")
		}
		hidden = false
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("returning from hidden route resumed animation instead of settling immediately")
		}
		if !bytes.Equal(tt.Image().Pix, activeRef.Pix) {
			t.Fatal("returning from hidden route did not show settled target pose")
		}

		// Also verify hiding mid-flight settles immediately when revealed back.
		active = false
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		if !tt.FramePending() {
			t.Fatal("expected active animation before hiding")
		}
		hidden = true
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("hiding mid-flight did not halt frames")
		}
		hidden = false
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("revealing after mid-flight hide resumed stale animation")
		}
		inactiveRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
			icons.PaintMorph(p, r, icons.MorphGrid, 0, ink)
		})
		if !bytes.Equal(tt.Image().Pix, inactiveRef.Pix) {
			t.Fatal("revealing after mid-flight hide did not settle at target pose")
		}
	})

	t.Run("offscreen_clip_immediate_settle_on_return", func(t *testing.T) {
		spacer := float32(0)
		active := false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Size(24, 24).Clip().Background(bg).Children(func() {
				if spacer > 0 {
					ui.Box(c).Size(24, spacer).Shrink(0)
				}
				icons.Morph(c.Key("m"), icons.MorphPlay, active, icons.MorphOptions{Size: 24, Color: ink})
			})
		}, 24, 24)
		activeRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
			icons.PaintMorph(p, r, icons.MorphPlay, 1, ink)
		})

		// Push completely outside clip, flip active, then immediately bring back at same timestamp.
		spacer = 240
		tt.Frame()
		active = true
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("offscreen clipped Morph scheduled animation frames")
		}
		spacer = 0
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("returning from offscreen clip resumed animation instead of settling")
		}
		if !bytes.Equal(tt.Image().Pix, activeRef.Pix) {
			t.Fatal("returning from offscreen clip did not render settled target pose")
		}
	})

	t.Run("inactive_and_hidden_window", func(t *testing.T) {
		active := false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Size(24, 24).Background(bg).Children(func() {
				icons.Morph(c.Key("m"), icons.MorphSidebar, active, icons.MorphOptions{Size: 24, Color: ink})
			})
		}, 24, 24)
		activeRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
			icons.PaintMorph(p, r, icons.MorphSidebar, 1, ink)
		})
		inactiveRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
			icons.PaintMorph(p, r, icons.MorphSidebar, 0, ink)
		})

		tt.SetWindowActive(false)
		active = true
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("inactive window scheduled animation frames")
		}
		if !bytes.Equal(tt.Image().Pix, activeRef.Pix) {
			t.Fatal("inactive window did not settle to active pose")
		}

		tt.SetWindowActive(true)
		tt.SetWindowHidden(true)
		active = false
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("hidden window scheduled animation frames")
		}
		tt.SetWindowHidden(false)
		if tt.FramePending() {
			t.Fatal("unhiding window resumed stale animation")
		}
		if !bytes.Equal(tt.Image().Pix, inactiveRef.Pix) {
			t.Fatal("unhiding window did not show settled inactive pose")
		}
	})

	t.Run("disabled_ancestor_early_and_late", func(t *testing.T) {
		active := false
		earlyDisabled := false
		lateDisabled := false
		tt := ui.NewTester(func(c *ui.Context) {
			outer := ui.Box(c).Size(24, 24).Background(bg).Disabled(earlyDisabled).DimDisabled(false)
			outer.Children(func() {
				wrap := ui.Box(c).Size(24, 24).DimDisabled(false).Children(func() {
					icons.Morph(c.Key("m"), icons.MorphCheck, active, icons.MorphOptions{Size: 24, Color: ink})
				})
				if lateDisabled {
					wrap.Disabled(true)
				}
			})
		}, 24, 24)
		activeRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
			icons.PaintMorph(p, r, icons.MorphCheck, 1, ink)
		})
		inactiveRef := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
			icons.PaintMorph(p, r, icons.MorphCheck, 0, ink)
		})

		// Early Disabled(true) applied before Children.
		earlyDisabled = true
		active = true
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("early-disabled ancestor scheduled animation frames")
		}
		if !bytes.Equal(tt.Image().Pix, activeRef.Pix) {
			t.Fatal("early-disabled ancestor did not settle to active pose")
		}

		// Late Disabled(true) applied after Children.
		earlyDisabled = false
		lateDisabled = true
		active = false
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("late-disabled ancestor scheduled animation frames")
		}
		if !bytes.Equal(tt.Image().Pix, inactiveRef.Pix) {
			t.Fatal("late-disabled ancestor did not settle to inactive pose")
		}

		// Mid-flight late-disable must immediately halt animation and settle.
		lateDisabled = false
		active = true
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("expected active animation after re-enabling")
		}
		tt.Advance(100 * time.Millisecond)
		lateDisabled = true
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("late-disabling mid-flight did not halt animation frames")
		}
		if !bytes.Equal(tt.Image().Pix, activeRef.Pix) {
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
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(app.Theme)
					tok := theme.TokensForAppearance(app)
					ui.Row(c).Background(tok.Surface.Canvas).Padding(8).Gap(8).Children(func() {
						for _, v := range icons.MorphVariants() {
							icons.Morph(c.Key(v.String()), v, true, icons.MorphOptions{Size: 20})
						}
					})
				}, 260, 48)
				tt.SetScale(scale)
				if tt.FramePending() {
					t.Fatalf("%s scale=%g kept frames pending at rest", mode, scale)
				}

				// At the exact same DPR scale, verify active MorphCheck renders a visible
				// checkmark cutout that differs from a plain solid filled box of the same ink.
				for _, tc := range []struct {
					label string
					color ui.Color
				}{
					{"inherited_text", ui.Color{}},
					{"on_primary", theme.TokensForAppearance(app).Action.OnPrimary},
				} {
					ink := tc.color
					if ink == (ui.Color{}) {
						ink = app.Theme.Text
					}
					checkOn := renderThemeIconScaled(t, app.Theme, 24, scale, func(c *ui.Context) {
						icons.Morph(c.Key("chk"), icons.MorphCheck, true, icons.MorphOptions{Size: 24, Color: tc.color})
					})
					solidBox := renderThemeIconScaled(t, app.Theme, 24, scale, func(c *ui.Context) {
						ui.Box(c).Size(24, 24).Draw(func(p *ui.Painter, r ui.Rect) {
							p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: 16, H: 16}, ink, 4)
							p.Stroke(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: 16, H: 16}, ink, 4, 2)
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

	// Custom theme with transparent Background (e.g. vibrancy window), white Text,
	// and dark Surface must NOT pick transparent Background and drop the checkmark.
	t.Run("transparent_background_theme", func(t *testing.T) {
		customTheme := ui.DarkTheme()
		customTheme.Background = ui.Color{} // transparent black
		customTheme.Text = ui.RGB(255, 255, 255)
		customTheme.Surface = ui.RGB(24, 26, 30)

		checkOn := renderThemeIconScaled(t, customTheme, 24, 1, func(c *ui.Context) {
			icons.Morph(c.Key("chk"), icons.MorphCheck, true, icons.MorphOptions{Size: 24, Color: customTheme.Text})
		})
		solidBox := renderThemeIconScaled(t, customTheme, 24, 1, func(c *ui.Context) {
			ui.Box(c).Size(24, 24).Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: 16, H: 16}, customTheme.Text, 4)
				p.Stroke(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: 16, H: 16}, customTheme.Text, 4, 2)
			})
		})
		changed, maxDelta, _ := pixelDiffStats(solidBox, checkOn)
		if changed < 10 || maxDelta < 80 {
			t.Fatalf("transparent-background theme dropped MorphCheck checkmark (changed=%d maxDelta=%d)", changed, maxDelta)
		}
	})

	// Theme with all three candidate colors transparent (Background, Text, Surface
	// all zero alpha): PaintMorph(MorphCheck) must fall back to white/black by
	// fill luminance so the checkmark stays clearly visible for both dark and light ink.
	t.Run("all_transparent_theme_candidates_fallback", func(t *testing.T) {
		emptyTheme := &ui.Theme{}
		for _, tc := range []struct {
			name    string
			ink     ui.Color
			wantMax bool // true expects bright/white checkmark, false expects dark/black
		}{
			{"dark_ink_gets_white_mark", ui.RGB(20, 24, 30), true},
			{"light_ink_gets_black_mark", ui.RGB(235, 240, 248), false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				checkOn := renderThemeIconScaled(t, emptyTheme, 24, 1, func(c *ui.Context) {
					ui.Box(c).Size(24, 24).Draw(func(p *ui.Painter, r ui.Rect) {
						icons.PaintMorph(p, r, icons.MorphCheck, 1, tc.ink)
					})
				})
				solidBox := renderThemeIconScaled(t, emptyTheme, 24, 1, func(c *ui.Context) {
					ui.Box(c).Size(24, 24).Draw(func(p *ui.Painter, r ui.Rect) {
						p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: 16, H: 16}, tc.ink, 4)
						p.Stroke(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: 16, H: 16}, tc.ink, 4, 2)
					})
				})
				changed, maxDelta, _ := pixelDiffStats(solidBox, checkOn)
				if changed < 10 || maxDelta < 180 {
					t.Fatalf("%s: checkmark not clearly visible (changed=%d maxDelta=%d)", tc.name, changed, maxDelta)
				}
				// Inspect only the actual checkmark stroke pixels (pixels inside the solid
				// checkbox interior that diverge from solidBox) so dark outer background pixels
				// can never produce a false positive on the light-ink dark-mark check.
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
						p := checkOn.RGBAAt(x, y)
						s := solidBox.RGBAAt(x, y)
						dr := absDelta(p.R, s.R)
						dg := absDelta(p.G, s.G)
						db := absDelta(p.B, s.B)
						if max(dr, max(dg, db)) >= 100 {
							strokeCount++
							strokeMinR = min(strokeMinR, p.R)
							strokeMaxR = max(strokeMaxR, p.R)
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
	// Host button owns click & accessible name; icon stays decorative and passes clicks through.
	toggled := false
	variant := icons.MorphPlay
	tt := ui.NewTester(func(c *ui.Context) {
		ui.ButtonBase(c.Key("play-btn")).Size(36, 36).Center().Label("Toggle playback").OnClick(func() {
			toggled = !toggled
		}).Children(func() {
			icons.Morph(c.Key("play-icon"), variant, toggled, icons.MorphOptions{Size: 16})
		})
	}, 48, 48)
	if err := tt.Click("Toggle playback"); err != nil {
		t.Fatalf("click host button: %v", err)
	}
	if !toggled {
		t.Fatal("host button click did not toggle state")
	}
	if !tt.FramePending() {
		t.Fatal("expected morph animation after host button toggle")
	}
	// Switching variant mid-flight snaps cleanly to the new variant without leaking stale progress.
	tt.Advance(100 * time.Millisecond)
	variant = icons.MorphMenu
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("switching variant mid-flight did not settle cleanly")
	}
}

func TestMorphNonFiniteSizeAndStrokeFallback(t *testing.T) {
	nan := float32(math.NaN())
	pinf := float32(math.Inf(1))
	want := renderIconImage(t, 24, func(p *ui.Painter, r ui.Rect) {
		icons.PaintMorph(p, ui.Rect{X: 0, Y: 0, W: 16, H: 16}, icons.MorphSearch, 1, ui.RGB(235, 240, 248))
	})
	for _, bad := range []float32{nan, pinf, -5, 0} {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Size(24, 24).Background(ui.RGB(18, 20, 24)).Children(func() {
				icons.Morph(c.Key("s"), icons.MorphSearch, true, icons.MorphOptions{
					Size:        bad,
					StrokeWidth: bad,
					Color:       ui.RGB(235, 240, 248),
				})
			})
		}, 24, 24)
		if !bytes.Equal(want.Pix, tt.Image().Pix) {
			t.Fatalf("Morph with Size=%v StrokeWidth=%v did not fall back to 16 DIP / 2 stroke", bad, bad)
		}
	}
}

func renderThemeIconScaled(t *testing.T, th *ui.Theme, size int, scale float32, build func(*ui.Context)) *image.RGBA {
	t.Helper()
	bg := th.Background
	if bg.A == 0 {
		bg = ui.RGB(18, 20, 24)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(th)
		ui.Box(c).Size(float32(size), float32(size)).Background(bg).Children(func() {
			build(c)
		})
	}, size, size)
	tt.SetScale(scale)
	return cloneRGBA(tt.Image())
}

func cloneRGBA(src *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	copy(dst.Pix, src.Pix)
	return dst
}
