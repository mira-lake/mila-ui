package turnchanges_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/x/turnchanges"
)

func previewPath(f turnchanges.FileChange) { ui.Text("preview " + f.Path) }

func TestControlledReusedKey(t *testing.T) {
	a, b := turnchanges.FileChange{Path: "a.go"}, turnchanges.FileChange{ID: "a.go", Path: "b.go"}
	state := turnchanges.State{Expanded: true, ExpandedFile: map[string]bool{"a.go": true}}
	files := ui.NewSignalFunc([]turnchanges.FileChange{a}, nil)
	accept := false
	tt := reducedTester(t, func() {
		turnchanges.Card(&state, files.Get, turnchanges.Options{RenderPreview: previewPath, OnStateChange: func(next turnchanges.State) {
			if accept {
				state = next
			}
			state.Refresh()
		}})
	}, 620, 380)
	files.Set([]turnchanges.FileChange{a, b})
	tt.Frame()
	files.Set([]turnchanges.FileChange{b})
	tt.Frame()
	if tt.HasText("preview b.go") {
		t.Fatal("old path opened the new ID")
	}
	for _, want := range []bool{false, true, false} {
		if err := tt.Click("b.go"); err != nil {
			t.Fatal(err)
		}
		if tt.HasText("preview b.go") != want {
			t.Fatalf("accept=%v want preview=%v state=%v", accept, want, state.ExpandedFile)
		}
		accept = true
	}
}

func TestPathFocusAcrossCollision(t *testing.T) {
	a, b := turnchanges.FileChange{Path: "a.go"}, turnchanges.FileChange{ID: "a.go", Path: "b.go"}
	state := turnchanges.State{Expanded: true, ExpandedFile: map[string]bool{"a.go": true}}
	files := ui.NewSignalFunc([]turnchanges.FileChange{a}, nil)
	tt := reducedTester(t, func() {
		turnchanges.Card(&state, files.Get, turnchanges.Options{RenderPreview: previewPath})
	}, 620, 380)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	files.Set([]turnchanges.FileChange{b, a})
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleButton, "a.go"); !ok || !row.Focused || !tt.HasText("preview a.go") {
		t.Fatalf("lost path identity: %+v", row)
	}
	tt.Key(0, ui.KeyEnter)
	if tt.HasText("preview a.go") || tt.HasText("preview b.go") {
		t.Fatal("Enter toggled the wrong preview")
	}
	files.Set([]turnchanges.FileChange{b})
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleButton, "b.go"); !ok || !row.Focused {
		t.Fatal("remaining row did not receive focus")
	}
}

func TestFirstDuplicateID(t *testing.T) {
	state := turnchanges.State{Expanded: true, ExpandedFile: map[string]bool{"dup": true, "": true}}
	files := []turnchanges.FileChange{{ID: "dup", Path: "a.go"}, {ID: "dup", Path: "b.go"}, {}}
	tt := reducedTester(t, func() { turnchanges.Card(&state, files, turnchanges.Options{RenderPreview: previewPath}) }, 620, 380)
	if !tt.HasText("preview a.go") || tt.HasText("preview b.go") || slices.Contains(tt.Texts(), "preview ") {
		t.Fatal(tt.Texts())
	}
}

func TestPathMetadataUpdate(t *testing.T) {
	for _, f := range []turnchanges.FileChange{{Path: "a.go", Kind: turnchanges.FileAdded}, {Path: "a.go", PreviousPath: "old.go"}} {
		state := turnchanges.State{Expanded: true, ExpandedFile: map[string]bool{"a.go": true}}
		files := ui.NewSignalFunc([]turnchanges.FileChange{{Path: "a.go"}}, nil)
		tt := reducedTester(t, func() { turnchanges.Card(&state, files.Get, turnchanges.Options{RenderPreview: previewPath}) }, 620, 380)
		files.Set([]turnchanges.FileChange{f})
		tt.Frame()
		if !tt.HasText("preview a.go") {
			t.Errorf("metadata update closed preview: %+v", f)
		}
	}
}

func TestCustomPreviewRevision(t *testing.T) {
	state := turnchanges.State{Expanded: true, ExpandedFile: map[string]bool{"a.go": true}}
	diff := sampleUnifiedDiff("old", "new")
	rev := ui.NewSignal(uint64(0))
	files := ui.NewSignalFunc([]turnchanges.FileChange{{Path: "a.go", Diff: diff}}, nil)
	builds := 0
	tt := reducedTester(t, func() {
		turnchanges.Card(&state, files.Get, turnchanges.Options{Revision: rev.Get, RenderPreview: func(f turnchanges.FileChange) {
			builds++
			ui.Text(fmt.Sprintf("context %d", f.Diff.ContextLines))
		}})
	}, 620, 380)
	files.Set([]turnchanges.FileChange{{Path: "a.go", Diff: diff}})
	tt.Frame()
	if builds != 1 {
		t.Fatalf("equivalent snapshot built %d times", builds)
	}
	diff.ContextLines = 10
	rev.Set(1)
	tt.Frame()
	if builds != 2 || !tt.HasText("context 10") {
		t.Fatalf("builds=%d texts=%v", builds, tt.Texts())
	}
}

