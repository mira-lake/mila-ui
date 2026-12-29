package dropzonecore

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// AutoIDPrefix is the prefix used for generated dropzone item IDs.
const AutoIDPrefix = "dz-"

func parseAutoID(id string) (uint64, bool) {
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

// Dropzone installs these operations to transfer drafts without exposing their ownership.
var (
	BindSelectionOwner func(source, owner any)
	DraftOwnsSelection func(source, owner any) bool
	RestoreDraftFiles  func(source, items, owner any)
)

// Entry represents one selected file occurrence with an opaque UI preview attachment.
type Entry struct {
	DraftOwner any `json:"-"` // Transfers and history restores preserve the original owner.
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
	ErrorKey   string // Empty for host-supplied failure text.
	ErrorLimit int64
	Retryable  bool
	Preview    any
	Category   FileCategory
	AttemptSeq uint64
	ModNano    int64
	Fresh      bool
	ShakeSeq   uint64
}

// Clone returns a copy of e with an independent clone of its Data buffer.
func (e Entry) Clone() Entry {
	e.Data = bytes.Clone(e.Data)
	return e
}

// NormalizeRestored canonicalizes MIME type, category, progress bounds, data
// ownership, and arrival state for a host-restored entry.
func (e *Entry) NormalizeRestored() {
	e.MIMEType = normalizeMIME(e.Name, e.MIMEType)
	e.Category = ClassifyFile(e.Name, e.MIMEType)
	e.Progress = kernelbase.Clamp32(e.Progress, 0, 100)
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

type retiringBatch struct {
	token   uint64
	cancels map[string]func()
}

// Store owns the UI-independent selection items, identity allocator, upload
// epoch and cancellation registry, stashed selections, and feedback/focus state
// for one file dropzone. The zero value is ready for use.
type Store struct {
	items        []Entry
	itemsGen     uint64
	positions    itemIndex
	nextAttempt  uint64
	cancels      map[string]func()
	retiring     []retiringBatch
	nextRetireID uint64
	nextID       uint64
	epoch        uint64
	nextEpoch    uint64
	stashed      map[uint64]*stashedSelection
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
func (s *Store) Len() int {
	if s == nil {
		return 0
	}
	return len(s.items)
}

// Gen returns the structural generation counter for live items.
func (s *Store) Gen() uint64 {
	if s == nil {
		return 0
	}
	return s.itemsGen
}

// Epoch returns the current selection epoch counter.
func (s *Store) Epoch() uint64 {
	if s == nil {
		return 0
	}
	return s.epoch
}

// Closed reports whether the store has been permanently closed.
func (s *Store) Closed() bool {
	return s != nil && s.closed
}

// LiveItems returns the live selection slice for zero-allocation iteration.
// Callers must not change IDs, reorder entries or resize the returned slice.
func (s *Store) LiveItems() []Entry {
	if s == nil {
		return nil
	}
	return s.items
}

// Index larger selections lazily. The index belongs to the item slice and
// moves with it when stashed. Removal or replacement invalidates it.
type itemIndex map[string]int

func (idx *itemIndex) find(items []Entry, id string) int {
	if id == "" {
		return -1
	}
	if len(items) <= 8 {
		for i := range items {
			if items[i].ID == id {
				return i
			}
		}
		return -1
	}
	if *idx == nil {
		positions := make(itemIndex, len(items))
		for i := range items {
			positions[items[i].ID] = i
		}
		*idx = positions
	}
	if i, ok := (*idx)[id]; ok {
		return i
	}
	return -1
}

func (s *Store) indexOf(id string) int {
	if s == nil {
		return -1
	}
	return s.positions.find(s.items, id)
}

// HasItem reports whether the live selection contains an item with id.
func (s *Store) HasItem(id string) bool {
	return s.indexOf(id) >= 0
}

// ItemData returns a cloned copy of the in-memory bytes for the live item with id.
func (s *Store) ItemData(id string) ([]byte, bool) {
	if s == nil || id == "" {
		return nil, false
	}
	idx := s.indexOf(id)
	if idx < 0 || len(s.items[idx].Data) == 0 {
		return nil, false
	}
	return bytes.Clone(s.items[idx].Data), true
}

// Error returns the current dropzone-level refusal message.
func (s *Store) Error() string {
	if s == nil {
		return ""
	}
	return s.errText
}

// ErrorSeq returns the monotonic counter incremented on each non-empty refusal message.
func (s *Store) ErrorSeq() uint64 {
	if s == nil {
		return 0
	}
	return s.shakeSeq
}

// SetError records a trimmed refusal message and increments ErrorSeq when non-empty.
func (s *Store) SetError(message string) {
	if s == nil || s.closed {
		return
	}
	trimmed := strings.TrimSpace(message)
	s.errText = trimmed
	if trimmed != "" {
		s.shakeSeq++
	}
}

// TranslateError updates a visible refusal without replaying its cue.
func (s *Store) TranslateError(text string) {
	if s != nil && !s.closed && s.errText != "" {
		s.errText = text
	}
}

// ClearError clears any dropzone-level refusal message.
func (s *Store) ClearError() {
	if s != nil {
		s.errText = ""
	}
}

// SetItemError updates the failure reason of an existing StatusFailed live item.
func (s *Store) SetItemError(id, reason, defaultReason string) bool {
	if s == nil || s.closed || id == "" {
		return false
	}
	idx := s.indexOf(id)
	if idx < 0 || s.items[idx].Status != StatusFailed {
		return false
	}
	msg := strings.TrimSpace(reason)
	if msg == "" {
		msg = defaultReason
	}
	s.items[idx].Error = msg
	s.items[idx].ErrorKey = ""
	if strings.TrimSpace(reason) == "" {
		s.items[idx].ErrorKey = "dropzoneFailedDefault"
	}
	return true
}

// Announcement returns the latest assistive status announcement.
func (s *Store) Announcement() string {
	if s == nil {
		return ""
	}
	return s.announcement
}

// AnnounceSeq returns the monotonic counter incremented on each non-empty announcement.
func (s *Store) AnnounceSeq() uint64 {
	if s == nil {
		return 0
	}
	return s.announceSeq
}

// SetAnnouncement records an assistive announcement and increments AnnounceSeq when non-empty.
func (s *Store) SetAnnouncement(msg string) {
	if s == nil {
		return
	}
	s.announcement = msg
	if msg != "" {
		s.announceSeq++
	}
}

// SetPendingFocus records the next focus restoration intent.
func (s *Store) SetPendingFocus(itemID string, prompt bool) {
	if s == nil {
		return
	}
	s.pendingFocusID = itemID
	s.pendingFocusPrompt = prompt
}

func (s *Store) clearPendingFocus() {
	if s == nil {
		return
	}
	s.pendingFocusID = ""
	s.pendingFocusPrompt = false
}

// TakePendingFocus consumes and returns the pending focus intent.
func (s *Store) TakePendingFocus() (itemID string, prompt bool, hasIntent bool) {
	if s == nil || (s.pendingFocusID == "" && !s.pendingFocusPrompt) {
		return "", false, false
	}
	itemID, prompt = s.pendingFocusID, s.pendingFocusPrompt
	s.pendingFocusID = ""
	s.pendingFocusPrompt = false
	return itemID, prompt, true
}

func (s *Store) advanceEpoch() uint64 {
	if s == nil {
		return 0
	}
	s.announcement = ""
	s.clearPendingFocus()
	s.nextEpoch++
	if s.nextEpoch <= s.epoch {
		s.nextEpoch = s.epoch + 1
	}
	s.epoch = s.nextEpoch
	return s.epoch
}

// AllocateID generates the next unique AutoIDPrefix ID that is neither reserved
// by an active or retiring upload nor occupied by a live item.
func (s *Store) AllocateID() string {
	return s.allocateID(func(id string) bool { return s.HasItem(id) })
}

func (s *Store) allocateID(occupied func(string) bool) string {
	var buf [len(AutoIDPrefix) + 20]byte // A uint64 has at most 20 decimal digits.
	copy(buf[:], AutoIDPrefix)
	for {
		s.nextID++
		id := string(strconv.AppendUint(buf[:len(AutoIDPrefix)], s.nextID, 10))
		if !s.uploadIDReserved(id) && (occupied == nil || !occupied(id)) {
			return id
		}
	}
}

// ResetLiveForReplace zeroes and clears live items while preserving slice
// capacity and bumps the structural generation counter.
func (s *Store) ResetLiveForReplace() uint64 {
	clear(s.items)
	s.items = s.items[:0]
	s.positions = nil
	s.itemsGen++
	return s.itemsGen
}

// ReserveReplaceIDs builds a ReplaceIDPlan that reserves non-empty incoming IDs
// and advances the auto-ID watermark past any incoming AutoIDPrefix numbers.
func (s *Store) ReserveReplaceIDs(count int, gen uint64, idAt func(int) string) *ReplaceIDPlan {
	claimed := make(map[string]bool, count)
	if idAt != nil {
		for i := range count {
			id := strings.TrimSpace(idAt(i))
			if id != "" {
				claimed[id] = false
				if n, ok := parseAutoID(id); ok {
					s.nextID = max(s.nextID, n)
				}
			}
		}
	}
	return &ReplaceIDPlan{claimed: claimed, gen: gen}
}

// ClaimReplaceID assigns a unique trimmed ID for one item during replacement.
func (s *Store) ClaimReplaceID(p *ReplaceIDPlan, rawID string) string {
	id := strings.TrimSpace(rawID)
	if p == nil {
		if id == "" || s.HasItem(id) {
			return s.AllocateID()
		}
		return id
	}
	if id == "" || p.claimed[id] || (s.itemsGen != p.gen && s.HasItem(id)) {
		id = s.allocateID(func(candidate string) bool {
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
func (s *Store) AppendLive(entry Entry) {
	if s == nil || s.closed {
		return
	}
	if s.positions != nil {
		s.positions[entry.ID] = len(s.items)
	}
	s.items = append(s.items, entry)
}

// CommitAdded commits an admitted batch into the live selection. In singleFile
// mode, it advances the epoch, invokes onReplacing for each displaced live entry,
// zeroes vacated slots for GC, replaces items, and detaches superseded uploads.
func (s *Store) CommitAdded(added []Entry, singleFile bool, onReplacing func(Entry)) (oldCancels map[string]func(), epoch uint64) {
	if s == nil || s.closed || len(added) == 0 {
		return nil, s.Epoch()
	}
	if singleFile {
		s.advanceEpoch()
		if onReplacing != nil {
			for _, old := range s.items {
				onReplacing(old)
			}
		}
		clear(s.items)
		s.items = append(s.items[:0], added...)
		s.positions = nil
	} else {
		if s.positions != nil {
			for i := range added {
				s.positions[added[i].ID] = len(s.items) + i
			}
		}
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
func (s *Store) BeginReplace() (oldCancels map[string]func(), finish func()) {
	s.advanceEpoch()
	s.errText = ""
	s.clearPendingFocus()
	oldCancels = s.DetachUploads()
	if len(oldCancels) > 0 {
		s.nextRetireID++
		tok := s.nextRetireID
		s.retiring = append(s.retiring, retiringBatch{token: tok, cancels: oldCancels})
		done := false
		return oldCancels, func() {
			if done {
				return
			}
			done = true
			for i := len(s.retiring) - 1; i >= 0; i-- {
				if s.retiring[i].token == tok {
					copy(s.retiring[i:], s.retiring[i+1:])
					last := len(s.retiring) - 1
					s.retiring[last] = retiringBatch{}
					s.retiring = s.retiring[:last]
					return
				}
			}
		}
	}
	return oldCancels, func() {}
}

// Remove deletes the live item with id, removes its upload cancel handle,
// records neighbor focus intent, and clears the dropzone error banner.
func (s *Store) Remove(id string) (removed Entry, cancel func(), ok bool) {
	if s == nil || s.closed || id == "" {
		return removed, nil, false
	}
	idx := s.indexOf(id)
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

	copy(s.items[idx:], s.items[idx+1:])
	var zero Entry
	s.items[len(s.items)-1] = zero
	s.items = s.items[:len(s.items)-1]
	s.positions = nil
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
func (s *Store) ClearItems() {
	if s == nil {
		return
	}
	s.items = nil
	s.positions = nil
	s.itemsGen++
}

// MarkClosed marks the store closed and advances its epoch. It returns false
// when the store is nil or already closed.
func (s *Store) MarkClosed() bool {
	if s == nil || s.closed {
		return false
	}
	s.closed = true
	s.advanceEpoch()
	return true
}
