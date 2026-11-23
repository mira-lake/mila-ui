package composer

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultLongPasteThreshold     = 600
	defaultLongPasteLineThreshold = 10
	pastedPreviewMaxRunes         = 44
	composerImageViewerSource     = "composer-attachment"
	dropVeilDashPeriod            = 8.0
	dropVeilCircleKappa           = 0.55228475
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

// AttachmentOptions configures whole-card file drag-and-drop, text-safe
// clipboard image and file paste, compact attachment chips with ImageViewer
// inspection, and long-paste auto-collapse cards inside Composer.
type AttachmentOptions struct {
	Enabled                  bool
	Files                    *dropzone.State
	Dropzone                 dropzone.Options
	ImageViewer              *imageviewer.State
	LongPasteThreshold       int
	LongPasteLineThreshold   int
	DisableLongPasteCollapse bool
	InlineAnchors            bool
	DropLabel                string
	OnAttachmentsChange      func()
}

func resolveAttachmentFiles(state *State, opts AttachmentOptions) *dropzone.State {
	if !opts.Enabled {
		return nil
	}
	if opts.Files != nil {
		return opts.Files
	}
	if state == nil {
		return nil
	}
	if state.internalFiles == nil {
		state.internalFiles = dropzone.NewState()
	}
	return state.internalFiles
}

func resolveAttachmentViewer(state *State, opts AttachmentOptions) *imageviewer.State {
	if !opts.Enabled {
		return nil
	}
	if opts.ImageViewer != nil {
		return opts.ImageViewer
	}
	if state == nil {
		return nil
	}
	if state.internalViewer == nil {
		state.internalViewer = &imageviewer.State{}
	}
	return state.internalViewer
}

func clearViewerTracking(state *State) {
	if state == nil {
		return
	}
	state.viewerItemID = ""
	state.viewerDraftID = ""
	state.viewerImage = nil
	state.viewerFiles = nil
	state.viewerEpoch = 0
}

func invalidateOwnedViewer(state *State, viewer *imageviewer.State) {
	if viewer == nil || !viewer.IsOpen() {
		return
	}
	cur := viewer.Current()
	if cur.Origin.Source != composerImageViewerSource {
		return
	}
	if state == nil || state.viewerItemID == "" ||
		(state.viewerItemID == cur.Origin.Item && state.viewerImage == cur.Image) {
		viewer.Invalidate(cur.Origin)
		clearViewerTracking(state)
	}
}

func syncAttachments(c *ui.Context, state *State, o Options) (*dropzone.State, *imageviewer.State) {
	if !o.Attachments.Enabled {
		if state != nil {
			invalidateOwnedViewer(state, o.Attachments.ImageViewer)
			if state.internalViewer != nil && state.internalViewer != o.Attachments.ImageViewer {
				invalidateOwnedViewer(state, state.internalViewer)
			}
			clearViewerTracking(state)
			state.dragActive = false
			state.pendingFocusID = ""
		}
		return nil, nil
	}
	files := resolveAttachmentFiles(state, o.Attachments)
	viewer := resolveAttachmentViewer(state, o.Attachments)
	if files == nil {
		return nil, viewer
	}

	dzOpts := o.Attachments.Dropzone
	userOnChange := dzOpts.OnChange
	if userOnChange != nil || o.Attachments.OnAttachmentsChange != nil {
		onAttachmentsChange := o.Attachments.OnAttachmentsChange
		dzOpts.OnChange = func(items []dropzone.Item) {
			if userOnChange != nil {
				userOnChange(items)
			}
			if onAttachmentsChange != nil {
				onAttachmentsChange()
			}
		}
	}
	files.Sync(c, dzOpts)

	if state != nil {
		if annSeq := files.AnnounceSeq(); annSeq > state.seenDropAnnounceSeq {
			state.seenDropAnnounceSeq = annSeq
			if ann := files.Announcement(); ann != "" {
				c.Announce(ann)
			}
		}

		if viewer != nil && viewer.IsOpen() {
			cur := viewer.Current()
			if cur.Origin.Source == composerImageViewerSource {
				var thumb *ui.Bitmap
				files.ForEach(func(it dropzone.ItemSummary) bool {
					if it.ID == cur.Origin.Item {
						thumb = it.Thumbnail
						return false
					}
					return true
				})
				stale := thumb == nil || thumb != cur.Image
				ownedByUs := state.viewerItemID == cur.Origin.Item && state.viewerImage == cur.Image
				if ownedByUs {
					stale = stale || state.viewerFiles != files || state.viewerEpoch != files.Epoch()
					if state.viewerDraftID != "" {
						stale = stale || !slices.ContainsFunc(state.draftAttachments, func(att QueuedAttachment) bool {
							return att.ID == state.viewerDraftID && att.Kind == "image"
						})
					}
				}
				if stale {
					viewer.Invalidate(cur.Origin)
					clearViewerTracking(state)
				}
			}
		} else {
			clearViewerTracking(state)
		}
	}

	return files, viewer
}

