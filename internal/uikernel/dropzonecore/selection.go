package dropzonecore

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
)

// AutoIDPrefix is the prefix used for generated dropzone item IDs.
const AutoIDPrefix = "dz-"

// ParseAutoID extracts the numeric suffix of a generated AutoIDPrefix ID.
func ParseAutoID(id string) (uint64, bool) {
	rest, ok := strings.CutPrefix(id, AutoIDPrefix)
	if !ok || rest == "" {
		return 0, false
	}
	n, err := strconv.ParseUint(rest, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

// Entry represents one selected file occurrence with an opaque UI preview attachment P.
type Entry[P any] struct {
	ID         string
	Name       string
	Size       int64
	MIMEType   string
	Source     SourceKind
	Path       string
	Data       []byte
	Status     Status
	Progress   float32
	Error      string
	Retryable  bool
	Preview    P
	Category   FileCategory
	AttemptSeq uint64
	ModNano    int64
	Fresh      bool
	ShakeSeq   uint64
}

// Clone returns a copy of e with an independent clone of its Data buffer.
func (e Entry[P]) Clone() Entry[P] {
	e.Data = bytes.Clone(e.Data)
	return e
}

// NormalizeRestored canonicalizes MIME type, category, progress bounds, data
// ownership, and arrival state for a host-restored entry.
func (e *Entry[P]) NormalizeRestored() {
	if e.MIMEType == "" {
		e.MIMEType = InferMIMEType(e.Name)
	}
	e.Category = ClassifyFile(e.Name, e.MIMEType)
	e.Progress = ClampPercent(e.Progress)
	if e.Status == StatusUploaded {
		e.Progress = 100
	}
	if len(e.Data) > 0 {
		e.Data = bytes.Clone(e.Data)
	} else if e.Data != nil {
		e.Data = []byte{}
	}
	e.Fresh = false
}

// ReplaceIDPlan tracks reserved and claimed item IDs across an explicit
// selection replacement so duplicates receive fresh unique IDs even if host
// hooks mutate the live selection mid-replacement.
type ReplaceIDPlan struct {
	claimed map[string]bool
	gen     uint64
}

// Store owns the UI-independent selection items, identity allocator, upload
// epoch and cancellation registry, stashed selections, and feedback/focus state
// for one file dropzone. The zero value is ready for use.
type Store[P any, Aux any] struct {
	items        []Entry[P]
	itemsGen     uint64
	aux          Aux
	cancels      map[string]func()
	retiring     []map[string]func()
	nextID       uint64
	epoch        uint64
	nextEpoch    uint64
	stashed      map[uint64]*stashedSelection[P, Aux]
	nextStashID  uint64
	errText      string
	announcement string
	announceSeq  uint64
	shakeSeq     uint64
	closed       bool

	pendingFocusID     string
	pendingFocusPrompt bool
}

// Len returns the number of items in the live selection.
func (s *Store[P, Aux]) Len() int {
	if s == nil {
		return 0
	}
	return len(s.items)
}

// Gen returns the structural generation counter for live items.
func (s *Store[P, Aux]) Gen() uint64 {
	if s == nil {
		return 0
	}
	return s.itemsGen
}

// Epoch returns the current selection epoch counter.
func (s *Store[P, Aux]) Epoch() uint64 {
	if s == nil {
		return 0
	}
	return s.epoch
}

// Closed reports whether the store has been permanently closed.
func (s *Store[P, Aux]) Closed() bool {
	return s != nil && s.closed
}

// Aux returns a pointer to the store's live auxiliary state.
func (s *Store[P, Aux]) Aux() *Aux {
	if s == nil {
		return nil
	}
	return &s.aux
}

// TakeAux detaches and returns the live auxiliary state, replacing it with its zero value.
func (s *Store[P, Aux]) TakeAux() Aux {
	var zero Aux
	if s == nil {
		return zero
	}
	old := s.aux
	s.aux = zero
	return old
}

// LiveItems returns the live selection slice for zero-allocation iteration.
// Callers must not structurally resize the returned slice directly.
func (s *Store[P, Aux]) LiveItems() []Entry[P] {
	if s == nil {
		return nil
	}
	return s.items
}

// IndexOf returns the index of the live item with id, or -1 if absent or id is empty.
func (s *Store[P, Aux]) IndexOf(id string) int {
	if s == nil || id == "" {
		return -1
	}
	for i := range s.items {
		if s.items[i].ID == id {
			return i
		}
	}
	return -1
}

// HasItem reports whether the live selection contains an item with id.
func (s *Store[P, Aux]) HasItem(id string) bool {
	return s.IndexOf(id) >= 0
}

// ItemData returns a cloned copy of the in-memory bytes for the live item with id.
func (s *Store[P, Aux]) ItemData(id string) ([]byte, bool) {
	if s == nil || id == "" {
		return nil, false
	}
	idx := s.IndexOf(id)
	if idx < 0 || len(s.items[idx].Data) == 0 {
		return nil, false
	}
	return bytes.Clone(s.items[idx].Data), true
}

// Error returns the current dropzone-level refusal message.
func (s *Store[P, Aux]) Error() string {
	if s == nil {
		return ""
	}
	return s.errText
}

// ErrorSeq returns the monotonic counter incremented on each non-empty refusal message.
func (s *Store[P, Aux]) ErrorSeq() uint64 {
	if s == nil {
		return 0
	}
	return s.shakeSeq
}

// SetError records a trimmed refusal message and increments ErrorSeq when non-empty.
func (s *Store[P, Aux]) SetError(message string) {
	if s == nil || s.closed {
		return
	}
	trimmed := strings.TrimSpace(message)
	s.errText = trimmed
	if trimmed != "" {
		s.shakeSeq++
	}
}

// ClearError clears any dropzone-level refusal message.
func (s *Store[P, Aux]) ClearError() {
	if s != nil {
		s.errText = ""
	}
}

// SetItemError updates the failure reason of an existing StatusFailed live item.
func (s *Store[P, Aux]) SetItemError(id, reason, defaultReason string) bool {
	if s == nil || s.closed || id == "" {
		return false
	}
	idx := s.IndexOf(id)
	if idx < 0 || s.items[idx].Status != StatusFailed {
		return false
	}
	msg := strings.TrimSpace(reason)
	if msg == "" {
		msg = defaultReason
	}
	s.items[idx].Error = msg
	return true
}

// Announcement returns the latest assistive status announcement.
func (s *Store[P, Aux]) Announcement() string {
	if s == nil {
		return ""
	}
	return s.announcement
}

// AnnounceSeq returns the monotonic counter incremented on each non-empty announcement.
func (s *Store[P, Aux]) AnnounceSeq() uint64 {
	if s == nil {
		return 0
	}
	return s.announceSeq
}

// SetAnnouncement records an assistive announcement and increments AnnounceSeq when non-empty.
func (s *Store[P, Aux]) SetAnnouncement(msg string) {
	if s == nil {
		return
	}
	s.announcement = msg
	if msg != "" {
		s.announceSeq++
	}
}

// SetPendingFocus records the next focus restoration intent.
func (s *Store[P, Aux]) SetPendingFocus(itemID string, prompt bool) {
	if s == nil {
		return
	}
	s.pendingFocusID = itemID
	s.pendingFocusPrompt = prompt
}

// ClearPendingFocus clears any pending focus restoration intent.
func (s *Store[P, Aux]) ClearPendingFocus() {
	if s == nil {
		return
	}
	s.pendingFocusID = ""
	s.pendingFocusPrompt = false
}

// TakePendingFocus consumes and returns the pending focus intent.
func (s *Store[P, Aux]) TakePendingFocus() (itemID string, prompt bool, hasIntent bool) {
	if s == nil || (s.pendingFocusID == "" && !s.pendingFocusPrompt) {
		return "", false, false
	}
	itemID, prompt = s.pendingFocusID, s.pendingFocusPrompt
	s.pendingFocusID = ""
	s.pendingFocusPrompt = false
	return itemID, prompt, true
}

// AdvanceEpoch issues the next monotonic selection epoch even after a stash
// restoration has rewound the active epoch.
func (s *Store[P, Aux]) AdvanceEpoch() uint64 {
	if s == nil {
		return 0
	}
	s.nextEpoch++
	if s.nextEpoch <= s.epoch {
		s.nextEpoch = s.epoch + 1
	}
	s.epoch = s.nextEpoch
	return s.epoch
}

// AllocateID generates the next unique AutoIDPrefix ID that is neither reserved
// by an active or retiring upload nor occupied according to occupied.
func (s *Store[P, Aux]) AllocateID(occupied func(string) bool) string {
	var buf [len(AutoIDPrefix) + 20]byte // A uint64 has at most 20 decimal digits.
	copy(buf[:], AutoIDPrefix)
	for {
		s.nextID++
		id := string(strconv.AppendUint(buf[:len(AutoIDPrefix)], s.nextID, 10))
		if !s.UploadIDReserved(id) && (occupied == nil || !occupied(id)) {
			return id
		}
	}
}

// ResetLiveForReplace zeroes and clears live items while preserving slice
// capacity, detaches live Aux, and bumps the structural generation counter.
func (s *Store[P, Aux]) ResetLiveForReplace() (oldAux Aux, gen uint64) {
	oldAux = s.TakeAux()
	clear(s.items)
	s.items = s.items[:0]
	s.itemsGen++
	return oldAux, s.itemsGen
}

// ReserveReplaceIDs builds a ReplaceIDPlan that reserves non-empty incoming IDs
// and advances the auto-ID watermark past any incoming AutoIDPrefix numbers.
func (s *Store[P, Aux]) ReserveReplaceIDs(count int, gen uint64, idAt func(int) string) *ReplaceIDPlan {
	claimed := make(map[string]bool, count)
	if idAt != nil {
		for i := range count {
			id := strings.TrimSpace(idAt(i))
			if id != "" {
				claimed[id] = false
				if n, ok := ParseAutoID(id); ok {
					s.nextID = max(s.nextID, n)
				}
			}
		}
	}
	return &ReplaceIDPlan{claimed: claimed, gen: gen}
}

// ClaimReplaceID assigns a unique trimmed ID for one item during replacement.
func (s *Store[P, Aux]) ClaimReplaceID(p *ReplaceIDPlan, rawID string) string {
	id := strings.TrimSpace(rawID)
	if p == nil {
		if id == "" || s.HasItem(id) {
			return s.AllocateID(s.HasItem)
		}
		return id
	}
	if id == "" || p.claimed[id] || (s.itemsGen != p.gen && s.HasItem(id)) {
		id = s.AllocateID(func(candidate string) bool {
			if _, reserved := p.claimed[candidate]; reserved {
				return true
			}
			return s.itemsGen != p.gen && s.HasItem(candidate)
		})
	}
	p.claimed[id] = true
	return id
}

// AppendLive appends one normalized entry to the live selection.
func (s *Store[P, Aux]) AppendLive(entry Entry[P]) {
	if s == nil || s.closed {
		return
	}
	s.items = append(s.items, entry)
}

// CommitAdded commits an admitted batch into the live selection. In singleFile
// mode, it advances the epoch, invokes onReplacing for each displaced live entry,
// zeroes vacated slots for GC, replaces items, and detaches superseded uploads.
func (s *Store[P, Aux]) CommitAdded(added []Entry[P], singleFile bool, onReplacing func(Entry[P])) (oldCancels map[string]func(), epoch uint64) {
	if s == nil || s.closed || len(added) == 0 {
		return nil, s.Epoch()
	}
	if singleFile {
		s.AdvanceEpoch()
		if onReplacing != nil {
			for _, old := range s.items {
				onReplacing(old)
			}
		}
		clear(s.items)
		s.items = append(s.items[:0], added...)
	} else {
		s.items = append(s.items, added...)
	}
	s.itemsGen++
	epoch = s.epoch
	if singleFile {
		oldCancels = s.DetachUploads()
	}
	return oldCancels, epoch
}

// BeginReplace advances the epoch, clears transient error and focus state,
// detaches live uploads, and registers any non-empty detached map on the
// retiring stack until the returned finish callback is invoked.
func (s *Store[P, Aux]) BeginReplace() (oldCancels map[string]func(), finish func()) {
	s.AdvanceEpoch()
	s.errText = ""
	s.ClearPendingFocus()
	oldCancels = s.DetachUploads()
	if len(oldCancels) > 0 {
		s.retiring = append(s.retiring, oldCancels)
		return oldCancels, func() {
			s.retiring = slices.Delete(s.retiring, len(s.retiring)-1, len(s.retiring))
		}
	}
	return oldCancels, func() {}
}

// Remove deletes the live item with id, removes its upload cancel handle,
// records neighbor focus intent, and clears the dropzone error banner.
func (s *Store[P, Aux]) Remove(id string) (removed Entry[P], cancel func(), ok bool) {
	if s == nil || s.closed || id == "" {
		return removed, nil, false
	}
	idx := s.IndexOf(id)
	if idx < 0 {
		return removed, nil, false
	}
	removed = s.items[idx]
	cancel = s.cancels[id]
	delete(s.cancels, id)

	neighborID := ""
	if idx+1 < len(s.items) {
		neighborID = s.items[idx+1].ID
	} else if idx-1 >= 0 {
		neighborID = s.items[idx-1].ID
	}

	s.items = slices.Delete(s.items, idx, idx+1)
	s.itemsGen++
	s.errText = ""
	if neighborID != "" {
		s.SetPendingFocus(neighborID, false)
	} else {
		s.SetPendingFocus("", true)
	}
	return removed, cancel, true
}

// ClearItems drops the live item slice and bumps the structural generation counter.
func (s *Store[P, Aux]) ClearItems() {
	if s == nil {
		return
	}
	s.items = nil
	s.itemsGen++
}

// MarkClosed marks the store closed and advances its epoch. It returns false
// when the store is nil or already closed.
func (s *Store[P, Aux]) MarkClosed() bool {
	if s == nil || s.closed {
		return false
	}
	s.closed = true
	s.AdvanceEpoch()
	return true
}

// Close closes the store, retires live and stashed auxiliary state, clears live
// items, and cancels all live and stashed uploads.
func (s *Store[P, Aux]) Close(retireAux func(Aux)) {
	if !s.MarkClosed() {
		return
	}
	liveAux := s.TakeAux()
	if retireAux != nil {
		retireAux(liveAux)
	}
	s.ClearItems()
	CancelUploads(s.DetachUploads())
	s.DiscardAllStashed(func(aux Aux, cancels map[string]func()) {
		if retireAux != nil {
			retireAux(aux)
		}
		CancelUploads(cancels)
	})
}
