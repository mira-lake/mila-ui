package threadpanel

import "github.com/mira-lake/mila-ui/internal/uikernel/threadcore"

// FilesTreePosition selects which side of FilesPanel or ChangesPanel hosts the
// docked directory tree or file index. The zero value normalizes to
// FilesTreeRight.
type FilesTreePosition string

const (
	// FilesTreeRight places the directory tree or file index on the right side.
	FilesTreeRight FilesTreePosition = "right"
	// FilesTreeLeft places the directory tree or file index on the left side.
	FilesTreeLeft FilesTreePosition = "left"
)

func normalizeFilesTreePosition(pos FilesTreePosition) FilesTreePosition {
	return FilesTreePosition(threadcore.NormalizeFilesTreePosition(threadcore.FilesTreePosition(pos)))
}

// DiffSplitPreference selects the preferred diff layout in ChangesPanel.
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

// FilesEditorPrefs stores persistent code and markdown editor presentation
// preferences. Its zero value enables soft wrap, line numbers, and indent
// guides with selection-only whitespace and automatic tab size, and marshals to "{}".
type FilesEditorPrefs struct {
	// DisableSoftWrap disables soft line wrapping at the viewport width.
	DisableSoftWrap bool `json:"disable_soft_wrap,omitempty"`
	// HideLineNumbers hides gutter line numbers.
	HideLineNumbers bool `json:"hide_line_numbers,omitempty"`
	// HideIndentGuides hides vertical indentation guide hairlines.
	HideIndentGuides bool `json:"hide_indent_guides,omitempty"`
	// ShowWhitespace renders spaces and tabs across the entire buffer instead of
	// only inside selections.
	ShowWhitespace bool `json:"show_whitespace,omitempty"`
	// TabSize overrides tab/indentation width (0 selects language default;
	// supported explicit values are 2, 4, and 8).
	TabSize int `json:"tab_size,omitempty"`
}

// SoftWrap reports whether soft line wrapping is enabled.
func (p FilesEditorPrefs) SoftWrap() bool {
	return threadcore.FilesEditorPrefs(p).SoftWrap()
}

// LineNumbers reports whether gutter line numbers are visible.
func (p FilesEditorPrefs) LineNumbers() bool {
	return threadcore.FilesEditorPrefs(p).LineNumbers()
}

// IndentGuides reports whether vertical indentation guide hairlines are visible.
func (p FilesEditorPrefs) IndentGuides() bool {
	return threadcore.FilesEditorPrefs(p).IndentGuides()
}

// SetSoftWrap enables or disables soft line wrapping.
func (p *FilesEditorPrefs) SetSoftWrap(on bool) {
	(*threadcore.FilesEditorPrefs)(p).SetSoftWrap(on)
}

// SetLineNumbers enables or disables gutter line numbers.
func (p *FilesEditorPrefs) SetLineNumbers(on bool) {
	(*threadcore.FilesEditorPrefs)(p).SetLineNumbers(on)
}

// SetIndentGuides enables or disables vertical indentation guide hairlines.
func (p *FilesEditorPrefs) SetIndentGuides(on bool) {
	(*threadcore.FilesEditorPrefs)(p).SetIndentGuides(on)
}

// FilesPrefs stores persistent FilesPanel and FileView layout and editor
// preferences. Its zero value opens the right-docked tree at default width
// with rich preview enabled and marshals to "{}".
type FilesPrefs struct {
	// TreeClosed hides the wide docked directory tree when true.
	TreeClosed bool `json:"tree_closed,omitempty"`
	// TreeWidth stores the preferred docked directory tree width in DIPs. Zero
	// defaults to 220 DIPs, clamped to [168, min(360, panelWidth-240)].
	TreeWidth float32 `json:"tree_width,omitempty"`
	// TreePosition places the docked directory tree on FilesTreeRight (default)
	// or FilesTreeLeft.
	TreePosition FilesTreePosition `json:"tree_position,omitempty"`
	// AutoSave schedules a debounced OnSave callback after edits when true, the
	// active document is writable, and OnSave is non-nil.
	AutoSave bool `json:"auto_save,omitempty"`
	// FilterChangedOnly limits the projected directory tree to nodes carrying
	// Modified or ContainsChanges without mutating FilesData.Tree.
	FilterChangedOnly bool `json:"filter_changed_only,omitempty"`
	// DisablePreview opens previewable Image and HTML files in raw source mode
	// instead of rendered preview when true.
	DisablePreview bool `json:"disable_preview,omitempty"`
	// Editor retains persistent code and markdown editor presentation settings.
	Editor FilesEditorPrefs `json:"editor,omitzero"`
}

