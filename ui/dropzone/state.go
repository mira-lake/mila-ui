package dropzone

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

// Status describes the upload lifecycle of a selected file row.
type Status uint8

const (
	// StatusNone indicates a local selection with no upload lifecycle attached.
	StatusNone Status = iota
	// StatusUploading indicates an active host-driven upload in progress.
	StatusUploading
	// StatusUploaded indicates the host confirmed upload completion.
	StatusUploaded
	// StatusFailed indicates validation refusal (such as size limit) or upload failure.
	StatusFailed
)

// ListPlacement controls whether selected file rows appear below or inside the drop target.
type ListPlacement uint8

const (
	// ListBelow renders the file list beneath the drop target.
	ListBelow ListPlacement = iota
	// ListInside renders the file list inside the drop target border below the prompt.
	ListInside
)

// SourceKind identifies how an item entered the current selection.
type SourceKind uint8

const (
	// SourceInitial marks items supplied by the host as initial state.
	SourceInitial SourceKind = iota
	// SourcePath marks items added from a local or virtual dropped file path.
	SourcePath
	// SourceClipboardImage marks screenshots pasted from clipboard image bytes.
	SourceClipboardImage
	// SourceMemory marks in-memory candidates supplied directly by the caller.
	SourceMemory
)

// Candidate describes an incoming file before validation and unique ID assignment.
type Candidate struct {
	// Name is the display filename (for example, "launch-deck.pdf").
	Name string
	// Size is the file length in bytes.
	Size int64
	// MIMEType optionally specifies the media type; empty infers from Name.
	MIMEType string
	// Path is the local filesystem path when backed by a file on disk.
	Path string
	// Data holds optional in-memory bytes (such as a pasted PNG screenshot).
	Data []byte
	// Source records how this candidate originated; zero defaults to SourceMemory or SourcePath.
	Source SourceKind
	// Thumbnail optionally supplies a caller-owned preview bitmap.
	Thumbnail *ui.Bitmap
	// ReadError optionally marks an unreadable local file so the row surfaces a clear failure reason.
	ReadError string
	modNano   int64
}

// Item represents one occurrence in the dropzone's current attachment selection.
type Item struct {
	// ID uniquely identifies this selection entry; never derived from Name alone.
	ID string
	// Name is the human-readable file basename.
	Name string
	// Size is the file length in bytes.
	Size int64
	// MIMEType is the normalized or inferred media type.
	MIMEType string
	// Source records how this item entered the selection.
	Source SourceKind
	// Path is the local file path when selected or dropped from the OS; empty otherwise.
	Path string
	// Data holds copied bytes for in-memory or pasted items; nil for path-backed items.
	Data []byte
	// Status reports upload or size-validation state; StatusNone means plain local selection.
	Status Status
	// Progress is upload percentage in [0, 100].
	Progress float32
	// Error describes why validation or upload failed when Status is StatusFailed.
	Error string
	// Retryable reports whether a failed row may be retried through UploadHandler.
	Retryable bool
	// Thumbnail holds an optional preview bitmap for image items.
	Thumbnail *ui.Bitmap

	attemptSeq uint64
	modNano    int64
	fresh      bool
	shakeSeq   uint64
}

// UploadHandler starts a host-owned upload for item and returns an optional cancel callback.
// Report progress, completion, or failure on the owning UI thread through attempt.
type UploadHandler func(item Item, attempt UploadAttempt) (cancel func())

// UploadAttempt binds asynchronous host upload receipts to one exact selection epoch and item attempt.
// Late receipts after removal, retry, Replace, Clear, or Close are safely ignored.
type UploadAttempt struct {
	state  *State
	itemID string
	epoch  uint64
	seq    uint64
}

// ItemID returns the unique item ID associated with this upload attempt.
func (a UploadAttempt) ItemID() string { return a.itemID }

