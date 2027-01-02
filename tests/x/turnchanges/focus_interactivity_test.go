package turnchanges_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/x/turnchanges"
)

func TestFocusedRowLosingDiffRecoversToInteractiveSibling(t *testing.T) {
	d1 := sampleUnifiedDiff("old1\n", "new1\n")
	d2 := sampleUnifiedDiff("old2\n", "new2\n")
	state := turnchanges.State{Expanded: true}
	files := ui.NewSignalFunc([]turnchanges.FileChange{
		{ID: "f1", Path: "first.go", Diff: d1},
		{ID: "f2", Path: "second.go", Diff: d2},
	}, nil)

	tt := reducedTester(t, func() {
		turnchanges.Card(&state, files.Get, turnchanges.Options{})
	}, 620, 380)

	if err := tt.Focus("first.go"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleButton, "first.go"); !ok || !row.Focused {
		t.Fatalf("expected first.go focused before update, got ok=%v focused=%v", ok, row.Focused)
	}

	files.Set([]turnchanges.FileChange{
		{ID: "f1", Path: "first.go", Diff: nil},
		{ID: "f2", Path: "second.go", Diff: d2},
	})
	tt.Frame()
	tt.Frame()

	row, ok := tt.AccessByRole(ui.RoleButton, "second.go")
	if !ok || !row.Focused {
		t.Fatalf("expected focus to recover to interactive sibling second.go, got ok=%v focused=%v", ok, row.Focused)
	}
}

func TestFocusedRowLosingDiffRecoversToHeaderWhenNoInteractiveSiblings(t *testing.T) {
	d1 := sampleUnifiedDiff("old1\n", "new1\n")
	state := turnchanges.State{Expanded: true}
	files := ui.NewSignalFunc([]turnchanges.FileChange{
		{ID: "f1", Path: "first.go", Diff: d1},
		{ID: "f2", Path: "second.go", Diff: nil},
	}, nil)

	tt := reducedTester(t, func() {
		turnchanges.Card(&state, files.Get, turnchanges.Options{Title: prop.Str("Turn files")})
	}, 620, 380)

	if err := tt.Focus("first.go"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	files.Set([]turnchanges.FileChange{
		{ID: "f1", Path: "first.go", Diff: nil},
		{ID: "f2", Path: "second.go", Diff: nil},
	})
	tt.Frame()
	tt.Frame()

	header, ok := tt.AccessByRole(ui.RoleButton, "Turn files")
	if !ok || !header.Focused {
		t.Fatalf("expected focus to recover to card header when no interactive siblings remain, got ok=%v focused=%v", ok, header.Focused)
	}
}

func TestFocusedRowLosingDiffRespectsHostFocusTakeover(t *testing.T) {
	d1 := sampleUnifiedDiff("old1\n", "new1\n")
	d2 := sampleUnifiedDiff("old2\n", "new2\n")
	state := turnchanges.State{Expanded: true}
	files := ui.NewSignalFunc([]turnchanges.FileChange{
		{ID: "f1", Path: "first.go", Diff: d1},
		{ID: "f2", Path: "second.go", Diff: d2},
	}, nil)
	var outside ui.Element

	tt := reducedTester(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			turnchanges.Card(&state, files.Get, turnchanges.Options{})
			outside = button.Button("External Action", button.Options{})
		})
	}, 620, 380)

	if err := tt.Focus("first.go"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	files.Set([]turnchanges.FileChange{
		{ID: "f1", Path: "first.go", Diff: nil},
		{ID: "f2", Path: "second.go", Diff: d2},
	})
	outside.Focus()
	tt.Frame()
	tt.Frame()

	if !tt.Focused("External Action") {
		t.Fatal("row interactivity loss stole focus from explicit host focus target")
	}
}

func TestFocusedRowLosingDiffRespectsActiveOverlay(t *testing.T) {
	d1 := sampleUnifiedDiff("old1\n", "new1\n")
	d2 := sampleUnifiedDiff("old2\n", "new2\n")
	state := turnchanges.State{Expanded: true}
	files := ui.NewSignalFunc([]turnchanges.FileChange{
		{ID: "f1", Path: "first.go", Diff: d1},
		{ID: "f2", Path: "second.go", Diff: d2},
	}, nil)
	dialogOpen := ui.NewSignal(false)

	tt := reducedTester(t, func() {
		turnchanges.Card(&state, files.Get, turnchanges.Options{})
		surface.Dialog(dialogOpen, surface.DialogOptions{Title: prop.Str("Confirm")}, func() {
			button.Button("Dialog Confirm", button.Options{}).AutoFocus()
		}, nil, nil)
	}, 620, 380)

	if err := tt.Focus("first.go"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	dialogOpen.Set(true)
	tt.Frame()
	tt.Frame()
	if !tt.Focused("Dialog Confirm") {
		t.Fatal("expected Dialog Confirm focused")
	}

	files.Set([]turnchanges.FileChange{
		{ID: "f1", Path: "first.go", Diff: nil},
		{ID: "f2", Path: "second.go", Diff: d2},
	})
	tt.Frame()
	tt.Frame()

	if !tt.Focused("Dialog Confirm") {
		t.Fatal("row interactivity loss stole focus away from active overlay Dialog")
	}
}
