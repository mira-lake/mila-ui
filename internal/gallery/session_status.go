package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

const sessionStatusID = "session-status-standard"

var sessionStatusTones = []mila.SessionTone{
	mila.SessionRunning, mila.SessionWaiting, mila.SessionInterrupting,
	mila.SessionAgents, mila.SessionUnread, mila.SessionIdle,
	mila.SessionOffline, mila.SessionError, mila.SessionUnknown,
}

type sessionStatusCodeKey struct {
	Tone            string
	Unread, Reduced bool
}
type sessionStatusDemo struct {
	Tone            string
	Unread, Reduced bool
	initialized     bool
	code            exampleCodeCache[sessionStatusCodeKey]
}
type sessionStatusFamily struct{ Form, Module, Preview sessionStatusDemo }

func sessionStatusCopy(locale, key string) string { return galleryText(locale, "sessionStandard"+key) }

func (d *sessionStatusDemo) init() {
	if !d.initialized {
		d.Tone, d.Unread, d.initialized = string(mila.SessionRunning), true, true
	}
}

func renderSessionStatus(c *ui.Context, d *sessionStatusDemo) {
	d.init()
	tone := mila.SessionTone(d.Tone)
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(mila.SpaceControl).Children(func() {
		mila.SessionProgramTag(c, "Codex", d.Unread || tone == mila.SessionUnread).Width(54).Shrink(0)
		ui.Column(c).Grow(1).MinWidth(0).Gap(mila.SpaceMicro).Children(func() {
			ui.Text(c, sessionStatusCopy(c.Locale(), "Sample")).FontSize(mila.FontBody).FontWeight(500)
			captionTone := tone
			if tone == mila.SessionIdle && d.Unread {
				captionTone = mila.SessionUnread
			}
			ui.Text(c, mila.SessionStatusText(c, captionTone)).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
		})
		mila.SessionStatusDot(c, mila.SessionStatusOptions{Tone: tone, Unread: d.Unread, ReduceMotion: d.Reduced})
	})
}

func sessionStatusSource(d *sessionStatusDemo) string {
	d.init()
	return d.code.get(sessionStatusCodeKey{d.Tone, d.Unread, d.Reduced}, func() string {
		return fmt.Sprintf("mila.SessionProgramTag(c, \"Codex\", %t)\nmila.SessionStatusDot(c, mila.SessionStatusOptions{\n    Tone: mila.SessionTone(%q), Unread: %t, ReduceMotion: %t,\n})", d.Unread || d.Tone == string(mila.SessionUnread), d.Tone, d.Unread, d.Reduced)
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
				options := make([]mila.SelectOption, 0, len(sessionStatusTones))
				for _, tone := range sessionStatusTones {
					options = append(options, mila.SelectOption{ID: string(tone), Label: mila.SessionStatusText(c, tone)})
				}
				mila.Select(c, &d.Tone, options, mila.SelectOptions{Label: sessionStatusCopy(c.Locale(), "State"), OnChange: func() {
					if d.Tone == string(mila.SessionUnread) {
						d.Unread = true
					}
				}})
				mila.Checkbox(c, &d.Unread, mila.CheckboxOptions{Label: sessionStatusCopy(c.Locale(), "Unread")}).OnClick(func() {
					if !d.Unread && d.Tone == string(mila.SessionUnread) {
						d.Tone = string(mila.SessionIdle)
					}
				})
				mila.Checkbox(c, &d.Reduced, mila.CheckboxOptions{Label: sessionStatusCopy(c.Locale(), "Reduced")})
				ui.Text(c, sessionStatusCopy(c.Locale(), "ReadRule")).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
			}})
		}},
		{ID: "states", Title: sessionStatusCopy(s.locale, "States"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{ID: "session-status-legend", Label: sessionStatusCopy(c.Locale(), "States"), Code: "// Supply the observed tone; the marker does not infer execution.\nmila.SessionStatusDot(c, mila.SessionStatusOptions{Tone: observedTone})\nui.Text(c, mila.SessionStatusText(c, observedTone))", Preview: func() {
				ui.Column(c).FillWidth().Gap(mila.SpaceControl).Children(func() {
					for _, tone := range sessionStatusTones {
						c.Key(tone)
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(mila.SpaceControl).Children(func() {
							mila.SessionStatusDot(c, mila.SessionStatusOptions{Tone: tone, ReduceMotion: d.Reduced}).Margin(3, 0, 0, 0)
							ui.Text(c, sessionStatusCopy(c.Locale(), string(tone))).FontSize(mila.FontBody).LineHeight(1.5).MinWidth(0).Grow(1)
						})
					}
				})
			}})
		}},
		{ID: "contract", Title: sessionStatusCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, sessionStatusCopy(c.Locale(), "Contract")).FontSize(mila.FontBody).LineHeight(1.7)
		}},
	}
}

func sessionStatusCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 231, ID: sessionStatusID, Name: sessionStatusCopy("zh-Hans", "Name"), ShortName: sessionStatusCopy("zh-Hans", "Name"), Purpose: sessionStatusCopy("zh-Hans", "Description"), NavigationGroup: "视觉标准", NavigationModule: "会话状态", Category: "反馈与状态", Doc: "docs/session-status.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.sessionStatusSections() {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(mila.SpaceControl).Children(func() {
				ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
				section.Body(c, size.ContentWidth)
			})
		}
	}, sections: func(s *State) []documentSection { return s.sessionStatusSections() }}
}
