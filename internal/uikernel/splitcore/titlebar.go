package splitcore

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

const (
	defaultTitleBarHeight     float32 = 34
	defaultTitleBarRailWidth  float32 = 44
	defaultWindowCaptionWidth float32 = 46
)

// ChromeStyle selects which platform window chrome a desktop title bar renders.
type ChromeStyle uint8

const (
	// ChromeAuto resolves to ChromeMac on darwin, ChromeWeb on js and wasip1,
	// and ChromeWindows on all other desktop targets.
	ChromeAuto ChromeStyle = iota
	// ChromeWindows aligns Leading over RailWidth and renders optional
	// right-edge window caption controls.
	ChromeWindows
	// ChromeMac reserves macOS traffic-light insets and omits Windows caption
	// controls.
	ChromeMac
	// ChromeWeb represents a browser host with no native window title bar chrome.
	ChromeWeb
)

// ResolveChromeStyle resolves ChromeAuto for the given GOOS target: darwin maps
// to ChromeMac, js and wasip1 map to ChromeWeb, and all other targets map to
// ChromeWindows. Explicit ChromeStyle values are returned unchanged.
func ResolveChromeStyle(style ChromeStyle, goos string) ChromeStyle {
	switch style {
	case ChromeWindows, ChromeMac, ChromeWeb:
		return style
	default:
		switch goos {
		case "darwin":
			return ChromeMac
		case "js", "wasip1":
			return ChromeWeb
		default:
			return ChromeWindows
		}
	}
}

// TitleBarInput supplies the requested platform chrome, runtime GOOS,
// dimensions, system traffic-light insets, and slot presence for TitleBar.
type TitleBarInput struct {
	Chrome            ChromeStyle
	GOOS              string
	Height            float32
	RailWidth         float32
	SystemLeftInset   float32
	SystemRightInset  float32
	SystemBottom      float32
	HasLeading        bool
	HasWindowControls bool
}

// TitleBarPlan holds the resolved platform chrome geometry, traffic-light
// reservations, leading rail alignment, and caption-control visibility.
type TitleBarPlan struct {
	Visible             bool
	Height              float32
	RailWidth           float32
	MacLeftInset        float32
	MacRightInset       float32
	ShowLeading         bool
	LeadingAlignsToRail bool
	ShowWindowControls  bool
	ShowMacRightSpacer  bool
}

// PlanTitleBar resolves 3-platform desktop window title bar geometry:
//   - ChromeWeb produces Visible=false (zero footprint, no slots or caption controls).
//   - ChromeMac reserves SystemLeftInset and SystemRightInset for traffic lights
//     and uses SystemBottom as the minimum height. It aligns Leading to RailWidth
//     when SystemLeftInset is zero and omits Windows caption controls.
//   - ChromeWindows aligns Leading over RailWidth and shows WindowControls when supplied.
func PlanTitleBar(in TitleBarInput) TitleBarPlan {
	chrome := ResolveChromeStyle(in.Chrome, in.GOOS)
	if chrome == ChromeWeb {
		return TitleBarPlan{
			Visible: false,
		}
	}

	height := kernelbase.ClampNonNeg32(in.Height)
	if height == 0 {
		height = defaultTitleBarHeight
	}
	railWidth := kernelbase.ClampNonNeg32(in.RailWidth)
	if railWidth == 0 {
		railWidth = defaultTitleBarRailWidth
	}

	var macLeft, macRight float32
	if chrome == ChromeMac {
		height = max(height, kernelbase.ClampNonNeg32(in.SystemBottom))
		macLeft = kernelbase.ClampNonNeg32(in.SystemLeftInset)
		macRight = kernelbase.ClampNonNeg32(in.SystemRightInset)
	}

	showWinControls := chrome == ChromeWindows && in.HasWindowControls
	return TitleBarPlan{
		Visible:             true,
		Height:              height,
		RailWidth:           railWidth,
		MacLeftInset:        macLeft,
		MacRightInset:       macRight,
		ShowLeading:         in.HasLeading,
		LeadingAlignsToRail: in.HasLeading && macLeft == 0,
		ShowWindowControls:  showWinControls,
		ShowMacRightSpacer:  !showWinControls && macRight > 0,
	}
}

// WindowCaptionWidth returns the sanitized desktop window caption button width
// in DIPs, defaulting invalid or overflowing three-button widths to 46 DIP.
func WindowCaptionWidth(proposed float32) float32 {
	w := kernelbase.ClampNonNeg32(proposed)
	if w == 0 || kernelbase.ClampNonNeg32(3*w) == 0 {
		return defaultWindowCaptionWidth
	}
	return w
}
