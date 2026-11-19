package dropzone

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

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
	// Thumbnail optionally supplies a preview bitmap. Caller-supplied bitmaps remain caller-owned;
	// bitmaps decoded by PreparePaths or PreparePNGBytes transfer ownership to State on AddCandidates.
	Thumbnail *ui.Bitmap
	// ReadError optionally marks an unreadable local file so the row surfaces a clear failure reason.
	ReadError string

	modNano      int64
	ownedThumb   bool
	thumbChecked bool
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
	// Thumbnail holds an optional preview bitmap for image items. Snapshots share
	// the bitmap with the selection and may pass it back to the same State.
	Thumbnail *ui.Bitmap

	category   FileCategory
	attemptSeq uint64
	modNano    int64
	fresh      bool
	shakeSeq   uint64
}

// ItemSummary describes one selected item without cloning its in-memory Data bytes.
// Use State.ForEach or State.Summaries during rendering and call State.ItemData
// on demand when reading raw bytes for submission or upload.
type ItemSummary struct {
	// ID uniquely identifies this selection entry.
	ID string
	// Name is the human-readable file basename.
	Name string
	// Path is the local file path when backed by a file on disk.
	Path string
	// Size is the file length in bytes.
	Size int64
	// MIMEType is the normalized or inferred media type.
	MIMEType string
	// Category classifies the file for iconography and preview handling.
	Category FileCategory
	// Source records how this item entered the selection.
	Source SourceKind
	// Status reports upload or validation state.
	Status Status
	// Progress is upload percentage in [0, 100].
	Progress float32
	// Error describes why validation or upload failed when Status is StatusFailed.
	Error string
	// Retryable reports whether a failed item may be retried.
	Retryable bool
	// Thumbnail holds an optional preview bitmap retained by State.
	Thumbnail *ui.Bitmap
	// HasData reports whether the item holds in-memory bytes accessible via State.ItemData.
	HasData bool
}

func itemSummary(it *Item) ItemSummary {
	return ItemSummary{
		ID:        it.ID,
		Name:      it.Name,
		Path:      it.Path,
		Size:      it.Size,
		MIMEType:  it.MIMEType,
		Category:  it.category,
		Source:    it.Source,
		Status:    it.Status,
		Progress:  it.Progress,
		Error:     it.Error,
		Retryable: it.Retryable,
		Thumbnail: it.Thumbnail,
		HasData:   len(it.Data) > 0,
	}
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
	s.setAnnouncement(s.msg("dropzoneAnnounceUploaded", map[string]any{"name": it.Name}))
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
	s.setAnnouncement(s.msg("dropzoneAnnounceFailed", map[string]any{"name": it.Name, "reason": msg}))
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
	// OnChange runs when the selection list changes or an upload attempt starts, completes, or fails.
	// Intermediate SetProgress ticks do not re-clone the items slice.
	OnChange func([]Item)
	OnRemove func(Item)
}

const (
	maxThumbnailDecodeBytes = 16 * 1024 * 1024
	maxThumbnailDimension   = 4096
	maxThumbnailPixels      = 16_777_216 // 4096 * 4096
)

type asyncPreparedBatch struct {
	candidates []Candidate
	lease      *preparationLease
	ready      bool
	errorKey   string
}

