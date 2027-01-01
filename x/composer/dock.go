package composer

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const compactDockChipHeight float32 = 24

func (b *composerBinding) renderCompactToolbarDock(files *dropzone.State, rows []dropzone.ItemSummary, viewer *imageviewer.State, o resolvedOptions, tokens ui.Reader[*theme.Tokens], dir ui.Reader[ui.Direction], tok theme.Tokens, palette composerPalette, armedRefIdx int, preparing bool) {
	state := b.state
	if !state.tray.dockDefaultApplied {
		state.tray.dockDefaultApplied = true
		if o.Dock.DefaultCollapsed {
			state.DockCollapsed = true
		}
	}

	showRefs := o.dockShowReferences
	visibleRefCount := 0
	if showRefs {
		for _, ref := range state.ed.refs {
			if ref.Trigger != composercore.TriggerAttachment {
				visibleRefCount++
			}
		}
	}
	prepCount := 0
	if preparing {
		prepCount = 1
	}
	visibleCount := len(rows) + len(state.att.pastedSnippets) + len(state.att.draftAttachments) + visibleRefCount + prepCount
	if visibleCount == 0 {
		state.tray.dockScopeOpen = false
		return
	}

	collapsed := state.DockCollapsed && !o.Dock.DisableCollapse
	if collapsed {
		state.tray.dockScopeOpen = false
		state.att.expandedSnippetID = ""
		ui.Row().Key(state.key("dock")).Style(s.NoShrink(true), s.Align(s.Center), s.Gap(5)).Children(func() {
			renderDockCollapseToggle(state, o, dir, tok, palette, visibleCount, true)
		})
		return
	}

	var images, documents []dropzone.ItemSummary
	var previews map[string]dropzone.ItemSummary
	for _, item := range rows {
		if item.Category == dropzone.CategoryImage || item.Thumbnail != nil {
			images = append(images, item)
			if item.Thumbnail != nil && len(state.att.draftAttachments) > 0 {
				if previews == nil {
					previews = make(map[string]dropzone.ItemSummary)
				}
				previews[item.ID] = item
			}
		} else {
			documents = append(documents, item)
		}
	}
	// Progress updates only change the label. Remounting the button would
	// cancel an in-flight press on the same upload.
	var progress ui.Reader[map[string]float32]
	if len(rows) > 0 {
		progress = readers.MemoFunc(func() map[string]float32 {
			values := make(map[string]float32)
			files.ForEach(func(item dropzone.ItemSummary) bool { values[item.ID] = item.Progress; return true })
			return values
		}, nil)
	}
	chipOrder := make([]string, 0, len(images)+len(documents)+len(state.att.pastedSnippets))
	for _, item := range images {
		chipOrder = append(chipOrder, "file-"+keyPart(item.ID))
	}
	for _, item := range documents {
		chipOrder = append(chipOrder, "file-"+keyPart(item.ID))
	}
	for _, sn := range state.att.pastedSnippets {
		chipOrder = append(chipOrder, "paste-"+keyPart(sn.ID))
	}

	dock := ui.Row().Key(state.key("dock")).Style(s.Width(toolbarControlHeight), s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(5))

	var scroll, track, toggle, scope ui.Element
	var chips []ui.Element
	trackChip := func(ch ui.Element) { chips = append(chips, ch) }
	hasScope := len(state.att.draftAttachments) > 0 && !o.disabled && !o.readOnly
	dock.Children(func() {
		if !o.Dock.DisableCollapse {
			toggle = renderDockCollapseToggle(state, o, dir, tok, palette, visibleCount, false)
		}
		scroll = ui.ScrollView().
			Key("compact-dock-scroll").
			Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1), s.MinWidth(0), s.Height(compactDockChipHeight+2)).Scrollbars(false).TrackScroll(state.tray.dockScroll)

		scroll.Children(func() {
			track = ui.Row().Style(s.Height(compactDockChipHeight+2), s.Align(s.Center), s.Gap(4), s.Padding(0, 2, 0, 0))
			track.Children(func() {
				armedAttachmentID := ""
				if armedRefIdx >= 0 && armedRefIdx < len(state.ed.refs) &&
					state.ed.refs[armedRefIdx].Trigger == composercore.TriggerAttachment {
					armedAttachmentID = state.ed.refs[armedRefIdx].ID
				}
				for i, item := range images {
					trackChip(renderDockFile(state, files, viewer, progress, item, true, chipOrder, i, armedAttachmentID == item.ID, o, tok, palette))
				}
				for _, att := range state.att.draftAttachments {
					if att.Kind == "image" {
						trackChip(b.renderDockDraftAttachment(files, viewer, att, previews[att.ID], o, tok, palette))
					}
				}
				for i, item := range documents {
					trackChip(renderDockFile(state, files, viewer, progress, item, false, chipOrder, len(images)+i, armedAttachmentID == item.ID, o, tok, palette))
				}
				for _, att := range state.att.draftAttachments {
					if att.Kind != "image" && att.Kind != "ref" {
						trackChip(b.renderDockDraftAttachment(files, viewer, att, dropzone.ItemSummary{}, o, tok, palette))
					}
				}
				if preparing {
					trackChip(renderPreparingAttachmentChip(tok, o.reduced))
				}
				for i, sn := range state.att.pastedSnippets {
					trackChip(renderPastedSnippetChip(state, sn, chipOrder, len(images)+len(documents)+i, armedAttachmentID == sn.ID, o, tok, palette))
				}
				if showRefs {
					for i, ref := range state.ed.refs {
						if ref.Trigger == composercore.TriggerAttachment {
							continue
						}
						trackChip(b.renderDockReference(ref, i, armedRefIdx == i, o, tok, palette))
					}
				}
				for _, att := range state.att.draftAttachments {
					if att.Kind == "ref" {
						trackChip(b.renderDockDraftAttachment(files, viewer, att, dropzone.ItemSummary{}, o, tok, palette))
					}
				}
			})
		})

		pos := state.tray.dockScroll
		for _, chip := range chips {
			chip.Style(s.MaxWidth(func() float32 {
				width := scroll.Size().Get().Width
				if width <= 0 {
					return 144
				}
				return min(144, max(1, width-2))
			}))
		}
		track.Style(s.ClipInset(func() s.Inset {
			pos.X()
			scroll.Size().Get()
			track.Size().Get()
			view, bounds := scroll.Bounds(), track.Bounds()
			var clip s.Inset
			for _, chip := range chips {
				r := chip.Bounds()
				if r.W > view.W {
					continue
				}
				if r.X < view.X && r.X+r.W > view.X {
					clip.Left = r.X + r.W - bounds.X
				}
				if r.X < view.X+view.W && r.X+r.W > view.X+view.W {
					clip.Right = bounds.X + bounds.W - r.X
				}
			}
			return clip
		}))
		if len(chips) > 1 {
			bindDockScroll(scroll, pos, dir, chips)
			mount.KeyedInt(func() int {
				w := dock.Size().Get().Width
				room := w
				if toggle.Valid() {
					room -= toggle.Size().Get().Width + 5
				}
				if scope.Valid() {
					room -= scope.Size().Get().Width + 5
				}
				if w < 44 || hasScope && room < 36 || track.Size().Get().Width <= room {
					return -1
				}
				state.tray.dockScroll.X()
				scroll.Size().Get()
				sr := scroll.Bounds()
				hidden := 0
				for _, ch := range chips {
					cr := ch.Bounds()
					if cr.X < sr.X || cr.X+cr.W > sr.X+sr.W {
						hidden++
					}
				}

				return hidden
			}, func(hidden int) {
				if hidden >= 0 {
					renderDockOverflowCue(state, o, dir, *tokens.Peek(), scroll, chips, hidden)
				}
			})
		}
		if hasScope {
			// Measure against the normal icon so the count button and overflow
			// cue cannot change the threshold that caused them to appear.
			mount.KeyedBool(func() bool {
				width := dock.Size().Get().Width
				room := width - 24 - 5
				if toggle.Valid() {
					room -= toggle.Size().Get().Width + 5
				}
				return width > 0 && room < 36
			}, func(compact bool) { scope = renderDockScope(state, o, tokens, *tokens.Peek(), palette, compact) })
		} else {
			state.tray.dockScopeOpen = false
		}
	})
}

