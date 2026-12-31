package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

var drawerIDs = []string{"drawer-right", "drawer-left"}

func drawerIndex(id string) int { return stringIndex(drawerIDs, id) }

type drawerOutlineChapter struct {
	titleKey string
	bodyKeys []string
}

var drawerOutlineChapters = []drawerOutlineChapter{
	{titleKey: "messageNavChapter1", bodyKeys: []string{"messageNavChapterDetail1", "messageNavReply1", "messageNavReply2"}},
	{titleKey: "messageNavChapter2", bodyKeys: []string{"messageNavChapterDetail2", "messageNavReply3", "messageNavReply4"}},
	{titleKey: "messageNavChapter3", bodyKeys: []string{"messageNavChapterDetail3", "messageNavReply5"}},
	{titleKey: "messageNavChapter4", bodyKeys: []string{"messageNavChapterDetail4", "messageNavReply6", "messageNavReply7", "messageNavReply8"}},
}

type drawerDemo struct {
	Open, Saved                  *ui.Signal[bool]
	Draft                        *ui.Signal[string]
	BodySize, FontStack, Density *ui.Signal[string]
	WrapLines                    *ui.Signal[bool]
	ActiveChapter                *ui.Signal[int]
	Scroll                       *ui.ScrollState
}

func (d *drawerDemo) init() {
	if d.Open != nil {
		return
	}
	d.Open, d.Saved = ui.NewSignal(false), ui.NewSignal(false)
	d.Draft, d.Scroll = ui.NewSignal(""), ui.NewScrollState()
	d.BodySize = ui.NewSignal("subheading")
	d.FontStack = ui.NewSignal("follow")
	d.Density = ui.NewSignal("comfortable")
	d.WrapLines = ui.NewSignal(true)
	d.ActiveChapter = ui.NewSignal(0)
}

type drawerFamily struct{ Forms, Modules, Previews [2]drawerDemo }

func drawerSceneStrings(index int, locale string) (title, description, saveLabel, savedReceipt string) {
	if index == 1 {
		return galleryText(locale, "drawerOutlineTitle"),
			galleryText(locale, "messageNavConversation"),
			galleryText(locale, "drawerOutlineSave"),
			galleryText(locale, "drawerOutlineSaved")
	}
	return galleryText(locale, "drawerTitle"),
		galleryText(locale, "drawerDescription"),
		galleryText(locale, "drawerSave"),
		galleryText(locale, "drawerSaved")
}

func renderDrawerDraftField(d *drawerDemo, label func() string) {
	input.SettingRow(input.FieldOptions{Label: label, Stacked: true}, func() ui.Element {
		field := input.Input(d.Draft, input.Options{Label: label})
		field.OnFocus(func(focused bool) {
			if focused && field.FocusVisible() {
				d.Scroll.ScrollTo(0, 0)
			}
		})
		if ui.Untrack(d.Scroll.Y) == 0 {
			field.AutoFocus()
		}
		return field.Element
	})
}

func drawerReadingSize(t theme.TypographyTokens, id string) float32 {
	switch id {
	case "body":
		return t.Body
	case "section":
		return t.Section
	default:
		return t.Subheading
	}
}

const drawerSerif = "Georgia, serif"

func drawerUIFont(t *theme.Tokens) string {
	if t.Typography.UIFont == "" && t.Native != nil {
		return t.Native.Font
	}
	return t.Typography.UIFont
}

