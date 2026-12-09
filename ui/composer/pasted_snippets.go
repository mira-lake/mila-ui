package composer

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PastedSnippet describes a collapsed long-paste text block attached to a
// composer draft so large stack traces, logs, or prose blocks do not flood the
// editor viewport.
type PastedSnippet struct {
	ID        string
	Text      string
	LineCount int
	CharCount int
	Preview   string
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

func shouldCollapseLongPaste(text string, opts AttachmentOptions) bool {
	if opts.DisableLongPasteCollapse || strings.TrimSpace(text) == "" {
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
	c *ui.Context,
	state *State,
	snip PastedSnippet,
	chipOrder []string,
	chipIndex int,
	armed bool,
	o Options,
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
	spec := dockChip{
		text:     chipText,
		tooltip:  chipTip,
		label:    i18n.Text(c, "composerPastedInspect", map[string]any{"lines": lineStr}),
		cursor:   ui.CursorPointer,
		popup:    ui.PopupDialog,
		expanded: isOpen,
		glyph: func() {
			ui.Icon(c, icons.ClipboardList()).Size(13, 13).TextColor(palette.pasteAccent).Shrink(0).AccessHidden(true)
		},
	}
	if armed {
		spec.bg = tok.Status.Danger.Surface
		spec.border = tok.Status.Danger.Border
		spec.fg = tok.Status.Danger.Text
	} else if isOpen {
		spec.border = palette.chipActiveBorder
		spec.bg = palette.chipHoverBg
	}
	if !o.Disabled {
		spec.bodyAction = func(*ui.Handle) {
			if state.att.expandedSnippetID == sn.ID {
				state.att.expandedSnippetID = ""
			} else {
				state.att.expandedSnippetID = sn.ID
			}
		}
	}
	remove := func() {
		removeAttachmentAnchorsForID(state, sn.ID)
		schedulePostRemoveFocus(state, chipOrder, chipIndex)
		if state.RemovePastedSnippet(sn.ID) && o.Attachments.OnAttachmentsChange != nil {
			o.Attachments.OnAttachmentsChange()
		}
	}
	if !o.Disabled && !o.ReadOnly {
		spec.removeLabel = i18n.Text(c, "composerPastedRemove", map[string]any{"lines": lineStr})
		spec.remove = remove
	}
	chip := renderDockChip(c, state, "paste-"+keyPart(sn.ID), tok, palette, spec, o.ReduceMotion)
	open := state.att.expandedSnippetID == sn.ID
	available := overlay.WatchAnchor(c, chip, &open, func() {
		if state.att.expandedSnippetID == sn.ID {
			state.att.expandedSnippetID = ""
		}
	})
	if available == nil {
		return chip
	}
	c.Key(state.key("snippet-popover"))
	panel := surface.PopoverWith(c, chip, &open, surface.PopoverOptions{
		Placement: dockPopoverPlacement(c, chip, 328),
		Width:     420,
		MaxWidth:  460,
		MaxHeight: 328,
		NoPadding: true,
	}, func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(0).Children(func() {
			c.Key("paste-popover-header")
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).
				Padding(9, 12, 9, 12).
				BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Subtle).
				Children(func() {
					ui.Icon(c, icons.ClipboardList()).Size(14, 14).TextColor(palette.pasteAccent).Shrink(0).AccessHidden(true)
					ui.Text(c, i18n.Text(c, "composerPastedTitle", nil)).
						FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Primary).SingleLine().Shrink(0)
					ui.Spacer(c).MinWidth(4)
					ui.Text(c, i18n.Text(c, "composerPastedDetails", map[string]any{
						"lines": lineStr,
						"chars": charStr,
					})).FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine().Shrink(0)
				})

			c.Key("paste-popover-body")
			codeBg := tok.Surface.Hover
			if tok.Mode != theme.AppearanceLight {
				codeBg = tok.Surface.Canvas
			}
			ui.Column(c).FillWidth().MinWidth(0).Padding(10, 12).Children(func() {
				ui.Scroll(c).FillWidth().MinWidth(0).MaxHeight(208).
					Padding(10, 12).Radius(tok.Radius.Card).
					Background(neutralFace(tok, codeBg)).
					Border(1, tok.Border.Subtle).
					Children(func() {
						ui.Text(c, sn.Text).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).LineHeight(1.5).
							TextColor(tok.Text.Primary).Selectable()
					})
			})

			if !o.Disabled && !o.ReadOnly {
				c.Key("paste-popover-footer")
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).
					Padding(8, 12, 8, 12).
					BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Subtle).
					Children(func() {
						c.Key("popover-remove")
						button.Button(c, i18n.Text(c, "composerAttachmentRemoveTip", nil), button.Options{
							Icon: icons.Trash2(),
							Style: button.Style{
								Variant:      button.Quiet,
								Size:         button.Small,
								ReduceMotion: reduced,
							},
						}).OnClick(func() {
							if !available() {
								return
							}
							open = false
							remove()
						})

						ui.Spacer(c).MinWidth(4)

						c.Key("popover-restore")
						button.Button(c, i18n.Text(c, "composerPastedRestore", nil), button.Options{
							Icon: icons.CornerDownLeft(),
							Style: button.Style{
								Variant:      button.Neutral,
								Size:         button.Small,
								ReduceMotion: reduced,
							},
						}).OnClick(func() {
							if !available() {
								return
							}
							open = false
							if state.RestorePastedSnippet(sn.ID) {
								if o.Attachments.OnAttachmentsChange != nil {
									o.Attachments.OnAttachmentsChange()
								}
								state.ed.editorHandle.Focus(c)
							}
						})
					})
			}
		})
	})
	if panel != (ui.Element{}) {
		panel.Role(ui.RoleDialog).Label(i18n.Text(c, "composerPastedPopoverLabel", nil))
	}
	if !open && state.att.expandedSnippetID == sn.ID {
		state.att.expandedSnippetID = ""
	}
	return chip
}
