package gallery

import (
	"strconv"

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
	autoSave      bool
	settingsTab   string
}

func (s *State) contentsCard(c *ui.Context) {
	root := ui.Column(c).FillWidth().MaxWidth(220).MinWidth(0)
	nav := ui.Local(root, "contents", func() tableofcontents.State { return tableofcontents.State{} })
	items := []tableofcontents.Item{
		{ID: "typography", Label: galleryText(c.Locale(), "foundationTextContrastTitle")},
		{ID: "icons", Label: galleryText(c.Locale(), "foundationIconsTitle"), Level: 1, Position: 100},
		{ID: "radii", Label: galleryText(c.Locale(), "foundationRadiiTitle"), Level: 1, Position: 200},
	}
	root.Children(func() {
		tableofcontents.Navigation(c, nav, items, tableofcontents.Reading{Y: s.cardExamples.headingY, Max: 200}, tableofcontents.Options{
			Label: galleryText(c.Locale(), "tocLabel"), Height: 110,
			OnNavigate: func(id string) {
				for _, h := range items {
					if h.ID == id {
						s.cardExamples.headingY = h.Position
						return
					}
				}
			},
		})
	})
}

type messageRailCard struct {
	nav     messagenav.State
	locale  string
	entries []messagenav.Entry
}

func renderMessageRailCard(c *ui.Context, selection *string, chapters bool) {
	row := ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceControl)
	card := ui.Local(row, chapters, func() messageRailCard { return messageRailCard{} })
	if card.entries == nil || card.locale != c.Locale() {
		blocks := conversationBlocks(c)
		entries := make([]messagenav.Entry, 0, len(blocks))
		for _, block := range blocks {
			if !block.entry.Reverted && (chapters || block.entry.Kind == messagenav.Turn) {
				entries = append(entries, block.entry)
			}
		}
		card.entries = entries
		card.locale = c.Locale()
	}
	active := card.entries[0]
	for _, entry := range card.entries {
		if entry.ID == *selection {
			active = entry
			break
		}
	}
	row.Children(func() {
		messagenav.Rail(c.Key("turns"), &card.nav, card.entries, messagenav.Options{
			Label: messageNavText(c, "Label"), Height: 132, ActiveID: active.ID, OnNavigate: func(id string) { *selection = id },
		})
		ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
			ui.Text(c, active.Meta).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
			ui.Text(c, active.Label).FontSize(theme.TokensOf(c).Typography.Body).MaxLines(3)
		})
	})
}

func renderAttachmentCard(_ *State, c *ui.Context) {
	speechbubble.Bubble(c, speechbubble.Options{
		Text:            messageCopy(c.Locale(), "PreviewCaption"),
		MaxWidth:        240,
		Metadata:        messageCopy(c.Locale(), "Meta0"),
		AttachmentCount: 1,
		PreviewLines:    -1,
		Attachments: func() {
			ui.Column(c).Width(192).MaxWidthPercent(100).MinWidth(0).Children(func() {
				speechbubble.Attachment(c, speechbubble.AttachmentOptions{Name: "design-spec.pdf", Metadata: "1.8 MB"})
			})
		},
	})
}

func renderProgressRingCard(_ *State, c *ui.Context) {
	ui.Row(c).AlignItems(ui.Center).Gap(theme.SpaceGroup).Children(func() {
		for _, done := range []int{1, 3, 5} {
			progressring.Ring(c.Key(done), progressring.Options{Total: 5, Completed: done, Size: progressring.XLarge, Center: strconv.Itoa(done)})
		}
	})
}

func renderFileIconsCard(_ *State, c *ui.Context) {
	ui.Column(c).Gap(theme.SpaceTight).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
			icons.DrawFolder(c, true, theme.IconDefault, theme.Tint{})
			ui.Text(c, "src/").FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600)
		})
		for _, name := range []string{"main.go", "app.tsx", "README.md"} {
			ui.Row(c.Key(name)).Padding(0, theme.SpaceGroup).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
				icons.DrawFileType(c, name, theme.IconDefault, theme.Tint{})
				ui.Text(c, name).FontSize(theme.TokensOf(c).Typography.Body)
			})
		}
	})
}

func (s *State) settingsSectionCard(c *ui.Context) {
	label := galleryText(c.Locale(), "settingsDemoAutoSave")
	settings.Section(c, settings.SectionOptions{Title: galleryText(c.Locale(), "settingsDemoSecGeneral")}, func(sc *settings.Scope) {
		sc.Row(c, settings.RowOptions{Title: label}, func() {
			toggle.Switch(c, &s.cardExamples.autoSave, toggle.SwitchOptions{Label: label})
		})
	})
}

func (s *State) settingsSubnavCard(c *ui.Context) {
	locale := c.Locale()
	items := []settings.SubNavItem{
		{ID: "models", Label: galleryText(locale, "settingsDemoTabModels"), Icon: icons.Sparkles()},
		{ID: "account", Label: galleryText(locale, "settingsDemoTabAccount"), Icon: icons.User()},
	}
	settings.SubNavLayout(c, &s.cardExamples.settingsTab, items, settings.SubNavOptions{
		Label: galleryText(locale, "settingsDemoProviderTitle"), Orientation: settings.SubNavHorizontal, ViewportHeight: 128,
	}, func(id string) {
		title, description := "settingsDemoModelsSec", "settingsDemoModelsSecDesc"
		if id == "account" {
			title, description = "settingsDemoAccountSec", "settingsDemoAccountSecDesc"
		}
		ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
			ui.Text(c, galleryText(locale, title)).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600)
			ui.Text(c, galleryText(locale, description)).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
		})
	})
}

func (s *State) settingsAppearanceCard(c *ui.Context) {
	locale := c.Locale()
	tok := theme.TokensOf(c)
	settings.Section(c, settings.SectionOptions{Title: galleryText(locale, "appearancePageTitle")}, func(sc *settings.Scope) {
		sc.Row(c.Key("card-mode"), settings.RowOptions{
			Title: galleryText(locale, "appearanceModeTitle"),
		}, func() {
			ui.Text(c, appearance.ContextSummary(c, s.appearanceSettingsValue())).
				Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).
				TextColor(tok.Text.Secondary).MaxWidth(148).SingleLine().Ellipsis("…")
		})
	})
}
