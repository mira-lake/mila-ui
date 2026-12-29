package composer

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"weak"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
	"github.com/mira-lake/mila-ui/internal/uishared/dashpath"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	// Enabled turns on file drag-and-drop, clipboard file/image paste, attachment chips, and long-paste collapsing.
	Enabled prop.Bool
	// Files binds caller-owned dropzone attachment state; nil allocates composer-managed internal state.
	Files *dropzone.State
	// Dropzone forwards upload, validation, and size/count rules to the underlying dropzone controller.
	Dropzone dropzone.Options
	// ImageViewer binds caller-owned image lightbox state for inspecting attached images; nil uses internal state.
	ImageViewer *imageviewer.State
	// LongPasteThreshold sets the minimum character count that collapses a pasted block into a snippet card; 0 uses the default (600), negative values disable the character check, and a negative value paired with LongPasteLineThreshold == 0 disables auto-collapse entirely.
	LongPasteThreshold int
	// LongPasteLineThreshold sets the minimum line count that collapses a pasted block into a snippet card; 0 uses the default (10, unless LongPasteThreshold < 0 disables auto-collapse entirely), and negative values disable the line check.
	LongPasteLineThreshold int
	// DisableLongPasteCollapse disables automatic conversion of large text pastes into collapsed snippet cards.
	DisableLongPasteCollapse prop.Bool
	// InlineAnchors inserts TriggerAttachment inline tokens in the editor linked to pasted files and snippet cards.
	InlineAnchors prop.Bool
	// DropLabel optionally overrides the localized drag-over veil callout label.
	DropLabel prop.Text
	// OnAttachmentsChange is invoked whenever attached files, pasted snippets, or draft attachments change.
	OnAttachmentsChange func()
}

func resolveAttachmentFiles(state *State, opts AttachmentOptions, enabled bool) *dropzone.State {
	if !enabled {
		return nil
	}
	// A temporary remount must not reconcile checkout anchors against another selection.
	if state != nil && state.HasActiveCheckout() {
		source := opts.Files
		if source == nil {
			source = state.att.internalFiles
		}
		if owner := state.orch.checkoutFileStash.files; owner != nil && owner != source {
			return nil
		}
	}
	if opts.Files != nil {
		return opts.Files
	}
	if state == nil || state.closed {
		return nil
	}
	if state.att.internalFiles == nil {
		state.att.internalFiles = dropzone.NewState()
	}
	return state.att.internalFiles
}

