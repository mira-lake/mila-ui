package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
)

type messageNavDemo struct {
	nav      messagenav.State
	scroll   ui.ScrollState
	origin   ui.Handle
	anchors  [12]ui.Handle
	active   string
	selected string
}

type conversationBlock struct {
	entry    messagenav.Entry
	response string
}

func messageNavText(c *ui.Context, key string) string {
	return galleryText(c.Locale(), "messageNav"+key)
}

func conversationBlocks(c *ui.Context) []conversationBlock {
	blocks := make([]conversationBlock, 0, 12)
	chapter := 0
	for n := range 8 {
		i := n + 1
		blocks = append(blocks, conversationBlock{entry: messagenav.Entry{ID: fmt.Sprintf("turn-%d", i), Label: messageNavText(c, fmt.Sprintf("Prompt%d", i)), Detail: messageNavText(c, fmt.Sprintf("Reply%d", i)), Meta: fmt.Sprintf(messageNavText(c, "Turn"), i)}, response: messageNavText(c, fmt.Sprintf("Reply%d", i))})
		if i == 2 || i == 4 || i == 6 {
			count := 1
			if i == 4 {
				count = 2
			}
			for range count {
				chapter++
				blocks = append(blocks, conversationBlock{entry: messagenav.Entry{ID: fmt.Sprintf("chapter-%d", chapter), Kind: messagenav.Chapter, Label: messageNavText(c, fmt.Sprintf("Chapter%d", chapter)), Detail: messageNavText(c, fmt.Sprintf("ChapterDetail%d", chapter)), Meta: fmt.Sprintf(messageNavText(c, "ChapterMeta"), i)}, response: messageNavText(c, fmt.Sprintf("ChapterDetail%d", chapter))})
			}
		}
	}
	return blocks
}

func (d *messageNavDemo) render(c *ui.Context, width float32, variant int) {
	blocks := conversationBlocks(c)
	entries := make([]messagenav.Entry, 0, len(blocks))
	for _, b := range blocks {
		if variant != 0 || b.entry.Kind == messagenav.Turn {
			entries = append(entries, b.entry)
		}
	}
	if d.active == "" {
		d.active = blocks[0].entry.ID
	}
	navigate := func(id string) {
		for i, b := range blocks {
			if b.entry.ID != id {
				continue
			}
			origin, target := d.origin.Bounds(c), d.anchors[i].Bounds(c)
			if target.H <= 0 {
				return
			}
			d.selected = id
			d.active = id
			d.scroll.ScrollTo(0, target.Y-origin.Y-16, ui.Smooth)
			return
		}
	}
	currentTurn := 1
	for _, b := range blocks {
		if b.entry.Kind == messagenav.Turn {
			fmt.Sscanf(b.entry.ID, "turn-%d", &currentTurn)
		}
		if b.entry.ID == d.active {
			break
		}
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(16)
	if w := root.LayoutBounds().W; w > 0 {
		width = w
	}
	root.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
				ui.Text(c, messageNavText(c, "Conversation")).FontSize(15).FontWeight(600)
				ui.Text(c, fmt.Sprintf(messageNavText(c, "Reading"), currentTurn, 8)).FontSize(11).TextColor(c.Theme().TextMuted)
			})
			button.Button(c.Key("latest"), messageNavText(c, "Latest"), button.ButtonOptions{Icon: icons.ArrowDown(), Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small}}).OnClick(func() { navigate("turn-8") })
		})
		showReader := func() {
			observe := func(ev ui.InputEvent) {
				if ev.Kind == ui.InputScroll || ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputKeyDown {
					d.selected = ""
				}
			}
			ui.Scroll(c.Key("conversation")).TrackScroll(&d.scroll).FillWidth().MinWidth(0).Height(400).Role(ui.RoleLog).Label(messageNavText(c, "Conversation")).ObserveInput(observe).HandleInput(func(ev ui.InputEvent) bool { observe(ev); return false }).Children(func() {
				ui.Column(c.Key("messages")).FillWidth().MinWidth(0).Padding(16, 8, 80).Gap(24).Bind(&d.origin).Children(func() {
					for i, b := range blocks {
						ui.Column(c.Key(b.entry.ID)).FillWidth().MinWidth(0).Gap(14).Bind(&d.anchors[i]).Children(func() {
							if b.entry.Kind == messagenav.Chapter {
								ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(12).Margin(8, 0, 0).Children(func() {
									ui.Box(c).Size(5, 5).Radius(1).Background(c.Theme().Accent)
									ui.Text(c, b.entry.Label).FontSize(12).FontWeight(600).TextColor(c.Theme().Accent)
									ui.Box(c).Height(1).Grow(1).Background(c.Theme().Border.Alpha(.5))
								})
								ui.Text(c, b.response).FillWidth().MinWidth(0).FontSize(14).LineHeight(1.7).Selectable()
							} else {
								speechbubble.Bubble(c.Key("prompt"), speechbubble.Options{Text: b.entry.Label, Metadata: b.entry.Meta, MaxWidth: 460})
								ui.Text(c, b.response).FillWidth().MinWidth(0).FontSize(14).LineHeight(1.7).Selectable()
							}
						})
					}
				})
			})
			if d.selected != "" {
				d.active = d.selected
			} else {
				viewport := d.scroll.Bounds(c)
				line := viewport.Y + 24
				if d.scroll.MaxY > 0 && d.scroll.Y >= d.scroll.MaxY-2 {
					line = viewport.Y + viewport.H
				}
				for i, b := range blocks {
					if variant == 0 && b.entry.Kind == messagenav.Chapter {
						continue
					}
					bounds := d.anchors[i].Bounds(c)
					if bounds.H > 0 && bounds.Y <= line {
						d.active = b.entry.ID
					}
				}
			}
		}
		showNav := func() {
			o := messagenav.Options{Label: messageNavText(c, "Label"), Height: 320, ActiveID: d.active, OnNavigate: navigate}
			if variant < 2 {
				messagenav.Rail(c.Key("rail"), &d.nav, entries, o)
			} else {
				o.Height = 400
				if width < 620 {
					o.Height = 240
				}
				messagenav.Directory(c.Key("directory"), &d.nav, entries, messagenav.DirectoryOptions{Options: o, Search: variant == 2, ChaptersOnly: variant == 3})
			}
		}
		if variant >= 2 && width < 620 {
			showNav()
			showReader()
		} else {
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(20).Children(func() {
				if variant < 2 {
					showNav()
				}
				ui.Column(c).Grow(1).Basis(0).MinWidth(0).Children(showReader)
				if variant >= 2 {
					ui.Column(c).Width(260).Shrink(0).Children(showNav)
				}
			})
		}
	})
}