// State owns the local selection, validation feedback, preview bitmap lifetimes,
// and in-flight upload attempt tokens for one FileDropzone instance.
// Retain one State per component instance on its owning window and call Close when disposed.
type State struct {
	items        []Item
	itemsGen     uint64
	ownedThumbs  map[*ui.Bitmap]int // Number of selected rows using each managed bitmap.
	cancels      map[string]func()
	rules        Rules
	nextID       uint64
	epoch        uint64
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

// NewState creates an empty FileDropzone state.
func NewState() *State {
	return &State{
		cancels: make(map[string]func()),
	}
}

// NewStateWithItems creates a FileDropzone state seeded with initial items.
// Initial items render immediately in place without playing arrival animations.
func NewStateWithItems(initial []Item) *State {
	s := NewState()
	s.setNormalizedItems(initial)
	return s
}

// PreparePaths reads local file metadata and decodes bounded image preview bitmaps
// without touching UI state, making it safe to run on a background worker goroutine
// before publishing the resulting slice to State.AddCandidates on the UI thread.
func PreparePaths(paths []string, locale string) []Candidate {
	cands, _ := preparePathsWithStats(paths, locale, Rules{}, nil)
	return cands
}

func preparePathsWithStats(paths []string, locale string, rules Rules, lease *preparationLease) ([]Candidate, int) {
	if len(paths) == 0 {
		return nil, 0
	}
	if locale == "" {
		locale = "zh-Hans"
	}
	unreadableMsg := i18n.Catalog.Format(locale, "dropzoneUnreadable", nil)
	candidates := make([]Candidate, 0, len(paths))
	skippedDirs := 0
	for _, raw := range paths {
		if lease.canceled() {
			break
		}
		cleaned := strings.TrimSpace(raw)
		if cleaned == "" {
			continue
		}
		base := filepath.Base(cleaned)
		info, err := os.Stat(cleaned)
		if err != nil {
			candidates = append(candidates, Candidate{
				Name:         base,
				Path:         cleaned,
				MIMEType:     InferMIMEType(base),
				Source:       SourcePath,
				ReadError:    unreadableMsg,
				thumbChecked: true,
			})
			continue
		}
		if info.IsDir() {
			skippedDirs++
			continue
		}
		mime := InferMIMEType(info.Name())
		var bmp *ui.Bitmap
		if !lease.canceled() && MatchesAccept(rules.Accept, info.Name(), mime) &&
			(rules.MaxSize <= 0 || info.Size() <= rules.MaxSize) &&
			decodableBitmapExtension(info.Name(), mime) && info.Size() > 0 && info.Size() <= maxThumbnailDecodeBytes {
			bmp = decodeFileBitmapReserved(cleaned, lease)
		}
		candidates = append(candidates, Candidate{
			Name:         info.Name(),
			Size:         info.Size(),
			MIMEType:     mime,
			Path:         cleaned,
			Source:       SourcePath,
			Thumbnail:    bmp,
			ownedThumb:   bmp != nil,
			thumbChecked: true,
			modNano:      info.ModTime().UnixNano(),
		})
	}
	return candidates, skippedDirs
}

// PreparePNGBytes clones pngData, validates that it is a decodable PNG image,
// and decodes a bounded preview bitmap without touching UI state, making it safe
// to run on a background worker goroutine.
func PreparePNGBytes(name string, pngData []byte, locale string) (Candidate, bool) {
	cand, ok, _ := preparePNGBytes(name, bytes.Clone(pngData), locale, Rules{}, nil)
	return cand, ok
}

// pngData is owned by the caller; public callers clone before entering here.
func preparePNGBytes(name string, pngData []byte, locale string, rules Rules, lease *preparationLease) (Candidate, bool, bool) {
	if len(pngData) == 0 || lease.canceled() {
		return Candidate{}, false, false
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(pngData))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return Candidate{}, false, true
	}
	if locale == "" {
		locale = "zh-Hans"
	}
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		trimmed = i18n.Catalog.Format(locale, "dropzoneClipboardImage", nil)
	}
	var bmp *ui.Bitmap
	if MatchesAccept(rules.Accept, trimmed, "image/png") && (rules.MaxSize <= 0 || int64(len(pngData)) <= rules.MaxSize) {
		if len(pngData) <= maxThumbnailDecodeBytes && validBitmapDimensions(cfg.Width, cfg.Height) {
			if lease.canceled() {
				return Candidate{}, false, false
			}
			if lease.reserve(int64(cfg.Width) * int64(cfg.Height) * 4) {
				decoded, decErr := ui.DecodeBitmap(pngData)
				if decErr != nil {
					return Candidate{}, false, true
				}
				bmp = decoded
			}
		}
	}
	return Candidate{
		Name:         trimmed,
		Size:         int64(len(pngData)),
		MIMEType:     "image/png",
		Data:         pngData,
		Source:       SourceClipboardImage,
		Thumbnail:    bmp,
		ownedThumb:   bmp != nil,
		thumbChecked: true,
	}, true, false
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

