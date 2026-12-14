package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	feedback  *ui.Signal[string]
	arrivals  int
	syncReady *ui.Signal[bool]
	topEnd    *ui.Signal[bool]
	code      exampleCodeCache
}

type notificationFamily struct {
	Stack                    notification.State
	Collapsible              *ui.Signal[bool]
	TopEnd                   *ui.Signal[bool]
	Forms, Modules, Previews [7]notificationDemo
}

func (d *notificationDemo) init() {
	if d.topEnd == nil {
		d.feedback = ui.NewSignal("")
		d.topEnd, d.syncReady = ui.NewSignal(false), ui.NewSignal(false)
	}
}

func (f *notificationFamily) init() {
	if f.Collapsible == nil {
		f.Collapsible, f.TopEnd = ui.NewSignal(false), ui.NewSignal(false)
	}
}

func (f *notificationFamily) viewportOptions(toolbarHeight, width, height float32) notification.NotificationViewportOptions {
	f.init()
	collapsible, topEnd := f.Collapsible.Get(), f.TopEnd.Get()
	options := notification.NotificationViewportOptions{
		Margin: notification.NotificationInsets{Top: toolbarHeight},
	}
	if collapsible {
		options.Stack = notification.NotificationStackCollapsible
		if !topEnd {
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

func (s *State) renderNotificationDemo(index int, d *notificationDemo) {
	c := ui.Current()
	language := c.Locale()
	s.NoticeFamily.init()
	d.init()
	show := func(o notification.Notice) {
		s.NoticeFamily.Collapsible.Set(index == 6)
		if index == 6 {
			s.NoticeFamily.TopEnd.Set(d.topEnd.Peek())
		}
		s.NoticeFamily.Stack.Show(o)
	}
	button := func(key, label string, variant uibutton.Variant, fn func()) {
		uibutton.Button(label, uibutton.Options{Style: uibutton.Style{Variant: variant}}).Key(key).OnClick(fn)
	}
	neutral := func(key, labelKey string, fn func()) {
		button(key, noticeCopy(language, labelKey), uibutton.Neutral, fn)
	}
	ui.Row().Style(style.Wrap(true), style.Justify(style.Center), style.Gap(10), style.Align(style.Center)).Children(func() {
		switch index {
		case 0:
			neutral("open", "Open", func() {
				show(notification.Notice{ID: "demo-basic", Title: noticeCopy(language, "BasicTitle"), Description: noticeCopy(language, "BasicBody")})
			})
		case 1:
			for i, name := range []string{"Info", "Success", "Warning", "Error"} {
				neutral(name, name, func() {
					show(notification.Notice{ID: "demo-status-" + name, Title: noticeCopy(language, name+"Title"), Description: noticeCopy(language, name+"Body"), Tone: notification.Tone(i + 1)})
				})
			}
		case 2:
			neutral("action", "OpenAction", func() {
				show(notification.Notice{ID: "demo-action", Title: noticeCopy(language, "ActionTitle"), Description: noticeCopy(language, "ActionBody"), Tone: notification.NotificationSuccess,
					Duration: -1, Action: noticeCopy(language, "ViewFile"), OnAction: func() { d.feedback.Set(noticeCopy(language, "ActionFeedback")) }})
			})
		case 3:
			neutral("start", "Start", func() {
				show(notification.Notice{ID: "demo-update", Title: noticeCopy(language, "StartTitle"), Description: noticeCopy(language, "StartBody"), Tone: notification.NotificationInfo, Duration: -1})
			})
			neutral("finish", "Finish", func() {
				show(notification.Notice{ID: "demo-update", Title: noticeCopy(language, "FinishTitle"), Description: noticeCopy(language, "FinishBody"), Tone: notification.NotificationSuccess, ShowProgress: true})
			})
		case 4:
			neutral("stack", "OpenStack", func() {
				for i := 1; i <= 4; i++ {
					show(notification.Notice{ID: fmt.Sprintf("demo-stack-%d", i), Title: fmt.Sprintf("%s %d", noticeCopy(language, "StackTitle"), i), Description: noticeCopy(language, "StackBody"), Tone: notification.NotificationInfo, Duration: 8 * time.Second})
				}
			})
		case 5:
			neutral("pause", "Pause", func() {
				show(notification.Notice{ID: "demo-countdown-pause", Title: noticeCopy(language, "Pause"), Description: noticeCopy(language, "PauseBody"), Tone: notification.NotificationInfo, Duration: 8 * time.Second, ShowProgress: true})
			})
			neutral("continue", "Continue", func() {
				show(notification.Notice{ID: "demo-countdown-continue", Title: noticeCopy(language, "Continue"), Description: noticeCopy(language, "ContinueBody"), Tone: notification.NotificationInfo, Duration: 8 * time.Second, ShowProgress: true, NoPauseOnHover: true})
			})
		case 6:
			ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
				neutral("seed", "FoldedOpenBatch", func() {
					show(notification.Notice{
						ID:          "folded-member",
						Title:       noticeCopy(language, "FoldedMemberTitle"),
						Description: noticeCopy(language, "FoldedMemberBody"),
						Tone:        notification.NotificationInfo,
						Duration:    14 * time.Second,
					})
					show(notification.Notice{
						ID:           "folded-storage",
						Title:        noticeCopy(language, "FoldedStorageTitle"),
						Description:  noticeCopy(language, "FoldedStorageBody"),
						Tone:         notification.NotificationWarning,
						Duration:     14 * time.Second,
						ShowProgress: true,
					})
					show(notification.Notice{
						ID:          "folded-billing",
						Title:       noticeCopy(language, "FoldedBillingTitle"),
						Description: noticeCopy(language, "FoldedBillingBody"),
						Tone:        notification.NotificationError,
						Duration:    25 * time.Second,
						Action:      noticeCopy(language, "FoldedRetryAction"),
						OnAction:    func() { d.feedback.Set(noticeCopy(language, "FoldedRetryFeedback")) },
					})
				})
				neutral("arrival", "FoldedArrival", func() {
					d.arrivals++
					show(notification.Notice{
						ID:           fmt.Sprintf("folded-release-%d", d.arrivals),
						Title:        fmt.Sprintf("%s #%d", noticeCopy(language, "FoldedReleaseTitle"), d.arrivals),
						Description:  noticeCopy(language, "FoldedReleaseBody"),
						Tone:         notification.NotificationSuccess,
						Duration:     9 * time.Second,
						ShowProgress: true,
					})
				})
				uibutton.Button(func() string {
					if d.syncReady.Get() {
						return noticeCopy(language, "FoldedSyncFinish")
					}
					return noticeCopy(language, "FoldedSyncStart")
				}, uibutton.Options{Style: uibutton.Style{Variant: uibutton.Neutral}}).Key("morph").OnClick(func() {
					if !d.syncReady.Peek() {
						d.syncReady.Set(true)
						show(notification.Notice{
							ID:          "folded-sync",
							Title:       noticeCopy(language, "FoldedSyncStartTitle"),
							Description: noticeCopy(language, "FoldedSyncStartBody"),
							Tone:        notification.NotificationInfo,
							Duration:    -1,
						})
						return
					}
					d.syncReady.Set(false)
					show(notification.Notice{
						ID:           "folded-sync",
						Title:        noticeCopy(language, "FoldedSyncDoneTitle"),
						Description:  noticeCopy(language, "FoldedSyncDoneBody"),
						Tone:         notification.NotificationSuccess,
						Duration:     8 * time.Second,
						ShowProgress: true,
						Action:       noticeCopy(language, "FoldedOpenArchive"),
						OnAction:     func() { d.feedback.Set(noticeCopy(language, "FoldedArchiveFeedback")) },
					})
				})
			})
			ui.Row().Style(style.Gap(10), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				uibutton.Button(func() string {
					if d.topEnd.Get() {
						return noticeCopy(language, "FoldedAnchorTop")
					}
					return noticeCopy(language, "FoldedAnchorBottom")
				}, uibutton.Options{Style: uibutton.Style{Variant: uibutton.Quiet}}).Key("placement").OnClick(func() {
					s.NoticeFamily.Collapsible.Set(true)
					d.topEnd.Set(!d.topEnd.Peek())
					s.NoticeFamily.TopEnd.Set(d.topEnd.Peek())
				})
				button("clear", noticeCopy(language, "Clear"), uibutton.Quiet, func() {
					s.NoticeFamily.Stack.DismissAll()
				})
			})
		}
	})
}