func schedulePostRemoveFocus(state *State, chipOrder []string, idx int) {
	if state == nil {
		return
	}
	if idx+1 < len(chipOrder) {
		state.pendingFocusID = chipOrder[idx+1]
		state.pendingFocusEditor = false
		return
	}
	if idx-1 >= 0 && idx-1 < len(chipOrder) {
		state.pendingFocusID = chipOrder[idx-1]
		state.pendingFocusEditor = false
		return
	}
	state.pendingFocusID = ""
	state.pendingFocusEditor = true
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
	first := ""
	for line := range strings.SplitSeq(normText, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			first = strings.Join(strings.Fields(trimmed), " ")
			break
		}
	}
	if first == "" {
		return ""
	}
	if utf8.RuneCountInString(first) <= pastedPreviewMaxRunes {
		return first
	}
	count := 0
	for i := range first {
		if count == pastedPreviewMaxRunes-1 {
			return first[:i] + "…"
		}
		count++
	}
	return first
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

func isPasteKey(k ui.TextKey) bool {
	if k.Key != ui.KeyV {
		return false
	}
	hasMod := k.Mods&(ui.Ctrl|ui.Super) != 0
	noOther := k.Mods&(ui.Shift|ui.Alt) == 0
	return hasMod && noOther
}

func handleAttachmentPasteKey(
	k ui.TextKey,
	svc ui.Services,
	state *State,
	files *dropzone.State,
	o Options,
	selStart, selEnd int,
) bool {
	if !o.Attachments.Enabled || o.Disabled || o.ReadOnly || files == nil {
		return false
	}
	if !isPasteKey(k) {
		return false
	}
	if !files.HasClipboardAttachment(svc, false) {
		return false
	}
	if !files.PasteClipboard(svc, false) {
		return false
	}
	if o.Attachments.InlineAnchors {
		queuePendingFileAnchor(state, selStart, selEnd)
	}
	return true
}

func handleEditorPaste(
	pasted string,
	svc ui.Services,
	state *State,
	files *dropzone.State,
	o Options,
	selStart, selEnd int,
) bool {
	if !o.Attachments.Enabled || o.Disabled || o.ReadOnly {
		return false
	}
	if files != nil && files.HasClipboardAttachment(svc, false) {
		if files.PasteClipboard(svc, false) {
			if o.Attachments.InlineAnchors {
				queuePendingFileAnchor(state, selStart, selEnd)
			}
			return true
		}
	}
	if shouldCollapseLongPaste(pasted, o.Attachments) {
		snip := state.AddPastedSnippet(pasted)
		if o.Attachments.InlineAnchors && snip.ID != "" {
			queuePendingTextAnchor(state, snip.ID, "paste", snip.Preview, selStart, selEnd)
		}
		if o.Attachments.OnAttachmentsChange != nil {
			o.Attachments.OnAttachmentsChange()
		}
		return true
	}
	return false
}

func renderAttachmentErrorRow(c *ui.Context, state *State, files *dropzone.State, o Options) {
	if !o.Attachments.Enabled || files == nil {
		return
	}
	errMsg := files.Error()
	if errMsg == "" {
		return
	}
	tok := composerTokens(c, o.Appearance)
	c.Key("attachment-error")
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).
		Padding(2, 4, 2, 4).Role(ui.RoleAlert).Children(func() {
		ui.Icon(c, icons.CircleAlert()).Size(13, 13).TextColor(tok.Status.Danger.Text).Shrink(0).AccessHidden(true)
		ui.Text(c, errMsg).Grow(1).MinWidth(0).
			FontSize(theme.FontCaption).LineHeight(1.35).TextColor(tok.Status.Danger.Text)
		c.Key("dismiss-error")
		dismissLabel := i18n.Text(c, "composerAttachmentDismissError", nil)
		btn := ui.ButtonBase(c).Size(20, 20).Radius(10).Shrink(0).
			AlignItems(ui.Center).Justify(ui.Center).
			Label(dismissLabel).Tooltip(dismissLabel)
		if btn.Focused() {
			btn.Border(1.5, tok.Focus.Ring)
		}
		if btn.Hovered() {
			btn.Background(tok.Surface.Hover)
		}
		oledControl(tok, btn, false, false)
		btn.Children(func() {
			ui.Icon(c, icons.X()).Size(11, 11).TextColor(tok.Text.Muted).AccessHidden(true)
		})
		btn.OnClick(func() {
			files.ClearError()
			state.pendingFocusEditor = true
		})
	})
}

