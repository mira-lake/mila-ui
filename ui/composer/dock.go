package composer

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const compactDockChipHeight float32 = 24

type dockOverflowState struct {
	dockW   float32
	trackW  float32
	scrollW float32
	scopeW  float32
	toggleW float32
}

func renderCompactToolbarDock(c *ui.Context, state *State, files *dropzone.State, viewer *imageviewer.State, o Options, tok theme.Tokens, palette composerPalette, armedRefIdx int, preparing, reduced bool) {
	if !state.dockDefaultApplied {
		state.dockDefaultApplied = true
		state.lastDefaultCollapsed = o.Dock.DefaultCollapsed
		if o.Dock.DefaultCollapsed {
			state.DockCollapsed = true
		}
	} else if state.lastDefaultCollapsed != o.Dock.DefaultCollapsed {
		state.lastDefaultCollapsed = o.Dock.DefaultCollapsed
		state.DockCollapsed = o.Dock.DefaultCollapsed
	}

	showRefs := o.Dock.ShowReferences
	visibleRefCount := 0
	if showRefs {
		for _, ref := range state.refs {
			if ref.Trigger != composercore.TriggerAttachment {
				visibleRefCount++
			}
		}
	}
	prepCount := 0
	if preparing {
		prepCount = 1
	}
	visibleCount := files.Len() + len(state.pastedSnippets) + len(state.draftAttachments) + visibleRefCount + prepCount
	if visibleCount == 0 {
		state.dockScopeOpen = false
		return
	}

	collapsed := state.DockCollapsed && !o.Dock.DisableCollapse
	if collapsed {
		state.dockScopeOpen = false
		state.expandedSnippetID = ""
		c.Key(&state.DockCollapsed)
		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(5).Children(func() {
			renderDockCollapseToggle(c, state, o, tok, palette, visibleCount, true)
		})
		return
	}

	var images, documents []dropzone.ItemSummary
	var previews map[string]dropzone.ItemSummary
	files.ForEach(func(item dropzone.ItemSummary) bool {
		if item.Category == dropzone.CategoryImage || item.Thumbnail != nil {
			images = append(images, item)
			if item.Thumbnail != nil && len(state.draftAttachments) > 0 {
				if previews == nil {
					previews = make(map[string]dropzone.ItemSummary)
				}
				previews[item.ID] = item
			}
		} else {
			documents = append(documents, item)
		}
		return true
	})
	chipOrder := make([]string, 0, len(images)+len(documents)+len(state.pastedSnippets))
	for _, item := range images {
		chipOrder = append(chipOrder, "file-"+item.ID)
	}
	for _, item := range documents {
		chipOrder = append(chipOrder, "file-"+item.ID)
	}
	for _, sn := range state.pastedSnippets {
		chipOrder = append(chipOrder, "paste-"+sn.ID)
	}

	c.Key(&state.DockCollapsed)
	dock := ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(5)
	ov := ui.Local(dock, "dock-overflow", func() dockOverflowState { return dockOverflowState{} })
	svc := c.Services()
	hasToggle := !o.Dock.DisableCollapse
	if !hasToggle {
		ov.toggleW = 0
	}
	toggleReserve := float32(0)
	if hasToggle && ov.toggleW > 0 {
		toggleReserve = ov.toggleW + 5
	}
	hasScope := len(state.draftAttachments) > 0 && !o.Disabled && !o.ReadOnly
	if !hasScope {
		ov.scopeW = 0
	}
	scopeReserve := float32(0)
	if hasScope && ov.scopeW > 0 {
		scopeReserve = ov.scopeW + 5
	}
	availNoCue := ov.dockW - toggleReserve - scopeReserve
	dock.DrawOver(func(_ *ui.Painter, r ui.Rect) {
		if math.Abs(float64(r.W-ov.dockW)) > 0.5 {
			ov.dockW = r.W
			svc.Invalidate()
		}
	})

	dock.Children(func() {
		if hasToggle {
			toggleBtn := renderDockCollapseToggle(c, state, o, tok, palette, visibleCount, false)
			toggleBtn.DrawOver(func(_ *ui.Painter, r ui.Rect) {
				if math.Abs(float64(r.W-ov.toggleW)) > 0.5 {
					ov.toggleW = r.W
					svc.Invalidate()
				}
			})
		}

		c.Key("compact-dock-scroll")
		scroll := ui.ScrollHorizontal(c).Grow(1).MinWidth(0).Height(compactDockChipHeight + 2).
			Scrollbars(false).TrackScroll(&state.dockScroll)
		maskDockEdges(c, scroll, state.dockScroll, tok)
		scroll.DrawOver(func(_ *ui.Painter, r ui.Rect) {
			if math.Abs(float64(r.W-ov.scrollW)) > 0.5 {
				ov.scrollW = r.W
				svc.Invalidate()
			}
		})
		allowCue := ov.dockW >= 44 && (!hasScope || availNoCue >= 36)
		overflowsTrack := allowCue && ov.trackW > availNoCue+20
		sr := ui.Rect{}
		if overflowsTrack {
			sr = scroll.Bounds()
		}
		chipCount := 0
		hiddenCount := 0
		trackChip := func(ch ui.Element) {
			chipCount++
			if !overflowsTrack || sr.W <= 0 {
				return
			}
			cr := ch.Bounds()
			if cr.W <= 0 {
				return
			}
			center := cr.X + cr.W/2
			if center < sr.X || center > sr.X+sr.W {
				hiddenCount++
			}
		}

		scroll.Children(func() {
			track := ui.Row(c).Height(compactDockChipHeight+2).AlignItems(ui.Center).Gap(4).Padding(0, 2, 0, 0)
			track.DrawOver(func(_ *ui.Painter, r ui.Rect) {
				if math.Abs(float64(r.W-ov.trackW)) > 0.5 {
					ov.trackW = r.W
					svc.Invalidate()
				}
			})
			track.Children(func() {
				armedAttachmentID := ""
				if armedRefIdx >= 0 && armedRefIdx < len(state.refs) &&
					state.refs[armedRefIdx].Trigger == composercore.TriggerAttachment {
					armedAttachmentID = state.refs[armedRefIdx].ID
				}
				for i, item := range images {
					trackChip(renderDockFile(c, state, files, viewer, item, true, chipOrder, i, armedAttachmentID == item.ID, o, tok, palette))
				}
				for _, att := range state.draftAttachments {
					if att.Kind == "image" {
						trackChip(renderDockDraftAttachment(c, state, files, viewer, att, previews[att.ID], o, tok, palette))
					}
				}
				for i, item := range documents {
					trackChip(renderDockFile(c, state, files, viewer, item, false, chipOrder, len(images)+i, armedAttachmentID == item.ID, o, tok, palette))
				}
				for _, att := range state.draftAttachments {
					if att.Kind != "image" && att.Kind != "ref" {
						trackChip(renderDockDraftAttachment(c, state, files, viewer, att, dropzone.ItemSummary{}, o, tok, palette))
					}
				}
				if preparing {
					trackChip(renderPreparingAttachmentChip(c, tok, palette))
				}
				for i, sn := range state.pastedSnippets {
					trackChip(renderPastedSnippetChip(c, state, sn, chipOrder, len(images)+len(documents)+i, armedAttachmentID == sn.ID, o, tok, palette, reduced))
				}
				if showRefs {
					for i, ref := range state.refs {
						if ref.Trigger == composercore.TriggerAttachment {
							continue
						}
						trackChip(renderDockReference(c, state, ref, i, armedRefIdx == i, o, tok, palette))
					}
				}
				for _, att := range state.draftAttachments {
					if att.Kind == "ref" {
						trackChip(renderDockDraftAttachment(c, state, files, viewer, att, dropzone.ItemSummary{}, o, tok, palette))
					}
				}
			})
		})

		if overflowsTrack && chipCount > 1 {
			renderDockOverflowCue(c, state, o, tok, ov, hiddenCount)
		}

		if hasScope {
			scopeBtn := renderDockScope(c, state, o, tok, palette, dock.Bounds().W > 0 && scroll.Bounds().W < 36)
			scopeBtn.DrawOver(func(_ *ui.Painter, r ui.Rect) {
				if math.Abs(float64(r.W-ov.scopeW)) > 0.5 {
					ov.scopeW = r.W
					svc.Invalidate()
				}
			})
		} else {
			state.dockScopeOpen = false
		}
	})
}

