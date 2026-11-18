package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	uibutton "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/notification"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var notificationIDs = []string{
	"notification-basic",
	"notification-status",
	"notification-actions",
	"notification-update",
	"notification-stack",
	"notification-progress",
	"notification-collapsible",
}

type notificationCodeKey struct {
	language string
	topEnd   bool
}

type notificationDemo struct {
	feedback  string
	arrivals  int
	syncReady bool
	code      exampleCodeCache[notificationCodeKey]
}

type notificationFamily struct {
	Stack       notification.NotificationState
	Collapsible bool
	TopEnd      bool
	Forms       [7]notificationDemo
}

func (f *notificationFamily) viewportOptions(app *theme.Appearance, toolbarHeight, width, height float32) notification.NotificationViewportOptions {
	options := notification.NotificationViewportOptions{
		Margin:     notification.NotificationInsets{Top: toolbarHeight},
		Appearance: app,
	}
	if f.Collapsible {
		options.Stack = notification.NotificationStackCollapsible
		if !f.TopEnd {
			options.Placement = notification.NotificationBottomEnd
		}
	} else if width < browserNarrowWidth {
		// Leave room for page actions when expanded cards span most of the window.
		const visibleStackHeight = 280
		const viewportGutters = 16
		options.Margin.Bottom = max(0, height-toolbarHeight-viewportGutters-visibleStackHeight)
	}
	return options
}

func notificationIndex(id string) int        { return slices.Index(notificationIDs, id) }
func noticeCopy(language, key string) string { return galleryText(language, "notice"+key) }

func notificationCatalogIndex(index int) int {
	if index == 6 {
		return 640
	}
	return 203 + index
}

