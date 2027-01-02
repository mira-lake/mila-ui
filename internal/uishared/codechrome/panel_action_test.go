package codechrome

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFindActionsRequireLiveRelease(t *testing.T) {
	for _, tc := range []struct {
		name string
		role ui.AccessRole
	}{
		{"Find and replace", ui.RoleButton},
		{"Close find", ui.RoleButton},
		{"Previous match", ui.RoleButton},
		{"Next match", ui.RoleButton},
		{"Replace current", ui.RoleButton},
		{"Replace all", ui.RoleButton},
		{"Match case", ui.RoleToggleButton},
		{"Whole word", ui.RoleToggleButton},
		{"Regular expression", ui.RoleToggleButton},
		{"Find in selection", ui.RoleToggleButton},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const text = "cat cat cat"
			st := editor.State{Buffer: editor.NewBuffer(text), RenderFindBar: renderTestFindBar}
			hidden, disabled := ui.NewSignal(false), ui.NewSignal(false)
			var outside ui.Element
			tt := newChromeTester(t, 720, 480, theme.AppearanceLight, func() {
				ui.Column().Style(s.Size(s.Fill)).Children(func() {
					outside = ui.Button("Outside")
					ui.Column().Style(s.Width(s.Fill), s.Grow(1)).Hidden(hidden).Disabled(disabled).Children(func() {
						editor.View(&st).Style(s.Size(s.Fill))
					})
				})
			})
			tt.SetLocale("en")
			st.Run(editor.FindReplace)
			tt.Frame()
			tt.Type("cat")
			mustClick(t, tt, "Replacement text")
			tt.Type("dog")
			st.Select(0, 3)
			st.Refresh()
			outside.Focus()
			tt.Frame()
			before := st.Selection()
			if n, _ := st.FindMatches(); n != 3 || st.SelectedText() != "cat" {
				t.Fatal("missing native match")
			}
			point := func() ui.Point { return mustAccessByRole(t, tt, tc.role, tc.name).Bounds.Center() }
			for _, gate := range []*ui.Signal[bool]{hidden, disabled} {
				p := point()
				tt.Press(p, 0)
				gate.Set(true)
				tt.Release(p)
				gate.Set(false)
				tt.Frame()
				if !outside.Focused() || !tt.HasText("Replacement text") || st.Buffer.String() != text || st.Selection() != before {
					t.Fatalf("inactive release ran action, text %q, selection %v, focus %v", st.Buffer.String(), st.Selection(), outside.Focused())
				}
				if tc.role == ui.RoleToggleButton && mustAccessByRole(t, tt, tc.role, tc.name).Checked {
					t.Fatal("inactive release toggled option")
				}
			}
			tt.ClickAt(point())
			switch tc.name {
			case "Close find":
				if tt.HasText("Find text") {
					t.Fatal("fresh close failed")
				}
			case "Find and replace":
				if tt.HasText("Replacement text") {
					t.Fatal("fresh mode change failed")
				}
			case "Previous match", "Next match":
				want := 1
				if tc.name == "Previous match" {
					want = 2
				}
				if _, i := st.FindMatches(); i != want {
					t.Fatalf("fresh navigation selected %d, want %d", i, want)
				}
			case "Replace current":
				if st.Buffer.String() != "dog cat cat" {
					t.Fatal("fresh replace failed")
				}
			case "Replace all":
				if st.Buffer.String() != "dog dog dog" {
					t.Fatal("fresh replace all failed")
				}
			default:
				if !mustAccessByRole(t, tt, tc.role, tc.name).Checked {
					t.Fatal("fresh toggle failed")
				}
			}
		})
	}
}

