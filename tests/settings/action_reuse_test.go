package settings_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCardSubNavRestoresEnclosingStageInsets(t *testing.T) {
	type stage struct{ root, body ui.Element }
	var inner, outer, sibling stage
	open := ui.NewSignal(true)
	h := testkit.New(t, func() {
		mountStage := func(dst *stage) {
			ui.Show(open, func() {
				dst.root = settings.PinnedStage(ui.NewSignal(true), settings.PinnedStageOptions{
					ViewportHeight: 230,
				}, func() { ui.Text("Preview") }, func() {
					dst.body = ui.Text("Body")
				})
			})
		}
		card := func(height float32, content func(string)) {
			settings.SubNavLayout(ui.NewSignal("panel"), []settings.SubNavItem{
				{ID: "panel", Label: "Panel"},
			}, settings.SubNavOptions{
				Style:           settings.SubNavStyleCard,
				ViewportHeight:  height,
				PanelOwnsScroll: true,
			}, content)
		}
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			card(680, func(string) {
				card(0, func(string) { mountStage(&inner) })
				mountStage(&outer)
			})
			mountStage(&sibling)
		})
	}, testkit.WithSize(680, 980), testkit.WithReduceMotion(true))
	h.SettleFrames(3)
	inset := func(st stage) float32 { return st.body.Bounds().X - st.root.Bounds().X }
	check := func() {
		t.Helper()
		if inset(inner) != 2 || inset(outer) != 20 || inset(sibling) != 2 {
			t.Fatalf("stage insets inside nested, enclosing and sibling panels = %v, %v, %v", inset(inner), inset(outer), inset(sibling))
		}
	}
	check()
	open.Set(false)
	h.Frame()
	open.Set(true)
	h.Frame()
	check()
	h.SettleFrames(5)
	check()
}

func TestSettingsActionFocusAcrossThemeChanges(t *testing.T) {
	subtree := ui.NewSignal[*ui.Theme](nil)
	h := testkit.New(t, func() {
		ui.Themed(subtree).Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
			settings.DisclosureRow(ui.NewSignal(false), settings.DisclosureRowOptions{
				Title: prop.Str("Details"), Description: prop.Str("More options"),
			}, nil)
			settings.SubNavLayout(ui.NewSignal("first"), []settings.SubNavItem{
				{ID: "first", Label: "First"}, {ID: "second", Label: "Second"},
			}, settings.SubNavOptions{Orientation: settings.SubNavHorizontal}, nil)
		})
	}, testkit.WithSize(440, 220), testkit.WithReduceMotion(true))
	for _, name := range []string{"Details", "First"} {
		h.Key(0, ui.KeyTab)
		h.SettleFrames(2)
		before := bytes.Clone(h.Image().Pix)
		h.SetMode(theme.AppearanceBlack)
		h.SetMode(theme.AppearanceLight)
		h.SettleFrames(2)
		if !h.Focused(name) || !bytes.Equal(before, h.Image().Pix) {
			t.Errorf("%s focus or appearance changed after restoring the theme", name)
		}
		subtree.Set(theme.Resolve(theme.AppearanceDark, false).Native)
		h.SettleFrames(3)
		subtree.Set(nil)
		h.SettleFrames(3)
		if !h.Focused(name) || !bytes.Equal(before, h.Image().Pix) {
			t.Errorf("%s focus or appearance changed after removing a subtree theme", name)
		}
	}
}
