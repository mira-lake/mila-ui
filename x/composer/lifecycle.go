package composer

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
)

func (e *editorState) retireTransient() {
	e.inlinePills.reset()
	e.wasComposing = false

	e.lastDispCaret = -1
	e.pendingFocusID = ""
	e.pendingFocusEditor = false
}

func (e *editorState) close() {
	e.draftRevision++
	e.editorText = ""
	e.lastEditorText = ""
	e.lastText = ""
	e.pillProj = composercore.PillProjection{}
	e.pillProjKey = pillProjCacheKey{}
	e.pillProjValid = false
	e.pillProjRevision++
	e.highlightRangesRev = 0
	e.highlightRangesPal = composerPalette{}
	e.highlightRangesValid = false
	e.highlightRanges = nil
	e.refArchive = nil
	e.pendingHistory = false
	e.hasPendingSel = false
	e.pendingSelStart = 0
	e.pendingSelEnd = 0
	e.lastSelStart = 0
	e.lastSelEnd = 0
	e.shortRefsSeen = false
	e.lastDisableShortRefs = false
	e.shortRefSyncNeeded = false
	e.cachedMetaText = ""
	e.cachedRuneLen = 0
	e.refs = nil
	e.selectedCommand = nil
	e.inlinePills = inlinePillState{}
}

func (c *completionState) resetPopup() {
	c.completionOpen = false
	c.chooserKind = ""
	c.chooserDraft = ""
	c.chooserQuery = ""
	c.chooserAutoFocused = false
	c.completionWasOpen = false
	c.completionDismissed = false
	c.escapedTrigger = triggerPosition{}
	c.lastTrigger = triggerSignature{}
	c.activeIndex = 0
	c.activeItemKey = composercore.ItemKey{}
	c.activeRowManual = false
	c.returnFolder = ""
	c.activeCategory = ""
	c.activeVariants = nil
	c.lastHoveredKey = composercore.ItemKey{}
	c.scrollToActive = false
	c.completionScroll = nil
	c.completionViewportHeight = 0
	c.rankCache.clear()
}

func (c *completionState) retireTransient() {
	c.queryCatalog.keys(nil, c.lastVariants, c.activeVariants)
	c.resetPopup()
}

func (c *completionState) close() {
	c.lastVariants = nil
	c.queryCatalog = queryCatalog{}
}

func (a *attachmentState) retireTransient() {
	a.expandedSnippetID = ""
	a.invalidateViewer()
	a.dragActive = false
	a.fileRefDragActive = false
}

func (a *attachmentState) close() {
	if a.internalFiles != nil {
		a.internalFiles.Close()
		a.internalFiles = nil
	}
	if a.internalViewer != nil {
		a.internalViewer.Dismiss()
		a.internalViewer = nil
	}
	a.pastedSnippets = nil
	a.nextSnippetID = 0
	a.attachmentAnchors = nil
	a.knownFileIDs = nil
	a.knownFilesSynced = false
	a.pendingFileAnchors = nil
	a.pendingTextAnchors = nil
	a.nextImageAnchorSeq = 0
	a.nextFileAnchorSeq = 0
	a.nextPasteAnchorSeq = 0
	a.draftAttachments = nil
	a.draftExcludedIDs = nil
	a.nextDraftAttachSeq = 0
	a.seenDropAnnounceSeq = 0
	a.attachmentResetEpoch++
}

func (t *trayState) retireTransient() {
	t.sendMenuOpen = false
	t.plusMenuOpen = false
	t.focusPin = ""
	t.execState.Dismiss()
	t.dockScopeOpen = false
	t.lastEscapeStopAt = time.Time{}
	t.draftBox.clearPreviewImmediate()
}

func (t *trayState) close() {
	slots := t.draftBox.slots
	t.dockDefaultApplied = false
	t.dockScroll = ui.NewScrollState()
	t.draftBox = draftBoxState{}
	discardSlotStashes(slots)
}

func (o *orchestrationState) closeOverview() {
	o.orchMoreOpen = false
	if o.overviewScroll != nil {
		o.overviewScroll.ScrollTo(0, 0)
	}
}

func (o *orchestrationState) retireTransient() {
	o.closeOverview()
	o.orchSelectedIDs = nil
	o.orchFocusID = ""
	o.orchPreview = orchPreviewState{}
	o.orchRemoval = orchRemovalMotion{}
	o.orchDrag.resetActive()
	o.orchScrollAnchor = orchScrollAnchor{}
	o.orchUserEnqueue = false
	o.orchRevealID = ""
}

func (o *orchestrationState) close() {
	o.checkoutFileStash.discard()
	o.checkoutFiles = nil
	o.checkoutPendingFile = nil
	o.checkoutPendingText = nil
	o.orchestration = composercore.OrchestrationQueue{}
	o.activeFiles = nil
	o.orchScroll = ui.NewScrollState()
	o.overviewScroll = ui.NewScrollState()
}

// detachMount detaches live mount ownership of external attachment containers
// when the composer unmounts, then retires transient UI.
func (s *State) detachMount() {
	if s == nil {
		return
	}
	s.ed.applyLineBounds = nil
	s.ed.hasLineBounds = false
	s.ed.minLines = 0
	s.ed.maxLines = 0
	if files := s.draftFiles(); files != nil && files != s.att.internalFiles {
		s.tray.draftBox.detachedFiles = files.Len() > 0
	}
	s.releaseFileSource()
	s.mountedOptions = nil
	s.ed.editorLines = ui.TextLines{}
	s.retireTransientUI()
	s.comp.syncMentionQuery(completionSession{}, nil)
}

// retireTransientUI releases presentation and input state while retaining the
// draft, active checkout, and queued blocks.
func (s *State) retireTransientUI() {
	s.comp.retireTransient()
	s.tray.retireTransient()
	s.att.retireTransient()
	s.ed.retireTransient()
	s.orch.retireTransient()
}

// Close permanently disposes internally owned attachment and viewer resources
// (canceling pending background preparation jobs and releasing owned thumbnails)
// and clears transient UI state on s, including any image opened by s.
// Close also releases draft-slot and checkout stashes held in caller-owned
// file states; the caller remains responsible for closing those file states.
// A closed State cannot be reused; subsequent mounts and mutations are ignored
// while canonical exported fields remain readable. Safe on a nil receiver and
// idempotent.
func (s *State) Close() {
	if s == nil || s.closed {
		return
	}
	s.closed = true
	s.detachMount()
	s.retirePreparation()
	s.tray.close()
	s.orch.close()
	s.att.close()
	s.ed.close()
	s.comp.close()
	s.queueChanged()
}
