package iconpicker_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPopupRejectsTransferredCapture(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "folder"}, iconpicker.Entry{Name: "heart"})
	for _, target := range []string{"heart", "Clear selection", "Clear search"} {
		for _, button := range []int{1, 2} {
			t.Run(fmt.Sprintf("%s/button%d", target, button), func(t *testing.T) {
				state := iconpicker.NewState()
				state.Open.Set(true)
				state.Query.Set("e")
				value, changes := ui.NewSignal("folder"), 0
				h := testkit.New(t, func() {
					iconpicker.Picker(value, state, iconpicker.Options{
						Catalog: func() *iconpicker.Catalog { return cat }, Clearable: true, ClearLabel: prop.Str("Clear selection"),
						ClearSearchLabel: prop.Str("Clear search"), OnChange: func(string) { changes++ },
					})
				})
				a := h.MustAccessByRole(ui.RoleButton, "folder").Bounds.Center()
				b := h.MustAccessByRole(ui.RoleButton, target).Bounds.Center()
				h.PressButton(a, 0, 1)
				h.PressButton(b, button, 1)
				h.ReleaseButton(b, 0)
				h.ReleaseButton(b, button)
				if !state.Open.Peek() || changes != 0 || value.Peek() != "folder" || state.Query.Peek() != "e" {
					t.Fatalf("transferred release acted: open=%t changes=%d value=%q query=%q",
						state.Open.Peek(), changes, value.Peek(), state.Query.Peek())
				}
				h.ClickAt(b)
				switch target {
				case "Clear search":
					if state.Query.Peek() != "" || changes != 0 || !state.Open.Peek() {
						t.Fatal("fresh click did not clear only the query")
					}
				default:
					want := "heart"
					if target == "Clear selection" {
						want = ""
					}
					if value.Peek() != want || changes != 1 || state.Open.Peek() {
						t.Fatal("fresh click did not confirm")
					}
				}
			})
		}
	}
}

func TestLiveSourcesDuringPress(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "folder"}, iconpicker.Entry{Name: "heart"})
	for _, source := range []string{"catalog", "value", "owner"} {
		t.Run(source, func(t *testing.T) {
			state := iconpicker.NewState()
			first, second := ui.NewSignal("folder"), ui.NewSignal("star")
			value, catalog := ui.NewSignal(first), ui.NewSignal(cat)
			reads, changes := 0, 0
			h := testkit.New(t, func() {
				ui.DynamicOn(value.Get, func(sig *ui.Signal[string]) {
					iconpicker.Picker(sig, state, iconpicker.Options{
						Label: prop.Str("Icon"), Clearable: true, ClearLabel: prop.Str("Clear"),
						Catalog:  func() *iconpicker.Catalog { reads++; return catalog.Get() },
						OnChange: func(string) { changes++ },
					})
				})
			})
			if reads != 0 {
				t.Fatal("closed trigger read the catalog")
			}
			click(t, h.Tester, ui.RolePopUpButton, "Icon")
			target := "heart"
			if source == "value" {
				target = "Clear"
			}
			b := h.MustAccessByRole(ui.RoleButton, target).Bounds.Center()
			h.PressButton(b, 0, 1)
			want := "folder"
			switch source {
			case "catalog":
				catalog.Set(makeCatalog(t, iconpicker.Entry{Name: "folder"}, iconpicker.Entry{Name: "heart", Tags: []string{"favorite"}}))
			case "value":
				want = "star"
				first.Set(want)
			case "owner":
				value.Set(second)
			}
			h.ReleaseButton(b, 0)
			if changes != 0 || first.Peek() != want || second.Peek() != "star" || state.Open.Peek() != (source != "owner") {
				t.Fatalf("stale release: open=%t changes=%d first=%q second=%q", state.Open.Peek(), changes, first.Peek(), second.Peek())
			}
			if source == "owner" {
				click(t, h.Tester, ui.RolePopUpButton, "Icon")
			}
			click(t, h.Tester, ui.RoleButton, "heart")
			if value.Peek().Peek() != "heart" || changes != 1 || state.Open.Peek() {
				t.Fatal("fresh owner did not confirm")
			}
			before := reads
			catalog.Set(nil)
			h.Frame()
			if reads != before {
				t.Fatal("closed popup still subscribed to catalog")
			}
		})
	}
}

