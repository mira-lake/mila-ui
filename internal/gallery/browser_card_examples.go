package gallery

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

// These selections outlive a card's mount. Native navigation handles remain
// on the mounted widget and the document examples retain their own models.
type catalogCardExamples struct {
	headingY      float32
	turn, chapter string
	autoSave      *ui.Signal[bool]
	settingsTab   *ui.Signal[string]
}

func (s *State) contentsCard() {
	c := ui.Current()
	root := ui.Column().Style(style.Width(style.Fill), style.MaxWidth(220), style.MinWidth(0))
	nav := &tableofcontents.State{}
	ui.OnCleanup(nav.Close)
	reading := ui.NewSignal(tableofcontents.Reading{Y: s.cardExamples.headingY, Max: 200})
	items := ui.NewMemoFunc(func() []tableofcontents.Item {
		language := c.Locale()
		return []tableofcontents.Item{
			{ID: "typography", Label: galleryText(language, "foundationTextContrastTitle")},
			{ID: "icons", Label: galleryText(language, "foundationIconsTitle"), Level: 1, Position: 100},
			{ID: "radii", Label: galleryText(language, "foundationRadiiTitle"), Level: 1, Position: 200},
		}
	}, nil)
	root.Children(func() {
		tableofcontents.Navigation(nav, nil, tableofcontents.Reading{}, tableofcontents.Options{ReadingReader: reading,
			ItemsReader: items, LabelReader: ui.NewMemo(browserLabel("tocLabel")), Height: 110,
			OnNavigate: func(id string) {
				for _, h := range items.Peek() {
					if h.ID == id {
						s.cardExamples.headingY = h.Position
						reading.Set(tableofcontents.Reading{Y: h.Position, Max: 200})
						return
					}
				}
			},
		})
	})
}

func renderMessageRailCard(selection *string, chapters bool) {
	entries := ui.NewMemoFunc(func() []messagenav.Entry {
		blocks := conversationBlocks()
		entries := make([]messagenav.Entry, 0, len(blocks))
		for _, block := range blocks {
			if !block.entry.Reverted && (chapters || block.entry.Kind == messagenav.Turn) {
				entries = append(entries, block.entry)
			}
		}
		return entries
	}, nil)
	chosen := ui.NewSignal(*selection)
	active := func() messagenav.Entry {
		id := chosen.Get()
		for _, entry := range entries.Get() {
			if entry.ID == id {
				return entry
			}
		}
		return entries.Get()[0]
	}
	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceControl)).Children(func() {
		messagenav.Rail(&messagenav.State{}, entries, messagenav.Options{
			LabelFunc: func() string { return messageNavText("Label") }, Height: 132, ActiveIDFunc: func() string { return active().ID }, OnNavigate: func(id string) { *selection = id; chosen.Set(id) },
		}).Key("turns")
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(theme.SpaceMicro)).Children(func() {
			ui.Text(func() string { return active().Meta }).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) }), style.TextColor(style.Palette.TextMuted))
			ui.Text(func() string { return active().Label }).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Body) }), style.MaxLines(3))
		})
	})
}

func renderAttachmentCard(_ *State) {
	c := ui.Current()
	speechbubble.Bubble(speechbubble.Options{
		TextFunc:        func() string { return messageCopy(c.Locale(), "PreviewCaption") },
		MaxWidth:        240,
		MetadataFunc:    func() string { return messageCopy(c.Locale(), "Meta0") },
		AttachmentCount: 1,
		PreviewLines:    -1,
		Attachments: func() {
			ui.Column().Style(style.Width(192), style.MaxWidth(style.Percent(100)), style.MinWidth(0)).Children(func() {
				speechbubble.Attachment(speechbubble.AttachmentOptions{Name: "design-spec.pdf", Metadata: "1.8 MB"})
			})
		},
	})
}

func renderProgressRingCard(_ *State) {
	ui.Row().Style(style.Align(style.Center), style.Gap(theme.SpaceGroup)).Children(func() {
		for _, done := range []int{1, 3, 5} {
			progressring.Ring(progressring.Options{Total: 5, Completed: done, Size: progressring.XLarge, Center: strconv.Itoa(done)}).Key(done)
		}
	})
}

func renderFileIconsCard(_ *State) {
	ui.Column().Style(style.Gap(theme.SpaceTight)).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(theme.SpaceTight)).Children(func() {
			icons.DrawFolder(true, theme.IconDefault, theme.Tint{})
			ui.Text("src/").Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Body) }), style.FontWeight(600))
		})
		for _, name := range []string{"main.go", "app.tsx", "README.md"} {
			ui.Row().Key(name).Style(style.Padding(0, theme.SpaceGroup), style.Align(style.Center), style.Gap(theme.SpaceTight)).Children(func() {
				icons.DrawFileType(name, theme.IconDefault, theme.Tint{})
				ui.Text(name).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Body) }))
			})
		}
	})
}

func (s *State) settingsSectionCard() {
	label := browserLabel("settingsDemoAutoSave")
	settings.Section(settings.SectionOptions{TitleFunc: browserLabel("settingsDemoSecGeneral")}, func(sc *settings.Scope) {
		sc.Row(settings.RowOptions{TitleFunc: label}, func() {
			if s.cardExamples.autoSave == nil {
				s.cardExamples.autoSave = ui.NewSignal(false)
			}
			toggle.Switch(s.cardExamples.autoSave, toggle.SwitchOptions{LabelFunc: label})
		})
	})
}

func (s *State) settingsSubnavCard() {
	c := ui.Current()
	items := func() []settings.SubNavItem {
		locale := c.Locale()
		return []settings.SubNavItem{
			{ID: "models", Label: galleryText(locale, "settingsDemoTabModels"), Icon: icons.Sparkles()},
			{ID: "account", Label: galleryText(locale, "settingsDemoTabAccount"), Icon: icons.User()},
		}
	}
	if s.cardExamples.settingsTab == nil {
		s.cardExamples.settingsTab = ui.NewSignal("")
	}
	settings.SubNavLayout(s.cardExamples.settingsTab, items, settings.SubNavOptions{
		LabelFunc: browserLabel("settingsDemoProviderTitle"), Orientation: settings.SubNavHorizontal, ViewportHeight: 128,
	}, func(id string) {
		title, description := "settingsDemoModelsSec", "settingsDemoModelsSecDesc"
		if id == "account" {
			title, description = "settingsDemoAccountSec", "settingsDemoAccountSecDesc"
		}
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceMicro)).Children(func() {
			ui.Text(browserLabel(title)).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Body) }), style.FontWeight(600))
			ui.Text(browserLabel(description)).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Caption) }), style.TextColor(style.Palette.TextMuted))
		})
	})
}

func (s *State) settingsAppearanceCard() {
	tok := theme.TokensOf()
	settings.Section(settings.SectionOptions{TitleFunc: browserLabel("appearancePageTitle")}, func(sc *settings.Scope) {
		sc.Row(settings.RowOptions{
			TitleFunc: browserLabel("appearanceModeTitle"),
		}, func() {
			ui.Text(func() string { return appearance.ContextSummary(s.liveSettings()) }).
				Style(style.Font(func() string { return tok.Get().Typography.MonoFont }), style.FontSize(func() float32 { return tok.Get().Typography.Micro }), style.TextColor(func() style.Color { return tok.Get().Text.Secondary }), style.MaxWidth(148), style.SingleLine(true), style.Ellipsis("…"))
		})
	})
}
