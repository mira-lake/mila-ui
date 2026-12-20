package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/ui/appearance"
)

const (
	workbenchShowcasePath   = "showcase/workbench"
	workbenchLongLocation   = "#" + workbenchShowcasePath + "?history=long"
	workbenchReportLocation = "#" + workbenchShowcasePath + "?history=report"
	workbenchPagingLocation = "#" + workbenchShowcasePath + "?history=paging"
)

func isWorkbenchLocation(loc string) bool {
	switch loc {
	case "#" + workbenchShowcasePath, workbenchLongLocation, workbenchReportLocation, workbenchPagingLocation:
		return true
	}
	return false
}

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
	s.enterWorkbench("")
	s.browserRemember(false)
}

func (s *State) enterWorkbench(history string) {
	s.Mode = "showcase"
	s.workbenchLocation = "#" + workbenchShowcasePath
	if loc := s.workbenchLocation + "?history=" + history; isWorkbenchLocation(loc) {
		s.workbenchLocation = loc
	}
	if s.workbench != nil {
		s.selectWorkbenchExample()
	}
	b := &s.Browser
	b.AppearanceDrawerOpen = false
	s.drawerChanged()
	b.Palette.Open.Set(false)
	b.info.Set(false)
	b.navigation.Set(false)
	s.routeChanged()
	b.original.Set(false)
}

func (s *State) selectWorkbenchExample() {
	switch s.workbenchLocation {
	case workbenchLongLocation:
		s.workbench.OpenLongSession()
	case workbenchReportLocation:
		s.workbench.OpenReportSession()
	case workbenchPagingLocation:
		s.workbench.OpenPagingSession()
	}
}

func (s *State) closeWorkbenchShowcase() {
	target := s.workbenchReturnLoc
	s.workbenchReturnLoc = ""
	if target == "" || isWorkbenchLocation(target) {
		s.browserNavigate(-1, "~")
		return
	}
	s.RestoreBrowserLocation(target)
	s.browserRemember(false)
}

func (s *State) renderWorkbenchShowcase() {
	if s.workbench == nil {
		s.workbench = workbench.New()
		s.selectWorkbenchExample()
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
			appearance.SettingsPanel(&s.appearanceSettings, memoAppearanceSettings(s.liveSettings), opts).Key("wb-appearance-panel").
				Style(style.MaxWidth(func() float32 { return min(opts.MaxWidth, width()) }))
		},
	})
}
