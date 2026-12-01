package composer

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const completionMeasureCacheCap = 256

func completionMeasureFont(c *ui.Context) string {
	return theme.TokensOf(c).Typography.UIFont
}

type completionMeasureKey struct {
	text     string
	font     string
	size     float32
	weight   int
	features string
	locale   string
}

type completionMeasureCache struct {
	widths map[completionMeasureKey]float32
}

func (cache *completionMeasureCache) measure(c *ui.Context, key completionMeasureKey) float32 {
	if cache != nil {
		if cache.widths == nil {
			cache.widths = make(map[completionMeasureKey]float32, 32)
		} else if w, ok := cache.widths[key]; ok {
			return w
		}
		if len(cache.widths) >= completionMeasureCacheCap {
			clear(cache.widths)
		}
	}
	w, _ := c.MeasureText(0, ui.Span{
		Text:     key.text,
		Font:     key.font,
		Size:     key.size,
		Weight:   key.weight,
		Features: key.features,
	})
	if cache != nil {
		cache.widths[key] = w
	}
	return w
}

func shouldStackVariants(c *ui.Context, cache *completionMeasureCache, baseFont string, popupWidth float32, item CompletionItem) bool {
	tok := theme.TokensOf(c)
	variants := item.Variants
	if len(variants) == 0 {
		return false
	}
	// Check narrow forced stacking before shaping text so narrow popups skip
	// unnecessary MeasureText calls.
	if popupWidth > 0 && popupWidth <= composerNarrowThreshold && len(variants) >= 2 {
		return true
	}
	locale := c.Locale()
	var capW float32
	for i, v := range variants {
		if i > 0 {
			capW += 3
		}
		// Measure with the selected weight (600) matching renderVariantCapsules
		// so proportional Latin and CJK variants pack accurately without
		// shifting rows when moving variant selection.
		w := cache.measure(c, completionMeasureKey{
			text:   v,
			font:   baseFont,
			size:   tok.Typography.Micro,
			weight: 600,
			locale: locale,
		})
		capW += w + 16
	}
	badgeW := float32(0)
	if item.Badge != "" {
		// Padding(1,5) (10) + Border(1)*2 (2) + mainBtn Gap(8) = 20 DIP.
		w := cache.measure(c, completionMeasureKey{
			text:     item.Badge,
			font:     baseFont,
			size:     tok.Typography.Micro,
			weight:   500,
			features: "tnum",
			locale:   locale,
		})
		badgeW = w + 20
	}
	argHintW := float32(0)
	if item.ArgHint != "" {
		// Monospace ArgHint + Padding(1,5) (10) + Border(1)*2 (2) + mainBtn Gap(8) = 20 DIP.
		w := cache.measure(c, completionMeasureKey{
			text:   item.ArgHint,
			font:   tok.Typography.MonoFont,
			size:   tok.Typography.Micro,
			locale: locale,
		})
		argHintW = w + 20
	}
	const minMainWidth float32 = 160
	if popupWidth > 0 {
		avail := popupWidth - 36 - badgeW - argHintW
		if avail-capW < minMainWidth {
			return true
		}
	}
	return len(variants) >= 5 && capW > 260
}

type completionRows struct {
	state     *State
	options   Options
	session   completionSession
	palette   composerPalette
	pathIcons icons.FileTypePalette
	tokens    theme.Tokens
	measure   *completionMeasureCache
	font      string
	width     float32
}

func (rows *completionRows) render(c *ui.Context, index int) bool {
	state, tok := rows.state, rows.tokens
	m := &rows.session.matches[index]
	isActive := index == state.activeIndex
	item := m.item
	folder := isFolderMention(rows.session.trigger.Kind, item)
	selectedVariant := m.variant(state)
	hasVariants := !folder && len(item.Variants) > 0
	stackVariants := hasVariants && shouldStackVariants(c, rows.measure, rows.font, rows.width, item)

	c.Key(m.rowKey)
	var row ui.Element
	if stackVariants {
		row = ui.Column(c).FillWidth().MinWidth(0).MinHeight(34).
			Padding(5, 8).Gap(4).KeepFocus()
	} else {
		row = ui.Row(c).FillWidth().MinWidth(0).MinHeight(34).
			Padding(4, 8).AlignItems(ui.Center).Gap(6).KeepFocus()
	}

	rowHovered := row.Hovered()
	if rowHovered && m.rowKey != state.lastHoveredKey && !isActive {
		state.activeIndex = index
		state.activeItemKey = m.rowKey
		state.activeRowManual = true
		isActive = true
	}

	if tok.Mode == theme.AppearanceBlack {
		row.Radius(tok.Radius.Control)
		oledControl(tok, row, false, isActive)
	} else {
		tok.ApplyInteractiveIn(c, row, isActive, rowHovered, row.Pressed())
	}
	if isActive && state.scrollToActive {
		row.ScrollIntoView()
	}
	row.Children(func() {
		rows.mainButton(c, m, isActive, stackVariants, rowHovered)
		if folder && !rows.options.Completion.DisableFolderDrillDown {
			rows.folderButton(c, m, isActive, rowHovered)
		}
		if hasVariants {
			if isActive || stackVariants {
				rows.variantCapsules(c, m, selectedVariant, isActive, stackVariants)
			} else if selectedVariant != "" {
				ui.Row(c).Shrink(0).Padding(0, 4).Children(func() {
					ui.Text(c, selectedVariant).
						FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
				})
			}
		}
	})

	return rowHovered
}

