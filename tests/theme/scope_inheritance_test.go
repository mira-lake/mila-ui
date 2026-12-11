package theme_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestScopedAppearanceColumnsPixelVerified(t *testing.T) {
	root := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, Radius: theme.RadiusSharp})
	oled := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true})

	h := testkit.New(t, func() {
		theme.AdoptAppearance(root)
		ui.Row().Style(s.Size(s.Fill), s.Align(s.Start)).Children(func() {
			for _, a := range []*theme.Appearance{root, dark, oled} {
				theme.WithAppearance(a, func() {
					colTok := theme.TokensOf()
					ui.Box().Style(
						s.Size(80, 50),
						s.Background(func() s.Color { return colTok.Get().Surface.Canvas }),
					)
				})
				// Scope must restore cleanly after WithAppearance returns.
				afterTok := theme.TokensOf()
				if got := ui.Untrack(afterTok.Get); got.Mode != root.Options.Mode {
					t.Fatalf("column scope leaked mode %v", got.Mode)
				}
			}
		})
	}, testkit.WithSize(400, 150), testkit.WithoutTheme())
	h.Frame()

	img := h.Image()
	for i, app := range []*theme.Appearance{root, dark, oled} {
		want := rgbaOf(app.Tokens().Surface.Canvas)
		if got := img.RGBAAt(i*80+40, 25); got != want {
			t.Errorf("column %d (%s) pixel = %v, want %v", i, app.Options.Mode, got, want)
		}
	}
}

func TestScopedOLEDSubtreeInsideLightWindow(t *testing.T) {
	oledMode := ui.NewSignal(theme.AppearanceBlack)
	h := testkit.New(t, func() {
		ui.Row().Style(
			s.Size(s.Fill),
			s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas })),
		).Children(func() {
			// Left half inherits the Light window appearance.
			ui.Box().Style(
				s.Size(100, 100),
				s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas })),
			)
			// Right half overrides to OLED Pure Black via WithTokens.
			oledMemo := ui.NewMemo(func() *theme.Tokens {
				return theme.Resolve(oledMode.Get(), false)
			})
			theme.WithTokens(oledMemo, func() {
				ui.Box().Style(
					s.Size(100, 100),
					s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas })),
				)
			})
		})
	}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceLight))

	img := h.Image()
	lightWant := rgbaOf(theme.Resolve(theme.AppearanceLight, false).Surface.Canvas)
	oledWant := rgbaOf(s.Hex("#000000"))
	if got := img.RGBAAt(50, 50); got != lightWant {
		t.Fatalf("left Light pixel = %v, want %v", got, lightWant)
	}
	if got := img.RGBAAt(150, 50); got != oledWant {
		t.Fatalf("right OLED pixel = %v, want %v", got, oledWant)
	}

	// Dynamically switching the scoped subtree from OLED to Dark leaves Light window untouched.
	oledMode.Set(theme.AppearanceDark)
	h.Frame()
	img = h.Image()
	darkWant := rgbaOf(theme.Resolve(theme.AppearanceDark, false).Surface.Canvas)
	if got := img.RGBAAt(50, 50); got != lightWant {
		t.Fatalf("left Light pixel changed to %v after scoped switch", got)
	}
	if got := img.RGBAAt(150, 50); got != darkWant {
		t.Fatalf("right scoped pixel after Dark switch = %v, want %v", got, darkWant)
	}
}