func resolveAttachmentViewer(state *State, opts AttachmentOptions, enabled bool) *imageviewer.State {
	if !enabled {
		return nil
	}
	if opts.ImageViewer != nil {
		return opts.ImageViewer
	}
	if state == nil || state.closed {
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

// Read the validation inputs in the owning effect. Only these rules
// survive detachment; upload and selection hooks belong to the mount.
func attachmentRules(o dropzone.Options) dropzone.Rules {
	r := dropzone.Rules{
		Accept:     prop.ReadText(o.Accept),
		SingleFile: prop.ReadBool(o.SingleFile),
		Locale:     i18n.ResolveLocaleIn(ui.Current()),
	}
	if o.MaxFiles != nil {
		r.MaxFiles = o.MaxFiles()
	}
	if o.MaxSize != nil {
		r.MaxSize = o.MaxSize()
	}
	return r
}

func (s *State) ownsFileSource(files *dropzone.State) bool {
	owner := dropzonecore.ActiveDraft(files)
	return owner == nil || owner == s.att.draftDone
}

func (s *State) pendingFiles(files *dropzone.State) bool {
	if files == nil || s.mountedOptions == nil && s.att.draftDone != nil {
		files = s.tray.draftBox.fileSource.Value()
	}
	return files != nil && dropzonecore.DraftPending(files, s.att.draftDone)
}

func (s *State) bindPreparation(files *dropzone.State) {
	dropzonecore.BindDraft(files, s.att.draftDone, func() bool {
		return s.mountedOptions != nil && s.acceptsInsertion() && readers.PeekBool(s.mountedOptions.Attachments.Enabled)
	})
}

func (s *State) retirePreparation() {
	if done := s.att.draftDone; done != nil {
		close(done)
		s.att.draftDone = nil
		if !s.closed {
			s.att.draftDone = make(chan struct{})
		}
		if files := s.tray.draftBox.fileSource.Value(); files != nil {
			dropzonecore.DiscardDraft(files, done)
			if dropzonecore.ActiveDraft(files) == done {
				s.bindPreparation(files)
			}
		}
	}
}

func (s *State) releaseFileSource() bool {
	released := false
	old := s.orch.activeFiles
	if old == nil {
		return false
	}
	bound := s.att.draftDone != nil && s.att.draftDone == dropzonecore.ActiveDraft(old)
	if old == s.orch.checkoutFileStash.files && s.orch.detachedSelection == nil {
		// Configure transfers the binding immediately, even before the
		// first hidden frame. Never adopt input from the successor.
		if !s.hostOwnsHiddenFiles(old) {
			s.orch.detachedSelection = s.captureCheckoutSelection(old)
		} else {
			s.orch.detachedSelection = &checkoutSelection{epoch: s.tray.draftBox.fileEpoch, lastAdmission: s.att.fileBaseline}
		}
	}
	if bound {
		// Keep the caller's files and live attempts. A late receipt can still
		// finish on its own state, without notifying the retired composer.
		old.Configure(s.att.detachedRules)
		released = true
	}
	s.orch.activeFiles = nil
	s.att.onAttachmentsChange = nil
	s.att.seenDropAnnounceSeq = 0
	return released
}

// A dropzone ID is local to its selection. A weak identity survives
// unmount without retaining a caller-owned container or its callbacks.
func (s *State) bindFileSelection(files *dropzone.State) {
	box := &s.tray.draftBox
	box.detachedFiles = false
	epoch := files.Epoch()
	if box.fileSource.Value() == files && box.fileEpoch == epoch {
		return
	}
	source := weak.Make(files)
	if box.fileSource != (weak.Pointer[dropzone.State]{}) && (box.fileSource != source || s.att.knownFilesSynced) {
		if box.fileSource != source {
			s.retirePreparation()
			pending := s.att.pendingTextAnchors
			kept := pending[:0]
			for _, req := range pending {
				if req.fileSource != box.fileSource {
					kept = append(kept, req)
				}
			}
			clear(pending[len(kept):])
			s.att.pendingTextAnchors = kept
		}
		if box.fileSource != source || !s.att.detachedRules.SingleFile {
			s.att.pendingFileAnchors = nil
		}
		if len(s.att.knownFileIDs) > 0 {
			s.pruneFileAnchors(nil, true)
		}
		s.releaseFileHistory()
		s.att.knownFileIDs = nil
		s.att.knownFilesSynced = false
	}
	box.fileSource, box.fileEpoch = source, epoch
}

// A file and a label inserted together form one undo step. Admission
// numbers travel with the rows, even through stash and history restores.
func (b *composerBinding) observeFileAdmissions() {
	st := b.state
	st.att.fileBaseline = 0
	type view struct {
		files *dropzone.State
		slot  uint64
	}
	ui.Watch(func() view {
		if f := b.frame.Get(); f != nil {
			return view{f.files, st.tray.draftBox.editorEpoch}
		}
		return view{}
	}, func(v, _ view) {
		if !b.current() || v.files == nil {
			return
		}
		// Every row in an incoming view predates its first label. While it
		// stays visible, only completed frames advance the baseline.
		var seen uint64
		advance := func() {
			if !b.current() {
				return
			}
			seen = v.files.Version()
			st.att.fileBaseline = max(st.att.fileBaseline, latestAdmission(v.files))
		}
		advance()
		ui.AfterFrame(func() {
			if b.current() && seen != v.files.Version() {
				advance()
			}
		})
	})
}

func latestAdmission(files *dropzone.State) uint64 {
	var newest uint64
	files.ForEach(func(file dropzone.ItemSummary) bool {
		item, _ := dropzonecore.CaptureHistoryItem(files, file.ID)
		newest = max(newest, item.Entry.Added)
		return true
	})
	return newest
}

func (b *composerBinding) syncAttachments(f *composerFrame) {
	c := ui.Current()
	state, o, files, viewer := b.state, f.o, f.files, f.viewer
	if o.readOnly || o.disabled {
		state.att.dragActive, state.att.fileRefDragActive = false, false
	}
	prevActive := state.orch.activeFiles
	// Check admission while the outgoing binding still owns its source.
	keepHidden := files == nil && state.ownsDisabledFiles(o.Attachments.Files, prevActive, state.tray.draftBox.detachedFiles)
	if state.orch.activeFiles != files {
		if state.releaseFileSource() && b.fileConfig != 0 {
			b.fileConfig = dropzonecore.ConfigVersion(prevActive)
		}
		state.orch.activeFiles = files
	}
	if files != nil {
		state.orch.mountedFiles = o.Attachments.Files
	} else if keepHidden {
		state.orch.mountedFiles = o.Attachments.Files
		state.tray.draftBox.detachedFiles = false
		// Keep the same ownership snapshot across hide and unmount. A
		// hidden host may still install an unrelated selection.
		owner := state.orch.mountedFiles
		if owner == state.orch.checkoutFileStash.files {
			state.tray.draftBox.fileEpoch = owner.Epoch()
		}
	} else {
		state.orch.mountedFiles = nil
	}
	state.att.onAttachmentsChange = o.Attachments.OnAttachmentsChange
	if files == nil {
		state.invalidateAttachmentViewer()
		state.att.dragActive = false
		state.ed.pendingFocusID = ""
		if !o.attEnabled {
			prev := state.Text
			state.pruneHiddenFileAnchors()
			state.notifyCurrentTextChange(prev)
		}
		return
	}
	// A newer mount may already own this source during an exit animation.
	if b.fileConfig != 0 && b.fileConfig != dropzonecore.ConfigVersion(files) {
		return
	}
	state.bindCheckoutFiles(files)
	prevText := state.Text
	state.bindFileSelection(files)
	prunedBeforeDrain := state.Text != prevText
	state.att.detachedRules = f.rules
	dz := o.Attachments.Dropzone
	rules := f.rules
	rules.OnUpload = dz.OnUpload
	rules.OnRemove = dz.OnRemove
	if dz.OnChange != nil || o.Attachments.OnAttachmentsChange != nil {
		source := o.Attachments.Files
		current := func() *AttachmentOptions {
			if !b.current() || state.orch.activeFiles != files {
				return nil
			}
			live := &b.o.Attachments
			if !readers.PeekBool(live.Enabled) || live.Files != source {
				return nil
			}
			return live
		}
		rules.OnChange = func(items []dropzone.ItemSummary) {
			transfer := state.transferringSelection(files)
			slotTransfer := transfer && state.att.switchingSlot
			if transfer {
				state.att.transferring = nil
				state.adoptTransferredSelection(files)
			}
			if live := current(); live != nil && live.Dropzone.OnChange != nil {
				live.Dropzone.OnChange(items)
			}
			if live := current(); live != nil && live.OnAttachmentsChange != nil && !slotTransfer {
				live.OnAttachmentsChange()
			}
		}
	}
	files.Configure(rules)
	if state.att.draftDone == nil {
		state.att.draftDone = make(chan struct{})
	}
	b.fileConfig = dropzonecore.ConfigVersion(files)
	state.bindPreparation(files)
	if prunedBeforeDrain && b.current() && !state.closed {
		state.notifyCurrentTextChange(prevText)
	}
	if !b.current() || state.closed || state.orch.activeFiles != files {
		return
	}
	delivered := files.DrainAsync()

	if b.current() && state.orch.activeFiles == files {
		if delivered {
			// A single-file delivery can advance the epoch during this refresh.
			// Retire the old selection before recording the new file IDs.
			prevAfterDrain := state.Text
			state.bindFileSelection(files)
			if b.current() && !state.closed {
				state.notifyCurrentTextChange(prevAfterDrain)
			}
			if !b.current() || state.closed || state.orch.activeFiles != files {
				return
			}
		}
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
				found := false
				for _, att := range state.att.draftAttachments {
					if att.ID == state.att.viewerDraftID && att.Kind == "image" {
						found = true
						break
					}
				}
				stale = stale || !found
			}
			if stale {
				state.invalidateAttachmentViewer()
			}
		}
	}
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

func handleEditorPaste(
	pasted string,
	state *State,
	o resolvedOptions,
	selStart, selEnd int,
	pasteFiles func(resolvedOptions, int, int) bool,
) bool {
	if !o.attEnabled || o.disabled || o.readOnly {
		return false
	}
	if pasteFiles(o, selStart, selEnd) {
		return true
	}
	if shouldCollapseLongPaste(pasted, o.Attachments, o.attDisableLongPaste) {
		snip := state.AddPastedSnippet(pasted)
		if o.attInlineAnchors && snip.ID != "" {
			queuePendingTextAnchor(state, snip.ID, "paste", snip.Preview, selStart, selEnd)
		}
		if o.Attachments.OnAttachmentsChange != nil {
			o.Attachments.OnAttachmentsChange()
		}
		return true
	}
	return false
}

func renderAttachmentErrorRow(state *State, files *dropzone.State, o resolvedOptions, tok theme.Tokens) {
	if !o.attEnabled || files == nil {
		return
	}
	errMsg := files.Error()
	if errMsg == "" {
		return
	}
	dangerText := tok.Status.Danger.Text
	captionSize := tok.Typography.Caption
	disabled := o.disabled
	ui.Row().Key(state.key("attachment-error")).Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(6), style.Padding(2, 4, 2, 4)).Role(ui.RoleAlert).Children(func() {
		ui.Icon(icons.CircleAlert()).Style(style.Width(13), style.Height(13), style.TextColor(dangerText), style.NoShrink(true)).AccessHidden(true)
		ui.Text(errMsg).Style(style.Grow(1), style.MinWidth(0), style.FontSize(captionSize), style.LineHeight(1.35), style.TextColor(dangerText))

		dismissLabel := i18n.Text("composerAttachmentDismissError", nil)
		btn := button.IconButton(dismissLabel, icons.X(), button.Style{
			Size:    button.Mini,
			Variant: button.Quiet,
			Pill:    true,
		}).Disabled(disabled)
		mount.BindGuardedClick(btn, func() bool {
			return !disabled && state.canInteract != nil && state.canInteract()
		}, func() {
			files.ClearError()
			state.ed.pendingFocusEditor = true
		})
	})
}

