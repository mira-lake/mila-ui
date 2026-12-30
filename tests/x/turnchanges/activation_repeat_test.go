package turnchanges_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/surface"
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
	hostEscapes := 0
	h := fileKeyboardStart(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { hostEscapes++ })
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
	h.KeyPress(0, ui.KeyEscape)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if hostEscapes != 2 {
		t.Fatalf("host received %d Escape events", hostEscapes)
	}
}

func TestHeldEscapeSurvivesPreviewRemoval(t *testing.T) {
	st := turnchanges.State{Expanded: true}
	files := ui.NewSignalFunc([]turnchanges.FileChange{{Path: "a.go"}, {Path: "b.go"}}, nil)
	h := fileKeyboardStart(t, func() {
		turnchanges.Card(&st, files, turnchanges.Options{
			RenderPreview: func(turnchanges.FileChange) { ui.Button("Inspect") },
			OnStateChange: func(next turnchanges.State) {
				st = next
				if !st.FileExpanded("a.go") {
					files.Set(files.Peek()[1:])
				}
				st.Refresh()
			},
		})
	})
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Inspect") {
		t.Fatal("preview did not take focus")
	}
	h.KeyPress(0, ui.KeyEscape)
	if !st.Expanded || !h.Focused("b.go") {
		t.Fatal("expected focus on remaining file")
	}
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if !st.Expanded {
		t.Fatal("held Escape folded card after file removal")
	}
}

func TestHeldEscapeFoldsCardInsideDialog(t *testing.T) {
	open := ui.NewSignal(true)
	st := turnchanges.State{Expanded: true}
	h := testkit.New(t, func() {
		surface.Dialog(open, surface.DialogOptions{}, func() {
			turnchanges.Card(&st, []turnchanges.FileChange{{Path: "a.go"}}, turnchanges.Options{OnOpenFile: func(turnchanges.FileChange) {}})
		}, nil, nil)
	}, testkit.WithReduceMotion(true))
	h.MustFocus("a.go")
	h.KeyPress(0, ui.KeyEscape)
	if st.Expanded || !open.Peek() {
		t.Fatal("expected only card to fold")
	}
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if !open.Peek() {
		t.Fatal("held Escape dismissed dialog")
	}
	h.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("fresh Escape did not dismiss dialog")
	}
}
