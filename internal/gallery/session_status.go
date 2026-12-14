package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const sessionStatusID = "session-status-standard"

var sessionStatusTones = []status.SessionTone{
	status.SessionRunning, status.SessionWaiting,
	status.SessionAgents, status.SessionUnread, status.SessionIdle,
	status.SessionHibernated, status.SessionOffline, status.SessionError, status.SessionUnknown,
}

type sessionStatusCodeKey struct {
	Tone                         string
	Semantics, Saturation        string
	Unread, QueuePaused, Reduced bool
}
type sessionStatusDemo struct {
	Tone, Semantics, Saturation  *ui.Signal[string]
	Unread, QueuePaused, Reduced *ui.Signal[bool]
	initialized                  bool
	code                         exampleCodeCache
}
type sessionStatusFamily struct{ Form, Module, Preview sessionStatusDemo }

func sessionStatusCopy(locale, key string) string { return galleryText(locale, "sessionStandard"+key) }

func (d *sessionStatusDemo) init() {
	if !d.initialized {
		d.Tone = ui.NewSignal(string(status.SessionRunning))
		d.Semantics = ui.NewSignal("full")
		d.Saturation = ui.NewSignal("standard")
		d.Unread = ui.NewSignal(true)
		d.QueuePaused = ui.NewSignal(false)
		d.Reduced = ui.NewSignal(false)
		d.initialized = true
	}
}

func (d *sessionStatusDemo) semantics() status.SessionDotSemantics {
	if d.Semantics.Get() == "focused" {
		return status.SessionDotFocused
	}
	return status.SessionDotFull
}

func (d *sessionStatusDemo) saturation() status.SessionDotSaturation {
	switch d.Saturation.Get() {
	case "soft":
		return status.SessionDotSoft
	case "mono":
		return status.SessionDotMonochrome
	default:
		return status.SessionDotStandard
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

func renderSessionStatus(d *sessionStatusDemo) {
	c := ui.Current()
	d.init()
	tone := func() status.SessionTone { return status.SessionTone(d.Tone.Get()) }
	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceControl)).Children(func() {
		status.SessionProgramTag("Codex", func() bool { return status.SessionHasUnread(tone(), d.Unread.Get()) }).Style(style.Width(54), style.NoShrink(true))
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(theme.SpaceMicro)).Children(func() {
			ui.Text(sessionStatusCopy(c.Locale(), "Sample")).Style(sessionBodySize(), style.FontWeight(500))
			ui.Text(func() string {
				captionTone := tone()
				if captionTone == status.SessionIdle && d.Unread.Get() {
					captionTone = status.SessionUnread
				}
				caption := status.SessionStatusTextIn(c, captionTone)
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
				status.SessionStatusDot(tone, status.SessionStatusOptions{
					Unread: d.Unread.Get, QueuePaused: d.QueuePaused.Get, ReservePauseSlot: true,
					Semantics: status.SessionDotSemantics(k >> 2), Saturation: status.SessionDotSaturation(k & 3),
				})
			})
		})
	})
}

func sessionStatusSource(d *sessionStatusDemo) string {
	d.init()
	key := sessionStatusCodeKey{d.Tone.Get(), d.Semantics.Get(), d.Saturation.Get(), d.Unread.Get(), d.QueuePaused.Get(), d.Reduced.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		extra := ""
		if d.semantics() == status.SessionDotFocused {
			extra += " Semantics: status.SessionDotFocused,"
		}
		switch d.saturation() {
		case status.SessionDotSoft:
			extra += " Saturation: status.SessionDotSoft,"
		case status.SessionDotMonochrome:
			extra += " Saturation: status.SessionDotMonochrome,"
		}
		unreadExpr := "prop.False"
		if key.Unread {
			unreadExpr = "prop.True"
		}
		pausedExpr := "prop.False"
		if key.QueuePaused {
			pausedExpr = "prop.True"
		}
		dotCall := fmt.Sprintf("status.SessionStatusDot(func() status.SessionTone { return status.SessionTone(%q) }, status.SessionStatusOptions{\n    Unread: %s, QueuePaused: %s, ReservePauseSlot: true,%s\n})", key.Tone, unreadExpr, pausedExpr, extra)
		if key.Reduced {
			dotCall = "theme.WithReducedMotion(ui.NewSignal(true), func() {\n" + dotCall + "\n})"
		}
		return fmt.Sprintf("status.SessionProgramTag(\"Codex\", %t)\n%s", key.Unread || key.Tone == string(status.SessionUnread), dotCall)
	})
}