func renderPreparingAttachmentChip(tok theme.Tokens, palette composerPalette, reduced bool) ui.Element {
	label := composerText("composerAttachmentPreparing", nil)

	return ui.Row().
		Style(style.Height(compactDockChipHeight), style.NoShrink(true), style.Padding(0, 6), style.Gap(4),
			style.Align(style.Center), style.Radius(tok.Radius.Control), style.Background(palette.chipBg),
			style.BorderWidth(1), style.BorderColor(palette.chipBorder)).
		Role(ui.RoleStatus).Label(label).Children(func() {
		renderSpin := func() {
			muted := tok.Text.Muted
			spinner.Spinner(spinner.Options{Size: spinner.XSmall, Color: func() style.Color { return muted }}).AccessHidden(true)
		}
		if reduced {
			theme.WithReducedMotion(readers.FlagOf(prop.True), renderSpin).Style(style.NoShrink(true))
		} else {
			renderSpin()
		}
		ui.Text(label).Style(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted), style.SingleLine(true)).AccessHidden(true)
	})
}

func renderDockImageGlyph(tok theme.Tokens, thumb *ui.Bitmap, iconColor style.Color) {
	if thumb == nil {
		ui.Icon(icons.Image()).Style(style.Width(13), style.Height(13), style.TextColor(iconColor), style.NoShrink(true)).AccessHidden(true)
		return
	}
	ui.Image(thumb).Fit(ui.Cover).Style(style.Width(16), style.Height(16), style.Radius(tok.Radius.Small), style.Overflow(style.Clip), style.NoShrink(true)).AccessHidden(true)
}