func TestReadOnlyPanelInterruptedPress(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("cat CAT"), ReadOnly: true}
	var releases int
	st.RenderFindBar = func(bar ui.Element, f *editor.FindBar) {
		bar.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerUp && !ev.Canceled {
				releases++
			}
		})
		PanelRenderer{}.OverlayFindBar(bar, f, nil)
	}
	tt := newChromeTester(t, 720, 480, theme.AppearanceLight, func() {
		editor.View(&st).Style(s.Size(s.Fill))
	})
	tt.SetLocale("en")
	st.Run(editor.Find)
	tt.Frame()
	tt.Type("cat")
	check := func(checked bool) {
		t.Helper()
		a := mustAccessByRole(t, tt, ui.RoleToggleButton, "Match case")
		n, _ := st.FindMatches()
		if a.Checked != checked || checked && n != 1 || !checked && n != 2 {
			t.Fatalf("checked=%v, matches=%d, want checked=%v", a.Checked, n, checked)
		}
	}
	check(false)
	toggle := mustAccessByRole(t, tt, ui.RoleToggleButton, "Match case").Bounds.Center()
	next := mustAccessByRole(t, tt, ui.RoleButton, "Next match").Bounds.Center()
	tt.Press(toggle, 0)
	tt.CancelPress()
	tt.Press(toggle, 0)
	tt.Release(next)
	check(false)
	for _, button := range []int{1, 2} {
		tt.PressButton(next, 0, 1)
		tt.PressButton(toggle, button, 1)
		tt.Key(0, ui.KeyF9)
		tt.ReleaseButton(toggle, 0)
		tt.ReleaseButton(toggle, button)
		check(false)
		tt.Key(0, ui.KeyEscape)
		if !tt.HasText("Find text") {
			st.Run(editor.Find)
			tt.Frame()
		}
	}
	if err := tt.Focus("Match case"); err != nil {
		t.Fatal(err)
	}
	tt.SetWindowHidden(true)
	tt.Key(0, ui.KeySpace)
	tt.SetWindowHidden(false)
	check(false)
	tt.Key(0, ui.KeyEnter)
	check(true)
	tt.Key(0, ui.KeySpace)
	check(false)
	before := releases
	tt.FingerDown(toggle)
	tt.FingerUp(toggle)
	tt.Frame()
	check(true)
	if releases != before+1 {
		t.Fatal("the host lost its bar observer")
	}
}

func TestPanelActionGuardsTargetAndPreservesObserver(t *testing.T) {
	var b ui.Element
	gen := uint64(1)
	clicks, observed := 0, 0
	tt := newChromeTester(t, 200, 100, theme.AppearanceLight, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			b = ui.ButtonBase().Style(s.Size(80, 28), s.HitSlop(8)).ObserveInput(func(ev ui.InputEvent) {
				if ev.Kind == ui.InputPointerDown {
					observed++
				}
			})
			PanelRenderer{Generation: func() uint64 { return gen }}.action(b, func() { clicks++ })
		})
	})
	pt := b.Bounds().Center()
	edge := ui.Point{X: b.Bounds().X - 3, Y: pt.Y}
	tt.Press(pt, 0)
	gen++
	tt.Release(edge)
	b.Focus()
	tt.Frame()
	tt.KeyPress(0, ui.KeySpace)
	gen++
	tt.KeyUp(0, ui.KeySpace)
	if clicks != 0 {
		t.Fatalf("stale target activated %d times", clicks)
	}
	tt.Press(pt, 0)
	tt.Release(edge)
	if clicks != 1 || observed != 2 {
		t.Errorf("fresh release clicks=%d observed presses=%d", clicks, observed)
	}
	tt.Key(0, ui.KeySpace)
	if clicks != 2 {
		t.Errorf("fresh Space: clicks=%d", clicks)
	}
}

func TestUnavailableReplacementSubmit(t *testing.T) {
	gen := uint64(1)
	panel := PanelRenderer{Generation: func() uint64 { return gen }}
	st := editor.State{Buffer: editor.NewBuffer("cat"), RenderFindBar: func(bar ui.Element, f *editor.FindBar) { panel.OverlayFindBar(bar, f, nil) }}
	tt := newChromeTester(t, 720, 480, theme.AppearanceLight, func() { editor.View(&st).Style(s.Size(s.Fill)) })
	tt.SetLocale("en")
	st.Run(editor.FindReplace)
	tt.Frame()
	tt.Type("cat")
	mustClick(t, tt, "Replacement text")
	tt.Type("dog")
	st.Select(0, 3)
	gen = 0
	tt.Key(0, ui.KeyEnter)
	if got := st.Buffer.String(); got != "cat" {
		t.Fatalf("unavailable replacement %q", got)
	}
	gen = 1
	tt.Key(0, ui.KeyEnter)
	if got := st.Buffer.String(); got != "dog" {
		t.Fatalf("replacement %q", got)
	}
}

func TestZeroPanelBindings(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("text")}
	tt := newChromeTester(t, 480, 240, theme.AppearanceLight, func() {
		_, p := ViewWithPanels(nil)
		p.Bind(&st, ui.Button("Find"), ui.Button("Replace"), ui.Button("Line"))
	})
	tt.Frame()
	for _, name := range []string{"Find", "Replace", "Line"} {
		mustClick(t, tt, name)
	}
}
