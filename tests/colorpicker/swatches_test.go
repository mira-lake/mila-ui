package colorpicker_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
)

type swatchHost struct {
	tt                                 *ui.Tester
	state                              colorpicker.State
	color                              ui.Color
	swatches                           []ui.Color
	max                                int
	proposals                          int
	changes                            int
	beforeBuild, afterBuild            func()
	onOpenChange                       func(bool)
	readOnly, disabled, hidden, reject bool
}

func newSwatchHost(swatches []ui.Color) *swatchHost {
	h := &swatchHost{swatches: swatches, color: ui.Hex("#123456")}
	h.state.Open = true
	h.tt = ui.NewTester(func(c *ui.Context) {
		if change := h.beforeBuild; change != nil {
			h.beforeBuild = nil
			change()
		}
		ui.Column(c).FillWidth().Disabled(h.disabled).Hidden(h.hidden).Children(func() {
			colorpicker.ColorPicker(c, &h.state, &h.color, colorpicker.Options{
				ReadOnly: h.readOnly,
				Swatches: h.swatches, MaxSwatches: h.max, ReduceMotion: true,
				OnChange:     func(ui.Color) { h.changes++ },
				OnOpenChange: h.onOpenChange,
				OnSwatchesChange: func(next []ui.Color) {
					h.proposals++
					if !h.reject {
						h.swatches = next
					}
				},
			})
		})
		if change := h.afterBuild; change != nil {
			h.afterBuild = nil
			change()
		}
	}, 420, 560)
	h.tt.SetLocale("en")
	return h
}

func swatchCenter(t *testing.T, tt *ui.Tester, color ui.Color, ordinal int) (float32, float32) {
	t.Helper()
	name := "Select swatch " + colorpicker.FormatColor(color, colorpicker.FormatHex)
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleButton && node.Name == name {
			if ordinal == 0 {
				b := node.Bounds
				return b.X + b.W/2, b.Y + b.H/2
			}
			ordinal--
		}
	}
	t.Fatalf("missing swatch occurrence for %v", color)
	return 0, 0
}

func TestSwatchCommandsResolveTheCurrentOccurrence(t *testing.T) {
	r, g, b, y := ui.Hex("#FF0000"), ui.Hex("#00FF00"), ui.Hex("#0000FF"), ui.Hex("#FFFF00")
	reordered := []ui.Color{g, y, g, b, r}
	short := []ui.Color{r, g}
	for _, tc := range []struct {
		name, menu    string
		mods          ui.Modifiers
		key           ui.Key
		rtl           bool
		host, want    []ui.Color
		wantProposals int
	}{
		{name: "delete", key: ui.KeyDelete, host: reordered, want: []ui.Color{g, y, b, r}, wantProposals: 1},
		{name: "backspace-missing", key: ui.KeyBackspace, host: short, want: short},
		{name: "earlier", mods: ui.Alt, key: ui.KeyLeft, host: reordered, want: []ui.Color{g, g, y, b, r}, wantProposals: 1},
		{name: "later-rtl", mods: ui.Alt, key: ui.KeyLeft, rtl: true, host: reordered, want: []ui.Color{g, y, b, g, r}, wantProposals: 1},
		{name: "menu-remove", menu: "Remove swatch", host: reordered, want: []ui.Color{g, y, b, r}, wantProposals: 1},
		{name: "menu-earlier", menu: "Move earlier", host: reordered, want: []ui.Color{g, g, y, b, r}, wantProposals: 1},
		{name: "menu-later", menu: "Move later", host: reordered, want: []ui.Color{g, y, b, g, r}, wantProposals: 1},
		{name: "menu-missing", menu: "Remove swatch", host: short, want: short},
		{name: "menu-at-new-end", menu: "Move later", host: []ui.Color{g, b, g}, want: []ui.Color{g, b, g}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newSwatchHost([]ui.Color{r, g, b, g, y})
			if tc.rtl {
				h.tt.SetDirection(ui.RightToLeft)
			}
			x, y := swatchCenter(t, h.tt, g, 1)
			change := func() {
				h.swatches = h.swatches[:len(tc.host)]
				copy(h.swatches, tc.host)
			}
			if tc.menu != "" {
				h.tt.RightClickAt(x, y)
				item := pickerPart(t, h.tt, ui.RoleMenuItem, tc.menu).Bounds
				x, y = item.X+item.W/2, item.Y+item.H/2
				h.tt.Press(x, y)
				h.afterBuild = change
				h.tt.Release(x, y)
			} else {
				h.tt.ClickAt(x, y)
				h.afterBuild = change
				h.tt.Key(tc.mods, tc.key)
			}
			if !h.state.Open || h.proposals != tc.wantProposals || !slices.Equal(h.swatches, tc.want) {
				t.Fatalf("open=%t proposals=%d order=%v, want open with %d proposals and %v", h.state.Open, h.proposals, h.swatches, tc.wantProposals, tc.want)
			}
		})
	}
}

