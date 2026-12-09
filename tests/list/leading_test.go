package list_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestItemLeadingRendersAndTakesPrecedenceOverIcon(t *testing.T) {
	var state list.State
	leadingCalls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		items := []list.Item{
			{
				ID:    "custom",
				Title: "Custom Leading",
				Icon:  icons.FileText(),
				Leading: func() {
					leadingCalls++
					tok := theme.TokensOf(c)
					ui.Text(c, "M").FontSize(tok.Typography.Micro).TextColor(tok.Text.Secondary)
				},
			},
			{
				ID:    "icon-only",
				Title: "Icon Row",
				Icon:  icons.FileText(),
			},
			{
				ID:    "plain",
				Title: "Plain Sibling",
			},
		}
		list.List(c, &state, items, list.Options{
			Label:      "Files",
			OnActivate: func(string) {},
		}).Width(320)
	}, 360, 160)

	if leadingCalls == 0 {
		t.Fatal("expected Item.Leading callback to run")
	}
	leadRect, ok := tt.Find("M")
	if !ok {
		t.Fatal("expected Item.Leading content to render")
	}
	customTitle, ok := tt.AccessByRole(ui.RoleButton, "Custom Leading")
	if !ok {
		t.Fatal("missing custom row title button")
	}
	iconTitle, ok := tt.AccessByRole(ui.RoleButton, "Icon Row")
	if !ok {
		t.Fatal("missing icon row title button")
	}
	plainTitle, ok := tt.AccessByRole(ui.RoleButton, "Plain Sibling")
	if !ok {
		t.Fatal("missing plain row title button")
	}
	if leadRect.X+leadRect.W > customTitle.Bounds.X {
		t.Fatalf("expected leading slot left of title: leading=%+v title=%+v", leadRect, customTitle.Bounds)
	}
	if leadRect.W > 14.5 || leadRect.H > 14.5 {
		t.Fatalf("expected leading content constrained to 14x14 slot, got %+v", leadRect)
	}
	// All three rows must share the same reading edge via reserved leading width.
	if customTitle.Bounds.X != iconTitle.Bounds.X || plainTitle.Bounds.X != iconTitle.Bounds.X {
		t.Fatalf("misaligned reading edges: custom=%.1f icon=%.1f plain=%.1f", customTitle.Bounds.X, iconTitle.Bounds.X, plainTitle.Bounds.X)
	}
}

func TestItemLeadingReservesReadingEdgeWithoutAnyIcons(t *testing.T) {
	var state list.State
	tt := ui.NewTester(func(c *ui.Context) {
		items := []list.Item{
			{
				ID:    "badge",
				Title: "With Leading",
				Leading: func() {
					tok := theme.TokensOf(c)
					ui.Box(c).Size(6, 6).Radius(tok.Radius.Micro).Background(tok.Selection.Mark)
				},
			},
			{
				ID:    "plain",
				Title: "Without Leading",
			},
		}
		list.List(c, &state, items, list.Options{
			Label:      "Mixed",
			OnActivate: func(string) {},
		}).Width(320)
	}, 360, 120)

	withTitle, ok := tt.AccessByRole(ui.RoleButton, "With Leading")
	if !ok {
		t.Fatal("missing With Leading title button")
	}
	withoutTitle, ok := tt.AccessByRole(ui.RoleButton, "Without Leading")
	if !ok {
		t.Fatal("missing Without Leading title button")
	}
	if withTitle.Bounds.X != withoutTitle.Bounds.X || withTitle.Bounds.X <= 6 {
		t.Fatalf("plain sibling did not reserve leading gutter: with=%.1f without=%.1f", withTitle.Bounds.X, withoutTitle.Bounds.X)
	}
}

func TestItemLeadingPrecedenceVsIconPixelsAndTimeline(t *testing.T) {
	renderRow := func(icon *ui.SVG, leading func(), timeline bool) *ui.Tester {
		return ui.NewTester(func(c *ui.Context) {
			list.Row(c, list.Item{
				ID:      "r",
				Title:   "Entry",
				Icon:    icon,
				Leading: leading,
			}, list.RowOptions{Timeline: timeline, First: true, Last: true})
		}, 240, 48)
	}

	emptyLeading := func() {}
	withBoth := renderRow(icons.FileText(), emptyLeading, false).Image()
	withLeadingOnly := renderRow(nil, emptyLeading, false).Image()
	if withBoth.Bounds() != withLeadingOnly.Bounds() {
		t.Fatalf("bounds mismatch: %v vs %v", withBoth.Bounds(), withLeadingOnly.Bounds())
	}
	// Because Leading takes precedence over Icon, providing Icon alongside an
	// empty Leading callback must match Leading-only pixel for pixel.
	b := withBoth.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if withBoth.At(x, y) != withLeadingOnly.At(x, y) {
				t.Fatalf("Icon bled through Item.Leading at (%d,%d)", x, y)
			}
		}
	}

	// Timeline keeps precedence over Leading so existing timeline rails never regress.
	called := false
	tlWithLeading := ui.NewTester(func(c *ui.Context) {
		list.Row(c, list.Item{
			ID:    "r",
			Title: "Entry",
			Icon:  icons.FileText(),
			Leading: func() {
				called = true
				ui.Text(c, "X")
			},
		}, list.RowOptions{Timeline: true, First: true, Last: true})
	}, 240, 48)
	if called || tlWithLeading.HasText("X") {
		t.Fatal("Item.Leading must not render when Timeline is true")
	}
	tlPlain := renderRow(icons.FileText(), nil, true)
	imgA, imgB := tlWithLeading.Image(), tlPlain.Image()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if imgA.At(x, y) != imgB.At(x, y) {
				t.Fatalf("Timeline row changed when Item.Leading was set at (%d,%d)", x, y)
			}
		}
	}
}