// Active reports whether this upload attempt still matches the live item and selection epoch.
func (a UploadAttempt) Active() bool {
	s := a.state
	if s == nil || s.closed || s.epoch != a.epoch {
		return false
	}
	idx := s.indexOf(a.itemID)
	if idx < 0 {
		return false
	}
	it := &s.items[idx]
	return it.attemptSeq == a.seq && it.Status == StatusUploading
}

// SetProgress monotonically updates the item's upload percentage in [0, 100].
// It returns false without mutating state if the attempt is no longer active.
func (a UploadAttempt) SetProgress(percent float32) bool {
	if !a.Active() {
		return false
	}
	idx := a.state.indexOf(a.itemID)
	clamped := clampPercent(percent)
	if clamped > a.state.items[idx].Progress {
		a.state.items[idx].Progress = clamped
	}
	return true
}

// Complete marks the upload as StatusUploaded at 100% if this attempt is still active.
func (a UploadAttempt) Complete() bool {
	if !a.Active() {
		return false
	}
	s := a.state
	idx := s.indexOf(a.itemID)
	delete(s.cancels, a.itemID)
	it := &s.items[idx]
	it.Status = StatusUploaded
	it.Progress = 100
	it.Error = ""
	s.announcement = s.msg("dropzoneAnnounceUploaded", map[string]any{"name": it.Name})
	s.notifyChange()
	return true
}

// Fail marks the upload as StatusFailed with reason if this attempt is still active.
func (a UploadAttempt) Fail(reason string, retryable bool) bool {
	if !a.Active() {
		return false
	}
	s := a.state
	idx := s.indexOf(a.itemID)
	delete(s.cancels, a.itemID)
	it := &s.items[idx]
	msg := strings.TrimSpace(reason)
	if msg == "" {
		msg = s.msg("dropzoneFailedDefault", nil)
	}
	it.Status = StatusFailed
	it.Error = msg
	it.Retryable = retryable
	it.shakeSeq++
	s.announcement = s.msg("dropzoneAnnounceFailed", map[string]any{"name": it.Name, "reason": msg})
	s.notifyChange()
	return true
}

// Rules configures validation and upload hooks synced with State.
type Rules struct {
	Accept     string
	SingleFile bool
	MaxFiles   int
	MaxSize    int64
	Locale     string
	OnUpload   UploadHandler
	OnChange   func([]Item)
	OnRemove   func(Item)
}

const maxThumbnailDecodeBytes = 16 * 1024 * 1024

// State owns the local selection, validation feedback, preview bitmap lifetimes,
// and in-flight upload attempt tokens for one FileDropzone instance.
// Retain one State per component instance on its owning window and call Close when disposed.
type State struct {
	items        []Item
	ownedThumbs  map[string]*ui.Bitmap
	cancels      map[string]func()
	rules        Rules
	nextID       uint64
	epoch        uint64
	errText      string
	announcement string
	shakeSeq     uint64
	closed       bool

	// Focus restoration intent consumed on the next UI frame when focus was inside the control.
	pendingFocusID     string
	pendingFocusPrompt bool
}

// NewState creates an empty FileDropzone state.
func NewState() *State {
	return &State{
		ownedThumbs: make(map[string]*ui.Bitmap),
		cancels:     make(map[string]func()),
	}
}