func renderDockCollapseToggle(
	state *State,
	o resolvedOptions,
	dir ui.Reader[ui.Direction],
	tok theme.Tokens,
	palette composerPalette,
	visibleCount int,
	collapsed bool,
) ui.Element {

	if collapsed {
		tip := composerText("composerDockExpand", map[string]any{"count": visibleCount})
		btn := button.Button(fmt.Sprintf("%d", visibleCount), button.Options{
			Style: button.Style{
				Size:    button.Compact,
				Variant: button.Neutral,
			},
			Icon: icons.Paperclip,
		}).Disabled(o.disabled).Label(tip).Tooltip(tip).Expanded(false).KeepFocus().Style(s.FontFeatures("tnum"))
		if o.disabled {
			return btn
		}
		btn.Style(s.Background(palette.chipBg)).Style(s.BorderWidth(1), s.BorderColor(palette.chipBorder))
		ink := tok.Text.Secondary
		btn.Style(s.Cursor(s.CursorPointer))
		btn.Style(s.Hover(s.Background(neutralFace(tok, tok.Surface.Hover)), s.BorderWidth(1), s.BorderColor(palette.chipHoverBorder), s.TextColor(tok.Text.Primary)))
		oledControl(tok, btn, true, false)
		btn.Style(s.TextColor(ink))
		onCollapsedChange := o.Dock.OnCollapsedChange
		mount.BindGuardedClick(btn, func() bool {
			return state.canInteract != nil && state.canInteract()
		}, func() {
			state.DockCollapsed = false
			state.Refresh()
			if onCollapsedChange != nil {
				onCollapsedChange(false)
			}
		})
		return btn
	}

	tip := composerText("composerDockCollapse", nil)
	btn := button.Button(tip, button.Options{
		Icon: func() *ui.SVG { return backwardChevron(dir.Get()) },
		Style: button.Style{
			Size:     button.Compact,
			Variant:  button.Quiet,
			IconOnly: true,
		},
		Progress: true,
	}).Disabled(o.disabled).Style(s.Width(22)).Expanded(true).KeepFocus()
	if o.disabled {
		return btn
	}
	ink := tok.Text.Muted
	btn.Style(s.Cursor(s.CursorPointer))
	btn.Style(s.Hover(s.Background(neutralFace(tok, tok.Surface.Hover)), s.BorderWidth(1), s.BorderColor(tok.Border.Control), s.TextColor(tok.Text.Primary)))
	oledControl(tok, btn, false, false)
	btn.Style(s.TextColor(ink))
	onCollapsedChange := o.Dock.OnCollapsedChange
	mount.BindGuardedClick(btn, func() bool {
		return state.canInteract != nil && state.canInteract()
	}, func() {
		state.DockCollapsed = true
		state.Refresh()
		state.tray.dockScopeOpen = false
		state.att.expandedSnippetID = ""
		if onCollapsedChange != nil {
			onCollapsedChange(true)
		}
	})
	return btn
}

