package dropzone

import (
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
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
	items        []Item
	itemsGen     uint64
	thumbnails   thumbnailSelection
	cancels      map[string]func()
	retiring     []map[string]func() // Detached upload IDs reserved across nested replacements.
	rules        Rules
	nextID       uint64
	epoch        uint64
	nextEpoch    uint64
	stashed      map[uint64]*stashedSelection
	inputGen     uint64 // Explicit replacements supersede both queued input and preparation.
	nextStashID  uint64
	errText      string
	announcement string
	announceSeq  uint64
	shakeSeq     uint64
	closed       bool

	// Focus restoration intent consumed on the next UI frame when focus was inside the control.
	pendingFocusID     string
	pendingFocusPrompt bool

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
	if s == nil || s.closed {
		return
	}
	s.rules = rules
}

// Sync updates State rules, upload hooks, and locale from c and o, then drains
// any ready FIFO background preparation batches onto the UI thread without rendering View.
// Headless hosts call Sync once per frame before reading items or rendering custom chrome.
func (s *State) Sync(c *ui.Context, o Options) bool {
	if s == nil || s.closed {
		return false
	}
	var locale string
	if c != nil {
		locale = c.Locale()
	}
	if locale == "" {
		locale = "zh-Hans"
	}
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
	return s.epoch
}

// Error returns the current dropzone-level refusal message (type mismatch, count limit, or picker boundary).
func (s *State) Error() string {
	if s == nil {
		return ""
	}
	return s.errText
}

// ErrorSeq returns a monotonically increasing sequence number that advances each time
// a non-empty dropzone-level error is recorded, allowing headless hosts to trigger error cues
// even when consecutive refusals share identical text.
func (s *State) ErrorSeq() uint64 {
	if s == nil {
		return 0
	}
	return s.shakeSeq
}

// SetError sets a dropzone-level error banner and triggers the refusal cue when non-empty.
func (s *State) SetError(message string) {
	if s == nil || s.closed {
		return
	}
	trimmed := strings.TrimSpace(message)
	s.errText = trimmed
	if trimmed != "" {
		s.shakeSeq++
	}
}

// ClearError clears any dropzone-level refusal banner.
func (s *State) ClearError() {
	if s != nil {
		s.errText = ""
	}
}

// SetItemError updates the failure message of an existing StatusFailed item
// without resetting selection state, thumbnails, or active upload attempts.
func (s *State) SetItemError(id, reason string) bool {
	if s == nil || s.closed || id == "" {
		return false
	}
	idx := s.indexOf(id)
	if idx < 0 || s.items[idx].Status != StatusFailed {
		return false
	}
	msg := strings.TrimSpace(reason)
	if msg == "" {
		msg = s.msg("dropzoneFailedDefault", nil)
	}
	s.items[idx].Error = msg
	return true
}

// Announcement returns the latest polite assistive status message.
func (s *State) Announcement() string {
	if s == nil {
		return ""
	}
	return s.announcement
}

// AnnounceSeq returns a monotonically increasing sequence number that advances each time
// a non-empty polite announcement is recorded, allowing headless hosts to emit c.Announce
// even when consecutive announcements share identical text.
func (s *State) AnnounceSeq() uint64 {
	if s == nil {
		return 0
	}
	return s.announceSeq
}

// OwnedThumbnailCount returns the number of decoded preview bitmaps currently retained by State.
func (s *State) OwnedThumbnailCount() int {
	if s == nil {
		return 0
	}
	total := s.thumbnails.owned
	for _, st := range s.stashed {
		total += st.thumbnails.owned
	}
	return total
}

// Remove removes only the item with id from the current selection.
// It cancels any in-flight upload for that item and releases its owned preview bitmap,
// without deleting local files or host-persisted records.
func (s *State) Remove(id string) bool {
	if s == nil || s.closed || id == "" {
		return false
	}
	idx := s.indexOf(id)
	if idx < 0 {
		return false
	}
	removed := s.items[idx]
	onRemove := s.rules.OnRemove
	cancel := s.cancels[id]
	delete(s.cancels, id)
	s.removeThumbnail(removed.Thumbnail)

	neighborID := ""
	if idx+1 < len(s.items) {
		neighborID = s.items[idx+1].ID
	} else if idx-1 >= 0 {
		neighborID = s.items[idx-1].ID
	}

	s.items = slices.Delete(s.items, idx, idx+1)
	s.itemsGen++
	s.errText = ""
	s.setAnnouncement(s.msg("dropzoneAnnounceRemoved", map[string]any{"name": removed.Name}))
	if neighborID != "" {
		s.pendingFocusID = neighborID
		s.pendingFocusPrompt = false
	} else {
		s.pendingFocusID = ""
		s.pendingFocusPrompt = true
	}

	// A cancellation callback can deliver a receipt synchronously. Detach the
	// row first so the attempt is already inactive when the host sees it.
	if cancel != nil {
		cancel()
	}
	s.notifyChange()
	if onRemove != nil {
		onRemove(cloneItem(removed))
	}
	return true
}

// Replace directly overwrites the current attachment selection with items.
// Explicit replacement cancels superseded uploads, releases owned
// preview bitmaps, clears validation errors, and never concatenates or prompts for confirmation.
func (s *State) Replace(items []Item) {
	if s == nil || s.closed {
		return
	}
	s.advanceEpoch()
	s.cancelPreparation()
	s.errText = ""
	s.pendingFocusID = ""
	s.pendingFocusPrompt = false
	oldCancels := s.detachUploads()
	if len(oldCancels) > 0 {
		s.retiring = append(s.retiring, oldCancels)
		defer func() {
			s.retiring = slices.Delete(s.retiring, len(s.retiring)-1, len(s.retiring))
		}()
	}
	s.setNormalizedItems(items)
	cancelUploads(oldCancels)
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
	if s == nil || s.closed {
		return
	}
	s.closed = true
	s.advanceEpoch()
	s.cancelPreparation()
	s.thumbnails.retire(nil)
	s.items = nil
	s.itemsGen++
	s.rules = Rules{}
	cancelUploads(s.detachUploads())
	s.discardAllStashed()
}

func (s *State) setAnnouncement(msg string) {
	s.announcement = msg
	if msg != "" {
		s.announceSeq++
	}
}

func (s *State) effectiveMaxFiles() int {
	if s.rules.SingleFile {
		return 1
	}
	if s.rules.MaxFiles <= 0 {
		return 5
	}
	return s.rules.MaxFiles
}

func (s *State) effectiveLocale() string {
	if s.rules.Locale == "" {
		return "zh-Hans"
	}
	return s.rules.Locale
}

func (s *State) indexOf(id string) int {
	for i := range s.items {
		if s.items[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *State) notifyChange() {
	if s.rules.OnChange != nil {
		s.rules.OnChange(s.Summaries())
	}
}

func (s *State) msg(key string, args map[string]any) string {
	return i18n.Catalog.Format(s.effectiveLocale(), key, args)
}