func TestDisabledAcrossPopupBoundary(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "heart"})
	for _, input := range []string{"text", "enter", "press"} {
		t.Run(input, func(t *testing.T) {
			value, state := ui.NewSignal("folder"), iconpicker.NewState()
			inner, outer := ui.NewSignal(false), ui.NewSignal(false)
			changes := 0
			h := testkit.New(t, func() {
				ui.Box().Disabled(inner).Children(func() {
					iconpicker.Picker(value, state, iconpicker.Options{
						Label: prop.Str("Icon"), Catalog: func() *iconpicker.Catalog { return cat }, OnChange: func(string) { changes++ },
					}).Disabled(outer)
				})
			})
			click(t, h.Tester, ui.RolePopUpButton, "Icon")
			switch input {
			case "text":
				outer.Set(true)
				h.Type("he")
			case "enter":
				h.Key(0, ui.KeyDown)
				outer.Set(true)
				h.Key(0, ui.KeyEnter)
			case "press":
				p := h.MustAccessByRole(ui.RoleButton, "heart").Bounds.Center()
				h.PressButton(p, 0, 1)
				outer.Set(true)
				h.ReleaseButton(p, 0)
			}
			if state.Open.Peek() || state.Query.Peek() != "" || value.Peek() != "folder" || changes != 0 || h.Timers() != 0 {
				t.Fatalf("disabled input: open=%t query=%q value=%q changes=%d timers=%d", state.Open.Peek(), state.Query.Peek(), value.Peek(), changes, h.Timers())
			}
			inner.Set(true)
			outer.Set(false)
			h.Frame()
			click(t, h.Tester, ui.RolePopUpButton, "Icon")
			if state.Open.Peek() {
				t.Fatal("outer enable overrode internal disablement")
			}
			inner.Set(false)
			h.Frame()
			click(t, h.Tester, ui.RolePopUpButton, "Icon")
			click(t, h.Tester, ui.RoleButton, "heart")
			if changes != 1 || value.Peek() != "heart" {
				t.Fatal("re-enabled picker failed")
			}
		})
	}
}

func TestFocusAndWindowTransitions(t *testing.T) {
	value, state := ui.NewSignal("folder"), iconpicker.NewState()
	cat := makeCatalog(t, iconpicker.Entry{Name: "heart"})
	changes := 0
	h := testkit.New(t, func() {
		iconpicker.Picker(value, state, iconpicker.Options{Catalog: func() *iconpicker.Catalog { return cat }, Label: prop.Str("Icon"), SearchLabel: prop.Str("Search"),
			OnChange: func(string) { changes++ }})
	}, testkit.WithReduceMotion(true))
	for _, change := range []func(bool){h.SetFocused, h.SetWindowActive} {
		for attempt := range 2 {
			click(t, h.Tester, ui.RolePopUpButton, "Icon")
			if !h.Focused("Search") {
				t.Fatal("reopen did not focus search")
			}
			if attempt == 0 {
				h.Key(0, ui.KeyDown)
				if n := h.Timers(); n != 0 {
					t.Fatalf("grid focus kept %d timers", n)
				}
			} else {
				h.Compose("he", 2)
			}
			change(false)
			if state.Open.Peek() || h.Timers() != 0 {
				t.Fatalf("focus loss: open=%t timers=%d", state.Open.Peek(), h.Timers())
			}
			change(true)
			h.KeyRelease(0, ui.KeyEnter)
			if state.Open.Peek() || value.Peek() != "folder" || changes != 0 || h.Timers() != 0 {
				t.Fatalf("window switch: open=%t value=%q changes=%d timers=%d", state.Open.Peek(), value.Peek(), changes, h.Timers())
			}
		}
	}
}