func dockChipStart(view, chip ui.Rect, rtl bool) float32 {
	if rtl {
		return view.X + view.W - chip.X - chip.W
	}
	return chip.X - view.X
}

// A narrow viewport can straddle two chips without showing either. In
// that case finish the step on the next complete item in the scroll direction.
func bindDockScroll(scroll ui.Element, pos *ui.ScrollState, dir ui.Reader[ui.Direction], chips []ui.Element) {
	scroll.OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.DX == 0 || ev.DY != 0 || ev.Mods != 0 {
			return false
		}
		rtl := dir.Peek() == ui.RightToLeft
		dx := ev.DX
		if rtl {
			dx = -dx
		}
		x, limit := ui.Untrack(pos.X), ui.Untrack(pos.MaxX)
		if dx > 0 && x >= limit || dx < 0 && x <= 0 {
			return false
		}
		if x+dx >= limit || x+dx <= 0 {
			// Clamp at layout time, after the overflow cue has taken its space.
			pos.ScrollTo(x+dx, 0)
			return true
		}
		view := scroll.Bounds()
		for _, chip := range chips {
			r := chip.Bounds()
			start := dockChipStart(view, r, rtl)
			end := start + r.W
			if start >= dx && end <= dx+view.W {
				return false
			}
			if dx > 0 && start > dx {
				pos.ScrollTo(x+start, 0)
				return true
			}
			if dx < 0 && start < dx && end > dx {
				pos.ScrollTo(x+end-view.W, 0)
				return true
			}
		}
		return false
	})
}

func renderDockOverflowCue(state *State, o resolvedOptions, dir ui.Reader[ui.Direction], tok theme.Tokens, scroll ui.Element, chips []ui.Element, hidden int) {
	tip := composerText("composerDockScrollMore", nil)
	if hidden > 0 {
		tip = composerText("composerDockOverflow", map[string]any{"count": hidden})
	}

	style := button.Style{Size: button.Compact, Variant: button.Neutral}
	var btn ui.Element
	if hidden > 0 {
		btn = button.Button(fmt.Sprintf("+%d", hidden), button.Options{Style: style}).Label(tip).Tooltip(tip)
	} else {
		style.IconOnly = true
		btn = button.Button(tip, button.Options{
			Icon:     func() *ui.SVG { return forwardChevron(dir.Get()) },
			Style:    style,
			Progress: true,
		})
	}
	btn.Disabled(o.disabled).Style(s.MinWidth(26)).KeepFocus()
	if o.disabled {
		return
	}
	ink := tok.Text.Muted
	btn.Style(s.Cursor(s.CursorPointer))
	btn.Style(s.Hover(s.Background(neutralFace(tok, tok.Surface.Hover)), s.BorderWidth(1), s.BorderColor(tok.Border.Strong), s.TextColor(tok.Text.Primary)))
	oledControl(tok, btn, true, false)
	btn.Style(s.TextColor(ink))
	mount.BindGuardedClick(btn, func() bool {
		return state.canInteract != nil && state.canInteract()
	}, func() {
		pos := state.tray.dockScroll
		if pos.X() >= pos.MaxX() {
			pos.ScrollTo(0, 0)
			return
		}
		// Align the first clipped chip with the leading edge. Only a chip
		// wider than the viewport needs to be read in multiple steps.
		view := scroll.Bounds()
		rtl := dir.Peek() == ui.RightToLeft
		for _, chip := range chips {
			r := chip.Bounds()
			start := dockChipStart(view, r, rtl)
			if start+r.W <= view.W {
				continue
			}
			step := start
			if step <= 0 || r.W > view.W {
				step = max(float32(1), view.W)
			}
			pos.ScrollTo(pos.X()+step, 0)
			return
		}
		pos.ScrollTo(0, 0)
	})
}

