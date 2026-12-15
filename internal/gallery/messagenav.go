package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
)

type messageNavDemo struct {
	nav      messagenav.NavigatorState
	prefs    *ui.Signal[messagenav.NavigatorPrefs]
	scroll   *ui.ScrollState
	active   *ui.Signal[string]
	selected string
}

type conversationBlock struct {
	entry    messagenav.Entry
	response string
}

func messageNavText(key string) string {
	c := ui.Current()
	return galleryText(c.Locale(), "messageNav"+key)
}

func conversationBlocks() []conversationBlock {
	blocks := make([]conversationBlock, 0, 12)
	chapter := 0
	for n := range 8 {
		i := n + 1
		blocks = append(blocks, conversationBlock{entry: messagenav.Entry{ID: fmt.Sprintf("turn-%d", i), Label: messageNavText(fmt.Sprintf("Prompt%d", i)), Detail: messageNavText(fmt.Sprintf("Reply%d", i)), Round: i, Meta: fmt.Sprintf(messageNavText("Turn"), i)}, response: messageNavText(fmt.Sprintf("Reply%d", i))})
		if i == 2 || i == 4 || i == 6 {
			count := 1
			if i == 4 {
				count = 2
			}
			for range count {
				chapter++
				blocks = append(blocks, conversationBlock{entry: messagenav.Entry{ID: fmt.Sprintf("chapter-%d", chapter), Kind: messagenav.Chapter, Round: i, Label: messageNavText(fmt.Sprintf("Chapter%d", chapter)), Detail: messageNavText(fmt.Sprintf("ChapterDetail%d", chapter)), Meta: fmt.Sprintf(messageNavText("ChapterMeta"), i)}, response: messageNavText(fmt.Sprintf("ChapterDetail%d", chapter))})
			}
		}
		if i == 5 {
			blocks = append(blocks, conversationBlock{entry: messagenav.Entry{ID: "reverted-5", Round: 5, Reverted: true, Label: messageNavText("RevertedPrompt"), Detail: messageNavText("RevertedReply"), Meta: messageNavText("RevertedMeta")}, response: messageNavText("RevertedReply")})
		}
	}
	return blocks
}

func (d *messageNavDemo) render(_ float32, variant int) {
	blocks := conversationBlocks()
	if d.scroll == nil {
		d.scroll = ui.NewScrollState()
		d.prefs = ui.NewSignal(messagenav.NavigatorPrefs{})
		d.active = ui.NewSignal(blocks[0].entry.ID)
	}
	entries := make([]messagenav.Entry, 0, len(blocks))
	for _, b := range blocks {
		if variant != 0 || b.entry.Kind == messagenav.Turn {
			entries = append(entries, b.entry)
		}
	}
	var origin, viewport ui.Element
	anchors := make([]ui.Element, len(blocks))
	reduced := motion.Reduced()
	includeHistory := func() bool { return d.prefs.Get().IncludeReverted }
	var settled bool
	var lastY, destination float32
	locate := func(id string, reflow bool) bool {
		for i, b := range blocks {
			if b.entry.ID != id || !anchors[i].Valid() {
				continue
			}
			target := anchors[i].LayoutBounds()
			if target.H <= 0 {
				return false
			}
			y := min(d.scroll.MaxY(), max(0, target.Y-origin.LayoutBounds().Y-16))
			if reflow && y == destination {
				return false
			}
			d.selected, destination = id, y
			d.active.Set(id)
			lastY = d.scroll.Y()
			if reduced.Peek() || y == lastY || reflow && settled {
				d.scroll.ScrollTo(0, y)
				lastY, settled = y, true
			} else {
				d.scroll.ScrollTo(0, y, ui.Smooth)
				settled = false
			}
			return true
		}
		return false
	}
	navigate := func(id string) { locate(id, false) }
	stopJump := func() {
		if d.selected == "" {
			return
		}
		d.selected = ""
		if d.scroll.Scrolling() {
			d.scroll.ScrollTo(0, d.scroll.Y())
		}
	}
	reading := messageNavText("Reading")
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(12)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(4)).Children(func() {
				ui.Text(messageNavText("Conversation")).Style(style.FontSize(15), style.FontWeight(600))
				ui.Text(func() string {
					id := d.active.Get()
					for _, b := range blocks {
						if b.entry.ID == id {
							return fmt.Sprintf(reading, b.entry.Round, 8)
						}
					}
					return fmt.Sprintf(reading, 1, 8)
				}).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(12)).Children(func() {
			messagenav.Navigator(&d.nav, entries, messagenav.NavigatorOptions{
				Options:    messagenav.Options{Label: prop.Str(messageNavText("Label")), Height: 320, ActiveID: d.active.Get, OnNavigate: navigate},
				Prefs:      d.prefs,
				TotalTurns: func() int { return 8 },
				SavedTurns: func() int { return 9 },
				OnLatest:   func() { navigate("turn-8") },
				OnPrefsChange: func(p messagenav.NavigatorPrefs) {
					if !p.IncludeReverted {
						for _, b := range blocks {
							if b.entry.Reverted && b.entry.ID == d.selected {
								stopJump()
								return
							}
						}
					}
				},
			})
			ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0)).Children(func() {
				viewport = ui.ScrollView().Key("conversation").TrackScroll(d.scroll).Style(style.Width(style.Fill), style.MinWidth(0), style.Height(400)).Role(ui.RoleLog).Label(messageNavText("Conversation"))
				viewport.ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputPointerDown && ev.Button == 0 || ev.Kind == ui.InputKeyDown {
						stopJump()
					}
				}).OnScroll(func(ev ui.ScrollEvent) bool {
					jumping := d.selected != "" && d.scroll.Scrolling()
					d.selected = ""
					if jumping {
						d.scroll.ScrollTo(0, d.scroll.Y()+ev.DY)
					}
					return jumping
				}).Children(func() {
					origin = ui.Column().Key("messages").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(24), style.Padding(16, 8, 80, 8))
					origin.Children(func() {
						for i, b := range blocks {
							show := func() { anchors[i] = conversationMessage(b) }
							if b.entry.Reverted {
								ui.Show(includeHistory, show)
							} else {
								show()
							}
						}
					})
				})
			})
		})
	})

	// Follow the committed viewport. A jump owns the reading position only
	// until the user intervenes or another scroll starts after it settles.
	type position struct {
		y, maxY         float32
		size            ui.Size
		moving, history bool
	}
	size := viewport.Size()
	readers.WatchAny(func() any {
		return position{d.scroll.Y(), d.scroll.MaxY(), size.Get(), d.scroll.Scrolling(), includeHistory()}
	}, func(next, rawPrev any) {
		p := next.(position)
		if p.size.Height <= 0 {
			return
		}
		prev, _ := rawPrev.(position)
		if d.selected != "" {
			// The history preference changes before layout commits the new anchors.
			if (p.maxY != prev.maxY || p.size != prev.size) && locate(d.selected, true) {
				return
			}
			if !settled {
				settled = !p.moving
				lastY = p.y
				return
			}
			if !p.moving && p.y == lastY {
				return
			}
			d.selected = ""
		}
		line := p.y + 24
		if p.maxY > 0 && p.y >= p.maxY-2 {
			line = p.y + p.size.Height
		}
		top := origin.LayoutBounds().Y
		id := blocks[0].entry.ID
		for i, b := range blocks {
			if (b.entry.Reverted && !p.history) || (variant == 0 && b.entry.Kind == messagenav.Chapter) {
				continue
			}
			if r := anchors[i].LayoutBounds(); r.H > 0 && r.Y-top <= line {
				id = b.entry.ID
			}
		}
		d.active.Set(id)
	})
	ui.OnCleanup(func() { d.selected = "" })
}

