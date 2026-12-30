package colorpicker_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type swatchHost struct {
	tt           *testkit.Harness
	state        *colorpicker.State
	color        *ui.Signal[s.Color]
	swatches     *ui.Signal[[]s.Color]
	max          *ui.Signal[int]
	readOnly     *ui.Signal[bool]
	disabled     *ui.Signal[bool]
	hidden       *ui.Signal[bool]
	proposals    int
	changes      int
	onOpenChange func(bool)
	reject       bool
}

func newSwatchHost(t *testing.T, swatches []s.Color) *swatchHost {
	return newSwatchHostWith(t, swatches, 420, 560, 0)
}

func newSwatchHostWith(t *testing.T, swatches []s.Color, width, height, padding float32) *swatchHost {
	h := &swatchHost{
		state:    colorpicker.NewState(true, colorpicker.FormatHex),
		color:    ui.NewSignal(s.Hex("#123456")),
		swatches: ui.NewSignalFunc(slices.Clone(swatches), slices.Equal),
		max:      ui.NewSignal(0),
		readOnly: ui.NewSignal(false),
		disabled: ui.NewSignal(false),
		hidden:   ui.NewSignal(false),
	}
	h.tt = testkit.New(t, func() {
		col := ui.Column().Style(s.Width(s.Fill)).Disabled(h.disabled).Hidden(h.hidden)
		if padding > 0 {
			col.Style(s.Padding(padding))
		}
		col.Children(func() {
			ui.DynamicOn(h.max.Get, func(maxN int) {
				colorpicker.ColorPicker(h.state, h.color, colorpicker.Options{
					Label:       prop.Str("Accent"),
					ReadOnly:    h.readOnly.Get,
					Swatches:    h.swatches.Get,
					MaxSwatches: maxN,
					OnChange:    func(s.Color) { h.changes++ },
					OnOpenChange: func(open bool) {
						if h.onOpenChange != nil {
							h.onOpenChange(open)
						}
					},
					OnSwatchesChange: func(next []s.Color) {
						h.proposals++
						if !h.reject {
							h.swatches.Set(next)
						}
					},
				})
			})
		})
	}, testkit.WithSize(width, height), testkit.WithReduceMotion(true))
	h.tt.SetLocale("en")
	h.tt.Frame()
	return h
}

func swatchCenter(t *testing.T, tt *testkit.Harness, col s.Color, ordinal int) ui.Point {
	t.Helper()
	name := "Select swatch " + colorpicker.FormatColor(col, colorpicker.FormatHex)
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleButton && node.Name == name {
			if ordinal == 0 {
				b := node.Bounds
				return ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
			}
			ordinal--
		}
	}
	t.Fatalf("missing swatch occurrence for %v", col)
	return ui.Point{}
}

func TestSwatchCommandsResolveTheCurrentOccurrence(t *testing.T) {
	r, g, b, y := s.Hex("#FF0000"), s.Hex("#00FF00"), s.Hex("#0000FF"), s.Hex("#FFFF00")
	reordered := []s.Color{g, y, g, b, r}
	short := []s.Color{r, g}
	for _, tc := range []struct {
		name, menu    string
		mods          ui.Modifiers
		key           ui.Key
		rtl           bool
		host, want    []s.Color
		wantProposals int
	}{
		{name: "delete", key: ui.KeyDelete, host: reordered, want: []s.Color{g, y, b, r}, wantProposals: 1},
		{name: "backspace-missing", key: ui.KeyBackspace, host: short, want: short},
		{name: "earlier", mods: ui.Alt, key: ui.KeyLeft, host: reordered, want: []s.Color{g, g, y, b, r}, wantProposals: 1},
		{name: "later-rtl", mods: ui.Alt, key: ui.KeyLeft, rtl: true, host: reordered, want: []s.Color{g, y, b, g, r}, wantProposals: 1},
		{name: "menu-remove", menu: "Remove swatch", host: reordered, want: []s.Color{g, y, b, r}, wantProposals: 1},
		{name: "menu-earlier", menu: "Move earlier", host: reordered, want: []s.Color{g, g, y, b, r}, wantProposals: 1},
		{name: "menu-later", menu: "Move later", host: reordered, want: []s.Color{g, y, b, g, r}, wantProposals: 1},
		{name: "menu-missing", menu: "Remove swatch", host: short, want: short},
		{name: "menu-at-new-end", menu: "Move later", host: []s.Color{g, b, g}, want: []s.Color{g, b, g}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newSwatchHost(t, []s.Color{r, g, b, g, y})
			if tc.rtl {
				h.tt.SetDirection(ui.RightToLeft)
			}
			pt := swatchCenter(t, h.tt, g, 1)
			if tc.menu != "" {
				h.tt.RightClickAt(pt)
				item := pickerPart(t, h.tt, ui.RoleMenuItem, tc.menu).Bounds
				itemPt := ui.Point{X: item.X + item.W/2, Y: item.Y + item.H/2}
				h.tt.Press(itemPt, 0)
				h.swatches.Set(slices.Clone(tc.host))
				h.tt.Release(itemPt)
			} else {
				h.tt.ClickAt(pt)
				h.swatches.Set(slices.Clone(tc.host))
				h.tt.Key(tc.mods, tc.key)
			}
			if !h.state.Open() || h.proposals != tc.wantProposals || !slices.Equal(h.swatches.Peek(), tc.want) {
				t.Fatalf("open=%t proposals=%d order=%v, want open with %d proposals and %v", h.state.Open(), h.proposals, h.swatches.Peek(), tc.wantProposals, tc.want)
			}
		})
	}
}