func bindDockEdges(scroll ui.Element, pos *ui.ScrollState, tokens ui.Reader[*theme.Tokens], dir ui.Reader[ui.Direction]) {
	ui.Effect(func() {
		width := scroll.Size().Get().Width
		maskDockEdges(scroll, pos, width, tokens.Get().Text.Primary, dir.Get())
	})
}

func maskDockEdges(scroll ui.Element, pos *ui.ScrollState, width float32, ink s.Color, direction ui.Direction) {
	if width < 36 || pos.MaxX() <= 2 {
		scroll.Mask()
		return
	}
	// A chip cut by the viewport fades out over most of a glyph run rather
	// than ending on a hard sliver of clipped text.
	fade := min(float32(0.3), 26/width)
	angle := float32(90)
	if direction == ui.RightToLeft {
		angle = 270
	}
	paintutil.ScrollEdgeMask(scroll, ink, pos.X(), pos.MaxX(), fade, 1-fade, angle)
}

type dockChip struct {
	text           string
	tooltip, label prop.Text
	status         prop.Text
	failed         bool
	glyph          func()
	bodyAction     func(*imageviewer.Trigger)
	cursor         s.CursorShape
	popup          ui.Popup
	expanded       ui.Reader[bool]
	excluded       bool
	bg, border, fg s.Color
	retryLabel     prop.Text
	retry          func()
	removeLabel    prop.Text
	remove         func(bool) bool
}

type dockPressTarget struct {
	files                   *dropzone.State
	draft, reset, epoch     uint64
	cardRevision, snippetID uint64
	cards, snippets         int
}

func (s *State) dockPressTarget() dockPressTarget {
	files := s.draftFiles()
	// New snippets always advance nextSnippetID. Counts catch removals
	// without a replacement, and switching drafts advances draftRevision.
	return dockPressTarget{
		files: files, epoch: files.Epoch(),
		draft: s.ed.draftRevision, reset: s.att.attachmentResetEpoch,
		cardRevision: s.tray.draftBox.cardRevision, snippetID: s.att.nextSnippetID,
		cards: len(s.att.draftAttachments), snippets: len(s.att.pastedSnippets),
	}
}

func (s *State) bindDockClick(el ui.Element, action func()) {
	blocked := mount.GuardTargetRelease(el, func() func() bool {
		target := s.dockPressTarget()
		return func() bool {
			return s.canInteract != nil && s.canInteract() && s.dockPressTarget() == target
		}
	})
	el.OnClick(func() {
		if !blocked() && s.canInteract != nil && s.canInteract() {
			action()
		}
	})
}