func TestWithAppearancePanicRecoveryRestoresParentScope(t *testing.T) {
	root := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	for _, tc := range []struct {
		name string
		app  *theme.Appearance
	}{{"nil", nil}, {"empty", &theme.Appearance{}}, {"themed", dark}} {
		t.Run(tc.name, func(t *testing.T) {
			failure := new(int)
			var recovered any
			var siblingMode theme.AppearanceMode
			h := testkit.New(t, func() {
				theme.AdoptAppearance(root)
				func() {
					defer func() { recovered = recover() }()
					theme.WithAppearance(tc.app, func() {
						panic(failure)
					})
				}()
				sibTok := theme.TokensOf()
				ui.Box().Style(s.Size(16)).Draw(func(_ *ui.Painter, _ ui.Rect) {
					siblingMode = sibTok.Peek().Mode
				})
			}, testkit.WithSize(160, 120), testkit.WithoutTheme())
			h.Frame()
			if recovered != failure {
				t.Fatalf("recovered = %v, want sentinel pointer", recovered)
			}
			if siblingMode != theme.AppearanceLight {
				t.Fatalf("sibling mode after panic unwind = %v, want Light", siblingMode)
			}
		})
	}
}

func TestScopedDeferredShowForAndListInheritance(t *testing.T) {
	showBranch := ui.NewSignal(false)
	itemCount := ui.NewSignal(1)
	listItems := make([]int, 120)
	for i := range listItems {
		listItems[i] = i
	}

	var showMode, forMode, listMode theme.AppearanceMode
	var listPreset theme.PresetID
	var listEl *ui.ListElement[int, int]

	sub := theme.NewAppearance(theme.AppearanceOptions{
		Mode:       theme.AppearanceDark,
		DarkPreset: theme.PresetQuietNoir,
	})

	h := testkit.New(t, func() {
		theme.WithAppearance(sub, func() {
			ui.Show(showBranch, func() {
				tok := theme.TokensOf()
				ui.Box().Style(s.Size(20, 10)).Draw(func(_ *ui.Painter, _ ui.Rect) {
					showMode = tok.Peek().Mode
				})
			})
			ui.For(func() []string {
				if itemCount.Get() > 1 {
					return []string{"first", "late"}
				}
				return []string{"first"}
			}, func(v string) string { return v }, func(v string) {
				tok := theme.TokensOf()
				ui.Box().Style(s.Size(20, 10)).Draw(func(_ *ui.Painter, _ ui.Rect) {
					if v == "late" {
						forMode = tok.Peek().Mode
					}
				})
			})
			listEl = ui.List(listItems, func(i int) int { return i }, func(i int, _ ui.ListRow) {
				tok := theme.TokensOf()
				ui.Box().Style(s.Height(20), s.Width(120)).Draw(func(_ *ui.Painter, _ ui.Rect) {
					if i >= 60 {
						cur := tok.Peek()
						listMode = cur.Mode
						listPreset = cur.Preset
					}
				})
			})
			listEl.Style(s.Width(200), s.Height(100))
		})
	}, testkit.WithSize(320, 240), testkit.WithMode(theme.AppearanceLight))

	// Trigger deferred mounts on later frames (after synchronous WithAppearance stack returned).
	showBranch.Set(true)
	itemCount.Set(2)
	listEl.ScrollTo(80, s.Start)
	h.SettleFrames(2)

	if showMode != theme.AppearanceDark {
		t.Fatalf("deferred ui.Show inherited mode = %v, want Dark", showMode)
	}
	if forMode != theme.AppearanceDark {
		t.Fatalf("deferred ui.For item inherited mode = %v, want Dark", forMode)
	}
	if listMode != theme.AppearanceDark || listPreset != theme.PresetQuietNoir {
		t.Fatalf("deferred ui.List row inherited (%v, %q), want (Dark, %q)", listMode, listPreset, theme.PresetQuietNoir)
	}
}