func openAttachmentImage(state *State, files *dropzone.State, viewer *imageviewer.State, item dropzone.ItemSummary, handle *imageviewer.Trigger, draftID string) {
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

func attachmentTip(token, label string) string {
	if token == "" {
		return label
	}
	if label == "" {
		return token
	}
	return token + " · " + label
}

func fileTip(token string, item dropzone.ItemSummary) string {
	tip := attachmentTip(token, item.Name)
	if item.Size > 0 {
		tip += " · " + dropzone.FormatFileSize(item.Size)
	}
	return tip
}

func renderDockFile(state *State, files *dropzone.State, viewer *imageviewer.State, progress ui.Reader[map[string]float32], item dropzone.ItemSummary, image bool, chipOrder []string, chipIndex int, armed bool, o resolvedOptions, tok theme.Tokens, palette composerPalette) ui.Element {
	chipText := item.Name
	anchor := state.att.attachmentAnchors[item.ID]
	if anchor.Badge != "" {
		if image {
			chipText = anchor.Badge
		} else {
			chipText = anchor.Badge + " · " + item.Name
		}
	}
	spec := dockChip{text: chipText, tooltip: readers.Fixed(fileTip(anchor.Token, item))}
	if armed {
		spec.bg = tok.Status.Danger.Surface
		spec.border = tok.Status.Danger.Border
		spec.fg = tok.Status.Danger.Text
	}

	icon, iconColor := attachmentFileIcon(item), tok.Text.Muted
	if item.Category == dropzone.CategoryCode {
		iconColor = palette.mention.Text
	}
	mutable := !o.disabled && !o.readOnly
	epoch := ui.Untrack(func() uint64 { return files.Epoch() })
	current := func() bool {
		return state.orch.activeFiles == files && files.Epoch() == epoch && files.HasItem(item.ID) &&
			state.acceptsInsertion() && readers.PeekBool(o.Attachments.Enabled)
	}
	switch item.Status {
	case dropzone.StatusUploading:
		spec.status = func() string {
			return fmt.Sprintf("%d%%", int(math.Round(float64(max(0, min(100, progress.Get()[item.ID]))))))
		}
	case dropzone.StatusFailed:
		spec.failed = true
		spec.bg = tok.Status.Danger.Surface
		spec.border = tok.Status.Danger.Border
		spec.fg = tok.Status.Danger.Text
		iconColor = tok.Status.Danger.Text
		reason := prop.Str(item.Error)
		if reason == nil {
			reason = composerText("dropzoneFailedDefault", nil)
		}
		spec.tooltip = composerDetail(spec.tooltip, reason)
		if mutable && item.Retryable && o.Attachments.Dropzone.OnUpload != nil {
			spec.retryLabel = composerText("composerAttachmentRetry", map[string]any{"name": item.Name})
			spec.retry = func() {
				if current() {
					files.Retry(item.ID)
				}
			}
		}
	}
	imageInk := tok.Action.InlineText
	spec.glyph = func() {
		if image {
			renderDockImageGlyph(tok, item.Thumbnail, imageInk)
		} else {
			ui.Icon(icon).Style(style.Width(13), style.Height(13), style.TextColor(iconColor), style.NoShrink(true)).AccessHidden(true)
		}
	}
	if !o.disabled && viewer != nil && item.Thumbnail != nil {
		spec.label = composerText("composerAttachmentInspectImage", map[string]any{"name": item.Name})
		spec.cursor = style.CursorZoomIn
		spec.bodyAction = func(handle *imageviewer.Trigger) { openAttachmentImage(state, files, viewer, item, handle, "") }
	}
	if mutable {
		spec.removeLabel = composerText("composerAttachmentRemove", map[string]any{"name": item.Name})
		spec.remove = func(keyboard bool) bool {
			if !current() {
				return false
			}
			prevText := state.Text
			if state.att.viewerFiles == files && state.att.viewerRequest.Origin.Item == item.ID {
				state.invalidateAttachmentViewer()
			}
			state.editAttachment(item.ID, "")
			delete(state.att.knownFileIDs, item.ID)
			if keyboard {
				schedulePostRemoveFocus(state, chipOrder, chipIndex)
			}
			var removed bool
			state.notifyAttachmentEdit(prevText, func() { removed = files.Remove(item.ID) })
			return removed
		}
	}
	return renderDockChip(state, "file-"+keyPart(item.ID), tok, palette, spec)
}

func attachmentFileIcon(it dropzone.ItemSummary) *ui.SVG {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(it.Name), "."))
	if ext == "csv" || ext == "tsv" || ext == "xls" || ext == "xlsx" {
		return icons.FileSpreadsheet()
	}
	return dropzone.FileIcon(it.Name, it.MIMEType)
}