// NewStateWithItems creates a FileDropzone state seeded with initial items.
// Initial items render immediately in place without playing arrival animations.
func NewStateWithItems(initial []Item) *State {
	s := NewState()
	s.setNormalizedItems(initial, false)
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

// Epoch returns the current selection generation counter.
// Explicit Replace, Clear, and Close advance Epoch to invalidate stale async receipts.
func (s *State) Epoch() uint64 {
	if s == nil {
		return 0
	}
	return s.epoch
}

// Len returns the number of items currently in the selection.
func (s *State) Len() int {
	if s == nil {
		return 0
	}
	return len(s.items)
}

// Items returns a snapshot copy of the current items in display order.
func (s *State) Items() []Item {
	if s == nil || len(s.items) == 0 {
		return nil
	}
	out := make([]Item, len(s.items))
	for i, it := range s.items {
		cp := it
		if len(it.Data) > 0 {
			cp.Data = bytes.Clone(it.Data)
		}
		out[i] = cp
	}
	return out
}

// Error returns the current dropzone-level refusal message (type mismatch, count limit, or picker boundary).
func (s *State) Error() string {
	if s == nil {
		return ""
	}
	return s.errText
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

// Announcement returns the latest polite assistive status message.
func (s *State) Announcement() string {
	if s == nil {
		return ""
	}
	return s.announcement
}

// OwnedThumbnailCount returns the number of decoded preview bitmaps currently retained by State.
func (s *State) OwnedThumbnailCount() int {
	if s == nil {
		return 0
	}
	return len(s.ownedThumbs)
}

// AddPaths reads metadata (and bounded image thumbnails) from local or virtual dropped paths
// and adds them under the active validation rules. It never modifies or deletes files on disk.
func (s *State) AddPaths(paths []string) []Item {
	if s == nil || s.closed || len(paths) == 0 {
		return nil
	}
	candidates := make([]Candidate, 0, len(paths))
	for _, raw := range paths {
		cleaned := strings.TrimSpace(raw)
		if cleaned == "" {
			continue
		}
		base := filepath.Base(cleaned)
		info, err := os.Stat(cleaned)
		if err != nil {
			candidates = append(candidates, Candidate{
				Name:      base,
				Path:      cleaned,
				MIMEType:  InferMIMEType(base),
				Source:    SourcePath,
				ReadError: s.msg("dropzoneUnreadable", nil),
			})
			continue
		}
		if info.IsDir() {
			continue
		}
		candidates = append(candidates, Candidate{
			Name:     info.Name(),
			Size:     info.Size(),
			MIMEType: InferMIMEType(info.Name()),
			Path:     cleaned,
			Source:   SourcePath,
			modNano:  info.ModTime().UnixNano(),
		})
	}
	return s.AddCandidates(candidates)
}

// AddPNGBytes adds a pasted or captured PNG image from memory, decoding a managed preview bitmap.
func (s *State) AddPNGBytes(name string, pngData []byte) (Item, bool) {
	if s == nil || s.closed || len(pngData) == 0 {
		return Item{}, false
	}
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		trimmed = s.msg("dropzoneClipboardImage", nil)
	}
	added := s.AddCandidates([]Candidate{{
		Name:     trimmed,
		Size:     int64(len(pngData)),
		MIMEType: "image/png",
		Data:     bytes.Clone(pngData),
		Source:   SourceClipboardImage,
	}})
	if len(added) == 0 {
		return Item{}, false
	}
	return added[0], true
}

// AddCandidates validates candidates against Accept, SingleFile, MaxFiles, and MaxSize,
// assigns unique item identities, decodes bounded image thumbnails, and starts uploads when configured.
func (s *State) AddCandidates(incoming []Candidate) []Item {
	if s == nil || s.closed || len(incoming) == 0 {
		return nil
	}
	matching := make([]Candidate, 0, len(incoming))
	for _, cand := range incoming {
		name := strings.TrimSpace(cand.Name)
		if name == "" && cand.Path != "" {
			name = filepath.Base(cand.Path)
		}
		if name == "" {
			name = "attachment"
		}
		cand.Name = name
		if cand.MIMEType == "" {
			cand.MIMEType = InferMIMEType(name)
		}
		if MatchesAccept(s.rules.Accept, cand.Name, cand.MIMEType) {
			matching = append(matching, cand)
		}
	}

	single := s.rules.SingleFile
	maxFiles := s.effectiveMaxFiles()
	var kept []Item
	if !single {
		kept = s.items
	}

	// Deduplicate only exact same OS path + size + mtime occurrences; identically named
	// distinct files or repeated clipboard pastes retain distinct identities.
	fresh := make([]Candidate, 0, len(matching))
	for i, cand := range matching {
		dupInBatch := false
		for j := 0; j < i; j++ {
			if samePathObject(matching[j], cand) {
				dupInBatch = true
				break
			}
		}
		if dupInBatch {
			continue
		}
		dupInKept := false
		for _, existing := range kept {
			if sameExistingPathObject(existing, cand) {
				dupInKept = true
				break
			}
		}
		if !dupInKept {
			fresh = append(fresh, cand)
		}
	}

	room := 1
	if !single {
		room = max(0, maxFiles-len(kept))
	}
	limit := min(len(fresh), room)
	added := make([]Item, 0, limit)

	for _, cand := range fresh[:limit] {
		id := s.allocID()
		source := cand.Source
		if source == SourceInitial {
			if cand.Path != "" {
				source = SourcePath
			} else {
				source = SourceMemory
			}
		}
		thumb, owned := s.resolveThumbnail(cand)
		if owned && thumb != nil {
			s.ownedThumbs[id] = thumb
		}

		tooLarge := s.rules.MaxSize > 0 && cand.Size > s.rules.MaxSize
		unreadable := cand.ReadError != ""
		status := StatusNone
		errReason := ""
		retryable := true
		if unreadable {
			status = StatusFailed
			errReason = cand.ReadError
			retryable = false
		} else if tooLarge {
			status = StatusFailed
			errReason = s.msg("dropzoneTooLarge", map[string]any{"size": FormatFileSize(s.rules.MaxSize)})
			retryable = false
		} else if s.rules.OnUpload != nil {
			status = StatusUploading
		}

		var dataCopy []byte
		if len(cand.Data) > 0 {
			dataCopy = bytes.Clone(cand.Data)
		}

		it := Item{
			ID:        id,
			Name:      cand.Name,
			Size:      max(0, cand.Size),
			MIMEType:  cand.MIMEType,
			Source:    source,
			Path:      cand.Path,
			Data:      dataCopy,
			Status:    status,
			Progress:  0,
			Error:     errReason,
			Retryable: retryable,
			Thumbnail: thumb,
			modNano:   cand.modNano,
			fresh:     true,
		}
		if status == StatusFailed {
			it.shakeSeq = 1
		}
		added = append(added, it)
	}

	rejectedCount := len(incoming) - len(matching)
	overflow := len(fresh) > len(added)
	switch {
	case rejectedCount > 0:
		if rejectedCount == 1 && len(incoming) == 1 {
			s.errText = s.msg("dropzoneTypeRejectedSingle", map[string]any{"name": incoming[0].Name})
		} else {
			s.errText = s.msg("dropzoneTypeRejectedMany", nil)
		}
		s.shakeSeq++
	case overflow:
		if maxFiles == 1 {
			s.errText = s.msg("dropzoneLimitExceededSingle", nil)
		} else {
			s.errText = s.msg("dropzoneLimitExceeded", map[string]any{"count": maxFiles})
		}
		s.shakeSeq++
	default:
		s.errText = ""
	}

	if len(added) == 0 {
		return nil
	}

	if single {
		// Explicit single-file selection directly replaces any prior attachment,
		// canceling superseded uploads and releasing owned thumbnails immediately.
		s.epoch++
		s.cancelAllUploads()
		for _, old := range s.items {
			s.releaseOwnedThumb(old.ID)
		}
		s.items = append(s.items[:0], added...)
	} else {
		s.items = append(s.items, added...)
	}

	var failedParts []string
	for _, it := range added {
		if it.Status == StatusFailed && it.Error != "" {
			failedParts = append(failedParts, fmt.Sprintf("%s: %s", it.Name, it.Error))
		}
	}
	baseAnnounce := s.msg("dropzoneAnnounceAddedMany", map[string]any{"count": len(added)})
	if len(added) == 1 {
		baseAnnounce = s.msg("dropzoneAnnounceAddedSingle", nil)
	}
	if len(failedParts) > 0 {
		baseAnnounce += " " + strings.Join(failedParts, ". ") + "."
	}
	s.announcement = baseAnnounce
	s.notifyChange()

	for _, it := range added {
		if it.Status == StatusUploading {
			s.beginUpload(it.ID)
		}
	}

	out := make([]Item, len(added))
	for i, it := range added {
		cp := it
		if len(it.Data) > 0 {
			cp.Data = bytes.Clone(it.Data)
		}
		out[i] = cp
	}
	return out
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
	if len(removed.Data) > 0 {
		removed.Data = bytes.Clone(removed.Data)
	}
	s.cancelItemUpload(id)
	s.releaseOwnedThumb(id)

	neighborID := ""
	if idx+1 < len(s.items) {
		neighborID = s.items[idx+1].ID
	} else if idx-1 >= 0 {
		neighborID = s.items[idx-1].ID
	}

	s.items = append(s.items[:idx], s.items[idx+1:]...)
	s.errText = ""
	s.announcement = s.msg("dropzoneAnnounceRemoved", map[string]any{"name": removed.Name})
	if neighborID != "" {
		s.pendingFocusID = neighborID
		s.pendingFocusPrompt = false
	} else {
		s.pendingFocusID = ""
		s.pendingFocusPrompt = true
	}

	if s.rules.OnRemove != nil {
		s.rules.OnRemove(removed)
	}
	s.notifyChange()
	return true
}

// Retry restarts upload for a failed, retryable item with id when OnUpload is configured.
func (s *State) Retry(id string) bool {
	if s == nil || s.closed || s.rules.OnUpload == nil {
		return false
	}
	idx := s.indexOf(id)
	if idx < 0 {
		return false
	}
	it := &s.items[idx]
	if it.Status != StatusFailed || !it.Retryable {
		return false
	}
	s.announcement = s.msg("dropzoneAnnounceRetrying", map[string]any{"name": it.Name})
	s.pendingFocusID = id
	s.pendingFocusPrompt = false
	s.beginUpload(id)
	s.notifyChange()
	return true
}

// Replace directly overwrites the current attachment selection with items.
// Per input-interactions, explicit replacement cancels superseded uploads, releases owned
// preview bitmaps, clears validation errors, and never concatenates or prompts for confirmation.
func (s *State) Replace(items []Item) {
	if s == nil || s.closed {
		return
	}
	s.epoch++
	s.cancelAllUploads()
	s.releaseAllOwnedThumbs()
	s.errText = ""
	s.pendingFocusID = ""
	s.pendingFocusPrompt = false
	s.setNormalizedItems(items, false)
	s.notifyChange()
}

// Clear directly empties the current attachment selection, canceling active uploads
// and releasing owned preview bitmaps without confirmation or host deletion.
func (s *State) Clear() {
	s.Replace(nil)
}

// Close aborts all active uploads and releases all owned preview bitmaps.
func (s *State) Close() {
	if s == nil || s.closed {
		return
	}
	s.closed = true
	s.epoch++
	s.cancelAllUploads()
	s.releaseAllOwnedThumbs()
	s.items = nil
}

func (s *State) beginUpload(id string) {
	if s.rules.OnUpload == nil {
		return
	}
	s.cancelItemUpload(id)
	idx := s.indexOf(id)
	if idx < 0 {
		return
	}
	it := &s.items[idx]
	it.attemptSeq++
	it.Status = StatusUploading
	it.Progress = 0
	it.Error = ""
	seq := it.attemptSeq
	epoch := s.epoch
	snapshot := *it
	if len(it.Data) > 0 {
		snapshot.Data = bytes.Clone(it.Data)
	}
	attempt := UploadAttempt{
		state:  s,
		itemID: id,
		epoch:  epoch,
		seq:    seq,
	}
	cancel := s.rules.OnUpload(snapshot, attempt)
	// OnUpload may complete or fail synchronously before returning; only retain cancel if still uploading.
	if cur := s.indexOf(id); cur >= 0 && s.epoch == epoch && s.items[cur].attemptSeq == seq && s.items[cur].Status == StatusUploading && cancel != nil {
		s.cancels[id] = cancel
	}
}

func (s *State) setNormalizedItems(incoming []Item, fresh bool) {
	s.items = s.items[:0]
	if len(incoming) == 0 {
		return
	}
	seen := make(map[string]bool, len(incoming))
	for _, raw := range incoming {
		cp := raw
		if strings.TrimSpace(cp.ID) == "" || seen[cp.ID] {
			cp.ID = s.allocID()
		}
		seen[cp.ID] = true
		if cp.MIMEType == "" {
			cp.MIMEType = InferMIMEType(cp.Name)
		}
		cp.Progress = clampPercent(cp.Progress)
		if cp.Status == StatusUploaded {
			cp.Progress = 100
		}
		if len(cp.Data) > 0 {
			cp.Data = bytes.Clone(cp.Data)
		}
		if cp.Thumbnail == nil && decodableBitmapExtension(cp.Name, cp.MIMEType) {
			if bmp := decodeCandidateBytes(cp.Path, cp.Data); bmp != nil {
				cp.Thumbnail = bmp
				s.ownedThumbs[cp.ID] = bmp
			}
		}
		cp.fresh = fresh
		s.items = append(s.items, cp)
	}
}

func (s *State) resolveThumbnail(cand Candidate) (*ui.Bitmap, bool) {
	if cand.Thumbnail != nil {
		return cand.Thumbnail, false
	}
	if cand.ReadError != "" || !decodableBitmapExtension(cand.Name, cand.MIMEType) {
		return nil, false
	}
	if cand.Size > maxThumbnailDecodeBytes {
		return nil, false
	}
	bmp := decodeCandidateBytes(cand.Path, cand.Data)
	if bmp == nil {
		return nil, false
	}
	return bmp, true
}

func decodeCandidateBytes(path string, data []byte) *ui.Bitmap {
	raw := data
	if len(raw) == 0 && path != "" {
		info, err := os.Stat(path)
		if err != nil || info.IsDir() || info.Size() <= 0 || info.Size() > maxThumbnailDecodeBytes {
			return nil
		}
		loaded, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		raw = loaded
	}
	if len(raw) == 0 || len(raw) > maxThumbnailDecodeBytes {
		return nil
	}
	bmp, err := ui.DecodeBitmap(raw)
	if err != nil {
		return nil
	}
	return bmp
}

func (s *State) cancelItemUpload(id string) {
	if cancel, ok := s.cancels[id]; ok {
		delete(s.cancels, id)
		if cancel != nil {
			cancel()
		}
	}
}

func (s *State) cancelAllUploads() {
	if len(s.cancels) == 0 {
		return
	}
	pending := make([]func(), 0, len(s.cancels))
	for id, fn := range s.cancels {
		delete(s.cancels, id)
		if fn != nil {
			pending = append(pending, fn)
		}
	}
	for _, fn := range pending {
		fn()
	}
}

func (s *State) releaseOwnedThumb(id string) {
	if bmp, ok := s.ownedThumbs[id]; ok {
		delete(s.ownedThumbs, id)
		if bmp != nil {
			bmp.ReleasePixels()
		}
	}
}

func (s *State) releaseAllOwnedThumbs() {
	for id, bmp := range s.ownedThumbs {
		delete(s.ownedThumbs, id)
		if bmp != nil {
			bmp.ReleasePixels()
		}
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

func (s *State) allocID() string {
	s.nextID++
	return fmt.Sprintf("dz-%d", s.nextID)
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
		s.rules.OnChange(s.Items())
	}
}

func (s *State) msg(key string, args map[string]any) string {
	locale := s.rules.Locale
	if locale == "" {
		locale = "zh-Hans"
	}
	return i18n.Catalog.Format(locale, key, args)
}

func samePathObject(a, b Candidate) bool {
	return a.Path != "" && b.Path != "" && a.Path == b.Path && a.Size == b.Size && a.modNano == b.modNano
}

func sameExistingPathObject(existing Item, cand Candidate) bool {
	return existing.Path != "" && cand.Path != "" && existing.Path == cand.Path && existing.Size == cand.Size && existing.modNano == cand.modNano
}

func clampPercent(v float32) float32 {
	if math.IsNaN(float64(v)) || v <= 0 {
		return 0
	}
	if v >= 100 {
		return 100
	}
	return v
}