func renderPreparingAttachmentChip(c *ui.Context, palette composerPalette) {
	tok := theme.TokensFor(c.Theme())
	label := i18n.Text(c, "composerAttachmentPreparing", nil)
	c.Key("att-preparing")
	ui.Row(c).Height(compactDockChipHeight).Shrink(0).Padding(0, 6).Gap(4).AlignItems(ui.Center).
		Radius(6).Background(palette.chipBg).Border(1, palette.chipBorder).
		Role(ui.RoleStatus).Label(label).Children(func() {
		ui.Icon(c, icons.LoaderCircle()).Size(13, 13).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
		ui.Text(c, label).FontSize(11).TextColor(tok.Text.Muted).SingleLine().AccessHidden(true)
	})
}

func renderDockImageGlyph(c *ui.Context, thumb *ui.Bitmap, iconColor ui.Color) {
	if thumb == nil {
		ui.Icon(c, icons.Image()).Size(13, 13).TextColor(iconColor).Shrink(0).AccessHidden(true)
		return
	}
	ui.Image(c, thumb).Size(16, 16).Radius(3).Clip().Fit(ui.Cover).Shrink(0).AccessHidden(true)
}

func openAttachmentImage(state *State, files *dropzone.State, viewer *imageviewer.State, item dropzone.ItemSummary, handle *ui.Handle, draftID string) {
	meta := dropzone.FormatFileSize(item.Size)
	if w, h := ui.ImageSize(item.Thumbnail); w > 0 && h > 0 {
		meta = fmt.Sprintf("%d×%d · %s", int(math.Round(float64(w))), int(math.Round(float64(h))), meta)
	}
	state.viewerItemID = item.ID
	state.viewerDraftID = draftID
	state.viewerImage = item.Thumbnail
	state.viewerFiles = files
	state.viewerEpoch = files.Epoch()
	viewer.Open(imageviewer.Item{
		Origin:   imageviewer.Origin{Source: composerImageViewerSource, Item: item.ID},
		Image:    item.Thumbnail,
		Trigger:  handle,
		Title:    item.Name,
		Metadata: meta,
	})
}

