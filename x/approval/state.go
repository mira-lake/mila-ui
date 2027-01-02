package approval

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

// Command describes a shell or process command presented for review.
type Command struct {
	// Text is the complete raw command text to inspect.
	Text string
	// CWD is the working directory where the command executes.
	CWD string
}

// File describes one file entry in a file-approval request.
type File struct {
	// Name is the complete file path displayed in the file list and detail header.
	Name string
	// Kind is the caller-localized operation name (for example "Modify" or "Create").
	Kind string
	// Text is the raw file text or fallback content shown when Patch is nil or
	// when inspecting original source text.
	Text string
	// Added is the observed added line count; non-positive values are omitted.
	Added int
	// Deleted is the observed deleted line count; non-positive values are omitted.
	Deleted int
	// Bytes is the payload or file byte size when positive.
	Bytes int
	// Patch is an optional caller-validated unified diff rendered in DiffViewer.
	Patch *editor.FilePatch
	// Navigation optionally exposes independent, non-decision actions for this file.
	Navigation *FileNavigation
}

// FileNavigation binds destinations to an immutable file entry. Omit unavailable
// actions. ReadOnly leaves navigation enabled, while a disabled card blocks it.
type FileNavigation struct {
	// OnOpen opens the source identified by the caller.
	OnOpen func()
	// OnOpenDiff opens the caller's change snapshot for this entry.
	OnOpenDiff func()
}

// Question describes one prompt in an ordered question-approval card.
type Question struct {
	// Header is an optional short section heading displayed above Text.
	Header string
	// Text is the question prompt displayed to the user.
	Text string
	// Other adds a free-form choice. With MultiSelect, its checkbox can
	// be selected alongside presets. Unchecking it preserves the draft.
	Other bool
	// Options lists the preset choices in display order. Without options the answer is always free-form.
	Options []Option
	// MultiSelect shows checkboxes for nonempty Options. By default, choices
	// are mutually exclusive. State.Answer encodes multi-select answers as a
	// JSON string array of checked labels in Options order. A checked Other
	// appends its trimmed text last if nonempty and distinct from the checked
	// labels. With no entries the answer is "". SetAnswer matches presets
	// first. With Other enabled, one distinct nonblank unmatched label
	// restores the custom draft. Multiple such labels leave Other unchecked
	// and show the full recorded answer alongside any matching presets.
	MultiSelect bool
	// Optional lets users clear a single choice and discard any Other draft.
	// It has no effect on multi-select or free-form questions.
	Optional bool
}

// Option describes one selectable choice inside a Question.
type Option struct {
	// Label is the primary choice copy written to State.Answer when selected.
	// Empty single-choice labels are disabled. SetAnswer restores the first match.
	Label string
	// Description is optional supporting detail shown beneath Label.
	Description string
}

// Action describes one caller-supplied decision button rendered in the card footer.
// Supply buttons in left-to-right order, with approval or continuation on
// the far right and rejection to its left. The card preserves that order.
type Action struct {
	// Key uniquely identifies this action within the card.
	Key string
	// Label is the caller-localized button caption.
	Label string
	// Primary applies primary visual emphasis to the button.
	Primary bool
	// Danger applies destructive visual emphasis when Primary is false.
	Danger bool
	// Disabled dynamically disables the button and its menu.
	Disabled prop.Bool
	// OnClick handles clicks, assistive presses and focused Enter activation.
	OnClick func()
	// Menu adds a separate arrow for secondary decisions. An empty menu
	// leaves a single button. A nil OnClick disables both halves.
	Menu []MenuItem
}

// MenuItem is a secondary decision attached to an Action.
type MenuItem struct {
	// Key is a stable semantic key unique within the card.
	Key string
	// Label is the caller-localized menu item caption.
	Label string
	// Danger marks a destructive decision.
	Danger bool
	// OnClick handles clicks, assistive presses and focused Enter activation.
	// A nil callback disables this item.
	OnClick func()
}

