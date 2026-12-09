package composer

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/dashpath"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultLongPasteThreshold     = 600
	defaultLongPasteLineThreshold = 10
	pastedPreviewMaxRunes         = 44
	composerImageViewerSource     = "composer-attachment"
	dropVeilDashPeriod            = 8.0
)

// AttachmentOptions configures whole-card file drag-and-drop, text-safe
// clipboard image and file paste, compact attachment chips with ImageViewer
// inspection, and long-paste auto-collapse cards inside Composer. Files is
// caller-owned when supplied. InlineAnchors links pasted files and text cards
// to TriggerAttachment tokens in the editor.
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
	if state.att.internalFiles == nil {
		state.att.internalFiles = dropzone.NewState()
	}
	return state.att.internalFiles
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
	if state.att.internalViewer == nil {
		state.att.internalViewer = &imageviewer.State{}
	}
	return state.att.internalViewer
}

func (a *attachmentState) clearViewerTracking() {
	a.attachmentViewer = nil
	a.viewerRequest = imageviewer.Request{}
	a.viewerDraftID = ""
	a.viewerThumbnail = nil
	a.viewerFiles = nil
	a.viewerEpoch = 0
}

func (a *attachmentState) ownsViewer(viewer *imageviewer.State) bool {
	return viewer != nil && viewer == a.attachmentViewer && viewer.IsOpen() &&
		viewer.Request() == a.viewerRequest
}

func (a *attachmentState) invalidateViewer() {
	if a.ownsViewer(a.attachmentViewer) {
		a.attachmentViewer.Invalidate(a.viewerRequest.Origin)
	}
	a.clearViewerTracking()
}

func (s *State) clearViewerTracking() {
	s.att.clearViewerTracking()
}

func (s *State) ownsViewer(viewer *imageviewer.State) bool {
	return s.att.ownsViewer(viewer)
}

func (s *State) invalidateAttachmentViewer() {
	s.att.invalidateViewer()
}