func renderDrawerReadingPreview(d *drawerDemo) {
	c := ui.Current()
	tok := theme.TokensOf()
	var paragraph string
	ui.Watch(c.Locale, func(locale, _ string) {
		paragraph = galleryText(locale, "drawerParagraph")
	})
	card := surface.Card(surface.CardInfo).Style(
		style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.SpaceControl, 14),
		style.Justify(style.Center),
	)
	var content, body ui.Element
	card.Children(func() {
		content = ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceInline))
	})
	content.Children(func() {
		ui.Text(liveGallery("settingsDemoLivePreview")).Style(cardCaption(), paintutil.MutedText(tok))
		ui.Text(func() string {
			if name := strings.TrimSpace(d.Draft.Get()); name != "" {
				return name
			}
			return galleryText(c.Locale(), "foundationTitleSample")
		}).Style(paintutil.PrimaryLabel(tok), style.FontWeight(600))
		body = ui.Text(liveGallery("drawerParagraph")).Style(style.Width(style.Fill), theme.Style(func(t *theme.Tokens) style.Attr {
			size := drawerReadingSize(t.Typography, d.BodySize.Get())
			lh := theme.LineHeightReading
			if d.Density.Get() == "compact" {
				lh = theme.LineHeightCompact
			}
			font := drawerUIFont(t)
			if d.FontStack.Get() == "serif" {
				font = drawerSerif
			}
			return style.Of(
				style.FontSize(size),
				style.SingleLine(!d.WrapLines.Get()),
				style.MaxWidth(style.Percent(100)),
				style.LineHeight(lh),
				style.Font(font),
				style.TextColor(t.Text.Secondary),
			)
		}))
	})

	// Measure the real column before scroll restoration. Only the paragraph
	// needs a reserve; the title and caption always take their natural height.
	type sample struct {
		width, size float32
		font, text  string
	}
	var last sample
	var reserved float32
	card.Measure(func(w, h float32) (float32, float32) {
		width, natural := content.MeasureWithin(w, h)
		_, current := body.MeasureWithin(width, h)
		t := tok.Peek()
		next := sample{width, t.Typography.Section, drawerUIFont(t), paragraph}
		if next != last {
			height := func(font string) float32 {
				attr := style.Of(style.Font(font), style.FontSize(next.size), style.LineHeight(theme.LineHeightReading))
				return c.ShapeText(next.text, attr, width).Height
			}
			last, reserved = next, max(height(next.font), height(drawerSerif))
		}
		return width, natural + max(0, reserved-current)
	})
}

func renderDrawerPreferences(d *drawerDemo) {
	c := ui.Current()
	tok := theme.TokensOf()
	renderDrawerDraftField(d, liveGallery("drawerField"))
	renderDrawerReadingPreview(d)

	bodySizeLabel := liveGallery("markdownReaderBodySize")
	fontTitle := func() string { return i18n.TextFor(c.Locale(), "appearanceReadingFontTitle", nil) }
	fontDesc := func() string { return i18n.TextFor(c.Locale(), "appearanceReadingFontDesc", nil) }
	densityTitle := liveGallery("drawerLineSpacing")
	densityDesc := liveGallery("drawerLineSpacingDesc")
	wrapLabel := liveGallery("switchLabel")
	sizeLabel := func(id string) string {
		return fmt.Sprint(drawerReadingSize(tok.Get().Typography, id))
	}

	settings.Section(settings.SectionOptions{
		Surface: settings.SurfaceFlat,
	}, func(sc *settings.Scope) {
		sc.StackedRow(settings.StackedRowOptions{
			Title: bodySizeLabel,
			Value: func() string { return sizeLabel(d.BodySize.Get()) },
		}, func() {
			segmented.Segmented(d.BodySize, func() []segmented.SegmentOption {
				return []segmented.SegmentOption{
					{ID: "body", Label: sizeLabel("body")},
					{ID: "subheading", Label: sizeLabel("subheading")},
					{ID: "section", Label: sizeLabel("section")},
				}
			}, segmented.Options{Label: bodySizeLabel, Size: button.Small})
		})

		sc.StackedRow(settings.StackedRowOptions{
			Title:       densityTitle,
			Description: densityDesc,
		}, func() {
			segmented.Segmented(d.Density, func() []segmented.SegmentOption {
				locale := c.Locale()
				return []segmented.SegmentOption{
					{ID: "compact", Label: galleryText(locale, "settingsDemoDensityCompact")},
					{ID: "comfortable", Label: galleryText(locale, "settingsDemoDensityComfortable")},
				}
			}, segmented.Options{Label: densityTitle, Size: button.Small})
		})

		sc.StackedRow(settings.StackedRowOptions{
			Title:       fontTitle,
			Description: fontDesc,
		}, func() {
			segmented.Segmented(d.FontStack, func() []segmented.SegmentOption {
				locale := c.Locale()
				return []segmented.SegmentOption{
					{ID: "follow", Label: i18n.TextFor(locale, "appearanceReadingFontFollow", nil)},
					{ID: "serif", Label: i18n.TextFor(locale, "appearanceReadingFontSerif", nil)},
				}
			}, segmented.Options{Label: fontTitle, Size: button.Small})
		})

		sc.Row(settings.RowOptions{
			Title:         wrapLabel,
			MinLabelWidth: 150,
		}, func() {
			toggle.Switch(d.WrapLines, toggle.SwitchOptions{Label: wrapLabel})
		})
	})
}

