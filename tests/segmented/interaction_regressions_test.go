package segmented_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSegmentedKeyboardDuringPointerHoldBlocksStaleRelease(t *testing.T) {
	t.Run("plain-right-arrow-while-holding-b", func(t *testing.T) {
		selected := ui.NewSignal("a")
		var changes []string
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				segmented.Segmented(selected, []segmented.SegmentOption{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Beta"},
					{ID: "c", Label: "Gamma"},
				}, segmented.Options{
					Label:    prop.Str("KeyHold"),
					OnChange: func(id string) { changes = append(changes, id) },
				})
			})
		}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

		bPt := segCenter(tt.MustAccessByRole(ui.RoleRadio, "Beta").Bounds)
		tt.Press(bPt, 0)
		tt.Key(0, ui.KeyRight)
		if selected.Peek() != "c" {
			t.Fatalf("after Right key selected=%q, want c", selected.Peek())
		}
		tt.Release(bPt)
		if selected.Peek() != "c" {
			t.Fatalf("stale release overwrote keyboard selection: selected=%q changes=%v", selected.Peek(), changes)
		}
		if len(changes) != 1 || changes[0] != "c" {
			t.Fatalf("changes = %v, want [c]", changes)
		}
		if !tt.Focused("Gamma") {
			t.Fatal("focus did not stay on Gamma")
		}
	})

	t.Run("menu-right-arrow-while-holding-b", func(t *testing.T) {
		selected := ui.NewSignal("a")
		menuOpen := ui.NewSignal(false)
		var changes []string
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				segmented.Segmented(selected, []segmented.SegmentOption{
					{ID: "a", Label: "Alpha"},
					{
						ID:        "b",
						Label:     "Beta",
						MenuOpen:  menuOpen,
						MenuLabel: "Beta menu",
						RenderMenu: func(parts *ui.MenuParts) {
							parts.Popup(func(panel ui.Element) {
								panel.Style(testMenuPanelStyle(120))
								parts.Item().Style(testMenuItemStyle()).Label("Run").Children(func() { ui.Text("Run") })
							})
						},
					},
					{ID: "c", Label: "Gamma"},
				}, segmented.Options{
					Label:    prop.Str("MenuKeyHold"),
					OnChange: func(id string) { changes = append(changes, id) },
				})
			})
		}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

		bPt := segCenter(tt.MustAccessByRole(ui.RoleRadio, "Beta").Bounds)
		tt.Press(bPt, 0)
		tt.Key(0, ui.KeyRight)
		tt.Release(bPt)
		if selected.Peek() != "c" || menuOpen.Peek() {
			t.Fatalf("stale menu release overwrote selection: selected=%q open=%v changes=%v", selected.Peek(), menuOpen.Peek(), changes)
		}
		if len(changes) != 1 || changes[0] != "c" {
			t.Fatalf("changes = %v, want [c]", changes)
		}
	})

	t.Run("unselected-menu-space-while-holding-b", func(t *testing.T) {
		selected := ui.NewSignal("a")
		menuOpen := ui.NewSignal(false)
		var changes []string
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				segmented.Segmented(selected, []segmented.SegmentOption{
					{ID: "a", Label: "Alpha"},
					{
						ID:        "b",
						Label:     "Beta",
						MenuOpen:  menuOpen,
						MenuLabel: "Beta menu",
						RenderMenu: func(parts *ui.MenuParts) {
							parts.Popup(func(panel ui.Element) {
								panel.Style(testMenuPanelStyle(120))
								parts.Item().Style(testMenuItemStyle()).Label("Run").Children(func() { ui.Text("Run") })
							})
						},
					},
				}, segmented.Options{
					Label:    prop.Str("SpaceHold"),
					OnChange: func(id string) { changes = append(changes, id) },
				})
			})
		}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

		bPt := segCenter(tt.MustAccessByRole(ui.RoleRadio, "Beta").Bounds)
		tt.Press(bPt, 0)
		tt.Key(0, ui.KeySpace)
		if selected.Peek() != "b" || menuOpen.Peek() {
			t.Fatalf("Space during hold did not select cleanly: selected=%q open=%v", selected.Peek(), menuOpen.Peek())
		}
		tt.Release(bPt)
		if selected.Peek() != "b" || menuOpen.Peek() {
			t.Fatalf("stale release after Space opened menu: selected=%q open=%v", selected.Peek(), menuOpen.Peek())
		}

		// Subsequent normal click on already-selected Beta opens its menu cleanly.
		tt.MustClick("Beta")
		if !menuOpen.Peek() {
			t.Fatal("next normal click after suppressed release failed to open menu")
		}
	})

	t.Run("cross-segment-keepfocus-space-c-while-holding-b", func(t *testing.T) {
		selected := ui.NewSignal("a")
		var changes []string
		tt := testkit.New(t, func() {
			ui.Column().KeepFocus().Style(s.Padding(12)).Children(func() {
				segmented.Segmented(selected, []segmented.SegmentOption{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Beta"},
					{ID: "c", Label: "Gamma"},
				}, segmented.Options{
					Label:    prop.Str("KeepFocusCross"),
					OnChange: func(id string) { changes = append(changes, id) },
				})
			})
		}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

		tt.MustFocus("Gamma")
		bPt := segCenter(tt.MustAccessByRole(ui.RoleRadio, "Beta").Bounds)
		tt.Press(bPt, 0)
		tt.Key(0, ui.KeySpace)
		if selected.Peek() != "c" {
			t.Fatalf("Space on focused Gamma did not select c: selected=%q", selected.Peek())
		}
		tt.Release(bPt)
		if selected.Peek() != "c" {
			t.Fatalf("stale release on Beta overwrote cross-segment Space activation: selected=%q changes=%v", selected.Peek(), changes)
		}
		if len(changes) != 1 || changes[0] != "c" {
			t.Fatalf("changes = %v, want [c]", changes)
		}
	})

	t.Run("cross-segment-programmatic-focus-enter-c-while-holding-b", func(t *testing.T) {
		selected := ui.NewSignal("a")
		var changes []string
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				segmented.Segmented(selected, []segmented.SegmentOption{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Beta"},
					{ID: "c", Label: "Gamma"},
				}, segmented.Options{
					Label:    prop.Str("ProgFocusEnterCross"),
					OnChange: func(id string) { changes = append(changes, id) },
				})
			})
		}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

		bPt := segCenter(tt.MustAccessByRole(ui.RoleRadio, "Beta").Bounds)
		tt.Press(bPt, 0)
		tt.MustFocus("Gamma")
		tt.Key(0, ui.KeyEnter)
		if selected.Peek() != "c" {
			t.Fatalf("Enter on focused Gamma did not select c: selected=%q", selected.Peek())
		}
		tt.Release(bPt)
		if selected.Peek() != "c" {
			t.Fatalf("stale release on Beta overwrote cross-segment Enter activation: selected=%q changes=%v", selected.Peek(), changes)
		}
		if len(changes) != 1 || changes[0] != "c" {
			t.Fatalf("changes = %v, want [c]", changes)
		}

		// Pure programmatic focus shift without keyboard activation still permits clicking Beta.
		tt.Press(bPt, 0)
		tt.MustFocus("Alpha")
		tt.Release(bPt)
		if selected.Peek() != "b" {
			t.Fatalf("pure programmatic focus shift blocked valid release on Beta: selected=%q", selected.Peek())
		}
	})
}