func renderDockCollapseToggle(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	palette composerPalette,
	visibleCount int,
	collapsed bool,
) ui.Element {
	c.Key("dock-collapse-toggle")
	if collapsed {
		tip := i18n.Text(c, "composerDockExpand", map[string]any{"count": visibleCount})
		btn := ui.ButtonBase(c).Height(compactDockChipHeight).Padding(0, 7).
			Radius(tok.Radius.Control).Shrink(0).
			AlignItems(ui.Center).Justify(ui.Center).Gap(4).
			Label(tip).Tooltip(tip).Expanded(false).Disabled(o.Disabled).KeepFocus().
			Background(palette.chipBg).Border(1, palette.chipBorder)
		ink := tok.Text.Secondary
		if !o.Disabled {
			btn.Cursor(ui.CursorPointer)
			if btn.Hovered() || btn.Focused() || btn.Pressed() {
				btn.Background(neutralFace(tok, tok.Surface.Hover)).Border(1, palette.chipHoverBorder)
				ink = tok.Text.Primary
			}
		}
		oledControl(tok, btn, true, false)
		btn.Children(func() {
			ui.Icon(c, icons.Paperclip()).Size(12, 12).TextColor(ink).Shrink(0).AccessHidden(true)
			ui.Text(c, fmt.Sprintf("%d", visibleCount)).
				FontSize(tok.Typography.Caption).FontWeight(500).FontFeatures("tnum").LineHeight(1).
				TextColor(ink).SingleLine().AccessHidden(true)
		})
		if !o.Disabled {
			btn.OnClick(func() {
				state.DockCollapsed = false
				if o.Dock.OnCollapsedChange != nil {
					o.Dock.OnCollapsedChange(false)
				}
			})
		}
		return btn
	}

	tip := i18n.Text(c, "composerDockCollapse", nil)
	btn := ui.ButtonBase(c).Size(22, compactDockChipHeight).
		Radius(tok.Radius.Control).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).
		Label(tip).Tooltip(tip).Expanded(true).Disabled(o.Disabled).KeepFocus().
		Background(ui.Transparent).Border(1, ui.Transparent)
	ink := tok.Text.Muted
	if !o.Disabled {
		btn.Cursor(ui.CursorPointer)
		if btn.Hovered() || btn.Focused() || btn.Pressed() {
			btn.Background(neutralFace(tok, tok.Surface.Hover)).Border(1, tok.Border.Control)
			ink = tok.Text.Primary
		}
	}
	oledControl(tok, btn, false, false)
	btn.Children(func() {
		ui.Icon(c, backwardChevron(c.Direction())).Size(12, 12).TextColor(ink).AccessHidden(true)
	})
	if !o.Disabled {
		btn.OnClick(func() {
			state.DockCollapsed = true
			state.dockScopeOpen = false
			state.expandedSnippetID = ""
			if o.Dock.OnCollapsedChange != nil {
				o.Dock.OnCollapsedChange(true)
			}
		})
	}
	return btn
}

