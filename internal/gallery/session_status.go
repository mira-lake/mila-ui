package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const sessionStatusID = "session-status-standard"

var sessionStatusTones = []status.SessionTone{
	status.SessionRunning, status.SessionWaiting, status.SessionInterrupting,
	status.SessionAgents, status.SessionUnread, status.SessionIdle,
	status.SessionHibernated, status.SessionOffline, status.SessionError, status.SessionUnknown,
}

type sessionStatusCodeKey struct {
	Tone                         string
	Semantics, Saturation        string
	Unread, QueuePaused, Reduced bool
}
type sessionStatusDemo struct {
	Tone                         string
	Semantics, Saturation        string
	Unread, QueuePaused, Reduced bool
	initialized                  bool
	code                         exampleCodeCache[sessionStatusCodeKey]
}
type sessionStatusFamily struct{ Form, Module, Preview sessionStatusDemo }

func sessionStatusCopy(locale, key string) string { return galleryText(locale, "sessionStandard"+key) }

func (d *sessionStatusDemo) init() {
	if !d.initialized {
		d.Tone, d.Semantics, d.Saturation, d.Unread, d.initialized = string(status.SessionRunning), "full", "standard", true, true
	}
}

func (d *sessionStatusDemo) semantics() status.SessionDotSemantics {
	if d.Semantics == "focused" {
		return status.SessionDotFocused
	}
	return status.SessionDotFull
}

func (d *sessionStatusDemo) saturation() status.SessionDotSaturation {
	switch d.Saturation {
	case "soft":
		return status.SessionDotSoft
	case "mono":
		return status.SessionDotMonochrome
	default:
		return status.SessionDotStandard
	}
}

func renderSessionStatus(c *ui.Context, d *sessionStatusDemo) {
	d.init()
	tone := status.SessionTone(d.Tone)
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceControl).Children(func() {
		status.SessionProgramTag(c, "Codex", d.Unread || tone == status.SessionUnread).Width(54).Shrink(0)
		ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
			ui.Text(c, sessionStatusCopy(c.Locale(), "Sample")).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500)
			captionTone := tone
			if tone == status.SessionIdle && d.Unread {
				captionTone = status.SessionUnread
			}
			caption := status.SessionStatusText(c, captionTone)
			if d.QueuePaused {
				caption += " · " + sessionStatusCopy(c.Locale(), "QueuePausedShort")
			}
			ui.Text(c, caption).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
		})
		status.SessionStatusDot(c, status.SessionStatusOptions{
			Tone:             tone,
			Unread:           d.Unread,
			QueuePaused:      d.QueuePaused,
			ReservePauseSlot: true,
			Semantics:        d.semantics(),
			Saturation:       d.saturation(),
			ReduceMotion:     d.Reduced,
		})
	})
}

func sessionStatusSource(d *sessionStatusDemo) string {
	d.init()
	return d.code.get(sessionStatusCodeKey{d.Tone, d.Semantics, d.Saturation, d.Unread, d.QueuePaused, d.Reduced}, func() string {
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
		return fmt.Sprintf("status.SessionProgramTag(c, \"Codex\", %t)\nstatus.SessionStatusDot(c, status.SessionStatusOptions{\n    Tone: status.SessionTone(%q), Unread: %t, QueuePaused: %t, ReservePauseSlot: true,%s ReduceMotion: %t,\n})", d.Unread || d.Tone == string(status.SessionUnread), d.Tone, d.Unread, d.QueuePaused, extra, d.Reduced)
	})
}

