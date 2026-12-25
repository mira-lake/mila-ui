package composer

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PastedSnippet describes a collapsed long-paste text block attached to a
// composer draft so large stack traces, logs, or prose blocks do not flood the
// editor viewport.
type PastedSnippet struct {
	// ID uniquely identifies this collapsed long-paste snippet within State.
	ID string
	// Text stores the full original pasted text content.
	Text string
	// LineCount reports the normalized line count of Text.
	LineCount int
	// CharCount reports the Unicode rune count of Text.
	CharCount int
	// Preview is a concise single-line summary excerpt shown on the attachment chip.
	Preview string
}

func buildPastedSnippet(id, text string) PastedSnippet {
	norm := strings.ReplaceAll(text, "\r\n", "\n")
	norm = strings.ReplaceAll(norm, "\r", "\n")
	trimmedTail := strings.TrimSuffix(norm, "\n")
	lines := 0
	if text != "" {
		lines = strings.Count(trimmedTail, "\n") + 1
	}
	return PastedSnippet{
		ID:        id,
		Text:      text,
		LineCount: lines,
		CharCount: utf8.RuneCountInString(text),
		Preview:   pastedSnippetPreview(norm),
	}
}

func pastedSnippetPreview(normText string) string {
	var out [pastedPreviewMaxRunes * utf8.UTFMax]byte
	size, count, lastRune := 0, 0, 0
	space := false
	for i := 0; i < len(normText); {
		r, w := utf8.DecodeRuneInString(normText[i:])
		if r == '\n' && count > 0 {
			break
		}
		if unicode.IsSpace(r) {
			space = count > 0
			i += w
			continue
		}
		// The next word proves that the folded line exceeds the preview.
		if count == pastedPreviewMaxRunes || (space && count == pastedPreviewMaxRunes-1) {
			if count == pastedPreviewMaxRunes {
				size = lastRune
			}
			size += copy(out[size:], "…")
			break
		}
		if space {
			out[size] = ' '
			size++
			count++
			space = false
		}
		lastRune = size
		size += copy(out[size:], normText[i:i+w])
		count++
		i += w
	}
	return string(out[:size])
}

func shouldCollapseLongPaste(text string, opts AttachmentOptions, disableCollapse bool) bool {
	if disableCollapse || strings.TrimSpace(text) == "" {
		return false
	}
	charLimit := opts.LongPasteThreshold
	if charLimit == 0 {
		charLimit = defaultLongPasteThreshold
	}
	lineLimit := opts.LongPasteLineThreshold
	if opts.LongPasteThreshold < 0 && lineLimit == 0 {
		// Negative LongPasteThreshold disables auto-collapse unless an explicit
		// positive LongPasteLineThreshold was configured.
		return false
	}
	if lineLimit == 0 {
		lineLimit = defaultLongPasteLineThreshold
	}
	if charLimit > 0 && utf8.RuneCountInString(text) >= charLimit {
		return true
	}
	if lineLimit > 0 {
		norm := strings.ReplaceAll(text, "\r\n", "\n")
		norm = strings.ReplaceAll(norm, "\r", "\n")
		trimmed := strings.TrimSuffix(norm, "\n")
		if strings.Count(trimmed, "\n")+1 >= lineLimit {
			return true
		}
	}
	return false
}