func TestOverflowFocusRecovery(t *testing.T) {
	for _, outside := range []bool{false, true} {
		state := turnchanges.State{Expanded: true}
		rows := []turnchanges.FileChange{{Path: "a.go"}, {Path: "b.go"}}
		files := ui.NewSignalFunc(rows, nil)
		tt := reducedTester(t, func() {
			ui.Column().Children(func() {
				turnchanges.Card(&state, files.Get, turnchanges.Options{VisibleLimit: 1, OnOpenFile: func(turnchanges.FileChange) {}})
				ui.Button("Outside")
			})
		}, 620, 380)
		tt.SetLocale("en")
		for range 4 {
			tt.Key(0, ui.KeyTab)
		}
		if btn, ok := tt.AccessByRole(ui.RoleButton, "Show 1 more file"); !ok || !btn.Focused {
			t.Fatal("toggle not focused")
		}
		want := "1 changed file"
		if outside {
			tt.Key(0, ui.KeyTab)
			want = "Outside"
		}
		files.Set(rows[:1])
		tt.Frame()
		if btn, ok := tt.AccessByRole(ui.RoleButton, want); !ok || !btn.Focused {
			t.Errorf("expected focus on %s", want)
		}
	}
}

func TestKindDescription(t *testing.T) {
	state := turnchanges.State{Expanded: true}
	rows := []turnchanges.FileChange{{Path: "src/a.go", Kind: turnchanges.FileAdded}}
	files := ui.NewSignalFunc(rows, nil)
	tt := reducedTester(t, func() {
		turnchanges.Card(&state, files.Get, turnchanges.Options{OnOpenFile: func(turnchanges.FileChange) {}})
	}, 620, 380)
	for _, step := range []struct {
		kind         turnchanges.FileChangeKind
		locale, word string
	}{{turnchanges.FileAdded, "en", "Added"}, {turnchanges.FileDeleted, "en", "Deleted"}, {turnchanges.FileAdded, "zh-Hans", "新增"}} {
		tt.SetLocale(step.locale)
		rows[0].Kind = step.kind
		files.Set(rows)
		tt.Frame()
		if row, ok := tt.AccessByRole(ui.RoleButton, "a.go"); !ok || !strings.Contains(row.Description, step.word) || !strings.Contains(row.Description, "src/a.go") {
			t.Errorf("want %q and path, got %q", step.word, row.Description)
		}
	}
}

func TestUnknownKindColumn(t *testing.T) {
	state := turnchanges.State{Expanded: true}
	rows := []turnchanges.FileChange{{Path: "a.go", Stats: diffviewer.DiffCounts{Added: 128, Status: diffviewer.StatsComplete}}}
	files := ui.NewSignalFunc(rows, nil)
	tt := reducedTester(t, func() {
		turnchanges.Card(&state, files.Get, turnchanges.Options{Total: func() *diffviewer.DiffCounts {
			return &diffviewer.DiffCounts{Added: 150, Status: diffviewer.StatsComplete}
		}})
	}, 620, 380)
	before, found := tt.Find("+128")
	rows[0].Kind = 255
	files.Set(rows)
	tt.Frame()
	if after, ok := tt.Find("+128"); !ok || !found || before.X != after.X {
		t.Errorf("unknown kind moved stats: %v to %v", before, after)
	}
}

func BenchmarkCardUpdates(b *testing.B) {
	for _, kind := range []string{"Equivalent", "Count", "Diff"} {
		b.Run(kind, func(b *testing.B) {
			rows := make([]turnchanges.FileChange, 300)
			diff := sampleUnifiedDiff("old", "new")
			for i := range rows {
				rows[i] = turnchanges.FileChange{ID: fmt.Sprint(i), Path: fmt.Sprintf("a%d.go", i), Stats: diffviewer.DiffCounts{Added: uint64(i), Deleted: uint64(i + 300), Status: diffviewer.StatsComplete}}
			}
			if kind == "Count" {
				rows[0].Stats.Added = 700
			}
			files := ui.NewSignalFunc(rows, nil)
			state := turnchanges.State{Expanded: true}
			tt := reducedTester(b, func() { turnchanges.Card(&state, files.Get, turnchanges.Options{RenderPreview: previewPath}) }, 620, 380)
			tt.Frame()
			b.ReportAllocs()
			for b.Loop() {
				switch kind {
				case "Count":
					rows[0].Stats.Added++
				case "Diff":
					if rows[0].Diff != nil {
						rows[0].Diff = nil
					} else {
						rows[0].Diff = diff
					}
				}
				files.Set(rows)
				tt.Frame()
			}
		})
	}
}

func TestDuplicateFocusAfterRemoval(t *testing.T) {
	rows := []turnchanges.FileChange{{ID: "dup", Path: "a.go"}, {ID: "dup", Path: "b.go"}, {ID: "dup", Path: "c.go"}}
	files := ui.NewSignalFunc(rows, nil)
	state := turnchanges.State{Expanded: true}
	tt := reducedTester(t, func() {
		turnchanges.Card(&state, files.Get, turnchanges.Options{RenderPreview: previewPath})
	}, 620, 380)
	for range 4 {
		tt.Key(0, ui.KeyTab)
	}
	if row, ok := tt.AccessByRole(ui.RoleButton, "c.go"); !ok || !row.Focused {
		t.Fatal("last duplicate did not receive focus")
	}
	files.Set(rows[:2])
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleButton, "b.go"); !ok || !row.Focused {
		t.Fatal("deleting the last duplicate did not focus its neighbor")
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("preview b.go") || tt.HasText("preview a.go") {
		t.Fatal(tt.Texts())
	}
}
