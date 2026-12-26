package diffviewercore

import (
	"math"
	"strconv"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

const (
	// DefaultPreviewHeight is the fallback inline diff preview height in DIPs.
	DefaultPreviewHeight float32 = 220
	// RowMinHeight is the minimum height in DIPs of a turn-changes file row.
	RowMinHeight float32 = 36
	// RowActionSize is the square icon/action control height in DIPs.
	RowActionSize float32 = 24
	// KindSlotWidth is the fixed width reserved for the trailing A / D / R badge.
	KindSlotWidth float32 = 18
	// NarrowDirCutoff is the list width threshold in DIPs below which directory
	// budgets switch to a proportional narrow-column share.
	NarrowDirCutoff float32 = 360
)

// FileChangeKind mirrors how a file was affected during a turn.
type FileChangeKind uint8

const (
	// fileModified represents a regular modification to an existing file.
	fileModified FileChangeKind = iota
	// FileAdded marks a newly created file.
	FileAdded
	// FileDeleted marks a removed file.
	FileDeleted
	// FileRenamed marks a moved or renamed file.
	FileRenamed
)

// KindTone identifies the semantic status tone for a file-change badge.
type KindTone uint8

const (
	// zero KindTone indicates no badge is shown.
	_ KindTone = iota
	// KindToneSuccess selects the success tone (added files).
	KindToneSuccess
	// KindToneDanger selects the danger tone (deleted files).
	KindToneDanger
	// KindToneInfo selects the info tone (renamed files).
	KindToneInfo
)

// KindBadgeSpec describes the glyph, tooltip key, and tone of a file-change
// trailing marker.
type KindBadgeSpec struct {
	Glyph           string
	TipKey          string
	Tone            KindTone
	Show            bool
	HasPreviousPath bool
}

// ClassifyChangeKind resolves the trailing marker glyph, localization key, and
// semantic tone for a file change. Modified and unknown kinds hide the marker.
func ClassifyChangeKind(kind FileChangeKind, previousPath string) KindBadgeSpec {
	switch kind {
	case FileAdded:
		return KindBadgeSpec{Glyph: "A", TipKey: "turnChangesAdded", Tone: KindToneSuccess, Show: true}
	case FileDeleted:
		return KindBadgeSpec{Glyph: "D", TipKey: "turnChangesDeleted", Tone: KindToneDanger, Show: true}
	case FileRenamed:
		return KindBadgeSpec{
			Glyph:           "R",
			TipKey:          "turnChangesRenamed",
			Tone:            KindToneInfo,
			Show:            true,
			HasPreviousPath: previousPath != "",
		}
	default:
		return KindBadgeSpec{}
	}
}

// FileExpanded reports whether id is marked open in expanded.
func FileExpanded(expanded map[string]bool, id string) bool {
	if id == "" || expanded == nil {
		return false
	}
	return expanded[id]
}

// SetFileExpanded updates the open state for id in *expanded, allocating the
// map lazily on open and deleting the entry on close.
func SetFileExpanded(expanded *map[string]bool, id string, open bool) {
	if expanded == nil || id == "" {
		return
	}
	if !open {
		delete(*expanded, id)
		return
	}
	if *expanded == nil {
		*expanded = make(map[string]bool)
	}
	(*expanded)[id] = true
}

// ToggleFile flips the open state for id in *expanded.
func ToggleFile(expanded *map[string]bool, id string) {
	if expanded == nil || id == "" {
		return
	}
	SetFileExpanded(expanded, id, !FileExpanded(*expanded, id))
}

// CollapseFiles clears every open file entry from expanded.
func CollapseFiles(expanded map[string]bool) {
	clear(expanded)
}

// IdentityInput holds the fields that determine a turn-changes row's stable
// disambiguated key.
type IdentityInput struct {
	ID           string
	Path         string
	PreviousPath string
	Kind         FileChangeKind
}

const maxRetainedIdentityEntries = 256

// IdentityCache assigns and caches unified, collision-free row keys for both
// UI element identity and turn-changes ExpandedFile storage, reusing
// internal slices and maps across updates while bounding peak retained memory.
type IdentityCache struct {
	sigs            []IdentityInput
	keys            []string
	valid           bool
	peakEntries     int
	explicitIDCount map[string]int
	pathOnlyCount   map[string]int
	keyTotal        map[string]int
	seen            map[string]int
	used            map[string]struct{}
}

func (c *IdentityCache) clearScratchMaps(drop bool) {
	if drop {
		c.explicitIDCount = nil
		c.pathOnlyCount = nil
		c.keyTotal = nil
		c.seen = nil
		c.used = nil
		c.peakEntries = 0
		return
	}
	clear(c.explicitIDCount)
	clear(c.pathOnlyCount)
	clear(c.keyTotal)
	clear(c.seen)
	clear(c.used)
}

// Sync resolves collision-free row keys for n entries read via at. Unique
// explicit IDs (or unique Paths when ID is empty and does not collide with an
// explicit ID) keep their exact caller strings; duplicates are disambiguated
// by path/kind first so reordering preserves disclosure state, and
// indistinguishable duplicates or anonymous entries use isolated suffixes that
// never collide with any other row's final key.
func (c *IdentityCache) Sync(n int, at func(int) IdentityInput) []string {
	if n <= 0 || at == nil {
		if cap(c.sigs) > 0 {
			clear(c.sigs[:cap(c.sigs)])
			if cap(c.sigs) > maxRetainedIdentityEntries {
				c.sigs = nil
			} else {
				c.sigs = c.sigs[:0]
			}
		}
		c.keys = kernelbase.ResetStringSlice(c.keys, maxRetainedIdentityEntries)
		c.clearScratchMaps(c.peakEntries > maxRetainedIdentityEntries)
		c.valid = true
		return nil
	}
	if c.valid && len(c.sigs) == n {
		same := true
		for i := range n {
			if c.sigs[i] != at(i) {
				same = false
				break
			}
		}
		if same {
			return c.keys
		}
	}
	if cap(c.sigs) < n || (cap(c.sigs) > maxRetainedIdentityEntries && n <= cap(c.sigs)/4) {
		if cap(c.sigs) > 0 {
			clear(c.sigs[:cap(c.sigs)])
		}
		c.sigs = make([]IdentityInput, n)
	} else {
		oldLen := len(c.sigs)
		if n < oldLen {
			clear(c.sigs[n:oldLen])
		}
		c.sigs = c.sigs[:n]
	}
	for i := range n {
		c.sigs[i] = at(i)
	}
	if cap(c.keys) < n || (cap(c.keys) > maxRetainedIdentityEntries && n <= cap(c.keys)/4) {
		if cap(c.keys) > 0 {
			clear(c.keys[:cap(c.keys)])
		}
		c.keys = make([]string, n)
	} else {
		oldLen := len(c.keys)
		if n < oldLen {
			clear(c.keys[n:oldLen])
		}
		c.keys = c.keys[:n]
	}
	if c.peakEntries > maxRetainedIdentityEntries && n <= c.peakEntries/4 {
		c.clearScratchMaps(true)
	}
	if c.explicitIDCount == nil {
		c.explicitIDCount = make(map[string]int, n)
	} else {
		clear(c.explicitIDCount)
	}
	if c.pathOnlyCount == nil {
		c.pathOnlyCount = make(map[string]int, n)
	} else {
		clear(c.pathOnlyCount)
	}
	if c.keyTotal == nil {
		c.keyTotal = make(map[string]int, n)
	} else {
		clear(c.keyTotal)
	}
	if c.seen == nil {
		c.seen = make(map[string]int, n)
	} else {
		clear(c.seen)
	}
	if c.used == nil {
		c.used = make(map[string]struct{}, n)
	} else {
		clear(c.used)
	}

	for _, f := range c.sigs {
		if f.ID != "" {
			c.explicitIDCount[f.ID]++
		} else if f.Path != "" {
			c.pathOnlyCount[f.Path]++
		}
	}
	for i, f := range c.sigs {
		var key string
		switch {
		case f.ID != "":
			if c.explicitIDCount[f.ID] == 1 {
				key = f.ID
			} else {
				key = "\x00id:" + f.ID + "\x00path:" + f.Path + "\x00prev:" + f.PreviousPath + "\x00kind:" + strconv.Itoa(int(f.Kind))
			}
		case f.Path != "":
			if c.explicitIDCount[f.Path] == 0 && c.pathOnlyCount[f.Path] == 1 {
				key = f.Path
			} else {
				key = "\x00path:" + f.Path + "\x00prev:" + f.PreviousPath + "\x00kind:" + strconv.Itoa(int(f.Kind))
			}
		default:
			key = "\x00anon#" + strconv.Itoa(i)
		}
		c.keys[i] = key
		c.keyTotal[key]++
	}
	// Reserve every already-unique base key (including exact caller IDs) before
	// assigning occurrence suffixes so a suffixed key can never collide with an
	// explicit caller ID such as K+"\x00occ#0".
	for _, key := range c.keys {
		if c.keyTotal[key] == 1 {
			c.used[key] = struct{}{}
		}
	}
	for i, key := range c.keys {
		if c.keyTotal[key] > 1 {
			occ := c.seen[key]
			var cand string
			for {
				cand = key + "\x00occ#" + strconv.Itoa(occ)
				occ++
				if _, taken := c.used[cand]; !taken {
					break
				}
			}
			c.seen[key] = occ
			c.used[cand] = struct{}{}
			c.keys[i] = cand
		}
	}
	c.peakEntries = max(c.peakEntries, n, len(c.explicitIDCount), len(c.pathOnlyCount), len(c.keyTotal), len(c.seen), len(c.used))
	c.clearScratchMaps(false)
	c.valid = true
	return c.keys
}

// TurnTitleSpec specifies either a caller-supplied literal card title or the
// localization key matching the file count.
type TurnTitleSpec struct {
	Literal string
	Key     string
}

// ResolveTurnTitle selects the literal override or localized title key for a
// turn changes card with count files.
func ResolveTurnTitle(count int, override string) TurnTitleSpec {
	if override != "" {
		return TurnTitleSpec{Literal: override}
	}
	if count <= 0 {
		return TurnTitleSpec{Key: "turnChangesEmpty"}
	}
	if count == 1 {
		return TurnTitleSpec{Key: "turnChangesTitleSingle"}
	}
	return TurnTitleSpec{Key: "turnChangesTitle"}
}

// ResolveShowMoreKey selects the localization key for the overflow disclosure
// footer toggle.
func ResolveShowMoreKey(showingAll bool, hiddenCount int) string {
	if showingAll {
		return "turnChangesShowLess"
	}
	if hiddenCount == 1 {
		return "turnChangesShowMoreSingle"
	}
	return "turnChangesShowMore"
}

// TurnVisibility holds the derived card disclosure, overflow slice bounds, and
// body animation opacity for one turn-changes card build frame.
type TurnVisibility struct {
	Disclosable  bool
	Expanded     bool
	BodyVisible  bool
	HasOverflow  bool
	ShowingAll   bool
	VisibleCount int
	HiddenCount  int
	BodyOpacity  float32
}

// ResolveTurnVisibility computes card expandability, body visibility, overflow
// slicing, and disclosure opacity from fileCount, visibleLimit, state flags,
// and animation progress.
func ResolveTurnVisibility(
	fileCount, visibleLimit int,
	hasState, stateExpanded, stateShowAll bool,
	progress float32,
) TurnVisibility {
	fileCount = max(0, fileCount)
	disclosable := hasState && fileCount > 0
	expanded := fileCount > 0 && (!hasState || stateExpanded)
	prog := kernelbase.Clamp01(progress)
	bodyVisible := fileCount > 0 && (expanded || prog > 0)
	hasOverflow := hasState && visibleLimit > 0 && fileCount > visibleLimit
	showingAll := !hasState || stateShowAll
	visibleCount := fileCount
	if hasOverflow && !showingAll {
		visibleCount = visibleLimit
	}
	return TurnVisibility{
		Disclosable:  disclosable,
		Expanded:     expanded,
		BodyVisible:  bodyVisible,
		HasOverflow:  hasOverflow,
		ShowingAll:   showingAll,
		VisibleCount: visibleCount,
		HiddenCount:  fileCount - visibleCount,
		BodyOpacity:  kernelbase.Clamp01((prog - .2) / .8),
	}
}

// FocusRecoveryTarget identifies where keyboard focus should recover when a
// previously focused file row disappears or is folded behind VisibleLimit.
type FocusRecoveryTarget uint8

const (
	// FocusRecoverNone leaves keyboard focus unchanged.
	FocusRecoverNone FocusRecoveryTarget = iota
	// FocusRecoverHeader moves keyboard focus to the card header trigger.
	FocusRecoverHeader
	// FocusRecoverToggleMore moves keyboard focus to the show-more/less toggle.
	FocusRecoverToggleMore
)

// ResolveTurnFocusRecovery determines whether keyboard focus inside an
// expanded turn-changes body must recover to the fold toggle or card header.
func ResolveTurnFocusRecovery(
	allKeys []string,
	visibleCount int,
	focusedRowKey string,
	expanded, disabled, bodyHadFocus, footerFocused, hasOverflow, hasState, disclosable bool,
) FocusRecoveryTarget {
	if !expanded || disabled || !bodyHadFocus || footerFocused || focusedRowKey == "" {
		return FocusRecoverNone
	}
	visibleCount = min(max(0, visibleCount), len(allKeys))
	focusedVisible, focusedFolded := false, false
	for i, key := range allKeys {
		if key != focusedRowKey {
			continue
		}
		if i < visibleCount {
			focusedVisible = true
		} else {
			focusedFolded = true
		}
		break
	}
	// If keyboard focus lived inside a row that was externally removed or
	// folded behind VisibleLimit, recover cleanly to the fold toggle (when
	// folded) or card header (when deleted).
	if focusedVisible {
		return FocusRecoverNone
	}
	if focusedFolded && hasOverflow && hasState {
		return FocusRecoverToggleMore
	}
	if disclosable {
		return FocusRecoverHeader
	}
	return FocusRecoverNone
}

// FontKey identifies the UI typography parameters that invalidate cached text
// width measurements in a turn-changes summary card.
type FontKey struct {
	Font     string
	FontSize float32
	Zoom     float32
}

// CountBounds tracks the maximum numeric added and deleted values across
// visible rows so all rows share one aligned numeric column width.
type CountBounds struct {
	MaxAdd     uint64
	MaxDel     uint64
	HasNumeric bool
}

// Observe incorporates one row's counts and status into the numeric column
// maxima.
func (b *CountBounds) Observe(added, deleted uint64, status StatsStatus) {
	if !IsCountedStatus(status) {
		return
	}
	b.HasNumeric = true
	if added > b.MaxAdd {
		b.MaxAdd = added
	}
	if deleted > b.MaxDel {
		b.MaxDel = deleted
	}
}

// CountWidthCache memoizes the shared numeric column width across warm frames
// while font parameters and column maxima remain unchanged.
type CountWidthCache struct {
	font       FontKey
	maxAdd     uint64
	maxDel     uint64
	hasNumeric bool
	width      float32
	valid      bool
}

// Resolve returns the cached numeric column width or measures "+MaxAdd" and
// "−MaxDel" via measure when invalidated.
func (c *CountWidthCache) Resolve(font FontKey, bounds CountBounds, measure func(string) float32) float32 {
	if c.valid &&
		c.font == font &&
		c.hasNumeric == bounds.HasNumeric &&
		c.maxAdd == bounds.MaxAdd &&
		c.maxDel == bounds.MaxDel {
		return c.width
	}
	var width float32
	if bounds.HasNumeric && measure != nil {
		width = kernelbase.NonNegFinite32(measure("+" + strconv.FormatUint(bounds.MaxAdd, 10)))
		if delW := kernelbase.NonNegFinite32(measure("−" + strconv.FormatUint(bounds.MaxDel, 10))); delW > width {
			width = delW
		}
	}
	c.font = font
	c.maxAdd = bounds.MaxAdd
	c.maxDel = bounds.MaxDel
	c.hasNumeric = bounds.HasNumeric
	c.width = width
	c.valid = true
	return width
}

// ResolvePreviewHeight clamps non-positive, NaN, or infinite preview heights
// to DefaultPreviewHeight.
func ResolvePreviewHeight(h float32) float32 {
	return kernelbase.PosFiniteOrDefault32(h, DefaultPreviewHeight)
}

// SplitChangePath splits a repository-relative or platform path into its base
// filename and normalized slash-separated parent directory via pathcore.
func SplitChangePath(raw string) (name, dir string) {
	return pathcore.SplitDisplayPath(raw)
}

// ResolveRowDisplayName selects the visible primary label for a file row,
// falling back from split basename to ID to 1-based positional index.
func ResolveRowDisplayName(name, id string, index int) string {
	if name != "" {
		return name
	}
	if id != "" {
		return id
	}
	return "#" + strconv.Itoa(max(0, index)+1)
}

// ResolveFileTooltip resolves the plain tooltip/caption text for a file change
// or signals that the caller must localize "renamed from <previousPath>" when
// a renamed entry has no new Path.
func ResolveFileTooltip(kind FileChangeKind, path, previousPath string) (literal string, needsRenamedFrom bool) {
	if kind == FileRenamed && previousPath != "" {
		if path != "" {
			return previousPath + " → " + path, false
		}
		return "", true
	}
	return path, false
}

// DirectoryBudget computes the maximum horizontal budget in DIPs available to
// the directory caption in a turn-changes row, returning -1 when listWidth is
// not yet known.
func DirectoryBudget(
	listWidth, nameW, countWidth, spaceInline float32,
	trailingCount int,
	hideFileIcons, hasKindColumn bool,
) float32 {
	if !kernelbase.PosFinite32(listWidth) {
		return -1
	}
	if listWidth < NarrowDirCutoff {
		return max(float32(56), listWidth*0.24)
	}
	nw := kernelbase.NonNegFinite32(nameW)
	cw := kernelbase.NonNegFinite32(countWidth)
	si := kernelbase.NonNegFinite32(spaceInline)
	tc := max(0, trailingCount)
	fixedW := float32(28) + nw + cw*2 + float32(tc)*28 + 48
	if !hideFileIcons {
		fixedW += 20
	}
	if hasKindColumn {
		fixedW += KindSlotWidth + si
	}
	return max(float32(0), listWidth-fixedW)
}

// CompactDirectoryPath shortens a long slash-separated directory path to fit
// within maxWidth DIPs while preserving trailing parent segments so narrow
// conversation columns keep the nearest folder context legible. It also reports
// whether the directory exceeds maxWidth (including single-segment directories
// or zero-width budgets that rely on text ellipsis).
func CompactDirectoryPath(dir string, fullWidth, maxWidth float32, measure func(string) float32) (display string, truncated bool) {
	if dir == "" || !kernelbase.IsFinite32(maxWidth) {
		return dir, false
	}
	fw := kernelbase.NonNegFinite32(fullWidth)
	if maxWidth <= 0 {
		return dir, fw > 0
	}
	if fw <= maxWidth {
		return dir, false
	}
	if measure == nil {
		return dir, true
	}
	wrapped := func(s string) float32 {
		if s == dir {
			return fw
		}
		return measure(s)
	}
	return pathcore.CompactDirectory(dir, maxWidth, wrapped), true
}

// RowMeasureCache memoizes filename width, full directory width, and compacted
// directory display text for one turn-changes file row across frames.
type RowMeasureCache struct {
	font            FontKey
	nameValid       bool
	name            string
	nameW           float32
	dirValid        bool
	dir             string
	dirW            float32
	dirCompactValid bool
	dirBudget       float32
	displayDir      string
	dirCut          bool
}

// Resolve returns cached or freshly measured filename/directory widths and
// compacted directory display text for one turn-changes file row.
func (c *RowMeasureCache) Resolve(
	font FontKey,
	name, dir string,
	listWidth, countWidth, spaceInline float32,
	trailingCount int,
	hideFileIcons, hasKindColumn bool,
	measureName func(string) float32,
	measureDir func(string) float32,
) (nameW, dirW float32, displayDir string, dirCut bool) {
	if c.font != font {
		c.font = font
		c.nameValid = false
		c.dirValid = false
		c.dirCompactValid = false
	}
	if !c.nameValid || c.name != name {
		c.name = name
		if measureName != nil {
			c.nameW = kernelbase.NonNegFinite32(measureName(name))
		} else {
			c.nameW = 0
		}
		c.nameValid = true
		c.dirCompactValid = false
	}
	nameW = c.nameW

	if dir == "" {
		c.dir = ""
		c.dirW = 0
		c.dirValid = true
		c.displayDir = ""
		c.dirCut = false
		c.dirCompactValid = true
		return nameW, 0, "", false
	}
	if !c.dirValid || c.dir != dir {
		c.dir = dir
		if measureDir != nil {
			c.dirW = kernelbase.NonNegFinite32(measureDir(dir))
		} else {
			c.dirW = 0
		}
		c.dirValid = true
		c.dirCompactValid = false
	}
	dirW = c.dirW

	dirBudget := DirectoryBudget(listWidth, nameW, countWidth, spaceInline, trailingCount, hideFileIcons, hasKindColumn)
	if !c.dirCompactValid || math.Abs(float64(c.dirBudget-dirBudget)) > 0.5 {
		c.dirBudget = dirBudget
		if dirBudget < 0 {
			c.displayDir = dir
			c.dirCut = false
		} else {
			c.displayDir, c.dirCut = CompactDirectoryPath(dir, dirW, dirBudget, measureDir)
		}
		c.dirCompactValid = true
	}
	return nameW, dirW, c.displayDir, c.dirCut
}

// ShouldShowRowTooltip reports whether a file row needs a path tooltip because
// its directory or filename was shortened (by compaction or visual ellipsis)
// or because the file was renamed with a previous path.
func ShouldShowRowTooltip(
	tooltip, dir string,
	dirCut bool,
	nameW, nameBoundW, dirW, dirBoundW float32,
	kind FileChangeKind,
	previousPath string,
) bool {
	if tooltip == "" {
		return false
	}
	nameCut := kernelbase.PosFinite32(nameBoundW) && kernelbase.IsFinite32(nameW) && nameW > nameBoundW+0.5
	dirLayoutCut := dir != "" && kernelbase.PosFinite32(dirBoundW) && kernelbase.IsFinite32(dirW) && dirW > dirBoundW+0.5
	return dirCut || dirLayoutCut || nameCut || (kind == FileRenamed && previousPath != "")
}
