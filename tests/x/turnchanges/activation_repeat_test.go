package turnchanges_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/turnchanges"
)

func fileKeyboardStart(t *testing.T, body func()) *testkit.Harness {
	t.Helper()
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("Before")
			body()
			ui.Button("After")
		})
	}, testkit.WithSize(660, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	for range 3 {
		h.Key(0, ui.KeyTab)
	}
	return h
}

func TestHeldEnterDoesNotOpenReplacementFile(t *testing.T) {
	st := turnchanges.State{Expanded: true}
	fs := ui.NewSignalFunc([]turnchanges.FileChange{
		{Path: "a.go"}, {Path: "b.go"},
	}, nil)
	got := ""

	h := fileKeyboardStart(t, func() {
		turnchanges.Card(&st, fs.Get, turnchanges.Options{
			OnOpenFile: func(f turnchanges.FileChange) { got += f.Path + " " },
		})
	})

	h.KeyPress(0, ui.KeyEnter)
	if got != "a.go " {
		t.Fatalf("initial open = %q", got)
	}
	fs.Set([]turnchanges.FileChange{{Path: "b.go"}})
	h.Frame()
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)

	if got != "a.go " {
		t.Fatalf("one Enter opened %q", got)
	}
}

func TestHeldEscapeClosesPreviewOnly(t *testing.T) {
	st := turnchanges.State{Expanded: true}
	h := fileKeyboardStart(t, func() {
		turnchanges.Card(&st, []turnchanges.FileChange{{Path: "a.go"}},
			turnchanges.Options{
				RenderPreview: func(turnchanges.FileChange) {
					ui.Button("Inspect")
				},
			})
	})

	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyTab)
	h.KeyPress(0, ui.KeyEscape)

	if !st.Expanded || !h.Focused("a.go") {
		t.Fatal("first Escape")
	}
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)

	if !st.Expanded {
		t.Fatal("repeat closed card")
	}

	h.Key(0, ui.KeyEscape)
	if st.Expanded {
		t.Fatal("fresh Escape did not fold card")
	}
}
