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
	topEnd    bool
	code      exampleCodeCache[notificationCodeKey]
}

type notificationFamily struct {
	Stack                    notification.State
	Collapsible              bool
	TopEnd                   bool
	Forms, Modules, Previews [7]notificationDemo
}

func (f *notificationFamily) viewportOptions(toolbarHeight, width, height float32) notification.NotificationViewportOptions {
	options := notification.NotificationViewportOptions{
		Margin: notification.NotificationInsets{Top: toolbarHeight},
	}
	if width >= 1200 {
		// Keep top-right and bottom-right toasts clear of the right-side TOC rail.
		options.Margin.Right = 216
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

func (s *State) renderNotificationDemo(c *ui.Context, index int, d *notificationDemo) {
	language := c.Locale()
	show := func(o notification.Options) {
		s.NoticeFamily.Collapsible = index == 6
		if index == 6 {
			s.NoticeFamily.TopEnd = d.topEnd
		}
		s.NoticeFamily.Stack.Show(c, o)
	}
	button := func(key, label string, variant uibutton.Variant, fn func()) {
		c.Key(key)
		uibutton.Button(c, label, uibutton.Options{Style: uibutton.Style{Variant: variant}}).OnClick(fn)
	}
	neutral := func(key, labelKey string, fn func()) {
		button(key, noticeCopy(language, labelKey), uibutton.Neutral, fn)
	}
	ui.Row(c).Wrap().Justify(ui.Center).Gap(10).AlignItems(ui.Center).Children(func() {
		switch index {
		case 0:
			neutral("open", "Open", func() {
				show(notification.Options{ID: "demo-basic", Title: noticeCopy(language, "BasicTitle"), Description: noticeCopy(language, "BasicBody")})
			})
		case 1:
			for i, name := range []string{"Info", "Success", "Warning", "Error"} {
				neutral(name, name, func() {
					show(notification.Options{ID: "demo-status-" + name, Title: noticeCopy(language, name+"Title"), Description: noticeCopy(language, name+"Body"), Tone: notification.Tone(i + 1)})
				})
			}
		case 2:
			neutral("action", "OpenAction", func() {
				show(notification.Options{ID: "demo-action", Title: noticeCopy(language, "ActionTitle"), Description: noticeCopy(language, "ActionBody"), Tone: notification.NotificationSuccess,
					Duration: -1, Action: noticeCopy(language, "ViewFile"), OnAction: func() { d.feedback = noticeCopy(language, "ActionFeedback") }})
			})
		case 3:
			neutral("start", "Start", func() {
				show(notification.Options{ID: "demo-update", Title: noticeCopy(language, "StartTitle"), Description: noticeCopy(language, "StartBody"), Tone: notification.NotificationInfo, Duration: -1})
			})
			neutral("finish", "Finish", func() {
				show(notification.Options{ID: "demo-update", Title: noticeCopy(language, "FinishTitle"), Description: noticeCopy(language, "FinishBody"), Tone: notification.NotificationSuccess, ShowProgress: true})
			})
		case 4:
			neutral("stack", "OpenStack", func() {
				for i := 1; i <= 4; i++ {
					show(notification.Options{ID: fmt.Sprintf("demo-stack-%d", i), Title: fmt.Sprintf("%s %d", noticeCopy(language, "StackTitle"), i), Description: noticeCopy(language, "StackBody"), Tone: notification.NotificationInfo, Duration: 8 * time.Second})
				}
			})
		case 5:
			neutral("pause", "Pause", func() {
				show(notification.Options{ID: "demo-countdown-pause", Title: noticeCopy(language, "Pause"), Description: noticeCopy(language, "PauseBody"), Tone: notification.NotificationInfo, Duration: 8 * time.Second, ShowProgress: true})
			})
			neutral("continue", "Continue", func() {
				show(notification.Options{ID: "demo-countdown-continue", Title: noticeCopy(language, "Continue"), Description: noticeCopy(language, "ContinueBody"), Tone: notification.NotificationInfo, Duration: 8 * time.Second, ShowProgress: true, NoPauseOnHover: true})
			})
		case 6:
			ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
				neutral("seed", "FoldedOpenBatch", func() {
					show(notification.Options{
						ID:          "folded-member",
						Title:       noticeCopy(language, "FoldedMemberTitle"),
						Description: noticeCopy(language, "FoldedMemberBody"),
						Tone:        notification.NotificationInfo,
						Duration:    14 * time.Second,
					})
					show(notification.Options{
						ID:           "folded-storage",
						Title:        noticeCopy(language, "FoldedStorageTitle"),
						Description:  noticeCopy(language, "FoldedStorageBody"),
						Tone:         notification.NotificationWarning,
						Duration:     14 * time.Second,
						ShowProgress: true,
					})
					show(notification.Options{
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
					show(notification.Options{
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
						show(notification.Options{
							ID:          "folded-sync",
							Title:       noticeCopy(language, "FoldedSyncStartTitle"),
							Description: noticeCopy(language, "FoldedSyncStartBody"),
							Tone:        notification.NotificationInfo,
							Duration:    -1,
						})
						return
					}
					d.syncReady = false
					show(notification.Options{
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
				if d.topEnd {
					anchorKey = "FoldedAnchorTop"
				}
				button("placement", noticeCopy(language, anchorKey), uibutton.Quiet, func() {
					s.NoticeFamily.Collapsible = true
					d.topEnd = !d.topEnd
					s.NoticeFamily.TopEnd = d.topEnd
				})
				button("clear", noticeCopy(language, "Clear"), uibutton.Quiet, func() {
					s.NoticeFamily.Stack.DismissAll(c)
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
			return fmt.Sprintf(`// Keep a notification.State named notices per window.
// Call once in the window root, outside conditional pages:
notification.NotificationViewportWithOptions(c, &notices, notification.NotificationViewportOptions{
    Stack:     notification.NotificationStackCollapsible,
    Placement: %s,
})

// New arrivals layer at the front; hover or Tab expands the stack:
notices.Show(c, notification.Options{
    ID: "member", Title: %q, Description: %q,
    Tone: notification.NotificationInfo, Duration: 14 * time.Second,
})
notices.Show(c, notification.Options{
    ID: "storage", Title: %q, Description: %q,
    Tone: notification.NotificationWarning, Duration: 14 * time.Second, ShowProgress: true,
})
notices.Show(c, notification.Options{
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
		mount := "// Keep a notification.State named notices per window.\n// Call once in the window root, outside conditional pages:\nnotification.NotificationViewport(c, &notices)\n\n// In the corresponding button's OnClick:\n"
		switch index {
		case 0:
			return mount + fmt.Sprintf(`notices.Show(c, notification.Options{
    ID: "export", Title: %q, Description: %q,
})`, noticeCopy(language, "BasicTitle"), noticeCopy(language, "BasicBody"))
		case 1:
			return mount + fmt.Sprintf(`notices.Show(c, notification.Options{
    Title: %q, Description: %q,
    Tone: notification.NotificationSuccess,
})
// Other tones: NotificationInfo, NotificationWarning, NotificationError.`, noticeCopy(language, "SuccessTitle"), noticeCopy(language, "SuccessBody"))
		case 2:
			return mount + fmt.Sprintf(`notices.Show(c, notification.Options{
    ID: "export", Title: %q, Description: %q,
    Tone: notification.NotificationSuccess, Duration: -1,
    Action: %q, OnAction: openExportedFile,
})`, noticeCopy(language, "ActionTitle"), noticeCopy(language, "ActionBody"), noticeCopy(language, "ViewFile"))
		case 3:
			return mount + fmt.Sprintf(`notices.Show(c, notification.Options{
    ID: "export", Title: %q, Description: %q,
    Tone: notification.NotificationInfo, Duration: -1,
})
// When the host receives the actual result, update the same ID:
notices.Show(c, notification.Options{
    ID: "export", Title: %q, Description: %q,
    Tone: notification.NotificationSuccess, ShowProgress: true,
})`, noticeCopy(language, "StartTitle"), noticeCopy(language, "StartBody"), noticeCopy(language, "FinishTitle"), noticeCopy(language, "FinishBody"))
		case 4:
			return mount + fmt.Sprintf(`for i := 1; i <= 4; i++ {
    notices.Show(c, notification.Options{
        ID: fmt.Sprintf("notice-%%d", i),
        Title: fmt.Sprintf("%%s %%d", %q, i),
        Description: %q,
        Tone: notification.NotificationInfo, Duration: 8 * time.Second,
    })
}
// Oldest is dismissed when a fourth arrives. To dismiss this stack:
notices.DismissAll(c)`, noticeCopy(language, "StackTitle"), noticeCopy(language, "StackBody"))
		default:
			return mount + fmt.Sprintf(`notices.Show(c, notification.Options{
    ID: "countdown-pause", Title: %q, Description: %q,
    Tone: notification.NotificationInfo, Duration: 8 * time.Second,
    ShowProgress: true,
})
// The second button keeps counting while hovered:
notices.Show(c, notification.Options{
    ID: "countdown-continue", Title: %q, Description: %q,
    Tone: notification.NotificationInfo, Duration: 8 * time.Second,
    ShowProgress: true, NoPauseOnHover: true,
})
// Keyboard focus pauses either notice so its controls remain reachable.`, noticeCopy(language, "Pause"), noticeCopy(language, "PauseBody"), noticeCopy(language, "Continue"), noticeCopy(language, "ContinueBody"))
		}
	})
}

func (s *State) notificationSections(index int) documentDetail {
	d := &s.NoticeFamily.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.NoticeFamily.Modules[index]
	}
	kind := []string{"Basic", "Status", "Action", "Update", "Stack", "Progress", "Folded"}[index]
	var settings func(*ui.Context)
	if index == 4 {
		settings = func(c *ui.Context) {
			c.Key("clear")
			uibutton.Button(c, noticeCopy(c.Locale(), "Clear"), uibutton.Options{Style: uibutton.Style{Variant: uibutton.Neutral, Size: uibutton.Small}}).AlignSelf(ui.Start).OnClick(func() {
				s.NoticeFamily.Stack.DismissAll(c)
			})
		}
	}
	var feedback func(*ui.Context)
	if index == 2 || index == 6 {
		feedback = func(c *ui.Context) {
			if d.feedback != "" {
				ui.Text(c, d.feedback).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6)
			}
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: noticeCopy(s.locale, kind+"Heading"),
			Preview: func(c *ui.Context, _ float32) {
				s.renderNotificationDemo(c, index, d)
			},
			Settings: settings,
			Feedback: feedback,
		}},
		Code: d.source(index, s.locale, d.topEnd),
	}
}

func notificationCatalogEntry(index int) CatalogEntry {
	id := notificationIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: notificationCatalogIndex(index), ID: id,
		Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup: "基础控件", NavigationModule: "通知提醒", Category: "反馈与状态", Topic: "notification", Guide: "notification", sourceFile: "notification.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			s.renderDocumentDetail(c, s.notificationSections(index), size.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.notificationSections(index) },
	}
}
