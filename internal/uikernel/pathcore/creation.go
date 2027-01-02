package pathcore

import "strings"

// CreatePolicy controls how new directories may be created within a path picker.
type CreatePolicy uint8

const (
	// CreateExplicit exposes inline folder creation without auto-creating typed paths on confirm.
	CreateExplicit CreatePolicy = iota
	// CreateForbidden hides folder creation and blocks confirmation of nonexistent paths.
	CreateForbidden
	// CreateAuto exposes inline folder creation and permits confirming typed nonexistent directories.
	CreateAuto
)

// CreationName normalizes a proposed folder name according to style.
// On Windows, surrounding whitespace is trimmed; on POSIX it is preserved.
func CreationName(name string, style Style) string {
	if style == StyleWindows {
		return strings.TrimSpace(name)
	}
	return name
}

// CreatePlan holds the resolved parent, folder name, full path, and optional
// explicit missing-target directory for a folder creation request.
type CreatePlan struct {
	ParentPath string
	NormParent string
	Name       string
	FullPath   string
	TargetDir  string
}

// PlanCreateTarget resolves the target path and name for creating a folder
// inside parentDir, or directly at targetDir when creating a missing browsed path.
func PlanCreateTarget(parentDir, name, targetDir string, style Style) CreatePlan {
	plan := CreatePlan{
		ParentPath: parentDir,
		NormParent: Normalize(parentDir, style),
		Name:       name,
	}
	if targetDir != "" {
		plan.FullPath = Normalize(targetDir, style)
		plan.TargetDir = plan.FullPath
		return plan
	}
	plan.Name = CreationName(name, style)
	plan.FullPath = Join(parentDir, plan.Name, style)
	return plan
}

// CreateOutcomeKind classifies how a host CreateResult affects picker state.
type CreateOutcomeKind uint8

const (
	// CreateIgnored indicates a stale or mismatched create reply that was rejected.
	CreateIgnored CreateOutcomeKind = iota
	// CreateError indicates the host reported a creation error message.
	CreateError
	// CreateBecameCurrentDir indicates the missing current directory was created and became ready.
	CreateBecameCurrentDir
	// CreateInsertInLoadedDir indicates a new child directory should be inserted into the loaded listing.
	CreateInsertInLoadedDir
	// CreateCompleted indicates creation succeeded outside the currently loaded listing.
	CreateCompleted
)

// CreateResultInput carries pure fields from a host folder creation response.
type CreateResultInput struct {
	RequestID    uint64
	ParentPath   string
	CreatedPath  string
	EntryName    string
	EntryPath    string
	ErrorMessage string
}

// CreateApplyOutcome summarizes the validated state transition for a creation reply.
type CreateApplyOutcome struct {
	Kind           CreateOutcomeKind
	Style          Style
	ParentPath     string
	CreatedPath    string
	EntryName      string
	ErrorMessage   string
	RetainedParent bool
}

// CreateTracker owns pure inline folder creation draft state and asynchronous
// request sequence validation.
type CreateTracker struct {
	Open          bool
	Draft         string
	Error         string
	Pending       bool
	ActiveReq     uint64
	ParentDir     string
	TargetDir     string
	requestedPath string
}

// Invalidate clears any in-flight creation request token and optionally closes
// the inline draft row.
func (c *CreateTracker) Invalidate(closeRow bool) {
	if c == nil {
		return
	}
	c.ActiveReq = 0
	c.ParentDir = ""
	c.TargetDir = ""
	c.requestedPath = ""
	c.Pending = false
	if closeRow {
		c.Open = false
		c.Draft = ""
		c.Error = ""
	}
}

// BeginDraft opens the inline folder-creation draft with initialName and
// invalidates any prior in-flight request.
func (c *CreateTracker) BeginDraft(initialName string, style Style) {
	if c == nil {
		return
	}
	c.Invalidate(false)
	c.Open = true
	c.Draft = CreationName(initialName, style)
	c.Error = ""
}

// BeginRequest records an outgoing creation request with reqID and returns its
// resolved CreatePlan.
func (c *CreateTracker) BeginRequest(reqID uint64, parentDir, name, targetDir string, style Style) CreatePlan {
	plan := PlanCreateTarget(parentDir, name, targetDir, style)
	if c == nil {
		return plan
	}
	c.ActiveReq = reqID
	c.ParentDir = plan.NormParent
	c.TargetDir = plan.TargetDir
	c.requestedPath = plan.FullPath
	c.Pending = true
	c.Error = ""
	return plan
}

