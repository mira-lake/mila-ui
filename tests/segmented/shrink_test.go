package segmented_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSegmentedHorizontalShrinksInColumnUnlessBlock(t *testing.T) {
	options := []segmented.SegmentOption{
		{ID: "day", Label: "Day"},
		{ID: "week", Label: "Week"},
		{ID: "month", Label: "Month"},
	}

	selCompact, selBlock, selVert := "day", "day", "day"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Gap(16).Children(func() {
			c.Key("compact")
			segmented.Segmented(c, &selCompact, options, segmented.Options{Label: "Compact"})
			c.Key("block")
			segmented.Segmented(c, &selBlock, options, segmented.Options{Label: "Block", Block: true})
			c.Key("vertical")
			segmented.Segmented(c, &selVert, options, segmented.Options{Label: "Vertical", Vertical: true})
		})
	}, 680, 420)
	tt.Frame()

	compact, ok := tt.AccessByRole(ui.RoleRadioGroup, "Compact")
	if !ok {
		t.Fatal("missing Compact segmented group")
	}
	block, ok := tt.AccessByRole(ui.RoleRadioGroup, "Block")
	if !ok {
		t.Fatal("missing Block segmented group")
	}
	vertical, ok := tt.AccessByRole(ui.RoleRadioGroup, "Vertical")
	if !ok {
		t.Fatal("missing Vertical segmented group")
	}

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
