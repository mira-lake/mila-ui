package checkbox_test

import (
	"fmt"
	"hash/fnv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCheckboxGroupInlineGapExceedsInternalGap(t *testing.T) {
	a := ui.NewSignal(true)
	b := ui.NewSignal(false)
	cVal := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			checkbox.CheckboxGroup([]checkbox.Item{
				{ID: "mail", Label: prop.Str("Mail"), Checked: a},
				{ID: "desktop", Label: prop.Str("Desktop"), Checked: b},
				{ID: "editor", Label: prop.Str("Sound"), Checked: cVal},
			}, checkbox.CheckboxGroupOptions{
				Label:  prop.Str("Notifications"),
				Inline: true,
			})
		})
	}, testkit.WithSize(480, 160), testkit.WithMode(theme.AppearanceLight))

	mail := h.MustAccessByRole(ui.RoleCheckBox, "Mail")
	desktop := h.MustAccessByRole(ui.RoleCheckBox, "Desktop")
	gap := desktop.Bounds.X - (mail.Bounds.X + mail.Bounds.W)
	if gap <= float32(theme.SpaceControl) {
		t.Fatalf("inline checkbox horizontal gap = %.1f, want strictly greater than internal gap %.1f", gap, theme.SpaceControl)
	}
}

func TestCheckboxGroupAdversarialSiblingKeysDoNotCollide(t *testing.T) {
	hFn := fnv.New64a()
	_, _ = hFn.Write([]byte("bad\x00id"))
	hashLookalike := fmt.Sprintf("h-%016x", hFn.Sum64())
	a := ui.NewSignal(false)
	b := ui.NewSignal(false)
	cVal := ui.NewSignal(false)
	items := ui.NewSignalFunc([]checkbox.Item{
		{ID: "bad\x00id", Label: prop.Str("Bad"), Checked: a},
		{ID: hashLookalike, Label: prop.Str("Lookalike"), Checked: b},
		{ID: "editor", Label: prop.Str("Editor"), Checked: cVal},
	}, func(_, _ []checkbox.Item) bool { return false })
	h := testkit.New(t, func() {
		checkbox.CheckboxGroup(items, checkbox.CheckboxGroupOptions{
			Label: prop.Str("Adversarial"),
		})
	}, testkit.WithSize(360, 220), testkit.WithMode(theme.AppearanceLight))
	h.MustClick("Lookalike")
	if a.Peek() || !b.Peek() || cVal.Peek() {
		t.Fatalf("independent toggle failed: a=%t b=%t c=%t", a.Peek(), b.Peek(), cVal.Peek())
	}
}
