package gallery

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type notificationCenterDemo struct {
	center    notificationcenter.State
	items     *ui.Signal[*[]notificationcenter.Item]
	serial    int
	selected  *ui.Signal[string]
	language  string
	completed bool
	reject    *ui.Signal[bool]
}

func (d *notificationCenterDemo) adopt(items []notificationcenter.Item) {
	if err := d.center.SetItems(items); err != nil {
		panic(err)
	}
	d.items.Set(new(items))
}

func cloneNotificationItems(items []notificationcenter.Item) []notificationcenter.Item {
	if items == nil {
		return nil
	}
	out := make([]notificationcenter.Item, len(items))
	copy(out, items)
	return out
}

func (d *notificationCenterDemo) taskIndex() int {
	for i, item := range *d.items.Get() {
		if item.ID == "task" {
			return i
		}
	}
	return -1
}

func notificationCenterText(language string) func(string) string {
	return func(key string) string { return galleryText(language, "nc"+key) }
}

func (d *notificationCenterDemo) localizeCenterUpdate(item *notificationcenter.Item, text func(string) string) bool {
	suffix, ok := strings.CutPrefix(item.ID, "update-")
	n, err := strconv.Atoi(suffix)
	if !ok || err != nil || n < 1 || n > d.serial || strconv.Itoa(n) != suffix {
		return false
	}
	// Each set of workspace documents belongs to a different weekly review.
	kinds := [...]string{"Minutes", "Roadmap", "Checklist"}
	kind := kinds[(n-1)%len(kinds)]
	week := (n - 1) / len(kinds)
	review := time.Date(2026, time.December, 7-7*week, 0, 0, 0, 0, time.UTC)
	item.Title = text(kind) + " · " + review.Format(time.DateOnly)
	item.Preview = text(kind + "Preview")
	item.Detail = text(kind + "Detail")
	item.Time = text("Now")
	return true
}

func (d *notificationCenterDemo) renderHeader(onAction func(string)) {
	c := ui.Current()
	ncLive := func(key string) func() string {
		return func() string { return notificationCenterText(c.Locale())(key) }
	}
	if d.items == nil {
		d.items = ui.NewSignal(new([]notificationcenter.Item))
		d.reject = ui.NewSignal(false)
		d.selected = ui.NewSignal("")
	}
	ui.Watch(c.Locale, func(language, _ string) {
		ncText := notificationCenterText(language)
		if *d.items.Peek() == nil {
			d.language = language
			today := ncText("Today")
			earlier := ncText("Earlier")
			items := []notificationcenter.Item{
				{ID: "index", Group: today, Title: ncText("Index"), Preview: ncText("IndexPreview"), Detail: ncText("IndexDetail"), Time: "2m", Action: ncText("View"), Icon: icons.FileText()},
				{ID: "export", Group: today, Tone: notificationcenter.Success, Title: ncText("Export"), Preview: "workspace-notes.pdf \u00b7 2.4 MB", Detail: ncText("ExportDetail"), Time: "18m", Action: ncText("View"), Icon: icons.Download()},
				{ID: "task", Group: today, Tone: notificationcenter.Warning, Title: ncText("Failed"), Preview: ncText("FailedPreview"), Detail: ncText("FailedDetail"), Time: "42m", Action: ncText("View"), Icon: icons.TriangleAlert()},
				{ID: "saved", Group: earlier, Tone: notificationcenter.Success, Title: ncText("Saved"), Preview: ncText("SavedPreview"), Detail: ncText("SavedDetail"), Time: "1d", Read: true, Action: ncText("View"), Icon: icons.Check()},
			}
			d.adopt(items)
		} else if d.language != language {
			d.language = language
			d.localize()
		}
	})
	summary := func() string {
		ncText := notificationCenterText(c.Locale())
		if d.center.UnreadCount() == 1 {
			return ncText("SummaryOne")
		}
		return ncText("Summary")
	}
	palette := theme.TokensOf()

	ui.Row().Style(style.Width(style.Fill), style.Padding(12, 16), style.Align(style.Center), style.Gap(12), style.Radius(10), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.65))).Children(func() {
		ui.Box().Style(style.Width(32), style.Height(32), style.Radius(8), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.5))).AccessHidden(true).Children(func() {
			ui.Icon(icons.Inbox()).Style(style.Width(16), style.Height(16), paintutil.SecondaryText(palette))
		})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2)).Children(func() {
			ui.Text(ncLive("Workspace")).Style(style.FontSize(14), style.FontWeight(600), style.SingleLine(true))
			ui.Text(func() string {
				ncText := notificationCenterText(c.Locale())
				n := d.center.UnreadCount()
				if n == 0 {
					return strings.ReplaceAll(ncText("ReadCount"), "{count}", fmt.Sprint(len(*d.items.Get())))
				}
				return strings.ReplaceAll(summary(), "{count}", fmt.Sprint(n))
			}).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
		})

		notificationcenter.Center(&d.center, notificationcenter.Options{
			Labels: notificationcenter.Labels{
				Title:      ncLive("Title"),
				All:        ncLive("All"),
				Unread:     ncLive("Unread"),
				MarkRead:   ncLive("MarkRead"),
				MarkUnread: ncLive("MarkUnread"),
				MarkAll:    ncLive("MarkAll"),
				Clear:      ncLive("Clear"),
				Empty:      ncLive("Empty"),
				CaughtUp:   ncLive("CaughtUp"),
				Close:      ncLive("Close"),
				Summary:    summary,
				ReadCount:  ncLive("ReadCount"),
				Dismiss:    ncLive("Dismiss"),
				View:       ncLive("View"),
			},
			OnIntent: func(intent notificationcenter.Intent) {
				if d.reject.Peek() {
					return
				}
				items := cloneNotificationItems(*d.items.Peek())
				if intent.Remove {
					kept := items[:0]
					for _, item := range items {
						if !stringContains(intent.IDs, item.ID) {
							kept = append(kept, item)
						}
					}
					clear(items[len(kept):])
					items = kept
				} else {
					for i := range items {
						if stringContains(intent.IDs, items[i].ID) {
							items[i].Read = intent.Read
						}
					}
				}
				d.adopt(items)
			},
			OnAction: onAction,
		})
	})
}

