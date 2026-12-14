package segmented_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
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
