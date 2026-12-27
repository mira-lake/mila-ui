package composer

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const variantCapsuleWeight = 600

func shouldStackVariants(cache *textmeasure.Table, tok theme.Tokens, popupWidth float32, item CompletionItem) bool {
	baseFont := tok.Typography.UIFont
	variants := item.Variants
	if len(variants) == 0 {
		return false
	}
	// Check narrow forced stacking before shaping text so narrow popups skip
	// unnecessary MeasureText calls.
	if popupWidth > 0 && popupWidth <= composerNarrowThreshold && len(variants) >= 2 {
		return true
	}
	var capW float32
	for i, v := range variants {
		if i > 0 {
			capW += 3
		}
		// Use the same typography and horizontal insets as the rendered capsule.
		w := cache.Measure(textmeasure.Key{
			Text:   v,
			Font:   baseFont,
			Size:   tok.Typography.Micro,
			Weight: variantCapsuleWeight,
		})
		capW += w + 16
	}
	badgeW := float32(0)
	if item.Badge != "" {
		// Padding(1,5) (10) + Border(1)*2 (2) + mainBtn Gap(8) = 20 DIP.
		w := cache.Measure(textmeasure.Key{
			Text:     item.Badge,
			Font:     baseFont,
			Size:     tok.Typography.Micro,
			Weight:   500,
			Features: "tnum",
		})
		badgeW = w + 20
	}
	argHintW := float32(0)
	if item.ArgHint != "" {
		// Monospace ArgHint + Padding(1,5) (10) + Border(1)*2 (2) + mainBtn Gap(8) = 20 DIP.
		w := cache.Measure(textmeasure.Key{
			Text: item.ArgHint,
			Font: tok.Typography.MonoFont,
			Size: tok.Typography.Micro,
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
	active    *ui.Signal[int]
	state     *State
	options   resolvedOptions
	session   completionSession
	palette   composerPalette
	pathIcons icons.FileTypePalette
	tokens    ui.Reader[*theme.Tokens]
	dir       ui.Reader[ui.Direction]
	measure   *textmeasure.Table
	width     float32
}

func (rows *completionRows) render(index int) {
	state, tok := rows.state, *rows.tokens.Peek()
	m := &rows.session.matches[index]
	active := func() bool { return index == rows.active.Get() }
	isActive := index == state.comp.activeIndex
	item := m.item
	folder := isFolderMention(rows.session.trigger.Kind, item)
	selectedVariant := m.variant(state)
	hasVariants := !folder && len(item.Variants) > 0
	stackVariants := hasVariants && shouldStackVariants(rows.measure, tok, rows.width, item)

	var row ui.Element
	if stackVariants {
		row = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(34), s.Padding(5, 8), s.Gap(4)).KeepFocus()
	} else {
		row = ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(34), s.Padding(4, 8), s.Align(s.Center), s.Gap(6)).KeepFocus()
	}

	row.Key(itemKey("item", m.rowKey))
	cursor := rows.session.cursor
	if len(cursor.rows) == 0 {
		cursor.first = index
	}
	cursor.rows = append(cursor.rows, row)
	rowHovered := m.rowKey == state.comp.lastHoveredKey
	row.OnPointerMove(func(_, _ float32) {
		if rows.session.popupAvailable() && m.rowKey != state.comp.lastHoveredKey {
			state.comp.lastHoveredKey = m.rowKey
			if state.comp.activeIndex != index {
				state.comp.activeIndex = index
				state.comp.activeItemKey = m.rowKey
				state.comp.activeRowManual = true
				rows.active.Set(index)
			}
		}
	})
	if tok.Traits.StrokeElevation {
		row.Style(s.Radius(tok.Radius.Control))
		oledControl(tok, row, false, false)
		row.Style(s.Dynamic(func() s.Attr {
			if active() {
				return stroke(theme.BorderWidthBase, rows.tokens.Get().Selection.Border)
			}
			return s.BorderColor(s.Transparent)
		}))
	} else {
		row.Style(s.Dynamic(func() s.Attr {
			tok := rows.tokens.Get()
			on := active()
			return s.Of(tok.InteractiveStyle(on, false, false), s.Hover(tok.InteractiveStyle(on, true, false)), s.Pressed(tok.InteractiveStyle(on, true, true)))
		}))
		ui.Watch(active, func(_, _ bool) { row.Repaint() })
		ui.Watch(func() bool { return rows.dir.Get() == ui.RightToLeft }, func(_, _ bool) { row.Repaint() })
		row.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if rows.active.Peek() == index {
				composerTokens(p).PaintSelectionMark(p, r, rows.dir.Peek())
			}
		})
	}
	if isActive && state.comp.scrollToActive {
		ui.Current().Post(func() {
			if row.Valid() {
				row.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		})
	}
	row.Children(func() {
		rows.mainButton(m, active, stackVariants, rowHovered)
		if folder && !rows.options.Completion.DisableFolderDrillDown {
			mount.KeyedBool(active, func(isActive bool) {
				rows.folderButton(m, isActive, rowHovered)
			})
		}
		if hasVariants {
			mount.KeyedBool(active, func(isActive bool) {
				if isActive || stackVariants {
					rows.variantCapsules(m, selectedVariant, isActive, stackVariants)
				} else if selectedVariant != "" {
					ui.Row().Style(s.NoShrink(true), s.Padding(0, 4)).Children(func() {
						ui.Text(selectedVariant).
							Style(composerface.MicroStyle(rows.tokens), s.SingleLine(true))
					})
				}
			})
		}
	})
}

