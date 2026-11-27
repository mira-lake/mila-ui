package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/picker"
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
	Unread, QueuePaused, Reduced bool
}
type sessionStatusDemo struct {
	Tone                         string
	Unread, QueuePaused, Reduced bool
	initialized                  bool
	code                         exampleCodeCache[sessionStatusCodeKey]
}
type sessionStatusFamily struct{ Form, Module, Preview sessionStatusDemo }

func sessionStatusCopy(locale, key string) string { return galleryText(locale, "sessionStandard"+key) }

func (d *sessionStatusDemo) init() {
	if !d.initialized {
		d.Tone, d.Unread, d.initialized = string(status.SessionRunning), true, true
	}
}

func renderSessionStatus(c *ui.Context, d *sessionStatusDemo) {
	d.init()
	tone := status.SessionTone(d.Tone)
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceControl).Children(func() {
		status.SessionProgramTag(c, "Codex", d.Unread || tone == status.SessionUnread).Width(54).Shrink(0)
		ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
			ui.Text(c, sessionStatusCopy(c.Locale(), "Sample")).FontSize(theme.FontBody).FontWeight(500)
			captionTone := tone
			if tone == status.SessionIdle && d.Unread {
				captionTone = status.SessionUnread
			}
			caption := status.SessionStatusText(c, captionTone)
			if d.QueuePaused {
				caption += " · " + sessionStatusCopy(c.Locale(), "QueuePausedShort")
			}
			ui.Text(c, caption).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
		})
		status.SessionStatusDot(c, status.SessionStatusOptions{
			Tone:             tone,
			Unread:           d.Unread,
			QueuePaused:      d.QueuePaused,
			ReservePauseSlot: true,
			ReduceMotion:     d.Reduced,
		})
	})
}

func sessionStatusSource(d *sessionStatusDemo) string {
	d.init()
	return d.code.get(sessionStatusCodeKey{d.Tone, d.Unread, d.QueuePaused, d.Reduced}, func() string {
		return fmt.Sprintf("status.SessionProgramTag(c, \"Codex\", %t)\nstatus.SessionStatusDot(c, status.SessionStatusOptions{\n    Tone: status.SessionTone(%q), Unread: %t, QueuePaused: %t, ReservePauseSlot: true, ReduceMotion: %t,\n})", d.Unread || d.Tone == string(status.SessionUnread), d.Tone, d.Unread, d.QueuePaused, d.Reduced)
	})
}

func (s *State) sessionStatusSections() []documentSection {
	d := &s.SessionStatuses.Form
	if s.Browser.ModuleStageOnly {
		d = &s.SessionStatuses.Module
	}
	return []documentSection{
		{ID: "usage", Title: sessionStatusCopy(s.locale, "Example"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{ID: sessionStatusID, Label: sessionStatusCopy(c.Locale(), "Example"), Code: sessionStatusSource(d), Preview: func() { renderSessionStatus(c, d) }, Settings: func() {
				options := make([]picker.SelectOption, 0, len(sessionStatusTones))
				for _, tone := range sessionStatusTones {
					options = append(options, picker.SelectOption{ID: string(tone), Label: status.SessionStatusText(c, tone)})
				}
				picker.Select(c, &d.Tone, options, picker.SelectOptions{Label: sessionStatusCopy(c.Locale(), "State"), OnChange: func() {
					if d.Tone == string(status.SessionUnread) {
						d.Unread = true
					}
				}})
				checkbox.Checkbox(c, &d.Unread, checkbox.Options{Label: sessionStatusCopy(c.Locale(), "Unread")}).OnClick(func() {
					if !d.Unread && d.Tone == string(status.SessionUnread) {
						d.Tone = string(status.SessionIdle)
					}
				})
				checkbox.Checkbox(c, &d.QueuePaused, checkbox.Options{Label: sessionStatusCopy(c.Locale(), "QueuePaused")})
				checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: sessionStatusCopy(c.Locale(), "Reduced")})
				ui.Text(c, sessionStatusCopy(c.Locale(), "ReadRule")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
			}})
		}},
		{ID: "states", Title: sessionStatusCopy(s.locale, "States"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{ID: "session-status-legend", Label: sessionStatusCopy(c.Locale(), "States"), Code: "// Supply the observed tone and optional queue pause flag.\nstatus.SessionStatusDot(c, status.SessionStatusOptions{\n    Tone: observedTone, QueuePaused: queuePaused, ReservePauseSlot: true,\n})\nui.Text(c, status.SessionStatusText(c, observedTone))", Preview: func() {
				ui.Column(c).Gap(theme.SpaceControl).Children(func() {
					for _, tone := range sessionStatusTones {
						c.Key(tone)
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(theme.SpaceControl).Children(func() {
							status.SessionStatusDot(c, status.SessionStatusOptions{
								Tone:             tone,
								QueuePaused:      d.QueuePaused,
								ReservePauseSlot: true,
								ReduceMotion:     d.Reduced,
							}).Margin(3, 0, 0, 0)
							ui.Text(c, sessionStatusCopy(c.Locale(), string(tone))).FontSize(theme.FontBody).LineHeight(1.5).MinWidth(0).Grow(1)
						})
					}
				})
			}})
		}},
		{ID: "contract", Title: sessionStatusCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, sessionStatusCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func sessionStatusCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 251, ID: sessionStatusID, Name: sessionStatusCopy("zh-Hans", "Name"), ShortName: sessionStatusCopy("zh-Hans", "Name"), Purpose: sessionStatusCopy("zh-Hans", "Description"), NavigationGroup: "视觉标准", NavigationModule: "会话状态", Category: "反馈与状态", Topic: "session-status", sourceFile: "session_status.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.sessionStatusSections() {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
				ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
				section.Body(c, size.ContentWidth)
			})
		}
	}, sections: func(s *State) []documentSection { return s.sessionStatusSections() }}
}