const messageNavUsage = `// Retain one state per navigation surface/window.
messagenav.Rail(c, &state, anchors, messagenav.Options{
    Label: "Conversation", ActiveID: readingAnchor,
    OnNavigate: func(id string) { locateOriginalAnchor(id) },
})
// Chapters have their own IDs, including several within one turn.
// Directory uses the same entries, with Search or ChaptersOnly enabled.`

func messageNavSource(variant int) string {
	if variant < 2 {
		return messageNavUsage
	}
	mode := "Search: true"
	if variant == 3 {
		mode = "ChaptersOnly: true"
	}
	return `messagenav.Directory(c, &state, anchors, messagenav.DirectoryOptions{
    Options: messagenav.Options{
        Label: "Conversation", Height: 400, ActiveID: readingAnchor,
        OnNavigate: func(id string) { locateOriginalAnchor(id) },
    },
    ` + mode + `,
})`
}

func messageNavSections(s *State, variant int) []documentSection {
	return []documentSection{{ID: "navigation", Title: galleryText(s.locale, fmt.Sprintf("messageNavName%d", variant)), Body: func(c *ui.Context, w float32) {
		s.documentExample(c, documentExampleOptions{ID: fmt.Sprintf("message-navigation-%d", variant), Label: messageNavText(c, "Conversation"), Code: messageNavSource(variant), Preview: func() {
			root := ui.Column(c).FillWidth().MinWidth(0)
			d := ui.Local(root, "conversation", func() *messageNavDemo { return &messageNavDemo{} })
			root.Children(func() { (*d).render(c, w, variant) })
		}})
	}}}
}

func messageNavCatalogEntry(variant int) CatalogEntry {
	ids := []string{"message-turn-rail", "message-chapter-rail", "message-search", "message-chapter-directory"}
	return CatalogEntry{Index: 720 + variant, ID: ids[variant], Name: galleryText("zh-Hans", fmt.Sprintf("messageNavName%d", variant)), ShortName: galleryText("zh-Hans", fmt.Sprintf("messageNavName%d", variant)), Purpose: galleryText("zh-Hans", fmt.Sprintf("messageNavPurpose%d", variant)), NavigationGroup: "AI 组件", NavigationModule: "轮次与章节", Category: "会话导航", Doc: "docs/components/message-navigation.md", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, sections: func(s *State) []documentSection { return messageNavSections(s, variant) }, render: func(s *State, c *ui.Context, size demoSize) {
		root := ui.Column(c).FillWidth().MinWidth(0)
		d := ui.Local(root, "conversation", func() *messageNavDemo { return &messageNavDemo{} })
		root.Children(func() { (*d).render(c, size.ContentWidth, variant) })
	}}
}