func TestScopedOverlayInheritance(t *testing.T) {
	sub := theme.NewAppearance(theme.AppearanceOptions{
		Mode:       theme.AppearanceDark,
		DarkPreset: theme.PresetGraphiteEmber,
		Radius:     theme.RadiusSoft,
		Tint:       theme.TintPercent(0),
	})

	for _, kind := range []string{"dialog", "popover", "menu"} {
		t.Run(kind, func(t *testing.T) {
			open := ui.NewSignal(false)
			var gotMode theme.AppearanceMode
			var gotPreset theme.PresetID
			var gotRadius theme.RadiusStyle
			var gotTint float32
			seen := false

			h := testkit.New(t, func() {
				theme.WithAppearance(sub, func() {
					inspect := func() {
						tok := theme.TokensOf()
						ui.Box().Style(s.Size(40, 20)).Draw(func(_ *ui.Painter, _ ui.Rect) {
							cur := tok.Peek()
							seen = true
							gotMode = cur.Mode
							gotPreset = cur.Preset
							gotRadius = cur.Radius.Style
							gotTint = cur.DefaultTint.Amount(-1)
						})
					}
					switch kind {
					case "dialog":
						ui.DialogBase(open, func(backdrop, panel ui.Element) {
							panel.Children(inspect)
						})
					case "popover":
						anchor := ui.Button("Anchor")
						ui.PopoverBase(anchor, open, func(panel ui.Element) {
							panel.Children(inspect)
						})
					case "menu":
						m := ui.MenuBase(open)
						m.Trigger.Label("MenuTrigger")
						m.Popup(func(panel ui.Element) {
							panel.Children(inspect)
						})
					}
				})
			}, testkit.WithSize(400, 300), testkit.WithMode(theme.AppearanceLight))

			// Open on a subsequent frame to verify deferred portal scope recovery.
			open.Set(true)
			h.SettleFrames(2)

			if !seen {
				t.Fatalf("%s overlay did not render", kind)
			}
			if gotMode != theme.AppearanceDark || gotPreset != theme.PresetGraphiteEmber || gotRadius != theme.RadiusSoft || gotTint != 0 {
				t.Fatalf("%s overlay lost scoped tokens: mode=%v preset=%q radius=%v tint=%g",
					kind, gotMode, gotPreset, gotRadius, gotTint)
			}
		})
	}
}

func TestManyNestedScopedAppearancesRestoreCleanly(t *testing.T) {
	const count = 16
	apps := make([]*theme.Appearance, count)
	for i := range apps {
		apps[i] = theme.NewAppearance(theme.AppearanceOptions{
			Radius:       theme.RadiusStyle(i % 3),
			Tint:         theme.TintPercent(float32(i * 5)),
			HighContrast: i%2 == 0,
		})
	}
	seen := make([]float32, count)
	h := testkit.New(t, func() {
		var nest func(int)
		nest = func(i int) {
			if i == count {
				return
			}
			theme.WithAppearance(apps[i], func() {
				tok := theme.TokensOf()
				nest(i + 1)
				ui.Box().Style(s.Size(4)).Label(fmt.Sprintf("n-%d", i)).Draw(func(_ *ui.Painter, _ ui.Rect) {
					seen[i] = tok.Peek().DefaultTint.Percent(0)
				})
			})
		}
		nest(0)
	}, testkit.WithSize(200, 200), testkit.WithMode(theme.AppearanceLight))
	h.Frame()

	for i := range count {
		want := apps[i].Tokens().DefaultTint.Percent(0)
		if seen[i] != want {
			t.Fatalf("nested scope %d tint = %g, want %g", i, seen[i], want)
		}
	}
}

