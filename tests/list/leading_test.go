package list_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestItemLeadingRendersAndTakesPrecedenceOverIcon(t *testing.T) {
	var state list.State
	leadingCalls := 0
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		items := []list.Item{
			{
				ID:    "custom",
				Title: "Custom Leading",
				Icon:  icons.FileText(),
				Leading: func() {
					leadingCalls++
					ui.Text("M").Style(s.Dynamic(func() s.Attr {
						t := tok.Get()
						return s.Of(s.FontSize(t.Typography.Micro), s.TextColor(t.Text.Secondary))
					}))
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
		list.List(&state, items, list.Options{
			Label:      prop.Str("Files"),
			OnActivate: func(string) {},
		}).Style(s.Width(320))
	}, testkit.WithSize(360, 160))

	if leadingCalls == 0 {
		t.Fatal("expected Item.Leading callback to run")
	}
	leadRect := h.MustFind("M")
	customTitle := h.MustAccessByRole(ui.RoleButton, "Custom Leading")
	iconTitle := h.MustAccessByRole(ui.RoleButton, "Icon Row")
	plainTitle := h.MustAccessByRole(ui.RoleButton, "Plain Sibling")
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
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		items := []list.Item{
			{
				ID:    "badge",
				Title: "With Leading",
				Leading: func() {
					ui.Box().Style(s.Width(6), s.Height(6), s.Dynamic(func() s.Attr {
						t := tok.Get()
						return s.Of(s.Radius(t.Radius.Micro), s.Background(t.Selection.Mark))
					}))
				},
			},
			{
				ID:    "plain",
				Title: "Without Leading",
			},
		}
		list.List(&state, items, list.Options{
			Label:      prop.Str("Mixed"),
			OnActivate: func(string) {},
		}).Style(s.Width(320))
	}, testkit.WithSize(360, 120))

	withTitle := h.MustAccessByRole(ui.RoleButton, "With Leading")
	withoutTitle := h.MustAccessByRole(ui.RoleButton, "Without Leading")
	if withTitle.Bounds.X != withoutTitle.Bounds.X || withTitle.Bounds.X <= 6 {
		t.Fatalf("plain sibling did not reserve leading gutter: with=%.1f without=%.1f", withTitle.Bounds.X, withoutTitle.Bounds.X)
	}
}

func TestItemLeadingPrecedenceVsIconPixelsAndTimeline(t *testing.T) {
	renderRow := func(icon *ui.SVG, leading func(), timeline bool) *testkit.Harness {
		return testkit.New(t, func() {
			list.Row(list.Item{
				ID:      "r",
				Title:   "Entry",
				Icon:    icon,
				Leading: leading,
			}, list.RowOptions{Timeline: timeline, First: prop.True, Last: prop.True})
		}, testkit.WithSize(240, 48))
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
	tlWithLeading := testkit.New(t, func() {
		list.Row(list.Item{
			ID:    "r",
			Title: "Entry",
			Icon:  icons.FileText(),
			Leading: func() {
				called = true
				ui.Text("X")
			},
		}, list.RowOptions{Timeline: true, First: prop.True, Last: prop.True})
	}, testkit.WithSize(240, 48))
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
