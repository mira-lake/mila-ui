package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const originalSizeHeaderHeight = 44

func (s *State) originalSizeAction(key string) {
	trigger := button.Button(browserLabel("composerOriginalSizeOpen"), button.Options{
		Icon:  icons.Maximize,
		Style: button.Style{Variant: button.Neutral, Size: button.Small},
	}).Key(key).Style(style.AlignSelf(style.Start)).OnClick(func() {
		s.Browser.OriginalSizeOpen = true
		s.Browser.original.Set(true)
	})
	if s.Browser.RestoreOriginalSizeFocus {
		s.Browser.RestoreOriginalSizeFocus = false
		trigger.AutoFocus()
	}
}

func (s *State) closeOriginalSize() {
	s.Browser.OriginalSizeOpen = false
	s.Browser.RestoreOriginalSizeFocus = true
	s.Browser.original.Set(false)
}

func (s *State) originalSizeHeader(key string) {
	c := ui.Current()
	ui.Row().Style(style.Width(style.Fill), style.Height(originalSizeHeaderHeight), style.NoShrink(true), style.Padding(0, theme.SpaceControl), style.Gap(theme.SpaceControl), style.Align(style.Center), style.BorderColor(style.Palette.Border.Alpha(.5)), style.BorderWidth(0, 0, 1, 0)).Children(func() {
		button.Button(browserLabel("composerOriginalSizeBack"), button.Options{
			Icon:  icons.ArrowLeft,
			Style: button.Style{Variant: button.Quiet, Size: button.Small},
		}).Key(key).AutoFocus().OnClick(s.closeOriginalSize)
		ui.Spacer()
		tok := theme.TokensOf()
		size := c.Size()
		ui.Text(func() string { d := size.Get(); return fmt.Sprintf("%.0f × %.0f DIP", d.Width, d.Height) }).Style(paintutil.CaptionSize(tok), style.FontFeatures("tnum"), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
	})
}

func (s *State) browserOriginalSize() {
	switch catalogEntry(s.window.route.Peek().code).key {
	case composerAttachmentsID:
		s.composerOriginalSize()
	case composerConversationID:
		s.composerConversationOriginalSize()
	case "plan-review":
		s.planReviewOriginalSize()
	case shellLayoutID:
		s.shellLayoutOriginalSize(shellPlatformWindows)
	case shellLayoutMacID:
		s.shellLayoutOriginalSize(shellPlatformMac)
	case shellLayoutWebID:
		s.shellLayoutOriginalSize(shellPlatformWeb)
	case quotaPoolWorkbenchID:
		s.quotaPoolWorkbenchOriginalSize()
	}
}