func TestRawThemedSubtreeMountAndDeferredShowConsistency(t *testing.T) {
	for _, adopted := range []bool{false, true} {
		name := "unadopted"
		if adopted {
			name = "adopted"
		}
		t.Run(name, func(t *testing.T) {
			showLate := ui.NewSignal(false)
			var liveMode, lateMode theme.AppearanceMode
			var liveHC, lateHC bool
			darkNative := theme.Theme(true)

			opts := []testkit.Option{testkit.WithSize(160, 80)}
			if adopted {
				opts = append(opts, testkit.WithMode(theme.AppearanceLight))
			} else {
				opts = append(opts, testkit.WithoutTheme())
			}

			h := testkit.New(t, func() {
				ui.Themed(darkNative).Children(func() {
					ui.Box().Style(
						s.Size(20),
						s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
							liveMode = tok.Mode
							liveHC = tok.HighContrast
							return tok.Surface.Canvas
						})),
					)
					ui.Show(showLate, func() {
						ui.Box().Style(
							s.Size(20),
							s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
								lateMode = tok.Mode
								lateHC = tok.HighContrast
								return tok.Surface.Canvas
							})),
						)
					})
				})
			}, opts...)

			if liveMode != theme.AppearanceDark || liveHC {
				t.Fatalf("initial raw Themed live = (%v, hc=%t), want (Dark, hc=false)", liveMode, liveHC)
			}

			// Toggling platform HighContrast must keep the raw Themed dark subtree dark
			// for both already-mounted components and subsequently mounted Show children.
			h.SetPreferences(ui.Preferences{HighContrast: true})
			showLate.Set(true)
			h.Frame()

			if liveMode != theme.AppearanceDark || !liveHC {
				t.Fatalf("after HC toggle: live = (%v, hc=%t), want (Dark, hc=true)", liveMode, liveHC)
			}
			if lateMode != theme.AppearanceDark || !lateHC {
				t.Fatalf("after HC toggle: late Show = (%v, hc=%t), want (Dark, hc=true)", lateMode, lateHC)
			}
		})
	}
}

func TestNestedSameReaderWithTokensAndManyStyleSubscribers(t *testing.T) {
	const subscriberCount = 1000
	modeSig := ui.NewSignal(theme.AppearanceLight)
	var sharedReader ui.Reader[*theme.Tokens]
	var nestedMode theme.AppearanceMode
	var lastSubMode theme.AppearanceMode

	h := testkit.New(t, func() {
		sharedReader = theme.Adopt(modeSig)
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			// 8-deep nested WithTokens passing the exact same root reader must reuse
			// the enclosing native boundary without creating redundant ui.Themed nodes.
			var wrap func(int)
			wrap = func(depth int) {
				if depth == 0 {
					ui.Box().Style(
						s.Size(20),
						theme.Style(func(tok *theme.Tokens) s.Attr {
							nestedMode = tok.Mode
							return s.Background(tok.Surface.Canvas)
						}),
					)
					return
				}
				theme.WithTokens(sharedReader, func() {
					wrap(depth - 1)
				})
			}
			wrap(8)

			// 1,000 flat Style subscribers sharing the same adopted root reader.
			for i := range subscriberCount {
				idx := i
				ui.Box().Style(
					s.Size(2),
					theme.Style(func(tok *theme.Tokens) s.Attr {
						if idx == subscriberCount-1 {
							lastSubMode = tok.Mode
						}
						return tok.Recipes.Panel
					}),
				)
			}
		})
	}, testkit.WithSize(200, 200), testkit.WithoutTheme())

	// Also verify nested same-reader reuse inside a distinct scoped WithTokens subtree.
	subMode := ui.NewSignal(theme.AppearanceBlack)
	var innerSubMode theme.AppearanceMode
	hSub := testkit.New(t, func() {
		subMemo := ui.NewMemo(func() *theme.Tokens {
			return theme.Resolve(subMode.Get(), false)
		})
		theme.WithTokens(subMemo, func() {
			theme.WithTokens(subMemo, func() {
				theme.WithTokens(subMemo, func() {
					ui.Box().Style(
						s.Size(40),
						theme.Style(func(tok *theme.Tokens) s.Attr {
							innerSubMode = tok.Mode
							return s.Background(tok.Surface.Canvas)
						}),
					)
				})
			})
		})
	}, testkit.WithSize(80, 80), testkit.WithMode(theme.AppearanceLight))

	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack, theme.AppearanceLight} {
		modeSig.Set(mode)
		h.Frame()
		if nestedMode != mode || lastSubMode != mode {
			t.Fatalf("after switching to %s: nested=%v lastSubscriber=%v", mode, nestedMode, lastSubMode)
		}
	}

	if innerSubMode != theme.AppearanceBlack {
		t.Fatalf("nested same-reader scoped mode = %v, want Black", innerSubMode)
	}
	subMode.Set(theme.AppearanceDark)
	hSub.Frame()
	if innerSubMode != theme.AppearanceDark {
		t.Fatalf("nested same-reader scoped mode after update = %v, want Dark", innerSubMode)
	}
}