func renderDockChip(state *State, key string, tok theme.Tokens, palette composerPalette, spec dockChip) ui.Element {
	chip := ui.Row().
		Key(key).
		Style(s.Height(compactDockChipHeight), s.MaxWidth(144), s.Padding(1, 4), s.Gap(3),
			themerecipe.Chip(&tok), s.Align(s.Center), s.NoShrink(true))
	if spec.bg.A > 0 {
		chip.Style(s.Background(tok.RestingSurface(spec.bg)))
	}
	if spec.border.A > 0 {
		chip.Style(s.BorderColor(spec.border))
	}
	fg := tok.Text.Primary
	if spec.fg.A > 0 {
		fg = spec.fg
	}
	if spec.border.A == 0 {
		chip.Style(s.Hover(s.BorderColor(themerecipe.ChipHoverBorder(tok.Border))))
		if spec.expanded != nil {
			expandedBg := tok.RestingSurface(palette.chipHoverBg)
			chip.Style(s.When(spec.expanded.Get, s.Background(expandedBg), s.BorderColor(palette.chipActiveBorder)))
		}
	}
	if spec.excluded {
		chip.Style(ui.LiveOpacity(.44))
	}
	chip.Children(func() {
		content := func() {
			spec.glyph()
			ui.Text(spec.text).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(fg), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1)).AccessHidden(spec.bodyAction != nil)
			if spec.failed {
				ui.Icon(icons.CircleAlert()).Style(s.Width(12), s.Height(12), s.TextColor(tok.Status.Danger.Text), s.NoShrink(true)).AccessHidden(true)
			}
			if spec.status != nil {
				ui.Text(spec.status).Style(s.FontSize(tok.Typography.Micro), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.NoShrink(true))
			}
		}

		if spec.bodyAction != nil {
			handle := new(imageviewer.Trigger)
			// The interactive body shares its glyph, ellipsized label and badges with the passive row.
			body := button.StyleButton(ui.ButtonBase(), button.Style{
				Size: button.Mini, Variant: button.Quiet,
			}).Style(s.MinWidth(0)).Style(s.Shrink(1)).Style(s.Padding(0, 2)).Style(s.BorderWidth(0), s.BorderColor(s.Transparent)).
				Style(s.Gap(4)).Style(s.Align(s.Center)).Label(spec.label).Tooltip(spec.tooltip).
				Style(s.Cursor(spec.cursor))
			handle.Bind(body)
			if spec.popup != 0 {
				if spec.expanded != nil {
					body.HasPopup(spec.popup).Expanded(spec.expanded.Get)
				} else {
					body.HasPopup(spec.popup).Expanded(false)
				}
			}
			body.Style(s.Background(s.Transparent), s.Hover(s.Background(palette.chipHoverBg)))
			frameFocus, bodyFocus := themerecipe.DockChipFocus(&tok)
			chip.Style(frameFocus)
			body.FocusRing(themerecipe.ChipFocus(&tok).NativeRing).Style(bodyFocus)
			body.Children(content)
			state.bindDockClick(body, func() {
				spec.bodyAction(handle)
				state.Refresh()
			})
		} else {
			ui.Row().Style(s.MinWidth(0), s.Shrink(1), s.Padding(0, 2), s.Gap(4), s.Align(s.Center)).Tooltip(spec.tooltip).Children(content)
		}

		if spec.retry != nil {
			retryBtn := renderDockIconButton(tok, spec.retryLabel, icons.RotateCw(), tok.Status.Danger.Text)
			state.bindDockClick(retryBtn, spec.retry)
		}
		if spec.remove != nil {
			var handle ui.Element

			rmBtn := renderDockIconButton(tok, spec.removeLabel, icons.X(), tok.Text.Muted).Ref(&handle)
			state.bindDockClick(rmBtn, func() {
				if !state.acceptsInsertion() {
					return
				}
				state.removeDockItem(spec.remove, rmBtn)
			})
			if state.ed.pendingFocusID == key {
				state.ed.pendingFocusID = ""
				ui.Current().Post(func() {
					if handle.Valid() {
						handle.Focus()
					}
				})
			}
		}
	})
	return chip
}

func renderDockIconButton(tok theme.Tokens, label prop.Text, icon *ui.SVG, color s.Color) ui.Element {
	b := button.IconButton(label, icon, button.Style{
		Size:    button.Mini,
		Variant: button.Quiet,
	}).Style(s.Size(16, 18))
	b.Style(s.TextColor(color), s.Hover(s.Background(tok.Surface.Hover)), s.Focused(s.BorderWidth(1), s.BorderColor(tok.Focus.Ring)))
	if color == tok.Text.Muted {
		b.Style(s.Hover(s.TextColor(tok.Text.Primary)), s.Focused(s.TextColor(tok.Text.Primary)))
	}
	oledControl(tok, b, false, false)
	return b
}