func syncAttachments(c *ui.Context, state *State, o Options) (*dropzone.State, *imageviewer.State) {
	if !o.Attachments.Enabled {
		if state != nil {
			state.att.onAttachmentsChange = nil
			state.invalidateAttachmentViewer()
			state.att.dragActive = false
			state.ed.pendingFocusID = ""
		}
		return nil, nil
	}
	files := resolveAttachmentFiles(state, o.Attachments)
	viewer := resolveAttachmentViewer(state, o.Attachments)
	if files == nil {
		return nil, viewer
	}

	state.att.onAttachmentsChange = o.Attachments.OnAttachmentsChange
	dzOpts := o.Attachments.Dropzone
	userOnChange := dzOpts.OnChange
	if userOnChange != nil || o.Attachments.OnAttachmentsChange != nil {
		onAttachmentsChange := o.Attachments.OnAttachmentsChange
		dzOpts.OnChange = func(items []dropzone.ItemSummary) {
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
		if annSeq := files.AnnounceSeq(); annSeq > state.att.seenDropAnnounceSeq {
			state.att.seenDropAnnounceSeq = annSeq
			if ann := files.Announcement(); ann != "" {
				c.Announce(ann)
			}
		}

		switch {
		case viewer != state.att.attachmentViewer:
			state.invalidateAttachmentViewer()
		case !state.ownsViewer(viewer):
			state.clearViewerTracking()
		default:
			var thumb *ui.Bitmap
			files.ForEach(func(it dropzone.ItemSummary) bool {
				if it.ID == state.att.viewerRequest.Origin.Item {
					thumb = it.Thumbnail
					return false
				}
				return true
			})
			stale := thumb == nil || thumb != state.att.viewerThumbnail ||
				state.att.viewerFiles != files || state.att.viewerEpoch != files.Epoch()
			if state.att.viewerDraftID != "" {
				stale = stale || !slices.ContainsFunc(state.att.draftAttachments, func(att QueuedAttachment) bool {
					return att.ID == state.att.viewerDraftID && att.Kind == "image"
				})
			}
			if stale {
				state.invalidateAttachmentViewer()
			}
		}
	}

	return files, viewer
}

func schedulePostRemoveFocus(state *State, chipOrder []string, idx int) {
	if state == nil {
		return
	}
	if idx+1 < len(chipOrder) {
		state.ed.pendingFocusID = chipOrder[idx+1]
		state.ed.pendingFocusEditor = false
		return
	}
	if idx-1 >= 0 && idx-1 < len(chipOrder) {
		state.ed.pendingFocusID = chipOrder[idx-1]
		state.ed.pendingFocusEditor = false
		return
	}
	state.ed.pendingFocusID = ""
	state.ed.pendingFocusEditor = true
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

func renderAttachmentErrorRow(c *ui.Context, state *State, files *dropzone.State, o Options, tok theme.Tokens) {
	if !o.Attachments.Enabled || files == nil {
		return
	}
	errMsg := files.Error()
	if errMsg == "" {
		return
	}
	dangerText := tok.Status.Danger.Text
	captionSize := tok.Typography.Caption
	disabled := o.Disabled
	reduceMotion := o.ReduceMotion
	c.Key(state.key("attachment-error"))
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).
		Padding(2, 4, 2, 4).Role(ui.RoleAlert).Children(func() {
		ui.Icon(c, icons.CircleAlert()).Size(13, 13).TextColor(dangerText).Shrink(0).AccessHidden(true)
		ui.Text(c, errMsg).Grow(1).MinWidth(0).
			FontSize(captionSize).LineHeight(1.35).TextColor(dangerText)
		c.Key("dismiss-error")
		dismissLabel := i18n.Text(c, "composerAttachmentDismissError", nil)
		btn := button.IconButton(c, dismissLabel, icons.X(), button.Style{
			Size:         button.Mini,
			Variant:      button.Quiet,
			Pill:         true,
			Disabled:     disabled,
			ReduceMotion: reduceMotion,
		})
		btn.OnClick(func() {
			if disabled || btn.IsDisabled() {
				return
			}
			files.ClearError()
			state.ed.pendingFocusEditor = true
		})
	})
}

func renderPreparingAttachmentChip(c *ui.Context, tok theme.Tokens, palette composerPalette, reduced bool) ui.Element {
	label := i18n.Text(c, "composerAttachmentPreparing", nil)
	c.Key("att-preparing")
	return ui.Row(c).Height(compactDockChipHeight).Shrink(0).Padding(0, 6).Gap(4).AlignItems(ui.Center).
		Radius(tok.Radius.Control).Background(palette.chipBg).Border(1, palette.chipBorder).
		Role(ui.RoleStatus).Label(label).Children(func() {
		spinner.Spinner(c, spinner.Options{Size: spinner.XSmall, Color: tok.Text.Muted, ReduceMotion: reduced}).AccessHidden(true)
		ui.Text(c, label).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine().AccessHidden(true)
	})
}

func renderDockImageGlyph(c *ui.Context, thumb *ui.Bitmap, iconColor ui.Color) {
	tok := theme.TokensOf(c)
	if thumb == nil {
		ui.Icon(c, icons.Image()).Size(13, 13).TextColor(iconColor).Shrink(0).AccessHidden(true)
		return
	}
	ui.Image(c, thumb).Size(16, 16).Radius(tok.Radius.Small).Clip().Fit(ui.Cover).Shrink(0).AccessHidden(true)
}

func openAttachmentImage(state *State, files *dropzone.State, viewer *imageviewer.State, item dropzone.ItemSummary, handle *ui.Handle, draftID string) {
	meta := dropzone.FormatFileSize(item.Size)
	if w, h := ui.ImageSize(item.Thumbnail); w > 0 && h > 0 {
		meta = fmt.Sprintf("%d×%d · %s", int(math.Round(float64(w))), int(math.Round(float64(h))), meta)
	}
	if state.att.attachmentViewer != viewer {
		state.invalidateAttachmentViewer()
	}
	state.att.attachmentViewer = viewer
	state.att.viewerDraftID = draftID
	state.att.viewerThumbnail = item.Thumbnail
	state.att.viewerFiles = files
	state.att.viewerEpoch = files.Epoch()
	state.att.viewerRequest = viewer.Open(imageviewer.Item{
		Origin:   imageviewer.Origin{Source: composerImageViewerSource, Item: item.ID},
		Image:    item.Thumbnail,
		Trigger:  handle,
		Title:    item.Name,
		Metadata: meta,
	})
}

func renderDockFile(c *ui.Context, state *State, files *dropzone.State, viewer *imageviewer.State, item dropzone.ItemSummary, image bool, chipOrder []string, chipIndex int, armed bool, o Options, tok theme.Tokens, palette composerPalette) ui.Element {
	chipText := item.Name
	chipTip := item.Name
	if anchor := state.att.attachmentAnchors[item.ID]; anchor.Badge != "" {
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
	imageInk := tok.Action.InlineText
	spec.glyph = func() {
		if image {
			renderDockImageGlyph(c, item.Thumbnail, imageInk)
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
			if state.att.viewerFiles == files && state.att.viewerRequest.Origin.Item == item.ID {
				state.invalidateAttachmentViewer()
			}
			removeAttachmentAnchorsForID(state, item.ID)
			delete(state.att.knownFileIDs, item.ID)
			schedulePostRemoveFocus(state, chipOrder, chipIndex)
			files.Remove(item.ID)
		}
	}
	return renderDockChip(c, state, "file-"+keyPart(item.ID), tok, palette, spec, o.ReduceMotion)
}

func attachmentFileIcon(it dropzone.ItemSummary) *ui.SVG {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(it.Name), "."))
	if ext == "csv" || ext == "tsv" || ext == "xls" || ext == "xlsx" {
		return icons.FileSpreadsheet()
	}
	return dropzone.FileIcon(it.Name, it.MIMEType)
}