func TestWithAppearanceNilInheritsParentDarkAndOLED(t *testing.T) {
	lightOverride := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	for _, parentMode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(parentMode), func(t *testing.T) {
			appSig := ui.NewSignal[*theme.Appearance](nil)
			var staticNilMode, emptyStructMode, sigMode, sigNativeMode theme.AppearanceMode

			h := testkit.New(t, func() {
				ui.Row().Style(s.Size(s.Fill), s.Align(s.Start)).Children(func() {
					theme.WithAppearance((*theme.Appearance)(nil), func() {
						ui.Box().Style(
							s.Size(40, 40),
							s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
								staticNilMode = tok.Mode
								return tok.Surface.Canvas
							})),
						)
					})
					theme.WithAppearance(&theme.Appearance{}, func() {
						ui.Box().Style(
							s.Size(40, 40),
							s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
								emptyStructMode = tok.Mode
								return tok.Surface.Canvas
							})),
						)
					})
					theme.WithAppearance(appSig, func() {
						ui.Box().Style(
							s.Size(40, 40),
							s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
								sigMode = tok.Mode
								return tok.Surface.Canvas
							})),
						).Draw(func(p *ui.Painter, _ ui.Rect) {
							sigNativeMode = theme.ModeOf(p.Theme())
						})
					})
				})
			}, testkit.WithSize(160, 60), testkit.WithMode(parentMode))

			parentCanvas := rgbaOf(theme.Resolve(parentMode, false).Surface.Canvas)
			if staticNilMode != parentMode || emptyStructMode != parentMode {
				t.Fatalf("static nil/empty WithAppearance = (%v, %v), want parent %v", staticNilMode, emptyStructMode, parentMode)
			}
			if sigMode != parentMode || sigNativeMode != parentMode {
				t.Fatalf("initial nil signal WithAppearance = (semantic=%v, native=%v), want parent %v", sigMode, sigNativeMode, parentMode)
			}
			img := h.Image()
			for i, x := range []int{20, 60, 100} {
				if got := img.RGBAAt(x, 20); got != parentCanvas {
					t.Fatalf("box %d pixel = %v, want parent %v (%v)", i, got, parentMode, parentCanvas)
				}
			}

			// Transition nil -> Light override: only signal subtree switches to Light.
			appSig.Set(lightOverride)
			h.Frame()
			if sigMode != theme.AppearanceLight || sigNativeMode != theme.AppearanceLight {
				t.Fatalf("after nil->Light: semantic=%v native=%v, want Light", sigMode, sigNativeMode)
			}
			lightCanvas := rgbaOf(lightOverride.TokensPtr().Surface.Canvas)
			if got := h.Image().RGBAAt(100, 20); got != lightCanvas {
				t.Fatalf("after nil->Light: pixel = %v, want %v", got, lightCanvas)
			}

			// Transition Light -> nil: returns cleanly to parent Dark/OLED.
			appSig.Set(nil)
			h.Frame()
			if sigMode != parentMode || sigNativeMode != parentMode {
				t.Fatalf("after Light->nil: semantic=%v native=%v, want parent %v", sigMode, sigNativeMode, parentMode)
			}
			if got := h.Image().RGBAAt(100, 20); got != parentCanvas {
				t.Fatalf("after Light->nil: pixel = %v, want %v", got, parentCanvas)
			}

			// While appSig is nil, switching the parent mode propagates into the subtree.
			other := theme.AppearanceBlack
			if parentMode == theme.AppearanceBlack {
				other = theme.AppearanceDark
			}
			h.SetMode(other)
			if sigMode != other || sigNativeMode != other || staticNilMode != other {
				t.Fatalf("after parent switch to %v: staticNil=%v sig=%v sigNative=%v", other, staticNilMode, sigMode, sigNativeMode)
			}
		})
	}
}
