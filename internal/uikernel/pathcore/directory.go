package pathcore

import "strings"

// LoadStatus reports the asynchronous loading outcome for a directory.
type LoadStatus uint8

const (
	// LoadIdle indicates no directory load has been started yet.
	LoadIdle LoadStatus = iota
	// LoadLoading indicates an asynchronous directory read is in flight.
	LoadLoading
	// LoadReady indicates directory entries are available.
	LoadReady
	// LoadPermissionDenied indicates the host cannot read the directory due to permissions.
	LoadPermissionDenied
	// LoadNotFound indicates the requested directory path does not exist.
	LoadNotFound
	// LoadError indicates an unexpected host or transport failure while loading.
	LoadError
)

// DirectoryResultInput carries pure fields from one host directory load reply.
type DirectoryResultInput struct {
	RequestID    uint64
	Path         string
	Status       LoadStatus
	ErrorMessage string
}

// DirectoryApplyOutcome describes how DirectoryTracker processed a load reply.
type DirectoryApplyOutcome struct {
	Accepted     bool
	KeepRetained bool
	Style        Style
	NormPath     string
	Status       LoadStatus
}

// DirectoryTracker owns pure asynchronous directory load state, request token
// guards, hidden-entry coverage checks, and retained-listing transitions.
type DirectoryTracker struct {
	Status                 LoadStatus
	LoadedDir              string
	LoadedIncludeHidden    bool
	RequestedDir           string
	RequestedIncludeHidden bool
	RetainedListing        bool
	ActiveLoadReq          uint64
	ErrorMessage           string
}

// InvalidateLoad clears any in-flight request token and retained refresh flag.
func (t *DirectoryTracker) InvalidateLoad() {
	if t == nil {
		return
	}
	t.ActiveLoadReq = 0
	t.RequestedDir = ""
	t.RequestedIncludeHidden = false
	t.RetainedListing = false
}

// Reset clears loaded and in-flight state back to LoadIdle.
func (t *DirectoryTracker) Reset() {
	if t == nil {
		return
	}
	t.InvalidateLoad()
	t.LoadedDir = ""
	t.LoadedIncludeHidden = false
	t.Status = LoadIdle
	t.ErrorMessage = ""
}

// LoadedCovers reports whether the currently loaded snapshot already satisfies
// dir and needHidden without requiring a new read.
func (t *DirectoryTracker) LoadedCovers(dir string, style Style, needHidden bool) bool {
	if t == nil || dir == "" {
		return false
	}
	return EqualPath(t.LoadedDir, dir, style) && t.Status != LoadIdle &&
		(t.Status != LoadReady || !needHidden || t.LoadedIncludeHidden)
}

// InFlightCovers reports whether an active request already satisfies dir and needHidden.
func (t *DirectoryTracker) InFlightCovers(dir string, style Style, needHidden bool) bool {
	if t == nil || dir == "" || t.ActiveLoadReq == 0 {
		return false
	}
	return EqualPath(dir, t.RequestedDir, style) && (!needHidden || t.RequestedIncludeHidden)
}

// NeedsLoad reports whether dir requires starting a new load request.
func (t *DirectoryTracker) NeedsLoad(dir string, style Style, needHidden bool) bool {
	if t == nil || dir == "" {
		return false
	}
	return !t.LoadedCovers(dir, style, needHidden) && !t.InFlightCovers(dir, style, needHidden)
}

// BeginRequest records an outgoing load request with reqID for dir. It returns
// the normalized path, whether the request targets the currently loaded listing,
// whether the prior listing is retained during refresh, and whether dir was valid.
func (t *DirectoryTracker) BeginRequest(reqID uint64, dir string, style Style, includeHidden, keepReady bool) (norm string, sameListing bool, retained bool, ok bool) {
	if t == nil {
		return "", false, false, false
	}
	norm = Normalize(dir, style)
	if norm == "" {
		return "", false, false, false
	}
	sameListing = EqualPath(t.LoadedDir, norm, style)
	t.RetainedListing = sameListing && (t.Status == LoadReady || t.RetainedListing)
	t.ActiveLoadReq = reqID
	t.RequestedDir = norm
	t.RequestedIncludeHidden = includeHidden
	if !keepReady {
		t.Status = LoadLoading
	}
	t.ErrorMessage = ""
	if !sameListing {
		t.LoadedDir = ""
		t.LoadedIncludeHidden = false
	}
	return norm, sameListing, t.RetainedListing, true
}