func (s *State) sessionStatusSections() []documentSection {
	d := &s.SessionStatuses.Form
	if s.Browser.ModuleStageOnly {
		d = &s.SessionStatuses.Module
	}
	return []documentSection{
		{ID: "usage", Title: sessionStatusCopy(s.locale, "Example"), Body: func(c *ui.Context, width float32) {
			d.init()
			locale := c.Locale()
			s.documentExample(c, documentExampleOptions{ID: sessionStatusID, Label: sessionStatusCopy(locale, "Example"), Code: sessionStatusSource(d), Preview: func() { renderSessionStatus(c, d) }, Settings: func() {
				options := make([]picker.SelectOption, 0, len(sessionStatusTones))
				for _, tone := range sessionStatusTones {
					options = append(options, picker.SelectOption{ID: string(tone), Label: status.SessionStatusText(c, tone)})
				}
				picker.Select(c, &d.Tone, options, picker.SelectOptions{Label: sessionStatusCopy(locale, "State"), OnChange: func() {
					if d.Tone == string(status.SessionUnread) {
						d.Unread = true
					}
				}})
				checkbox.Checkbox(c, &d.Unread, checkbox.Options{Label: sessionStatusCopy(locale, "Unread")}).OnClick(func() {
					if !d.Unread && d.Tone == string(status.SessionUnread) {
						d.Tone = string(status.SessionIdle)
					}
				})
				checkbox.Checkbox(c, &d.QueuePaused, checkbox.Options{Label: sessionStatusCopy(locale, "QueuePaused")})
				segmented.Segmented(c.Key("dot-sem"), &d.Semantics, navDotSemanticsOptions(locale), segmented.Options{
					Label: navWorkbenchCopy(locale, "DotSemanticsLabel"), Size: button.Small, Block: true,
				})
				segmented.Segmented(c.Key("dot-sat"), &d.Saturation, navDotSaturationOptions(locale), segmented.Options{
					Label: navWorkbenchCopy(locale, "DotSaturationLabel"), Size: button.Small, Block: true,
				})
				checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: sessionStatusCopy(locale, "Reduced")})
				ui.Text(c, sessionStatusCopy(locale, "ReadRule")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
			}})
		}},
		{ID: "states", Title: sessionStatusCopy(s.locale, "States"), Body: func(c *ui.Context, width float32) {
			d.init()
			s.documentExample(c, documentExampleOptions{ID: "session-status-legend", Label: sessionStatusCopy(c.Locale(), "States"), Code: "// Supply the observed tone and optional queue pause flag.\nstatus.SessionStatusDot(c, status.SessionStatusOptions{\n    Tone: observedTone, QueuePaused: queuePaused, ReservePauseSlot: true,\n})\nui.Text(c, status.SessionStatusText(c, observedTone))", Preview: func() {
				tok := theme.TokensFor(c.Theme())
				cardBG := tok.Surface.Subtle
				if tok.Mode == theme.AppearanceBlack {
					cardBG = tok.Surface.Canvas
				}
				ui.Column(c).FillWidth().MinWidth(0).MaxWidth(560).Padding(14, 16).Gap(theme.SpaceControl).
					Radius(theme.TokensOf(c).Radius.Panel).Background(cardBG).Border(theme.BorderWidthBase, tok.Border.Subtle).Children(func() {
					for _, tone := range sessionStatusTones {
						c.Key(tone)
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(theme.SpaceControl).Children(func() {
							status.SessionStatusDot(c, status.SessionStatusOptions{
								Tone:             tone,
								QueuePaused:      d.QueuePaused,
								ReservePauseSlot: true,
								Semantics:        d.semantics(),
								Saturation:       d.saturation(),
								ReduceMotion:     d.Reduced,
							}).Margin(3, 0, 0, 0)
							ui.Text(c, sessionStatusCopy(c.Locale(), string(tone))).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.5).MinWidth(0).Grow(1)
						})
					}
				})
			}})
		}},
		{ID: "contract", Title: sessionStatusCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, sessionStatusCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func sessionStatusCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 251, ID: sessionStatusID, Name: sessionStatusCopy("zh-Hans", "Name"), ShortName: sessionStatusCopy("zh-Hans", "Name"), Purpose: sessionStatusCopy("zh-Hans", "Description"), NavigationGroup: "视觉标准", NavigationModule: "会话状态", Category: "反馈与状态", Topic: "session-status", sourceFile: "session_status.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.sessionStatusSections() {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
				ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
				section.Body(c, size.ContentWidth)
			})
		}
	}, sections: func(s *State) []documentSection { return s.sessionStatusSections() }}
}
