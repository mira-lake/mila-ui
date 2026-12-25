package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	uibutton "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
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

var notificationCodes = [7]string{
	"Notification-01",
	"Notification-02",
	"Notification-03",
	"Notification-04",
	"Notification-05",
	"Notification-06",
	"Notification-07",
}

type notificationDemo struct {
	feedback  *ui.Signal[string]
	arrivals  int
	syncReady *ui.Signal[bool]
	topEnd    *ui.Signal[bool]
}

type noticeActionBounds struct {
	ui.Rect
	scroll *ui.ScrollState
}

type notificationFamily struct {
	Stack                    notification.State
	Collapsible              *ui.Signal[bool]
	TopEnd                   *ui.Signal[bool]
	active                   *ui.Set[string]
	pager                    ui.Element
	pagerHeight              *ui.Signal[float32]
	actions                  *ui.Signal[noticeActionBounds]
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
		f.active = ui.NewSet[string]()
		f.pagerHeight = ui.NewSignal(float32(0))
		f.actions = ui.NewSignal(noticeActionBounds{})
	}
}

// Track IDs so a replacement keeps the same slot and every dismissal,
// including expiration and eviction, releases it.
func (f *notificationFamily) show(n notification.Notice) {
	var id string
	onClose := n.OnClose
	n.OnClose = func() {
		f.active.Delete(id)
		if onClose != nil {
			onClose()
		}
	}
	id = f.Stack.Show(n)
	f.active.Add(id)
}

func (f *notificationFamily) viewportOptions(toolbarHeight, width, height float32) notification.NotificationViewportOptions {
	f.init()
	collapsible, topEnd := f.Collapsible.Get(), f.TopEnd.Get()
	options := notification.NotificationViewportOptions{
		Margin: notification.NotificationInsets{Top: toolbarHeight},
	}
	if collapsible {
		options.Stack = notification.StackCollapsible
		if !topEnd {
			options.Placement = notification.BottomEnd
		}
	} else if width < browserNarrowWidth {
		// Leave room for page actions when expanded cards span most of the window.
		const visibleStackHeight = 280
		const viewportGutters = 16
		options.Margin.Bottom = max(0, height-toolbarHeight-viewportGutters-visibleStackHeight)
	}
	return options
}

// Bind clearance without replacing the live stack on navigation.
func (f *notificationFamily) avoidBrowserControls(viewport ui.Element) {
	window, stack := ui.Current().Size(), viewport.Size()
	clearance := func() style.Attr {
		pager := f.pagerHeight.Get()
		if pager == 0 {
			return style.Attr{}
		}
		win, row := window.Get(), f.actions.Get()
		top, bottom := browserToolbarHeight+pager, win.Height
		if !row.Empty() && row.X+row.W+theme.SpaceTight > win.Width-stack.Get().Width {
			// Include the transparent gutter. When the actions scroll right
			// up to the pager there is only room below them.
			y := row.Y - row.scroll.Y()
			if y > top+row.H {
				bottom = min(bottom, y)
			} else if y+row.H > top {
				top = y + row.H + theme.SpaceTight
			}
		}
		return style.Of(style.MarginTop(top-browserToolbarHeight), style.MaxHeight(max(0, bottom-top-theme.SpaceTight)))
	}
	// Closing the last notice starts its exit. Keep it in place and stop
	// following layout and scroll until another notice opens.
	var last style.Attr
	viewport.Style(style.Dynamic(func() style.Attr {
		if f.active.Len() != 0 {
			last = clearance()
		}
		return last
	}))
}

func notificationIndex(id string) int        { return stringIndex(notificationIDs, id) }
func noticeCopy(language, key string) string { return galleryText(language, "notice"+key) }

func notificationCatalogIndex(index int) int {
	if index == 6 {
		return 640
	}
	return 203 + index
}

// Keep both commands and their neighbors in place when a label changes.
func notificationCommand(second *ui.Signal[bool], first, next string, o uibutton.Options) ui.Element {
	c := ui.Current()
	return uibutton.Button(func() string {
		if second.Get() {
			return next
		}
		return first
	}, o).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
		size := o.Style.Size
		padding, gap := buttonface.SizeSpacing(size, tok)
		fontSize := buttonface.FontSize(tok, buttonface.Style{Size: size})
		width := max(buttonface.MeasureLabelWidth(c, tok, first, fontSize), buttonface.MeasureLabelWidth(c, tok, next, fontSize))
		if o.Icon != nil {
			width += size.IconSize() + gap
		}
		return style.MinWidth(width + 2*(padding+theme.BorderWidthBase))
	}))
}

