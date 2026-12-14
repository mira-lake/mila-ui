package settings_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRowsInheritDisabledAppearanceAndInput(t *testing.T) {
	for _, kind := range []string{"row", "stacked", "disclosure"} {
		t.Run(kind, func(t *testing.T) {
			local := ui.NewSignal(true)
			open := ui.NewSignal(true)
			ancDis := ui.NewSignal(false)
			hits := 0
			hit := func() { hits++ }
			look := *theme.Theme(false)
			// Compare the row's own ink and surfaces independently of host opacity.
			look.DisableAutoDimming = true

			h := testkit.New(t, func() {
				ui.Themed(&look).Children(func() {
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						parent := ui.Column().Style(s.Width(s.Fill))
						parent.Children(func() {
							control := func() {
								ui.ButtonBase().Style(s.Width(32), s.Height(24)).Label("Edit").OnClick(hit)
							}
							var row ui.Element
							switch kind {
							case "row":
								row = settings.Row(settings.RowOptions{
									Title: prop.Str("Option"), Description: prop.Str("Description"),
									Badge: prop.Str("Custom"), Notice: prop.Str("Changed"),
									Modified: prop.True, OnReset: hit, ResetLabel: prop.Str("Reset"),
								}, control).Disabled(local)
							case "stacked":
								row = settings.StackedRow(settings.StackedRowOptions{
									Title: prop.Str("Option"), Description: prop.Str("Description"),
									Badge: prop.Str("Custom"), Value: prop.Str("15"), Notice: prop.Str("Changed"),
									Modified: prop.True, OnReset: hit, ResetLabel: prop.Str("Reset"),
								}, control).Disabled(local)
							case "disclosure":
								row = settings.DisclosureRow(open, settings.DisclosureRowOptions{
									Title: prop.Str("Option"), Description: prop.Str("Description"),
									Summary:  prop.Str("Custom"),
									Modified: prop.True, OnReset: hit, ResetLabel: prop.Str("Reset"),
								}, control).Disabled(local)
							}
							row.Draw(func(_ *ui.Painter, _ ui.Rect) {})
						})
						parent.Disabled(ancDis)
						ui.Button("Continue")
					})
				})
			}, testkit.WithSize(420, 240), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SettleFrames(2)

			reset, ok := h.AccessByRole(ui.RoleButton, "Option · Reset")
			if !ok || !reset.Disabled {
				t.Fatal("missing explicitly disabled reset")
			}
			x, y := reset.Bounds.X+reset.Bounds.W/2, reset.Bounds.Y+reset.Bounds.H/2
			h.MoveTo(ui.Point{X: x, Y: y})
			h.Frame()
			reference := bytes.Clone(h.Image().Pix)

			local.Set(false)
			ancDis.Set(true)
			h.SettleFrames(2)
			h.MoveTo(ui.Point{X: x, Y: y})
			h.Frame()
			if !bytes.Equal(h.Image().Pix, reference) || h.Cursor() == s.CursorPointer {
				t.Errorf("disabled ancestor did not match disabled row chrome or cursor (cursor=%v)", h.Cursor())
			}
			for _, name := range []string{"Option · Reset", "Edit"} {
				node, ok := h.AccessByRole(ui.RoleButton, name)
				if !ok || !node.Disabled {
					t.Fatalf("missing disabled action %q", name)
				}
				clickNode(t, h, ui.RoleButton, name)
			}
			if kind == "disclosure" {
				clickNode(t, h, ui.RoleDisclosure, "Option")
				if h.Cursor() == s.CursorPointer || !open.Peek() {
					t.Error("disabled disclosure retained its action cursor or toggled")
				}
			}
			if hits != 0 {
				t.Fatalf("disabled row fired %d callbacks", hits)
			}

			h.Key(0, ui.KeyTab)
			h.Frame()
			if !h.Focused("Continue") {
				t.Fatal("Tab did not skip the disabled row")
			}

			ancDis.Set(false)
			h.SettleFrames(2)
			h.MoveTo(ui.Point{X: x, Y: y})
			h.Frame()
			if bytes.Equal(h.Image().Pix, reference) || h.Cursor() != s.CursorPointer {
				t.Errorf("row did not restore enabled chrome and cursor (cursor=%v)", h.Cursor())
			}
			clickNode(t, h, ui.RoleButton, "Option · Reset")
			if hits != 1 {
				t.Fatalf("enabled reset fired %d times", hits)
			}
		})
	}
}