// Options configures one immutable approval card projection mounted inside Card.
// All business wording, status labels, warnings, and action buttons are supplied
// by the caller. Disable the whole card by chaining native Element.Disabled on
// the returned element or an ancestor, and control reduced motion via
// theme.WithReducedMotion or motion.Adopt. Remount inside ui.DynamicOn when
// switching to a different approval request.
type Options struct {
	// Name supplies the localized tool or category name shown in the ToolCall header.
	Name prop.Text
	// NameWidth sets the preferred tool-name column width in DIPs (<= 0 uses ToolCall's default).
	NameWidth float32
	// Icon optionally overrides the leading SVG glyph in the ToolCall header.
	Icon *ui.SVG
	// IconTone selects an optional semantic category tint for the leading icon.
	IconTone toolcall.IconTone
	// Summary supplies the single-line header description. When nil,
	// a file review shows its single path or the localized file count.
	Summary prop.Text
	// ExpandedSummary optionally replaces the visible header summary while expanded.
	ExpandedSummary prop.Text
	// Status supplies the status label, hover copy, and accessible description.
	Status prop.Text
	// CompactStatus optionally supplies a complete shorter status label for narrow rows.
	CompactStatus prop.Text
	// Elapsed optionally supplies caller-formatted elapsed duration text.
	Elapsed prop.Text
	// StatusColor optionally tints settled status text and indicator marks.
	StatusColor func() s.Color
	// DiffStats optionally overrides inline header addition and deletion counts.
	// When nil and Files has positive counts, Card sums File.Added and File.Deleted.
	DiffStats func() *toolcall.DiffStats

	// Attention applies warning emphasis for a pending decision awaiting review.
	Attention prop.Bool
	// Failed applies danger emphasis for a denied, failed, or errored state.
	Failed prop.Bool
	// Succeeded marks a settled approved or completed result.
	Succeeded prop.Bool
	// ReadOnly locks decision actions and question edits while preserving
	// disclosure, file switching, scrolling, wrapping, and copying.
	ReadOnly prop.Bool
	// MissingDetail forces the missing-detail warning callout even when partial
	// metadata is present.
	MissingDetail prop.Bool

	// Warning supplies an optional prominent caller-localized alert banner inside the card.
	Warning prop.Text
	// Note supplies optional supporting context prose displayed above the review payload.
	Note prop.Text

	// Command supplies a raw command awaiting review.
	Command *Command
	// Files supplies one or more file changes awaiting review.
	Files []File
	// Questions supplies one or more questions rendered in their original order.
	Questions []Question

	// CodeStyle sets the shared palette of commands, source and patches.
	CodeStyle codeblock.CodeStyle
	// Actions supplies the exact ordered decision buttons rendered in the card footer.
	// When empty, no action footer is rendered.
	Actions []Action
	// Scope describes the decision beside the actions, even when collapsed.
	// By default, editable file-only requests with multiple files and no
	// warning or missing detail show the total file count. If any action
	// grants wider access (such as a whole session or directory), the host
	// must supply accurate text or return "" to hide the description.
	// Use func() string { return "" } to hide it. prop.Str("") returns nil
	// and selects the default.
	Scope prop.Text
	// OnConfirmKey optionally permits modified Enter shortcuts on a focused
	// action or menu item. Plain Enter activates it without calling OnConfirmKey.
	// Space, Escape, key repeats and active IME composition never confirm.
	OnConfirmKey func(ui.KeyEvent) bool
}

// State belongs to one immutable request on the window thread. It retains
// disclosure, file selection and answers across unmounts. Its zero value is
// ready to use. Create a new State when the underlying request changes.
type State struct {
	open          *ui.Signal[bool]
	file          *ui.Signal[int]
	fileLimit     int // Exclusive upper bound, zero until the first mount.
	answers       map[int]*answer
	wrap          *ui.Signal[bool]
	mode          *ui.Signal[string]
	actions       ui.Element
	fileListState list.State
	command       *codeblock.State
}

func (st *State) openSignal() *ui.Signal[bool] {
	if st.open == nil {
		st.open = ui.NewSignal(false)
	}
	return st.open
}

// Open reports the current disclosure state reactively.
func (st *State) Open() bool { return st != nil && st.openSignal().Get() }

// SetOpen expands or collapses the card.
func (st *State) SetOpen(open bool) {
	if st == nil {
		return
	}
	if st.open == nil {
		st.open = ui.NewSignal(open)
	} else {
		st.open.Set(open)
	}
}

func (st *State) fileSignal() *ui.Signal[int] {
	if st.file == nil {
		st.file = ui.NewSignal(0)
	}
	return st.file
}

// File reports the current zero-based file selection reactively.
func (st *State) File() int {
	if st == nil {
		return 0
	}
	return st.boundFile(st.fileSignal().Get())
}

func (st *State) boundFile(index int) int {
	if st.fileLimit > 0 {
		return min(index, st.fileLimit-1)
	}
	return index
}

// SelectFile selects a zero-based index. Negative indices select the first file.
// Once mounted, selections above the last index select the last file.
func (st *State) SelectFile(index int) {
	if st == nil {
		return
	}
	index = st.boundFile(max(0, index))
	if st.file == nil {
		st.file = ui.NewSignal(index)
	} else {
		st.file.Set(index)
	}
}

func (st *State) answer(index int) *answer {
	if st.answers == nil {
		st.answers = make(map[int]*answer)
	}
	if st.answers[index] == nil {
		st.answers[index] = &answer{text: ui.NewSignal("")}
	}
	return st.answers[index]
}

// Answer reads the preset label, multi-select JSON, or free-form text at the given position.
func (st *State) Answer(index int) string {
	if st == nil || index < 0 {
		return ""
	}
	return st.answer(index).text.Get()
}

// SetAnswer replaces one answer, including before mounting the card.
// For multi-select questions, pass a JSON array of labels. Once the card
// supplies the question type, "", empty arrays and JSON null clear the answer.
// Nonempty records keep their original encoding until edited.
func (st *State) SetAnswer(index int, value string) {
	if st == nil || index < 0 {
		return
	}
	a := st.answer(index)
	composing := a.editor != nil && ui.Untrack(a.editor.Composing)
	var keepEditor bool
	if a.checked != nil {
		a.restoreChecks(value)
		keepEditor = a.other && a.otherChecked != nil && a.otherChecked.Peek()
	} else {
		a.text.Set(value)
		if a.selected != nil {
			a.singleDraft = ""
			a.selected.Set(a.selection())
			keepEditor = a.selected.Peek() == questionOtherID
		} else {
			keepEditor = true
		}
	}
	// Replacing the client tells the platform to discard marked text even
	// when the answer itself is unchanged. Skip the replacement when this
	// update already unmounts the custom editor.
	if composing && keepEditor {
		a.reset.Set(a.reset.Peek() + 1)
	}
}