func TestStableGridAndReentrantConfirmation(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "folder"}, iconpicker.Entry{Name: "star"}, iconpicker.Entry{Name: "heart"})
	state, value := iconpicker.NewState(), ui.NewSignal("folder")
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Direction(ui.RightToLeft).Style(s.Width(200), s.Pose(s.Transform{X: 80, Y: 50, Scale: 1.1})).Children(func() {
			iconpicker.Picker(value, state, iconpicker.Options{
				Label: prop.Str("Icon"), Catalog: func() *iconpicker.Catalog { return cat }, SearchLabel: prop.Str("Search"),
				OnChange: func(name string) {
					changes++
					if name != "star" || value.Peek() != name || state.Open.Peek() {
						t.Fatal("callback observed an incomplete confirmation")
					}
					value.Set("folder")
					state.Open.Set(true)
				},
			})
		})
	})
	trigger := h.MustAccessByRole(ui.RolePopUpButton, "Icon")
	h.ClickAt(trigger.Bounds.Center())
	search := h.MustAccessByRole(ui.RoleTextField, "Search")
	if search.Bounds.Y < trigger.Bounds.Y+trigger.Bounds.H {
		t.Fatal("popup ignored transformed trigger bounds")
	}
	first := h.MustAccessByRole(ui.RoleButton, "folder")
	second := h.MustAccessByRole(ui.RoleButton, "star")
	if first.Bounds.X <= second.Bounds.X {
		t.Fatal("popup grid lost local direction")
	}
	h.Key(0, ui.KeyDown)
	h.AssertBudget("highlight and external selection", testkit.Budget{Made: testkit.Zero}, func() {
		h.Key(0, ui.KeyLeft)
		value.Set("heart")
		h.Frame()
	})
	h.MustAccessByRole(ui.RoleStatus, "star")
	if !h.MustAccessByRole(ui.RoleButton, "heart").Selected || changes != 0 {
		t.Fatal("selection and highlight were coupled")
	}
	h.Key(0, ui.KeyEnter)
	if changes != 1 || !state.Open.Peek() || value.Peek() != "folder" || !h.Focused("Search") {
		t.Fatalf("callback reopen: changes=%d open=%t value=%q focused=%t", changes, state.Open.Peek(), value.Peek(), h.Focused("Search"))
	}
	h.Key(0, ui.KeyEscape)
	if h.Timers() != 0 || state.Open.Peek() {
		t.Fatal("reopened popup did not retire")
	}
}

func TestEmptyAndMissingValuesRequireHighlight(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "heart"})
	for _, initial := range []string{"", "missing", "folder"} {
		t.Run("value="+initial, func(t *testing.T) {
			state, value := iconpicker.NewState(), ui.NewSignal(initial)
			state.Open.Set(true)
			changes := 0
			h := testkit.New(t, func() {
				iconpicker.Picker(value, state, iconpicker.Options{Catalog: func() *iconpicker.Catalog { return cat }, Label: prop.Str("Icon"), SearchLabel: prop.Str("Search"), OnChange: func(string) { changes++ }})
			})
			h.Key(0, ui.KeyEnter)
			if !h.Focused("Search") {
				t.Fatal("Enter left the search field")
			}
			h.Key(0, ui.KeyTab)
			if h.Focused("Search") {
				t.Fatal("Tab did not move to the grid")
			}
			h.Key(0, ui.KeyEnter)
			if changes != 0 || value.Peek() != initial || !state.Open.Peek() {
				t.Fatal("Enter chose an implicit candidate")
			}
			h.Key(0, ui.KeyDown)
			h.Key(0, ui.KeyEnter)
			if value.Peek() != "heart" || changes != 1 || state.Open.Peek() {
				t.Fatal("explicit highlight was not confirmed")
			}
		})
	}
}