func (d *notificationCenterDemo) render() {
	c := ui.Current()
	ncLive := func(key string) func() string {
		return func() string { return notificationCenterText(c.Locale())(key) }
	}
	palette := theme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Children(func() {
		d.renderHeader(func(id string) {
			d.selected.Set(id)
			d.center.Open.Set(false)
		})

		ui.Column().Style(style.Width(style.Fill), style.MinHeight(124), style.Padding(16, 18), style.Gap(8), paintutil.SurfaceInset(palette), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.6)), style.Radius(10)).Children(func() {
			var curSelection notificationcenter.Item
			var hasSelection bool
			selectionVer := memoVersion(func() bool {
				selected := d.selected.Get()
				var next notificationcenter.Item
				for _, item := range *d.items.Get() {
					if item.ID == selected {
						next = item
						break
					}
				}
				if !hasSelection || next != curSelection {
					curSelection, hasSelection = next, true
					return true
				}
				return false
			})
			selection := func() notificationcenter.Item { selectionVer.Get(); return curSelection }
			ui.Show(func() bool { return selection().ID != "" }, func() {
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
					ui.Icon(func() *ui.SVG {
						if icon := selection().Icon; icon != nil {
							return icon
						}
						return icons.Bell()
					}).Style(style.Width(16), style.Height(16), paintutil.SecondaryText(palette))
					ui.Text(func() string { return selection().Title }).Style(style.FontWeight(600), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					ui.Text(func() string { return selection().Time }).Hidden(func() bool { return selection().Time == "" }).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
				})
				ui.Text(func() string { return selection().Detail }).Style(style.FontSize(13), style.LineHeight(1.6), paintutil.SecondaryText(palette)).Selectable()
			}, func() {
				ui.Text(ncLive("ObjectTitle")).Style(style.FontWeight(600))
				ui.Text(ncLive("ObjectBody")).Style(style.FontSize(13), style.LineHeight(1.55), style.TextColor(style.Palette.TextMuted))
			})
		})

		ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
			button.Button(ncLive("Add"), button.Options{
				Icon:  icons.Plus,
				Style: button.Style{Size: button.Small},
			}).Disabled(func() bool { return len(*d.items.Get()) >= notificationcenter.MaxItems }).OnClick(func() {
				if len(*d.items.Peek()) >= notificationcenter.MaxItems {
					return
				}
				ncText := notificationCenterText(c.Locale())
				d.serial++
				item := notificationcenter.Item{
					ID: fmt.Sprintf("update-%d", d.serial), Group: ncText("Today"),
					Action: ncText("View"), Icon: icons.FileText(),
				}
				d.localizeCenterUpdate(&item, ncText)
				d.adopt(append([]notificationcenter.Item{item}, *d.items.Peek()...))
			})
			button.Button(ncLive("Update"), button.Options{
				Icon:  icons.Check,
				Style: button.Style{Size: button.Small},
			}).Disabled(func() bool { return d.taskIndex() < 0 || d.completed }).OnClick(func() {
				task := d.taskIndex()
				if d.completed || task < 0 {
					return
				}
				ncText := notificationCenterText(c.Locale())
				d.completed = true
				items := cloneNotificationItems(*d.items.Peek())
				item := &items[task]
				item.Title = ncText("Recovered")
				item.Preview = ncText("IndexPreview")
				item.Detail = ncText("RecoveredBody")
				item.Read = false
				item.Tone = notificationcenter.Success
				item.Icon = icons.Check()
				d.adopt(items)
			})
			button.ToggleButton(d.reject, ncLive("Reject"), button.Options{
				Style: button.Style{Size: button.Small},
			})
		})
	})
}

