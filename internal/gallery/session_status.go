package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
)

const sessionStatusID = "session-status-standard"

var sessionStatusTones = []session.Tone{
	session.Running, session.Waiting,
	session.Agents, session.Unread, session.Idle,
	session.Hibernated, session.Offline, session.Error, session.Unknown,
}

type sessionStatusDemo struct {
	Tone, Semantics, Saturation  *ui.Signal[string]
	Unread, QueuePaused, Reduced *ui.Signal[bool]
	initialized                  bool
}
type sessionStatusFamily struct{ Form, Module, Preview sessionStatusDemo }

func sessionStatusCopy(locale, key string) string { return galleryText(locale, "sessionStandard"+key) }

func (d *sessionStatusDemo) init() {
	if !d.initialized {
		d.Tone = ui.NewSignal(string(session.Running))
		d.Semantics = ui.NewSignal("full")
		d.Saturation = ui.NewSignal("standard")
		d.Unread = ui.NewSignal(true)
		d.QueuePaused = ui.NewSignal(false)
		d.Reduced = ui.NewSignal(false)
		d.initialized = true
	}
}

func (d *sessionStatusDemo) semantics() session.DotSemantics {
	return navDotSemantics(d.Semantics.Get())
}

func (d *sessionStatusDemo) saturation() session.DotSaturation {
	switch d.Saturation.Get() {
	case "soft":
		return session.DotSoft
	case "mono":
		return session.DotMonochrome
	default:
		return session.DotStandard
	}
}

func sessionBodySize() style.Attr {
	tok := theme.TokensOf()
	return paintutil.BodySize(tok)
}

func sessionCaptionSize() style.Attr {
	tok := theme.TokensOf()
	return paintutil.CaptionSize(tok)
}

func sessionStatusLegendText(locale string, tone session.Tone, sem session.DotSemantics, sat session.DotSaturation) string {
	if sem == session.DotMinimal {
		return sessionStatusCopy(locale, "Minimal"+string(tone))
	}
	if sat == session.DotMonochrome {
		return galleryText(locale, "sessionStandardMono"+string(tone), map[string]any{"status": i18n.SessionStatusTextFor(locale, string(tone))})
	}
	return sessionStatusCopy(locale, string(tone))
}

func renderSessionStatus(d *sessionStatusDemo) {
	c := ui.Current()
	d.init()
	tone := func() session.Tone { return session.Tone(d.Tone.Get()) }
	ui.Row().Style(style.Width(style.Fill), style.MaxWidth(420), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceControl)).Children(func() {
		session.ProgramTag("Codex", func() bool { return session.HasUnread(tone(), d.Unread.Get()) }).Style(style.Width(54), style.NoShrink(true))
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(theme.SpaceMicro)).Children(func() {
			ui.Text(liveText(sessionStatusCopy, "Sample")).Style(sessionBodySize(), style.FontWeight(500))
			ui.Text(func() string {
				captionTone := tone()
				if captionTone == session.Idle && d.Unread.Get() {
					captionTone = session.Unread
				}
				caption := session.StatusText(captionTone)
				if d.QueuePaused.Get() {
					caption += " · " + sessionStatusCopy(c.Locale(), "QueuePausedShort")
				}
				return caption
			}).Style(sessionCaptionSize(), style.TextColor(style.Palette.TextMuted))
		})
		dotKey := func() uint64 {
			return uint64(d.semantics())<<2 | uint64(d.saturation())
		}
		galleryWithReduced(d.Reduced, func() {
			ui.DynamicOn(dotKey, func(k uint64) {
				session.StatusDot(tone, session.StatusOptions{
					Unread: d.Unread.Get, QueuePaused: d.QueuePaused.Get, ReservePauseSlot: true,
					Semantics: session.DotSemantics(k >> 2), Saturation: session.DotSaturation(k & 3),
				})
			})
		})
	})
}

