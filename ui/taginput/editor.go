package taginput

import (
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
)

type candidateState uint8

const (
	noCandidate candidateState = iota
	awaitingText
	confirmedByEnter
)

type imeTracker struct {
	editorMarked    bool
	editorCandidate candidateState
	editorClearGen  uint64
	preeditComma    bool

	chipOwner      uint64
	chipMarked     bool
	chipCandidate  candidateState
	chipClearGen   uint64
	chipComposeGen uint64
}

func (t *imeTracker) clearEditorIME() {
	t.editorMarked = false
	t.editorCandidate = noCandidate
	t.editorClearGen++
	t.preeditComma = false
}

func (t *imeTracker) clearChipIME() {
	t.chipOwner = 0
	t.chipMarked = false
	t.chipCandidate = noCandidate
	t.chipClearGen++
}

func (t *imeTracker) chipComposing(chipID uint64) bool {
	return chipID != 0 && t.chipMarked && t.chipOwner == chipID
}

type chipTextClient struct {
	onCompose func(text string)
	onEnd     func()
	onInsert  func(text string)
	onCommand func(name string, run bool) bool
	caret     func() ui.Rect
}

// Command queries or executes an editor command.
func (tc *chipTextClient) Command(name string, run bool) bool {
	if tc.onCommand != nil {
		return tc.onCommand(name, run)
	}
	return false
}

// InsertText forwards committed text to the editor.
func (tc *chipTextClient) InsertText(str string, _ bool, _, _ int) {
	if tc.onInsert != nil {
		tc.onInsert(str)
	}
}

// Compose forwards the current preedit text.
func (tc *chipTextClient) Compose(str string, _ int, _ bool, _, _ int) {
	if tc.onCompose != nil {
		tc.onCompose(str)
	}
}

// EndComposition reports the end of preedit to the editor.
func (tc *chipTextClient) EndComposition() {
	if tc.onEnd != nil {
		tc.onEnd()
	}
}

// TextInputState reports the caret bounds to the input method.
func (tc *chipTextClient) TextInputState() ui.TextInputState {
	var r ui.Rect
	if tc.caret != nil {
		r = tc.caret()
	}
	if r.W <= 0 {
		r.W = 1
	}
	if r.H <= 0 {
		r.H = 24
	}
	return ui.TextInputState{Caret: r}
}

// singleLineText filters control characters (including line breaks and tabs)
// while preserving printable characters, spaces, combining marks, variation
// selectors and ZWJ format characters used by compound emoji.
func singleLineText(str string) string {
	if str == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range str {
		if r == '\r' || r == '\n' || r == '\t' || unicode.IsControl(r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
