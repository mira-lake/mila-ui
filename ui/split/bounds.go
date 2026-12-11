package split

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func optionalFloat32(ptr *float32) (float32, bool) {
	if ptr == nil {
		return 0, false
	}
	return *ptr, true
}

type boundedDividersInput struct {
	showA, showC            bool
	hideNavVisual           bool
	hideToolVisual          bool
	cur                     splitcore.WorkbenchAlloc
	bAlloc                  splitcore.BoundedAlloc
	bounds                  splitcore.WorkbenchBounds
	navWidth, toolWidth     *float32
	navReset, toolReset     float32
	navDefault, toolDefault float32
	toolTopInset            float32
	onNavCollapse           func()
	onToolCollapse          func()
	onNavCommit             func(float32)
	onToolCommit            func(float32)
	navFocus, toolFocus     *ui.Handle
}

func shellSeamColor(tok theme.Tokens) ui.Color {
	return seamdivider.SeamColor(tok)
}

func renderBoundedDividers(c *ui.Context, in boundedDividersInput) (navArmed, toolArmed bool) {
	navSeamX, toolSeamX := in.cur.SeamPositions()
	navArmed = seamdivider.Render(c, seamdivider.Options{
		Key:               "navigation-rail",
		Label:             i18n.Text(c, "splitNavigationDivider", nil),
		Visible:           in.showA && in.bAlloc.Alloc.Draggable,
		HideVisual:        in.hideNavVisual,
		SeamX:             navSeamX,
		TopInset:          0,
		Sign:              1,
		Width:             in.navWidth,
		Shown:             in.bAlloc.AShown,
		Reset:             in.navReset,
		DefaultWidth:      in.navDefault,
		DragMin:           in.bAlloc.ADragMin,
		DragMax:           in.bAlloc.ADragMax,
		MinBound:          in.bAlloc.NavMin,
		StaticMax:         in.bAlloc.NavStaticMax,
		DragCollapse:      in.bounds.DragCollapse,
		CollapseThreshold: in.bounds.NavCollapseAt,
		OnCollapse:        in.onNavCollapse,
		OnCommit:          in.onNavCommit,
		FocusHandle:       in.navFocus,
	})
	toolArmed = seamdivider.Render(c, seamdivider.Options{
		Key:               "tool-rail",
		Label:             i18n.Text(c, "splitToolDivider", nil),
		Visible:           in.showC && in.bAlloc.Alloc.Draggable,
		HideVisual:        in.hideToolVisual,
		SeamX:             toolSeamX,
		TopInset:          in.toolTopInset,
		Sign:              -1,
		Width:             in.toolWidth,
		Shown:             in.bAlloc.CShown,
		Reset:             in.toolReset,
		DefaultWidth:      in.toolDefault,
		DragMin:           in.bAlloc.CDragMin,
		DragMax:           in.bAlloc.CDragMax,
		MinBound:          in.bAlloc.ToolMin,
		StaticMax:         in.bAlloc.ToolStaticMax,
		DragCollapse:      in.bounds.DragCollapse,
		CollapseThreshold: in.bounds.ToolCollapseAt,
		OnCollapse:        in.onToolCollapse,
		OnCommit:          in.onToolCommit,
		FocusHandle:       in.toolFocus,
	})
	return navArmed, toolArmed
}
