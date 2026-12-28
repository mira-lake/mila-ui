package diffviewercore

import (
	"math"
	"strconv"
	"strings"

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

// CountBounds collects visible pairs. Numeric order is not a width
// ordering for fallback fonts without tabular figures.
type CountBounds struct{ pairs [][2]uint64 }

// Reset starts a new scan and releases oversized storage after a large fold.
func (b *CountBounds) Reset(visible int) {
	if cap(b.pairs) > 256 && visible <= cap(b.pairs)/4 {
		b.pairs = nil
	} else {
		b.pairs = b.pairs[:0]
	}
}

// Observe includes a row's numeric values in the shared column measurement.
func (b *CountBounds) Observe(added, deleted uint64, status StatsStatus) {
	if IsCountedStatus(status) {
		b.pairs = append(b.pairs, [2]uint64{added, deleted})
	}
}

// CountWidthCache memoizes the individual widths for one font.
type CountWidthCache struct {
	font   FontKey
	widths [2]map[uint64]float32
}

func measured(text string, measure func(string) float32) (float32, bool) {
	if measure != nil {
		if w := measure(text); w >= 0 && kernelbase.IsFinite32(w) {
			return w, true
		}
	}
	return 0, false
}

// Resolve returns the widest signed count in the visible rows.
func (c *CountWidthCache) Resolve(font FontKey, bounds CountBounds, measure func(string) float32) float32 {
	if c.font != font {
		*c = CountWidthCache{font: font}
	}
	width := func(side int, n uint64) float32 {
		m := c.widths[side]
		if w, ok := m[n]; ok {
			return w
		}
		sign := "+"
		if side != 0 {
			sign = "−"
		}
		w, ok := measured(sign+strconv.FormatUint(n, 10), measure)
		if ok {
			if m == nil {
				m = make(map[uint64]float32)
				c.widths[side] = m
			}
			m[n] = w
		}
		return w
	}
	var w float32
	for _, pair := range bounds.pairs {
		w = max(w, width(0, pair[0]), width(1, pair[1]))
	}
	// Prune after measuring so a new count cannot evict later rows in
	// this scan. Allow one visible set of slack for incremental updates.
	limit := max(256, 2*len(bounds.pairs))
	for side, m := range c.widths {
		if len(m) <= limit {
			continue
		}
		live := make(map[uint64]float32, len(bounds.pairs))
		for _, pair := range bounds.pairs {
			n := pair[side]
			if width, ok := m[n]; ok {
				live[n] = width
			}
		}
		c.widths[side] = live
	}
	return w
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
	return "#" + strconv.FormatUint(uint64(max(0, index))+1, 10)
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
	// For deep paths, probe progressively longer suffixes, then bisect
	// the last interval. Prefixing another directory increases the width.
	if len(dir) < 128 {
		return pathcore.CompactDirectory(dir, maxWidth, func(s string) float32 {
			if s == dir {
				return fw
			}
			return measure(s)
		}), true
	}
	trimmed := strings.TrimRight(dir, "/")
	last := strings.LastIndexByte(trimmed, '/')
	if last <= 0 {
		return dir, true
	}
	starts := []int{last + 1}
	best := "…/" + trimmed[last+1:]
	lo, hi := 0, 1
	for {
		for len(starts) <= hi {
			prev := strings.LastIndexByte(trimmed[:starts[len(starts)-1]-1], '/')
			if prev <= 0 {
				break
			}
			starts = append(starts, prev+1)
		}
		if hi >= len(starts) {
			hi = len(starts)
			break
		}
		candidate := "…/" + trimmed[starts[hi]:]
		if !(measure(candidate) <= maxWidth) {
			break
		}
		best, lo, hi = candidate, hi, hi*2
	}
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		candidate := "…/" + trimmed[starts[mid]:]
		if measure(candidate) <= maxWidth {
			best, lo = candidate, mid
		} else {
			hi = mid
		}
	}
	return best, true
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
		c.nameW, c.nameValid = measured(name, measureName)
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
		c.dirW, c.dirValid = measured(dir, measureDir)
		c.dirCompactValid = false
	}
	dirW = c.dirW

	dirBudget := DirectoryBudget(listWidth, nameW, countWidth, spaceInline, trailingCount, hideFileIcons, hasKindColumn)
	cut := dirBudget >= 0 && dirBudget < dirW
	if !c.dirCompactValid || c.dirCut != cut || (c.dirBudget == 0) != (dirBudget == 0) || math.Abs(float64(c.dirBudget-dirBudget)) > 0.5 {
		c.dirBudget = dirBudget
		if dirBudget < 0 {
			c.displayDir = dir
			c.dirCut = false
		} else {
			valid := true
			c.displayDir, c.dirCut = CompactDirectoryPath(dir, dirW, dirBudget, func(text string) float32 {
				w, ok := measured(text, measureDir)
				if !ok {
					valid = false
					return math.MaxFloat32
				}
				return w
			})
			if !valid {
				c.dirCompactValid = false
				return nameW, dirW, c.displayDir, c.dirCut
			}
		}
		c.dirCompactValid = c.nameValid && c.dirValid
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