func TestSwatchClickAndAddReadReplacementList(t *testing.T) {
	r, g, b := ui.Hex("#FF0000"), ui.Hex("#00FF00"), ui.Hex("#0000FF")
	h := newSwatchHost([]ui.Color{r, g})
	x, y := swatchCenter(t, h.tt, g, 0)
	h.tt.Press(x, y)
	h.afterBuild = func() { h.swatches = []ui.Color{b} }
	h.tt.Release(x, y)
	if h.color != ui.Hex("#123456") || h.changes != 0 {
		t.Fatalf("removed swatch selected: color=%v changes=%d", h.color, h.changes)
	}

	add := pickerPart(t, h.tt, ui.RoleButton, "Save current color").Bounds
	x, y = add.X+add.W/2, add.Y+add.H/2
	h.tt.Press(x, y)
	h.afterBuild = func() {
		h.color = g
		h.swatches = []ui.Color{r}
	}
	h.tt.Release(x, y)
	if h.proposals != 1 || !slices.Equal(h.swatches, []ui.Color{r, g}) {
		t.Fatalf("add after replacement: proposals=%d order=%v", h.proposals, h.swatches)
	}
	add = pickerPart(t, h.tt, ui.RoleButton, "Save current color").Bounds
	x, y = add.X+add.W/2, add.Y+add.H/2
	h.tt.Press(x, y)
	h.afterBuild = func() { h.max = len(h.swatches) }
	h.tt.Release(x, y)
	if h.proposals != 1 || !slices.Equal(h.swatches, []ui.Color{r, g}) {
		t.Fatalf("add at current limit: proposals=%d order=%v", h.proposals, h.swatches)
	}
}

func TestSwatchDragResolvesBothEndsAfterHostEdit(t *testing.T) {
	r, g, b := ui.Hex("#FF0000"), ui.Hex("#00FF00"), ui.Hex("#0000FF")
	for _, tc := range []struct {
		name          string
		host, want    []ui.Color
		wantProposals int
	}{
		{"reordered", []ui.Color{r, b, g}, []ui.Color{b, g, r}, 1},
		{"source-removed", []ui.Color{g, b}, []ui.Color{g, b}, 0},
		{"destination-removed", []ui.Color{r, b}, []ui.Color{r, b}, 0},
	} {
		for _, timing := range []string{"before-move", "after-build"} {
			t.Run(tc.name+"/"+timing, func(t *testing.T) {
				h := newSwatchHost([]ui.Color{r, g, b})
				x, y := swatchCenter(t, h.tt, r, 0)
				dest, _ := swatchCenter(t, h.tt, g, 0)
				h.tt.Press(x, y)
				replace := func() { h.swatches = tc.host }
				if timing == "before-move" {
					replace()
				} else {
					h.afterBuild = replace
				}
				h.tt.Move(dest, y)
				h.tt.Release(dest, y)
				if h.proposals != tc.wantProposals || !slices.Equal(h.swatches, tc.want) {
					t.Fatalf("drag: proposals=%d order=%v, want %d and %v", h.proposals, h.swatches, tc.wantProposals, tc.want)
				}
			})
		}
	}
}

func TestDragContinuesWithMovedDuplicate(t *testing.T) {
	g, r, b, y := ui.Hex("#00FF00"), ui.Hex("#FF0000"), ui.Hex("#0000FF"), ui.Hex("#FFFF00")
	h := newSwatchHost([]ui.Color{g, r, g, b, y})
	x, py := swatchCenter(t, h.tt, g, 0)
	drop, _ := swatchCenter(t, h.tt, b, 0)
	end, _ := swatchCenter(t, h.tt, y, 0)
	h.tt.Press(x, py)
	h.tt.Move(drop, py)
	if want := []ui.Color{r, g, b, g, y}; !slices.Equal(h.swatches, want) {
		t.Fatalf("first move: order=%v, want %v", h.swatches, want)
	}
	h.tt.Move(end, py)
	h.tt.Release(end, py)
	if want := []ui.Color{r, g, b, y, g}; !slices.Equal(h.swatches, want) {
		t.Fatalf("continuing drag: order=%v, want %v", h.swatches, want)
	}
}