func TestSegmentedEquivalentOptionsRepublishKeepsSlideAnimation(t *testing.T) {
	selected := ui.NewSignal("a")
	menuOpen := ui.NewSignal(false)
	tick := ui.NewSignal(0)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			segmented.Segmented(selected, func() []segmented.SegmentOption {
				_ = tick.Get()
				return []segmented.SegmentOption{
					{ID: "a", Label: "Alpha"},
					{
						ID:        "b",
						Label:     "Beta",
						MenuOpen:  menuOpen,
						MenuLabel: "Beta menu",
						RenderMenu: func(parts *ui.MenuParts) {
							parts.Popup(func(panel ui.Element) {
								panel.Style(testMenuPanelStyle(120))
								parts.Item().Style(testMenuItemStyle()).Label("Run").Children(func() { ui.Text("Run") })
							})
						},
					},
				}
			}, segmented.Options{Label: prop.Str("SlideAlive")})
		})
	}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceDark))
	tt.SettleFrames(2)

	selected.Set("b")
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("expected active selection slide animation")
	}

	// Republish equivalent options while slide is in flight: animation must continue.
	tick.Set(1)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("equivalent live options republish prematurely stopped selection slide animation")
	}
}

func TestSegmentedUnselectedMenuOpenBodyClickSelectsAndCloses(t *testing.T) {
	selected := ui.NewSignal("a")
	menuOpen := ui.NewSignal(false)
	changes := 0

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			segmented.Segmented(selected, []segmented.SegmentOption{
				{ID: "a", Label: "Alpha"},
				{
					ID:        "b",
					Label:     "Beta",
					MenuOpen:  menuOpen,
					MenuLabel: "Beta menu",
					RenderMenu: func(parts *ui.MenuParts) {
						parts.Popup(func(panel ui.Element) {
							panel.Style(testMenuPanelStyle(120))
							parts.Item().Style(testMenuItemStyle()).Label("Run").Children(func() { ui.Text("Run") })
						})
					},
				},
			}, segmented.Options{
				Label:    prop.Str("UnselectedMenu"),
				OnChange: func(string) { changes++ },
			})
		})
	}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

	// Open unselected Beta's menu via its chevron trigger.
	tt.MustClick("Beta menu")
	if !menuOpen.Peek() || selected.Peek() != "a" {
		t.Fatalf("after trigger click: open=%v selected=%q", menuOpen.Peek(), selected.Peek())
	}

	// Click unselected Beta's body: must close menu AND select Beta once.
	tt.MustClick("Beta")
	if menuOpen.Peek() {
		t.Fatal("clicking unselected Beta body left menu open")
	}
	if selected.Peek() != "b" || changes != 1 {
		t.Fatalf("clicking unselected Beta body with open menu: selected=%q changes=%d, want b/1", selected.Peek(), changes)
	}

	// Now Beta IS selected: clicking body opens menu, clicking body again closes without reopening.
	tt.MustClick("Beta")
	if !menuOpen.Peek() {
		t.Fatal("clicking selected Beta body did not open menu")
	}
	tt.MustClick("Beta")
	if menuOpen.Peek() || changes != 1 {
		t.Fatalf("clicking selected Beta body while open: open=%v changes=%d, want false/1", menuOpen.Peek(), changes)
	}
}