func (s *State) renderNotification(c *ui.Context, index int) {
	d := &s.NoticeFamily.Forms[index]
	language := c.Locale()
	show := func(o notification.NotificationOptions) {
		s.NoticeFamily.Collapsible = index == 6
		s.NoticeFamily.Stack.Show(c, o)
	}
	button := func(key, label string, variant uibutton.Variant, fn func()) {
		c.Key(key)
		uibutton.Button(c, label, uibutton.ButtonOptions{Style: uibutton.ButtonStyle{Variant: variant}}).OnClick(fn)
	}
	neutral := func(key, labelKey string, fn func()) {
		button(key, noticeCopy(language, labelKey), uibutton.Neutral, fn)
	}
	justify := ui.SpaceBetween
	if index == 4 {
		// Keep Clear beside its trigger and outside the trailing toast column.
		justify = ui.Start
	}
	ui.Row(c).FillWidth().Wrap().Justify(justify).Gap(10).AlignItems(ui.Center).Children(func() {
		switch index {
		case 0:
			neutral("open", "Open", func() {
				show(notification.NotificationOptions{ID: "demo-basic", Title: noticeCopy(language, "BasicTitle"), Description: noticeCopy(language, "BasicBody")})
			})
		case 1:
			for i, name := range []string{"Info", "Success", "Warning", "Error"} {
				neutral(name, name, func() {
					show(notification.NotificationOptions{ID: "demo-status-" + name, Title: noticeCopy(language, name+"Title"), Description: noticeCopy(language, name+"Body"), Tone: notification.NotificationTone(i + 1)})
				})
			}
		case 2:
			neutral("action", "OpenAction", func() {
				show(notification.NotificationOptions{ID: "demo-action", Title: noticeCopy(language, "ActionTitle"), Description: noticeCopy(language, "ActionBody"), Tone: notification.NotificationSuccess,
					Duration: -1, Action: noticeCopy(language, "ViewFile"), OnAction: func() { d.feedback = noticeCopy(language, "ActionFeedback") }})
			})
		case 3:
			neutral("start", "Start", func() {
				show(notification.NotificationOptions{ID: "demo-update", Title: noticeCopy(language, "StartTitle"), Description: noticeCopy(language, "StartBody"), Tone: notification.NotificationInfo, Duration: -1})
			})
			neutral("finish", "Finish", func() {
				show(notification.NotificationOptions{ID: "demo-update", Title: noticeCopy(language, "FinishTitle"), Description: noticeCopy(language, "FinishBody"), Tone: notification.NotificationSuccess, ShowProgress: true})
			})
		case 4:
			neutral("stack", "OpenStack", func() {
				for i := 1; i <= 4; i++ {
					show(notification.NotificationOptions{ID: fmt.Sprintf("demo-stack-%d", i), Title: fmt.Sprintf("%s %d", noticeCopy(language, "StackTitle"), i), Description: noticeCopy(language, "StackBody"), Tone: notification.NotificationInfo, Duration: 8 * time.Second})
				}
			})
			neutral("clear", "Clear", func() { s.NoticeFamily.Stack.Close(c, "") })
		case 5:
			neutral("pause", "Pause", func() {
				show(notification.NotificationOptions{ID: "demo-countdown-pause", Title: noticeCopy(language, "Pause"), Description: noticeCopy(language, "PauseBody"), Tone: notification.NotificationInfo, Duration: 8 * time.Second, ShowProgress: true})
			})
			neutral("continue", "Continue", func() {
				show(notification.NotificationOptions{ID: "demo-countdown-continue", Title: noticeCopy(language, "Continue"), Description: noticeCopy(language, "ContinueBody"), Tone: notification.NotificationInfo, Duration: 8 * time.Second, ShowProgress: true, NoPauseOnHover: true})
			})
		case 6:
			ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
				neutral("seed", "FoldedOpenBatch", func() {
					show(notification.NotificationOptions{
						ID:          "folded-member",
						Title:       noticeCopy(language, "FoldedMemberTitle"),
						Description: noticeCopy(language, "FoldedMemberBody"),
						Tone:        notification.NotificationInfo,
						Duration:    14 * time.Second,
					})
					show(notification.NotificationOptions{
						ID:           "folded-storage",
						Title:        noticeCopy(language, "FoldedStorageTitle"),
						Description:  noticeCopy(language, "FoldedStorageBody"),
						Tone:         notification.NotificationWarning,
						Duration:     14 * time.Second,
						ShowProgress: true,
					})
					show(notification.NotificationOptions{
						ID:          "folded-billing",
						Title:       noticeCopy(language, "FoldedBillingTitle"),
						Description: noticeCopy(language, "FoldedBillingBody"),
						Tone:        notification.NotificationError,
						Duration:    25 * time.Second,
						Action:      noticeCopy(language, "FoldedRetryAction"),
						OnAction:    func() { d.feedback = noticeCopy(language, "FoldedRetryFeedback") },
					})
				})
				neutral("arrival", "FoldedArrival", func() {
					d.arrivals++
					show(notification.NotificationOptions{
						ID:           fmt.Sprintf("folded-release-%d", d.arrivals),
						Title:        fmt.Sprintf("%s #%d", noticeCopy(language, "FoldedReleaseTitle"), d.arrivals),
						Description:  noticeCopy(language, "FoldedReleaseBody"),
						Tone:         notification.NotificationSuccess,
						Duration:     9 * time.Second,
						ShowProgress: true,
					})
				})
				syncLabel := "FoldedSyncStart"
				if d.syncReady {
					syncLabel = "FoldedSyncFinish"
				}
				neutral("morph", syncLabel, func() {
					if !d.syncReady {
						d.syncReady = true
						show(notification.NotificationOptions{
							ID:          "folded-sync",
							Title:       noticeCopy(language, "FoldedSyncStartTitle"),
							Description: noticeCopy(language, "FoldedSyncStartBody"),
							Tone:        notification.NotificationInfo,
							Duration:    -1,
						})
						return
					}
					d.syncReady = false
					show(notification.NotificationOptions{
						ID:           "folded-sync",
						Title:        noticeCopy(language, "FoldedSyncDoneTitle"),
						Description:  noticeCopy(language, "FoldedSyncDoneBody"),
						Tone:         notification.NotificationSuccess,
						Duration:     8 * time.Second,
						ShowProgress: true,
						Action:       noticeCopy(language, "FoldedOpenArchive"),
						OnAction:     func() { d.feedback = noticeCopy(language, "FoldedArchiveFeedback") },
					})
				})
			})
			ui.Row(c).Gap(10).AlignItems(ui.Center).Shrink(0).Children(func() {
				anchorKey := "FoldedAnchorBottom"
				if s.NoticeFamily.TopEnd {
					anchorKey = "FoldedAnchorTop"
				}
				button("placement", noticeCopy(language, anchorKey), uibutton.Quiet, func() {
					s.NoticeFamily.Collapsible = true
					s.NoticeFamily.TopEnd = !s.NoticeFamily.TopEnd
				})
				button("clear", noticeCopy(language, "Clear"), uibutton.Quiet, func() {
					s.NoticeFamily.Stack.Close(c, "")
				})
			})
		}
	})
}

