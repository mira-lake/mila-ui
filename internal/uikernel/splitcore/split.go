package splitcore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// SplitMode selects a local two-pane presentation without changing pane identity.
type SplitMode uint8

const (
	// SplitBoth shows two panes and a native draggable divider.
	SplitBoth SplitMode = iota
	// SplitMain shows only the main pane.
	SplitMain
	// SplitSide shows only the side pane.
	SplitSide
)

// SplitInput supplies the dimensions, mode, and saved width needed to plan a
// two-pane horizontal split layout.
type SplitInput struct {
	Width         float32
	ViewportWidth float32
	MinPane       float32
	Gutter        float32
	Mode          SplitMode
	SideWidth     float32
	HasSideWidth  bool
}

// SplitLayoutPlan describes the resolved two-pane widths, divider visibility,
// and pane visibility flags for a single build pass.
type SplitLayoutPlan struct {
	Width      float32
	ShowRail   bool
	MainWidth  float32
	SideWidth  float32
	Gutter     float32
	HideMain   bool
	HideSide   bool
	FixedPanes bool
}

// ComputeSplitLayout computes bounded two-pane widths and divider visibility.
func ComputeSplitLayout(in SplitInput) SplitLayoutPlan {
	width := boundedWidth(in.Width, in.ViewportWidth)
	minPane := kernelbase.ClampNonNeg32(in.MinPane)
	gutter := kernelbase.ClampNonNeg32(in.Gutter)
	maxGutter := 2*float64(minPane) + 1
	if float64(gutter) > maxGutter {
		if maxGutter > math.MaxFloat32 {
			gutter = math.MaxFloat32
		} else {
			gutter = float32(maxGutter)
		}
	}

	showRail := in.Mode == SplitBoth && float64(width) >= 2*float64(minPane)+1
	mainWidth, sideWidth := width/2, width-width/2
	if showRail {
		inset := (gutter - 1) / 2
		shown := fittedWidth(in.SideWidth, in.HasSideWidth, minPane, width)
		mainWidth = max(0, width-shown-1-inset)
		sideWidth = max(0, shown-inset)
	}

	return SplitLayoutPlan{
		Width:      width,
		ShowRail:   showRail,
		MainWidth:  mainWidth,
		SideWidth:  sideWidth,
		Gutter:     gutter,
		HideMain:   in.Mode == SplitSide,
		HideSide:   in.Mode == SplitMain,
		FixedPanes: in.Mode == SplitBoth,
	}
}
