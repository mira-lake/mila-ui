package splitcore_test

import (
	"math"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
)

func TestResolveChromeStyle(t *testing.T) {
	for _, goos := range []string{"darwin", "js", "wasip1", "windows", "linux", ""} {
		for _, explicit := range []splitcore.ChromeStyle{splitcore.ChromeWindows, splitcore.ChromeMac, splitcore.ChromeWeb} {
			if got := splitcore.ResolveChromeStyle(explicit, goos); got != explicit {
				t.Fatalf("ResolveChromeStyle(%v, %q) = %v, want %v", explicit, goos, got, explicit)
			}
		}
	}

	cases := []struct {
		goos string
		want splitcore.ChromeStyle
	}{
		{"darwin", splitcore.ChromeMac},
		{"js", splitcore.ChromeWeb},
		{"wasip1", splitcore.ChromeWeb},
		{"windows", splitcore.ChromeWindows},
		{"linux", splitcore.ChromeWindows},
		{"", splitcore.ChromeWindows},
	}
	for _, tc := range cases {
		if got := splitcore.ResolveChromeStyle(splitcore.ChromeAuto, tc.goos); got != tc.want {
			t.Fatalf("ChromeAuto on %q = %v, want %v", tc.goos, got, tc.want)
		}
		if got := splitcore.ResolveChromeStyle(splitcore.ChromeStyle(99), tc.goos); got != tc.want {
			t.Fatalf("invalid ChromeStyle on %q = %v, want %v", tc.goos, got, tc.want)
		}
	}
}

func TestPlanTitleBarThreePlatforms(t *testing.T) {
	// Web: zero-footprint, hidden, no slots or caption controls.
	web := splitcore.PlanTitleBar(splitcore.TitleBarInput{
		Chrome:            splitcore.ChromeAuto,
		GOOS:              "wasip1",
		SystemLeftInset:   76,
		SystemRightInset:  12,
		HasLeading:        true,
		HasWindowControls: true,
	})
	if web.Visible || web.ShowWindowControls || web.MacLeftInset != 0 {
		t.Fatalf("web plan = %+v", web)
	}

	// macOS windowed: reserves traffic lights, omits Windows caption controls.
	mac := splitcore.PlanTitleBar(splitcore.TitleBarInput{
		Chrome:            splitcore.ChromeAuto,
		GOOS:              "darwin",
		SystemLeftInset:   76,
		SystemRightInset:  12,
		HasLeading:        true,
		HasWindowControls: true,
	})
	if !mac.Visible || mac.Height != 34 || mac.RailWidth != 44 {
		t.Fatalf("mac plan metrics = %+v", mac)
	}
	if mac.MacLeftInset != 76 || mac.MacRightInset != 12 || mac.LeadingAlignsToRail || mac.ShowWindowControls || !mac.ShowMacRightSpacer {
		t.Fatalf("mac windowed clearances = %+v", mac)
	}

	// macOS fullscreen (Left=0): Leading falls back to centering over RailWidth.
	macFS := splitcore.PlanTitleBar(splitcore.TitleBarInput{
		Chrome:     splitcore.ChromeMac,
		HasLeading: true,
	})
	if !macFS.Visible || !macFS.LeadingAlignsToRail || macFS.ShowMacRightSpacer || macFS.MacLeftInset != 0 {
		t.Fatalf("mac fullscreen = %+v", macFS)
	}

	// Windows / Linux: ignores system mac insets, shows WindowControls, aligns Leading to RailWidth.
	win := splitcore.PlanTitleBar(splitcore.TitleBarInput{
		Chrome:            splitcore.ChromeAuto,
		GOOS:              "windows",
		Height:            40,
		RailWidth:         52,
		SystemLeftInset:   76,
		SystemRightInset:  12,
		HasLeading:        true,
		HasWindowControls: true,
	})
	if !win.Visible || win.Height != 40 || win.RailWidth != 52 {
		t.Fatalf("windows plan metrics = %+v", win)
	}
	if win.MacLeftInset != 0 || win.MacRightInset != 0 || !win.LeadingAlignsToRail || !win.ShowWindowControls || win.ShowMacRightSpacer {
		t.Fatalf("windows plan controls = %+v", win)
	}

	// Non-finite dimensions fall back to safe defaults.
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	sanitized := splitcore.PlanTitleBar(splitcore.TitleBarInput{
		Chrome:           splitcore.ChromeMac,
		Height:           nan,
		RailWidth:        inf,
		SystemLeftInset:  -10,
		SystemRightInset: nan,
	})
	if sanitized.Height != 34 || sanitized.RailWidth != 44 || sanitized.MacLeftInset != 0 || sanitized.MacRightInset != 0 {
		t.Fatalf("sanitized plan = %+v", sanitized)
	}
}

func TestWindowCaptionWidth(t *testing.T) {
	if got := splitcore.WindowCaptionWidth(54); got != 54 {
		t.Fatalf("WindowCaptionWidth(54) = %v, want 54", got)
	}
	for _, bad := range []float32{0, -10, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		if got := splitcore.WindowCaptionWidth(bad); got != 46 {
			t.Fatalf("WindowCaptionWidth(%v) = %v, want 46", bad, got)
		}
	}
}