func notificationCenterCatalogEntry() CatalogEntry {
	return CatalogEntry{
		key:  "notification-center",
		Name: galleryText("zh-Hans", "ncTitle"), ShortName: galleryText("zh-Hans", "ncTitle"),
		Purpose:         galleryText("zh-Hans", "ncPurpose"),
		NavigationGroup: "基础控件", NavigationModule: "通知中心", Category: "反馈与状态",
		Topic:      "notification-center",
		Guide:      "notification-center",
		sourceFile: "notificationcenter.go", Measure: MeasureReading,
		LivePreview: true, frame: scrollFrame,
		customRender: func(s *State, size demoSize) { s.NotificationCenter[1].render() },
		sections: func(s *State) documentDetail {
			d := s.notificationCenterOwner()
			module := s.Browser.ModuleStageOnly
			moduleID := s.Browser.Module
			return documentDetail{
				Stages: []documentStage{{
					ID:    "usage",
					Title: galleryText(s.locale, "ncStage"),
					Preview: func(_ float32) {
						if module && s.Browser.ModuleStageHidden {
							return
						}
						if w := s.window; w != nil {
							ui.Show(func() bool {
								route := *w.route.Get()
								if module {
									return route.mode == "module" && route.module == moduleID
								}
								return route.mode == "" && route.code == "NotificationCenter-01"
							}, d.render)
						} else if s.documentStageActive() {
							d.render()
						}
					},
				}},
				Code: compiledExample("NotificationCenter-01"),
			}
		},
	}
}

func (s *State) notificationCenterOwner() *notificationCenterDemo {
	if s.Browser.ModuleStageOnly {
		return &s.NotificationCenter[2]
	}
	return &s.NotificationCenter[0]
}

// localize models host-side adoption of translated content without replacing
// message identities, read facts or the center's disclosure state.
func (d *notificationCenterDemo) localize() {
	ncText := notificationCenterText(d.language)
	today := ncText("Today")
	earlier := ncText("Earlier")
	items := cloneNotificationItems(*d.items.Peek())
	for i := range items {
		item := &items[i]
		group := today
		switch item.ID {
		case "index":
			item.Title = ncText("Index")
			item.Preview = ncText("IndexPreview")
			item.Detail = ncText("IndexDetail")
		case "export":
			item.Title = ncText("Export")
			item.Detail = ncText("ExportDetail")
		case "task":
			item.Title = ncText("Failed")
			item.Preview = ncText("FailedPreview")
			item.Detail = ncText("FailedDetail")
			if d.completed {
				item.Title = ncText("Recovered")
				item.Preview = ncText("IndexPreview")
				item.Detail = ncText("RecoveredBody")
			}
		case "saved":
			group = earlier
			item.Title = ncText("Saved")
			item.Preview = ncText("SavedPreview")
			item.Detail = ncText("SavedDetail")
		default:
			if !d.localizeCenterUpdate(item, ncText) {
				continue
			}
		}
		item.Action = ncText("View")
		item.Group = group
	}
	d.adopt(items)
}
