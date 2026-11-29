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

	// Invalid variant must render nothing and schedule zero frames.
	active := false
	tt := ui.NewTester(func(c *ui.Context) {
		icons.Morph(c.Key("invalid"), invalid, active, icons.MorphOptions{Size: 24})
	}, 32, 32)
	if tt.FramePending() {
		t.Fatal("invalid variant scheduled frame on mount")
	}
	active = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("invalid variant scheduled frame on toggle")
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
	t.Run("hidden_route", func(t *testing.T) {
		active := false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Hidden(true).Children(func() {
				icons.Morph(c.Key("m"), icons.MorphGrid, active, icons.MorphOptions{Size: 24})
			})
		}, 64, 64)
		active = true
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("hidden ancestor route scheduled animation frames")
		}
	})

	t.Run("offscreen_clip", func(t *testing.T) {
		active := false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Size(64, 64).Clip().Children(func() {
				ui.Box(c).Size(64, 240)
				icons.Morph(c.Key("m"), icons.MorphPlay, active, icons.MorphOptions{Size: 24})
			})
		}, 64, 64)
		active = true
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("offscreen clipped Morph scheduled animation frames")
		}
	})

	t.Run("inactive_and_hidden_window", func(t *testing.T) {
		active := false
		tt := ui.NewTester(func(c *ui.Context) {
			icons.Morph(c.Key("m"), icons.MorphSidebar, active, icons.MorphOptions{Size: 24})
		}, 48, 48)
		tt.SetWindowActive(false)
		active = true
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("inactive window scheduled animation frames")
		}
		tt.SetWindowActive(true)
		tt.SetWindowHidden(true)
		active = false
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("hidden window scheduled animation frames")
		}
	})

	t.Run("disabled_ancestor_early_and_late", func(t *testing.T) {
		active := false
		lateDisabled := false
		tt := ui.NewTester(func(c *ui.Context) {
			// Apply Disabled(true) AFTER Children so build-pass box.IsDisabled() is still false.
			wrap := ui.Box(c).Size(32, 32).Children(func() {
				icons.Morph(c.Key("m"), icons.MorphCheck, active, icons.MorphOptions{Size: 24})
			})
			if lateDisabled {
				wrap.Disabled(true)
			}
		}, 32, 32)

		// Toggle while late-disabled: must settle immediately with 0 pending frames.
		lateDisabled = true
		active = true
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("late-disabled ancestor scheduled animation frames")
		}

		// Mid-flight late-disable must immediately halt animation.
		lateDisabled = false
		active = false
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
	})
}

func TestMorphThemesDPIAndHostButtonComposition(t *testing.T) {
	modes := []theme.AppearanceMode{
		theme.AppearanceLight,
		theme.AppearanceDark,
		theme.AppearanceBlack,
	}
	for _, mode := range modes {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			for _, scale := range []float32{1, 2} {
				active := true
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(app.Theme)
					tok := theme.TokensForAppearance(app)
					ui.Row(c).Background(tok.Surface.Canvas).Padding(8).Gap(8).Children(func() {
						for _, v := range icons.MorphVariants() {
							icons.Morph(c.Key(v.String()), v, active, icons.MorphOptions{Size: 20})
						}
						// MorphCheck with light foreground on Primary surface must still draw a contrasting checkmark.
						icons.Morph(c.Key("check-on-primary"), icons.MorphCheck, true, icons.MorphOptions{
							Size:  20,
							Color: tok.Action.OnPrimary,
						})
					})
				}, 300, 48)
				tt.SetScale(scale)
				if tt.FramePending() {
					t.Fatalf("%s scale=%g kept frames pending at rest", mode, scale)
				}
				// Verify MorphCheck active differs from plain filled square (checkmark cutout is visible).
				checkOn := renderThemeIcon(t, app, 24, func(c *ui.Context) {
					icons.Morph(c.Key("chk"), icons.MorphCheck, true, icons.MorphOptions{Size: 24})
				})
				checkOff := renderThemeIcon(t, app, 24, func(c *ui.Context) {
					icons.Morph(c.Key("chk"), icons.MorphCheck, false, icons.MorphOptions{Size: 24})
				})
				if changed, _, _ := pixelDiffStats(checkOff, checkOn); changed < 20 {
					t.Errorf("%s MorphCheck active vs inactive diff too small: %d px", mode, changed)
				}
			}
		})
	}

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

func renderThemeIcon(t *testing.T, app *theme.Appearance, size int, build func(*ui.Context)) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		ui.Box(c).Size(float32(size), float32(size)).Background(app.Theme.Background).Children(func() {
			build(c)
		})
	}, size, size)
	return cloneRGBA(tt.Image())
}

func cloneRGBA(src *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	copy(dst.Pix, src.Pix)
	return dst
}