func (s *State) renderNotificationDemo(index int, d *notificationDemo) ui.Element {
	c := ui.Current()
	language := c.Locale()
	s.NoticeFamily.init()
	d.init()
	show := func(o notification.Notice) {
		s.NoticeFamily.Collapsible.Set(index == 6)
		if index == 6 {
			s.NoticeFamily.TopEnd.Set(d.topEnd.Peek())
		}
		s.NoticeFamily.show(o)
	}
	button := func(key, label string, variant uibutton.Variant, fn func()) {
		uibutton.Button(label, uibutton.Options{Style: uibutton.Style{Variant: variant}}).Key(key).OnClick(fn)
	}
	neutral := func(key, labelKey string, fn func()) {
		button(key, noticeCopy(language, labelKey), uibutton.Neutral, fn)
	}
	return ui.Row().Style(style.Wrap(true), style.Justify(style.Center), style.Gap(10), style.Align(style.Center)).Children(func() {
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
				show(notification.Notice{ID: "demo-action", Title: noticeCopy(language, "ActionTitle"), Description: noticeCopy(language, "ActionBody"), Tone: notification.Success,
					Duration: -1, Action: noticeCopy(language, "ViewFile"), OnAction: func() { d.feedback.Set(noticeCopy(language, "ActionFeedback")) }})
			})
		case 3:
			neutral("start", "Start", func() {
				show(notification.Notice{ID: "demo-update", Title: noticeCopy(language, "StartTitle"), Description: noticeCopy(language, "StartBody"), Tone: notification.Info, Duration: -1})
			})
			neutral("finish", "Finish", func() {
				show(notification.Notice{ID: "demo-update", Title: noticeCopy(language, "FinishTitle"), Description: noticeCopy(language, "FinishBody"), Tone: notification.Success, ShowProgress: true})
			})
		case 4:
			neutral("stack", "OpenStack", func() {
				for i, item := range []struct{ title, body string }{
					{"StackSaved", ""},
					{"StackExport", noticeCopy(language, "StackShort")},
					{"StackReport", noticeCopy(language, "StackBody")},
					{"StackSynced", ""},
				} {
					show(notification.Notice{
						ID: fmt.Sprintf("demo-stack-%d", i+1), Title: noticeCopy(language, item.title),
						Description: item.body, Tone: notification.Info, Duration: 8 * time.Second,
					})
				}
			})
			button("clear", noticeCopy(language, "Clear"), uibutton.Quiet, func() { s.NoticeFamily.Stack.DismissAll() })
		case 5:
			neutral("pause", "Pause", func() {
				show(notification.Notice{ID: "demo-countdown-pause", Title: noticeCopy(language, "Pause"), Description: noticeCopy(language, "PauseBody"), Tone: notification.Info, Duration: 8 * time.Second, ShowProgress: true})
			})
			neutral("continue", "Continue", func() {
				show(notification.Notice{ID: "demo-countdown-continue", Title: noticeCopy(language, "Continue"), Description: noticeCopy(language, "ContinueBody"), Tone: notification.Info, Duration: 8 * time.Second, ShowProgress: true, NoPauseOnHover: true})
			})
		case 6:
			ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
				neutral("seed", "FoldedOpenBatch", func() {
					show(notification.Notice{
						ID:          "folded-member",
						Title:       noticeCopy(language, "FoldedMemberTitle"),
						Description: noticeCopy(language, "FoldedMemberBody"),
						Tone:        notification.Info,
						Duration:    14 * time.Second,
					})
					show(notification.Notice{
						ID:           "folded-storage",
						Title:        noticeCopy(language, "FoldedStorageTitle"),
						Description:  noticeCopy(language, "FoldedStorageBody"),
						Tone:         notification.Warning,
						Duration:     14 * time.Second,
						ShowProgress: true,
					})
					show(notification.Notice{
						ID:          "folded-billing",
						Title:       noticeCopy(language, "FoldedBillingTitle"),
						Description: noticeCopy(language, "FoldedBillingBody"),
						Tone:        notification.Error,
						Duration:    25 * time.Second,
						Action:      noticeCopy(language, "FoldedRetryAction"),
						OnAction:    func() { d.feedback.Set(noticeCopy(language, "FoldedRetryFeedback")) },
					})
				})
				neutral("arrival", "FoldedArrival", func() {
					releases := [...]string{"FoldedDesktop", "FoldedWeb", "FoldedMobile"}
					release := releases[d.arrivals%len(releases)]
					d.arrivals++
					show(notification.Notice{
						ID:           fmt.Sprintf("folded-release-%d", d.arrivals),
						Title:        noticeCopy(language, release+"Title"),
						Description:  noticeCopy(language, release+"Body"),
						Tone:         notification.Success,
						Duration:     9 * time.Second,
						ShowProgress: true,
					})
				})
				notificationCommand(d.syncReady, noticeCopy(language, "FoldedSyncStart"), noticeCopy(language, "FoldedSyncFinish"),
					uibutton.Options{}).Key("morph").OnClick(func() {
					if !d.syncReady.Peek() {
						d.syncReady.Set(true)
						show(notification.Notice{
							ID:          "folded-sync",
							Title:       noticeCopy(language, "FoldedSyncStartTitle"),
							Description: noticeCopy(language, "FoldedSyncStartBody"),
							Tone:        notification.Info,
							Duration:    -1,
						})
						return
					}
					d.syncReady.Set(false)
					show(notification.Notice{
						ID:           "folded-sync",
						Title:        noticeCopy(language, "FoldedSyncDoneTitle"),
						Description:  noticeCopy(language, "FoldedSyncDoneBody"),
						Tone:         notification.Success,
						Duration:     8 * time.Second,
						ShowProgress: true,
						Action:       noticeCopy(language, "FoldedOpenArchive"),
						OnAction:     func() { d.feedback.Set(noticeCopy(language, "FoldedArchiveFeedback")) },
					})
				})
			})
			ui.Row().Style(style.Gap(10), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				notificationCommand(d.topEnd, noticeCopy(language, "FoldedAnchorBottom"), noticeCopy(language, "FoldedAnchorTop"),
					uibutton.Options{Icon: icons.ArrowUpDown, Style: uibutton.Style{Variant: uibutton.Quiet}}).Key("placement").OnClick(func() {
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

func (s *State) notificationSections(index int) documentDetail {
	d := &s.NoticeFamily.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.NoticeFamily.Modules[index]
	}
	d.init()
	kind := []string{"Basic", "Status", "Action", "Update", "Stack", "Progress", "Folded"}[index]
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
				if index == 6 || s.Browser.ModuleStageOnly || !s.ComponentsOnly {
					s.renderNotificationDemo(index, d)
					return
				}
				s.notificationActions(index, d)
			},
			Feedback: feedback,
		}},
		Code: compiledExample(notificationCodes[index]),
	}
}