func (rows *completionRows) mainButton(m *completionMatch, active func() bool, stackVariants, rowHovered bool) {
	item, tok := m.item, *rows.tokens.Peek()
	secondary := func() s.Color {
		c, _ := popupRowInk(*rows.tokens.Get(), active() || rowHovered)
		return c
	}

	// The list target spans the item glyph, label and argument hint.
	mainBtn := ui.ButtonBase().Style(s.MinWidth(0), s.MinHeight(26), s.Align(s.Center), s.Justify(s.Start), s.Gap(8)).
		Label(item.Label).AccessSelected(active).KeepFocus().TabStop(false)
	if stackVariants {
		mainBtn.Style(s.Width(s.Fill))
	} else {
		mainBtn.Style(s.Grow(1))
	}
	if item.Description != "" {
		mainBtn.Tooltip(item.Description)
	}
	mainBtn.Children(func() {
		iconColor := func() s.Color {
			if active() {
				c, _ := semanticSpanStyle(rows.session.trigger.Kind, item.Category, rows.palette)
				return c
			}
			return rows.tokens.Get().Text.Muted
		}
		if item.Icon == nil && rows.session.trigger.Kind == composercore.TriggerMention {
			ui.Box().Style(s.Width(16), s.Height(16), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).AccessHidden(true).Children(func() {
				if isFolderMention(rows.session.trigger.Kind, item) {
					mount.KeyedBool(active, func(isActive bool) {
						rows.pathIcons.DrawFolder(isActive, 15, rows.options.iconTint())
					})
				} else {
					rows.pathIcons.DrawFile(completionPath(item), 15, rows.options.iconTint())
				}
			})
		} else {
			glyph := item.Icon
			if glyph == nil {
				glyph = defaultCompletionIcon(rows.session.trigger.Kind, item.Category)
			}
			ui.Box().Style(s.Width(16), s.Height(16), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).AccessHidden(true).Children(func() {
				ui.Icon(glyph).Style(s.Width(15), s.Height(15), s.TextColor(iconColor), s.NoShrink(true)).AccessHidden(true)
			})
		}

		ui.Text(item.Label).
			Style(s.FontSize(tok.Typography.Label), s.FontWeight(500), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"))

		if item.ArgHint != "" {
			tag.Tag(item.ArgHint, tag.Options{
				Tone:      func() tag.Tone { return tag.Neutral },
				Size:      tag.Micro,
				Monospace: true,
			}).Style(s.MinWidth(0), s.MaxWidth(s.Percent(76)), s.Overflow(s.Clip), s.Shrink(1), s.Background(func() s.Color {
				cur := *rows.tokens.Get()
				bg := cur.Surface.Hover
				if active() {
					bg = cur.Surface.Base
				}
				return neutralFace(cur, bg)
			}), s.BorderWidth(1), s.BorderColor(tok.Border.Subtle))
		}

		if item.Subtitle != "" {
			ui.Text("· "+item.Subtitle).
				Style(s.FontSize(tok.Typography.Caption), s.TextColor(secondary), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"))
		} else if item.Description != "" {
			ui.Text(item.Description).
				Style(s.FontSize(tok.Typography.Caption), s.TextColor(secondary), s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.Ellipsis("…"))
		}

		if item.Badge != "" {
			tag.Tag(item.Badge, tag.Options{
				Tone: func() tag.Tone { return tag.Neutral },
				Size: tag.Micro,
			}).Style(s.Background(func() s.Color {
				cur := *rows.tokens.Get()
				bg := cur.Surface.Hover
				if active() {
					bg = cur.Surface.Base
				}
				return neutralFace(cur, bg)
			}), s.BorderWidth(1), s.BorderColor(tok.Border.Subtle), s.FontFeatures("tnum"))
		}
	})
	mount.BindGuardedClick(mainBtn, func() bool { return rows.session.popupAvailable() }, func() {
		rows.selectMatch(m, m.variant(rows.state))
	})
}

func (rows *completionRows) variantCapsules(m *completionMatch, selectedVariant string, isActive, stackVariants bool) {
	tok := *rows.tokens.Peek()

	var capRow ui.Element
	if stackVariants {
		capRow = ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Padding(0, 0, 1, 23), s.Gap(4))
	} else {
		capRow = ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(3))
	}
	capRow.Children(func() {
		for vi, v := range m.item.Variants {
			variant := v
			selected := strings.EqualFold(variant, selectedVariant)

			capBtn := button.Button(variant, button.Options{
				Style: button.Style{
					Size:     button.Mini,
					Variant:  button.Quiet,
					Pill:     true,
					Selected: prop.Flag(selected && isActive),
				},
			}).Style(s.FontSize(tok.Typography.Micro)).Style(s.FontWeight(variantCapsuleWeight)).Style(s.Padding(0, 7))
			capBtn.Key("var-" + strconv.Itoa(vi) + "-" + keyPart(variant))
			if stackVariants {
				capBtn.Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)))
			}
			if !isActive {
				// Keep wrapped slots measured, with only the current
				// variant visible and no actions on the inactive row.
				capBtn.Role(ui.RoleNone).IgnoreInput(true).Style(s.TextColor(tok.Text.Muted))
				if !selected {
					capBtn.Style(s.Opacity(0))
				}
			} else {
				capBtn.Label(variant).AccessSelected(selected).KeepFocus().TabStop(false)
				if stackVariants {
					capBtn.Tooltip(variant)
				}
				if selected {
					capBtn.Style(s.Background(tok.Selection.Surface)).
						Style(s.BorderWidth(1), s.BorderColor(tok.Selection.Border)).
						Style(s.TextColor(tok.Selection.Text))
				} else {
					bg := rows.palette.chipBg
					capBtn.Style(s.Hover(s.Background(neutralFace(tok, tok.Surface.Hover))))
					capBtn.Style(s.Background(bg)).
						Style(s.BorderWidth(1), s.BorderColor(tok.Border.Subtle)).
						Style(s.TextColor(tok.Text.Muted))
				}
				oledControl(tok, capBtn, true, selected)
				mount.BindGuardedClick(capBtn, func() bool { return rows.session.popupAvailable() }, func() {
					rows.selectMatch(m, variant)
				})
			}
		}
	})
}

