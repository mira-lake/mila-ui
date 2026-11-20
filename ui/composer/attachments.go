package composer

import (
	"fmt"
	"math"
	"path/filepath"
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
	attachmentChipHeight          = float32(48)
	attachmentChipRadius          = float32(10)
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
	Enabled                bool
	Files                  *dropzone.State
	Dropzone               dropzone.Options
	ImageViewer            *imageviewer.State
	LongPasteThreshold     int
	LongPasteLineThreshold int
	DropLabel              string
	OnAttachmentsChange    func()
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
			state.lastDropError = ""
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
		errSeq := files.ErrorSeq()
		state.lastDropError = files.Error()
		state.lastDropErrorSeq = errSeq

		if annSeq := files.AnnounceSeq(); annSeq > state.seenDropAnnounceSeq {
			state.seenDropAnnounceSeq = annSeq
			if ann := files.Announcement(); ann != "" {
				c.Announce(ann)
			}
		}

		// Prune cached trigger/focus handles for removed items and close any stale lightbox.
		activeThumbs := make(map[string]ui.ImageSource, files.Len())
		files.ForEach(func(it dropzone.ItemSummary) bool {
			activeThumbs[it.ID] = it.Thumbnail
			return true
		})
		for id := range state.imageHandles {
			if _, ok := activeThumbs[id]; !ok {
				delete(state.imageHandles, id)
			}
		}
		if len(state.chipFocusHandles) > 0 {
			activeSnippets := make(map[string]bool, len(state.pastedSnippets))
			for _, sn := range state.pastedSnippets {
				activeSnippets["paste-"+sn.ID] = true
			}
			for key := range state.chipFocusHandles {
				if id, ok := strings.CutPrefix(key, "file-"); ok {
					if _, exists := activeThumbs[id]; !exists {
						delete(state.chipFocusHandles, key)
					}
				} else if !activeSnippets[key] {
					delete(state.chipFocusHandles, key)
				}
			}
		}
		if viewer != nil && viewer.IsOpen() {
			cur := viewer.Current()
			if cur.Origin.Source == composerImageViewerSource {
				thumb, exists := activeThumbs[cur.Origin.Item]
				stale := !exists || thumb == nil || thumb != cur.Image
				ownedByUs := state.viewerItemID != "" &&
					state.viewerItemID == cur.Origin.Item &&
					state.viewerImage == cur.Image
				if ownedByUs && (state.viewerFiles != files || state.viewerEpoch != files.Epoch()) {
					stale = true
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

func (s *State) imageHandle(id string) *ui.Handle {
	if s.imageHandles == nil {
		s.imageHandles = make(map[string]*ui.Handle)
	}
	h := s.imageHandles[id]
	if h == nil {
		h = &ui.Handle{}
		s.imageHandles[id] = h
	}
	return h
}

func (s *State) chipFocusHandle(key string) *ui.Handle {
	if s.chipFocusHandles == nil {
		s.chipFocusHandles = make(map[string]*ui.Handle)
	}
	h := s.chipFocusHandles[key]
	if h == nil {
		h = &ui.Handle{}
		s.chipFocusHandles[key] = h
	}
	return h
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
	if strings.TrimSpace(text) == "" {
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

func handleAttachmentPasteKey(k ui.TextKey, svc ui.Services, files *dropzone.State, o Options) bool {
	if !o.Attachments.Enabled || o.Disabled || o.ReadOnly || files == nil {
		return false
	}
	if !isPasteKey(k) {
		return false
	}
	if !files.HasClipboardAttachment(svc, false) {
		return false
	}
	return files.PasteClipboard(svc, false)
}

func handleEditorPaste(pasted string, svc ui.Services, state *State, files *dropzone.State, o Options) bool {
	if !o.Attachments.Enabled || o.Disabled || o.ReadOnly {
		return false
	}
	if files != nil && files.HasClipboardAttachment(svc, false) {
		if files.PasteClipboard(svc, false) {
			return true
		}
	}
	if shouldCollapseLongPaste(pasted, o.Attachments) {
		state.AddPastedSnippet(pasted)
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
	t := c.Theme()
	c.Key("attachment-error")
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).
		Padding(2, 4, 2, 4).Role(ui.RoleAlert).Children(func() {
		ui.Icon(c, icons.CircleAlert()).Size(13, 13).TextColor(t.Danger.Alpha(.88)).Shrink(0).AccessHidden(true)
		ui.Text(c, errMsg).Grow(1).MinWidth(0).
			FontSize(theme.FontCaption).LineHeight(1.35).TextColor(t.Danger.Mix(t.Text, .14))
		c.Key("dismiss-error")
		dismissLabel := i18n.Text(c, "composerAttachmentDismissError", nil)
		btn := ui.ButtonBase(c).Size(20, 20).Radius(10).Shrink(0).
			AlignItems(ui.Center).Justify(ui.Center).
			Label(dismissLabel).Tooltip(dismissLabel)
		if btn.Focused() {
			btn.Border(1.5, t.Focus)
		}
		if btn.Hovered() {
			btn.Background(t.SurfaceHover)
		}
		btn.Children(func() {
			ui.Icon(c, icons.X()).Size(11, 11).TextColor(t.TextMuted).AccessHidden(true)
		})
		btn.OnClick(func() {
			files.ClearError()
			state.lastDropError = ""
			state.pendingFocusEditor = true
		})
	})
}

func renderAttachmentsStrip(
	c *ui.Context,
	state *State,
	files *dropzone.State,
	viewer *imageviewer.State,
	o Options,
	palette composerPalette,
	preparing bool,
	reduced bool,
) {
	var summaries []dropzone.ItemSummary
	if o.Attachments.Enabled && files != nil && files.Len() > 0 {
		summaries = files.Summaries()
	}
	if len(summaries) == 0 && len(state.pastedSnippets) == 0 && !preparing {
		return
	}

	chipOrder := make([]string, 0, len(summaries)+len(state.pastedSnippets))
	for _, item := range summaries {
		chipOrder = append(chipOrder, "file-"+item.ID)
	}
	for _, snip := range state.pastedSnippets {
		chipOrder = append(chipOrder, "paste-"+snip.ID)
	}

	c.Key("attachments-strip")
	ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(6).
		Role(ui.RoleList).Label(i18n.Text(c, "composerAttachmentsList", nil)).
		Children(func() {
			for i, item := range summaries {
				if item.Thumbnail != nil {
					renderImageAttachmentChip(c, state, files, viewer, item, chipOrder, i, o, palette)
				} else {
					renderFileAttachmentChip(c, state, files, item, chipOrder, i, o, palette)
				}
			}
			for i, snip := range state.pastedSnippets {
				renderPastedSnippetChip(c, state, snip, chipOrder, len(summaries)+i, o, palette, reduced)
			}
			if preparing {
				renderPreparingAttachmentChip(c, palette)
			}
		})
}

func renderPreparingAttachmentChip(c *ui.Context, palette composerPalette) {
	t := c.Theme()
	label := i18n.Text(c, "composerAttachmentPreparing", nil)
	c.Key("att-preparing")
	ui.Row(c).Height(attachmentChipHeight).Shrink(0).
		Padding(0, 10, 0, 10).Gap(6).AlignItems(ui.Center).
		Radius(attachmentChipRadius).Background(palette.chipBg).Border(1, palette.chipBorder).
		Role(ui.RoleStatus).Label(label).
		Children(func() {
			ui.Icon(c, icons.LoaderCircle()).Size(14, 14).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
			ui.Text(c, label).FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine()
		})
}

func renderImageAttachmentChip(
	c *ui.Context,
	state *State,
	files *dropzone.State,
	viewer *imageviewer.State,
	item dropzone.ItemSummary,
	chipOrder []string,
	chipIndex int,
	o Options,
	palette composerPalette,
) {
	t := c.Theme()
	it := item
	chipKey := "file-" + it.ID
	handle := state.imageHandle(it.ID)
	focusHandle := state.chipFocusHandle(chipKey)
	failed := it.Status == dropzone.StatusFailed
	canRetry := failed && it.Retryable && o.Attachments.Dropzone.OnUpload != nil && !o.Disabled && !o.ReadOnly

	borderCol := ui.RGBA(0, 0, 0, .12)
	if t.Dark {
		borderCol = ui.RGBA(255, 255, 255, .14)
	}
	if failed {
		borderCol = t.Danger.Alpha(.65)
	}

	c.Key("att-file-" + it.ID)
	wrap := ui.Box(c).Size(attachmentChipHeight, attachmentChipHeight).Shrink(0).
		Role(ui.RoleListItem).Label(it.Name)
	wrap.Children(func() {
		inspectLabel := i18n.Text(c, "composerAttachmentInspectImage", map[string]any{"name": it.Name})
		tip := it.Name
		if it.Size > 0 {
			tip = it.Name + " · " + dropzone.FormatFileSize(it.Size)
		}
		c.Key("att-img-" + it.ID)
		trigger := ui.ButtonBase(c).Size(attachmentChipHeight, attachmentChipHeight).
			Radius(attachmentChipRadius).Clip().Padding(0).
			Background(t.SurfaceHover).Border(1, borderCol).
			Label(inspectLabel).Tooltip(tip).Disabled(o.Disabled).Bind(handle)
		if !o.Disabled && viewer != nil {
			trigger.Cursor(ui.CursorZoomIn)
		}
		if trigger.Focused() {
			trigger.Border(1.5, t.Focus)
		} else if !o.Disabled && trigger.Hovered() && !failed {
			trigger.Border(1, palette.chipActiveBorder)
		}
		trigger.Children(func() {
			ui.Image(c, it.Thumbnail).Size(attachmentChipHeight, attachmentChipHeight).Fit(ui.Cover).AccessHidden(true)
			if it.Status == dropzone.StatusUploading {
				pct := max(float32(0), min(float32(100), it.Progress))
				ui.Row(c).Absolute().Left(4).Right(4).Bottom(4).Height(3).Radius(2).Clip().
					Background(ui.RGBA(12, 14, 18, .55)).IgnoreInput(true).AccessHidden(true).
					Children(func() {
						if pct > 0 {
							ui.Box(c).WidthPercent(pct).Height(3).Radius(2).Background(t.Accent)
						}
					})
			} else if failed {
				ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).
					Background(t.Danger.Alpha(.18)).IgnoreInput(true).AccessHidden(true)
			}
		})
		if !o.Disabled && viewer != nil {
			trigger.OnClick(func() {
				meta := dropzone.FormatFileSize(it.Size)
				if iw, ih := ui.ImageSize(it.Thumbnail); iw > 0 && ih > 0 {
					meta = fmt.Sprintf("%d×%d · %s", int(math.Round(float64(iw))), int(math.Round(float64(ih))), meta)
				}
				state.viewerItemID = it.ID
				state.viewerImage = it.Thumbnail
				state.viewerFiles = files
				state.viewerEpoch = files.Epoch()
				viewer.Open(imageviewer.Item{
					Origin: imageviewer.Origin{
						Source: composerImageViewerSource,
						Item:   it.ID,
					},
					Image:    it.Thumbnail,
					Trigger:  handle,
					Title:    it.Name,
					Metadata: meta,
				})
			})
		}

		var removeBound bool
		if !o.Disabled && !o.ReadOnly {
			removeBound = true
			removeLabel := i18n.Text(c, "composerAttachmentRemove", map[string]any{"name": it.Name})
			c.Key("remove")
			rm := ui.ButtonBase(c).Absolute().Top(3).Right(3).Size(18, 18).Radius(9).
				AlignItems(ui.Center).Justify(ui.Center).
				Label(removeLabel).Tooltip(i18n.Text(c, "composerAttachmentRemoveTip", nil)).
				Bind(focusHandle)
			bg := ui.RGBA(16, 18, 22, .80)
			if rm.Hovered() {
				bg = ui.RGBA(16, 18, 22, .94)
			}
			rm.Background(bg)
			if rm.Focused() {
				rm.Border(1.5, t.Focus)
			} else {
				rm.Border(1, ui.RGBA(255, 255, 255, .24))
			}
			rm.Children(func() {
				ui.Icon(c, icons.X()).Size(10, 10).TextColor(ui.RGB(248, 249, 250)).AccessHidden(true)
			})
			rm.OnClick(func() {
				if viewer != nil {
					viewer.Invalidate(imageviewer.Origin{
						Source: composerImageViewerSource,
						Item:   it.ID,
					})
				}
				if state.viewerItemID == it.ID {
					clearViewerTracking(state)
				}
				schedulePostRemoveFocus(state, chipOrder, chipIndex)
				files.Remove(it.ID)
			})
		}

		if canRetry {
			retryLabel := i18n.Text(c, "composerAttachmentRetry", map[string]any{"name": it.Name})
			c.Key("retry")
			rb := ui.ButtonBase(c).Absolute().Bottom(2).Right(2).Size(18, 18).Radius(9).
				AlignItems(ui.Center).Justify(ui.Center).
				Label(retryLabel).Tooltip(retryLabel)
			rb.Background(t.Danger.Alpha(.88))
			if rb.Focused() {
				rb.Border(1.5, t.Focus)
			}
			rb.Children(func() {
				ui.Icon(c, icons.RotateCw()).Size(10, 10).TextColor(ui.RGB(248, 249, 250)).AccessHidden(true)
			})
			rb.OnClick(func() {
				files.Retry(it.ID)
			})
		}

		if state.pendingFocusID == chipKey {
			state.pendingFocusID = ""
			if removeBound {
				focusHandle.Focus(c)
			} else {
				handle.Focus(c)
			}
		}
	})
}

func renderFileAttachmentChip(
	c *ui.Context,
	state *State,
	files *dropzone.State,
	item dropzone.ItemSummary,
	chipOrder []string,
	chipIndex int,
	o Options,
	palette composerPalette,
) {
	t := c.Theme()
	it := item
	chipKey := "file-" + it.ID
	focusHandle := state.chipFocusHandle(chipKey)
	failed := it.Status == dropzone.StatusFailed
	canRetry := failed && it.Retryable && o.Attachments.Dropzone.OnUpload != nil && !o.Disabled && !o.ReadOnly

	borderCol := palette.chipBorder
	if failed {
		borderCol = t.Danger.Alpha(.55)
	}

	c.Key("att-file-" + it.ID)
	chip := ui.Row(c).Height(attachmentChipHeight).MinWidth(116).MaxWidth(224).Shrink(0).
		Padding(0, 6, 0, 7).Gap(8).AlignItems(ui.Center).
		Radius(attachmentChipRadius).Background(palette.chipBg).Border(1, borderCol).
		Role(ui.RoleListItem).Label(it.Name)
	chip.Children(func() {
		iconColor := t.TextMuted
		iconBg := palette.chipIconBg
		switch {
		case failed:
			iconColor = t.Danger
			iconBg = t.Danger.Alpha(.12)
		case it.Category == dropzone.CategoryCode:
			iconColor = palette.mentionColor
			iconBg = palette.mentionColor.Alpha(.10)
		}
		ui.Box(c).Size(32, 32).Radius(6).Shrink(0).Center().Background(iconBg).Children(func() {
			ui.Icon(c, attachmentFileIcon(it)).Size(16, 16).TextColor(iconColor).AccessHidden(true)
		})

		ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
			ui.Text(c, it.Name).FontSize(12).FontWeight(500).TextColor(t.Text).
				SingleLine().Ellipsis("…").Tooltip(it.Name)

			switch it.Status {
			case dropzone.StatusUploading:
				pct := int(math.Round(float64(max(float32(0), min(float32(100), it.Progress)))))
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(5).Children(func() {
					ui.Text(c, fmt.Sprintf("%d%%", pct)).FontSize(11).FontFeatures("tnum").
						TextColor(t.TextMuted).SingleLine().Shrink(0)
					ui.Row(c).Grow(1).Height(3).Radius(2).Clip().Background(t.Border).Children(func() {
						if pct > 0 {
							ui.Box(c).WidthPercent(float32(pct)).Height(3).Radius(2).Background(t.Accent)
						}
					})
				})
			case dropzone.StatusFailed:
				reason := it.Error
				if reason == "" {
					reason = i18n.Text(c, "dropzoneFailedDefault", nil)
				}
				ui.Text(c, reason).FontSize(11).TextColor(t.Danger).
					SingleLine().Ellipsis("…").Tooltip(reason)
			default:
				ui.Text(c, dropzone.FormatFileSize(it.Size)).FontSize(11).FontFeatures("tnum").
					TextColor(t.TextMuted).SingleLine().Ellipsis("…")
			}
		})

		if canRetry {
			retryLabel := i18n.Text(c, "composerAttachmentRetry", map[string]any{"name": it.Name})
			c.Key("retry")
			rb := ui.ButtonBase(c).Size(24, 24).Radius(12).Shrink(0).
				AlignItems(ui.Center).Justify(ui.Center).
				Label(retryLabel).Tooltip(retryLabel)
			if rb.Focused() {
				rb.Border(1.5, t.Focus)
			}
			if rb.Hovered() {
				rb.Background(t.SurfaceHover)
			}
			rb.Children(func() {
				ui.Icon(c, icons.RotateCw()).Size(12, 12).TextColor(t.Text).AccessHidden(true)
			})
			rb.OnClick(func() {
				files.Retry(it.ID)
			})
		}

		if !o.Disabled && !o.ReadOnly {
			removeLabel := i18n.Text(c, "composerAttachmentRemove", map[string]any{"name": it.Name})
			c.Key("remove")
			rm := ui.ButtonBase(c).Size(24, 24).Radius(12).Shrink(0).
				AlignItems(ui.Center).Justify(ui.Center).
				Label(removeLabel).Tooltip(i18n.Text(c, "composerAttachmentRemoveTip", nil)).
				Bind(focusHandle)
			iconCol := t.TextMuted
			if rm.Focused() {
				rm.Border(1.5, t.Focus)
				iconCol = t.Text
			}
			if rm.Hovered() {
				rm.Background(t.SurfaceHover)
				iconCol = t.Text
			}
			rm.Children(func() {
				ui.Icon(c, icons.X()).Size(12, 12).TextColor(iconCol).AccessHidden(true)
			})
			rm.OnClick(func() {
				schedulePostRemoveFocus(state, chipOrder, chipIndex)
				files.Remove(it.ID)
			})
			if state.pendingFocusID == chipKey {
				state.pendingFocusID = ""
				focusHandle.Focus(c)
			}
		}
	})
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
	o Options,
	palette composerPalette,
	reduced bool,
) {
	t := c.Theme()
	sn := snip
	chipKey := "paste-" + sn.ID
	focusHandle := state.chipFocusHandle(chipKey)
	isOpen := state.expandedSnippetID == sn.ID
	lineStr := fmt.Sprint(sn.LineCount)
	charStr := fmt.Sprint(sn.CharCount)

	title := sn.Preview
	if title == "" {
		title = i18n.Text(c, "composerPastedTitle", nil)
	}
	meta := i18n.Text(c, "composerPastedMeta", map[string]any{"lines": lineStr})
	inspectLabel := i18n.Text(c, "composerPastedInspect", map[string]any{"lines": lineStr})

	borderCol := palette.chipBorder
	bgCol := palette.chipBg
	if isOpen {
		borderCol = palette.chipActiveBorder
		bgCol = palette.chipHoverBg
	}

	c.Key("att-paste-" + sn.ID)
	chipRow := ui.Row(c).Height(attachmentChipHeight).MinWidth(148).MaxWidth(224).Shrink(0).
		Padding(0, 6, 0, 0).Gap(2).AlignItems(ui.Center).
		Radius(attachmentChipRadius).Background(bgCol).Border(1, borderCol).
		Role(ui.RoleListItem).Label(meta)

	chipRow.Children(func() {
		c.Key("inspect")
		btn := ui.ButtonBase(c).Grow(1).MinWidth(0).Height(attachmentChipHeight-2).
			Padding(0, 4, 0, 7).Gap(8).AlignItems(ui.Center).Justify(ui.Start).
			Radius(attachmentChipRadius - 1).
			Label(inspectLabel).Tooltip(title).
			HasPopup(ui.PopupDialog).Expanded(isOpen).Disabled(o.Disabled)
		if btn.Focused() {
			chipRow.Border(1.5, t.Focus)
		}
		if !o.Disabled && btn.Hovered() && !isOpen {
			chipRow.Background(palette.chipHoverBg)
		}
		btn.Children(func() {
			ui.Box(c).Size(32, 32).Radius(6).Shrink(0).Center().Background(palette.pasteIconBg).Children(func() {
				ui.Icon(c, icons.ClipboardList()).Size(15, 15).TextColor(palette.pasteAccent).AccessHidden(true)
			})
			ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
				ui.Text(c, title).FontSize(12).FontWeight(500).TextColor(t.Text).
					SingleLine().Ellipsis("…")
				ui.Text(c, meta).FontSize(11).FontFeatures("tnum").TextColor(t.TextMuted).
					SingleLine().Ellipsis("…")
			})
		})
		if !o.Disabled {
			btn.OnClick(func() {
				if state.expandedSnippetID == sn.ID {
					state.expandedSnippetID = ""
				} else {
					state.expandedSnippetID = sn.ID
				}
			})
		}

		if !o.Disabled && !o.ReadOnly {
			removeLabel := i18n.Text(c, "composerPastedRemove", map[string]any{"lines": lineStr})
			c.Key("remove")
			rm := ui.ButtonBase(c).Size(24, 24).Radius(12).Shrink(0).
				AlignItems(ui.Center).Justify(ui.Center).
				Label(removeLabel).Tooltip(i18n.Text(c, "composerAttachmentRemoveTip", nil)).
				Bind(focusHandle)
			iconCol := t.TextMuted
			if rm.Focused() {
				rm.Border(1.5, t.Focus)
				iconCol = t.Text
			}
			if rm.Hovered() {
				rm.Background(t.SurfaceHover)
				iconCol = t.Text
			}
			rm.Children(func() {
				ui.Icon(c, icons.X()).Size(12, 12).TextColor(iconCol).AccessHidden(true)
			})
			rm.OnClick(func() {
				schedulePostRemoveFocus(state, chipOrder, chipIndex)
				if state.RemovePastedSnippet(sn.ID) && o.Attachments.OnAttachmentsChange != nil {
					o.Attachments.OnAttachmentsChange()
				}
			})
			if state.pendingFocusID == chipKey {
				state.pendingFocusID = ""
				focusHandle.Focus(c)
			}
		}
	})

	open := state.expandedSnippetID == sn.ID
	wasOpen := open
	c.Key("paste-popover-" + sn.ID)
	panel := surface.PopoverWith(c, chipRow, &open, surface.PopoverOptions{
		Placement:  surface.PopoverAboveStart,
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
				BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(.55)).
				Children(func() {
					ui.Icon(c, icons.ClipboardList()).Size(14, 14).TextColor(palette.pasteAccent).Shrink(0).AccessHidden(true)
					ui.Text(c, i18n.Text(c, "composerPastedTitle", nil)).
						FontSize(theme.FontCaption).FontWeight(600).TextColor(t.Text).SingleLine().Shrink(0)
					ui.Spacer(c).MinWidth(4)
					ui.Text(c, i18n.Text(c, "composerPastedDetails", map[string]any{
						"lines": lineStr,
						"chars": charStr,
					})).FontSize(11).FontFeatures("tnum").TextColor(t.TextMuted).SingleLine().Shrink(0)
				})

			c.Key("paste-popover-body")
			codeBg := t.SurfaceHover.Alpha(.52)
			if t.Dark {
				codeBg = t.Background.Alpha(.55)
			}
			ui.Column(c).FillWidth().MinWidth(0).Padding(10, 12).Children(func() {
				ui.Scroll(c).FillWidth().MinWidth(0).MaxHeight(208).
					Padding(10, 12).Radius(8).
					Background(codeBg).
					Border(1, t.Border.Alpha(.55)).
					Children(func() {
						ui.Text(c, sn.Text).Font("monospace").FontSize(12).LineHeight(1.5).
							TextColor(t.Text).Selectable()
					})
			})

			if !o.Disabled && !o.ReadOnly {
				c.Key("paste-popover-footer")
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).
					Padding(8, 12, 8, 12).
					BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.55)).
					Children(func() {
						c.Key("popover-remove")
						button.Button(c, i18n.Text(c, "composerAttachmentRemoveTip", nil), button.ButtonOptions{
							Icon: icons.Trash2(),
							Style: button.ButtonStyle{
								Variant:      button.Quiet,
								Size:         button.Small,
								ReduceMotion: reduced,
							},
						}).OnClick(func() {
							open = false
							schedulePostRemoveFocus(state, chipOrder, chipIndex)
							if state.RemovePastedSnippet(sn.ID) && o.Attachments.OnAttachmentsChange != nil {
								o.Attachments.OnAttachmentsChange()
							}
						})

						ui.Spacer(c).MinWidth(4)

						c.Key("popover-restore")
						button.Button(c, i18n.Text(c, "composerPastedRestore", nil), button.ButtonOptions{
							Icon: icons.CornerDownLeft(),
							Style: button.ButtonStyle{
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
	t := c.Theme()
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
			Background(palette.dropPillBg).Border(1, palette.dropAccent.Alpha(.38)).
			Children(func() {
				ui.Icon(c, icons.Upload()).Size(15, 15).TextColor(palette.dropAccent).Shrink(0)
				ui.Text(c, dropLabel).FontSize(13).FontWeight(600).
					TextColor(t.Text).SingleLine()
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