func TestDisabledTriggerCannotOpen(t *testing.T) {
	for _, mode := range []string{"nil", "ancestor", "chained"} {
		t.Run(mode, func(t *testing.T) {
			state := iconpicker.NewState()
			value := ui.NewSignal("folder")
			if mode == "nil" {
				value = nil
			}
			h := testkit.New(t, func() {
				ui.Column().Disabled(mode == "ancestor").Children(func() {
					iconpicker.Picker(value, state, iconpicker.Options{Label: prop.Str("Icon")}).Disabled(mode == "chained")
				})
			})
			trigger := h.MustAccessByRole(ui.RolePopUpButton, "Icon")
			if !trigger.Disabled {
				t.Fatal("trigger reports itself enabled")
			}
			h.ClickAt(trigger.Bounds.Center())
			if state.Open.Peek() {
				t.Fatal("click opened disabled picker")
			}
			state.Open.Set(true)
			h.Frame()
			if _, mounted := h.AccessByRole(ui.RolePopup, "Icon"); mounted || state.Open.Peek() || h.Timers() != 0 {
				t.Fatalf("disabled anchor kept a popup: mounted=%t open=%t timers=%d", mounted, state.Open.Peek(), h.Timers())
			}
		})
	}
}

func TestIconPickerDisabledContract(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "folder"}, iconpicker.Entry{Name: "heart"})
	var opens int
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			state := iconpicker.NewState()
			value := ui.NewSignal("folder")
			ui.Watch(state.Open.Get, func(open, was bool) {
				if open && !was {
					opens++
				}
			})
			return iconpicker.Picker(value, state, iconpicker.Options{
				Label:   prop.Str("Contract icon"),
				Catalog: func() *iconpicker.Catalog { return cat },
			})
		},
		Trigger: func(h *testkit.Harness) {
			if info, ok := h.AccessByRole(ui.RolePopUpButton, "Contract icon"); ok {
				h.ClickAt(testkit.AccessCenter(info))
			}
		},
		Fires: func() int { return opens },
	})
}

func TestTriggerRejectsInterruptedPress(t *testing.T) {
	for _, reason := range []string{"focus", "disable", "secondary", "middle"} {
		t.Run(reason, func(t *testing.T) {
			state, value := iconpicker.NewState(), ui.NewSignal("folder")
			disabled := ui.NewSignal(false)
			var outside ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(220)).Children(func() {
					iconpicker.Picker(value, state, iconpicker.Options{Label: prop.Str("Icon")}).Disabled(disabled)
					outside = ui.Button("Outside")
				})
			})
			anchor := h.MustAccessByRole(ui.RolePopUpButton, "Icon").Bounds.Center()
			switch reason {
			case "focus", "disable":
				h.PressButton(anchor, 0, 1)
				if reason == "focus" {
					outside.Focus()
				} else {
					disabled.Set(true)
					h.Frame()
					disabled.Set(false)
					h.Frame()
				}
				h.ReleaseButton(anchor, 0)
			default:
				button := 1
				if reason == "middle" {
					button = 2
				}
				h.PressButton(h.MustAccessByRole(ui.RoleButton, "Outside").Bounds.Center(), 0, 1)
				h.PressButton(anchor, button, 1)
				h.ReleaseButton(anchor, 0)
				h.ReleaseButton(anchor, button)
			}
			if state.Open.Peek() {
				t.Fatal("interrupted press opened the popup")
			}
			h.ClickAt(anchor)
			if !state.Open.Peek() {
				t.Fatal("valid next click was suppressed")
			}
		})
	}
}