func (b *composerBinding) renderDockDraftAttachment(files *dropzone.State, viewer *imageviewer.State, att QueuedAttachment, preview dropzone.ItemSummary, o resolvedOptions, tok theme.Tokens, palette composerPalette) ui.Element {
	state := b.state
	tip := att.Name
	if att.Subtitle != "" {
		tip += " · " + att.Subtitle
	}
	spec := dockChip{
		text:     att.Name,
		label:    readers.Fixed(att.Name),
		tooltip:  readers.Fixed(tip),
		excluded: state.att.draftExcludedIDs[att.ID],
		cursor:   s.CursorPointer,
	}
	switch att.Kind {
	case "image":
		imageInk := tok.Action.InlineText
		spec.glyph = func() { renderDockImageGlyph(tok, preview.Thumbnail, imageInk) }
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
		spec.glyph = func() { renderCompletionIcon(kind, "", att.Name, att.Name, nil, 13, spec.fg, o.iconTint()) }
	case "paste":
		spec.glyph = func() {
			ui.Icon(icons.ClipboardList()).Style(s.Width(13), s.Height(13), s.TextColor(palette.pasteAccent), s.NoShrink(true)).AccessHidden(true)
		}
	default:
		iconInk := tok.Text.Muted
		spec.glyph = func() {
			ui.Icon(dropzone.FileIcon(att.Name, "")).Style(s.Width(13), s.Height(13), s.TextColor(iconInk), s.NoShrink(true)).AccessHidden(true)
		}
	}
	if !o.disabled && !o.readOnly {
		spec.bodyAction = func(*imageviewer.Trigger) {
			if state.acceptsInsertion() {
				state.toggleDraftCard(att.ID)
				state.notifyAttachmentEdit(state.Text, o.Attachments.OnAttachmentsChange)
			}
		}
		spec.removeLabel = composerText("composerAttachmentRemove", map[string]any{"name": att.Name})
		spec.remove = func(bool) bool {
			prevText := state.Text
			card := cardUndo{att, state.draftCardIndex(att.ID), state.att.draftExcludedIDs[att.ID]}
			if !state.removeDraftAttachment(att.ID) {
				return false
			}
			if att.Kind == "ref" {
				if idx := linkedDraftReferenceIndex(state.ed.refs, att); idx >= 0 {
					b.removeTrackedReferenceAt(idx)
					if history := state.ed.refArchive; len(history) > 0 && prevText != state.Text && history[len(history)-1].text == prevText {
						history[len(history)-1].materials.card = &card
					}
					state.ed.editorHandle.Focus()
				}
			}
			state.notifyAttachmentEdit(prevText, o.Attachments.OnAttachmentsChange)
			return true
		}
	}
	if !o.disabled && viewer != nil && preview.Thumbnail != nil {
		spec.label = composerText("composerAttachmentInspectImage", map[string]any{"name": att.Name})
		spec.cursor = s.CursorZoomIn
		spec.bodyAction = func(handle *imageviewer.Trigger) { openAttachmentImage(state, files, viewer, preview, handle, att.ID) }
	}
	return renderDockChip(state, "draft-"+keyPart(att.ID), tok, palette, spec)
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

func (b *composerBinding) renderDockReference(ref composercore.TrackedRef, idx int, armed bool, o resolvedOptions, tok theme.Tokens, palette composerPalette) ui.Element {
	state := b.state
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
		tooltip: readers.Fixed(formatReferenceTooltip(ref)),
		bg:      tone.Surface,
		border:  tone.Border,
		fg:      accent,
		glyph: func() {
			token := ref.Token
			if ref.Variant != "" {
				token = strings.TrimSuffix(token, "("+ref.Variant+")")
			}
			renderCompletionIcon(ref.Trigger, ref.Category, token, ref.Label, nil, 13, accent, o.iconTint())
		},
	}
	if !o.disabled && !o.readOnly {
		revision := state.ed.draftRevision
		removeLabel := strings.TrimPrefix(label, string(composercore.TriggerRune(ref.Trigger)))
		spec.removeLabel = composerText("composerCompletionRemoveRef", map[string]any{"label": removeLabel})
		spec.remove = func(bool) bool {
			if state.ed.draftRevision != revision || idx >= len(state.ed.refs) || !sameDockRef(state.ed.refs[idx], ref) {
				return false
			}
			prevText := state.Text
			b.removeTrackedReferenceAt(idx)
			state.ed.editorHandle.Focus()
			state.notifyCurrentTextChange(prevText)
			return state.Text != prevText
		}
	}
	// Multiple occurrences of the same token need distinct element identities.
	return renderDockChip(state, "ref-"+strconv.Itoa(idx)+"-"+keyPart(ref.ID), tok, palette, spec)
}

// Prefer opening above the dock when there is room for the panel, as there is
// in a bottom-anchored composer. A composer near the top can use the room below.
func dockPopoverPlacement(anchor ui.Element, height float32) surface.Placement {
	c := ui.Current()
	r := anchor.Bounds()
	windowHeight := c.Size().Peek().Height
	above, below := r.Y, windowHeight-r.Y-r.H
	if above < height && below > above {
		return surface.PlacementBelowStart
	}
	return surface.PlacementAboveStart
}