func (rows *completionRows) mainButton(c *ui.Context, m *completionMatch, isActive, stackVariants, rowHovered bool) {
	item, tok := m.item, rows.tokens
	secondary, _ := popupRowInk(tok, isActive || rowHovered)
	c.Key("main")
	mainBtn := ui.ButtonBase(c).MinWidth(0).MinHeight(26).
		AlignItems(ui.Center).Justify(ui.Start).Gap(8).
		Label(item.Label).AccessSelected(isActive).KeepFocus().TabStop(false)
	if stackVariants {
		mainBtn.FillWidth()
	} else {
		mainBtn.Grow(1)
	}
	if item.Description != "" {
		mainBtn.Tooltip(item.Description)
	}
	mainBtn.Children(func() {
		iconColor := tok.Text.Muted
		if isActive {
			iconColor, _ = semanticSpanStyle(rows.session.trigger.Kind, item.Category, rows.palette)
		}
		if item.Icon == nil && rows.session.trigger.Kind == composercore.TriggerMention {
			ui.Box(c).Size(16, 16).Center().Shrink(0).AccessHidden(true).Children(func() {
				if isFolderMention(rows.session.trigger.Kind, item) {
					rows.pathIcons.DrawFolder(c, isActive, 15, rows.options.iconTint())
				} else {
					rows.pathIcons.DrawFile(c, completionPath(item), 15, rows.options.iconTint())
				}
			})
		} else {
			renderCompletionIcon(c, rows.session.trigger.Kind, item.Category, item.ShortToken, item.Label, item.Icon, 15, iconColor, rows.options.iconTint())
		}

		ui.Text(c, item.Label).
			FontSize(tok.Typography.Label).FontWeight(500).TextColor(tok.Text.Primary).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")

		if item.ArgHint != "" {
			argBg := tok.Surface.Hover
			if isActive {
				argBg = tok.Surface.Base
			}
			ui.Row(c).MinWidth(0).Shrink(1).Padding(1, 5).Radius(tok.Radius.Small).Background(neutralFace(tok, argBg)).Border(1, tok.Border.Subtle).Children(func() {
				ui.Text(c, item.ArgHint).
					Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).
					MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")
			})
		}

		if item.Subtitle != "" {
			ui.Text(c, "· "+item.Subtitle).
				FontSize(tok.Typography.Caption).TextColor(secondary).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
		} else if item.Description != "" {
			ui.Text(c, item.Description).
				FontSize(tok.Typography.Caption).TextColor(secondary).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
		}

		if item.Badge != "" {
			badgeBg := tok.Surface.Hover
			if isActive {
				badgeBg = tok.Surface.Base
			}
			ui.Row(c).Shrink(0).Padding(1, 5).Radius(tok.Radius.Small).Background(neutralFace(tok, badgeBg)).Border(1, tok.Border.Subtle).Children(func() {
				ui.Text(c, item.Badge).FontSize(tok.Typography.Micro).FontWeight(500).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
			})
		}
	})
	mainBtn.OnClick(func() { rows.selectMatch(c, m, m.variant(rows.state)) })
}

func (rows *completionRows) variantCapsules(c *ui.Context, m *completionMatch, selectedVariant string, isActive, stackVariants bool) {
	tok := rows.tokens
	c.Key("variants")
	var capRow ui.Element
	if stackVariants {
		capRow = ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Padding(0, 0, 1, 23).Gap(4)
	} else {
		capRow = ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(3)
	}
	capRow.Children(func() {
		for vi, v := range m.item.Variants {
			variant := v
			selected := strings.EqualFold(variant, selectedVariant)
			c.Key(fmt.Sprintf("var-%d-%s", vi, variant))
			capBtn := ui.ButtonBase(c).Height(22).Padding(0, 7).Radius(theme.RadiusPill).Shrink(0).
				AlignItems(ui.Center).Justify(ui.Center).BorderWidth(1)
			if stackVariants {
				capBtn.MinWidth(0).MaxWidthPercent(100)
			}
			if !isActive {
				// Keep wrapped slots measured, with only the current
				// variant visible and no actions on the inactive row.
				capBtn.Role(ui.RoleNone).IgnoreInput(true).TextColor(tok.Text.Muted)
				if !selected {
					capBtn.Invisible()
				}
			} else {
				capBtn.Label(variant).AccessSelected(selected).KeepFocus().TabStop(false)
				if stackVariants {
					capBtn.Tooltip(variant)
				}
				if selected {
					capBtn.Background(tok.Selection.Surface).
						Border(1, tok.Selection.Border).
						TextColor(tok.Selection.Text)
				} else {
					bg := rows.palette.chipBg
					if capBtn.Hovered() {
						bg = tok.Surface.Hover
					}
					capBtn.Background(bg).
						Border(1, tok.Border.Subtle).
						TextColor(tok.Text.Muted)
				}
				oledControl(tok, capBtn, true, selected)
				capBtn.OnClick(func() { rows.selectMatch(c, m, variant) })
			}
			capBtn.Children(func() {
				weight := 400
				if selected {
					weight = 600
				}
				label := ui.Text(c, variant).FontSize(tok.Typography.Micro).FontWeight(weight).SingleLine()
				if stackVariants {
					label.MinWidth(0).Shrink(1).Ellipsis("…")
				}
			})
		}
	})
}