func renderDockOverflowCue(c *ui.Context, state *State, o Options, tok theme.Tokens, ov *dockOverflowState, hidden int) {
	tip := i18n.Text(c, "composerDockScrollMore", nil)
	if hidden > 0 {
		tip = i18n.Text(c, "composerDockOverflow", map[string]any{"count": hidden})
	}
	c.Key("dock-overflow-cue")
	btn := ui.ButtonBase(c).Height(compactDockChipHeight).MinWidth(26).Padding(0, 6).
		Radius(tok.Radius.Control).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).
		Label(tip).Tooltip(tip).Disabled(o.Disabled).KeepFocus().
		Border(1, tok.Border.Control).Background(tok.Action.Secondary)
	ink := tok.Text.Muted
	if !o.Disabled {
		btn.Cursor(ui.CursorPointer)
		if btn.Hovered() || btn.Focused() || btn.Pressed() {
			btn.Background(neutralFace(tok, tok.Surface.Hover)).Border(1, tok.Border.Strong)
			ink = tok.Text.Primary
		}
	}
	oledControl(tok, btn, true, false)
	btn.Children(func() {
		if hidden > 0 {
			ui.Text(c, fmt.Sprintf("+%d", hidden)).
				FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").LineHeight(1).
				TextColor(ink).SingleLine()
		} else {
			ui.Icon(c, forwardChevron(c.Direction())).Size(11, 11).TextColor(ink).AccessHidden(true)
		}
	})
	if !o.Disabled {
		btn.OnClick(func() {
			if state.dockScroll.MaxX <= 0 {
				return
			}
			step := max(float32(80), ov.scrollW*0.75)
			if state.dockScroll.X >= state.dockScroll.MaxX-4 {
				state.dockScroll.X = 0
			} else {
				state.dockScroll.X = min(state.dockScroll.MaxX, state.dockScroll.X+step)
			}
		})
	}
}