func (d *notificationDemo) source(index int, language string, topEnd bool) string {
	return d.code.get(notificationCodeKey{language: language, topEnd: index == 6 && topEnd}, func() string {
		if index == 6 {
			placement := "notification.NotificationBottomEnd"
			if topEnd {
				placement = "notification.NotificationTopEnd"
			}
			return fmt.Sprintf(`// Keep one notices notification.NotificationState per window.
// Call once in the window root, outside conditional pages:
notification.NotificationViewportWithOptions(c, &notices, notification.NotificationViewportOptions{
    Stack:     notification.NotificationStackCollapsible,
    Placement: %s,
})

// New arrivals layer at the front; hover or Tab expands the stack:
notices.Show(c, notification.NotificationOptions{
    ID: "member", Title: %q, Description: %q,
    Tone: notification.NotificationInfo, Duration: 14 * time.Second,
})
notices.Show(c, notification.NotificationOptions{
    ID: "storage", Title: %q, Description: %q,
    Tone: notification.NotificationWarning, Duration: 14 * time.Second, ShowProgress: true,
})
notices.Show(c, notification.NotificationOptions{
    ID: "billing", Title: %q, Description: %q,
    Tone: notification.NotificationError, Duration: -1,
    Action: %q, OnAction: retryCharge,
})`,
				placement,
				noticeCopy(language, "FoldedMemberTitle"), noticeCopy(language, "FoldedMemberBody"),
				noticeCopy(language, "FoldedStorageTitle"), noticeCopy(language, "FoldedStorageBody"),
				noticeCopy(language, "FoldedBillingTitle"), noticeCopy(language, "FoldedBillingBody"),
				noticeCopy(language, "FoldedRetryAction"),
			)
		}
		mount := "// Keep one notices notification.NotificationState per window.\n// Call once in the window root, outside conditional pages:\nnotification.NotificationViewport(c, &notices)\n\n// In the corresponding button's OnClick:\n"
		switch index {
		case 0:
			return mount + fmt.Sprintf(`notices.Show(c, notification.NotificationOptions{
    ID: "export", Title: %q, Description: %q,
})`, noticeCopy(language, "BasicTitle"), noticeCopy(language, "BasicBody"))
		case 1:
			return mount + fmt.Sprintf(`notices.Show(c, notification.NotificationOptions{
    Title: %q, Description: %q,
    Tone: notification.NotificationSuccess,
})
// Other tones: NotificationInfo, NotificationWarning, NotificationError.`, noticeCopy(language, "SuccessTitle"), noticeCopy(language, "SuccessBody"))
		case 2:
			return mount + fmt.Sprintf(`notices.Show(c, notification.NotificationOptions{
    ID: "export", Title: %q, Description: %q,
    Tone: notification.NotificationSuccess, Duration: -1,
    Action: %q, OnAction: openExportedFile,
})`, noticeCopy(language, "ActionTitle"), noticeCopy(language, "ActionBody"), noticeCopy(language, "ViewFile"))
		case 3:
			return mount + fmt.Sprintf(`notices.Show(c, notification.NotificationOptions{
    ID: "export", Title: %q, Description: %q,
    Tone: notification.NotificationInfo, Duration: -1,
})
// When the host receives the actual result, update the same ID:
notices.Show(c, notification.NotificationOptions{
    ID: "export", Title: %q, Description: %q,
    Tone: notification.NotificationSuccess, ShowProgress: true,
})`, noticeCopy(language, "StartTitle"), noticeCopy(language, "StartBody"), noticeCopy(language, "FinishTitle"), noticeCopy(language, "FinishBody"))
		case 4:
			return mount + fmt.Sprintf(`for i := 1; i <= 4; i++ {
    notices.Show(c, notification.NotificationOptions{
        ID: fmt.Sprintf("notice-%%d", i),
        Title: fmt.Sprintf("%%s %%d", %q, i),
        Description: %q,
        Tone: notification.NotificationInfo, Duration: 8 * time.Second,
    })
}
// Oldest is dismissed when a fourth arrives. To dismiss this stack:
notices.Close(c, "")`, noticeCopy(language, "StackTitle"), noticeCopy(language, "StackBody"))
		default:
			return mount + fmt.Sprintf(`notices.Show(c, notification.NotificationOptions{
    ID: "countdown-pause", Title: %q, Description: %q,
    Tone: notification.NotificationInfo, Duration: 8 * time.Second,
    ShowProgress: true,
})
// The second button keeps counting while hovered:
notices.Show(c, notification.NotificationOptions{
    ID: "countdown-continue", Title: %q, Description: %q,
    Tone: notification.NotificationInfo, Duration: 8 * time.Second,
    ShowProgress: true, NoPauseOnHover: true,
})
// Keyboard focus pauses either notice so its controls remain reachable.`, noticeCopy(language, "Pause"), noticeCopy(language, "PauseBody"), noticeCopy(language, "Continue"), noticeCopy(language, "ContinueBody"))
		}
	})
}