// DrainAsync applies any ready background preparation batches in admission order
// on the calling UI thread without blocking on in-flight workers.
func (s *State) DrainAsync() bool {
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

// ForEach visits every selected item in display order without allocating or cloning
// in-memory Data bytes. Iteration stops early when fn returns false or if fn
// structurally mutates the selection (for example via Clear, Remove, Replace, or Add*).
func (s *State) ForEach(fn func(ItemSummary) bool) {
	if s == nil || fn == nil {
		return
	}
	gen := s.itemsGen
	for i := 0; i < len(s.items); i++ {
		if !fn(itemSummary(&s.items[i])) || s.itemsGen != gen {
			return
		}
	}
}

// Summaries returns lightweight metadata views for all selected items in display order
// without cloning in-memory Data bytes.
func (s *State) Summaries() []ItemSummary {
	if s == nil || len(s.items) == 0 {
		return nil
	}
	out := make([]ItemSummary, len(s.items))
	for i := range s.items {
		out[i] = itemSummary(&s.items[i])
	}
	return out
}

// ItemData returns a cloned copy of the in-memory bytes stored for the item with id.
// It returns nil, false when the item is missing or holds no in-memory bytes.
func (s *State) ItemData(id string) ([]byte, bool) {
	if s == nil || id == "" {
		return nil, false
	}
	idx := s.indexOf(id)
	if idx < 0 || len(s.items[idx].Data) == 0 {
		return nil, false
	}
	return bytes.Clone(s.items[idx].Data), true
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
	return len(s.ownedThumbs)
}

// PendingAsync reports whether background file or image preparation work is in flight
// or waiting to be drained onto the UI thread. Automatic batches apply in input order.
func (s *State) PendingAsync() bool {
	if s == nil {
		return false
	}
	s.asyncMu.Lock()
	defer s.asyncMu.Unlock()
	return s.asyncInFlight > 0 || len(s.asyncBatches) > 0
}

// FlushAsync waits for any in-flight background file or image preparation jobs
// to complete and applies their results on the calling UI thread.
func (s *State) FlushAsync() bool {
	if s == nil {
		return false
	}
	s.asyncMu.Lock()
	cond := s.condLocked()
	for s.asyncInFlight > 0 {
		cond.Wait()
	}
	s.asyncMu.Unlock()
	return s.drainAsync()
}

// AddPaths reads metadata (and bounded image thumbnails) from local or virtual dropped paths
// and adds them under the active validation rules. It never modifies or deletes files on disk.
// For off-UI-thread preparation in picker callbacks, call PreparePaths first and pass the slice
// to AddCandidates on the UI thread.
func (s *State) AddPaths(paths []string) []Item {
	if s == nil || s.closed || len(paths) == 0 {
		return nil
	}
	cands, skippedDirs := preparePathsWithStats(paths, s.effectiveLocale(), Rules{}, nil)
	if len(cands) == 0 && skippedDirs > 0 {
		s.SetError(s.msg("dropzoneFoldersUnsupported", nil))
		return nil
	}
	return s.AddCandidates(cands)
}

// AddPNGBytes adds a pasted or captured PNG image from memory, decoding a managed preview bitmap.
func (s *State) AddPNGBytes(name string, pngData []byte) (Item, bool) {
	if s == nil || s.closed || len(pngData) == 0 {
		return Item{}, false
	}
	cand, ok, invalid := preparePNGBytes(name, bytes.Clone(pngData), s.effectiveLocale(), s.rules, nil)
	if !ok {
		if invalid {
			s.SetError(s.msg("dropzoneInvalidClipboardImage", nil))
		}
		return Item{}, false
	}
	added := s.AddCandidates([]Candidate{cand})
	if len(added) == 0 {
		return Item{}, false
	}
	return added[0], true
}

// AddCandidates validates candidates against Accept, SingleFile, MaxFiles, and MaxSize,
// assigns unique item identities, decodes bounded image thumbnails, and starts uploads when configured.
func (s *State) AddCandidates(incoming []Candidate) []Item {
	return s.addCandidates(incoming, false)
}

func (s *State) addCandidates(incoming []Candidate, fromPreparationQueue bool) []Item {
	if s == nil || s.closed || len(incoming) == 0 {
		releasePreparedCandidates(incoming)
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
		} else {
			releaseCandidateThumb(&cand)
		}
	}

	single := s.rules.SingleFile
	upload := s.rules.OnUpload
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
			releaseCandidateThumb(&cand)
			continue
		}
		dupInKept := false
		for _, existing := range kept {
			if sameExistingPathObject(existing, cand) {
				dupInKept = true
				break
			}
		}
		if dupInKept {
			releaseCandidateThumb(&cand)
			continue
		}
		fresh = append(fresh, cand)
	}

	room := 1
	if !single {
		room = max(0, maxFiles-len(kept))
	}
	limit := min(len(fresh), room)
	for i := limit; i < len(fresh); i++ {
		releaseCandidateThumb(&fresh[i])
	}

	added := make([]Item, 0, limit)
	batchUsed := make(map[string]bool, limit)

	for _, cand := range fresh[:limit] {
		id := s.allocIDAvoiding(nil, batchUsed)
		batchUsed[id] = true

		source := cand.Source
		if source == SourceInitial {
			if cand.Path != "" {
				source = SourcePath
			} else {
				source = SourceMemory
			}
		}

		// Clone caller bytes BEFORE any DecodeBitmap call, because DecodeBitmap retains
		// its backing byte slice without copying to re-decode after ReleasePixels.
		var dataCopy []byte
		if len(cand.Data) > 0 {
			dataCopy = bytes.Clone(cand.Data)
		}
		cand.Data = dataCopy

		thumb, owned := s.resolveThumbnail(cand)
		if owned || s.ownedThumbs[thumb] > 0 {
			s.retainThumbnail(thumb)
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
		} else if upload != nil {
			status = StatusUploading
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
			category:  ClassifyFile(cand.Name, cand.MIMEType),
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
			firstName := strings.TrimSpace(incoming[0].Name)
			if firstName == "" && incoming[0].Path != "" {
				firstName = filepath.Base(incoming[0].Path)
			}
			s.errText = s.msg("dropzoneTypeRejectedSingle", map[string]any{"name": firstName})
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
		s.epoch++
		// Ordered preparation may still contain newer selections. An imperative
		// replacement supersedes all preparation already queued by the view.
		if !fromPreparationQueue {
			s.cancelPreparation()
		}
		for _, old := range s.items {
			s.releaseOwnedThumb(old.Thumbnail)
		}
		clear(s.items)
		s.items = append(s.items[:0], added...)
	} else {
		s.items = append(s.items, added...)
	}
	s.itemsGen++
	epoch := s.epoch
	if single {
		s.cancelAllUploads()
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
	if s.epoch == epoch {
		s.setAnnouncement(baseAnnounce)
		s.notifyChange()
	}

	for _, it := range added {
		if s.epoch != epoch {
			break // A host callback may have replaced the selection with reused IDs.
		}
		if it.Status == StatusUploading {
			s.beginUpload(it.ID, upload, false)
		}
	}
	if fromPreparationQueue {
		return nil // The view observes State directly and needs no extra data copies.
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
	cancel := s.cancels[id]
	delete(s.cancels, id)
	s.releaseOwnedThumb(removed.Thumbnail)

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
	if s.rules.OnRemove != nil {
		removed.Data = bytes.Clone(removed.Data)
		s.rules.OnRemove(removed)
	}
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
	s.setAnnouncement(s.msg("dropzoneAnnounceRetrying", map[string]any{"name": it.Name}))
	s.pendingFocusID = id
	s.pendingFocusPrompt = false
	s.beginUpload(id, s.rules.OnUpload, true)
	return true
}

// Replace directly overwrites the current attachment selection with items.
// Explicit replacement cancels superseded uploads, releases owned
// preview bitmaps, clears validation errors, and never concatenates or prompts for confirmation.
func (s *State) Replace(items []Item) {
	if s == nil || s.closed {
		return
	}
	s.epoch++
	s.cancelPreparation()
	s.errText = ""
	s.pendingFocusID = ""
	s.pendingFocusPrompt = false
	s.setNormalizedItems(items)
	s.cancelAllUploads()
	s.notifyChange()
}

// Clear directly empties the current attachment selection, canceling active uploads
// and releasing owned preview bitmaps without confirmation or host deletion.
func (s *State) Clear() {
	s.Replace(nil)
}

// Close cancels uploads and queued preparation, and releases owned previews.
// An already running OS read or image decode may finish, but its result is
// discarded and no subsequent file in that batch is prepared.
func (s *State) Close() {
	if s == nil || s.closed {
		return
	}
	s.closed = true
	s.epoch++
	s.cancelPreparation()
	s.releaseAllOwnedThumbs()
	s.items = nil
	s.itemsGen++
	s.rules = Rules{}
	s.cancelAllUploads()
}

func (s *State) condLocked() *sync.Cond {
	if s.asyncCond == nil {
		s.asyncCond = sync.NewCond(&s.asyncMu)
	}
	return s.asyncCond
}

func (s *State) cancelPreparation() {
	s.asyncMu.Lock()
	if s.asyncCancel != nil {
		close(s.asyncCancel)
		s.asyncCancel = nil
	}
	stale := s.asyncBatches
	s.asyncBatches = nil
	s.asyncMu.Unlock()
	for _, batch := range stale {
		// Workers from the superseded epoch no longer write to these slots.
		if batch.ready {
			releasePreparedBatch(batch)
		}
	}
}

func (s *State) finishAsyncBatch(svc ui.Services, batch *asyncPreparedBatch, prepared []Candidate, errorKey string) {
	s.asyncMu.Lock()
	current := !batch.lease.canceled()
	if current {
		batch.candidates = prepared
		batch.errorKey = errorKey
		batch.ready = true
	} else {
		s.asyncMu.Unlock()
		releasePreparedCandidates(prepared)
		batch.lease.release()
		s.asyncMu.Lock()
	}
	s.asyncInFlight--
	s.condLocked().Broadcast()
	s.asyncMu.Unlock()
	if current {
		svc.Invalidate()
	}
}

func (s *State) drainAsync() bool {
	if s == nil || s.closed || s.asyncDraining {
		return false
	}
	s.asyncDraining = true
	defer func() { s.asyncDraining = false }()

	applied := false
	for {
		s.asyncMu.Lock()
		if len(s.asyncBatches) == 0 || !s.asyncBatches[0].ready {
			s.asyncMu.Unlock()
			return applied
		}
		batch := s.asyncBatches[0]
		s.asyncBatches[0] = nil
		s.asyncBatches = s.asyncBatches[1:]
		if len(s.asyncBatches) == 0 {
			s.asyncBatches = nil
		}
		s.asyncMu.Unlock()

		if len(batch.candidates) > 0 {
			s.addCandidates(batch.candidates, true)
			applied = true
		} else if batch.errorKey != "" {
			s.SetError(s.msg(batch.errorKey, nil))
			applied = true
		}
		batch.lease.release()
	}
}

func (s *State) setAnnouncement(msg string) {
	s.announcement = msg
	if msg != "" {
		s.announceSeq++
	}
}

func (s *State) beginUpload(id string, upload UploadHandler, notifyStart bool) {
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
	if notifyStart {
		s.notifyChange()
		if !attempt.Active() {
			return
		}
	}
	if s.cancels == nil {
		s.cancels = make(map[string]func())
	}
	// The host may detach the row before returning its cancel callback.
	// Terminal receipts remove this marker before notifying the host.
	canceled := false
	s.cancels[id] = func() { canceled = true }
	cancel := upload(snapshot, attempt)
	if attempt.Active() {
		if cancel == nil {
			delete(s.cancels, id)
		} else {
			s.cancels[id] = cancel
		}
	} else if canceled && cancel != nil {
		cancel()
	}
}

func (s *State) setNormalizedItems(incoming []Item) {
	previousThumbs := s.ownedThumbs
	s.ownedThumbs = nil
	clear(s.items)
	s.items = s.items[:0]
	s.itemsGen++
	// First pass: reserve all explicit non-empty IDs and advance nextID past any "dz-<n>" IDs
	// so auto-generated IDs never collide with caller-supplied or restored items.
	reserved := make(map[string]bool, len(incoming))
	for _, raw := range incoming {
		trimmedID := strings.TrimSpace(raw.ID)
		if trimmedID == "" {
			continue
		}
		reserved[trimmedID] = true
		if n, ok := parseAutoID(trimmedID); ok && n > s.nextID {
			s.nextID = n
		}
	}

	used := make(map[string]bool, len(incoming))
	for _, raw := range incoming {
		cp := raw
		trimmedID := strings.TrimSpace(cp.ID)
		if trimmedID == "" || used[trimmedID] {
			trimmedID = s.allocIDAvoiding(reserved, used)
		}
		used[trimmedID] = true
		cp.ID = trimmedID
		if cp.MIMEType == "" {
			cp.MIMEType = InferMIMEType(cp.Name)
		}
		cp.category = ClassifyFile(cp.Name, cp.MIMEType)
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
				s.retainThumbnail(bmp)
			}
		} else if previousThumbs[cp.Thumbnail] > 0 {
			s.retainThumbnail(cp.Thumbnail)
		}
		cp.fresh = false
		s.items = append(s.items, cp)
	}
	for bmp := range previousThumbs {
		if s.ownedThumbs[bmp] == 0 {
			bmp.ReleasePixels()
		}
	}
}