func TestDisabledSubNavKeepsSelectionAndMutesTabs(t *testing.T) {
	items := []settings.SubNavItem{{ID: "one", Label: "General"}, {ID: "two", Label: "Appearance"}}
	active := ui.NewSignal(items[0].ID)
	disabled := ui.NewSignal(false)
	tok := theme.Resolve(theme.AppearanceBlack, false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).DimDisabled(false).Children(func() {
			settings.SubNavLayout(active, items, settings.SubNavOptions{Orientation: settings.SubNavHorizontal}, nil).
				Draw(func(_ *ui.Painter, _ ui.Rect) {})
		}).Disabled(disabled)
	}, testkit.WithSize(380, 180), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	disabled.Set(true)
	h.SettleFrames(2)
	clickNode(t, h, ui.RoleTab, items[1].Label)
	tab, ok := h.AccessByRole(ui.RoleTab, items[0].Label)
	if !ok || !tab.Disabled || !tab.Selected || active.Peek() != items[0].ID || h.Cursor() == s.CursorPointer {
		t.Errorf("disabled tab strip: active=%q cursor=%v selected=%+v", active.Peek(), h.Cursor(), tab)
	}
	edge := tok.Disabled.Border
	pixel := h.Image().RGBAAt(int(tab.Bounds.X+tab.Bounds.W/2), int(tab.Bounds.Y))
	if pixel.R != edge.R || pixel.G != edge.G || pixel.B != edge.B {
		t.Errorf("disabled selection border=%v, want %v", pixel, edge)
	}
}

func TestPinnedStagePinToggleInheritsDisabledFace(t *testing.T) {
	pinned := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	tok := theme.Resolve(theme.AppearanceLight, false)

	h := testkit.New(t, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Background(tok.Surface.Canvas),
		).Disabled(disabled).DimDisabled(false).Children(func() {
			settings.PinnedStage(pinned, settings.PinnedStageOptions{Title: prop.Str("Preview"), ViewportHeight: 380}, func() {
				ui.Box().Style(s.Height(48))
			}, nil)
		})
	}, testkit.WithSize(440, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	findPin := func() ui.Rect {
		t.Helper()
		pin, ok := h.AccessByRole(ui.RoleButton, "Unpin preview")
		if !ok || pin.Disabled != disabled.Peek() {
			t.Fatalf("pin toggle with disabled ancestor=%t: found=%t, node=%+v", disabled.Peek(), ok, pin)
		}
		return pin.Bounds
	}
	pixel := func(r ui.Rect) [3]uint8 {
		p := h.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+3))
		return [3]uint8{p.R, p.G, p.B}
	}
	enabledFill := pixel(findPin())
	disabled.Set(true)
	h.SettleFrames(2)
	target := findPin()
	if got := pixel(target); got == enabledFill {
		t.Fatal("pin toggle retained its enabled selection fill under a disabled ancestor")
	}
	h.MoveTo(ui.Point{X: target.X + target.W/2, Y: target.Y + target.H/2})
	h.Frame()
	clickNode(t, h, ui.RoleButton, "Unpin preview")
	if h.Cursor() == s.CursorPointer || !pinned.Peek() {
		t.Fatalf("disabled pin toggle retained active cursor or toggled: cursor=%v, pinned=%t", h.Cursor(), pinned.Peek())
	}
}