func TestSwatchClickAndAddReadReplacementList(t *testing.T) {
	r, g, b := s.Hex("#FF0000"), s.Hex("#00FF00"), s.Hex("#0000FF")
	h := newSwatchHost(t, []s.Color{r, g})
	pt := swatchCenter(t, h.tt, g, 0)
	h.tt.Press(pt, 0)
	h.swatches.Set([]s.Color{b})
	h.tt.Release(pt)
	if h.color.Peek() != s.Hex("#123456") || h.changes != 0 {
		t.Fatalf("removed swatch selected: color=%v changes=%d", h.color.Peek(), h.changes)
	}

	add := pickerPart(t, h.tt, ui.RoleButton, "Save current color").Bounds
	addPt := ui.Point{X: add.X + add.W/2, Y: add.Y + add.H/2}
	h.tt.Press(addPt, 0)
	h.color.Set(g)
	h.swatches.Set([]s.Color{r})
	h.tt.Release(addPt)
	if h.proposals != 1 || !slices.Equal(h.swatches.Peek(), []s.Color{r, g}) {
		t.Fatalf("add after replacement: proposals=%d order=%v", h.proposals, h.swatches.Peek())
	}
	add = pickerPart(t, h.tt, ui.RoleButton, "Save current color").Bounds
	addPt = ui.Point{X: add.X + add.W/2, Y: add.Y + add.H/2}
	h.tt.Press(addPt, 0)
	h.max.Set(len(h.swatches.Peek()))
	h.tt.Release(addPt)
	if h.proposals != 1 || !slices.Equal(h.swatches.Peek(), []s.Color{r, g}) {
		t.Fatalf("add at current limit: proposals=%d order=%v", h.proposals, h.swatches.Peek())
	}
}

func TestSwatchDragStopsAtScrollViewport(t *testing.T) {
	palette := make([]s.Color, 160)
	for i := range palette {
		palette[i] = s.RGB(uint8(i), 32, 64)
	}
	h := newSwatchHostWith(t, palette, 640, 550, 120)
	h.max.Set(len(palette))
	tt := h.tt
	tt.SettleFrames(2)
	popup := tt.MustAccessByRole(ui.RolePopup, "Accent").Bounds
	tt.Scroll(popup.Center(), 0, 950)
	tt.SettleFrames(2)
	p := swatchCenter(t, tt, palette[144], 0)
	if !popup.Contains(p) || popup.Y < 60 {
		t.Fatalf("expected visible tile and room above popup: point=%v popup=%v", p, popup)
	}
	tt.Press(p, 0)
	for p.Y -= 8; p.Y >= popup.Y; p.Y -= 8 {
		tt.MoveTo(p)
	}
	before := slices.Clone(h.swatches.Peek())
	if h.proposals == 0 || before[144] == palette[144] {
		t.Fatal("visible drag did not reorder")
	}
	calls := h.proposals
	for ; p.Y >= 8; p.Y -= 8 {
		tt.MoveTo(p)
	}
	if calls != h.proposals || !slices.Equal(before, h.swatches.Peek()) {
		t.Fatalf("drag above popup proposed %d extra moves", h.proposals-calls)
	}
	p.Y = popup.Center().Y
	tt.MoveTo(p)
	tt.Release(p)
	if h.proposals == calls {
		t.Fatal("drag did not resume on re-entry")
	}
}