func renderDrawerOutline(d *drawerDemo) {
	c := ui.Current()
	headings := make([]ui.Element, len(drawerOutlineChapters))
	tok := theme.TokensOf()
	renderDrawerDraftField(d, liveGallery("drawerOutlineNote"))

	// Interactive chapter outline index.
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(4)).Children(func() {
		ui.Text(liveGallery("tocLabel")).Style(cardCaption(), style.FontWeight(600), paintutil.MutedText(tok))
		for i, ch := range drawerOutlineChapters {
			idx := i
			titleKey := ch.titleKey
			label := func() string { return fmt.Sprintf("%02d · %s", idx+1, galleryText(c.Locale(), titleKey)) }
			selected := func() bool { return d.ActiveChapter.Get() == idx }
			button.Button(label, button.Options{
				Style: button.Style{
					Variant:  button.Quiet,
					Size:     button.Small,
					Selected: selected,
				},
			}).Key(idx).Style(style.Width(style.Fill), style.Justify(style.Start)).OnClick(func() {
				d.ActiveChapter.Set(idx)
				headings[idx].ScrollIntoView(ui.ScrollIntoViewOptions{Align: style.Start, NearestContainer: true})
			})
		}
	})

	divider.Divider(divider.Options{Decorative: true})

	// Distinct structured chapter sections with varied paragraph counts and lengths.
	for i, ch := range drawerOutlineChapters {
		idx := i
		titleKey := ch.titleKey
		ui.Column().Key(idx).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.Box().Style(
					style.Width(3),
					style.Height(14),
					style.NoShrink(true),
					paintutil.MicroRadius(tok),
					theme.Style(func(t *theme.Tokens) style.Attr {
						if d.ActiveChapter.Get() == idx {
							return style.Background(t.Selection.Mark)
						}
						return style.Background(t.Border.Subtle)
					}),
				).AccessHidden(true)
				headings[idx] = ui.Text(func() string {
					return fmt.Sprintf("%02d · %s", idx+1, galleryText(c.Locale(), titleKey))
				}).Role(ui.RoleHeading).Style(style.Grow(1), style.MinWidth(0), style.FontWeight(500))
			})
			for j, key := range ch.bodyKeys {
				ui.Text(liveGallery(key)).Key(j).Style(paintutil.BodySize(tok), style.TextColor(style.Palette.TextMuted), style.LineHeight(theme.LineHeightBody))
			}
		})
	}
}

func renderDrawer(index int, d *drawerDemo) {
	d.init()
	ui.OnCleanup(setFlag(d.Open, false))
	c := ui.Current()
	title := func() string { t, _, _, _ := drawerSceneStrings(index, c.Locale()); return t }
	description := func() string { _, desc, _, _ := drawerSceneStrings(index, c.Locale()); return desc }
	saveLabel := func() string { _, _, save, _ := drawerSceneStrings(index, c.Locale()); return save }
	savedReceipt := func() string { _, _, _, saved := drawerSceneStrings(index, c.Locale()); return saved }
	launcher := func() {
		button.StyleButton(ui.Button(liveGallery("drawerOpen")), button.Style{}).OnClick(func() {
			d.Saved.Set(false)
			d.Open.Set(true)
		})
		ui.Show(d.Saved, func() {
			ui.Text(savedReceipt).Role(ui.RoleStatus).Style(style.TextColor(style.Palette.TextMuted))
		})
	}
	if index == 0 {
		ui.Column().Style(style.Align(style.Center), style.Gap(theme.SpaceTight), style.MinHeight(2*theme.ControlHeightMedium)).Children(launcher)
	} else {
		launcher()
	}

	surface.Drawer(d.Open, surface.DrawerOptions{Title: title, Description: description, Side: surface.DrawerSide(index)}, func() {
		if index == 1 {
			renderDrawerOutline(d)
		} else {
			renderDrawerPreferences(d)
		}
	}, func() {
		button.StyleButton(ui.Button(saveLabel), button.Style{Variant: button.Primary}).OnClick(func() {
			d.Saved.Set(true)
			d.Open.Set(false)
		})
	}, d.Scroll)
}

func (s *State) drawerSections(index int) documentDetail {
	d := &s.Drawers.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Drawers.Modules[index]
	}
	title := rawCatalogText(s.locale, CatalogEntry{key: drawerIDs[index]}, "name")
	return documentDetail{
		Stages: []documentStage{{
			ID:      "usage",
			Title:   title,
			Preview: func(_ float32) { renderDrawer(index, d) },
		}},
		Code: compiledExample(fmt.Sprintf("Drawer-%02d", index+1)),
	}
}

func drawerCatalogEntry(index int) CatalogEntry {
	id := drawerIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	name := galleryText("zh-Hans", key+"_name")
	return CatalogEntry{key: id, Name: name, ShortName: name, Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "抽屉", Category: "布局与容器", Topic: "drawer", Guide: "drawer", sourceFile: "drawer.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.drawerSections(index) }}
}
