package input_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSelectInputFitsChoicesWithoutMovingEditor(t *testing.T) {
	english := []string{"Zhejiang", "Jiangsu", "Shanghai"}
	for _, tc := range []struct {
		name    string
		base    float32
		size    theme.ControlSize
		face    input.Appearance
		choices []string
	}{
		{"default", 0, theme.ControlMedium, input.Outlined, english},
		{"large", theme.BaseSizeMax, theme.ControlMedium, input.Outlined, english},
		{"large-cjk", theme.BaseSizeMax, theme.ControlMedium, input.Outlined, []string{"浙江", "江苏", "上海"}},
		{"small-borderless", theme.BaseSizeMin, theme.ControlSmall, input.Borderless, english},
		{"compact", theme.BaseSizeMin, theme.ControlCompact, input.Outlined, english},
		{"mini", theme.BaseSizeMax, theme.ControlMini, input.Outlined, english},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := ui.NewSignal(tc.choices[0])
			address := ui.NewSignal("")
			heading := ui.NewSignal(false)
			var cut ui.Reader[bool]
			var editor *ui.TextInputElement
			reads := 0
			scope := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{
				Typography: theme.TypographyOptions{BaseSize: tc.base},
			}).Theme)
			h := testkit.New(t, func() {
				outerFont := s.FontSize(theme.TokensOf().Peek().Typography.Heading)
				// The trigger is the only single-line label in this subtree.
				cut = ui.Themed(scope).Style(s.Width(420), s.When(heading, outerFont)).Children(func() {
					editor = input.SelectInput(selected, address, input.SelectInputOptions{
						SelectLabel: prop.Str("Province"),
						Choices: func() []string {
							reads++
							return tc.choices
						},
						Input: input.Options{Label: prop.Str("Address"), Size: tc.size, Appearance: tc.face},
					})
				}).Truncated()
			}, testkit.WithSize(480, 260))

			choice := h.MustFindAccess("Province").Bounds
			field := editor.Bounds()
			if choice.Y != field.Y || choice.H != field.H {
				t.Fatalf("trigger and editor are not aligned: %+v / %+v", choice, field)
			}
			check := func(want string) {
				t.Helper()
				got := h.MustFindAccess("Province")
				if selected.Peek() != want || got.Value != want || got.Expanded || cut.Peek() {
					t.Errorf("choice %q: selected=%q value=%q expanded=%v truncated=%v bounds=%+v",
						want, selected.Peek(), got.Value, got.Expanded, cut.Peek(), got.Bounds)
				}
				if got.Bounds != choice || !editor.Valid() || editor.Bounds() != field {
					t.Fatalf("choice/editor moved from %+v/%+v to %+v/%+v", choice, field, got.Bounds, editor.Bounds())
				}
			}
			check(tc.choices[0])
			before := h.SnapshotRGBA()
			heading.Set(true)
			h.Frame()
			if diff := testkit.DiffPixels(before, h.Image()); diff != 0 {
				t.Errorf("inherited heading size changed %d field pixels", diff)
			}
			h.MustClick("Address")
			h.Type("42")
			if reads != 0 {
				t.Fatalf("closed select read choices %d times", reads)
			}
			h.MustClick("Province")
			h.Key(0, ui.KeyEnd)
			h.Key(0, ui.KeyEnter)
			check(tc.choices[2])
			if !h.Focused("Province") || address.Peek() != "42" {
				t.Fatal("keyboard selection lost trigger focus or changed the draft")
			}
			h.MustClick("Province")
			h.MustClickRole(ui.RoleListItem, tc.choices[1])
			check(tc.choices[1])
			if !h.Focused("Province") {
				t.Fatal("pointer selection did not return focus to the trigger")
			}
			h.Key(0, ui.KeyTab)
			if !editor.Focused() || address.Peek() != "42" {
				t.Fatalf("after selection and Tab: focused=%v address=%q", editor.Focused(), address.Peek())
			}
			beforeReads := reads
			base := theme.BaseSizeMax
			if tc.base == base {
				base = theme.BaseSizeMin
			}
			scope.Set(theme.NewAppearance(theme.AppearanceOptions{
				Mode: theme.AppearanceDark, Typography: theme.TypographyOptions{BaseSize: base},
			}).Theme)
			h.SettleFrames(2)
			resized := h.MustFindAccess("Province").Bounds
			if cut.Peek() || resized.W == choice.W || reads != beforeReads {
				t.Fatalf("theme change: choice %+v to %+v, truncated=%v, extra reads=%d", choice, resized, cut.Peek(), reads-beforeReads)
			}
			if !editor.Focused() || address.Peek() != "42" {
				t.Fatal("changing the local theme lost focus or the edited address")
			}
			h.Key(ui.Cmd, ui.KeyZ)
			if address.Peek() != "" {
				t.Fatal("selection lost address undo history")
			}
		})
	}
}