func renderDockFile(c *ui.Context, state *State, files *dropzone.State, viewer *imageviewer.State, item dropzone.ItemSummary, image bool, chipOrder []string, chipIndex int, armed bool, o Options, palette composerPalette) {
	tok := composerTokens(c, o.Appearance)
	chipText := item.Name
	chipTip := item.Name
	if anchor := state.attachmentAnchors[item.ID]; anchor.Badge != "" {
		if image {
			chipText = anchor.Badge
		} else {
			chipText = anchor.Badge + " · " + item.Name
		}
		chipTip = anchor.Token + " · " + item.Name
	}
	spec := dockChip{text: chipText, tooltip: chipTip}
	if item.Size > 0 {
		spec.tooltip += " · " + dropzone.FormatFileSize(item.Size)
	}
	if armed {
		spec.bg = tok.Status.Danger.Surface
		spec.border = tok.Status.Danger.Border
		spec.fg = tok.Status.Danger.Text
	}

	icon, iconColor := attachmentFileIcon(item), tok.Text.Muted
	if item.Category == dropzone.CategoryCode {
		iconColor = palette.mention.Text
	}
	mutable := !o.Disabled && !o.ReadOnly
	switch item.Status {
	case dropzone.StatusUploading:
		spec.status = fmt.Sprintf("%d%%", int(math.Round(float64(max(0, min(100, item.Progress))))))
	case dropzone.StatusFailed:
		spec.failed = true
		spec.bg = tok.Status.Danger.Surface
		spec.border = tok.Status.Danger.Border
		spec.fg = tok.Status.Danger.Text
		iconColor = tok.Status.Danger.Text
		reason := item.Error
		if reason == "" {
			reason = i18n.Text(c, "dropzoneFailedDefault", nil)
		}
		spec.tooltip += " · " + reason
		if mutable && item.Retryable && o.Attachments.Dropzone.OnUpload != nil {
			spec.retryLabel = i18n.Text(c, "composerAttachmentRetry", map[string]any{"name": item.Name})
			spec.retry = func() { files.Retry(item.ID) }
		}
	}
	spec.glyph = func() {
		if image {
			renderDockImageGlyph(c, item.Thumbnail, tok.Action.InlineText)
		} else {
			ui.Icon(c, icon).Size(13, 13).TextColor(iconColor).Shrink(0).AccessHidden(true)
		}
	}
	if !o.Disabled && viewer != nil && item.Thumbnail != nil {
		spec.label = i18n.Text(c, "composerAttachmentInspectImage", map[string]any{"name": item.Name})
		spec.cursor = ui.CursorZoomIn
		spec.bodyAction = func(handle *ui.Handle) { openAttachmentImage(state, files, viewer, item, handle, "") }
	}
	if mutable {
		spec.removeLabel = i18n.Text(c, "composerAttachmentRemove", map[string]any{"name": item.Name})
		spec.remove = func() {
			if viewer != nil {
				viewer.Invalidate(imageviewer.Origin{Source: composerImageViewerSource, Item: item.ID})
			}
			if state.viewerItemID == item.ID {
				clearViewerTracking(state)
			}
			removeAttachmentAnchorsForID(state, item.ID)
			delete(state.knownFileIDs, item.ID)
			schedulePostRemoveFocus(state, chipOrder, chipIndex)
			files.Remove(item.ID)
		}
	}
	renderDockChip(c, state, "file-"+item.ID, palette, spec)
}

func attachmentFileIcon(it dropzone.ItemSummary) *ui.SVG {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(it.Name), "."))
	if ext == "csv" || ext == "tsv" || ext == "xls" || ext == "xlsx" {
		return icons.FileSpreadsheet()
	}
	return dropzone.FileIcon(it.Name, it.MIMEType)
}

func renderPastedSnippetChip(
	c *ui.Context,
	state *State,
	snip PastedSnippet,
	chipOrder []string,
	chipIndex int,
	armed bool,
	o Options,
	palette composerPalette,
	reduced bool,
) {
	tok := composerTokens(c, o.Appearance)
	sn := snip
	isOpen := state.expandedSnippetID == sn.ID
	lineStr := fmt.Sprint(sn.LineCount)
	charStr := fmt.Sprint(sn.CharCount)
	chipText := lineStr + "L"
	chipTip := sn.Preview
	if anchor := state.attachmentAnchors[sn.ID]; anchor.Badge != "" {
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
			if state.expandedSnippetID == sn.ID {
				state.expandedSnippetID = ""
			} else {
				state.expandedSnippetID = sn.ID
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
	chip := renderDockChip(c, state, "paste-"+sn.ID, palette, spec)
	open := state.expandedSnippetID == sn.ID
	wasOpen := open
	c.Key("paste-popover-" + sn.ID)
	panel := surface.PopoverWith(c, chip, &open, surface.PopoverOptions{
		Placement:  dockPopoverPlacement(c, chip, 328),
		Width:      420,
		MaxWidth:   460,
		MaxHeight:  328,
		NoPadding:  true,
		Appearance: o.Appearance,
	}, func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(0).Children(func() {
			c.Key("paste-popover-header")
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).
				Padding(9, 12, 9, 12).
				BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Subtle).
				Children(func() {
					ui.Icon(c, icons.ClipboardList()).Size(14, 14).TextColor(palette.pasteAccent).Shrink(0).AccessHidden(true)
					ui.Text(c, i18n.Text(c, "composerPastedTitle", nil)).
						FontSize(theme.FontCaption).FontWeight(600).TextColor(tok.Text.Primary).SingleLine().Shrink(0)
					ui.Spacer(c).MinWidth(4)
					ui.Text(c, i18n.Text(c, "composerPastedDetails", map[string]any{
						"lines": lineStr,
						"chars": charStr,
					})).FontSize(11).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine().Shrink(0)
				})

			c.Key("paste-popover-body")
			codeBg := tok.Surface.Hover
			if tok.Mode != theme.AppearanceLight {
				codeBg = tok.Surface.Canvas
			}
			ui.Column(c).FillWidth().MinWidth(0).Padding(10, 12).Children(func() {
				ui.Scroll(c).FillWidth().MinWidth(0).MaxHeight(208).
					Padding(10, 12).Radius(theme.RadiusCard).
					Background(neutralFace(tok, codeBg)).
					Border(1, tok.Border.Subtle).
					Children(func() {
						ui.Text(c, sn.Text).Font("monospace").FontSize(12).LineHeight(1.5).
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
							open = false
							if state.RestorePastedSnippet(sn.ID) {
								if o.Attachments.OnAttachmentsChange != nil {
									o.Attachments.OnAttachmentsChange()
								}
								state.editorHandle.Focus(c)
							}
						})
					})
			}
		})
	})
	if panel != (ui.Element{}) {
		panel.Role(ui.RoleDialog).Label(i18n.Text(c, "composerPastedPopoverLabel", nil))
	}
	if wasOpen && !open && state.expandedSnippetID == sn.ID {
		state.expandedSnippetID = ""
	}
}