// ApplyResult validates and applies an asynchronous directory load response.
// Non-zero RequestID replies must match ActiveLoadReq and RequestedDir; terminal
// statuses consume ActiveLoadReq so duplicate or late packets are rejected.
func (t *DirectoryTracker) ApplyResult(res DirectoryResultInput, currentDir string, currentStyle Style) DirectoryApplyOutcome {
	if t == nil {
		return DirectoryApplyOutcome{}
	}
	if res.RequestID != 0 && res.RequestID != t.ActiveLoadReq {
		return DirectoryApplyOutcome{}
	}
	style := ResolveStyle(currentStyle, res.Path, currentDir)
	normPath := Normalize(res.Path, style)
	if res.RequestID != 0 && normPath == "" {
		normPath = t.RequestedDir
	}
	if t.RequestedDir != "" && normPath != "" && !EqualPath(normPath, t.RequestedDir, style) {
		return DirectoryApplyOutcome{}
	}

	status := res.Status
	if status == LoadIdle {
		status = LoadReady
	}
	if status == LoadLoading && t.RetainedListing && EqualPath(normPath, t.LoadedDir, style) {
		return DirectoryApplyOutcome{
			Accepted:     true,
			KeepRetained: true,
			Style:        style,
			NormPath:     normPath,
			Status:       status,
		}
	}
	t.RetainedListing = false

	if normPath != "" {
		t.LoadedDir = normPath
	}
	t.LoadedIncludeHidden = res.RequestID == 0 || t.RequestedIncludeHidden
	if status != LoadLoading {
		t.ActiveLoadReq = 0
	}
	t.Status = status
	t.ErrorMessage = strings.TrimSpace(res.ErrorMessage)
	return DirectoryApplyOutcome{
		Accepted: true,
		Style:    style,
		NormPath: normPath,
		Status:   status,
	}
}

// SeedFrom reuses other's ready snapshot metadata when it matches startDir and
// hidden visibility; otherwise it resets t to LoadIdle and returns false.
func (t *DirectoryTracker) SeedFrom(other DirectoryTracker, startDir string, style Style, showHidden bool) bool {
	if t == nil {
		return false
	}
	if startDir != "" && other.Status == LoadReady && EqualPath(other.LoadedDir, startDir, style) &&
		(!showHidden || other.LoadedIncludeHidden) {
		t.LoadedDir = other.LoadedDir
		t.LoadedIncludeHidden = other.LoadedIncludeHidden
		t.RequestedDir = other.LoadedDir
		t.RequestedIncludeHidden = other.LoadedIncludeHidden
		t.RetainedListing = false
		t.ActiveLoadReq = 0
		t.Status = LoadReady
		t.ErrorMessage = ""
		return true
	}
	t.Reset()
	return false
}

// MarkCreatedDir promotes a newly created directory to LoadReady and invalidates
// any overlapping stale load request for that path.
func (t *DirectoryTracker) MarkCreatedDir(createdPath string, showHidden bool) {
	if t == nil {
		return
	}
	t.InvalidateLoad()
	t.LoadedDir = createdPath
	t.LoadedIncludeHidden = showHidden
	t.Status = LoadReady
	t.ErrorMessage = ""
}

// NormalizeDirectoryEntries clones entries and fills or normalizes each entry's
// path relative to dir under style.
func NormalizeDirectoryEntries[T any](
	entries []T,
	dir string,
	style Style,
	readNamePath func(T) (name, path string),
	setPath func(*T, string),
) []T {
	if len(entries) == 0 {
		return nil
	}
	cloned := make([]T, len(entries))
	for i, e := range entries {
		if readNamePath != nil && setPath != nil {
			name, p := readNamePath(e)
			if p == "" && dir != "" && name != "" {
				setPath(&e, Join(dir, name, style))
			} else if p != "" {
				setPath(&e, Normalize(p, style))
			}
		}
		cloned[i] = e
	}
	return cloned
}