func TestSwatchActionPreservesLaterHostReplacement(t *testing.T) {
	r, g, b := ui.Hex("#FF0000"), ui.Hex("#00FF00"), ui.Hex("#0000FF")
	h := newSwatchHost([]ui.Color{r, g, b})
	x, y := swatchCenter(t, h.tt, g, 0)
	h.tt.ClickAt(x, y)
	h.afterBuild = func() {
		h.swatches = []ui.Color{b, g, r}
		h.afterBuild = func() { h.swatches = []ui.Color{r} }
	}
	h.tt.Key(0, ui.KeyDelete)
	if !slices.Equal(h.swatches, []ui.Color{r}) {
		t.Fatalf("pending deletion overwrote the host's subsequent replacement: %v", h.swatches)
	}
}

func TestSwatchCommandsRetireWhenOwnerBecomesUnavailable(t *testing.T) {
	r, g := ui.Hex("#FF0000"), ui.Hex("#00FF00")
	for _, mode := range []string{"read-only", "ancestor-disabled", "route-hidden", "window-hidden", "reopened"} {
		for _, input := range []string{"select", "add", "remove", "move", "drop"} {
			t.Run(mode+"/"+input, func(t *testing.T) {
				h := newSwatchHost([]ui.Color{r, g})
				x, y := swatchCenter(t, h.tt, r, 0)
				if input == "add" {
					box := pickerPart(t, h.tt, ui.RoleButton, "Save current color").Bounds
					x, y = box.X+box.W/2, box.Y+box.H/2
				}
				switch input {
				case "select", "add", "drop":
					h.tt.Press(x, y)
				case "remove", "move":
					h.tt.ClickAt(x, y)
				}
				initial, changes := h.color, h.changes
				h.afterBuild = func() {
					h.beforeBuild = func() {
						switch mode {
						case "read-only":
							h.readOnly = true
						case "ancestor-disabled":
							h.disabled = true
						case "route-hidden":
							h.hidden = true
						case "window-hidden":
							h.tt.SetWindowHidden(true)
						case "reopened":
							h.onOpenChange = func(open bool) {
								if !open {
									h.state.Open = true
								}
							}
							h.state.Open = false
						}
					}
				}
				switch input {
				case "select", "add":
					h.tt.Release(x, y)
				case "remove":
					h.tt.Key(0, ui.KeyDelete)
				case "move":
					h.tt.Key(ui.Alt, ui.KeyRight)
				case "drop":
					dest, _ := swatchCenter(t, h.tt, g, 0)
					h.tt.Move(dest, y)
					h.tt.Release(dest, y)
				}
				if mode == "window-hidden" {
					h.tt.SetWindowHidden(false)
				}
				if mode == "reopened" && !h.state.Open {
					t.Fatal("host did not reopen the panel")
				}
				h.readOnly, h.disabled, h.hidden = false, false, false
				h.state.Open = true
				h.tt.Frame()
				if h.color != initial || h.changes != changes || h.proposals != 0 || !slices.Equal(h.swatches, []ui.Color{r, g}) || h.tt.Focused("Select swatch #00FF00") {
					t.Fatalf("retired %s: color=%v changes=%d proposals=%d swatches=%v", input, h.color, h.changes, h.proposals, h.swatches)
				}
				if err := h.tt.Click("Select swatch #00FF00"); err != nil {
					t.Fatal(err)
				}
				if h.color != g || h.changes != changes+1 {
					t.Fatalf("fresh selection: color=%v changes=%d", h.color, h.changes)
				}
			})
		}
	}
}

func TestRemovingOnlySwatchMovesFocusAfterAdoption(t *testing.T) {
	for _, accept := range []bool{true, false} {
		h := newSwatchHost([]ui.Color{ui.Hex("#FF0000")})
		h.reject = !accept
		if err := h.tt.Click("Select swatch #FF0000"); err != nil {
			t.Fatal(err)
		}
		h.tt.Key(0, ui.KeyBackspace)
		if h.proposals != 1 || h.tt.Focused("Save current color") != accept || h.tt.Focused("Select swatch #FF0000") == accept {
			t.Fatalf("accept=%t: proposals=%d add focused=%t", accept, h.proposals, h.tt.Focused("Save current color"))
		}
	}
}
