package dropzone

import (
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

// Rules configures validation and upload hooks synced with State.
// In multi-file mode, MaxFiles caps selection size and defaults to 5 when
// zero or negative. MaxSize caps individual file size in bytes when positive.
// Zero and negative MaxSize values disable that limit.
type Rules struct {
	Accept     string
	SingleFile bool
	MaxFiles   int
	MaxSize    int64
	Locale     string
	OnUpload   UploadHandler
	// OnChange runs when the selection list changes or an upload attempt starts, completes, or fails.
	// It receives detached metadata without file bytes. Intermediate SetProgress ticks are silent.
	OnChange func([]ItemSummary)
	OnRemove func(Item)
}

// State owns the local selection, validation feedback, preview bitmap lifetimes,
// and in-flight upload attempt tokens for one FileDropzone instance.
// The zero value is ready for use. Retain one State per component instance on
// its owning window and call Close when disposed.
type State struct {
	core     dropzonecore.Store[*ui.Bitmap, thumbnailSelection]
	rules    Rules
	inputGen uint64 // Explicit replacements supersede both queued input and preparation.

	// Background file/image preparation queue draining onto the UI thread.
	asyncDraining bool // UI-thread only, including calls from host callbacks.
	asyncMu       sync.Mutex
	asyncCond     *sync.Cond
	asyncInFlight int
	asyncBatches  []*asyncPreparedBatch // Admission order, including batches still preparing.
	asyncCancel   chan struct{}
}

// NewState returns a pointer to a zero-value State ready for use.
func NewState() *State {
	return &State{}
}

// NewStateWithItems creates a FileDropzone state seeded with initial items.
// Initial items render immediately in place without playing arrival animations.
func NewStateWithItems(initial []Item) *State {
	s := NewState()
	s.setNormalizedItems(initial)
	return s
}

// Configure updates validation, locale, and host callbacks used by imperative State mutations.
// Dropzone calls Configure automatically on each render pass with its current Options.
func (s *State) Configure(rules Rules) {
	if s == nil || s.core.Closed() {
		return
	}
	s.rules = rules
}

// Sync updates State rules, upload hooks, and locale from c and o, then drains
// any ready FIFO background preparation batches onto the UI thread without rendering View.
// Headless hosts call Sync once per frame before reading items or rendering custom chrome.
func (s *State) Sync(c *ui.Context, o Options) bool {
	if s == nil || s.core.Closed() {
		return false
	}
	locale := i18n.ResolveLocale(c)
	s.Configure(Rules{
		Accept:     o.Accept,
		SingleFile: o.SingleFile,
		MaxFiles:   o.MaxFiles,
		MaxSize:    o.MaxSize,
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
	return s.core.Epoch()
}

// Error returns the current dropzone-level refusal message (type mismatch, count limit, or picker boundary).
func (s *State) Error() string {
	if s == nil {
		return ""
	}
	return s.core.Error()
}

// ErrorSeq returns a monotonically increasing sequence number that advances each time
// a non-empty dropzone-level error is recorded, allowing headless hosts to trigger error cues
// even when consecutive refusals share identical text.
func (s *State) ErrorSeq() uint64 {
	if s == nil {
		return 0
	}
	return s.core.ErrorSeq()
}

// SetError sets a dropzone-level error banner and triggers the refusal cue when non-empty.
func (s *State) SetError(message string) {
	if s == nil {
		return
	}
	s.core.SetError(message)
}

// ClearError clears any dropzone-level refusal banner.
func (s *State) ClearError() {
	if s != nil {
		s.core.ClearError()
	}
}

// SetItemError updates the failure message of an existing StatusFailed item
// without resetting selection state, thumbnails, or active upload attempts.
func (s *State) SetItemError(id, reason string) bool {
	if s == nil {
		return false
	}
	return s.core.SetItemError(id, reason, s.msg("dropzoneFailedDefault", nil))
}

// Announcement returns the latest polite assistive status message.
func (s *State) Announcement() string {
	if s == nil {
		return ""
	}
	return s.core.Announcement()
}

// AnnounceSeq returns a monotonically increasing sequence number that advances each time
// a non-empty polite announcement is recorded, allowing headless hosts to emit c.Announce
// even when consecutive announcements share identical text.
func (s *State) AnnounceSeq() uint64 {
	if s == nil {
		return 0
	}
	return s.core.AnnounceSeq()
}

// OwnedThumbnailCount returns the number of decoded preview bitmaps currently retained by State.
func (s *State) OwnedThumbnailCount() int {
	if s == nil {
		return 0
	}
	total := s.core.Aux().owned
	s.core.ForEachStashedAux(func(aux *thumbnailSelection) {
		total += aux.owned
	})
	return total
}

// Remove removes only the item with id from the current selection.
// It cancels any in-flight upload for that item and releases its owned preview bitmap,
// without deleting local files or host-persisted records.
func (s *State) Remove(id string) bool {
	if s == nil {
		return false
	}
	onRemove := s.rules.OnRemove
	removed, cancel, ok := s.core.Remove(id)
	if !ok {
		return false
	}
	s.removeThumbnail(removed.Preview)
	s.setAnnouncement(s.msg("dropzoneAnnounceRemoved", map[string]any{"name": removed.Name}))

	// A cancellation callback can deliver a receipt synchronously. Detach the
	// row first so the attempt is already inactive when the host sees it.
	if cancel != nil {
		cancel()
	}
	s.notifyChange()
	if onRemove != nil {
		onRemove(itemFromEntry(removed.Clone()))
	}
	return true
}

// Replace directly overwrites the current attachment selection with items.
// Explicit replacement cancels superseded uploads, releases owned
// preview bitmaps, clears validation errors, and never concatenates or prompts for confirmation.
func (s *State) Replace(items []Item) {
	if s == nil || s.core.Closed() {
		return
	}
	oldCancels, finish := s.core.BeginReplace()
	defer finish()
	s.cancelPreparation()
	s.setNormalizedItems(items)
	dropzonecore.CancelUploads(oldCancels)
	s.notifyChange()
}

// Clear directly empties the current attachment selection, canceling active uploads
// and releasing owned preview bitmaps without confirmation or host deletion.
func (s *State) Clear() {
	s.Replace(nil)
}

// Close cancels queued preparation and uploads and releases owned previews in
// both the live selection and all stashed selections.
// An already running OS read or image decode may finish, but its result is
// discarded and no subsequent file in that batch is prepared.
func (s *State) Close() {
	if s == nil || !s.core.MarkClosed() {
		return
	}
	s.cancelPreparation()
	liveThumbs := s.core.TakeAux()
	liveThumbs.retire(nil)
	s.core.ClearItems()
	s.rules = Rules{}
	dropzonecore.CancelUploads(s.core.DetachUploads())
	s.discardAllStashed()
}

func (s *State) setAnnouncement(msg string) {
	s.core.SetAnnouncement(msg)
}

func (s *State) effectiveMaxFiles() int {
	return dropzonecore.EffectiveMaxFiles(s.rules.SingleFile, s.rules.MaxFiles)
}

func (s *State) effectiveLocale() string {
	return i18n.NormalizeLocale(s.rules.Locale)
}

func (s *State) notifyChange() {
	if s.rules.OnChange != nil {
		s.rules.OnChange(s.Summaries())
	}
}

func (s *State) msg(key string, args map[string]any) string {
	return i18n.Catalog.Format(s.effectiveLocale(), key, args)
}