func TestPlanShellAndPlacement(t *testing.T) {
	// Desktop shell with TitleBar, ToolSwitch, and Prefs defaults.
	desktop := splitcore.PlanShell(splitcore.ShellInput{
		Width:       1440,
		HasTitleBar: true,
		HasHeader:   true,
		HasPrefs:    true,
		Pane:        splitcore.WorkbenchAll,
		MinPane:     40,
	})
	if desktop.RailWidth != 52 || desktop.WorkspaceWidth != 1388 {
		t.Fatalf("rail/workspace = (%v,%v), want (52,1388)", desktop.RailWidth, desktop.WorkspaceWidth)
	}
	if desktop.TitleBarHeight != 34 || desktop.HeaderHeight != 38 || desktop.CardsMaxWidth != 280 || desktop.CardsTopInset != 16 {
		t.Fatalf("default metrics = %+v", desktop)
	}
	if desktop.NavDefault != 280 || desktop.ToolDefault != 340 || desktop.Bounded.Alloc.AW != 280 || desktop.Bounded.Alloc.CW != 340 {
		t.Fatalf("prefs defaults = %+v", desktop)
	}
	if desktop.A1BorderLeft != 0 || desktop.A1BorderRight != 1 {
		t.Fatalf("LTR A1 borders = (%v,%v), want (0,1)", desktop.A1BorderLeft, desktop.A1BorderRight)
	}

	// RTL shell flips A1 border cleanly; web shell omits TitleBar/Header heights.
	rtlWeb := splitcore.PlanShell(splitcore.ShellInput{
		Width:       1200,
		HasTitleBar: false,
		HasHeader:   false,
		RTL:         true,
		Pane:        splitcore.WorkbenchAll,
		MinPane:     40,
	})
	if rtlWeb.TitleBarHeight != 0 || rtlWeb.HeaderHeight != 0 {
		t.Fatalf("omitted bar heights = (%v,%v), want (0,0)", rtlWeb.TitleBarHeight, rtlWeb.HeaderHeight)
	}
	if rtlWeb.A1BorderLeft != 1 || rtlWeb.A1BorderRight != 0 {
		t.Fatalf("RTL A1 borders = (%v,%v), want (1,0)", rtlWeb.A1BorderLeft, rtlWeb.A1BorderRight)
	}

	// Ultra-narrow shell clamps RailWidth to Width and keeps WorkspaceWidth = 0.
	tiny := splitcore.PlanShell(splitcore.ShellInput{
		Width:   20,
		MinPane: 40,
		Pane:    splitcore.WorkbenchAll,
	})
	if tiny.RailWidth != 20 || tiny.WorkspaceWidth != 0 {
		t.Fatalf("tiny shell = %+v", tiny)
	}

	// Placement in WorkbenchAll vs single-pane modes.
	allPlace := splitcore.PlanShellPlacement(desktop.Bounded.Alloc, desktop.HeaderHeight, splitcore.WorkbenchAll)
	if allPlace.C2Start != 281 || allPlace.NavTop != 0 || allPlace.NavHostWidth != 281 || allPlace.BCTop != 38 || allPlace.HideNavHost || allPlace.HideBC || allPlace.HideB {
		t.Fatalf("all placement = %+v", allPlace)
	}

	navPlace := splitcore.PlanShellPlacement(desktop.Bounded.Alloc, desktop.HeaderHeight, splitcore.WorkbenchNavigation)
	if navPlace.C2Start != 0 || navPlace.NavTop != 38 || navPlace.HideNavHost || !navPlace.HideBC || !navPlace.HideB {
		t.Fatalf("nav single-pane placement = %+v", navPlace)
	}

	convPlace := splitcore.PlanShellPlacement(desktop.Bounded.Alloc, desktop.HeaderHeight, splitcore.WorkbenchConversation)
	if convPlace.C2Start != 0 || convPlace.NavTop != 38 || !convPlace.HideNavHost || convPlace.HideBC || convPlace.HideB {
		t.Fatalf("conv single-pane placement = %+v", convPlace)
	}

	toolPlace := splitcore.PlanShellPlacement(desktop.Bounded.Alloc, desktop.HeaderHeight, splitcore.WorkbenchTool)
	if toolPlace.C2Start != 0 || toolPlace.NavTop != 38 || !toolPlace.HideNavHost || toolPlace.HideBC || !toolPlace.HideB {
		t.Fatalf("tool single-pane placement = %+v", toolPlace)
	}

	// Unknown pane value (255) hides A2 and B1 while keeping C2 full-width reachable.
	unknownPlace := splitcore.PlanShellPlacement(desktop.Bounded.Alloc, desktop.HeaderHeight, splitcore.WorkbenchPane(255))
	if unknownPlace.C2Start != 0 || unknownPlace.NavTop != 38 || !unknownPlace.HideNavHost || unknownPlace.HideBC || !unknownPlace.HideB {
		t.Fatalf("WorkbenchPane(255) placement = %+v", unknownPlace)
	}
}
