package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
)

type messageNavDemo struct {
	nav             messagenav.NavigatorState
	prefs           messagenav.NavigatorPrefs
	scroll          ui.ScrollState
	origin          ui.Handle
	anchors         [13]ui.Handle
	active          string
	selected        string
	lastScrollY     float32
	selectedSettled bool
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
		blocks = append(blocks, conversationBlock{entry: messagenav.Entry{ID: fmt.Sprintf("turn-%d", i), Label: messageNavText(c, fmt.Sprintf("Prompt%d", i)), Detail: messageNavText(c, fmt.Sprintf("Reply%d", i)), Round: i, Meta: fmt.Sprintf(messageNavText(c, "Turn"), i)}, response: messageNavText(c, fmt.Sprintf("Reply%d", i))})
		if i == 2 || i == 4 || i == 6 {
			count := 1
			if i == 4 {
				count = 2
			}
			for range count {
				chapter++
				blocks = append(blocks, conversationBlock{entry: messagenav.Entry{ID: fmt.Sprintf("chapter-%d", chapter), Kind: messagenav.Chapter, Round: i, Label: messageNavText(c, fmt.Sprintf("Chapter%d", chapter)), Detail: messageNavText(c, fmt.Sprintf("ChapterDetail%d", chapter)), Meta: fmt.Sprintf(messageNavText(c, "ChapterMeta"), i)}, response: messageNavText(c, fmt.Sprintf("ChapterDetail%d", chapter))})
			}
		}
		if i == 5 {
			blocks = append(blocks, conversationBlock{entry: messagenav.Entry{ID: "reverted-5", Round: 5, Reverted: true, Label: messageNavText(c, "RevertedPrompt"), Detail: messageNavText(c, "RevertedReply"), Meta: messageNavText(c, "RevertedMeta")}, response: messageNavText(c, "RevertedReply")})
		}
	}
	return blocks
}

func (d *messageNavDemo) syncActive(c *ui.Context, blocks []conversationBlock, variant int) {
	if d.selected != "" {
		if d.selectedSettled {
			if d.scroll.Scrolling() || d.scroll.Y != d.lastScrollY {
				// Release the navigation pin on any subsequent user or
				// programmatic scroll once the original jump has settled.
				d.selected = ""
				d.selectedSettled = false
			} else {
				d.active = d.selected
				return
			}
		} else {
			d.lastScrollY = d.scroll.Y
			if !d.scroll.Scrolling() {
				d.selectedSettled = true
			}
			d.active = d.selected
			return
		}
	}
	d.lastScrollY = d.scroll.Y
	origin := d.origin.Bounds(c)
	viewport := d.scroll.Bounds(c)
	if origin.H <= 0 || viewport.H <= 0 {
		if d.active == "" {
			d.active = blocks[0].entry.ID
		}
		return
	}
	readY := d.scroll.Y + 24
	if d.scroll.MaxY > 0 && d.scroll.Y >= d.scroll.MaxY-2 {
		readY = d.scroll.Y + viewport.H
	}
	resolved := ""
	for i, b := range blocks {
		if b.entry.Reverted && !d.prefs.IncludeReverted {
			continue
		}
		if variant == 0 && b.entry.Kind == messagenav.Chapter {
			continue
		}
		bounds := d.anchors[i].Bounds(c)
		if bounds.H > 0 && bounds.Y-origin.Y <= readY {
			resolved = b.entry.ID
		}
	}
	if resolved != "" {
		d.active = resolved
	} else if d.active == "" {
		d.active = blocks[0].entry.ID
	}
}