func conversationMessage(b conversationBlock) ui.Element {
	row := ui.Column().Key(b.entry.ID).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(14))
	row.Children(func() {
		if b.entry.Kind == messagenav.Chapter {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(12), style.Margin(8, 0, 0, 0)).Children(func() {
				ui.Box().Style(style.Width(5), style.Height(5), style.Radius(1), style.Background(style.Palette.Accent))
				ui.Text(b.entry.Label).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(style.Palette.Accent))
				ui.Box().Style(style.Height(1), style.Grow(1), style.Background(style.Palette.Border.Alpha(.5)))
			})
		} else {
			speechbubble.Bubble(speechbubble.Options{Text: prop.Str(b.entry.Label), Metadata: prop.Str(b.entry.Meta), MaxWidth: 460})
		}
		ui.Text(b.response).Style(style.Width(style.Fill), style.MinWidth(0), style.FontSize(14), style.LineHeight(1.7)).Selectable()
	})
	return row
}

const messageNavUsage = `// Retain one NavigatorState per conversation/window.
messagenav.Navigator(&state, anchors, messagenav.NavigatorOptions{
    Options: messagenav.Options{
        Label: prop.Str("Turns & chapters"), ActiveID: readingAnchor.Get,
        OnNavigate: locateOriginalAnchor,
    },
    TotalTurns: func() int { return totalTurns }, SavedTurns: func() int { return savedTurns },
    OnRefresh: refreshIndex, OnLatest: returnToLatest,
})
// Entry.Round supports exact numeric jumps; chapters retain independent IDs.
// Entry.Reverted is revealed by the panel's saved-history switch.`

func (s *State) messageNavDemo(variant int) *messageNavDemo {
	if s == nil {
		return &messageNavDemo{}
	}
	slot := &s.messageNavs[variant]
	if s.Browser.ModuleStageOnly {
		slot = &s.moduleMessageNavs[variant]
	}
	if *slot == nil {
		*slot = &messageNavDemo{}
	}
	return *slot
}

func messageNavSections(s *State, variant int) documentDetail {
	d := s.messageNavDemo(variant)
	return documentDetail{
		Stages: []documentStage{{
			ID:      "navigation",
			Title:   galleryText(s.locale, fmt.Sprintf("messageNavName%d", variant)),
			Preview: func(w float32) { d.render(w, variant) },
		}},
		Code: messageNavUsage,
	}
}

func messageNavCatalogEntry(variant int) CatalogEntry {
	ids := []string{"message-turn-rail", "message-chapter-rail"}
	return CatalogEntry{Index: 736 + variant, ID: ids[variant], Name: galleryText("zh-Hans", fmt.Sprintf("messageNavName%d", variant)), ShortName: galleryText("zh-Hans", fmt.Sprintf("messageNavName%d", variant)), Purpose: galleryText("zh-Hans", fmt.Sprintf("messageNavPurpose%d", variant)), NavigationGroup: "AI 组件", NavigationModule: "Turn 与章节", Category: "会话导航", Topic: "message-navigation", Guide: "message-nav", sourceFile: "messagenav.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return messageNavSections(s, variant) }, customRender: func(s *State, size demoSize) {
		s.messageNavDemo(variant).render(size.ContentWidth, variant)
	}}
}