func (p FilesPrefs) core() threadcore.FilesPrefs {
	return threadcore.FilesPrefs{
		TreeClosed:        p.TreeClosed,
		TreeWidth:         p.TreeWidth,
		TreePosition:      threadcore.FilesTreePosition(p.TreePosition),
		AutoSave:          p.AutoSave,
		FilterChangedOnly: p.FilterChangedOnly,
		DisablePreview:    p.DisablePreview,
		Editor:            threadcore.FilesEditorPrefs(p.Editor),
	}
}

// EffectiveTreePosition returns the normalized docked directory tree side,
// mapping the empty zero value to FilesTreeRight.
func (p FilesPrefs) EffectiveTreePosition() FilesTreePosition {
	return FilesTreePosition(p.core().EffectiveTreePosition())
}

// TreeOpen reports whether the wide docked directory tree is enabled.
func (p FilesPrefs) TreeOpen() bool {
	return p.core().TreeOpen()
}

// PreviewMode reports whether rendered preview is enabled for previewable files.
func (p FilesPrefs) PreviewMode() bool {
	return p.core().PreviewMode()
}

// Clone returns a copy of p.
func (p FilesPrefs) Clone() FilesPrefs {
	return p
}

// ChangesPrefs stores persistent ChangesPanel diff and file-index view
// preferences. Its zero value selects tree mode, noise-file separation ON,
// unified diff, and right-docked file index at default width, and marshals to "{}".
type ChangesPrefs struct {
	// ListMode switches the file index between tree view (false) and flat list view (true).
	ListMode bool `json:"list_mode,omitempty"`
	// HideTests hides entries whose ChangeFile.IsTest is true.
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
	// IndexPosition places the docked file index on FilesTreeRight (default) or FilesTreeLeft.
	IndexPosition FilesTreePosition `json:"index_position,omitempty"`
}

func (p ChangesPrefs) core() threadcore.ChangesPrefs {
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
func (p ChangesPrefs) SeparateNoiseFiles() bool {
	return p.core().SeparateNoiseFiles()
}

// EffectiveSplitMode returns the normalized diff layout preference, mapping
// the empty zero value to DiffSplitUnified.
func (p ChangesPrefs) EffectiveSplitMode() DiffSplitPreference {
	return DiffSplitPreference(p.core().EffectiveSplitMode())
}

// EffectiveIndexPosition returns the normalized docked file index side,
// mapping the empty zero value to FilesTreeRight.
func (p ChangesPrefs) EffectiveIndexPosition() FilesTreePosition {
	return FilesTreePosition(p.core().EffectiveIndexPosition())
}

// Clone returns a copy of p.
func (p ChangesPrefs) Clone() ChangesPrefs {
	return p
}

// CollaborationPrefs stores persistent CollaborationPanel filter and
// runtime-tag visibility preferences. Its zero value selects Active filter
// with runtime tags hidden, and marshals to "{}".
type CollaborationPrefs struct {
	// Filter selects CollabFilterActive (default when empty) or CollabFilterAll.
	Filter CollabFilter `json:"filter,omitempty"`
	// ShowRuntimeTags reveals inline runtime-kind tags (Agent, CLI, Exec) on
	// non-subagent rows when true.
	ShowRuntimeTags bool `json:"show_runtime_tags,omitempty"`
}

// EffectiveFilter returns the normalized filter mode, mapping the empty zero
// value to CollabFilterActive.
func (p CollaborationPrefs) EffectiveFilter() CollabFilter {
	return CollabFilter(threadcore.CollaborationPrefs{
		Filter:          threadcore.CollabFilter(p.Filter),
		ShowRuntimeTags: p.ShowRuntimeTags,
	}.EffectiveFilter())
}

// Clone returns a copy of p.
func (p CollaborationPrefs) Clone() CollaborationPrefs {
	return p
}

func notifyFilesPrefsChange(fn func(FilesPrefs), prefs *FilesPrefs) {
	if fn != nil && prefs != nil {
		fn(prefs.Clone())
	}
}

func notifyChangesPrefsChange(fn func(ChangesPrefs), prefs *ChangesPrefs) {
	if fn != nil && prefs != nil {
		fn(prefs.Clone())
	}
}

func notifyCollabPrefsChange(fn func(CollaborationPrefs), prefs *CollaborationPrefs) {
	if fn != nil && prefs != nil {
		fn(prefs.Clone())
	}
}