func (s *State) resolveThumbnail(cand Candidate) (*ui.Bitmap, bool) {
	if cand.Thumbnail != nil {
		return cand.Thumbnail, cand.ownedThumb
	}
	if cand.thumbChecked || cand.ReadError != "" || !decodableBitmapExtension(cand.Name, cand.MIMEType) {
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

func decodeCandidateBytes(path string, clonedData []byte) *ui.Bitmap {
	if len(clonedData) > 0 {
		return decodeBoundedBitmap(clonedData)
	}
	if path != "" {
		return decodeFileBitmap(path)
	}
	return nil
}

func decodeFileBitmap(path string) *ui.Bitmap {
	return decodeFileBitmapReserved(path, nil)
}

func decodeFileBitmapReserved(path string, lease *preparationLease) *ui.Bitmap {
	if lease.canceled() {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.IsDir() || info.Size() <= 0 || info.Size() > maxThumbnailDecodeBytes {
		return nil
	}
	if lease.canceled() || !lease.reserve(info.Size()) {
		return nil
	}
	// Do not let a file growing after Stat exceed its encoded-byte reservation.
	raw, err := io.ReadAll(io.LimitReader(f, info.Size()+1))
	if err != nil || len(raw) == 0 || int64(len(raw)) > info.Size() || lease.canceled() {
		return nil
	}
	return decodeBoundedBitmapReserved(raw, lease)
}

func decodeBoundedBitmap(clonedData []byte) *ui.Bitmap {
	return decodeBoundedBitmapReserved(clonedData, nil)
}

func decodeBoundedBitmapReserved(clonedData []byte, lease *preparationLease) *ui.Bitmap {
	if len(clonedData) == 0 || len(clonedData) > maxThumbnailDecodeBytes {
		return nil
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(clonedData))
	if err != nil || !validBitmapDimensions(cfg.Width, cfg.Height) {
		return nil
	}
	if lease.canceled() || !lease.reserve(int64(cfg.Width)*int64(cfg.Height)*4) {
		return nil
	}
	bmp, err := ui.DecodeBitmap(clonedData)
	if err != nil {
		return nil
	}
	return bmp
}

func validBitmapDimensions(w, h int) bool {
	if w <= 0 || h <= 0 || w > maxThumbnailDimension || h > maxThumbnailDimension {
		return false
	}
	return int64(w)*int64(h) <= maxThumbnailPixels
}

func releaseCandidateThumb(cand *Candidate) {
	if cand != nil && cand.ownedThumb && cand.Thumbnail != nil {
		cand.Thumbnail.ReleasePixels()
		cand.Thumbnail = nil
		cand.ownedThumb = false
	}
}

func releasePreparedCandidates(candidates []Candidate) {
	for i := range candidates {
		releaseCandidateThumb(&candidates[i])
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

func (s *State) retainThumbnail(bmp *ui.Bitmap) {
	if s.ownedThumbs == nil {
		s.ownedThumbs = make(map[*ui.Bitmap]int)
	}
	s.ownedThumbs[bmp]++
}

func (s *State) releaseOwnedThumb(bmp *ui.Bitmap) {
	if n := s.ownedThumbs[bmp]; n == 1 {
		delete(s.ownedThumbs, bmp)
		bmp.ReleasePixels()
	} else if n > 1 {
		s.ownedThumbs[bmp]--
	}
}

func (s *State) releaseAllOwnedThumbs() {
	for bmp := range s.ownedThumbs {
		bmp.ReleasePixels()
	}
	s.ownedThumbs = nil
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

func (s *State) allocIDAvoiding(reserved, used map[string]bool) string {
	for {
		s.nextID++
		cand := fmt.Sprintf("dz-%d", s.nextID)
		if reserved[cand] || used[cand] || s.indexOf(cand) >= 0 {
			continue
		}
		if _, hasCancel := s.cancels[cand]; hasCancel {
			continue
		}
		return cand
	}
}

func parseAutoID(id string) (uint64, bool) {
	rest, ok := strings.CutPrefix(id, "dz-")
	if !ok || rest == "" {
		return 0, false
	}
	n, err := strconv.ParseUint(rest, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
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
	return i18n.Catalog.Format(s.effectiveLocale(), key, args)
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