func TestLiveThemeAndOptions(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "heart"})
	light := theme.Resolve(theme.AppearanceLight, false).Native
	dark := theme.Resolve(theme.AppearanceBlack, false).Native
	current := ui.NewSignal(light)
	state, value := iconpicker.NewState(), ui.NewSignal("")
	compact, title := ui.NewSignal(true), ui.NewSignal("Compact")
	search, empty := ui.NewSignal("Find"), ui.NewSignal("None")
	h := testkit.New(t, func() {
		ui.Themed(current).Children(func() {
			ui.Column().Style(s.Width(200)).Children(func() {
				ui.DynamicOn(compact.Get, func(iconOnly bool) {
					iconpicker.Picker(value, state, iconpicker.Options{
						Label: title.Get, IconOnly: iconOnly, Catalog: func() *iconpicker.Catalog { return cat },
						Placeholder: prop.Str("Choose"), SearchLabel: search.Get, EmptyText: empty.Get,
					})
				})
			})
		})
	})
	icon := h.MustAccessByRole(ui.RolePopUpButton, "Compact")
	if icon.Bounds.W != icon.Bounds.H || h.HasText("Choose") {
		t.Fatalf("compact face: %+v", icon)
	}
	compact.Set(false)
	h.Frame()
	wide := h.MustAccessByRole(ui.RolePopUpButton, "Compact")
	if !h.HasText("Choose") || wide.Bounds.W <= icon.Bounds.W {
		t.Fatalf("wide face: %+v", wide)
	}
	h.ClickAt(wide.Bounds.Center())
	h.MustAccessByRole(ui.RoleTextField, "Find")
	title.Set("Renamed")
	search.Set("Filter")
	h.Frame()
	renamed := h.MustAccessByRole(ui.RolePopUpButton, "Renamed")
	if !h.HasText("Choose") || renamed.Bounds.W <= icon.Bounds.W || !h.Focused("Filter") {
		t.Fatalf("updated face: %+v", renamed)
	}
	value.Set("heart")
	h.Frame()
	tile := h.MustAccessByRole(ui.RoleButton, "heart")
	x, y := int(tile.Bounds.X)+3, int(tile.Bounds.Center().Y)
	before := h.Image().RGBAAt(x, y)
	current.Set(dark)
	h.Frame()
	first := h.Image()
	h.Frame()
	settled := h.Image()
	after := settled.RGBAAt(x, y)
	// The opaque selected cell must switch the icon and background together.
	for py := y - 9; py < y+9; py++ {
		cx := int(tile.Bounds.Center().X)
		for px := cx - 9; px < cx+9; px++ {
			if first.RGBAAt(px, py) != settled.RGBAAt(px, py) {
				t.Fatalf("tile used a stale theme at (%d,%d): %v then %v", px, py, first.RGBAAt(px, py), settled.RGBAAt(px, py))
			}
		}
	}
	if before == after {
		t.Fatalf("local theme did not repaint popup: %v", before)
	}
	current.Set(light)
	h.Frame()
	h.Frame()
	if restored := h.Image().RGBAAt(x, y); restored != before {
		t.Fatalf("theme did not return to initial color: %v vs %v", restored, before)
	}
	value.Set("")
	h.Type("z")
	h.MustAccessByRole(ui.RoleStatus, "None")
	empty.Set("No match")
	h.Frame()
	h.MustAccessByRole(ui.RoleStatus, "No match")
	h.Key(0, ui.KeyEscape)
	if state.Open.Peek() || value.Peek() != "" || state.Query.Peek() != "z" || h.Timers() != 0 {
		t.Fatal("live options disrupted cancellation")
	}
}

func TestRightClickDoesNotSwallowKeyboardOpen(t *testing.T) {
	var state iconpicker.State
	value := ui.NewSignal("folder")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(260), s.Padding(16)).Children(func() {
			iconpicker.Picker(value, &state, iconpicker.Options{
				Label:     prop.Str("Project"),
				Clearable: true,
			})
		})
	}, testkit.WithSize(400, 400), testkit.WithReduceMotion(true))

	trig := h.MustAccessByRole(ui.RolePopUpButton, "Project")
	pt := trig.Bounds.Center()
	h.PressButton(pt, 1, 1)
	h.ReleaseButton(pt, 1)
	h.Frame()

	h.Key(0, ui.KeyTab)
	if !h.MustAccessByRole(ui.RolePopUpButton, "Project").Focused {
		t.Fatal("trigger did not receive keyboard focus on Tab")
	}
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if !state.Open.Peek() {
		t.Fatal("secondary-button click left trigger unable to open via keyboard Enter")
	}
}

