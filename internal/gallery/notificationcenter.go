package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type notificationCenterDemo struct {
	center      notificationcenter.State
	items       []notificationcenter.Item
	serial      int
	selected    string
	initialized bool
	language    string
	completed   bool
	reject      bool
}

func (d *notificationCenterDemo) adopt() {
	if err := d.center.SetItems(d.items); err != nil {
		panic(err)
	}
}

func ncText(c *ui.Context, key string) string { return galleryText(c.Locale(), "nc"+key) }

func (d *notificationCenterDemo) renderHeader(c *ui.Context, onAction func(string)) {
	if !d.initialized {
		d.initialized = true
		d.language = c.Locale()
		today := ncText(c, "Today")
		earlier := ncText(c, "Earlier")
		d.items = []notificationcenter.Item{
			{ID: "index", Group: today, Title: ncText(c, "Index"), Preview: ncText(c, "IndexPreview"), Detail: ncText(c, "IndexDetail"), Time: ncText(c, "Time2m"), Action: ncText(c, "View"), Icon: icons.FileText()},
			{ID: "export", Group: today, Tone: notificationcenter.Success, Title: ncText(c, "Export"), Preview: "workspace-notes.pdf \u00b7 2.4 MB", Detail: ncText(c, "ExportDetail"), Time: ncText(c, "Time18m"), Action: ncText(c, "View"), Icon: icons.Download()},
			{ID: "task", Group: today, Tone: notificationcenter.Warning, Title: ncText(c, "Failed"), Preview: ncText(c, "FailedPreview"), Detail: ncText(c, "FailedDetail"), Time: ncText(c, "Time42m"), Action: ncText(c, "View"), Icon: icons.TriangleAlert()},
			{ID: "saved", Group: earlier, Tone: notificationcenter.Success, Title: ncText(c, "Saved"), Preview: ncText(c, "SavedPreview"), Detail: ncText(c, "SavedDetail"), Time: ncText(c, "Time1d"), Read: true, Action: ncText(c, "View"), Icon: icons.Check()},
		}
		d.adopt()
	}
	if d.language != c.Locale() {
		d.language = c.Locale()
		d.localize(c)
		d.adopt()
	}
	summary := ncText(c, "Summary")
	if d.center.UnreadCount() == 1 {
		summary = ncText(c, "SummaryOne")
	}
	palette := theme.TokensOf(c)

	ui.Row(c).FillWidth().Padding(12, 16).AlignItems(ui.Center).Gap(12).
		Radius(10).Background(c.Theme().Surface).Border(1, c.Theme().Border.Alpha(.65)).Children(func() {
		ui.Box(c).Size(32, 32).Radius(8).Shrink(0).Center().
			Background(c.Theme().Background).Border(1, c.Theme().Border.Alpha(.5)).AccessHidden(true).Children(func() {
			ui.Icon(c, icons.Inbox()).Size(16, 16).TextColor(palette.Text.Secondary)
		})
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, ncText(c, "Workspace")).FontSize(14).FontWeight(600).SingleLine()
			statusText := strings.ReplaceAll(summary, "{count}", fmt.Sprint(d.center.UnreadCount()))
			if d.center.UnreadCount() == 0 {
				statusText = ncText(c, "CaughtUp")
			}
			ui.Text(c, statusText).FontSize(12).TextColor(c.Theme().TextMuted).SingleLine()
		})
		c.Key("center")
		notificationcenter.Center(c, &d.center, notificationcenter.Options{
			Labels: notificationcenter.Labels{
				Title: ncText(c, "Title"), All: ncText(c, "All"), Unread: ncText(c, "Unread"),
				MarkRead: ncText(c, "MarkRead"), MarkUnread: ncText(c, "MarkUnread"), MarkAll: ncText(c, "MarkAll"),
				Clear: ncText(c, "Clear"), Empty: ncText(c, "Empty"), CaughtUp: ncText(c, "CaughtUp"),
				Close: ncText(c, "Close"), Summary: summary, ReadCount: ncText(c, "ReadCount"),
				Dismiss: ncText(c, "Dismiss"), View: ncText(c, "View"),
			},
			OnIntent: func(intent notificationcenter.Intent) {
				if d.reject {
					return
				}
				if intent.Remove {
					d.items = slices.DeleteFunc(d.items, func(i notificationcenter.Item) bool { return slices.Contains(intent.IDs, i.ID) })
				} else {
					for i := range d.items {
						if slices.Contains(intent.IDs, d.items[i].ID) {
							d.items[i].Read = intent.Read
						}
					}
				}
				d.adopt()
			},
			OnAction: onAction,
		})
	})
}