func maskDockEdges(c *ui.Context, scroll ui.Element, pos ui.ScrollState, tok theme.Tokens) {
	width := scroll.Bounds().W
	if width < 36 || pos.MaxX <= 2 {
		return
	}
	fade := 12 / width
	angle := float32(90)
	if c.Direction() == ui.RightToLeft {
		angle = 270
	}
	scroll.MaskLinearGradient(scrollEdgeGradient(tok.Text.Primary, pos.X > 2, pos.X < pos.MaxX-2, fade, 1-fade, angle))
}

type dockChip struct {
	text, tooltip, label string
	status               string
	failed               bool
	glyph                func()
	bodyAction           func(*ui.Handle)
	cursor               ui.Cursor
	popup                ui.Popup
	expanded             bool
	excluded             bool
	bg, border, fg       ui.Color
	retryLabel           string
	retry                func()
	removeLabel          string
	remove               func()
}

func renderDockChip(c *ui.Context, state *State, key string, tok theme.Tokens, palette composerPalette, spec dockChip) ui.Element {
	bg, border, fg := palette.chipBg, palette.chipBorder, tok.Text.Primary
	if spec.bg.A > 0 {
		bg = spec.bg
	}
	if spec.border.A > 0 {
		border = spec.border
	}
	if spec.fg.A > 0 {
		fg = spec.fg
	}
	black := tok.Mode == theme.AppearanceBlack
	if black {
		bg, border = tok.Surface.Canvas, palette.chipBorder
		if spec.expanded {
			border = palette.chipActiveBorder
		}
	}
	c.Key(key)
	chip := ui.Row(c).Height(compactDockChipHeight).MaxWidth(144).Padding(1, 4).
		Gap(3).Radius(tok.Radius.Control).Background(bg).Border(1, border).AlignItems(ui.Center).Shrink(0)
	tok.Shadow.Subtle.Apply(chip)
	if !black && spec.border.A == 0 && (chip.Hovered() || chip.FocusWithin()) {
		chip.BorderColor(palette.chipHoverBorder)
	}
	if spec.excluded {
		chip.Opacity(.44)
	}
	chip.Children(func() {
		content := func() {
			spec.glyph()
			ui.Text(c, spec.text).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(fg).
				SingleLine().Ellipsis("…").MinWidth(0).Shrink(1).AccessHidden(spec.bodyAction != nil)
			if spec.failed {
				ui.Icon(c, icons.CircleAlert()).Size(12, 12).TextColor(tok.Status.Danger.Text).Shrink(0).AccessHidden(true)
			}
			if spec.status != "" {
				ui.Text(c, spec.status).FontSize(tok.Typography.Micro).FontFeatures("tnum").
					TextColor(tok.Text.Muted).SingleLine().Shrink(0)
			}
		}
		c.Key("body")
		if spec.bodyAction != nil {
			handle := handlepool.Local(c, chip, "trigger")
			body := ui.ButtonBase(c).MinWidth(0).Height(20).Shrink(1).Padding(0, 2).Radius(tok.Radius.Small).
				Gap(4).AlignItems(ui.Center).Label(spec.label).Tooltip(spec.tooltip).
				Cursor(spec.cursor).Bind(handle)
			if spec.popup != 0 {
				body.HasPopup(spec.popup).Expanded(spec.expanded)
			}
			if black {
				// Inspecting the attachment highlights its perimeter. Remove and retry
				// remain separate targets with their own indicators.
				body.Background(ui.Transparent).FocusRing(false)
				if body.Focused() {
					chip.BorderColor(tok.Focus.Ring)
					if body.FocusVisible() && compactFocusWidth(tok) > 1 {
						insideStroke(chip, compactFocusWidth(tok)-1, tok.Focus.Ring)
					}
				} else if body.Hovered() {
					chip.BorderColor(tok.Text.Muted)
				}
			} else if body.Hovered() {
				body.Background(palette.chipHoverBg)
			}
			if !black && body.Focused() {
				body.Border(1, tok.Focus.Ring)
			}
			body.Children(content)
			body.OnClick(func() { spec.bodyAction(handle) })
		} else {
			ui.Row(c).MinWidth(0).Shrink(1).Padding(0, 2).Gap(4).
				AlignItems(ui.Center).Tooltip(spec.tooltip).Children(content)
		}

		if spec.retry != nil {
			c.Key("retry")
			renderDockIconButton(c, tok, spec.retryLabel, icons.RotateCw(), tok.Status.Danger.Text).OnClick(spec.retry)
		}
		if spec.remove != nil {
			handle := handlepool.Local(c, chip, "remove-focus")
			c.Key("remove")
			renderDockIconButton(c, tok, spec.removeLabel, icons.X(), tok.Text.Muted).
				Bind(handle).OnClick(spec.remove)
			if state.pendingFocusID == key {
				state.pendingFocusID = ""
				handle.Focus(c)
			}
		}
	})
	return chip
}