func TestKeyboardConfirmationLifetime(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "heart"}, iconpicker.Entry{Name: "star"}, iconpicker.Entry{Name: "folder"})
	for _, method := range []string{"clear", "grid", "drag", "space"} {
		t.Run(method, func(t *testing.T) {
			st := iconpicker.NewState()
			value := ui.NewSignal("heart")
			changes := 0
			h := testkit.New(t, func() {
				iconpicker.Picker(value, st, iconpicker.Options{
					Label: prop.Str("Icon"), Clearable: true, ClearLabel: prop.Str("Clear"),
					Catalog: func() *iconpicker.Catalog { return cat }, OnChange: func(string) { changes++ },
				})
			})
			click(t, h.Tester, ui.RolePopUpButton, "Icon")
			h.Key(0, ui.KeyDown)
			h.Key(0, ui.KeyRight)
			want := "star"
			switch method {
			case "clear", "space":
				h.Key(0, ui.KeyTab)
				if !h.Focused("Clear") {
					t.Fatal("clear not focused")
				}
				if method == "space" {
					h.KeyPress(0, ui.KeySpace)
					value.Set("star")
					h.Frame()
					h.KeyUp(0, ui.KeySpace)
					if value.Peek() != "star" || changes != 0 || !st.Open.Peek() {
						t.Fatal("held space cleared new value")
					}
					h.Key(0, ui.KeySpace)
					if changes != 1 || value.Peek() != "" {
						t.Fatal("fresh space did not clear")
					}
					return
				}
				want = ""
			case "drag":
				pt := h.MustAccessByRole(ui.RoleButton, "star").Bounds.Center()
				h.PressButton(pt, 0, 1)
				h.ReleaseButton(ui.Point{X: 1, Y: 1}, 0)
				h.Key(0, ui.KeyRight)
				want = "folder"
			}
			h.KeyPress(0, ui.KeyEnter)
			if value.Peek() != want || changes != 1 || st.Open.Peek() {
				t.Fatalf("confirmation = %q, want %q", value.Peek(), want)
			}
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyUp(0, ui.KeyEnter)
			if st.Open.Peek() {
				t.Fatal("enter repeat reopened picker")
			}
			h.Key(0, ui.KeyEnter)
			if !st.Open.Peek() {
				t.Fatal("independent enter ignored")
			}
		})
	}
}

func TestGridResizeKeepsCursorVisible(t *testing.T) {
	st := iconpicker.NewState()
	value := ui.NewSignal("")
	h := testkit.New(t, func() { iconpicker.Picker(value, st, iconpicker.Options{Label: prop.Str("Icon")}) }, testkit.WithSize(380, 530))
	click(t, h.Tester, ui.RolePopUpButton, "Icon")
	for range 5 {
		h.Key(0, ui.KeyDown)
	}
	for _, height := range []float32{530, 350, 260} {
		h.Resize(380, height)
		h.Frame()
		tile, ok := h.AccessByRole(ui.RoleButton, "sun-dim")
		if !ok || !tile.Focused || tile.Offscreen || tile.Bounds.H < 36 {
			t.Fatalf("height %g tile %+v", height, tile)
		}
	}
	h.Resize(380, 110)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if value.Peek() != "" {
		t.Fatal("confirmed without a visible grid")
	}
}

