package markdowneditor

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uikernel/mdroundtrip"
	"github.com/mira-lake/mila-ui/ui/codeblock"
)

// Mode selects whether MarkdownEditor renders formatted rich text or raw
// Markdown source. The zero value resolves to ModeRich.
type Mode string

const (
	// ModeRich renders the formatted WYSIWYG writing canvas with toolbar,
	// anchored link popover, and slash-command insertion menu.
	ModeRich Mode = "rich"
	// ModeSource renders the syntax-highlighted raw Markdown source buffer via
	// ui/codeeditor.
	ModeSource Mode = "source"
)

func normalizeMode(m Mode) Mode {
	if m == ModeSource {
		return ModeSource
	}
	return ModeRich
}

// RoundTripInfo summarizes structural Markdown features detected in the active
// document that affect round-trip fidelity between rich and source editing.
type RoundTripInfo struct {
	HasFrontmatter   bool
	FrontmatterLines int
	CodeFenceCount   int
	HasTables        bool
	HasHTMLBlocks    bool
	HasMermaid       bool
}

// HasLossyBlocks reports whether the document contains GFM pipe tables,
// standalone HTML blocks, or Mermaid code fences that cannot be losslessly
// round-tripped through rich-text serialization alone.
func (r RoundTripInfo) HasLossyBlocks() bool {
	return r.HasTables || r.HasHTMLBlocks || r.HasMermaid
}

func infoFromReport(r mdroundtrip.Report) RoundTripInfo {
	return RoundTripInfo{
		HasFrontmatter:   r.HasFrontmatter,
		FrontmatterLines: r.FrontmatterLines,
		CodeFenceCount:   r.CodeFenceCount,
		HasTables:        r.HasTables,
		HasHTMLBlocks:    r.HasHTMLBlocks,
		HasMermaid:       r.HasMermaid,
	}
}

// Options configures presentation, layout, syntax styling, and host callbacks
// for MarkdownEditor. Zero values select documented defaults.
type Options struct {
	// Func fields override their static counterparts and follow signal reads.
	LabelFunc                                                                    func() string
	PlaceholderFunc                                                              func() string
	HeightFunc, MaxWidthFunc, BodySizeFunc                                       func() float32
	ReadOnlyFunc, FramelessFunc, HideToolbarFunc, HideStatusFunc                 func() bool
	ReduceMotionFunc, CompactModeToggleFunc, HideSaveWhenCleanFunc, AutoSaveFunc func() bool
	CodeStyleFunc                                                                func() codeblock.CodeStyle
	ColorModeFunc                                                                func() codeblock.CodeColorMode
	// Disabled prevents interaction across the editor and its popovers.
	Disabled     bool
	DisabledFunc func() bool

	// Label names the active editing surface for assistive technology.
	Label string
	// Placeholder shows inside an empty rich-text canvas.
	Placeholder string
	// Height sets the outer editor height in DIPs. Non-positive values default
	// to 420 DIPs.
	Height float32
	// MaxWidth caps the centered reading column width in ModeRich (in DIPs).
	// Zero defaults to 720 DIPs; a negative value spans the full available width.
	MaxWidth float32
	// BodySize sets the prose base font size in DIPs in ModeRich. Zero uses the
	// scoped theme's Typography.ReadingSize.
	BodySize float32
	// ReadOnly prevents edits in both modes while allowing selection, copy,
	// link activation, and mode switching.
	ReadOnly bool
	// Frameless omits the outer panel fill, border, and corner radius for
	// embedding directly inside an existing host surface.
	Frameless bool
	// HideToolbar suppresses the top formatting and mode toolbar.
	HideToolbar bool
	// FormattingDefaultOpen expands the inline formatting controls on first
	// mount. Zero value starts collapsed behind the Format toggle button.
	FormattingDefaultOpen bool
	// HideStatus suppresses the bottom status bar.
	HideStatus bool
	// ReduceMotion disables optional control animations, converging with the
	// system reduced-motion preference.
	ReduceMotion bool
	// CodeStyle selects the syntax palette used in ModeSource.
	CodeStyle codeblock.CodeStyle
	// ColorMode pins light or dark syntax styling in ModeSource when non-zero.
	ColorMode codeblock.CodeColorMode
	// Leading renders optional host-supplied identity content at the start of
	// the 36-DIP header row (such as a file icon, name, directory, and dirty dot).
	// When set, Undo, Redo, and the Format toggle move into the trailing group
	// before Actions, Save, and the mode switch.
	Leading func()
	// LeadingActions renders optional compact controls immediately after Leading
	// and the YAML frontmatter trigger button.
	LeadingActions func()
	// Actions renders optional host-supplied trailing toolbar controls before
	// the Save button and mode switch.
	Actions func()
	// TrailingActions renders optional host-supplied controls at the far trailing
	// end of the header row after the mode switch.
	TrailingActions func()
	// CompactModeToggle forces the single-icon Rich/Source mode toggle in place
	// of the segmented switch. When Leading is set and the measured header width
	// is narrower than 420 DIPs, the mode toggle compacts automatically.
	CompactModeToggle bool
	// HideSaveWhenClean omits the disabled Save icon button while the document
	// is clean and AutoSave is false. Cmd+S / Ctrl+S remains active.
	HideSaveWhenClean bool
	// AutoSave suppresses the manual Save header button and shows a subtle
	// auto-save indicator in the status bar instead of an unsaved badge.
	AutoSave bool
	// OnChange runs after user edits in either ModeRich or ModeSource with the
	// current serialized Markdown string.
	OnChange func(markdown string)
	// OnSave runs when the user clicks Save or presses Cmd+S / Ctrl+S while the
	// editor is writable and Dirty reports true. Save is an intent; call
	// State.MarkSaved once persistence succeeds.
	OnSave func(markdown string)
	// OnLink intercepts link clicks in ModeRich. When nil, safe URLs open via
	// the host window service.
	OnLink func(url string)
	// OnModeChange runs when the user switches between ModeRich and ModeSource.
	OnModeChange func(mode Mode)
}

// State retains the document models, round-trip metadata, cached metrics, and
// transient overlay state for one mounted MarkdownEditor. Keep State on the
// window or document model and call Close when retiring it. Do not copy
// State after first use.
type State struct {
	mode               Mode
	savedRaw           string
	raw                string
	frontmatter        string
	hadTrailingNewline bool

	doc                     *richtext.Document
	richLoaded              bool
	richSnapshotRaw         string
	richSnapshotText        richtext.Text
	richSyncedFromSourceVer uint64
	cachedRichVer           uint64
	cachedRichMD            string
	nextParaSeq             uint64

	sourceState        editor.State
	sourcePrefsInited  bool
	sourceLoaded       bool
	sourceSnapshotBuf  *editor.Buffer
	sourceSnapshotRaw  string
	sourceSnapshotVer  uint64
	lastSourceVersion  uint64
	sourceDocSyncedBuf *editor.Buffer
	sourceDocSyncedVer uint64
	cachedSourceBuf    *editor.Buffer
	cachedSourceVer    uint64
	cachedSourceMD     string

	report               mdroundtrip.Report
	reportValid          bool
	reportMode           Mode
	reportVersion        uint64
	lossyNoticeDismissed bool

	wordCount     int
	charCount     int
	countsValid   bool
	countsMode    Mode
	countsVersion uint64

	// The document and native editor publish their own edits. revision
	// publishes host operations that can leave both versions unchanged.
	revision         *ui.Signal[uint64]
	generation       uint64
	formatting       *ui.Signal[bool]
	formattingInited bool
	view             *view
	resumeSlash      bool
}