func (rows *completionRows) selectMatch(c *ui.Context, m *completionMatch, variant string) {
	if rows.session.popupAvailable() {
		applyCompletionSelection(rows.state, rows.options, rows.session.trigger, *m, variant, rows.state.Text, nil)
		rows.state.editorHandle.Focus(c)
	}
}

func (rows *completionRows) folderButton(c *ui.Context, m *completionMatch, isActive, rowHovered bool) {
	state, session, tok := rows.state, rows.session, rows.tokens
	c.Key("open-folder")
	label := i18n.Text(c, "composerCompletionOpenFolder", nil)
	drill := ui.ButtonBase(c).MinWidth(24).Height(24).Radius(tok.Radius.Small).
		AlignItems(ui.Center).Justify(ui.Center).Gap(3).Shrink(0).
		Label(label).KeepFocus().TabStop(false)
	if isActive {
		drill.Padding(0, 4, 0, 6)
	} else {
		drill.Padding(0, 5)
	}
	color := tok.Text.Muted
	if drill.Hovered() {
		drill.Background(tok.Surface.Base).Border(1, tok.Border.Subtle)
		color = tok.Text.Primary
	} else if isActive {
		drill.Background(tok.Surface.Base).Border(1, tok.Border.Control)
		color = tok.Text.Secondary
	} else if rowHovered {
		drill.Background(tok.Surface.Hover)
		color = tok.Text.Muted
	}
	oledControl(tok, drill, isActive, false)
	drill.Children(func() {
		if isActive {
			ui.Text(c, "Tab").FontSize(tok.Typography.Micro).FontWeight(500).TextColor(color).SingleLine().AccessHidden(true)
		}
		ui.Icon(c, forwardChevron(c.Direction())).Size(13, 13).TextColor(color).AccessHidden(true)
	})
	drill.OnClick(func() {
		if session.popupAvailable() && state.Text == session.buildText {
			applyFolderDrillDown(state, session.trigger, *m, state.Text, nil)
			if session.trigger.Explicit {
				state.chooserFilterInput.Focus(c)
			} else {
				state.editorHandle.Focus(c)
			}
		}
	})
}

func (o Options) iconTint() theme.Tint {
	if o.IconTint.IsSet() {
		return o.IconTint
	}
	return o.TagTint
}

func renderCompletionIcon(c *ui.Context, kind composercore.TriggerKind, category, token, label string, glyph *ui.SVG, size float32, color ui.Color, tint theme.Tint) {
	slot := size
	if slot < 16 && size >= 14 {
		slot = 16
	}
	ui.Box(c).Size(slot, slot).Center().Shrink(0).AccessHidden(true).Children(func() {
		if glyph == nil && kind == composercore.TriggerMention {
			name := strings.TrimPrefix(strings.TrimSpace(token), "@")
			if isFolderMention(kind, CompletionItem{Category: category, ShortToken: token, Label: label}) {
				icons.DrawFolder(c, false, size, tint)
				return
			}
			if name == "" {
				name = label
			}
			icons.DrawFileType(c, name, size, tint)
			return
		}
		if glyph == nil {
			glyph = defaultCompletionIcon(kind, category)
		}
		ui.Icon(c, glyph).Size(size, size).TextColor(color).Shrink(0).AccessHidden(true)
	})
}

func defaultCompletionIcon(kind composercore.TriggerKind, category string) *ui.SVG {
	switch kind {
	case composercore.TriggerEntity:
		if strings.EqualFold(category, "session") {
			return icons.MessageSquare()
		}
		return icons.Sparkles()
	case composercore.TriggerSkill:
		return icons.WandSparkles()
	case composercore.TriggerCommand:
		return icons.Terminal()
	default:
		return icons.Hash()
	}
}

func forwardChevron(direction ui.Direction) *ui.SVG {
	if direction == ui.RightToLeft {
		return icons.ChevronLeft()
	}
	return icons.ChevronRight()
}

func backwardChevron(direction ui.Direction) *ui.SVG {
	if direction == ui.RightToLeft {
		return icons.ChevronRight()
	}
	return icons.ChevronLeft()
}