func renderDockScope(state *State, o resolvedOptions, tokens ui.Reader[*theme.Tokens], tok theme.Tokens, palette composerPalette, scrollCollapsed bool) ui.Element {
	draftAtts := state.att.draftAttachments
	includedCount := 0
	for _, att := range draftAtts {
		if !state.att.draftExcludedIDs[att.ID] {
			includedCount++
		}
	}

	tip := composerText("composerDockScopeTooltip", nil)
	opts := button.Options{
		Style: button.Style{
			Size:    button.Compact,
			Variant: button.Neutral,
		}, EndIcon: icons.Ellipsis}
	count := ""
	if includedCount < len(draftAtts) {
		count = fmt.Sprintf("%d/%d", includedCount, len(draftAtts))
	} else if scrollCollapsed {
		opts.Icon = icons.Paperclip
		count = fmt.Sprintf("%d", len(draftAtts))
	}
	var btn ui.Element
	if count == "" {
		btn = button.IconButton(tip, icons.Ellipsis(), opts.Style)
	} else {
		btn = button.Button(count, opts)
	}
	open := composerface.PopupFlag(&state.tray.dockScopeOpen)
	btn.Label(tip).Tooltip(tip).HasPopup(ui.PopupDialog).Expanded(open).KeepFocus()
	composerface.BindOLEDFocus(tokens, btn)
	btn.Style(s.FontFeatures("tnum"), s.Dynamic(func() s.Attr {
		cur := tokens.Get()
		active := open.Get()
		ink := s.TextColor(dockScopeInk(*cur, palette.surface, cur.Action.InlineText, active))
		if active {
			return s.Of(s.FontSize(cur.Typography.Micro), s.Background(cur.Selection.SurfaceHover), s.BorderWidth(1), s.BorderColor(cur.Selection.Border), cur.CompactControlStyle(true, true), ink)
		}
		return s.Of(s.FontSize(cur.Typography.Micro), cur.CompactControlStyle(true, false), ink)
	}))
	mount.BindGuardedClick(btn, func() bool {
		return state.canInteract != nil && state.canInteract()
	}, func() {
		open.Set(!open.Peek())
	})

	if available := overlay.WatchAnchor(btn, open, nil); available != nil {
		surface.PopoverWith(btn, open, surface.PopoverOptions{
			Placement: dockPopoverPlacement(btn, 240),
			Width:     286,
			MaxHeight: 240,
			Padding:   10,
			Gap:       6,
		}, func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Text(composerText("composerDockScopeTitle", nil)).
					Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.TextColor(tok.Text.Muted), s.SingleLine(true))
				ui.Textf("%d/%d", includedCount, len(draftAtts)).
					Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(tok.Action.InlineText), s.SingleLine(true))
			})

			for _, att := range draftAtts {
				attID := att.ID
				inc := !state.att.draftExcludedIDs[attID]

				row := buildComposerScopeCheckRow(tok, inc, true, o.disabled, o.reduced, att.Name, s.Width(s.Fill), func() {
					ui.Text(att.Name).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Primary), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
					if att.Subtitle != "" {
						ui.Text(att.Subtitle).Style(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted), s.NoShrink(true))
					}
				})
				mount.BindGuardedClick(row, func() bool {
					return state.canInteract != nil && state.canInteract() && available()
				}, func() {
					state.ToggleDraftAttachmentIncluded(attID)
					state.notifyAttachmentEdit(state.Text, o.Attachments.OnAttachmentsChange)
				})
			}

			divider.Divider(divider.Options{Decorative: true}).Style(s.Margin(2, 0))
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(6)).Children(func() {
				tog := button.Button(composerText("composerDockToggleAll", nil), button.Options{
					Style: button.Style{
						Size:    button.Compact,
						Variant: button.Neutral,
					},
				}).KeepFocus()
				mount.BindGuardedClick(tog, func() bool {
					return state.canInteract != nil && state.canInteract() && available()
				}, func() {
					defer state.Refresh()
					excludeAll := includedCount == len(draftAtts)
					for _, a := range draftAtts {
						if state.att.draftExcludedIDs[a.ID] != excludeAll {
							state.toggleDraftCard(a.ID)
						}
					}
					state.notifyAttachmentEdit(state.Text, o.Attachments.OnAttachmentsChange)
				})

				done := button.Button(composerText("composerDockDone", nil), button.Options{
					Style: button.Style{
						Size:    button.Compact,
						Variant: button.Primary,
					},
				}).KeepFocus()
				mount.BindGuardedClick(done, func() bool {
					return state.canInteract != nil && state.canInteract() && available()
				}, func() {
					open.Set(false)
				})
			})
		})
	}
	return btn
}