func renderCardDropVeil(state *State, o resolvedOptions, tok theme.Tokens, palette composerPalette, reduced bool) {
	fileDrop := o.attEnabled && state.att.dragActive
	refDrop := state.att.fileRefDragActive
	if !fileDrop && !refDrop {
		return
	}
	dropLabel := prop.ReadText(o.Attachments.DropLabel)
	dropIcon := icons.Upload()
	if refDrop && !fileDrop {
		dropLabel = i18n.Text("composerDropFileRefs", nil)
		dropIcon = icons.AtSign()
	} else if dropLabel == "" {
		dropLabel = i18n.Text("composerDropFiles", nil)
	}

	veil := ui.Column().
		Key("card-drop-veil").
		Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0),
			style.Padding(10, 14), style.Radius(tok.Radius.Panel), style.Background(palette.dropVeilBg),
			style.Align(style.Center), style.Justify(style.Start)).IgnoreInput(true).
		AccessHidden(true)
	if !reduced {
		alpha := animateEntry(0, 1, ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut})
		veil.Style(style.Opacity(alpha.Get))
	}
	dashPath := new(ui.Path)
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
		ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Padding(7, 14), style.Radius(theme.RadiusPill), style.Background(dropPillBg), style.BorderWidth(1), style.BorderColor(selectionBorder)).
			Children(func() {
				ui.Icon(dropIcon).Style(style.Width(15), style.Height(15), style.TextColor(dropAccent), style.NoShrink(true))
				ui.Text(dropLabel).Style(style.FontSize(labelSize), style.FontWeight(600), style.TextColor(textPrimary), style.SingleLine(true))
			})
	})
}