// ApplyResult validates and applies a host folder creation response against
// active request guards and directory state.
func (c *CreateTracker) ApplyResult(
	res CreateResultInput,
	dir *DirectoryTracker,
	currentDir string,
	currentStyle Style,
) CreateApplyOutcome {
	if c == nil || (res.RequestID != 0 && res.RequestID != c.ActiveReq) {
		return CreateApplyOutcome{Kind: CreateIgnored}
	}
	// An unsubmitted draft has no request that a host reply can complete.
	if c.Open && !c.Pending {
		return CreateApplyOutcome{Kind: CreateIgnored}
	}
	style := ResolveStyle(currentStyle, res.CreatedPath, res.ParentPath, currentDir)
	createdPath := Normalize(res.CreatedPath, style)
	parentPath := Normalize(res.ParentPath, style)
	msg := strings.TrimSpace(res.ErrorMessage)
	if createdPath == "" && parentPath != "" && res.EntryName != "" && msg == "" {
		createdPath = Join(parentPath, res.EntryName, style)
	}
	// Hosts may omit the token for a successful creation. While a request
	// is pending, only its planned path can identify such a reply.
	if res.RequestID == 0 && c.Pending && (msg != "" || !EqualPath(createdPath, c.requestedPath, style)) {
		return CreateApplyOutcome{Kind: CreateIgnored}
	}
	name := baseNormalized(createdPath, style)
	actualParent, hasParent := parentNormalized(createdPath, style)
	// Only a relative leaf can have an implicit parent. Unresolved parent
	// steps have no parent to navigate to and cannot name a created child.
	if !hasParent && name != "" && name == createdPath && name != "." && name != ".." && !IsAbsolute(createdPath, style) {
		actualParent, hasParent = ".", true
	}
	if parentPath == "" && hasParent {
		parentPath = actualParent
	}
	if msg == "" {
		if !hasParent || !EqualPath(parentPath, actualParent, style) ||
			(c.TargetDir != "" && !EqualPath(createdPath, c.TargetDir, style)) ||
			(res.EntryPath != "" && !EqualPath(createdPath, res.EntryPath, style)) ||
			(res.EntryName != "" && !equalName(name, res.EntryName, style)) {
			return CreateApplyOutcome{Kind: CreateIgnored}
		}
		if res.EntryName != "" {
			name = res.EntryName
		}
	}

	status := LoadIdle
	loadedDir := ""
	requestedDir := ""
	retainedListing := false
	if dir != nil {
		status = dir.Status
		loadedDir = dir.LoadedDir
		requestedDir = dir.RequestedDir
		retainedListing = dir.RetainedListing
	}

	if c.Pending {
		if c.ParentDir != "" && parentPath != "" && !EqualPath(parentPath, c.ParentDir, style) {
			return CreateApplyOutcome{Kind: CreateIgnored}
		}
		matchesCurrent := currentDir == "" ||
			EqualPath(currentDir, c.ParentDir, style) ||
			(c.TargetDir != "" && EqualPath(currentDir, c.TargetDir, style))
		if c.ParentDir != "" && !matchesCurrent {
			return CreateApplyOutcome{Kind: CreateIgnored}
		}
	} else {
		matchesCurrent := currentDir == "" ||
			EqualPath(parentPath, currentDir, style) ||
			(createdPath != "" &&
				status == LoadNotFound &&
				EqualPath(createdPath, currentDir, style))
		if parentPath != "" && !matchesCurrent {
			return CreateApplyOutcome{Kind: CreateIgnored}
		}
	}

	targetDir := c.TargetDir
	c.Invalidate(false)
	if msg != "" {
		c.Error = msg
		return CreateApplyOutcome{
			Kind:         CreateError,
			Style:        style,
			ParentPath:   parentPath,
			CreatedPath:  createdPath,
			ErrorMessage: msg,
		}
	}

	c.Open = false
	c.Draft = ""
	c.Error = ""

	if (status == LoadNotFound || (targetDir != "" && status == LoadLoading)) &&
		(targetDir == "" || EqualPath(createdPath, targetDir, style)) &&
		EqualPath(createdPath, currentDir, style) {
		return CreateApplyOutcome{
			Kind:        CreateBecameCurrentDir,
			Style:       style,
			ParentPath:  parentPath,
			CreatedPath: createdPath,
			EntryName:   name,
		}
	}

	retainedParent := retainedListing && EqualPath(parentPath, requestedDir, style)
	if EqualPath(parentPath, loadedDir, style) && (status == LoadReady || retainedParent) {
		return CreateApplyOutcome{
			Kind:           CreateInsertInLoadedDir,
			Style:          style,
			ParentPath:     parentPath,
			CreatedPath:    createdPath,
			EntryName:      name,
			RetainedParent: retainedParent,
		}
	}

	return CreateApplyOutcome{
		Kind:        CreateCompleted,
		Style:       style,
		ParentPath:  parentPath,
		CreatedPath: createdPath,
		EntryName:   name,
	}
}