func renderCardDropVeil(c *ui.Context, state *State, o Options, tok theme.Tokens, palette composerPalette, reduced bool) {
	fileDrop := o.Attachments.Enabled && state.att.dragActive
	refDrop := state.att.fileRefDragActive
	if !fileDrop && !refDrop {
		return
	}
	dropLabel := o.Attachments.DropLabel
	dropIcon := icons.Upload()
	if refDrop && !fileDrop {
		dropLabel = i18n.Text(c, "composerDropFileRefs", nil)
		dropIcon = icons.AtSign()
	} else if dropLabel == "" {
		dropLabel = i18n.Text(c, "composerDropFiles", nil)
	}

	c.Key("card-drop-veil")
	veil := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).
		Radius(tok.Radius.Panel).Background(palette.dropVeilBg).
		Center().IgnoreInput(true).AccessHidden(true)
	if !reduced {
		veil.Transition(ui.ElementTransition{
			Duration: theme.DurationFast,
			Ease:     ui.EaseOut,
			Enter:    &ui.Motion{Opacity: 0},
		})
	}
	dashPath := ui.Local(veil, "drop-veil-dash", func() ui.Path { return ui.Path{} })
	dashRadius := theme.NestedRadius(tok.Radius.Panel, 5)
	dropVeilBorder := palette.dropVeilBorder
	dropPillBg := palette.dropPillBg
	dropAccent := palette.dropAccent
	selectionBorder := tok.Selection.Border
	labelSize := tok.Typography.Label
	textPrimary := tok.Text.Primary
	veil.DrawOver(func(pt *ui.Painter, r ui.Rect) {
		if r.W <= 12 || r.H <= 12 {
			return
		}
		inset := ui.Rect{X: r.X + 5, Y: r.Y + 5, W: r.W - 10, H: r.H - 10}
		rad := min(dashRadius, min(inset.W, inset.H)/2)
		strokeRoundedDashed(pt, dashPath, inset, rad, 1.5, dropVeilBorder)
	})
	veil.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(7, 14).Radius(theme.RadiusPill).
			Background(dropPillBg).Border(1, selectionBorder).
			Children(func() {
				ui.Icon(c, dropIcon).Size(15, 15).TextColor(dropAccent).Shrink(0)
				ui.Text(c, dropLabel).FontSize(labelSize).FontWeight(600).
					TextColor(textPrimary).SingleLine()
			})
	})
}

func strokeRoundedDashed(pt *ui.Painter, path *ui.Path, r ui.Rect, rad, width float32, color ui.Color) {
	if seg := dashpath.RoundedRect(path, r, rad, dropVeilDashPeriod, ui.RoundCap); seg > 0 {
		path.Dash(0, seg, seg)
		pt.StrokePath(path, width, color)
	}
}

func handleComposerCardDrop(c *ui.Context, card ui.Element, state *State, files *dropzone.State, o Options, tok theme.Tokens, palette composerPalette, focused bool) {
	svc := c.Services()
	if o.Attachments.Enabled && !o.Disabled && !o.ReadOnly && files != nil {
		dragging := card.FileDragOver()
		state.att.dragActive = dragging
		if dropped := card.DroppedFiles(); len(dropped) > 0 {
			files.EnqueuePaths(svc, dropped)
			if o.Attachments.InlineAnchors {
				queuePendingFileAnchor(state, state.ed.lastSelStart, state.ed.lastSelEnd)
			}
		}
		if !c.FocusTakesText() && (card.Hovered() || card.FocusWithin()) &&
			c.Shortcut(ui.Cmd, ui.KeyV) && !c.ShortcutRepeated() &&
			files.HasClipboardAttachment(svc, false) {
			if files.PasteClipboard(svc, false) && o.Attachments.InlineAnchors {
				queuePendingFileAnchor(state, state.ed.lastSelStart, state.ed.lastSelEnd)
			}
		}
	} else {
		state.att.dragActive = false
	}
	handleFileTreeDrop(c, card, state, files, o, focused)
	if state.att.dragActive || state.att.fileRefDragActive {
		card.Border(1, palette.dropVeilBorder)
		card.DrawOver(nil)
	}
}