func renderDockIconButton(c *ui.Context, tok theme.Tokens, label string, icon *ui.SVG, color ui.Color) ui.Element {
	b := ui.ButtonBase(c).Size(16, 18).Radius(tok.Radius.Small).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).Label(label).Tooltip(label)
	hot := b.Hovered() || b.Focused() || b.Pressed()
	if b.Hovered() {
		b.Background(tok.Surface.Hover)
	}
	if b.Focused() {
		b.Border(1, tok.Focus.Ring)
	}
	oledControl(tok, b, false, false)
	ink := color
	if color == tok.Text.Muted {
		if hot {
			ink = tok.Text.Primary
		} else if tok.Mode != theme.AppearanceBlack {
			ink = tok.Text.Muted
		}
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(11, 11).TextColor(ink).AccessHidden(true)
	})
	return b
}

func renderDockDraftAttachment(c *ui.Context, state *State, files *dropzone.State, viewer *imageviewer.State, att QueuedAttachment, preview dropzone.ItemSummary, o Options, tok theme.Tokens, palette composerPalette) ui.Element {
	spec := dockChip{
		text:     att.Name,
		label:    att.Name,
		tooltip:  att.Name,
		excluded: !state.IsDraftAttachmentIncluded(att.ID),
		cursor:   ui.CursorPointer,
	}
	if att.Subtitle != "" {
		spec.tooltip += " · " + att.Subtitle
	}
	switch att.Kind {
	case "image":
		imageInk := tok.Action.InlineText
		spec.glyph = func() { renderDockImageGlyph(c, preview.Thumbnail, imageInk) }
	case "ref":
		kind := composercore.TriggerMention
		switch {
		case strings.HasPrefix(att.Name, "#"):
			kind = composercore.TriggerEntity
		case strings.HasPrefix(att.Name, "$"):
			kind = composercore.TriggerSkill
		case strings.HasPrefix(att.Name, "/"):
			kind = composercore.TriggerCommand
		}
		tone := referenceTone(kind, "", palette)
		spec.fg, spec.bg, spec.border = tone.Text, tone.Surface, tone.Border
		spec.glyph = func() { renderCompletionIcon(c, kind, "", att.Name, att.Name, nil, 13, spec.fg, o.iconTint()) }
	case "paste":
		spec.glyph = func() {
			ui.Icon(c, icons.ClipboardList()).Size(13, 13).TextColor(palette.pasteAccent).Shrink(0).AccessHidden(true)
		}
	default:
		iconInk := tok.Text.Muted
		spec.glyph = func() {
			ui.Icon(c, dropzone.FileIcon(att.Name, "")).Size(13, 13).TextColor(iconInk).Shrink(0).AccessHidden(true)
		}
	}
	if !o.Disabled && !o.ReadOnly {
		spec.bodyAction = func(*ui.Handle) { state.ToggleDraftAttachmentIncluded(att.ID) }
		spec.removeLabel = i18n.Text(c, "composerAttachmentRemove", map[string]any{"name": att.Name})
		spec.remove = func() {
			state.RemoveDraftAttachment(att.ID)
			if att.Kind == "ref" {
				if idx := linkedDraftReferenceIndex(state.refs, att); idx >= 0 {
					removeTrackedReferenceAt(state, idx)
					if !o.Completion.DisableShortRefs && shouldShrinkShortRefs(state.refs) {
						applyShortRefMode(state, true, state.pendingSelStart, state.pendingSelEnd)
					}
					state.editorHandle.Focus(c)
				}
			}
		}
	}
	if !o.Disabled && viewer != nil && preview.Thumbnail != nil {
		spec.label = i18n.Text(c, "composerAttachmentInspectImage", map[string]any{"name": att.Name})
		spec.cursor = ui.CursorZoomIn
		spec.bodyAction = func(handle *ui.Handle) { openAttachmentImage(state, files, viewer, preview, handle, att.ID) }
	}
	return renderDockChip(c, state, "draft-"+att.ID, tok, palette, spec)
}