func (rows *completionRows) selectMatch(m *completionMatch, variant string) {
	if rows.session.popupAvailable() && rows.session.buildText == rows.state.Text && rows.session.revision == rows.state.ed.draftRevision {
		applyCompletionSelection(rows.state, rows.options, rows.session.trigger, *m, variant, rows.state.Text, nil)
		rows.state.ed.editorHandle.Focus()
		rows.state.Refresh()
	}
}

func (rows *completionRows) folderButton(m *completionMatch, isActive, rowHovered bool) {
	state, session, tok := rows.state, rows.session, *rows.tokens.Peek()

	label := i18n.Text("composerCompletionOpenFolder", nil)
	style := button.Style{Size: button.Compact, Variant: button.Quiet}
	var drill ui.Element
	if isActive {
		drill = button.Button("Tab", button.Options{Style: style, EndIcon: func() *ui.SVG { return forwardChevron(rows.dir.Get()) }}).Label(label)
	} else {
		style.IconOnly = true
		drill = button.Button(label, button.Options{
			Icon:     func() *ui.SVG { return forwardChevron(rows.dir.Get()) },
			Style:    style,
			Progress: true,
		})
	}
	drill.KeepFocus().TabStop(false)
	color := tok.Text.Muted
	drill.Style(s.Hover(s.Background(neutralFace(tok, tok.Surface.Base)), s.BorderWidth(1), s.BorderColor(tok.Border.Subtle), s.TextColor(tok.Text.Primary)))
	if isActive {
		drill.Style(s.Background(tok.Surface.Base)).Style(s.BorderWidth(1), s.BorderColor(tok.Border.Control))
		color = tok.Text.Secondary
	} else if rowHovered {
		drill.Style(s.Background(tok.Surface.Hover))
		color = tok.Text.Muted
	}
	oledControl(tok, drill, isActive, false)
	drill.Style(s.TextColor(color))
	mount.BindGuardedClick(drill, func() bool {
		return session.popupAvailable() && state.Text == session.buildText
	}, func() {
		applyFolderDrillDown(state, session.trigger, *m, state.Text, nil, rows.options.OnTextChange)
		state.Refresh()
		if session.trigger.Explicit {
			state.comp.chooserFilterInput.Focus()
		} else {
			state.ed.editorHandle.Focus()
		}
	})
}

func (o Options) iconTint() theme.Tint {
	if o.IconTint.IsSet() {
		return o.IconTint
	}
	return o.TagTint
}

func renderCompletionIcon(kind composercore.TriggerKind, category, token, label string, glyph *ui.SVG, size float32, color s.Color, tint theme.Tint) {
	slot := size
	if slot < 16 && size >= 14 {
		slot = 16
	}
	ui.Box().Style(s.Width(slot), s.Height(slot), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).AccessHidden(true).Children(func() {
		if glyph == nil && kind == composercore.TriggerMention {
			name := strings.TrimPrefix(strings.TrimSpace(token), "@")
			if isFolderMention(kind, CompletionItem{Category: category, ShortToken: token, Label: label}) {
				icons.DrawFolder(false, size, tint)
				return
			}
			if name == "" {
				name = label
			}
			icons.DrawFileType(name, size, tint)
			return
		}
		if glyph == nil {
			glyph = defaultCompletionIcon(kind, category)
		}
		ui.Icon(glyph).Style(s.Width(size), s.Height(size), s.TextColor(color), s.NoShrink(true)).AccessHidden(true)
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