func TestSelectInputBoundsLongChoiceInNarrowRow(t *testing.T) {
	long := strings.Repeat("Region ", 30)
	selected := ui.NewSignal("Shanghai")
	width := ui.NewSignal(float32(420))
	address := ui.NewSignal("")
	var row ui.Element
	var cut ui.Reader[bool]
	h := testkit.New(t, func() {
		row = ui.Column().Direction(ui.RightToLeft).Style(s.Width(width))
		cut = row.Children(func() {
			input.SelectInput(selected, address, input.SelectInputOptions{
				SelectLabel: prop.Str("Region"),
				Choices:     func() []string { return []string{"Shanghai", long} },
				Input:       input.Options{Label: prop.Str("Address"), Size: theme.ControlCompact},
			})
		}).Truncated()
	}, testkit.WithSize(480, 160))
	initial := h.MustFindAccess("Region").Bounds
	if cut.Peek() {
		t.Fatal("compact trigger truncated the short choice")
	}
	h.MustClick("Address")
	h.Type("A")
	selected.Set(long)
	for _, w := range []float32{420, 160, 420} {
		width.Set(w)
		h.Frame()
		choice := h.MustFindAccess("Region")
		field := h.MustFindAccess("Address")
		if !cut.Peek() || choice.Value != long {
			t.Fatalf("width %g: truncated=%v value=%q", w, cut.Peek(), choice.Value)
		}
		r, c, f := row.Bounds(), choice.Bounds, field.Bounds
		if w == 420 && c != initial {
			t.Fatalf("long choice moved the compact trigger from %+v to %+v", initial, c)
		}
		if c.W <= 0 || f.W < w/2 || f.X < r.X || f.X+f.W > c.X+0.5 || c.X+c.W > r.X+r.W+0.5 {
			t.Fatalf("RTL layout: row=%+v choice=%+v editor=%+v", r, c, f)
		}
		if !field.Focused || address.Peek() != "A" {
			t.Fatalf("width %g: focused=%v address=%q", w, field.Focused, address.Peek())
		}
		if w == 160 {
			h.Key(ui.Cmd, ui.KeyA)
			h.Type("B")
			if address.Peek() != "B" {
				t.Fatal("narrow editor did not accept input")
			}
			h.Key(ui.Cmd, ui.KeyZ)
		}
	}
}

func TestSelectInputSharesRemainingSpaceWithDecoratedEditor(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(dir.String(), func(t *testing.T) {
			width := ui.NewSignal(float32(280))
			address := ui.NewSignal("")
			h := testkit.New(t, func() {
				ui.Column().Direction(dir).Style(s.Width(width), s.Margin(theme.SpaceGroup)).Children(func() {
					input.SelectInput(ui.NewSignal("West"), address, input.SelectInputOptions{
						SelectLabel: prop.Str("Region"),
						Choices:     func() []string { return []string{"West", "East"} },
						Input:       input.Options{Label: prop.Str("Address"), Icon: icons.Pin, EndIcon: icons.Search},
					})
				})
			}, testkit.WithSize(320, 200))
			wide := h.MustFindAccess("Region").Bounds
			width.Set(120)
			h.Frame()
			choice := h.MustFindAccess("Region").Bounds
			field := h.MustFindAccess("Address").Bounds
			if choice.W <= 0 || choice.W >= wide.W || field.W < choice.W {
				t.Fatalf("decorated row left too little room for editing: choice=%+v editor=%+v", choice, field)
			}
			h.MustClick("Address")
			h.Type("7")
			h.MustClick("Region")
			h.MustClickRole(ui.RoleListItem, "East")
			h.Key(0, ui.KeyTab)
			if !h.Focused("Address") || address.Peek() != "7" {
				t.Fatal("narrow selection lost editor focus or text")
			}
			h.Key(ui.Cmd, ui.KeyZ)
			if address.Peek() != "" {
				t.Fatal("narrow editor lost undo history")
			}
		})
	}
}