func (s *State) sessionStatusDetail() documentDetail {
	d := &s.SessionStatuses.Form
	if s.Browser.ModuleStageOnly {
		d = &s.SessionStatuses.Module
	}
	d.init()
	var code string
	if !s.Browser.ModuleStageOnly {
		code = compiledExample("SessionStatus-01")
	}
	return documentDetail{
		Stages: []documentStage{
			{
				ID:      "usage",
				Title:   sessionStatusCopy(s.locale, "Example"),
				Preview: func(_ float32) { renderSessionStatus(d) },
				Settings: func() {
					c := ui.Current()
					setting := func(label prop.Text, control func(prop.Text)) {
						ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceMicro)).Children(func() {
							ui.Text(label).Style(sessionCaptionSize(), style.TextColor(style.Palette.TextMuted)).AccessHidden(true)
							control(label)
						})
					}
					setting(liveText(sessionStatusCopy, "State"), func(label prop.Text) {
						picker.Select(d.Tone, func() []picker.SelectOption {
							options := make([]picker.SelectOption, 0, len(sessionStatusTones))
							for _, tone := range sessionStatusTones {
								options = append(options, picker.SelectOption{ID: string(tone), Label: session.StatusText(tone)})
							}
							return options
						}, picker.SelectOptions{Label: label, OnChange: func() {
							if d.Tone.Peek() == string(session.Unread) {
								d.Unread.Set(true)
							}
						}})
					})
					checkbox.Checkbox(d.Unread, checkbox.Options{Label: liveText(sessionStatusCopy, "Unread")}).OnChange(func() {
						if !d.Unread.Peek() && d.Tone.Peek() == string(session.Unread) {
							d.Tone.Set(string(session.Idle))
						}
					})
					checkbox.Checkbox(d.QueuePaused, checkbox.Options{Label: liveText(sessionStatusCopy, "QueuePaused")})

					setting(liveText(navSettingsCopy, "DotSemanticsTitle"), func(label prop.Text) {
						segmented.Segmented(d.Semantics, func() []segmented.SegmentOption { return navDotSemanticsOptions(c.Locale()) }, segmented.Options{Label: label, Size: button.Small, Block: true})
					})
					setting(liveText(navSettingsCopy, "DotSaturationTitle"), func(label prop.Text) {
						segmented.Segmented(d.Saturation, func() []segmented.SegmentOption { return navDotSaturationOptions(c.Locale()) }, segmented.Options{Label: label, Size: button.Small, Block: true})
					})
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: liveText(sessionStatusCopy, "Reduced")})
					ui.Text(liveText(sessionStatusCopy, "ReadRule")).Style(sessionCaptionSize(), style.TextColor(style.Palette.TextMuted))
				},
			},
			{
				ID:    "states",
				Title: sessionStatusCopy(s.locale, "States"),
				Preview: func(_ float32) {
					c := ui.Current()
					tokens := theme.TokensOf()
					ui.Column().Style(
						style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(560), style.Padding(14, 16), style.Gap(theme.SpaceControl),
						style.Dynamic(func() style.Attr {
							tok := tokens.Get()
							cardBG := tok.Surface.Subtle
							if tok.Mode == theme.AppearanceBlack {
								cardBG = tok.Surface.Canvas
							}
							return style.Of(style.Radius(tok.Radius.Panel), style.Background(cardBG), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Subtle))
						}),
					).Children(func() {
						dotKey := func() uint64 {
							return uint64(d.semantics())<<2 | uint64(d.saturation())
						}
						galleryWithReduced(d.Reduced, func() {
							ui.DynamicOn(dotKey, func(k uint64) {
								sem := session.DotSemantics(k >> 2)
								sat := session.DotSaturation(k & 3)
								tones := sessionStatusTones
								if sem == session.DotMinimal {
									tones = []session.Tone{session.Running, session.Waiting, session.Error, session.Unknown, session.Idle}
								}
								for _, tone := range tones {
									tone := tone
									ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(theme.SpaceControl)).Children(func() {
										session.StatusDot(func() session.Tone { return tone }, session.StatusOptions{
											QueuePaused:      d.QueuePaused.Get,
											ReservePauseSlot: true,
											Semantics:        sem,
											Saturation:       sat,
										}).Style(style.Margin(3, 0, 0, 0))
										ui.Text(func() string {
											return sessionStatusLegendText(c.Locale(), tone, sem, sat)
										}).Style(sessionBodySize(), style.LineHeight(1.5), style.MinWidth(0), style.Grow(1))
									})
								}
							})
						}, style.Width(style.Fill), style.MinWidth(0))
					})
				},
			},
		},
		Code: code,
	}
}

func sessionStatusCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 251, ID: sessionStatusID, Name: sessionStatusCopy("zh-Hans", "Name"), ShortName: sessionStatusCopy("zh-Hans", "Name"), Purpose: sessionStatusCopy("zh-Hans", "Description"), NavigationGroup: "视觉标准", NavigationModule: "会话状态", Category: "反馈与状态", Topic: "session-status", Guide: "session-status", sourceFile: "session_status.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.sessionStatusDetail() }}
}