func (s *State) notificationSections(index int) []documentSection {
	d := &s.NoticeFamily.Forms[index]
	kind := []string{"Basic", "Status", "Action", "Update", "Stack", "Progress", "Folded"}[index]
	return []documentSection{
		{ID: "usage", Title: noticeCopy(s.locale, kind+"Heading"), Body: func(c *ui.Context, width float32) {
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, noticeCopy(c.Locale(), kind+"Description")).FontSize(theme.FontBody).LineHeight(1.6).TextColor(theme.Colors(c.Theme().Dark).Secondary)
			}
			o := documentExampleOptions{ID: notificationIDs[index], Label: noticeCopy(c.Locale(), kind+"Heading"), Code: d.source(index, c.Locale(), s.NoticeFamily.TopEnd), Preview: func() { s.renderNotification(c, index) }}
			if index == 2 || index == 6 {
				o.Feedback = func() {
					if d.feedback != "" {
						ui.Text(c, d.feedback).FontSize(theme.FontBody).LineHeight(1.6)
					}
				}
			}
			s.documentExample(c, o)
		}},
		{ID: "contract", Title: noticeCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			contractKey := "Contract"
			if index == 6 {
				contractKey = "FoldedContract"
			}
			ui.Text(c, noticeCopy(c.Locale(), contractKey)).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func notificationCatalogEntry(index int) CatalogEntry {
	id := notificationIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: notificationCatalogIndex(index), ID: id,
		Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup: "基础控件", NavigationModule: "通知提醒", Category: "反馈与状态", Doc: "docs/components/notification.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.notificationSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.notificationSections(index) },
	}
}
