package dropzone

import (
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Rules configures validation and upload hooks synced with State.
// In multi-file mode, MaxFiles caps selection size and defaults to 5 when
// zero or negative. MaxSize caps individual file size in bytes when positive.
// Zero and negative MaxSize values disable that limit.
type Rules struct {
	// Accept restricts accepted file extensions and media types (for example, ".pdf,image/*").
	Accept string
	// SingleFile limits the selection to one file, replacing any existing item on new input.
	SingleFile bool
	// MaxFiles caps multi-file selection count; zero or negative values default to 5.
	MaxFiles int
	// MaxSize caps individual file size in bytes when positive; zero or negative values disable the limit.
	MaxSize int64
	// Locale optionally overrides the active locale used for validation and status messages.
	Locale string
	// OnUpload starts host-owned upload execution for newly added or retried items.
	OnUpload UploadHandler
	// OnChange runs when the selection list changes or an upload attempt starts, completes, or fails.
	// It receives detached metadata without file bytes. Intermediate SetProgress ticks are silent.
	OnChange func([]ItemSummary)
	// OnRemove runs after an item is removed via State.Remove or a row remove action.
	OnRemove func(Item)
}

// State owns the local selection, validation feedback, preview bitmap lifetimes,
// and in-flight upload attempt tokens for one FileDropzone instance.
// The zero value is ready for use. State is single-UI-owner: retain one State
// per component instance on its owning window and invoke selection mutations and
// reactive readers on the UI thread (or single-threaded headlessly). Off-UI-thread
// file reading and image decoding use PreparePaths/PreparePNGBytes or the bounded
// EnqueuePaths/EnqueuePNGBytes preparation queue, which posts ready batches back
// to the UI thread via c.Post. Call Close when disposed.
type State struct {
	core          dropzonecore.Store
	thumbs        thumbnailSelection
	rules         Rules
	draft         <-chan struct{}
	actor         func() (owner any, enabled bool)
	owner         any // The live selection has one owner even after its last row is removed.
	focusedAction ui.Element
	focusedID     string
	focusedRetry  bool
	bannerKey     string
	bannerArgs    map[string]any
	rowSignals    map[string]*ui.Signal[uint64]
	rev           uint64
	revSig        *ui.Signal[uint64]

	// Background file/image preparation queue draining onto the UI thread.
	actionRevision uint64
	inputRevision  uint64
	asyncDraining  bool // UI-thread only, including calls from host callbacks.
	asyncMu        sync.Mutex
	asyncCond      *sync.Cond
	asyncInFlight  int
	asyncBatches   []*asyncPreparedBatch // Admission order, including batches still preparing.

}

func (s *State) ensureRev() *ui.Signal[uint64] {
	if s.revSig == nil {
		s.revSig = ui.NewSignal(s.rev).OwnedWrite()
	}
	return s.revSig
}

func (s *State) observe() {
	if s == nil {
		return
	}
	_ = s.ensureRev().Get()
}

func (s *State) version() uint64 {
	if s == nil {
		return 0
	}
	return s.ensureRev().Get()
}

func (s *State) bump() {
	if s == nil {
		return
	}
	s.actionRevision++
	s.publish()
}

func (s *State) publish() {
	s.rev++
	if s.revSig != nil {
		s.revSig.Set(s.rev)
	}
}

// Version returns a reactive revision counter that increments on every State
// mutation. Reading Version inside a reactive binding, memo, or watch
// subscribes it to selection, error, progress, announcement, and close changes.
func (s *State) Version() uint64 {
	return s.version()
}

// NewState returns a pointer to a zero-value State ready for use.
func NewState() *State {
	return &State{}
}

// NewStateWithItems creates a FileDropzone state seeded with initial items.
// Initial items render immediately with supplied previews or file icons.
// Interrupted uploads become retryable failures, as in Replace.
func NewStateWithItems(initial []Item) *State {
	s := NewState()
	s.setNormalizedItems(initial, nil)
	return s
}

// Configure updates validation, locale, and host callbacks used by imperative State mutations.
// View keeps these rules in sync while mounted. An externally owned State
// retains its callbacks after unmount until reconfigured or closed.
func (s *State) Configure(rules Rules) {
	if s == nil || s.core.Closed() {
		return
	}
	// Explicit host takeover ends delivery to the bound draft.
	if s.draft != nil {
		dropzonecore.DiscardDraft(s, s.draft)
		s.bindDraft(nil, nil)
	}
	s.configure(rules)
}

func (s *State) configure(rules Rules) {
	if s == nil || s.core.Closed() {
		return
	}
	previous := s.effectiveLocale()
	if old := s.rules; old.Accept != rules.Accept || old.MaxFiles != rules.MaxFiles || old.MaxSize != rules.MaxSize || old.SingleFile != rules.SingleFile || old.Locale != rules.Locale {
		s.actionRevision++
	}
	s.rules = rules
	if s.effectiveLocale() != previous {
		changed := s.translateRows()
		if s.bannerKey != "" && s.core.Error() != "" {
			s.core.TranslateError(s.msg(s.bannerKey, s.bannerArgs))
			changed = true
		}
		if changed {
			s.bump()
		}
	}
}

// Sync updates State rules, upload hooks, and locale from c and o, then drains
// any ready FIFO background preparation batches onto the UI thread without rendering View.
// Headless hosts call Sync with the active window context (or nil headlessly) to keep
// rules synced and drain queued work.
func (s *State) Sync(c *ui.Context, o Options) bool {
	if s == nil || s.core.Closed() {
		return false
	}
	locale := i18n.ResolveLocaleIn(c)
	var maxFiles int
	if o.MaxFiles != nil {
		maxFiles = o.MaxFiles()
	}
	var maxSize int64
	if o.MaxSize != nil {
		maxSize = o.MaxSize()
	}
	s.Configure(Rules{
		Accept:     prop.ReadText(o.Accept),
		SingleFile: prop.ReadBool(o.SingleFile),
		MaxFiles:   maxFiles,
		MaxSize:    maxSize,
		Locale:     locale,
		OnUpload:   o.OnUpload,
		OnChange:   o.OnChange,
		OnRemove:   o.OnRemove,
	})
	return s.drainAsync()
}

// Epoch returns the current selection generation counter.
// Replace, Clear, Close, and successful single-file selections advance Epoch.
func (s *State) Epoch() uint64 {
	if s == nil {
		return 0
	}
	s.observe()
	return s.core.Epoch()
}

// Error returns the current dropzone-level refusal message (type mismatch, count limit, or picker boundary).
func (s *State) Error() string {
	if s == nil {
		return ""
	}
	s.observe()
	return s.core.Error()
}

// ErrorSeq returns a monotonically increasing sequence number that advances each time
// a non-empty dropzone-level error is recorded, allowing headless hosts to trigger error cues
// even when consecutive refusals share identical text.
func (s *State) ErrorSeq() uint64 {
	if s == nil {
		return 0
	}
	s.observe()
	return s.core.ErrorSeq()
}

// SetError sets a dropzone-level error banner and triggers the refusal cue when non-empty.
func (s *State) SetError(message string) {
	if s == nil || s.core.Closed() {
		return
	}
	s.bannerKey, s.bannerArgs = "", nil
	prevErr, prevSeq := s.core.Error(), s.core.ErrorSeq()
	s.core.SetError(message)
	if s.core.Error() != prevErr || s.core.ErrorSeq() != prevSeq {
		s.bump()
	}
}

// ClearError clears any dropzone-level refusal banner.
func (s *State) ClearError() {
	if s == nil || s.core.Closed() {
		return
	}
	s.bannerKey, s.bannerArgs = "", nil
	prevErr := s.core.Error()
	s.core.ClearError()
	if s.core.Error() != prevErr {
		s.bump()
	}
}

// SetItemError updates the failure message of an existing StatusFailed item
// without resetting selection state, thumbnails, or active upload attempts.
func (s *State) SetItemError(id, reason string) bool {
	if s == nil || s.core.Closed() {
		return false
	}
	ok := s.core.SetItemError(id, reason, s.msg("dropzoneFailedDefault", nil))
	if ok {
		s.bumpRow(id)
	}
	return ok
}

func (s *State) setBuiltinError(key string, args map[string]any) {
	s.SetError(s.msg(key, args))
	s.bannerKey, s.bannerArgs = key, args
}

// Update all built-in messages before the caller publishes one revision.
func (s *State) translateRows() bool {
	changed := false
	items := s.core.LiveItems()
	for i := range items {
		changed = s.translateRow(&items[i]) || changed
	}
	return changed
}

func (s *State) translateRow(it *dropzonecore.Entry) bool {
	if it.ErrorKey == "" {
		return false
	}
	var args map[string]any
	if it.ErrorKey == "dropzoneTooLarge" {
		args = map[string]any{"size": FormatFileSize(it.ErrorLimit)}
	}
	text := s.msg(it.ErrorKey, args)
	if text == it.Error {
		return false
	}
	it.Error = text
	return true
}

func (s *State) bumpRow(id string) {
	s.actionRevision++
	s.publishRow(id)
}

func (s *State) publishRow(id string) {
	s.publish()
	if row := s.rowSignals[id]; row != nil {
		row.Set(s.rev)
	}
}

// Announcement returns the latest polite assistive status message.
func (s *State) Announcement() string {
	if s == nil {
		return ""
	}
	s.observe()
	return s.core.Announcement()
}

// AnnounceSeq returns a monotonically increasing sequence number that advances each time
// a non-empty polite announcement is recorded, allowing headless hosts to emit c.Announce
// even when consecutive announcements share identical text.
func (s *State) AnnounceSeq() uint64 {
	if s == nil {
		return 0
	}
	s.observe()
	return s.core.AnnounceSeq()
}

// OwnedThumbnailCount returns the sum of owned bitmap counts across selections.
// A shared bitmap counts once per selection that manages it.
func (s *State) OwnedThumbnailCount() int {
	if s == nil {
		return 0
	}
	s.observe()
	total := s.thumbs.owned
	s.core.ForEachStashedAux(func(aux any) {
		if t, ok := aux.(*thumbnailSelection); ok && t != nil {
			total += t.owned
		}
	})
	return total
}

// Remove removes only the item with id from the current selection.
// It cancels any in-flight upload for that item and releases its owned preview bitmap,
// without deleting local files or host-persisted records.
func (s *State) Remove(id string) bool {
	if s == nil || s.core.Closed() {
		return false
	}
	onRemove := s.rules.OnRemove
	removed, cancel, ok := s.detachItem(id)
	if !ok {
		return false
	}
	// A cancellation callback can deliver a receipt synchronously. Detach the
	// row first so the attempt is already inactive when the host sees it.
	s.bump()
	if cancel != nil {
		cancel()
	}
	s.notifyChange()
	if onRemove != nil {
		onRemove(itemFromEntry(removed.Clone()))
	}
	return true
}

func (s *State) detachItem(id string) (dropzonecore.Entry, func(), bool) {
	removed, cancel, ok := s.core.Remove(id)
	if !ok {
		return removed, nil, false
	}
	s.inputRevision++
	s.discardBatches(func(batch *asyncPreparedBatch) bool { return batch.previewID == id })
	if s.focusedID != id || !ui.Untrack(s.focusedAction.Focused) {
		s.core.TakePendingFocus()
	}
	s.removeThumbnail(entryPreview(removed.Preview))
	s.setAnnouncement(s.msg("dropzoneAnnounceRemoved", map[string]any{"name": removed.Name}))

	return removed, cancel, true
}

// Replace directly overwrites the current attachment selection with items.
// Explicit replacement cancels superseded uploads, releases owned
// preview bitmaps, clears validation errors, and never concatenates or prompts for confirmation.
// Supply Thumbnail to restore a preview without file I/O. Uploading items
// have no active attempt after replacement and become retryable failures.
// Use StashSelection and RestoreSelection to preserve active attempts.
func (s *State) Replace(items []Item) {
	s.replace(items, s.activeOwner(), false)
}

func (s *State) replace(items []Item, draftOwner any, transfer bool) {
	if s == nil || s.core.Closed() {
		return
	}
	oldCancels, finish := s.core.BeginReplace()
	defer finish()
	if transfer {
		s.cancelPreparation()
	} else {
		s.retireSelection()
	}
	s.setNormalizedItems(items, draftOwner)
	s.bump()
	dropzonecore.CancelUploads(oldCancels)
	s.notifyChange()
}

// Clear directly empties the current attachment selection, canceling active uploads
// and releasing owned preview bitmaps without confirmation or host deletion.
func (s *State) Clear() {
	s.Replace(nil)
}

// Closed reports whether Close permanently disposed the state.
// Clear empties the selection but leaves the state open for new files.
func (s *State) Closed() bool {
	if s == nil {
		return false
	}
	s.observe()
	return s.core.Closed()
}

// Close permanently disposes the dropzone state, cancels queued preparation
// and uploads, and releases owned preview bitmaps in both the live selection
// and all stashed selections. A closed State cannot be reused; subsequent
// mutations and mounts are ignored. An already running OS read or image decode
// may finish, but its result is discarded and no subsequent file in that batch
// is prepared. Safe on a nil receiver and idempotent.
func (s *State) Close() {
	if s == nil || !s.core.MarkClosed() {
		return
	}
	s.retireSelection()
	s.thumbs.retire(nil)
	s.core.ClearItems()
	s.rules = Rules{}
	s.bindDraft(nil, nil)
	dropzonecore.CancelUploads(s.core.DetachUploads())
	s.discardAllStashed()
	s.bump()
}

func (s *State) setAnnouncement(msg string) {
	s.core.SetAnnouncement(msg)
}

func (s *State) effectiveLocale() string {
	return i18n.NormalizeLocale(s.rules.Locale)
}

func (s *State) notifyChange() {
	if s.rules.OnChange != nil {
		s.rules.OnChange(s.summariesRaw())
	}
}

func (s *State) msg(key string, args map[string]any) string {
	return i18n.Catalog.Format(s.effectiveLocale(), key, args)
}
