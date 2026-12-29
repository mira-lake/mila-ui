package floatinput_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/floatinput"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFloatInputLiveTrailingSlots(t *testing.T) {
	for _, tc := range []struct {
		name string
		size theme.ControlSize
	}{
		{"small", theme.ControlSmall},
		{"large", theme.ControlLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal("")
			end := ui.NewSignal[*ui.SVG](nil)
			visible := ui.NewSignal(false)
			var editor *ui.TextInputElement
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
					editor = floatinput.Input(value, floatinput.Options{
						Label: prop.Str("Secret"), Password: true,
						EndIcon: end.Get, Reveal: visible, Size: tc.size,
					})
				})
			}, testkit.WithSize(320, 160), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			if err := h.Click("Secret"); err != nil {
				t.Fatal(err)
			}
			h.Type("abc")
			initial := editor.Bounds()
			revealBounds := h.MustAccessByRole(ui.RoleButton, "Show password").Bounds
			if initial.X+initial.W >= revealBounds.X {
				t.Fatalf("reveal did not reserve space: editor=%v button=%v", initial, revealBounds)
			}
			end.Set(icons.Globe())
			h.Frame()
			withIcon := editor.Bounds()
			if withIcon.W >= initial.W {
				t.Fatalf("end icon did not reserve space: before=%v after=%v", initial, withIcon)
			}
			globe := h.Image()
			end.Set(icons.Mail())
			h.Frame()
			iconBand := ui.Rect{X: withIcon.X + withIcon.W, Y: withIcon.Y, W: revealBounds.X - withIcon.X - withIcon.W, H: withIcon.H}
			if editor.Bounds() != withIcon || h.MustAccessByRole(ui.RoleButton, "Show password").Bounds != revealBounds || floatDiffPixels(globe, h.Image(), iconBand) == 0 {
				t.Fatal("icon replacement did not update in place")
			}
			end.Set(nil)
			h.Frame()
			if editor.Bounds() != initial || !h.Focused("Secret") {
				t.Fatalf("trailing end icon did not retire cleanly: initial=%v field=%+v", initial, h.MustAccessByRole(ui.RoleTextField, "Secret"))
			}
			h.Key(ui.Ctrl, ui.KeyZ)
			if value.Peek() != "" {
				t.Fatalf("slot changes lost undo: got %q", value.Peek())
			}
		})
	}
}

func TestFloatInputLabelRemountAndDescriptions(t *testing.T) {
	label := ui.NewSignal("ID")
	message, hint := ui.NewSignal(""), ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24), theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Background(tok.Surface.Canvas)
		})).Children(func() {
			floatinput.Input(ui.NewSignal("preset"), floatinput.Options{
				Label: label.Get, Style: floatinput.Notch,
				Error: message.Get, Help: hint.Get,
			})
		})
	}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tok := h.Tokens().Peek()
	field := h.MustAccessByRole(ui.RoleTextField, "ID")
	// Sample the top edge beyond the short label, within the longer label.
	edge := ui.Rect{X: field.Bounds.X + 72, Y: field.Bounds.Y - 1, W: 16, H: 1}
	if !inputContainsColor(h.Image(), edge, tok.Border.Control) {
		t.Fatal("missing border beyond the short label")
	}
	message.Set("Unavailable")
	hint.Set("Choose a name")
	h.Frame()
	field = h.MustAccessByRole(ui.RoleTextField, "ID")
	if !field.Invalid || !strings.Contains(field.Description, message.Peek()) || !strings.Contains(field.Description, hint.Peek()) {
		t.Fatalf("missing live error or hint: %+v", field)
	}
	message.Set("")
	hint.Set("")
	label.Set("Workspace environment identifier")
	h.Frame()
	field = h.MustAccessByRole(ui.RoleTextField, label.Peek())
	if field.Invalid || field.Description != "" {
		t.Fatalf("retired descriptions still attached: %+v", field)
	}
	img := h.Image()
	if inputContainsColor(img, edge, tok.Border.Control) {
		t.Fatal("remounted notch did not clear the longer label")
	}
	shoulder := edge
	shoulder.X = field.Bounds.X + field.Bounds.W - 32
	if !inputContainsColor(img, shoulder, tok.Border.Control) {
		t.Fatal("remounted notch lost the far side of the border")
	}
	label.Set("")
	h.Frame()
	if !inputContainsColor(h.Image(), edge, tok.Border.Control) {
		t.Fatal("border remained open after the label was removed")
	}
}

