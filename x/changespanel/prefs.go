package changespanel

import "github.com/mira-lake/mila-ui/internal/uikernel/threadcore"

// IndexPosition selects which side of Panel hosts the docked file index.
// The zero value normalizes to IndexRight.
type IndexPosition string

const (
	// IndexRight places the docked file index on the right side.
	IndexRight IndexPosition = "right"
	// IndexLeft places the docked file index on the left side.
	IndexLeft IndexPosition = "left"
)

// DiffSplitPreference selects the preferred diff layout in Panel.
// The zero value normalizes to DiffSplitUnified.
type DiffSplitPreference string

const (
	// DiffSplitUnified renders unified diffs at all widths.
	DiffSplitUnified DiffSplitPreference = "unified"
	// DiffSplitSideBySide renders side-by-side split diffs when stream width permits.
	DiffSplitSideBySide DiffSplitPreference = "split"
)

func normalizeDiffSplitPreference(mode DiffSplitPreference) DiffSplitPreference {
	return DiffSplitPreference(threadcore.NormalizeDiffSplitPreference(threadcore.DiffSplitPreference(mode)))
}

// Prefs stores persistent Panel diff and file-index view preferences.
// Its zero value selects tree mode, noise-file separation ON, unified diff,
// and right-docked file index at default width, and marshals to "{}".
type Prefs struct {
	// ListMode switches the file index between tree view (false) and flat list view (true).
	ListMode bool `json:"list_mode,omitempty"`
	// HideTests hides entries whose File.IsTest is true.
	HideTests bool `json:"hide_tests,omitempty"`
	// DisableNoiseGrouping keeps generated and lock files inline instead of grouping them at the bottom.
	DisableNoiseGrouping bool `json:"disable_noise_grouping,omitempty"`
	// IgnoreWhitespace suppresses horizontal and trailing whitespace-only line differences in embedded diffs.
	IgnoreWhitespace bool `json:"ignore_whitespace,omitempty"`
	// WrapLines toggles soft line wrapping on embedded diff viewers.
	WrapLines bool `json:"wrap_lines,omitempty"`
	// SplitMode selects DiffSplitUnified (default) or DiffSplitSideBySide when stream width >= 520 DIP.
	SplitMode DiffSplitPreference `json:"split_mode,omitempty"`
	// IndexClosed hides the docked file index when panel width >= 620 DIP.
	IndexClosed bool `json:"index_closed,omitempty"`
	// IndexWidth stores the preferred docked file index width in DIPs. Zero
	// defaults to 220 DIPs, clamped to [180, min(360, panelWidth-220)].
	IndexWidth float32 `json:"index_width,omitempty"`
	// IndexPosition places the docked file index on IndexRight (default) or IndexLeft.
	IndexPosition IndexPosition `json:"index_position,omitempty"`
}

func (p Prefs) core() threadcore.ChangesPrefs {
	return threadcore.ChangesPrefs{
		ListMode:             p.ListMode,
		HideTests:            p.HideTests,
		DisableNoiseGrouping: p.DisableNoiseGrouping,
		IgnoreWhitespace:     p.IgnoreWhitespace,
		WrapLines:            p.WrapLines,
		SplitMode:            threadcore.DiffSplitPreference(p.SplitMode),
		IndexClosed:          p.IndexClosed,
		IndexWidth:           p.IndexWidth,
		IndexPosition:        threadcore.FilesTreePosition(p.IndexPosition),
	}
}

// SeparateNoiseFiles reports whether generated and lock files are grouped separately.
func (p Prefs) SeparateNoiseFiles() bool {
	return p.core().SeparateNoiseFiles()
}

// EffectiveSplitMode returns the normalized diff layout preference, mapping
// the empty zero value to DiffSplitUnified.
func (p Prefs) EffectiveSplitMode() DiffSplitPreference {
	return DiffSplitPreference(p.core().EffectiveSplitMode())
}

// EffectiveIndexPosition returns the normalized docked file index side,
// mapping the empty zero value to IndexRight.
func (p Prefs) EffectiveIndexPosition() IndexPosition {
	return IndexPosition(p.core().EffectiveIndexPosition())
}

// Clone returns a copy of p.
func (p Prefs) Clone() Prefs {
	return p
}

func notifyPrefsChange(fn func(Prefs), prefs *Prefs) {
	if fn != nil && prefs != nil {
		fn(prefs.Clone())
	}
}
