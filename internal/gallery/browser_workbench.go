package gallery

import (
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

const workbenchShowcasePath = "showcase/workbench"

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
	s.workbench.View(c, workbench.Host{
		OnExit: s.closeWorkbenchShowcase,
		AppearanceMode: func() uitheme.AppearanceMode {
			return s.appearanceSelection
		},
		OnAppearance: s.selectAppearance,
		SetLocale:    s.setLocale,
		OnResetZoom: func() {
			s.setZoom(1)
		},
		CodeStyle: func() codeblock.CodeStyle {
			return s.effectiveCodeStyle()
		},
	})
}