func TestSwatchDragResolvesBothEndsAfterHostEdit(t *testing.T) {
	r, g, b := s.Hex("#FF0000"), s.Hex("#00FF00"), s.Hex("#0000FF")
	for _, tc := range []struct {
		name          string
		host, want    []s.Color
		wantProposals int
	}{
		{"reordered", []s.Color{r, b, g}, []s.Color{b, g, r}, 1},
		{"source-removed", []s.Color{g, b}, []s.Color{g, b}, 0},
		{"destination-removed", []s.Color{r, b}, []s.Color{r, b}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newSwatchHost(t, []s.Color{r, g, b})
			srcPt := swatchCenter(t, h.tt, r, 0)
			destPt := swatchCenter(t, h.tt, g, 0)
			h.tt.Press(srcPt, 0)
			h.swatches.Set(slices.Clone(tc.host))
			h.tt.MoveTo(ui.Point{X: destPt.X, Y: srcPt.Y})
			h.tt.Release(ui.Point{X: destPt.X, Y: srcPt.Y})
			if h.proposals != tc.wantProposals || !slices.Equal(h.swatches.Peek(), tc.want) {
				t.Fatalf("drag: proposals=%d order=%v, want %d and %v", h.proposals, h.swatches.Peek(), tc.wantProposals, tc.want)
			}
		})
	}
}

func TestDragContinuesWithMovedDuplicate(t *testing.T) {
	g, r, b, y := s.Hex("#00FF00"), s.Hex("#FF0000"), s.Hex("#0000FF"), s.Hex("#FFFF00")
	h := newSwatchHost(t, []s.Color{g, r, g, b, y})
	srcPt := swatchCenter(t, h.tt, g, 0)
	dropPt := swatchCenter(t, h.tt, b, 0)
	endPt := swatchCenter(t, h.tt, y, 0)
	h.tt.Press(srcPt, 0)
	h.tt.MoveTo(ui.Point{X: dropPt.X, Y: srcPt.Y})
	if want := []s.Color{r, g, b, g, y}; !slices.Equal(h.swatches.Peek(), want) {
		t.Fatalf("first move: order=%v, want %v", h.swatches.Peek(), want)
	}
	h.tt.MoveTo(ui.Point{X: endPt.X, Y: srcPt.Y})
	h.tt.Release(ui.Point{X: endPt.X, Y: srcPt.Y})
	if want := []s.Color{r, g, b, y, g}; !slices.Equal(h.swatches.Peek(), want) {
		t.Fatalf("continuing drag: order=%v, want %v", h.swatches.Peek(), want)
	}
}

func TestSwatchCommandsRetireWhenOwnerBecomesUnavailable(t *testing.T) {
	r, g := s.Hex("#FF0000"), s.Hex("#00FF00")
	for _, mode := range []string{"read-only", "ancestor-disabled", "route-hidden", "window-hidden", "reopened"} {
		for _, inputKind := range []string{"select", "add", "remove", "move", "drop"} {
			t.Run(mode+"/"+inputKind, func(t *testing.T) {
				h := newSwatchHost(t, []s.Color{r, g})
				pt := swatchCenter(t, h.tt, r, 0)
				if inputKind == "add" {
					box := pickerPart(t, h.tt, ui.RoleButton, "Save current color").Bounds
					pt = ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}
				}
				var dest ui.Point
				if inputKind == "drop" {
					dest = swatchCenter(t, h.tt, g, 0)
				}
				switch inputKind {
				case "select", "add", "drop":
					h.tt.Press(pt, 0)
				case "remove", "move":
					h.tt.ClickAt(pt)
				}
				initial, changes := h.color.Peek(), h.changes

				switch mode {
				case "read-only":
					h.readOnly.Set(true)
				case "ancestor-disabled":
					h.disabled.Set(true)
				case "route-hidden":
					h.hidden.Set(true)
				case "window-hidden":
					h.tt.SetWindowHidden(true)
				case "reopened":
					h.onOpenChange = func(open bool) {
						if !open {
							h.state.SetOpen(true)
						}
					}
					h.state.SetOpen(false)
				}

				switch inputKind {
				case "select", "add":
					h.tt.Release(pt)
				case "remove":
					h.tt.Key(0, ui.KeyDelete)
				case "move":
					h.tt.Key(ui.Alt, ui.KeyRight)
				case "drop":
					h.tt.MoveTo(ui.Point{X: dest.X, Y: pt.Y})
					h.tt.Release(ui.Point{X: dest.X, Y: pt.Y})
				}
				if mode == "window-hidden" {
					h.tt.SetWindowHidden(false)
				}
				if mode == "reopened" && !h.state.Open() {
					t.Fatal("host did not reopen the panel")
				}
				h.readOnly.Set(false)
				h.disabled.Set(false)
				h.hidden.Set(false)
				h.state.SetOpen(true)
				h.tt.Frame()
				h.tt.Frame()
				if h.color.Peek() != initial || h.changes != changes || h.proposals != 0 || !slices.Equal(h.swatches.Peek(), []s.Color{r, g}) || h.tt.Focused("Select swatch #00FF00") {
					t.Fatalf("retired %s: color=%v changes=%d proposals=%d swatches=%v", inputKind, h.color.Peek(), h.changes, h.proposals, h.swatches.Peek())
				}
				if err := h.tt.Click("Select swatch #00FF00"); err != nil {
					t.Fatal(err)
				}
				if h.color.Peek() != g || h.changes != changes+1 {
					t.Fatalf("fresh selection: color=%v changes=%d", h.color.Peek(), h.changes)
				}
			})
		}
	}
}