func TestSegmentedSmallFixedWidthMenuDoesNotOverlapNeighbor(t *testing.T) {
	for _, fixedW := range []float32{18, 32} {
		t.Run("fixed-width", func(t *testing.T) {
			selected := ui.NewSignal("a")
			menuOpen := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12)).Children(func() {
					segmented.Segmented(selected, []segmented.SegmentOption{
						{ID: "a", Label: "Alpha"},
						{
							ID:        "b",
							Label:     "Beta",
							Width:     fixedW,
							MenuOpen:  menuOpen,
							MenuLabel: "Beta menu",
							RenderMenu: func(parts *ui.MenuParts) {
								parts.Popup(func(panel ui.Element) {
									panel.Style(testMenuPanelStyle(120))
									parts.Item().Style(testMenuItemStyle()).Label("Run").Children(func() { ui.Text("Run") })
								})
							},
						},
						{ID: "c", Label: "Gamma"},
					}, segmented.Options{Label: prop.Str("FixedMenu")})
				})
			}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

			trig := tt.MustAccessByRole(ui.RoleMenuButton, "Beta menu").Bounds
			gamma := tt.MustAccessByRole(ui.RoleRadio, "Gamma").Bounds
			if trig.X+trig.W > gamma.X+0.5 {
				t.Fatalf("width=%v: menu trigger %+v overlapped next segment Gamma %+v", fixedW, trig, gamma)
			}

			// Clicking the center of Beta's menu trigger opens Beta's menu instead of selecting Gamma.
			tt.Press(segCenter(trig), 0)
			tt.Release(segCenter(trig))
			if !menuOpen.Peek() || selected.Peek() != "a" {
				t.Fatalf("width=%v: trigger center click gave open=%v selected=%q", fixedW, menuOpen.Peek(), selected.Peek())
			}
		})
	}

	t.Run("narrow-parent-clips-menu-slot", func(t *testing.T) {
		selected := ui.NewSignal("a")
		menuOpen := ui.NewSignal(false)
		const narrowW = float32(40)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(narrowW)).Children(func() {
				segmented.Segmented(selected, []segmented.SegmentOption{
					{
						ID:        "a",
						Label:     "Alpha",
						Width:     120,
						MenuOpen:  menuOpen,
						MenuLabel: "Alpha menu",
						RenderMenu: func(parts *ui.MenuParts) {
							parts.Popup(func(panel ui.Element) {
								panel.Style(testMenuPanelStyle(120))
								parts.Item().Style(testMenuItemStyle()).Label("Run").Children(func() { ui.Text("Run") })
							})
						},
					},
				}, segmented.Options{Label: prop.Str("NarrowMenu")})
			})
		}, testkit.WithSize(200, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

		trig := tt.MustAccessByRole(ui.RoleMenuButton, "Alpha menu").Bounds
		if trig.X+trig.W > narrowW+0.5 {
			t.Fatalf("narrow parent %v: trigger %+v overflowed container", narrowW, trig)
		}
	})
}