func (d *notificationDemo) source(index int, language string, topEnd bool) string {
	cacheKey := notificationCodeKey{language: language, topEnd: index == 6 && topEnd}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.build(cacheKey, func() string {
		if index == 6 {
			placement := "notification.NotificationBottomEnd"
			if topEnd {
				placement = "notification.NotificationTopEnd"
			}
			return fmt.Sprintf(`// Keep a notification.State named notices per window.
// Call once in the window root, outside conditional pages:
notification.NotificationViewport(&notices, notification.NotificationViewportOptions{
    Stack:     notification.NotificationStackCollapsible,
    Placement: %s,
})

// In a button handler, add the newest notice last. Hover or Tab expands the stack.
notices.Show(notification.Notice{
    ID: "member", Title: %q, Description: %q,
    Tone: notification.NotificationInfo, Duration: 14 * time.Second,
})
notices.Show(notification.Notice{
    ID: "storage", Title: %q, Description: %q,
    Tone: notification.NotificationWarning, Duration: 14 * time.Second, ShowProgress: true,
})
notices.Show(notification.Notice{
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
		mount := "// Keep a notification.State named notices per window.\n// Call once in the window root, outside conditional pages:\nnotification.NotificationViewport(&notices, notification.NotificationViewportOptions{})\n\n// In the corresponding button's OnClick:\n"
		switch index {
		case 0:
			return mount + fmt.Sprintf(`notices.Show(notification.Notice{
    ID: "export", Title: %q, Description: %q,
})`, noticeCopy(language, "BasicTitle"), noticeCopy(language, "BasicBody"))
		case 1:
			return mount + fmt.Sprintf(`notices.Show(notification.Notice{
    Title: %q, Description: %q,
    Tone: notification.NotificationSuccess,
})
// Other tones: NotificationInfo, NotificationWarning, NotificationError.`, noticeCopy(language, "SuccessTitle"), noticeCopy(language, "SuccessBody"))
		case 2:
			return mount + fmt.Sprintf(`notices.Show(notification.Notice{
    ID: "export", Title: %q, Description: %q,
    Tone: notification.NotificationSuccess, Duration: -1,
    Action: %q, OnAction: openExportedFile,
})`, noticeCopy(language, "ActionTitle"), noticeCopy(language, "ActionBody"), noticeCopy(language, "ViewFile"))
		case 3:
			return mount + fmt.Sprintf(`notices.Show(notification.Notice{
    ID: "export", Title: %q, Description: %q,
    Tone: notification.NotificationInfo, Duration: -1,
})
// When the host receives the actual result, update the same ID:
notices.Show(notification.Notice{
    ID: "export", Title: %q, Description: %q,
    Tone: notification.NotificationSuccess, ShowProgress: true,
})`, noticeCopy(language, "StartTitle"), noticeCopy(language, "StartBody"), noticeCopy(language, "FinishTitle"), noticeCopy(language, "FinishBody"))
		case 4:
			return mount + fmt.Sprintf(`for i := 1; i <= 4; i++ {
    notices.Show(notification.Notice{
        ID: fmt.Sprintf("notice-%%d", i),
        Title: fmt.Sprintf("%%s %%d", %q, i),
        Description: %q,
        Tone: notification.NotificationInfo, Duration: 8 * time.Second,
    })
}
// Oldest is dismissed when a fourth arrives. To dismiss this stack:
notices.DismissAll()`, noticeCopy(language, "StackTitle"), noticeCopy(language, "StackBody"))
		default:
			return mount + fmt.Sprintf(`notices.Show(notification.Notice{
    ID: "countdown-pause", Title: %q, Description: %q,
    Tone: notification.NotificationInfo, Duration: 8 * time.Second,
    ShowProgress: true,
})
// The second button keeps counting while hovered:
notices.Show(notification.Notice{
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
	d.init()
	kind := []string{"Basic", "Status", "Action", "Update", "Stack", "Progress", "Folded"}[index]
	var settings func()
	if index == 4 {
		settings = func() {
			c := ui.Current()

			uibutton.Button(noticeCopy(c.Locale(), "Clear"), uibutton.Options{Style: uibutton.Style{Variant: uibutton.Neutral, Size: uibutton.Small}}).Key("clear").Style(style.AlignSelf(style.Start)).OnClick(func() {
				s.NoticeFamily.Stack.DismissAll()
			})
		}
	}
	var feedback func()
	if index == 2 || index == 6 {
		feedback = func() {
			ui.Show(textDiffers(d.feedback, ""), func() {
				ui.Text(d.feedback).Style(paintutil.BodySize(theme.TokensOf()), style.LineHeight(1.6))
			})
		}
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: noticeCopy(s.locale, kind+"Heading"),
			Preview: func(_ float32) {
				s.renderNotificationDemo(index, d)
			},
			Settings: settings,
			Feedback: feedback,
		}},
		BuildCode: func() string { return d.source(index, s.locale, d.topEnd.Get()) },
	}
}

func notificationCatalogEntry(index int) CatalogEntry {
	id := notificationIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: notificationCatalogIndex(index), ID: id,
		Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup: "基础控件", NavigationModule: "通知提醒", Category: "反馈与状态", Topic: "notification", Guide: "notification", sourceFile: "notification.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.notificationSections(index), size.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.notificationSections(index) },
	}
}
