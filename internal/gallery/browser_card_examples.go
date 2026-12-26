package gallery

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	ui.OnCleanup(nav.Reset)
	heading := ui.NewSignal(s.cardExamples.headingY)
	reading := func() tableofcontents.Reading { return tableofcontents.Reading{Y: heading.Get(), Max: 200} }
	var curItems []tableofcontents.Item
	itemsVer := memoVersion(func() bool {
		language := c.Locale()
		curItems = []tableofcontents.Item{
			{ID: "typography", Label: galleryText(language, "foundationTextContrastTitle")},
			{ID: "icons", Label: galleryText(language, "foundationIconsTitle"), Level: 1, Position: 100},
			{ID: "radii", Label: galleryText(language, "foundationRadiiTitle"), Level: 1, Position: 200},
		}
		return true
	})
	getItems := func() []tableofcontents.Item { itemsVer.Get(); return curItems }
	peekItems := func() []tableofcontents.Item { itemsVer.Peek(); return curItems }
	root.Children(func() {
		tableofcontents.Navigation(nav, getItems, reading, tableofcontents.Options{
			Label:  browserLabel("tocLabel"),
			Height: 110,
			OnNavigate: func(id string) {
				for _, h := range peekItems() {
					if h.ID == id {
						s.cardExamples.headingY = h.Position
						heading.Set(h.Position)
						return
					}
				}
			},
		})
	})
}

func renderMessageRailCard(selection *string, chapters bool) {
	c := ui.Current()
	var curEntries []messagenav.Entry
	entriesVer := memoVersion(func() bool {
		blocks := conversationBlocks(c.Locale())
		entries := make([]messagenav.Entry, 0, len(blocks))
		for _, block := range blocks {
			if !block.entry.Reverted && (chapters || block.entry.Kind == messagenav.Turn) {
				entries = append(entries, block.entry)
			}
		}
		curEntries = entries
		return true
	})
	getEntries := func() []messagenav.Entry { entriesVer.Get(); return curEntries }
	chosen := ui.NewSignal(*selection)
	active := func() messagenav.Entry {
		id := chosen.Get()
		for _, entry := range getEntries() {
			if entry.ID == id {
				return entry
			}
		}
		return getEntries()[0]
	}
	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceControl)).Children(func() {
		messagenav.Rail(&messagenav.State{}, getEntries, messagenav.Options{
			Label: func() string { return messageNavText("Label") }, Height: 132, ActiveID: func() string { return active().ID }, OnNavigate: func(id string) { *selection = id; chosen.Set(id) },
		}).Key("turns")
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(theme.SpaceMicro)).Children(func() {
			ui.Text(func() string { return active().Meta }).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
			ui.Text(func() string { return active().Label }).Style(paintutil.BodySize(theme.TokensOf()), style.MaxLines(3))
		})
	})
}

func renderAttachmentCard(_ *State) {
	c := ui.Current()
	speechbubble.Bubble(speechbubble.Options{
		Text:            func() string { return messageCopy(c.Locale(), "PreviewCaption") },
		MaxWidth:        240,
		Metadata:        func() string { return messageCopy(c.Locale(), "Meta0") },
		AttachmentCount: 1,
		PreviewLines:    -1,
		Attachments: func() {
			ui.Column().Style(style.Width(192), style.MaxWidth(style.Percent(100)), style.MinWidth(0)).Children(func() {
				speechbubble.Attachment(speechbubble.AttachmentOptions{Name: prop.Str("design-spec.pdf"), Metadata: prop.Str("1.8 MB")})
			})
		},
	})
}

func renderProgressRingCard(_ *State) {
	ui.Row().Style(style.Align(style.Center), style.Gap(theme.SpaceGroup)).Children(func() {
		for _, done := range []int{1, 3, 5} {
			progressring.Ring(5, done, progressring.Options{Size: progressring.XLarge, Center: prop.Str(strconv.Itoa(done))}).Key(done)
		}
	})
}

func renderFileIconsCard(_ *State) {
	ui.Column().Style(style.Gap(theme.SpaceTight)).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(theme.SpaceTight)).Children(func() {
			icons.DrawFolder(true, theme.IconDefault, theme.Tint{})
			ui.Text("src/").Style(paintutil.BodySize(theme.TokensOf()), style.FontWeight(600))
		})
		for _, name := range []string{"main.go", "app.tsx", "README.md"} {
			ui.Row().Key(name).Style(style.Padding(0, theme.SpaceGroup), style.Align(style.Center), style.Gap(theme.SpaceTight)).Children(func() {
				icons.DrawFileType(name, theme.IconDefault, theme.Tint{})
				ui.Text(name).Style(paintutil.BodySize(theme.TokensOf()))
			})
		}
	})
}

func (s *State) settingsSectionCard() {
	label := browserLabel("settingsDemoAutoSave")
	settings.Section(settings.SectionOptions{Title: browserLabel("settingsDemoSecGeneral")}, func(sc *settings.Scope) {
		sc.Row(settings.RowOptions{Title: label}, func() {
			if s.cardExamples.autoSave == nil {
				s.cardExamples.autoSave = ui.NewSignal(false)
			}
			toggle.Switch(s.cardExamples.autoSave, toggle.SwitchOptions{Label: label})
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
		Label: browserLabel("settingsDemoProviderTitle"), Orientation: settings.SubNavHorizontal, ViewportHeight: 128,
	}, func(id string) {
		title, description := "settingsDemoModelsSec", "settingsDemoModelsSecDesc"
		if id == "account" {
			title, description = "settingsDemoAccountSec", "settingsDemoAccountSecDesc"
		}
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceMicro)).Children(func() {
			ui.Text(browserLabel(title)).Style(paintutil.BodySize(theme.TokensOf()), style.FontWeight(600))
			ui.Text(browserLabel(description)).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
		})
	})
}

func (s *State) settingsAppearanceCard() {
	tok := theme.TokensOf()
	settings.Section(settings.SectionOptions{Title: browserLabel("appearancePageTitle")}, func(sc *settings.Scope) {
		sc.Row(settings.RowOptions{
			Title: browserLabel("appearanceModeTitle"),
		}, func() {
			ui.Text(func() string { return appearance.ContextSummary(s.liveSettings()) }).
				Style(style.Font(func() string { return tok.Get().Typography.MonoFont }), paintutil.MicroSize(tok), paintutil.SecondaryText(tok), style.MaxWidth(148), style.SingleLine(true), style.Ellipsis("…"))
		})
	})
}