func TestFloatInputNotchFollowsLiveText(t *testing.T) {
	const short = "ID"
	const long = "Workspace environment identifier"
	for _, tc := range []struct {
		name                   string
		focused, rtl, disabled bool
	}{
		{name: "populated"},
		{name: "focused", focused: true},
		{name: "focused-rtl", focused: true, rtl: true},
		{name: "disabled-rtl", disabled: true, rtl: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial, other := short, long
			if tc.rtl {
				initial, other = long, short
			}
			label := ui.NewSignal(initial)
			h := testkit.New(t, func() {
				host := ui.Column().Style(s.Size(s.Fill), s.Padding(24), theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Background(tok.Surface.Canvas)
				}))
				if tc.rtl {
					host.Direction(ui.RightToLeft)
				}
				host.Children(func() {
					ed := floatinput.Input(ui.NewSignal("preset"), floatinput.Options{
						Label: label.Get, Style: floatinput.Notch,
					})
					if tc.disabled {
						ed.Disabled(true)
					}
				})
			}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

			h.SettleFrames(2)
			if tc.focused {
				if err := h.Click(initial); err != nil {
					t.Fatal(err)
				}
				h.SettleFrames(2)
			}

			field := h.MustAccessByRole(ui.RoleTextField, initial)
			tok := h.Tokens().Peek()
			border := tok.Border.Control
			if tc.disabled {
				border = theme.Composite(tok.Disabled.Border, theme.Composite(tok.Disabled.Surface, tok.Surface.Canvas))
			} else if tc.focused {
				border = tok.Focus.Ring
			}
			// This stretch of the top edge is inside only the long label's cutout.
			edge := ui.Rect{X: field.Bounds.X + 72, Y: field.Bounds.Y - 1, W: 16, H: 2}
			shoulder := edge
			shoulder.X = field.Bounds.X + field.Bounds.W - 32
			if tc.rtl {
				edge.X = field.Bounds.X + field.Bounds.W - 72 - edge.W
				shoulder.X = field.Bounds.X + 16
			}
			outerRing := ui.Rect{X: shoulder.X, Y: edge.Y - tok.Focus.Offset - tok.Focus.Width, W: edge.W, H: tok.Focus.Width}
			check := func(wantEdge bool, phase string) {
				t.Helper()
				img := h.Image()
				gotEdge := inputContainsColor(img, edge, border)
				if gotEdge != wantEdge {
					t.Errorf("%s %q: border=%v, want border=%v", phase, label.Peek(), gotEdge, wantEdge)
				}
				if !inputContainsColor(img, shoulder, border) {
					t.Errorf("%s %q: missing border beyond the cutout", phase, label.Peek())
				}
				if inputContainsColor(img, outerRing, tok.Focus.Ring) {
					t.Errorf("%s %q: stray outer gap focus ring painted above single-ring notch", phase, label.Peek())
				}
			}
			check(initial == short, "initial")
			for _, next := range []string{other, initial} {
				label.Set(next)
				h.Frame()
				check(next == short, "first frame")
				h.SettleFrames(2)
				check(next == short, "settled")
				if field := h.MustAccessByRole(ui.RoleTextField, next); field.Focused != tc.focused {
					t.Fatalf("renaming the label changed focus: %+v", field)
				}
			}
		})
	}
}

func TestFloatInputPendingIcon(t *testing.T) {
	for _, slot := range []string{"leading", "trailing"} {
		t.Run(slot, func(t *testing.T) {
			var src *ui.AsyncSource[*ui.SVG]
			var editor *ui.TextInputElement
			h := testkit.New(t, func() {
				icon, supply := ui.NewAsyncSource[*ui.SVG]()
				src = supply
				opts := floatinput.Options{Label: prop.Str("Secret"), Password: true, Reveal: ui.NewSignal(false)}
				if slot == "leading" {
					opts.Icon = icon.Get
				} else {
					opts.EndIcon = icon.Get
				}
				editor = floatinput.Input(nil, opts)
			}, testkit.WithSize(320, 160))
			before := editor.Bounds()
			src.Resolve(icons.Mail())
			h.Frame()
			if after := editor.Bounds(); before.H <= 0 || after.H != before.H || after.W >= before.W {
				t.Fatalf("editor before and after icon resolution: %v -> %v", before, after)
			}
		})
	}
}

func TestFloatInputPendingIconPaint(t *testing.T) {
	for _, style := range []floatinput.Style{floatinput.Notch, floatinput.Inside} {
		for _, trailing := range []bool{false, true} {
			field := func(pending bool) *testkit.Harness {
				return testkit.New(t, func() {
					icon, _ := ui.NewAsyncSource[*ui.SVG]()
					opts := floatinput.Options{Label: prop.Str("Secret"), Style: style, Password: true, Reveal: ui.NewSignal(false)}
					if trailing {
						opts.Icon = icons.Mail
						if pending {
							opts.EndIcon = icon.Get
						}
					} else {
						opts.EndIcon = icons.Mail
						if pending {
							opts.Icon = icon.Get
						}
					}
					ui.Column().Style(s.Padding(24)).Children(func() { floatinput.Input(ui.NewSignal(""), opts) })
				}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
			}
			want, got := field(false), field(true)
			check := func(phase string) {
				if diff := testkit.DiffPixels(want.Image(), got.Image()); diff != 0 {
					t.Errorf("style=%v trailing=%t %s differs by %d pixels", style, trailing, phase, diff)
				}
			}
			check("resting border and label")
			for _, h := range []*testkit.Harness{want, got} {
				if err := h.Click("Secret"); err != nil {
					t.Fatal(err)
				}
			}
			check("focus ring and raised label")
			want.Type("abc")
			got.Type("abc")
			check("editor padding")
		}
	}
}