func TestSettingsDisabledContractMatrix(t *testing.T) {
	t.Run("PageHeader", func(t *testing.T) {
		hits := 0
		ctxText := ui.NewSignal("")
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return settings.PageHeader(settings.PageHeaderOptions{
					BackLabel: prop.Str("Back"),
					Title:     prop.Str("Header"),
					Context:   ctxText.Get,
					OnBack:    func() { hits++ },
				})
			},
			ChurnInternal: func(h *testkit.Harness) { ctxText.Set("Profile") },
			Trigger:       func(h *testkit.Harness) { clickNode(t, h, ui.RoleButton, "Back") },
			Fires:         func() int { return hits },
		})
	})

	t.Run("Section", func(t *testing.T) {
		hits := 0
		count := ui.NewSignal(1)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return settings.Section(settings.SectionOptions{
					Title:         prop.Str("General"),
					ModifiedCount: count.Get,
					ResetLabel:    prop.Str("Reset group"),
					OnReset:       func() { hits++ },
				}, func(sc *settings.Scope) {
					sc.Row(settings.RowOptions{Title: prop.Str("Item")}, func() {
						ui.Button("Action").OnClick(func() { hits++ })
					})
				})
			},
			ChurnInternal: func(h *testkit.Harness) { count.Set(2) },
			Trigger:       func(h *testkit.Harness) { clickNode(t, h, ui.RoleButton, "Reset group") },
			Fires:         func() int { return hits },
		})
	})

	t.Run("Row", func(t *testing.T) {
		hits := 0
		tone := ui.NewSignal(settings.ToneNeutral)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return settings.Row(settings.RowOptions{
					Title:       prop.Str("Option"),
					Description: prop.Str("Description"),
					Badge:       prop.Str("Custom"),
					BadgeTone:   tone.Get,
					Modified:    prop.True,
					ResetLabel:  prop.Str("Reset"),
					OnReset:     func() { hits++ },
				}, func() {
					ui.Button("Edit").OnClick(func() { hits++ })
				})
			},
			ChurnInternal: func(h *testkit.Harness) { tone.Set(settings.ToneAccent) },
			Trigger:       func(h *testkit.Harness) { clickNode(t, h, ui.RoleButton, "Option · Reset") },
			Fires:         func() int { return hits },
		})
	})

	t.Run("StackedRow", func(t *testing.T) {
		hits := 0
		tone := ui.NewSignal(settings.ToneNeutral)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return settings.StackedRow(settings.StackedRowOptions{
					Title:      prop.Str("Scale"),
					Value:      prop.Str("10"),
					Notice:     prop.Str("Hint"),
					NoticeTone: tone.Get,
					Modified:   prop.True,
					ResetLabel: prop.Str("Reset"),
					OnReset:    func() { hits++ },
				}, func() {
					ui.Button("Apply").OnClick(func() { hits++ })
				})
			},
			ChurnInternal: func(h *testkit.Harness) { tone.Set(settings.ToneWarning) },
			Trigger:       func(h *testkit.Harness) { clickNode(t, h, ui.RoleButton, "Scale · Reset") },
			Fires:         func() int { return hits },
		})
	})

	t.Run("DisclosureRow", func(t *testing.T) {
		var open *ui.Signal[bool]
		summary := ui.NewSignal("Closed")
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				open = ui.NewSignal(false)
				return settings.DisclosureRow(open, settings.DisclosureRowOptions{
					Title:   prop.Str("Details"),
					Summary: summary.Get,
				}, func() {
					ui.Text("Body")
				})
			},
			ChurnInternal: func(h *testkit.Harness) { summary.Set("Updated") },
			Trigger:       func(h *testkit.Harness) { clickNode(t, h, ui.RoleDisclosure, "Details") },
			Fires: func() int {
				if open.Peek() {
					return 1
				}
				return 0
			},
		})
	})

	t.Run("PinnedStage", func(t *testing.T) {
		hits := 0
		scroll := ui.NewScrollState()
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				pinned := ui.NewSignal(true)
				return settings.PinnedStage(pinned, settings.PinnedStageOptions{
					Title:          prop.Str("Stage"),
					Status:         prop.Str("Ready"),
					Scroll:         scroll,
					ViewportHeight: 140,
					PinLabel:       prop.Str("Pin"),
					UnpinLabel:     prop.Str("Unpin"),
					OnPinChange:    func(bool) { hits++ },
				}, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(20))
				}, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(240)).Children(func() {
						ui.Text("Body")
					})
				})
			},
			ChurnInternal: func(h *testkit.Harness) { scroll.ScrollTo(0, 24) },
			Trigger: func(h *testkit.Harness) {
				if n, ok := h.AccessByRole(ui.RoleButton, "Unpin"); ok {
					h.ClickAt(testkit.AccessCenter(n))
					h.Frame()
					return
				}
				for _, a := range h.AccessAll() {
					if a.Role == ui.RoleButton && a.Bounds.W > 0 {
						h.ClickAt(testkit.AccessCenter(a))
						h.Frame()
						return
					}
				}
			},
			Fires: func() int { return hits },
		})
	})

	t.Run("SubNavDefault", func(t *testing.T) {
		hits := 0
		items := ui.NewSignalFunc([]settings.SubNavItem{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}, nil)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				active := ui.NewSignal("a")
				return settings.SubNavLayout(active, items, settings.SubNavOptions{
					Orientation: settings.SubNavHorizontal,
					OnChange:    func(string) { hits++ },
				}, func(id string) { ui.Text(id) })
			},
			ChurnInternal: func(h *testkit.Harness) {
				items.Set([]settings.SubNavItem{
					{ID: "a", Label: "Alpha", Modified: true},
					{ID: "b", Label: "Beta"},
				})
			},
			Trigger: func(h *testkit.Harness) { clickNode(t, h, ui.RoleTab, "Beta") },
			Fires:   func() int { return hits },
		})
	})

	t.Run("SubNavCard", func(t *testing.T) {
		hits := 0
		items := ui.NewSignalFunc([]settings.SubNavItem{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}, nil)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				active := ui.NewSignal("a")
				return settings.SubNavLayout(active, items, settings.SubNavOptions{
					Orientation: settings.SubNavHorizontal,
					Style:       settings.SubNavStyleCard,
					OnChange:    func(string) { hits++ },
				}, func(id string) { ui.Text(id) })
			},
			ChurnInternal: func(h *testkit.Harness) {
				items.Set([]settings.SubNavItem{
					{ID: "a", Label: "Alpha", Modified: true},
					{ID: "b", Label: "Beta"},
				})
			},
			Trigger: func(h *testkit.Harness) { clickNode(t, h, ui.RoleTab, "Beta") },
			Fires:   func() int { return hits },
		})
	})

	t.Run("TintRow", func(t *testing.T) {
		hits := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var edit settings.SliderEdit
				tint := ui.NewSignal(theme.TintPercent(60))
				return settings.TintRow(&edit, tint, settings.TintRowOptions{
					Title:      prop.Str("Tint"),
					ResetLabel: prop.Str("Reset"),
					OnReset:    func() { hits++ },
				})
			},
			Trigger: func(h *testkit.Harness) { clickNode(t, h, ui.RoleButton, "Tint · Reset") },
			Fires:   func() int { return hits },
		})
	})

	t.Run("SliderEdit", func(t *testing.T) {
		hits := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				var edit settings.SliderEdit
				val := ui.NewSignal(50.0)
				return edit.ElasticSlider(val, 0, 100, slider.ElasticSliderOptions{
					Label:    prop.Str("Budget"),
					Step:     5,
					OnCommit: func() { hits++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				sl := h.MustAccessByRole(ui.RoleSlider, "Budget").Bounds
				h.ClickAt(ui.Point{X: sl.X + sl.W*0.8, Y: sl.Y + sl.H/2})
				h.Frame()
			},
			Fires: func() int { return hits },
		})
	})
}
