package markdowneditor

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/internal/uikernel/mdroundtrip"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	// HasFrontmatter reports whether the document begins with a YAML frontmatter block.
	HasFrontmatter bool
	// FrontmatterLines is the number of lines in the preserved YAML frontmatter block.
	FrontmatterLines int
	// CodeFenceCount is the total number of fenced code blocks in the document.
	CodeFenceCount int
	// HasTables reports whether the document contains GFM pipe tables.
	HasTables bool
	// HasHTMLBlocks reports whether the document contains standalone HTML blocks.
	HasHTMLBlocks bool
	// HasMermaid reports whether the document contains Mermaid diagram code fences.
	HasMermaid bool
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
//
// Disable the editor by chaining native Element.Disabled on the returned root
// element or an ancestor container. Reduced motion follows ambient motion
// preferences (theme.WithReducedMotion / motion.Adopt).
type Options struct {
	// Label names the active editing surface for assistive technology.
	Label prop.Text
	// Placeholder shows inside an empty rich-text canvas.
	Placeholder prop.Text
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
	// link activation, and mode switching. Switching to read-only cancels
	// rich composition as described by State.Dismiss.
	ReadOnly prop.Bool
	// Frameless omits the outer panel fill, border, and corner radius for
	// embedding directly inside an existing host surface.
	Frameless bool
	// HideToolbar suppresses the header. An explicitly opened floating
	// formatting toolbar remains visible.
	HideToolbar bool
	// FormattingDefaultOpen expands the inline formatting controls on first
	// mount. Zero value starts collapsed behind the Format toggle button.
	FormattingDefaultOpen bool
	// HideStatus suppresses the bottom status bar.
	HideStatus bool
	// CodeStyle selects the initial syntax palette used in ModeSource.
	// Call State.SetCodeStyle to switch syntax palettes live.
	CodeStyle codeblock.CodeStyle
	// ColorMode pins the initial light or dark syntax styling in ModeSource
	// when non-zero. Call State.SetColorMode to switch color modes live.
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
	// of the segmented switch. When the measured header width
	// is narrower than 420 DIPs, the mode toggle compacts automatically.
	CompactModeToggle bool
	// HideSaveWhenClean omits the disabled Save icon button while the document
	// is clean and AutoSave is false. Cmd+S / Ctrl+S remains active.
	HideSaveWhenClean bool
	// AutoSave suppresses the manual Save header button and shows a subtle
	// auto-save indicator in the status bar instead of an unsaved badge.
	AutoSave prop.Bool
	// OnChange runs after user edits in either ModeRich or ModeSource with the
	// current serialized Markdown string. Direct edits to the mounted native
	// source buffer can also notify. Outside rich composition each successful
	// State.Undo or State.Redo reports the resulting Markdown once.
	// Source changes can include preedit text. Check State.Composing
	// before persisting them. Rich composition reports only its final
	// Markdown, once if different from the text before composition.
	// Reconfiguration can commit and post that change. Unmounting
	// cancels composition with the history rules of State.Dismiss.
	OnChange func(markdown string)
	// OnSave runs when the user clicks Save or presses Cmd+S / Ctrl+S while the
	// editor is writable, dirty and not composing. Save requests during
	// composition are ignored. For synchronous saves call
	// State.MarkSaved on success. For asynchronous saves capture a
	// State.SaveConfirmation here and invoke it on success on the UI thread.
	OnSave func(markdown string)
	// OnLink intercepts link clicks in ModeRich. When nil, safe URLs open via
	// the host window service.
	OnLink func(url string)
	// OnModeChange runs when the user switches between ModeRich and ModeSource.
	OnModeChange func(mode Mode)
}

type markdownBaseline = codechrome.MarkdownBaseline

// State retains the document models, round-trip metadata, cached metrics, and
// transient overlay state for one mounted MarkdownEditor. Keep State on the
// window or document model and call Dismiss to close open overlays and release
// editing focus. Do not copy State after first use.
type State struct {
	markdownBaseline
	documentModel
	paragraphs            *paragraphIDs
	saveSeq, confirmedSeq uint64
	sourceState           editor.State
	sourcePrefsInited     bool

	report               mdroundtrip.Report
	reportValid          bool
	reportBuf            *editor.Buffer
	reportMode           Mode
	reportVersion        uint64
	lossyNoticeDismissed bool

	wordCount     int
	charCount     int
	countsValid   bool
	countsBuf     *editor.Buffer
	countsMode    Mode
	countsVersion uint64

	// The document and native editor publish their own edits. revision
	// publishes host operations that can leave both versions unchanged.
	revision         *ui.Signal[uint64]
	richMarked       *ui.Signal[bool]
	generation       uint64
	formatting       *ui.Signal[bool]
	formattingInited bool
	codeStyleVal     codeblock.CodeStyle
	codeStyleSet     bool
	codeStyleRev     *ui.Signal[uint64]
	colorModeVal     codeblock.CodeColorMode
	colorModeSet     bool
	colorModeRev     *ui.Signal[uint64]
	view             *view
	resumeSlash      bool
}

// documentModel excludes mounted views, preferences and save confirmations.
type documentModel struct {
	mode               Mode
	raw                string
	frontmatter        string
	hadTrailingNewline bool

	doc              *richtext.Document
	richLoaded       bool
	revealCaret      bool
	richSnapshotRaw  string
	richSource       sourceKey
	richHasBareCR    bool
	richEnding       string
	richSnapshotText richtext.Text
	original         []richtext.Paragraph
	serialized       map[string]serializedPart
	syncedRichVer    uint64
	cachedRichVer    uint64
	cachedRichMD     string

	sourceLoaded      bool
	sourceSnapshot    sourceKey
	sourceSnapshotRaw string
	lastSourceVersion uint64
	syncedSource      sourceKey
	cachedSource      sourceKey
	cachedSourceMD    string
}