func TestRemovingOnlySwatchMovesFocusAfterAdoption(t *testing.T) {
	for _, accept := range []bool{true, false} {
		h := newSwatchHost(t, []s.Color{s.Hex("#FF0000")})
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

func TestSwatchCrossSlotDragNeverBouncesFocusThroughThirdNode(t *testing.T) {
	r, g, b := s.Hex("#FF0000"), s.Hex("#00FF00"), s.Hex("#0000FF")
	st := colorpicker.NewState(true, colorpicker.FormatHex)
	col := ui.NewSignal(s.Hex("#123456"))
	swatches := ui.NewSignalFunc([]s.Color{r, g, b}, slices.Equal)
	var outsideFocusEvents int
	var triggerFocusEvents int

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			trig := colorpicker.ColorPicker(st, col, colorpicker.Options{
				Label:            prop.Str("Accent"),
				Swatches:         swatches.Get,
				OnSwatchesChange: swatches.Set,
			})
			trig.OnFocus(func(focused bool) {
				if focused {
					triggerFocusEvents++
				}
			})
			outside := ui.ButtonBase().Label("Outside").Style(s.Width(64), s.Height(32))
			outside.OnFocus(func(focused bool) {
				if focused {
					outsideFocusEvents++
				}
			})
		})
	}, testkit.WithSize(420, 620), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	if err := tt.Focus("Select swatch #FF0000"); err != nil {
		t.Fatal(err)
	}
	triggerFocusEvents = 0
	outsideFocusEvents = 0

	first := pickerPart(t, tt, ui.RoleButton, "Select swatch #FF0000")
	second := pickerPart(t, tt, ui.RoleButton, "Select swatch #00FF00")
	from := ui.Point{X: first.Bounds.X + first.Bounds.W/2, Y: first.Bounds.Y + first.Bounds.H/2}
	to := ui.Point{X: second.Bounds.X + second.Bounds.W/2, Y: second.Bounds.Y + second.Bounds.H/2}

	tt.Press(from, 0)
	tt.MoveTo(to)
	tt.Release(to)

	if !slices.Equal(swatches.Peek(), []s.Color{g, r, b}) {
		t.Fatalf("swatch cross-slot drag order = %v, want [%v %v %v]", swatches.Peek(), g, r, b)
	}
	if triggerFocusEvents != 0 || outsideFocusEvents != 0 {
		t.Fatalf("swatch drag bounced focus through third node: trigger=%d outside=%d", triggerFocusEvents, outsideFocusEvents)
	}
	if !tt.Focused("Select swatch #FF0000") {
		t.Fatal("dragged swatch lost focus during cross-slot drag")
	}
}

