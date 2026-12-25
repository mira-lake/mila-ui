package segmented_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSegmentedHorizontalShrinksInColumnUnlessBlock(t *testing.T) {
	options := []segmented.SegmentOption{
		{ID: "day", Label: "Day"},
		{ID: "week", Label: "Week"},
		{ID: "month", Label: "Month"},
	}

	selCompact := ui.NewSignal("day")
	selBlock := ui.NewSignal("day")
	selVert := ui.NewSignal("day")
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(16)).Children(func() {
			segmented.Segmented(selCompact, options, segmented.Options{Label: prop.Str("Compact")})
			segmented.Segmented(selBlock, options, segmented.Options{Label: prop.Str("Block"), Block: true})
			segmented.Segmented(selVert, options, segmented.Options{Label: prop.Str("Vertical"), Vertical: true})
		})
	}, testkit.WithSize(680, 420))
	tt.Frame()

	compact := tt.MustAccessByRole(ui.RoleRadioGroup, "Compact")
	block := tt.MustAccessByRole(ui.RoleRadioGroup, "Block")
	vertical := tt.MustAccessByRole(ui.RoleRadioGroup, "Vertical")

	if compact.Bounds.W >= block.Bounds.W-120 {
		t.Fatalf("non-block horizontal segmented stretched in column: compact=%+v block=%+v", compact.Bounds, block.Bounds)
	}
	if block.Bounds.W < 600 {
		t.Fatalf("block segmented did not fill column width: %+v", block.Bounds)
	}
	if vertical.Bounds.H <= block.Bounds.H*2 {
		t.Fatalf("vertical segmented did not stack vertically: vertical=%+v block=%+v", vertical.Bounds, block.Bounds)
	}
}

func TestSegmentedSmallShortLabelsKeepReadableWidthAndPadding(t *testing.T) {
	selected := ui.NewSignal("6")
	options := []segmented.SegmentOption{
		{ID: "0", Label: "0"},
		{ID: "6", Label: "6"},
		{ID: "14", Label: "14"},
	}

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Padding(16)).Children(func() {
			segmented.Segmented(selected, options, segmented.Options{
				Label: prop.Str("Spacing"),
				Size:  button.Small,
			})
		})
	}, testkit.WithSize(400, 100), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt.Frame()

	tok := theme.TokensFor(nil)
	textAttr := s.Of(s.FontSize(tok.Typography.Caption))
	for _, opt := range options {
		seg := tt.MustAccessByRole(ui.RoleRadio, opt.Label)
		if seg.Bounds.W < seg.Bounds.H {
			t.Fatalf("Small segment %q narrower than height: bounds=%+v", opt.Label, seg.Bounds)
		}
		textW := ui.ShapeText(opt.Label, textAttr, 0).Width
		if seg.Bounds.W-textW < 15.5 {
			t.Fatalf("Small segment %q horizontal padding too tight: width=%.1f textW=%.1f seg=%+v",
				opt.Label, seg.Bounds.W, textW, seg.Bounds)
		}
	}
}