func strokeRoundedDashed(pt *ui.Painter, path *ui.Path, r ui.Rect, rad, width float32, color style.Color) {
	if seg := dashpath.RoundedRect(path, r, rad, dropVeilDashPeriod, ui.RoundCap); seg > 0 {
		path.Dash(0, seg, seg)
		pt.StrokePath(path, width, color)
	}
}

// Each asynchronous input owns its original selection. An unrelated file
// addition cannot consume this placement while preparation is in flight.
func (b *composerBinding) enqueueAttachments(files *dropzone.State, start, end int, enqueue func(dropzone.BatchOptions) bool) {
	st := b.state
	req := pendingFileAnchor{startRune: start, endRune: end, textAtPaste: st.Text, editSequence: st.att.editSequence}
	done := st.att.draftDone
	current := func() bool {
		return done != nil && st.att.draftDone == done && !st.closed && st.orch.activeFiles == files && done == dropzonecore.ActiveDraft(files)
	}
	o := dropzone.BatchOptions{Done: done, Valid: current}
	if readers.PeekBool(b.o.Attachments.InlineAnchors) {
		o.OnApplied = func(rows []dropzone.ItemSummary) {
			// Delivery is ordered. Any earlier batches without a receipt were canceled.
			if i := slices.Index(st.att.pendingFileAnchors, &req); i >= 0 {
				st.att.pendingFileAnchors = slices.Delete(st.att.pendingFileAnchors, 0, i+1)
			}
			if len(rows) == 0 || !current() || st.mountedOptions == nil || !readers.PeekBool(st.mountedOptions.Attachments.InlineAnchors) {
				return
			}
			before := len(st.att.pendingTextAnchors)
			for _, item := range rows {
				if files.HasItem(item.ID) {
					st.att.pendingTextAnchors = append(st.att.pendingTextAnchors, fileAnchorRequest(item, req, files))
				}
			}
			// Publish placements together after all ready batches drain.
			if len(st.att.pendingTextAnchors) > before {
				st.deferAnchors()
			}
		}
	}
	if enqueue(o) && o.OnApplied != nil {
		st.att.pendingFileAnchors = append(st.att.pendingFileAnchors, &req)
	}
}