func (d *messageNavDemo) render(c *ui.Context, width float32, variant int) {
	blocks := conversationBlocks(c)
	entries := make([]messagenav.Entry, 0, len(blocks))
	for _, b := range blocks {
		if variant != 0 || b.entry.Kind == messagenav.Turn {
			entries = append(entries, b.entry)
		}
	}
	d.syncActive(c, blocks, variant)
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
			d.selectedSettled = false
			d.active = id
			d.scroll.ScrollTo(0, target.Y-origin.Y-16, ui.Smooth)
			return
		}
	}
	currentTurn := 1
	for _, b := range blocks {
		if b.entry.Kind == messagenav.Turn && !b.entry.Reverted {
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
		})
		showReader := func() {
			observe := func(ev ui.InputEvent) {
				if ev.Kind == ui.InputScroll || ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputKeyDown {
					d.selected = ""
					d.selectedSettled = false
				}
			}
			scrollBefore, activeBefore := d.scroll.Y, d.active
			ui.Scroll(c.Key("conversation")).TrackScroll(&d.scroll).FillWidth().MinWidth(0).Height(400).Role(ui.RoleLog).Label(messageNavText(c, "Conversation")).ObserveInput(observe).HandleInput(func(ev ui.InputEvent) bool { observe(ev); return false }).Children(func() {
				ui.Column(c.Key("messages")).FillWidth().MinWidth(0).Padding(16, 8, 80).Gap(24).Bind(&d.origin).Children(func() {
					for i, b := range blocks {
						if b.entry.Reverted && !d.prefs.IncludeReverted {
							continue
						}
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
			if d.selected != "" && !d.scroll.Scrolling() {
				d.selectedSettled = true
				d.lastScrollY = d.scroll.Y
			}
			if d.scroll.Y != scrollBefore {
				d.syncActive(c, blocks, variant)
				if d.active != activeBefore {
					c.Invalidate()
				}
			}
		}
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(12).Children(func() {
			messagenav.Navigator(c.Key("navigator"), &d.nav, entries, messagenav.NavigatorOptions{
				Options:    messagenav.Options{Label: messageNavText(c, "Label"), Height: 320, ActiveID: d.active, OnNavigate: navigate},
				Prefs:      &d.prefs,
				TotalTurns: 8, SavedTurns: 9, OnLatest: func() { navigate("turn-8") },
				OnPrefsChange: func(p messagenav.NavigatorPrefs) {
					if p.IncludeReverted {
						return
					}
					for _, b := range blocks {
						if b.entry.Reverted && b.entry.ID == d.selected {
							d.selected = ""
							if d.scroll.Scrolling() {
								// Stop the glide at the viewport shown when the source was hidden.
								d.scroll.ScrollTo(d.scroll.X, d.scroll.Y, ui.Animation{Duration: time.Millisecond})
							}
							return
						}
					}
				},
			})
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Children(showReader)
		})
	})
}

const messageNavUsage = `// Retain one NavigatorState per conversation/window.
messagenav.Navigator(c, &state, anchors, messagenav.NavigatorOptions{
    Options: messagenav.Options{
        Label: "Turns & chapters", ActiveID: readingAnchor,
        OnNavigate: locateOriginalAnchor,
    },
    TotalTurns: totalTurns, SavedTurns: savedTurns,
    OnRefresh: refreshIndex, OnLatest: returnToLatest,
})
// Entry.Round supports exact numeric jumps; chapters retain independent IDs.
// Entry.Reverted is revealed by the panel's saved-history switch.`

func (s *State) messageNavDemo(variant int) *messageNavDemo {
	if s == nil {
		return nil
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
	return documentDetail{
		Stages: []documentStage{{
			ID:    "navigation",
			Title: galleryText(s.locale, fmt.Sprintf("messageNavName%d", variant)),
			Preview: func(c *ui.Context, w float32) {
				root := ui.Column(c).FillWidth().MinWidth(0)
				d := s.messageNavDemo(variant)
				if d == nil {
					d = *ui.Local(root, "conversation", func() *messageNavDemo { return &messageNavDemo{} })
				}
				root.Children(func() { d.render(c, w, variant) })
			},
		}},
		Code: messageNavUsage,
	}
}

func messageNavCatalogEntry(variant int) CatalogEntry {
	ids := []string{"message-turn-rail", "message-chapter-rail"}
	return CatalogEntry{Index: 736 + variant, ID: ids[variant], Name: galleryText("zh-Hans", fmt.Sprintf("messageNavName%d", variant)), ShortName: galleryText("zh-Hans", fmt.Sprintf("messageNavName%d", variant)), Purpose: galleryText("zh-Hans", fmt.Sprintf("messageNavPurpose%d", variant)), NavigationGroup: "AI 组件", NavigationModule: "Turn 与章节", Category: "会话导航", Topic: "message-navigation", Guide: "message-nav", sourceFile: "messagenav.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return messageNavSections(s, variant) }, render: func(s *State, c *ui.Context, size demoSize) {
		root := ui.Column(c).FillWidth().MinWidth(0)
		d := s.messageNavDemo(variant)
		if d == nil {
			d = *ui.Local(root, "conversation", func() *messageNavDemo { return &messageNavDemo{} })
		}
		root.Children(func() { d.render(c, size.ContentWidth, variant) })
	}}
}