// A lightweight attachment has no text range. Only an unambiguous
// ID-and-token match identifies the editor occurrence it represents.
func linkedDraftReferenceIndex(refs []composercore.TrackedRef, att QueuedAttachment) int {
	match := -1
	for i, ref := range refs {
		if ref.ID == att.ID && ref.Token == att.Name {
			if match >= 0 {
				return -1
			}
			match = i
		}
	}
	return match
}

func renderDockReference(c *ui.Context, state *State, ref composercore.TrackedRef, idx int, armed bool, o Options, tok theme.Tokens, palette composerPalette) ui.Element {
	tone := referenceTone(ref.Trigger, ref.Category, palette)
	if armed {
		tone = tok.Status.Danger
	}
	accent := tone.Text
	label := ref.Token
	if ref.Trigger == composercore.TriggerMention {
		label = strings.TrimPrefix(label, "@")
	}
	if label == "" {
		label = ref.Label
	}
	spec := dockChip{
		text:    label,
		tooltip: formatReferenceTooltip(ref),
		bg:      tone.Surface,
		border:  tone.Border,
		fg:      accent,
		glyph: func() {
			token := ref.Token
			if ref.Variant != "" {
				token = strings.TrimSuffix(token, "("+ref.Variant+")")
			}
			renderCompletionIcon(c, ref.Trigger, ref.Category, token, ref.Label, nil, 13, accent, o.iconTint())
		},
	}
	if !o.Disabled && !o.ReadOnly {
		removeLabel := strings.TrimPrefix(label, string(composercore.TriggerRune(ref.Trigger)))
		spec.removeLabel = i18n.Text(c, "composerCompletionRemoveRef", map[string]any{"label": removeLabel})
		spec.remove = func() {
			removeTrackedReferenceAt(state, idx)
			shrinkShortRefsIfNeeded(state, o, state.pendingSelStart, state.pendingSelEnd)
			state.editorHandle.Focus(c)
		}
	}
	// Multiple occurrences of the same token need distinct element identities.
	return renderDockChip(c, state, fmt.Sprintf("ref-%d-%s", idx, ref.ID), tok, palette, spec)
}