func (b *composerBinding) pasteAttachments(c *ui.Context, files *dropzone.State, start, end int) bool {
	if files == nil || !files.HasClipboardAttachment(c, false) {
		return false
	}
	var result dropzone.PasteOutcome
	b.enqueueAttachments(files, start, end, func(o dropzone.BatchOptions) bool {
		result = files.PasteClipboard(c, false, o)
		return result == dropzone.PasteAdmitted
	})
	return result != dropzone.PasteNone
}

func handleDrops(card ui.Element, b *composerBinding, over *ui.Signal[bool]) {
	c := ui.Current()
	canEdit := func() bool { return b.enabled() && !readers.PeekBool(b.o.ReadOnly) }
	card.OnFileDragOver(func(over bool) {
		st := b.state
		st.att.dragActive = over && canEdit() && readers.PeekBool(b.o.Attachments.Enabled)
		st.Refresh()
	})
	card.OnFileDrop(func(paths []string) {
		st := b.state
		st.att.dragActive = false
		defer st.Refresh()
		if !canEdit() {
			return
		}
		o := b.o
		files := resolveAttachmentFiles(st, o.Attachments, readers.PeekBool(o.Attachments.Enabled))
		if files == nil {
			return
		}
		start, end := st.TextSelection()
		b.enqueueAttachments(files, start, end, func(o dropzone.BatchOptions) bool {
			return files.EnqueuePaths(c, paths, o)
		})
	})

	pasteHeld := ui.NewSignal(false).OwnedWrite()
	pasteAtSelection := func() bool {
		st := b.state
		if !canEdit() || c.FocusTakesText() {
			return false
		}
		o := b.o
		files := resolveAttachmentFiles(st, o.Attachments, readers.PeekBool(o.Attachments.Enabled))
		start, end := st.TextSelection()
		if b.pasteAttachments(c, files, start, end) {
			st.Refresh()
			return true
		}
		return false
	}
	card.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods == ui.Cmd && ev.Key == ui.KeyV {
			if !ev.Repeat {
				pasteHeld.Set(pasteAtSelection())
			}
			return pasteHeld.Peek()
		}
		return false
	})
	armed := ui.NewSignal(false).OwnedWrite()
	ui.Show(func() bool {
		f := b.frame.Get()
		return armed.Get() || pasteHeld.Get() || card.FocusWithin() ||
			(over.Get() && f != nil && f.o.attEnabled && !f.o.disabled && !f.o.readOnly)
	}, func() {
		type pasteChord struct{ held, command bool }
		var next, prev pasteChord
		readers.Watch(func() bool {
			held := c.KeyDown(ui.KeyV)
			next = pasteChord{held, held && c.Modifiers() == ui.Cmd}
			return next == prev
		}, func() {
			prev = next
			if !next.held {
				armed.Set(false)
				pasteHeld.Set(false)
				return
			}
			if !next.command || armed.Peek() || pasteHeld.Peek() {
				return
			}
			if !over.Peek() || ui.Untrack(card.FocusWithin) || !canEdit() || c.FocusTakesText() {
				return
			}
			o := b.o
			if !readers.PeekBool(o.Attachments.Enabled) {
				return
			}
			files := resolveAttachmentFiles(b.state, o.Attachments, true)
			if files == nil || !files.HasClipboardAttachment(c, false) {
				return
			}
			// URI lists can contain only web links. Leave those to the host.
			cb := c.Clipboard()
			formats := cb.Formats()
			if slices.Contains(formats, transfer.PNG) && !slices.Contains(formats, transfer.Text) {
				armed.Set(true)
				return
			}
			paths, err := cb.Data(transfer.FileList, transfer.URIList).Files()
			armed.Set(err == nil && len(paths) > 0)
		})
	})
	ui.Show(armed, func() {
		ui.Shortcut(ui.Cmd, ui.KeyV, func() {
			if !c.ShortcutRepeated() {
				pasteAtSelection()
			}
		})
	})
	handleTreeDrop(card, b, canEdit)
}