// FindEqualPathIndex returns the index of the first item in [0, count) whose
// path matches target under style, or -1 when absent.
func FindEqualPathIndex(count int, pathAt func(int) string, target string, style Style) int {
	if count <= 0 || pathAt == nil {
		return -1
	}
	for i := range count {
		if EqualPath(pathAt(i), target, style) {
			return i
		}
	}
	return -1
}

// TargetInput supplies pure session inputs for ResolveTarget.
type TargetInput struct {
	Status             LoadStatus
	FileMode           bool
	CreatePolicy       CreatePolicy
	Style              Style
	Parts              InputParts
	HasActive          bool
	ActivePath         string
	ActiveName         string
	ActiveIsDir        bool
	ActiveSelectable   bool
	HasExistingSibling bool
	ExistingName       string
	ExistingIsDir      bool
}

// ResolvedTarget describes the effective selection, drill-down, or creation
// target for the current picker state.
type ResolvedTarget struct {
	Path        string
	Name        string
	IsDir       bool
	CanConfirm  bool
	WillCreate  bool
	NotFound    bool
	EnterDrills bool
	DrillPath   string
}

// ResolveTarget determines whether the current input and active row can be
// confirmed, drilled into, created under CreateAuto, or reported as not found.
func ResolveTarget(in TargetInput) ResolvedTarget {
	style := in.Style
	parts := in.Parts
	switch in.Status {
	case LoadLoading, LoadPermissionDenied, LoadError:
		return ResolvedTarget{
			Path:       parts.FullTarget,
			Name:       BaseName(parts.FullTarget, style),
			IsDir:      !in.FileMode,
			CanConfirm: false,
		}
	case LoadNotFound:
		style = ResolveStyle(style, parts.FullTarget)
		target := Normalize(parts.FullTarget, style)
		name := baseNormalized(target, style)
		if !in.FileMode && in.CreatePolicy == CreateAuto &&
			(parts.Query == "" || validateSegment(parts.Query, style) == NameOK) &&
			validMissingPath(target, style) {
			return ResolvedTarget{
				Path:       parts.FullTarget,
				Name:       name,
				IsDir:      true,
				CanConfirm: true,
				WillCreate: true,
			}
		}
		return ResolvedTarget{
			Path:       parts.FullTarget,
			Name:       name,
			IsDir:      !in.FileMode,
			CanConfirm: false,
			NotFound:   true,
		}
	}

	if in.HasActive {
		if !in.FileMode {
			return ResolvedTarget{
				Path:       in.ActivePath,
				Name:       in.ActiveName,
				IsDir:      true,
				CanConfirm: in.ActiveSelectable,
			}
		}
		if in.ActiveIsDir {
			return ResolvedTarget{
				Path:        in.ActivePath,
				Name:        in.ActiveName,
				IsDir:       true,
				CanConfirm:  false,
				EnterDrills: true,
				DrillPath:   in.ActivePath,
			}
		}
		return ResolvedTarget{
			Path:       in.ActivePath,
			Name:       in.ActiveName,
			IsDir:      false,
			CanConfirm: in.ActiveSelectable,
		}
	}

	if parts.Query == "" {
		if !in.FileMode && parts.Dir != "" {
			return ResolvedTarget{
				Path:       parts.Dir,
				Name:       BaseName(parts.Dir, style),
				IsDir:      true,
				CanConfirm: in.Status == LoadReady || in.Status == LoadIdle,
			}
		}
		return ResolvedTarget{
			Path:       parts.Dir,
			Name:       BaseName(parts.Dir, style),
			IsDir:      false,
			CanConfirm: false,
		}
	}

	query := parts.Query
	if in.HasExistingSibling {
		return ResolvedTarget{
			Path:       parts.FullTarget,
			Name:       in.ExistingName,
			IsDir:      in.ExistingIsDir,
			CanConfirm: false,
			WillCreate: false,
			NotFound:   false,
		}
	}

	if !in.FileMode && in.CreatePolicy == CreateAuto && validateSegment(query, style) == NameOK {
		return ResolvedTarget{
			Path:       parts.FullTarget,
			Name:       query,
			IsDir:      true,
			CanConfirm: true,
			WillCreate: true,
		}
	}
	return ResolvedTarget{
		Path:       parts.FullTarget,
		Name:       query,
		IsDir:      !in.FileMode,
		CanConfirm: false,
		NotFound:   true,
	}
}