func TestSegmentedBlockEqualWidthIconOnlyFallbackAndLongMenu(t *testing.T) {
	t.Run("block-icon-only-mixed-fallback", func(t *testing.T) {
		selected := ui.NewSignal("a")
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(10)).Children(func() {
				segmented.Segmented(selected, []segmented.SegmentOption{
					{ID: "a", Label: "Alpha", Icon: icons.List()},
					{ID: "b", Label: "ExceptionalMode"},
					{ID: "c", Label: "Charlie"},
				}, segmented.Options{
					Label:    prop.Str("BlockIconFallback"),
					Block:    true,
					IconOnly: true,
				})
			})
		}, testkit.WithSize(360, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

		boxes := []ui.Rect{
			tt.MustAccessByRole(ui.RoleRadio, "Alpha").Bounds,
			tt.MustAccessByRole(ui.RoleRadio, "ExceptionalMode").Bounds,
			tt.MustAccessByRole(ui.RoleRadio, "Charlie").Bounds,
		}
		for i := range boxes {
			for j := i + 1; j < len(boxes); j++ {
				if math.Abs(float64(boxes[i].Y-boxes[j].Y)) <= 1 && math.Abs(float64(boxes[i].W-boxes[j].W)) > 1.5 {
					t.Fatalf("same-row Block+IconOnly items unequal widths: %+v vs %+v", boxes[i], boxes[j])
				}
			}
		}
	})

	t.Run("block-overlong-menu-item", func(t *testing.T) {
		selected := ui.NewSignal("a")
		menuOpen := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(10)).Children(func() {
				segmented.Segmented(selected, []segmented.SegmentOption{
					{ID: "a", Label: "Alpha"},
					{
						ID:        "b",
						Label:     "InternationalizationIsReallyReallyReallyLong",
						MenuOpen:  menuOpen,
						MenuLabel: "Long menu",
						RenderMenu: func(parts *ui.MenuParts) {
							parts.Popup(func(panel ui.Element) {
								panel.Style(testMenuPanelStyle(120))
								parts.Item().Style(testMenuItemStyle()).Label("Run").Children(func() { ui.Text("Run") })
							})
						},
					},
					{ID: "c", Label: "Gamma"},
				}, segmented.Options{
					Label: prop.Str("BlockLongMenu"),
					Block: true,
				})
			})
		}, testkit.WithSize(360, 240), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

		a := tt.MustAccessByRole(ui.RoleRadio, "Alpha").Bounds
		bRadio := tt.MustAccessByRole(ui.RoleRadio, "InternationalizationIsReallyReallyReallyLong").Bounds
		bTrig := tt.MustAccessByRole(ui.RoleMenuButton, "Long menu").Bounds
		bUnion := ui.Rect{
			X: min(bRadio.X, bTrig.X),
			Y: min(bRadio.Y, bTrig.Y),
			W: max(bRadio.X+bRadio.W, bTrig.X+bTrig.W) - min(bRadio.X, bTrig.X),
			H: max(bRadio.Y+bRadio.H, bTrig.Y+bTrig.H) - min(bRadio.Y, bTrig.Y),
		}
		c := tt.MustAccessByRole(ui.RoleRadio, "Gamma").Bounds
		slots := []ui.Rect{a, bUnion, c}
		for i := range slots {
			for j := i + 1; j < len(slots); j++ {
				if math.Abs(float64(slots[i].Y-slots[j].Y)) <= 1 && math.Abs(float64(slots[i].W-slots[j].W)) > 1.5 {
					t.Fatalf("same-row Block items (including menu slot union) unequal widths: %+v vs %+v", slots[i], slots[j])
				}
			}
		}
	})
}

