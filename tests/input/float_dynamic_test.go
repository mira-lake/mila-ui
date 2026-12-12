package input_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFloatInputLiveTrailingSlots(t *testing.T) {
	value := ui.NewSignal("")
	end := ui.NewSignal[*ui.SVG](nil)
	reveal := ui.NewSignal[*ui.Signal[bool]](nil)
	visible := ui.NewSignal(false)
	size := ui.NewSignal(theme.ControlSmall)
	var editor *ui.TextInputElement
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			editor = input.FloatInput(value, input.FloatOptions{
				Label: "Secret", Password: true, ReduceMotion: true,
				EndIconFunc: end.Get, RevealFunc: reveal.Get, SizeFunc: size.Get,
			})
		})
	}, testkit.WithSize(320, 160))
	h.SetLocale("en")
	if err := h.Click("Secret"); err != nil {
		t.Fatal(err)
	}
	h.Type("abc")
	initial := editor.Bounds()
	end.Set(icons.Globe())
	h.Frame()
	withIcon := editor.Bounds()
	if withIcon.W >= initial.W {
		t.Fatalf("end icon did not reserve space: before=%v after=%v", initial, withIcon)
	}
	reveal.Set(visible)
	h.Frame()
	small := h.MustAccessByRole(ui.RoleButton, "Show password").Bounds
	both := editor.Bounds()
	if both.W >= withIcon.W || both.X+both.W >= small.X {
		t.Fatalf("reveal did not reserve space: icon=%v both=%v button=%v", withIcon, both, small)
	}
	size.Set(theme.ControlLarge)
	h.Frame()
	large := h.MustAccessByRole(ui.RoleButton, "Show password").Bounds
	if large.W <= small.W || editor.Bounds().W >= both.W || editor.Bounds().H <= both.H {
		t.Fatalf("size change missed trailing layout: small=%v/%v large=%v/%v", both, small, editor.Bounds(), large)
	}
	end.Set(nil)
	reveal.Set(nil)
	size.Set(theme.ControlSmall)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Show password"); ok || editor.Bounds() != initial || !h.Focused("Secret") {
		t.Fatalf("trailing slots did not retire cleanly: button=%v initial=%v field=%+v", ok, initial, h.MustAccessByRole(ui.RoleTextField, "Secret"))
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if value.Peek() != "" {
		t.Fatalf("slot changes lost undo: got %q", value.Peek())
	}
}

func TestFloatInputLabelRemountAndDescriptions(t *testing.T) {
	label := ui.NewSignal("ID")
	style := ui.NewSignal(input.FloatNotch)
	message, hint := ui.NewSignal(""), ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24), theme.Style(func(tok *theme.Tokens) s.Attr {
			return s.Background(tok.Surface.Canvas)
		})).Children(func() {
			input.FloatInput(ui.NewSignal("preset"), input.FloatOptions{
				LabelFunc: label.Get, StyleFunc: style.Get, ReduceMotion: true,
				ErrorFunc: message.Get, HelpFunc: hint.Get,
			})
		})
	}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceLight))
	tok := h.Tokens().Peek()
	field := h.MustAccessByRole(ui.RoleTextField, "ID")
	// Sample the top edge beyond the short label, within the longer label.
	edge := ui.Rect{X: field.Bounds.X + 72, Y: field.Bounds.Y - 1, W: 16, H: 1}
	if !inputContainsColor(h.Image(), edge, tok.Border.Control) {
		t.Fatal("missing border beyond the short label")
	}
	style.Set(input.FloatInside)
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
	style.Set(input.FloatNotch)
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
			style := ui.NewSignal(input.FloatNotch)
			h := testkit.New(t, func() {
				host := ui.Column().Style(s.Size(s.Fill), s.Padding(24), theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Background(tok.Surface.Canvas)
				}))
				if tc.rtl {
					host.Direction(ui.RightToLeft)
				}
				host.Children(func() {
					input.FloatInput(ui.NewSignal("preset"), input.FloatOptions{
						LabelFunc: label.Get, StyleFunc: style.Get, Disabled: tc.disabled, ReduceMotion: true,
					})
				})
			}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceLight))

			style.Set(input.FloatInside)
			h.Frame()
			style.Set(input.FloatNotch)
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
			}
			// This stretch of the top edge is inside only the long label's cutout.
			edge := ui.Rect{X: field.Bounds.X + 72, Y: field.Bounds.Y - 1, W: 16, H: 1}
			shoulder := edge
			shoulder.X = field.Bounds.X + field.Bounds.W - 32
			if tc.rtl {
				edge.X = field.Bounds.X + field.Bounds.W - 72 - edge.W
				shoulder.X = field.Bounds.X + 16
			}
			ring := ui.Rect{X: edge.X, Y: edge.Y - tok.Focus.Offset - tok.Focus.Width, W: edge.W, H: tok.Focus.Width}
			farRing := ring
			farRing.X = shoulder.X
			check := func(wantEdge bool, phase string) {
				t.Helper()
				img := h.Image()
				gotEdge := inputContainsColor(img, edge, border)
				gotRing := inputContainsColor(img, ring, tok.Focus.Ring)
				if gotEdge != wantEdge || gotRing != (tc.focused && wantEdge) {
					t.Errorf("%s %q: border=%v ring=%v, want border=%v ring=%v", phase, label.Peek(), gotEdge, gotRing, wantEdge, tc.focused && wantEdge)
				}
				if !inputContainsColor(img, shoulder, border) || inputContainsColor(img, farRing, tok.Focus.Ring) != tc.focused {
					t.Errorf("%s %q: incorrect border or focus ring beyond the cutout", phase, label.Peek())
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