func TestCancelledSwatchDragDoesNotSwallowNextKeyboardActivation(t *testing.T) {
	for _, cancelMode := range []string{"cancel-press", "sibling-secondary-press"} {
		t.Run(cancelMode, func(t *testing.T) {
			r, g := s.Hex("#FF0000"), s.Hex("#00FF00")
			h := newSwatchHost(t, []s.Color{r, g})
			h.reject = true

			first := pickerPart(t, h.tt, ui.RoleButton, "Select swatch #FF0000")
			second := pickerPart(t, h.tt, ui.RoleButton, "Select swatch #00FF00")
			from := ui.Point{X: first.Bounds.X + first.Bounds.W/2, Y: first.Bounds.Y + first.Bounds.H/2}
			to := ui.Point{X: second.Bounds.X + second.Bounds.W/2, Y: second.Bounds.Y + second.Bounds.H/2}

			h.tt.Press(from, 0)
			h.tt.MoveTo(to)

			switch cancelMode {
			case "cancel-press":
				h.tt.CancelPress()
			case "sibling-secondary-press":
				hue, ok := h.tt.AccessByRole(ui.RoleSlider, "Hue")
				if !ok {
					t.Fatal("missing Hue slider inside popover")
				}
				huePt := ui.Point{X: hue.Bounds.X + hue.Bounds.W/2, Y: hue.Bounds.Y + hue.Bounds.H/2}
				h.tt.PressButton(huePt, 2, 1)
				h.tt.Release(huePt)
				h.tt.ReleaseButton(huePt, 2)
			}

			if h.color.Peek() != s.Hex("#123456") || h.changes != 0 {
				t.Fatalf("cancelled drag unexpectedly changed color: %v changes=%d", h.color.Peek(), h.changes)
			}
			if !h.state.Open() {
				t.Fatal("popover closed during swatch drag cancel")
			}

			// First keyboard activation on the original swatch must select it immediately.
			if err := h.tt.Focus("Select swatch #FF0000"); err != nil {
				t.Fatal(err)
			}
			key := ui.KeyEnter
			if cancelMode == "sibling-secondary-press" {
				key = ui.KeySpace
			}
			h.tt.Key(0, key)
			if h.color.Peek() != r || h.changes != 1 {
				t.Fatalf("%s: first keyboard activation after cancelled drag was swallowed: col=%v changes=%d",
					cancelMode, h.color.Peek(), h.changes)
			}
		})
	}
}

func TestSwatchKeyboardMenuReturnsFocus(t *testing.T) {
	r, g, b := s.Hex("#FF0000"), s.Hex("#00FF00"), s.Hex("#0000FF")
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		h := newSwatchHost(t, []s.Color{r, g, b})
		const name = "Select swatch #00FF00"
		h.tt.MustFocus(name)
		h.tt.Key(ui.Shift, ui.KeyF10)
		h.tt.Key(0, ui.KeyHome)
		if !h.tt.Focused("Move earlier") {
			t.Fatal("Home did not focus first menu item")
		}
		h.tt.Key(0, key)
		h.tt.SettleFrames(3)
		if h.proposals != 1 || !slices.Equal(h.swatches.Peek(), []s.Color{g, r, b}) {
			t.Errorf("%v: proposals=%d order=%v", key, h.proposals, h.swatches.Peek())
		}
		if _, ok := h.tt.AccessByRole(ui.RoleMenuItem, "Move earlier"); ok || !h.tt.Focused(name) {
			t.Errorf("%v: menu did not close and return focus", key)
		}
	}
}

func TestSwatchMenuRowSurface(t *testing.T) {
	g := s.Hex("#00ff00")
	h := newSwatchHost(t, []s.Color{g, s.Hex("#ff0000"), g})
	tt := h.tt
	tt.SetMode(theme.AppearanceDark)
	tt.Frame()
	tt.RightClickAt(swatchCenter(t, tt, g, 1))
	row := pickerPart(t, tt, ui.RoleMenuItem, "Move earlier").Bounds
	tt.MoveTo(row.Center())
	for _, pressed := range []bool{false, true} {
		if pressed {
			tt.Press(row.Center(), 0)
		}
		bg := tt.Image().RGBAAt(int(row.X+6), int(row.Center().Y))
		if want := tt.Tokens().Peek().MenuRowSurface(false, true, pressed); !testkit.ColorNear(bg, want) {
			t.Errorf("pressed=%v: got %v, want %v", pressed, bg, want)
		}
	}
	tt.CancelPress()
}

func TestSwatchEdgeDrag(t *testing.T) {
	for _, tc := range []struct {
		size, start, end int
		x, y             float32
	}{{7, 0, 6, 0, -18}, {7, 0, 6, 0, 18}, {7, 6, 0, -18, 0}, {8, 0, 7, 19, 0}} {
		palette := make([]s.Color, tc.size)
		for i := range palette {
			palette[i] = s.RGB(uint8(i), 32, 64)
		}
		h := newSwatchHost(t, palette)
		h.max.Set(tc.size)
		h.tt.SettleFrames(2)
		a, b := swatchCenter(t, h.tt, palette[tc.start], 0), swatchCenter(t, h.tt, palette[tc.end], 0)
		b.X += tc.x
		b.Y += tc.y
		h.tt.Press(a, 0)
		h.tt.MoveTo(b)
		h.tt.Release(b)
		if got := slices.Index(h.swatches.Peek(), palette[tc.start]); got != tc.end {
			t.Errorf("drag %v -> %v moved to %d, want %d", a, b, got, tc.end)
		}
	}
}
