package filepanel

import "github.com/mira-lake/mila-ui/internal/uikernel/threadcore"

// TreePosition selects which side of Panel hosts the docked directory tree.
// The zero value normalizes to TreeRight.
type TreePosition string

const (
	// TreeRight places the docked directory tree on the right side.
	TreeRight TreePosition = "right"
	// TreeLeft places the docked directory tree on the left side.
	TreeLeft TreePosition = "left"
)

// EditorPrefs stores persistent code and markdown editor presentation
// preferences. Its zero value enables soft wrap, line numbers, and indent
// guides with selection-only whitespace and automatic tab size, and marshals to "{}".
type EditorPrefs struct {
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
func (p EditorPrefs) SoftWrap() bool {
	return threadcore.FilesEditorPrefs(p).SoftWrap()
}

// LineNumbers reports whether gutter line numbers are visible.
func (p EditorPrefs) LineNumbers() bool {
	return threadcore.FilesEditorPrefs(p).LineNumbers()
}

// IndentGuides reports whether vertical indentation guide hairlines are visible.
func (p EditorPrefs) IndentGuides() bool {
	return threadcore.FilesEditorPrefs(p).IndentGuides()
}

// SetSoftWrap enables or disables soft line wrapping.
func (p *EditorPrefs) SetSoftWrap(on bool) {
	(*threadcore.FilesEditorPrefs)(p).SetSoftWrap(on)
}

// SetLineNumbers enables or disables gutter line numbers.
func (p *EditorPrefs) SetLineNumbers(on bool) {
	(*threadcore.FilesEditorPrefs)(p).SetLineNumbers(on)
}

// SetIndentGuides enables or disables vertical indentation guide hairlines.
func (p *EditorPrefs) SetIndentGuides(on bool) {
	(*threadcore.FilesEditorPrefs)(p).SetIndentGuides(on)
}

// Prefs stores persistent Panel and View layout and editor preferences.
// Its zero value opens the right-docked tree at default width with rich
// preview enabled and marshals to "{}".
type Prefs struct {
	// TreeClosed hides the wide docked directory tree when true.
	TreeClosed bool `json:"tree_closed,omitempty"`
	// TreeWidth stores the preferred docked directory tree width in DIPs. Zero
	// defaults to 220 DIPs, clamped to [168, min(360, panelWidth-240)].
	TreeWidth float32 `json:"tree_width,omitempty"`
	// TreePosition places the docked directory tree on TreeRight (default) or TreeLeft.
	TreePosition TreePosition `json:"tree_position,omitempty"`
	// AutoSave schedules a debounced OnSave callback after edits when true, the
	// active document is writable, and OnSave is non-nil.
	AutoSave bool `json:"auto_save,omitempty"`
	// FilterChangedOnly limits the projected directory tree to nodes carrying
	// Modified or ContainsChanges without mutating Data.Tree.
	FilterChangedOnly bool `json:"filter_changed_only,omitempty"`
	// DisablePreview opens previewable Image and HTML files in raw source mode
	// instead of rendered preview when true.
	DisablePreview bool `json:"disable_preview,omitempty"`
	// Editor retains persistent code and markdown editor presentation settings.
	Editor EditorPrefs `json:"editor,omitzero"`
}

func (p Prefs) core() threadcore.FilesPrefs {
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
// mapping the empty zero value to TreeRight.
func (p Prefs) EffectiveTreePosition() TreePosition {
	return TreePosition(p.core().EffectiveTreePosition())
}

// TreeOpen reports whether the wide docked directory tree is enabled.
func (p Prefs) TreeOpen() bool {
	return p.core().TreeOpen()
}

// PreviewMode reports whether rendered preview is enabled for previewable files.
func (p Prefs) PreviewMode() bool {
	return p.core().PreviewMode()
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