func dockScopeInk(tok theme.Tokens, host, preferred s.Color, active bool) s.Color {
	if !active {
		return preferred
	}
	bg := theme.Composite(neutralFace(tok, tok.Selection.SurfaceHover), theme.Composite(host, tok.Surface.Canvas))
	// Leave room for rounding when the translucent face is rasterized.
	return paintutil.FitInk(preferred, bg, theme.ContrastNormalText+0.20, tok.Selection.Text)
}

type dockDraftEntry struct {
	id, kind, name, subtitle string
	included                 bool
}

type dockKey struct {
	source                                                            *dropzone.State
	tok                                                               *theme.Tokens
	epoch, revision                                                   uint64
	armed                                                             int
	showRefs, collapsed, preparing, disabled, readOnly, plan, reduced bool
}

func sameDockRef(a, b composercore.TrackedRef) bool {
	return a.Trigger == b.Trigger && a.ID == b.ID && a.Token == b.Token && a.Category == b.Category && a.Label == b.Label && a.Subtitle == b.Subtitle && a.FullToken == b.FullToken && a.Variant == b.Variant && maps.Equal(a.Meta, b.Meta)
}

func (b *composerBinding) dock() {
	st := b.state
	// Keep mounted chips across unrelated editor updates. Only capture a
	// new snapshot when a visible field or the owning draft changes.
	var last dockKey
	var version uint64
	var rows []dropzone.ItemSummary
	var drafts []dockDraftEntry
	var pastes []PastedSnippet
	var refs []composercore.TrackedRef
	var anchors map[string]attachmentAnchor
	key := readers.VersionMemo(func() bool {
		f := b.frame.Get()
		next := dockKey{
			tok: f.tok, source: f.files, epoch: f.files.Epoch(), revision: st.ed.draftRevision,
			armed: f.armed, showRefs: f.o.dockShowReferences, collapsed: st.DockCollapsed,
			preparing: f.preparing, disabled: f.o.disabled, readOnly: f.o.readOnly,
			plan: f.plan, reduced: f.reduced,
		}
		var visible []composercore.TrackedRef
		if next.showRefs {
			visible = st.ed.refs
		}
		changed := next != last || len(drafts) != len(st.att.draftAttachments) ||
			!slices.Equal(pastes, st.att.pastedSnippets) || !maps.Equal(anchors, st.att.attachmentAnchors) ||
			!slices.EqualFunc(refs, visible, sameDockRef)
		if v := f.files.Version(); v != version || next.source != last.source {
			version = v
			items := f.files.Summaries()
			for i := range items {
				items[i].Progress = 0
			}
			changed = changed || !slices.Equal(items, rows)
			rows = items
		}
		if len(drafts) != len(st.att.draftAttachments) {
			drafts = make([]dockDraftEntry, len(st.att.draftAttachments))
		}
		for i, a := range st.att.draftAttachments {
			entry := dockDraftEntry{a.ID, a.Kind, a.Name, a.Subtitle, !st.att.draftExcludedIDs[a.ID]}
			if drafts[i] != entry {
				drafts[i] = entry
				changed = true
			}
		}
		if changed {
			last = next
			pastes = slices.Clone(st.att.pastedSnippets)
			refs = slices.Clone(visible)
			anchors = maps.Clone(st.att.attachmentAnchors)
		}
		return changed
	})
	ui.Dynamic(func() {
		key.Get()
		f := b.frame.Peek()
		b.renderCompactToolbarDock(f.files, rows, f.viewer, f.o, b.gate.Tokens, b.gate.Dir, *f.tok, f.palette, f.armed, f.preparing)
	})
}

// An attachment callback may mount another observer for the same draft.
func (s *State) notifyAttachmentEdit(prev string, changed func()) {
	text, rev := s.Text, s.ed.draftRevision
	if changed != nil {
		changed()
	}
	if s.Text == text && s.ed.draftRevision == rev {
		s.notifyCurrentTextChange(prev)
	}
}

// Only keyboard removal continues traversal on the dock. Decide this
// before host callbacks can flush the frame and retire the originating button.
func (state *State) removeDockItem(remove func(bool) bool, button ui.Element) {
	keyboard := button.FocusVisible()
	removed := remove(keyboard)
	state.finishDockEdit(button, !keyboard && removed)
}

func (state *State) finishDockEdit(button ui.Element, returnToEditor bool) {
	c := ui.Current()
	if !button.Focused() && (c.FocusInOverlay() || ui.Untrack(c.Root().FocusWithin)) {
		state.ed.pendingFocusID = ""
		state.ed.pendingFocusEditor = false
	} else if returnToEditor {
		// A closing preview button still holds overlay focus until unmount.
		if button != state.ed.editorHandle {
			mount.Blur(button)
		}
		state.ed.pendingFocusID = ""
		state.ed.pendingFocusEditor = true
	}
	state.Refresh()
}