func (s *State) sessionStatusDetail() documentDetail {
	d := &s.SessionStatuses.Form
	if s.Browser.ModuleStageOnly {
		d = &s.SessionStatuses.Module
	}
	d.init()
	var code func() string
	if !s.Browser.ModuleStageOnly {
		code = func() string {
			return "// Session row status\n" + sessionStatusSource(d) + "\n\n// Supply the observed tone and optional queue pause flag\nstatus.SessionStatusDot(func() status.SessionTone { return observedTone }, status.SessionStatusOptions{\n    QueuePaused: prop.Flag(queuePaused), ReservePauseSlot: true,\n})\nui.Text(func() string { return status.SessionStatusText(observedTone) })"
		}
	}
	return documentDetail{
		Stages: []documentStage{
			{
				ID:      "usage",
				Title:   sessionStatusCopy(s.locale, "Example"),
				Preview: func(_ float32) { renderSessionStatus(d) },
				Settings: func() {
					c := ui.Current()
					locale := c.Locale()
					options := make([]picker.SelectOption, 0, len(sessionStatusTones))
					for _, tone := range sessionStatusTones {
						options = append(options, picker.SelectOption{ID: string(tone), Label: status.SessionStatusText(tone)})
					}
					picker.Select(d.Tone, options, picker.SelectOptions{Label: prop.Str(sessionStatusCopy(locale, "State")), OnChange: func() {
						if d.Tone.Peek() == string(status.SessionUnread) {
							d.Unread.Set(true)
						}
					}})
					checkbox.Checkbox(d.Unread, checkbox.Options{Label: prop.Str(sessionStatusCopy(locale, "Unread"))}).OnChange(func() {
						if !d.Unread.Peek() && d.Tone.Peek() == string(status.SessionUnread) {
							d.Tone.Set(string(status.SessionIdle))
						}
					})
					checkbox.Checkbox(d.QueuePaused, checkbox.Options{Label: prop.Str(sessionStatusCopy(locale, "QueuePaused"))})

					segmented.Segmented(d.Semantics, navDotSemanticsOptions(locale), segmented.Options{
						Label: prop.Str(navWorkbenchCopy(locale, "DotSemanticsLabel")), Size: button.Small, Block: true,
					})
					segmented.Segmented(d.Saturation, navDotSaturationOptions(locale), segmented.Options{
						Label: prop.Str(navWorkbenchCopy(locale, "DotSaturationLabel")), Size: button.Small, Block: true,
					})
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: prop.Str(sessionStatusCopy(locale, "Reduced"))})
					ui.Text(sessionStatusCopy(locale, "ReadRule")).Style(sessionCaptionSize(), style.TextColor(style.Palette.TextMuted))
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
								sem := status.SessionDotSemantics(k >> 2)
								sat := status.SessionDotSaturation(k & 3)
								for _, tone := range sessionStatusTones {
									tone := tone
									ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(theme.SpaceControl)).Children(func() {
										status.SessionStatusDot(func() status.SessionTone { return tone }, status.SessionStatusOptions{
											QueuePaused:      d.QueuePaused.Get,
											ReservePauseSlot: true,
											Semantics:        sem,
											Saturation:       sat,
										}).Style(style.Margin(3, 0, 0, 0))
										ui.Text(sessionStatusCopy(c.Locale(), string(tone))).Style(sessionBodySize(), style.LineHeight(1.5), style.MinWidth(0), style.Grow(1))
									})
								}
							})
						}, style.Width(style.Fill), style.MinWidth(0))
					})
				},
			},
		},
		BuildCode: code,
	}
}

func sessionStatusCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 251, ID: sessionStatusID, Name: sessionStatusCopy("zh-Hans", "Name"), ShortName: sessionStatusCopy("zh-Hans", "Name"), Purpose: sessionStatusCopy("zh-Hans", "Description"), NavigationGroup: "视觉标准", NavigationModule: "会话状态", Category: "反馈与状态", Topic: "session-status", Guide: "session-status", sourceFile: "session_status.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, size demoSize) {
		s.renderDocumentDetail(s.sessionStatusDetail(), size.ContentWidth)
	}, sections: func(s *State) documentDetail { return s.sessionStatusDetail() }}
}