func TestSegmentedSameGeometryDifferentIDReplacement(t *testing.T) {
	selected := ui.NewSignal("a1")
	opts := newOptionSignal([]segmented.SegmentOption{
		{ID: "a1", Label: "First"},
		{ID: "b1", Label: "Second"},
	})
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			segmented.Segmented(selected, opts, segmented.Options{Label: prop.Str("IDSwap")})
		})
	}, testkit.WithSize(300, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

	opts.Set([]segmented.SegmentOption{
		{ID: "a2", Label: "First"},
		{ID: "b2", Label: "Second"},
	})
	tt.Frame()
	tt.MustClick("Second")
	if selected.Peek() != "b2" {
		t.Fatalf("selected = %q after same-geometry ID swap, want b2", selected.Peek())
	}
	if !tt.Focused("Second") {
		t.Fatal("focus did not land on replaced Second option")
	}
}

func TestSegmentedWindowHiddenDuringPressBlocksRelease(t *testing.T) {
	selected := ui.NewSignal("a")
	changes := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			segmented.Segmented(selected, []segmented.SegmentOption{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Beta"},
			}, segmented.Options{
				Label:    prop.Str("HiddenPress"),
				OnChange: func(string) { changes++ },
			})
		})
	}, testkit.WithSize(300, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt.SettleFrames(2)

	bPt := segCenter(tt.MustAccessByRole(ui.RoleRadio, "Beta").Bounds)
	tt.Press(bPt, 0)
	tt.SetWindowHidden(true)
	tt.Release(bPt)
	if selected.Peek() != "a" || changes != 0 {
		t.Fatalf("release while window hidden mutated selection: selected=%q changes=%d", selected.Peek(), changes)
	}

	tt.SetWindowHidden(false)
	tt.SettleFrames(2)
	tt.MustClick("Beta")
	if selected.Peek() != "b" || changes != 1 {
		t.Fatalf("click after restoring window failed: selected=%q changes=%d", selected.Peek(), changes)
	}
}

func BenchmarkSegmentedLayoutRecalc(b *testing.B) {
	for _, block := range []bool{false, true} {
		name := "natural"
		if block {
			name = "block"
		}
		b.Run(name, func(b *testing.B) {
			ui.TakeTurn(b)
			selected := ui.NewSignal("o0")
			setA := []segmented.SegmentOption{
				{ID: "o0", Label: "一二三四五六七八九十一二三四五六七八九十"},
				{ID: "o1", Label: "甲乙丙丁戊己庚辛壬癸甲乙丙丁戊己庚辛壬癸"},
				{ID: "o2", Label: "子丑寅卯辰巳午未申酉子丑寅卯辰巳午未申酉"},
				{ID: "o3", Label: "天地玄黄宇宙洪荒日月天地玄黄宇宙洪荒日月"},
				{ID: "o4", Label: "春夏秋冬东南西北金木春夏秋冬东南西北金木"},
			}
			setB := []segmented.SegmentOption{
				{ID: "o0", Label: "零一二三四五六七八九零一二三四五六七八九"},
				{ID: "o1", Label: "子丑寅卯辰巳午未申酉戌亥子丑寅卯辰巳午未"},
				{ID: "o2", Label: "甲乙丙丁戊己庚辛壬癸甲乙丙丁戊己庚辛壬癸"},
				{ID: "o3", Label: "风雨雷电山川湖海星辰风雨雷电山川湖海星辰"},
				{ID: "o4", Label: "梅兰竹菊松柏枫柳桃杏梅兰竹菊松柏枫柳桃杏"},
			}
			opts := ui.NewSignalFunc(setA, nil)
			tt := ui.NewTester(func() {
				ui.Column().Style(s.Width(640), s.Padding(8)).Children(func() {
					segmented.Segmented(selected, opts, segmented.Options{
						Label: prop.Str("BenchLayout"),
						Block: block,
					})
				})
			}, 680, 240)
			b.Cleanup(tt.Close)
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; b.Loop(); i++ {
				if i%2 == 0 {
					opts.Set(setB)
				} else {
					opts.Set(setA)
				}
				tt.Frame()
			}
		})
	}
}