func (d *notificationCenterDemo) render(c *ui.Context) {
	palette := theme.TokensOf(c)
	ui.Column(c).FillWidth().MinWidth(0).Gap(12).Children(func() {
		d.renderHeader(c, func(id string) { d.selected = id; d.center.Open = false })

		ui.Column(c).FillWidth().MinHeight(124).Padding(16, 18).Gap(8).
			Background(palette.Surface.Inset).Border(1, c.Theme().Border.Alpha(.6)).Radius(10).Children(func() {
			found := false
			for _, item := range d.items {
				if item.ID == d.selected {
					found = true
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
						glyph := item.Icon
						if glyph == nil {
							glyph = icons.Bell()
						}
						ui.Icon(c, glyph).Size(16, 16).TextColor(palette.Text.Secondary)
						ui.Text(c, item.Title).FontWeight(600).Grow(1).MinWidth(0).SingleLine()
						if item.Time != "" {
							ui.Text(c, item.Time).FontSize(12).TextColor(c.Theme().TextMuted).Shrink(0)
						}
					})
					ui.Text(c, item.Detail).FontSize(13).LineHeight(1.6).TextColor(palette.Text.Secondary).Selectable()
				}
			}
			if !found {
				ui.Text(c, ncText(c, "ObjectTitle")).FontWeight(600)
				ui.Text(c, ncText(c, "ObjectBody")).FontSize(13).LineHeight(1.55).TextColor(c.Theme().TextMuted)
			}
		})

		ui.Row(c).Wrap().Gap(8).Children(func() {
			button.Button(c, ncText(c, "Add"), button.Options{
				Icon:  icons.Plus(),
				Style: button.Style{Size: button.Small, Disabled: len(d.items) >= notificationcenter.MaxItems},
			}).OnClick(func() {
				d.serial++
				id := fmt.Sprintf("update-%d", d.serial)
				d.items = append([]notificationcenter.Item{{
					ID: id, Group: ncText(c, "Today"),
					Title:   fmt.Sprintf("%s %d", ncText(c, "Index"), d.serial),
					Preview: ncText(c, "IndexPreview"), Detail: ncText(c, "IndexDetail"),
					Time: ncText(c, "Now"), Action: ncText(c, "View"), Icon: icons.FileText(),
				}}, d.items...)
				d.adopt()
			})
			task := slices.IndexFunc(d.items, func(item notificationcenter.Item) bool { return item.ID == "task" })
			button.Button(c, ncText(c, "Update"), button.Options{
				Icon:  icons.Check(),
				Style: button.Style{Size: button.Small, Disabled: d.completed || task < 0},
			}).OnClick(func() {
				d.completed = true
				item := &d.items[task]
				item.Title = ncText(c, "Recovered")
				item.Preview = ncText(c, "IndexPreview")
				item.Detail = ncText(c, "RecoveredBody")
				item.Read = false
				item.Tone = notificationcenter.Success
				item.Icon = icons.Check()
				d.adopt()
			})
			button.ToggleButton(c, &d.reject, ncText(c, "Reject"), button.Options{
				Style: button.Style{Size: button.Small},
			})
		})
	})
}

func notificationCenterCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index: 708, ID: "notification-center",
		Name: galleryText("zh-Hans", "ncTitle"), ShortName: galleryText("zh-Hans", "ncTitle"),
		Purpose:         galleryText("zh-Hans", "ncPurpose"),
		NavigationGroup: "基础控件", NavigationModule: "通知中心", Category: "反馈与状态",
		Topic:      "notification-center",
		Guide:      "notification-center",
		sourceFile: "notificationcenter.go", Measure: MeasureReading,
		LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) { s.NotificationCenter[1].render(c) },
		sections: func(s *State) documentDetail {
			return documentDetail{
				Stages: []documentStage{{
					ID:    "usage",
					Title: galleryText(s.locale, "ncTitle"),
					Preview: func(c *ui.Context, _ float32) {
						// The browser retains hidden detail content. Unmount this
						// overlay trigger when leaving it, retaining the host model.
						if s.documentStageActive() {
							s.notificationCenterOwner().render(c)
						}
					},
				}},
				Code: notificationCenterSource,
			}
		},
	}
}

const notificationCenterSource = `// Keep center and items on the window model. Adopt when the host data changes:
if err := center.SetItems(items); err != nil { panic(err) }
notificationcenter.Center(c, &center, notificationcenter.Options{
    OnIntent: func(intent notificationcenter.Intent) {
        // Apply intent.IDs to authoritative data, then adopt the accepted snapshot.
        applyNotificationIntent(intent)
    },
    OnAction: func(id string) { openNotificationObject(id) },
})`

func (s *State) notificationCenterOwner() *notificationCenterDemo {
	if s.Browser.ModuleStageOnly {
		return &s.NotificationCenter[2]
	}
	return &s.NotificationCenter[0]
}

// localize models host-side adoption of translated content without replacing
// message identities, read facts or the center's disclosure state.
func (d *notificationCenterDemo) localize(c *ui.Context) {
	today := ncText(c, "Today")
	earlier := ncText(c, "Earlier")
	for i := range d.items {
		item := &d.items[i]
		item.Action = ncText(c, "View")
		item.Group = today
		switch item.ID {
		case "index":
			item.Title = ncText(c, "Index")
			item.Preview = ncText(c, "IndexPreview")
			item.Detail = ncText(c, "IndexDetail")
			item.Time = ncText(c, "Time2m")
		case "export":
			item.Title = ncText(c, "Export")
			item.Detail = ncText(c, "ExportDetail")
			item.Time = ncText(c, "Time18m")
		case "task":
			item.Title = ncText(c, "Failed")
			item.Preview = ncText(c, "FailedPreview")
			item.Detail = ncText(c, "FailedDetail")
			item.Time = ncText(c, "Time42m")
			if d.completed {
				item.Title = ncText(c, "Recovered")
				item.Preview = ncText(c, "IndexPreview")
				item.Detail = ncText(c, "RecoveredBody")
			}
		case "saved":
			item.Group = earlier
			item.Title = ncText(c, "Saved")
			item.Preview = ncText(c, "SavedPreview")
			item.Detail = ncText(c, "SavedDetail")
			item.Time = ncText(c, "Time1d")
		default:
			if suffix, ok := strings.CutPrefix(item.ID, "update-"); ok {
				item.Title = ncText(c, "Index") + " " + suffix
				item.Time = ncText(c, "Now")
				item.Preview = ncText(c, "IndexPreview")
				item.Detail = ncText(c, "IndexDetail")
				item.Time = ncText(c, "Now")
			}
		}
	}
}