func TestCompactNoticeAndAnchorCollapse(t *testing.T) {
	st := iconpicker.NewState()
	value := ui.NewSignal("missing")
	height := ui.NewSignal(float32(32))
	h := testkit.New(t, func() {
		iconpicker.Picker(value, st, iconpicker.Options{Label: prop.Str("Icon"), UnavailableText: prop.Str("Unavailable")}).Style(s.Height(height.Get), s.MinHeight(0), s.Padding(0), s.BorderWidth(0))
	}, testkit.WithSize(380, 198))
	click(t, h.Tester, ui.RolePopUpButton, "Icon")
	if a, ok := h.AccessNamed("Unavailable"); !ok || a.Offscreen || a.Bounds.H < 12 {
		t.Errorf("notice clipped: %+v", a)
	}
	height.Set(0)
	h.Frame()
	h.Advance(5 * time.Second)
	if st.Open.Peek() || h.Timers() != 0 {
		t.Errorf("collapsed anchor open=%t timers=%d", st.Open.Peek(), h.Timers())
	}
}

func TestRejectedSpaceDoesNotSuppressEnter(t *testing.T) {
	var c *ui.Context
	state := iconpicker.NewState()
	value := ui.NewSignal("heart")
	changes := 0
	h := testkit.New(t, func() {
		c = ui.Current()
		iconpicker.Picker(value, state, iconpicker.Options{
			Label: prop.Str("Icon"), Clearable: true, ClearLabel: prop.Str("Clear"),
			OnChange: func(string) { changes++ },
		})
	})
	click(t, h.Tester, ui.RolePopUpButton, "Icon")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Clear") {
		t.Fatal("clear not focused")
	}
	h.KeyPress(0, ui.KeySpace)
	value.Set("star")
	h.Frame()
	// Dispatch Enter after the release but before its posted cleanup.
	check := sameFrame(t, h.Tester, c)
	c.Post(func() {
		check()
		if value.Peek() != "star" || changes != 0 {
			t.Fatal("stale Space cleared the replacement")
		}
		h.Key(0, ui.KeyEnter)
	})
	h.KeyRelease(0, ui.KeySpace)
	if value.Peek() != "" || changes != 1 || state.Open.Peek() {
		t.Fatal("fresh Enter was suppressed")
	}
}

func TestModifiedEnterRepeatReachesHost(t *testing.T) {
	state := iconpicker.NewState()
	value := ui.NewSignal("heart")
	var repeats int
	h := testkit.New(t, func() {
		ui.Column().OnKey(func(k ui.KeyEvent) bool {
			if k.Mods == ui.Ctrl && k.Key == ui.KeyEnter && k.Repeat {
				repeats++
				return true
			}
			return false
		}).Children(func() {
			iconpicker.Picker(value, state, iconpicker.Options{Label: prop.Str("Icon")})
		})
	})
	h.Key(0, ui.KeyTab)
	if !h.Focused("Icon") {
		t.Fatal("trigger not focused")
	}
	h.KeyPress(ui.Ctrl, ui.KeyEnter)
	h.KeyRepeat(ui.Ctrl, ui.KeyEnter)
	h.KeyRelease(ui.Ctrl, ui.KeyEnter)
	if repeats != 1 || state.Open.Peek() {
		t.Fatalf("host repeats=%d, open=%v", repeats, state.Open.Peek())
	}
}

func TestDismissReopenResetsGrid(t *testing.T) {
	cat := makeCatalog(t, iconpicker.Entry{Name: "folder"}, iconpicker.Entry{Name: "star"}, iconpicker.Entry{Name: "heart"})
	state := iconpicker.NewState()
	value := ui.NewSignal("folder")
	changes := 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyF5, func() { state.Dismiss(); value.Set("heart"); state.Open.Set(true) })
		iconpicker.Picker(value, state, iconpicker.Options{Label: prop.Str("Icon"), Catalog: func() *iconpicker.Catalog { return cat }, OnChange: func(string) { changes++ }})
	})
	click(t, h.Tester, ui.RolePopUpButton, "Icon")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyRight)
	h.Key(0, ui.KeyF5)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if !state.Open.Peek() || value.Peek() != "heart" || changes != 0 {
		t.Fatalf("search enter: value=%q changes=%d", value.Peek(), changes)
	}
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if state.Open.Peek() || value.Peek() != "heart" || changes != 0 {
		t.Fatalf("value=%q changes=%d", value.Peek(), changes)
	}
}