// Prefer opening above the dock when there is room for the panel, as there is
// in a bottom-anchored composer. A composer near the top can use the room below.
func dockPopoverPlacement(c *ui.Context, anchor ui.Element, height float32) surface.PopoverPlacement {
	r := anchor.Bounds()
	_, windowHeight := c.Size()
	above, below := r.Y, windowHeight-r.Y-r.H
	if above < height && below > above {
		return surface.PopoverBelowStart
	}
	return surface.PopoverAboveStart
}

func renderDockScope(c *ui.Context, state *State, o Options, tok theme.Tokens, palette composerPalette, scrollCollapsed bool) ui.Element {
	draftAtts := state.draftAttachments
	includedCount := 0
	for _, att := range draftAtts {
		if !state.draftExcludedIDs[att.ID] {
			includedCount++
		}
	}
	c.Key("dock-scope-btn")
	tip := i18n.Text(c, "composerDockScopeTooltip", nil)
	btn := ui.ButtonBase(c).Height(compactDockChipHeight).Padding(0, 6).Radius(tok.Radius.Control).Shrink(0).
		AlignItems(ui.Center).Gap(3).
		Label(tip).Tooltip(tip).HasPopup(ui.PopupDialog).Expanded(state.dockScopeOpen).
		Border(1, tok.Border.Control).Background(tok.Action.Secondary).KeepFocus()
	active := btn.Hovered() || state.dockScopeOpen
	if active {
		btn.Background(tok.Selection.SurfaceHover).Border(1, tok.Selection.Border)
	}
	oledControl(tok, btn, true, state.dockScopeOpen)
	countInk := dockScopeInk(tok, palette.surface, tok.Action.InlineText, active)
	muted := dockScopeInk(tok, palette.surface, tok.Text.Muted, active)
	btn.Children(func() {
		if includedCount < len(draftAtts) {
			ui.Text(c, fmt.Sprintf("%d/%d", includedCount, len(draftAtts))).
				FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").TextColor(countInk).SingleLine()
		} else if scrollCollapsed {
			ui.Icon(c, icons.Paperclip()).Size(10.5, 10.5).TextColor(tok.Text.Muted).AccessHidden(true)
			ui.Text(c, fmt.Sprintf("%d", len(draftAtts))).
				FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").TextColor(muted).SingleLine()
		}
		ui.Icon(c, icons.Ellipsis()).Size(12, 12).TextColor(tok.Text.Muted).AccessHidden(true)
	})
	btn.OnClick(func() {
		state.dockScopeOpen = !state.dockScopeOpen
	})

	if available := overlay.WatchAnchor(c, btn, &state.dockScopeOpen, nil); available != nil {
		c.Key(&state.dockScopeOpen)
		surface.PopoverWith(c, btn, &state.dockScopeOpen, surface.PopoverOptions{
			Placement: dockPopoverPlacement(c, btn, 240),
			Width:     286,
			MaxHeight: 240,
			Padding:   10,
			Gap:       6,
		}, func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, i18n.Text(c, "composerDockScopeTitle", nil)).
					FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Muted).SingleLine()
				ui.Text(c, fmt.Sprintf("%d/%d", includedCount, len(draftAtts))).
					FontSize(tok.Typography.Caption).FontWeight(600).FontFeatures("tnum").TextColor(tok.Action.InlineText).SingleLine()
			})

			for _, att := range draftAtts {
				attID := att.ID
				inc := state.IsDraftAttachmentIncluded(attID)
				c.Key("dock-scope-row-" + attID)
				row := ui.CheckboxBase(c, &inc).FillWidth().MinWidth(0).Padding(5, 7).Radius(tok.Radius.Control).Gap(7).
					AlignItems(ui.Center).Border(1, ui.Transparent).Label(att.Name)
				if inc {
					row.Background(tok.Selection.SurfaceHover).Border(1, tok.Selection.Border)
				} else if row.Hovered() {
					row.Background(tok.Surface.Hover)
				}
				if row.Focused() {
					row.Border(1, tok.Focus.Ring)
				}
				oledControl(tok, row, false, false)
				row.Children(func() {
					boxBg, boxBorder, checkInk := scopeCheckColors(tok, inc)
					ui.Row(c).Size(14, 14).Radius(tok.Radius.Small).Background(boxBg).Border(1, boxBorder).
						AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
						if inc {
							ui.Icon(c, icons.Check()).Size(10, 10).TextColor(checkInk).AccessHidden(true)
						}
					})
					ui.Text(c, att.Name).FontSize(tok.Typography.Caption).TextColor(tok.Text.Primary).
						Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
					if att.Subtitle != "" {
						ui.Text(c, att.Subtitle).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).Shrink(0)
					}
				})
				row.OnClick(func() {
					if available() {
						state.ToggleDraftAttachmentIncluded(attID)
					}
				})
			}

			ui.Box(c).FillWidth().Height(1).Background(tok.Border.Subtle).Margin(2, 0).AccessHidden(true)
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).Children(func() {
				c.Key("dock-toggle-all")
				tog := ui.ButtonBase(c).Height(26).Padding(0, 9).Radius(tok.Radius.Control).
					Border(1, tok.Border.Base).AlignItems(ui.Center).KeepFocus()
				if tog.Hovered() {
					tog.Background(tok.Surface.Hover)
				}
				oledControl(tok, tog, true, false)
				tog.Children(func() {
					ui.Text(c, i18n.Text(c, "composerDockToggleAll", nil)).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Primary).SingleLine()
				})
				tog.OnClick(func() {
					if !available() {
						return
					}
					allIncluded := includedCount == len(draftAtts)
					if state.draftExcludedIDs == nil {
						state.draftExcludedIDs = make(map[string]bool)
					}
					for _, a := range draftAtts {
						if allIncluded {
							state.draftExcludedIDs[a.ID] = true
						} else {
							delete(state.draftExcludedIDs, a.ID)
						}
					}
				})

				c.Key("dock-done")
				done := ui.ButtonBase(c).Height(26).Padding(0, 10).Radius(tok.Radius.Control).
					Background(tok.Action.Primary).AlignItems(ui.Center).KeepFocus()
				oledControl(tok, done, true, false)
				done.Children(func() {
					ui.Text(c, i18n.Text(c, "composerDockDone", nil)).
						FontSize(tok.Typography.Caption).FontWeight(600).TextColor(actionText(tok)).SingleLine()
				})
				done.OnClick(func() {
					if available() {
						state.dockScopeOpen = false
					}
				})
			})
		})
	}
	return btn
}

func dockScopeInk(tok theme.Tokens, host, preferred ui.Color, active bool) ui.Color {
	if !active {
		return preferred
	}
	bg := theme.Composite(neutralFace(tok, tok.Selection.SurfaceHover), theme.Composite(host, tok.Surface.Canvas))
	// Leave room for rounding when the translucent face is rasterized.
	return paintutil.FitInk(preferred, bg, theme.ContrastNormalText+0.20, tok.Selection.Text)
}