func renderPastedSnippetChip(

	state *State,
	snip PastedSnippet,
	chipOrder []string,
	chipIndex int,
	armed bool,
	o resolvedOptions,
	tok theme.Tokens,
	palette composerPalette,
	reduced bool,
) ui.Element {
	sn := snip
	isOpen := state.att.expandedSnippetID == sn.ID
	lineStr := fmt.Sprint(sn.LineCount)
	charStr := fmt.Sprint(sn.CharCount)
	chipText := lineStr + "L"
	chipTip := sn.Preview
	if anchor := state.att.attachmentAnchors[sn.ID]; anchor.Badge != "" {
		chipText = anchor.Badge + " · " + lineStr + "L"
		if chipTip != "" {
			chipTip = anchor.Token + " · " + chipTip
		} else {
			chipTip = anchor.Token
		}
	}
	open := ui.NewSignal(isOpen)
	spec := dockChip{
		text:     chipText,
		tooltip:  chipTip,
		label:    i18n.Text("composerPastedInspect", map[string]any{"lines": lineStr}),
		cursor:   s.CursorPointer,
		popup:    ui.PopupDialog,
		expanded: open,
		glyph: func() {
			ui.Icon(icons.ClipboardList()).Style(s.Width(13), s.Height(13), s.TextColor(palette.pasteAccent), s.NoShrink(true)).AccessHidden(true)
		},
	}
	if armed {
		spec.bg = tok.Status.Danger.Surface
		spec.border = tok.Status.Danger.Border
		spec.fg = tok.Status.Danger.Text
	}
	if !o.disabled {
		spec.bodyAction = func(*imageviewer.Trigger) {
			if state.att.expandedSnippetID == sn.ID {
				state.att.expandedSnippetID = ""
			} else {
				state.att.expandedSnippetID = sn.ID
			}
			open.Set(state.att.expandedSnippetID == sn.ID)
		}
	}
	remove := func() {
		prevText := state.Text
		removeAttachmentAnchorsForID(state, sn.ID)
		schedulePostRemoveFocus(state, chipOrder, chipIndex)
		if state.RemovePastedSnippet(sn.ID) && o.Attachments.OnAttachmentsChange != nil {
			o.Attachments.OnAttachmentsChange()
		}
		notifyTextChange(prevText, state, o.OnTextChange)
	}
	if !o.disabled && !o.readOnly {
		spec.removeLabel = i18n.Text("composerPastedRemove", map[string]any{"lines": lineStr})
		spec.remove = remove
	}
	chip := renderDockChip(state, "paste-"+keyPart(sn.ID), tok, palette, spec, o.reduced)

	available := overlay.WatchAnchor(chip, open, func() {
		if state.att.expandedSnippetID == sn.ID {
			state.att.expandedSnippetID = ""
		}
	})
	if available == nil {
		return chip
	}

	surface.PopoverWith(chip, open, surface.PopoverOptions{
		Role: ui.RoleDialog, Label: func() string { return i18n.Text("composerPastedPopoverLabel", nil) },
		OnDismiss: func() {
			if state.att.expandedSnippetID == sn.ID {
				state.att.expandedSnippetID = ""
				state.Refresh()
			}
		},
		Placement: dockPopoverPlacement(chip, 328),
		Width:     420,
		MaxWidth:  460,
		MaxHeight: 328,
		NoPadding: true,
	}, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0)).Children(func() {
			ui.Row().Key("paste-popover-header").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8), s.Padding(9, 12, 9, 12), s.BorderColor(tok.Border.Subtle), s.BorderWidth(0, 0, 1, 0)).
				Children(func() {
					ui.Icon(icons.ClipboardList()).Style(s.Width(14), s.Height(14), s.TextColor(palette.pasteAccent), s.NoShrink(true)).AccessHidden(true)
					ui.Text(i18n.Text("composerPastedTitle", nil)).
						Style(s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.NoShrink(true))
					ui.Spacer().Style(s.MinWidth(4))
					ui.Text(i18n.Text("composerPastedDetails", map[string]any{
						"lines": lineStr,
						"chars": charStr,
					})).Style(s.FontSize(tok.Typography.Micro), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.NoShrink(true))
				})

			codeBg := tok.Surface.Hover
			if theme.RelativeLuminance(tok.Surface.Canvas) < 0.5 {
				codeBg = tok.Surface.Canvas
			}
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(10, 12)).Children(func() {
				ui.ScrollView().
					Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Scroll), s.MaxHeight(196), s.Padding(10, 12),
						s.Radius(tok.Radius.Card), s.Background(neutralFace(tok, codeBg)), s.BorderWidth(1), s.BorderColor(tok.Border.Subtle)).
					Children(func() {
						ui.Text(sn.Text).Style(s.Width(s.Fill), s.MinWidth(0), s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Caption), s.LineHeight(1.5), s.TextColor(tok.Text.Primary)).Selectable()
					})
			})

			if !o.disabled && !o.readOnly {
				ui.Row().Key("paste-popover-footer").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8), s.Padding(8, 12, 8, 12), s.BorderColor(tok.Border.Subtle), s.BorderWidth(1, 0, 0, 0)).
					Children(func() {
						allow := func() bool {
							return state.canInteract != nil && state.canInteract() && available()
						}
						rmBtn := button.Button(i18n.Text("composerAttachmentRemoveTip", nil), button.Options{
							Icon: icons.Trash2,
							Style: button.Style{
								Variant: button.Quiet,
								Size:    button.Small,
							},
						})
						mount.BindGuardedClick(rmBtn, allow, func() {
							open.Set(false)
							remove()
						})

						ui.Spacer().Style(s.MinWidth(4))

						restoreBtn := button.Button(i18n.Text("composerPastedRestore", nil), button.Options{
							Icon: icons.CornerDownLeft,
							Style: button.Style{
								Variant: button.Neutral,
								Size:    button.Small,
							},
						})
						mount.BindGuardedClick(restoreBtn, allow, func() {
							open.Set(false)
							prevText := state.Text
							if state.RestorePastedSnippet(sn.ID) {
								if o.Attachments.OnAttachmentsChange != nil {
									o.Attachments.OnAttachmentsChange()
								}
								notifyTextChange(prevText, state, o.OnTextChange)
								state.ed.editorHandle.Focus()
							}
						})
					})
			}
		})
	})
	return chip
}
