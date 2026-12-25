package splitcore

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

const (
	defaultShellRailWidth     float32 = 52
	defaultShellTitleBarH     float32 = 34
	defaultShellHeaderH       float32 = 38
	defaultShellCardsMaxWidth float32 = 280
	defaultShellCardsTopInset float32 = 16
	defaultShellNavReset      float32 = 280
	defaultShellToolReset     float32 = 340
)

// ShellInput supplies the dimensions, slot presence, direction, preferences,
// and bounds configuration needed to plan a multi-region application shell.
type ShellInput struct {
	Width, ViewportWidth float32
	TitleBarHeight       float32
	RailWidth            float32
	HeaderHeight         float32
	CardsMaxWidth        float32
	CardsTopInset        float32
	NavigationReset      float32
	ToolReset            float32
	HasTitleBar          bool
	HasHeader            bool
	RTL                  bool
	HasPrefs             bool
	Pane                 WorkbenchPane
	NavClosed            bool
	ToolClosed           bool
	MinPane              float32
	NavSaved             float32
	HasNavSaved          bool
	ToolSaved            float32
	HasToolSaved         bool
	Bounds               WorkbenchBoundsInput
}

// ShellPlan holds the normalized skeleton dimensions, RTL rail seam border,
// resolved workbench bounds, and target allocation for a ShellLayout frame.
type ShellPlan struct {
	Width          float32
	RailWidth      float32
	WorkspaceWidth float32
	TitleBarHeight float32
	HeaderHeight   float32
	CardsMaxWidth  float32
	CardsTopInset  float32
	NavReset       float32
	ToolReset      float32
	NavDefault     float32
	ToolDefault    float32
	A1BorderLeft   float32
	A1BorderRight  float32
	All            bool
	ShowA          bool
	ShowC          bool
	Bounds         WorkbenchBounds
	Bounded        BoundedAlloc
	Target         WorkbenchAlloc
}

// PlanShell normalizes all ShellLayout skeleton dimensions (title bar, A1 rail,
// right-wing header, floating cards, resets, and RTL rail seam) and computes
// the bounded A2/B1/C1 workspace allocation.
func PlanShell(in ShellInput) ShellPlan {
	railPref := kernelbase.ClampNonNeg32(in.RailWidth)
	if railPref == 0 {
		railPref = defaultShellRailWidth
	}
	width := boundedWidth(in.Width, in.ViewportWidth)
	rail := min(railPref, width)
	workspace := max(0, width-rail)

	var titleBarHeight float32
	if in.HasTitleBar {
		titleBarHeight = kernelbase.ClampNonNeg32(in.TitleBarHeight)
		if titleBarHeight == 0 {
			titleBarHeight = defaultShellTitleBarH
		}
	}

	var headerHeight float32
	if in.HasHeader {
		headerHeight = kernelbase.ClampNonNeg32(in.HeaderHeight)
		if headerHeight == 0 {
			headerHeight = defaultShellHeaderH
		}
	}

	cardsMaxW := kernelbase.ClampNonNeg32(in.CardsMaxWidth)
	if cardsMaxW == 0 {
		cardsMaxW = defaultShellCardsMaxWidth
	}
	cardsTopInset := kernelbase.ClampNonNeg32(in.CardsTopInset)
	if cardsTopInset == 0 {
		cardsTopInset = defaultShellCardsTopInset
	}

	navReset := kernelbase.ClampNonNeg32(in.NavigationReset)
	if navReset == 0 {
		navReset = defaultShellNavReset
	}
	toolReset := kernelbase.ClampNonNeg32(in.ToolReset)
	if toolReset == 0 {
		toolReset = defaultShellToolReset
	}

	var navDefault, toolDefault float32
	if in.HasPrefs {
		navDefault = navReset
		toolDefault = toolReset
	}

	all := in.Pane == WorkbenchAll
	showA, showC := !in.NavClosed && all, !in.ToolClosed && all
	minPane := kernelbase.ClampNonNeg32(in.MinPane)

	bounds := resolveWorkbenchBounds(workspace, minPane, in.Bounds)
	bAlloc := computeBoundedAlloc(workspace, minPane, showA, showC, in.NavSaved, in.HasNavSaved, in.ToolSaved, in.HasToolSaved, navDefault, toolDefault, bounds)

	a1BorderRight, a1BorderLeft := min(1, rail), float32(0)
	if in.RTL {
		a1BorderRight, a1BorderLeft = 0, min(1, rail)
	}

	return ShellPlan{
		Width:          width,
		RailWidth:      rail,
		WorkspaceWidth: workspace,
		TitleBarHeight: titleBarHeight,
		HeaderHeight:   headerHeight,
		CardsMaxWidth:  cardsMaxW,
		CardsTopInset:  cardsTopInset,
		NavReset:       navReset,
		ToolReset:      toolReset,
		NavDefault:     navDefault,
		ToolDefault:    toolDefault,
		A1BorderLeft:   a1BorderLeft,
		A1BorderRight:  a1BorderRight,
		All:            all,
		ShowA:          showA,
		ShowC:          showC,
		Bounds:         bounds,
		Bounded:        bAlloc,
		Target:         bAlloc.Alloc,
	}
}

// ShellPlacement holds the resolved coordinates and single-pane visibility
// flags for the right-wing header (C2), navigation host (A2), and B1|C1 body.
type ShellPlacement struct {
	C2Start      float32
	NavTop       float32
	NavHostWidth float32
	BCTop        float32
	BWidth       float32
	HideNavHost  bool
	HideBC       bool
	HideB        bool
}

// PlanShellPlacement positions C2, A2, and the B1|C1 region for the current
// animated or settled allocation. In WorkbenchAll mode A2 spans full body
// height (Top=0) while C2 spans B1|C1; in single-pane modes C2 spans the full
// workspace and A2 drops beneath C2 so recovery controls remain reachable.
func PlanShellPlacement(cur WorkbenchAlloc, headerHeight float32, pane WorkbenchPane) ShellPlacement {
	cur = sanitizeAlloc(cur)
	headerHeight = kernelbase.NonNegFinite32(headerHeight)
	all := pane == WorkbenchAll
	navHostW := kernelbase.Saturate32(float64(cur.AW) + float64(cur.AGap))
	c2Start := navHostW
	navTop := float32(0)
	if !all {
		c2Start = 0
		navTop = headerHeight
	}
	return ShellPlacement{
		C2Start:      c2Start,
		NavTop:       navTop,
		NavHostWidth: navHostW,
		BCTop:        headerHeight,
		BWidth:       max(0, cur.BW),
		HideNavHost:  !all && pane != WorkbenchNavigation,
		HideBC:       pane == WorkbenchNavigation,
		HideB:        !all && pane != WorkbenchConversation,
	}
}
