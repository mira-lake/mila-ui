package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const originalSizeHeaderHeight = 44

func (s *State) originalSizeAction(c *ui.Context, key string) {
	c.Key(key)
	trigger := button.Button(c, galleryText(c.Locale(), "composerOriginalSizeOpen"), button.Options{
		Icon:  icons.Maximize(),
		Style: button.Style{Variant: button.Neutral, Size: button.Small},
	}).AlignSelf(ui.Start).OnClick(func() {
		s.Browser.OriginalSizeOpen = true
	})
	if s.Browser.RestoreOriginalSizeFocus {
		s.Browser.RestoreOriginalSizeFocus = false
		trigger.Focus()
	}
}

func (s *State) closeOriginalSize() {
	s.Browser.OriginalSizeOpen = false
	s.Browser.RestoreOriginalSizeFocus = true
}

func (s *State) originalSizeHeader(c *ui.Context, key string, w, h float32) {
	ui.Row(c).FillWidth().Height(originalSizeHeaderHeight).Shrink(0).Padding(0, theme.SpaceControl).
		Gap(theme.SpaceControl).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.5)).Children(func() {
		c.Key(key)
		button.Button(c, galleryText(c.Locale(), "composerOriginalSizeBack"), button.Options{
			Icon:  icons.ArrowLeft(),
			Style: button.Style{Variant: button.Quiet, Size: button.Small},
		}).AutoFocus().OnClick(s.closeOriginalSize)
		ui.Spacer(c)
		ui.Text(c, fmt.Sprintf("%.0f × %.0f DIP", w, h)).FontSize(theme.TokensOf(c).Typography.Caption).
			FontFeatures("tnum").TextColor(c.Theme().TextMuted).SingleLine()
	})
}
