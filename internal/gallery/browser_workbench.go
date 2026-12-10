package gallery

import (
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/ui/appearance"
)

const workbenchShowcasePath = "showcase/workbench"

// WindowControls wires optional native window actions (minimize, maximize)
// from the host application into fullscreen showcase routes.
type WindowControls struct {
	CanMinimize    func() bool
	Minimize       func()
	CanMaximize    func() bool
	ToggleMaximize func()
	IsMaximized    func() bool
}

// ConfigureWindowControls attaches host-provided native window controls.
func (s *State) ConfigureWindowControls(controls WindowControls) {
	s.windowControls = controls
}

func (s *State) openWorkbenchShowcase() {
	if s.Mode != "showcase" {
		s.workbenchReturnLoc = s.BrowserLocation()
	}
	s.leaveCurrentView()
	s.browserRemember(true)
	s.Mode = "showcase"
	s.Browser.InfoOpen = false
	s.Browser.NavigationOpen = false
	s.Browser.Palette.Open = false
	s.browserRemember(false)
}

func (s *State) closeWorkbenchShowcase() {
	target := s.workbenchReturnLoc
	s.workbenchReturnLoc = ""
	if target == "" || target == "#"+workbenchShowcasePath {
		s.browserNavigate(-1, "~")
		return
	}
	s.RestoreBrowserLocation(target)
	s.browserRemember(false)
}

func (s *State) renderWorkbenchShowcase(c *ui.Context) {
	if s.workbench == nil {
		s.workbench = workbench.New()
	}
	var onMinimize, onToggleMax func()
	if s.windowControls.Minimize != nil && (s.windowControls.CanMinimize == nil || s.windowControls.CanMinimize()) {
		onMinimize = s.windowControls.Minimize
	}
	if s.windowControls.ToggleMaximize != nil && (s.windowControls.CanMaximize == nil || s.windowControls.CanMaximize()) {
		onToggleMax = s.windowControls.ToggleMaximize
	}
	s.workbench.View(c, workbench.Host{
		OnExit:           s.closeWorkbenchShowcase,
		OnMinimize:       onMinimize,
		OnToggleMaximize: onToggleMax,
		IsMaximized:      s.windowControls.IsMaximized,
		RenderAppearance: func(c *ui.Context, maxWidth float32) {
			opts := s.appearanceSettingsOptions(maxWidth, false, false)
			opts.ViewportHeight = 0
			opts.FillHeight = false
			if maxWidth > 0 && maxWidth < opts.MaxWidth {
				opts.MaxWidth = maxWidth
			}
			appearance.SettingsPanel(c.Key("wb-appearance-panel"), &s.appearanceSettings, s.appearanceSettingsValue(), opts)
		},
	})
}
