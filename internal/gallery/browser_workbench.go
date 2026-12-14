package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	s.enterWorkbench()
	s.browserRemember(false)
}

func (s *State) enterWorkbench() {
	s.Mode = "showcase"
	b := &s.Browser
	b.AppearanceDrawerOpen = false
	s.drawerChanged()
	b.Palette.Open.Set(false)
	b.info.Set(false)
	b.navigation.Set(false)
	s.routeChanged()
	b.original.Set(false)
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

func (s *State) renderWorkbenchShowcase() {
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
	s.workbench.View(workbench.Host{
		OnExit:           s.closeWorkbenchShowcase,
		OnMinimize:       onMinimize,
		OnToggleMaximize: onToggleMax,
		IsMaximized:      s.windowControls.IsMaximized,
		RenderAppearance: func(width func() float32) {
			opts := s.appearanceSettingsOptions(false, false)
			appearance.SettingsPanel(&s.appearanceSettings, readers.Memo(s.liveSettings), opts).Key("wb-appearance-panel").
				Style(style.MaxWidth(func() float32 { return min(opts.MaxWidth, width()) }))
		},
	})
}