func (s *State) notificationActions(index int, d *notificationDemo) {
	f, doc := &s.NoticeFamily, s.documentState()
	body := doc.viewport.Size()
	gap := ui.NewSignal(float32(0))
	var actions ui.Element
	frame := ui.Column().Style(style.Width(style.Fill), style.Align(style.Center), style.PaddingTop(gap.Get)).Children(func() {
		actions = s.renderNotificationDemo(index, d)
	})

	// Leave space for the stack before the first click so consecutive
	// activations never move their targets. Keep the whole row in view.
	frameSize := frame.Size()
	ui.Watch(func() [2]ui.Size { return [2]ui.Size{body.Get(), frameSize.Get()} }, func(sizes, _ [2]ui.Size) {
		scroll := doc.Scroll.Y()
		row := actions.LayoutBounds()
		row.Y += scroll
		f.actions.Set(noticeActionBounds{row, doc.Scroll})
		if sizes[0].Width >= browserDocWideMeasure {
			gap.Set(0)
			return
		}
		room := doc.viewport.LayoutBounds().Y + sizes[0].Height - frame.LayoutBounds().Y - scroll - row.H - theme.SpaceGroup
		gap.Set(min(5*theme.SpacePage, max(0, room)))
	})
	ui.OnCleanup(func() { f.actions.Set(noticeActionBounds{}) })
}

func notificationCatalogEntry(index int) CatalogEntry {
	id := notificationIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: notificationCatalogIndex(index), ID: id,
		Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup: "基础控件", NavigationModule: "通知提醒", Category: "反馈与状态", Topic: "notification", Guide: "notification", sourceFile: "notification.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.notificationSections(index) },
	}
}