func renderCardDropVeil(c *ui.Context, state *State, o Options, palette composerPalette, reduced bool) {
	if !o.Attachments.Enabled || !state.dragActive {
		return
	}
	tok := composerTokens(c, o.Appearance)
	dropLabel := o.Attachments.DropLabel
	if dropLabel == "" {
		dropLabel = i18n.Text(c, "composerDropFiles", nil)
	}

	c.Key("card-drop-veil")
	veil := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).
		Radius(composerCardRadius).Background(palette.dropVeilBg).
		Center().IgnoreInput(true).AccessHidden(true)
	if !reduced {
		veil.Transition(ui.ElementTransition{
			Duration: 120 * time.Millisecond,
			Ease:     ui.EaseOut,
			Enter:    &ui.Motion{Opacity: 0},
		})
	}
	dashPath := ui.Local(veil, "drop-veil-dash", func() ui.Path { return ui.Path{} })
	veil.DrawOver(func(pt *ui.Painter, r ui.Rect) {
		if r.W <= 12 || r.H <= 12 {
			return
		}
		inset := ui.Rect{X: r.X + 5, Y: r.Y + 5, W: r.W - 10, H: r.H - 10}
		rad := max(float32(0), min(composerCardRadius-5, min(inset.W, inset.H)/2))
		strokeRoundedDashed(pt, dashPath, inset, rad, 1.5, palette.dropVeilBorder)
	})
	veil.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(7, 14).Radius(999).
			Background(palette.dropPillBg).Border(1, tok.Selection.Border).
			Children(func() {
				ui.Icon(c, icons.Upload()).Size(15, 15).TextColor(palette.dropAccent).Shrink(0)
				ui.Text(c, dropLabel).FontSize(13).FontWeight(600).
					TextColor(tok.Text.Primary).SingleLine()
			})
	})
}

func strokeRoundedDashed(pt *ui.Painter, path *ui.Path, r ui.Rect, rad, width float32, color ui.Color) {
	w, h := r.W, r.H
	rad = max(0, min(rad, min(w, h)/2))
	perim := float64(2*(w+h)-8*rad) + 2*math.Pi*float64(rad)
	if perim <= 0 {
		return
	}
	periods := math.Max(8, math.Round(perim/dropVeilDashPeriod))
	seg := float32(perim / (2.0 * periods))

	path.Reset().Cap(ui.RoundCap).Join(ui.RoundJoin)
	x, y := r.X, r.Y
	k := rad * dropVeilCircleKappa
	path.MoveTo(x+rad, y)
	path.LineTo(x+w-rad, y)
	if rad > 0 {
		path.CubeTo(x+w-rad+k, y, x+w, y+rad-k, x+w, y+rad)
	}
	path.LineTo(x+w, y+h-rad)
	if rad > 0 {
		path.CubeTo(x+w, y+h-rad+k, x+w-rad+k, y+h, x+w-rad, y+h)
	}
	path.LineTo(x+rad, y+h)
	if rad > 0 {
		path.CubeTo(x+rad-k, y+h, x, y+h-rad+k, x, y+h-rad)
	}
	path.LineTo(x, y+rad)
	if rad > 0 {
		path.CubeTo(x, y+rad-k, x+rad-k, y, x+rad, y)
	}
	path.Close()

	path.Dash(0, seg, seg)
	pt.StrokePath(path, width, color)
}
