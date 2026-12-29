package changespanel_test

import (
	"runtime"
	"strings"
	"testing"
	"unicode/utf8"
	"unsafe"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestReviewNoteContinuity(t *testing.T) {
	f := changespanel.File{Path: "a", Revision: "one", OldText: "before", NewText: "after"}
	note := changespanel.ReviewNote{ID: "id", Path: "a", Line: 1, Body: "keep"}
	d := changespanel.Data{Files: []changespanel.File{f}, Notes: []changespanel.ReviewNote{note}}
	var st changespanel.State
	st.ExpandAll(d.Files)
	var sent []changespanel.ReviewNote
	var deleted string
	tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{}, changespanel.Options{
		OnSendNotes:  func(notes []changespanel.ReviewNote) { sent = notes },
		OnDeleteNote: func(id string) { deleted = id },
	})
	f.Revision = "two"
	src.Set(&changespanel.Data{Files: []changespanel.File{f}, Notes: d.Notes})
	tt.Frame()
	if !tt.HasText("keep") {
		t.Error("revision alone hid the inline comment")
	}
	f.NewText = "replacement"
	st.NotesOpen = true
	src.Set(&changespanel.Data{Files: []changespanel.File{f}, Notes: d.Notes})
	tt.Frame()
	if !tt.HasText("The document changed. Notes still belong to their original version.") {
		t.Errorf("missing warning: %v", tt.Texts())
	}
	if jump, ok := tt.AccessByRole(ui.RoleButton, "a:1"); !ok || !jump.Disabled {
		t.Error("changed text allowed a jump")
	}
	if !tt.HasText("Copy") {
		t.Fatal("missing copy action")
	}
	clickCenter(t, tt, ui.RoleButton, "Copy")
	if tt.Clipboard() != "keep" {
		t.Errorf("copied %q", tt.Clipboard())
	}
	if len(sent) != 0 || d.Notes[0] != note {
		t.Fatal("updated host state")
	}
	clickCenter(t, tt, ui.RoleButton, "Send to chat (1)")
	if len(sent) != 1 || sent[0].Revision != "one" || sent[0].Snippet != "after" || d.Notes[0] != note {
		t.Fatalf("incorrect source snapshot: %+v", sent)
	}
	src.Set(&d)
	tt.Frame()
	if jump, ok := tt.AccessByRole(ui.RoleButton, "a:1"); !ok || jump.Disabled {
		t.Error("original text did not restore the jump")
	}
	src.Set(&changespanel.Data{Files: []changespanel.File{f}, Notes: d.Notes})
	tt.Frame()
	clickCenter(t, tt, ui.RoleButton, "Delete note")
	if deleted != note.ID {
		t.Error("could not remove old note")
	}
}

func TestReviewNoteExcerpts(t *testing.T) {
	f := changespanel.File{Path: "a", Revision: "one", OldText: "skip\nold\ntext\nend", NewText: strings.Repeat("界", 2000)}
	d := changespanel.Data{Files: []changespanel.File{f}, Notes: []changespanel.ReviewNote{
		{ID: "old", Path: "a", OldSide: true, Line: 2, EndLine: 3},
		{ID: "new", Path: "a", Line: 1},
		{ID: "host", Path: "a", Line: 1, Revision: "original", Snippet: "supplied"},
	}}
	var sent []changespanel.ReviewNote
	tt, _ := reviewPanel(t, &changespanel.State{}, &d, &changespanel.Prefs{}, changespanel.Options{OnSendNotes: func(notes []changespanel.ReviewNote) { sent = notes }})
	clickCenter(t, tt, ui.RoleButton, "Send to chat (3)")
	if len(sent) != 3 || sent[0].Snippet != "old\ntext" || len(sent[1].Snippet) != 4095 || !utf8.ValidString(sent[1].Snippet) || sent[2] != d.Notes[2] {
		t.Fatalf("incorrect excerpts: %+v", sent)
	}
}

func TestReviewNoteScopeReturn(t *testing.T) {
	f := changespanel.File{Path: "a", Revision: "one", NewText: "after"}
	note := changespanel.ReviewNote{ID: "id", Path: "a", Line: 1, Body: "keep", Revision: "one", Snippet: "after"}
	d := changespanel.Data{Scope: changespanel.ScopeUncommitted, Files: []changespanel.File{f}, Notes: []changespanel.ReviewNote{note}}
	var st changespanel.State
	st.ExpandAll(d.Files)
	tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{}, changespanel.Options{})
	f.Revision = "two"
	updated := d
	updated.Files = []changespanel.File{f}
	src.Set(&updated)
	tt.Frame()
	src.Set(&changespanel.Data{Scope: changespanel.ScopeTurn, Files: d.Files})
	tt.Frame()
	src.Set(&updated)
	tt.Frame()
	if !tt.HasText("keep") {
		t.Fatal("switching scopes lost the unchanged inline anchor")
	}
}

func TestReviewReusedNoteID(t *testing.T) {
	for _, change := range []string{"path", "root", "line", "range", "side", "revision", "stage"} {
		t.Run(change, func(t *testing.T) {
			f := changespanel.File{Path: "a", Revision: "one", NewText: "first\nsecond", OldText: "base"}
			n := changespanel.ReviewNote{ID: "same", Path: "a", Line: 1, Body: "note", Staged: new(false)}
			d := changespanel.Data{AllowStaging: true, Files: []changespanel.File{f}, Notes: []changespanel.ReviewNote{n}}
			var st changespanel.State
			st.ExpandAll(d.Files)
			var sent []changespanel.ReviewNote
			tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{}, changespanel.Options{OnSendNotes: func(ns []changespanel.ReviewNote) { sent = ns }})
			updated := d
			want := "replacement"
			switch change {
			case "path":
				f.Path = "b"
				n.Path = f.Path
			case "root":
				updated.RootPath = "other"
			case "line":
				n.Line = 2
				want = "second"
			case "range":
				n.EndLine = 2
				want = "first\nsecond"
			case "side":
				n.OldSide = true
				want = "base"
			case "revision":
				n.Revision = "two"
			case "stage":
				n.Staged = new(true)
				f.Staged = true
			}
			if want == "replacement" {
				f.NewText = want
				f.Revision = "two"
			}
			updated.Files = []changespanel.File{f}
			if change == "stage" {
				updated.Files = append(updated.Files, d.Files[0])
			}
			updated.Notes = []changespanel.ReviewNote{n}
			st.ExpandAll(updated.Files)
			src.Set(&updated)
			tt.Frame()
			tt.Frame()
			if !tt.HasExactText("note") {
				t.Error("replacement did not appear inline")
			}
			clickCenter(t, tt, ui.RoleButton, "Send to chat (1)")
			if len(sent) != 1 || sent[0].Snippet != want || sent[0].Revision != f.Revision {
				t.Fatalf("wrong origin: %+v", sent)
			}
		})
	}
}

func TestReviewNoteMovesWithFile(t *testing.T) {
	f := changespanel.File{Path: "a", Revision: "one", NewText: "after"}
	n := changespanel.ReviewNote{ID: "same", Path: "a", Line: 1, Body: "note", Staged: new(false)}
	d := changespanel.Data{AllowStaging: true, Files: []changespanel.File{f}, Notes: []changespanel.ReviewNote{n}}
	var st changespanel.State
	st.ExpandAll(d.Files)
	tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{}, changespanel.Options{})
	f.Staged = true
	src.Set(&changespanel.Data{AllowStaging: true, Files: []changespanel.File{f}, Notes: d.Notes})
	tt.Frame()
	if !tt.HasExactText("note") {
		t.Error("staging hid inline note")
	}
	st.SetExpanded("a", false)
	st.NotesOpen = true
	st.Refresh()
	tt.Frame()
	clickCenter(t, tt, ui.RoleButton, "a:1")
	if st.SelectedPath != "a" || !st.IsExpanded("a") || *n.Staged {
		t.Error("jump failed or host note mutated")
	}
}

func TestReviewNormalizedExcerpts(t *testing.T) {
	f := changespanel.File{Path: "a", NewText: "skip\r\n  first\r\nsecond\rthird\n \t\n\n"}
	d := changespanel.Data{Files: []changespanel.File{f}, Notes: []changespanel.ReviewNote{
		{ID: "multi", Path: "a", Line: 2, EndLine: 4}, {ID: "blank", Path: "a", Line: 5, EndLine: 6}, {ID: "spaces", Path: "a", Line: 5},
	}}
	var sent []changespanel.ReviewNote
	tt, _ := reviewPanel(t, &changespanel.State{}, &d, &changespanel.Prefs{}, changespanel.Options{OnSendNotes: func(ns []changespanel.ReviewNote) { sent = ns }})
	clickCenter(t, tt, ui.RoleButton, "Send to chat (3)")
	if len(sent) != 3 || sent[0].Snippet != "  first\nsecond\nthird" || sent[1].Snippet != "" || sent[2].Snippet != "" {
		t.Fatalf("excerpts: %#v", sent)
	}
}

func TestReviewSuspendedNoteReleasesBuffers(t *testing.T) {
	var st changespanel.State
	tt, src := reviewPanel(t, &st, &changespanel.Data{}, &changespanel.Prefs{}, changespanel.Options{})
	text := strings.Repeat("line\n", 20000)
	ptr := weak.Make(unsafe.StringData(text))
	src.Set(&changespanel.Data{Scope: changespanel.ScopeUncommitted, Files: []changespanel.File{{Path: "a", NewText: text}}, Notes: []changespanel.ReviewNote{{ID: "a", Path: "a", Line: 1}}})
	tt.Frame()
	src.Set(&changespanel.Data{Scope: changespanel.ScopeTurn})
	tt.Frame()
	tt.Frame()
	for range 3 {
		runtime.GC()
	}
	if ptr.Value() != nil {
		t.Error("suspended review retained the file buffer")
	}
	runtime.KeepAlive(&st)
}

func TestReviewNoteEquivalentSingleLineRange(t *testing.T) {
	snap := func(rev, text string, end int) *changespanel.Data {
		return &changespanel.Data{
			Files: []changespanel.File{{Path: "a", Revision: rev, NewText: text}},
			Notes: []changespanel.ReviewNote{{ID: "n", Path: "a", Line: 1, EndLine: end, Body: "keep"}},
		}
	}
	var st changespanel.State
	d := snap("r1", "original", 0)
	st.ExpandAll(d.Files)
	var sent []changespanel.ReviewNote
	tt, src := reviewPanel(t, &st, d, &changespanel.Prefs{}, changespanel.Options{
		OnSendNotes: func(ns []changespanel.ReviewNote) { sent = ns },
	})
	src.Set(snap("r2", "replacement", 0))
	tt.Frame()
	if tt.HasExactText("keep") {
		t.Fatal("stale note stayed inline after content change")
	}
	src.Set(snap("r2", "replacement", 1))
	tt.Frame()
	if tt.HasExactText("keep") {
		t.Error("equivalent single-line EndLine re-anchored stale note to new content")
	}
	clickCenter(t, tt, ui.RoleButton, "Send to chat (1)")
	if len(sent) != 1 {
		t.Fatalf("sent=%+v", sent)
	}
	if sent[0].Revision != "r1" || sent[0].Snippet != "original" {
		t.Fatalf("unexpected sent note origin: %+v", sent[0])
	}
}

func TestReviewNoteSkipsUnverifiedBinaryStagingMove(t *testing.T) {
	unstaged := false
	snap := func(staged bool, size int) *changespanel.Data {
		return &changespanel.Data{
			AllowStaging: true,
			Files: []changespanel.File{
				{Path: "a"},
				{Path: "logo.png", Kind: changespanel.FileBinary, Staged: staged, ByteSize: size},
			},
			Notes: []changespanel.ReviewNote{
				{ID: "a", Path: "a", Body: "start"},
				{ID: "n", Path: "logo.png", Staged: &unstaged, Body: "old logo"},
			},
		}
	}
	var st changespanel.State
	calls := 0
	tt, src := reviewPanel(t, &st, snap(false, 1024), &changespanel.Prefs{}, changespanel.Options{
		OnSelectFile: func(string) { calls++ },
	})
	src.Set(snap(true, 4096))
	tt.Frame()
	if err := tt.Click("Review notes (2) ↓"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if st.ActiveNoteIndex != 1 {
		t.Fatalf("active note index = %d, want 1", st.ActiveNoteIndex)
	}
	if calls != 0 || st.SelectedPath != "" {
		t.Fatalf("unexpected jump to moved binary: calls=%d path=%q", calls, st.SelectedPath)
	}
}

func TestReviewNoteTwoSidedJumpAndCompletion(t *testing.T) {
	d := changespanel.Data{
		AllowStaging: true,
		Files: []changespanel.File{
			{Path: "a", Revision: "work", NewText: "w1\nw2"},
			{Path: "a", Revision: "index", Staged: true, NewText: "i1\ni2"},
		},
		Notes: []changespanel.ReviewNote{
			{ID: "n", Path: "a", Line: 1, Revision: "index", Body: "one"},
			{ID: "m", Path: "a", Line: 2, Snippet: "i2", Body: "two"},
		},
	}
	st := changespanel.State{NotesOpen: true}
	calls := 0
	var sent []changespanel.ReviewNote
	tt, _ := reviewPanel(t, &st, &d, &changespanel.Prefs{}, changespanel.Options{
		OnSelectFile: func(string) { calls++ },
		OnSendNotes:  func(ns []changespanel.ReviewNote) { sent = ns },
	})
	btn, ok := tt.AccessByRole(ui.RoleButton, "a:1")
	if !ok || btn.Disabled {
		t.Fatal("missing enabled jump button for staged note")
	}
	tt.ClickAt(btn.Bounds.Center())
	for range 3 {
		tt.Frame()
	}
	if calls != 1 || st.SelectedPath != "a" || !hasAccessContaining(tt, "i1") || hasAccessContaining(tt, "w1") {
		t.Errorf("jump to staged side failed: calls=%d selected=%q i1=%v w1=%v",
			calls, st.SelectedPath, hasAccessContaining(tt, "i1"), hasAccessContaining(tt, "w1"))
	}
	clickCenter(t, tt, ui.RoleButton, "Send to chat (2)")
	if len(sent) != 2 {
		t.Fatalf("sent=%+v", sent)
	}
	if sent[1].Revision == "work" && sent[1].Snippet == "i2" {
		t.Fatalf("conflicting note origin: %+v", sent[1])
	}
	if sent[1].Revision != "index" || sent[1].Snippet != "i2" {
		t.Fatalf("expected index origin for snippet-matched note, got %+v", sent[1])
	}
}

func TestReviewNoteScopeReturnWithNewUnstagedSide(t *testing.T) {
	index := changespanel.File{Path: "a", Revision: "index", Staged: true, NewText: "i1"}
	work := changespanel.File{Path: "a", Revision: "work", Staged: false, NewText: "w1"}
	note := changespanel.ReviewNote{ID: "n", Path: "a", Line: 1, Body: "staged note"}
	d := changespanel.Data{
		Scope:        changespanel.ScopeUncommitted,
		AllowStaging: true,
		Files:        []changespanel.File{index},
		Notes:        []changespanel.ReviewNote{note},
	}
	st := changespanel.State{NotesOpen: true}
	calls := 0
	tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{}, changespanel.Options{
		OnSelectFile: func(string) { calls++ },
	})
	src.Set(&changespanel.Data{Scope: changespanel.ScopeTurn, Files: []changespanel.File{index}})
	tt.Frame()
	returned := d
	returned.Files = []changespanel.File{work, index}
	src.Set(&returned)
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleButton, "a:1")
	if !ok || btn.Disabled {
		t.Fatal("missing enabled jump button after scope return")
	}
	tt.ClickAt(btn.Bounds.Center())
	for range 3 {
		tt.Frame()
	}
	if calls != 1 || st.SelectedPath != "a" || !hasAccessContaining(tt, "i1") || hasAccessContaining(tt, "w1") {
		t.Fatalf("jump after scope return failed: calls=%d path=%q i1=%v w1=%v",
			calls, st.SelectedPath, hasAccessContaining(tt, "i1"), hasAccessContaining(tt, "w1"))
	}
}

func TestReviewViewedDoesNotCrossWorkspaceRoot(t *testing.T) {
	f := changespanel.File{Path: "a", Kind: changespanel.FileBinary, Revision: "1", ByteSize: 100}
	d := changespanel.Data{RootPath: "/one", AllowStaging: true, Files: []changespanel.File{f}}
	var st changespanel.State
	tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{})
	clickCenter(t, tt, ui.RoleToggleButton, "Mark as viewed: a")
	if st.ReviewedCount(d.Files) != 1 {
		t.Fatal("mark not set")
	}
	f.Staged, f.ByteSize = true, 200
	next := changespanel.Data{RootPath: "/two", AllowStaging: true, Files: []changespanel.File{f}}
	src.Set(&next)
	for range 2 {
		tt.Frame()
	}
	if n := st.ReviewedCount(next.Files); n != 0 {
		t.Fatalf("reviewed mark crossed workspace root: count=%d", n)
	}
}

func TestReviewViewedDoesNotFollowPartialDiffChange(t *testing.T) {
	snapshot := func(staged bool, added uint64) *changespanel.Data {
		return &changespanel.Data{
			AllowStaging: true,
			Files:        []changespanel.File{{Path: "a.txt", Staged: staged, OldText: "base\n", Added: added}},
		}
	}
	var st changespanel.State
	calls := 0
	tt, src := reviewPanel(t, &st, snapshot(false, 1), &changespanel.Prefs{}, changespanel.Options{
		OnViewedChange: func(string, string, bool) { calls++ },
	})
	if err := tt.Click("Mark as viewed: a.txt"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if calls != 1 || st.ReviewedCount(src.Peek().Files) != 1 {
		t.Fatal("initial mark failed")
	}
	src.Set(snapshot(true, 3))
	tt.Frame()
	if got := st.ReviewedCount(src.Peek().Files); got != 0 || calls != 1 {
		t.Fatalf("partial diff move kept viewed mark: reviewed=%d calls=%d", got, calls)
	}
}

func TestReviewViewedOriginIsolation(t *testing.T) {
	t.Run("same-side-root-change", func(t *testing.T) {
		f := changespanel.File{Path: "a", Kind: changespanel.FileBinary, Revision: "1", ByteSize: 100}
		d := changespanel.Data{RootPath: "/one", AllowStaging: true, Files: []changespanel.File{f}}
		var st changespanel.State
		tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{})
		clickCenter(t, tt, ui.RoleToggleButton, "Mark as viewed: a")
		if st.ReviewedCount(d.Files) != 1 {
			t.Fatal("initial mark failed")
		}
		next := changespanel.Data{RootPath: "/two", AllowStaging: true, Files: []changespanel.File{f}}
		src.Set(&next)
		for range 2 {
			tt.Frame()
		}
		if n := st.ReviewedCount(next.Files); n != 0 {
			t.Fatalf("same-side viewed mark crossed root: count=%d", n)
		}
		if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Mark as viewed: a"); !ok {
			t.Fatal("toggle button stayed viewed after root change")
		}
		// Explicit host SetViewed in the new root still takes effect.
		st.SetViewed("a", "1", true)
		st.Refresh()
		tt.Frame()
		if n := st.ReviewedCount(next.Files); n != 1 {
			t.Fatalf("explicit host SetViewed ignored after root change: count=%d", n)
		}
	})

	t.Run("staged-root-change-same-size", func(t *testing.T) {
		f := changespanel.File{Path: "a", Kind: changespanel.FileBinary, Revision: "1", ByteSize: 100}
		d := changespanel.Data{RootPath: "/one", AllowStaging: true, Files: []changespanel.File{f}}
		var st changespanel.State
		tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{})
		clickCenter(t, tt, ui.RoleToggleButton, "Mark as viewed: a")
		f.Staged = true
		next := changespanel.Data{RootPath: "/two", AllowStaging: true, Files: []changespanel.File{f}}
		src.Set(&next)
		for range 2 {
			tt.Frame()
		}
		if n := st.ReviewedCount(next.Files); n != 0 {
			t.Fatalf("same-size staged viewed mark crossed root: count=%d", n)
		}
	})

	t.Run("scope-change", func(t *testing.T) {
		f := changespanel.File{Path: "a", Revision: "1", OldText: "old", NewText: "new"}
		d := changespanel.Data{Scope: changespanel.ScopeUncommitted, AllowStaging: true, Files: []changespanel.File{f}}
		var st changespanel.State
		tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{})
		clickCenter(t, tt, ui.RoleToggleButton, "Mark as viewed: a")
		next := changespanel.Data{Scope: changespanel.ScopeBranch, AllowStaging: true, Files: []changespanel.File{f}}
		src.Set(&next)
		for range 2 {
			tt.Frame()
		}
		if n := st.ReviewedCount(next.Files); n != 0 {
			t.Fatalf("viewed mark crossed scope: count=%d", n)
		}
	})

	t.Run("partial-edit-then-stage", func(t *testing.T) {
		snap := func(staged bool, added uint64) *changespanel.Data {
			return &changespanel.Data{
				AllowStaging: true,
				Files:        []changespanel.File{{Path: "a.txt", Staged: staged, OldText: "base\n", Added: added}},
			}
		}
		var st changespanel.State
		tt, src := reviewPanel(t, &st, snap(false, 1), &changespanel.Prefs{IndexClosed: true}, changespanel.Options{})
		clickCenter(t, tt, ui.RoleToggleButton, "Mark as viewed: a.txt")
		// Modify stats on the same unstaged side first, then stage with the updated stats.
		src.Set(snap(false, 3))
		tt.Frame()
		if n := st.ReviewedCount(src.Peek().Files); n != 0 {
			t.Fatalf("same-side partial stat edit kept viewed mark: count=%d", n)
		}
		src.Set(snap(true, 3))
		tt.Frame()
		if n := st.ReviewedCount(src.Peek().Files); n != 0 {
			t.Fatalf("partial edit followed by staging kept viewed mark: count=%d", n)
		}
	})
}

func TestReviewCompleteTextIgnoresDisplayHintsAndDisabledStaging(t *testing.T) {
	t.Run("hints-keep-draft-note-selection-and-viewed", func(t *testing.T) {
		f := changespanel.File{Path: "a.txt", Revision: "r1", OldText: "old\n", NewText: "new\n"}
		g := changespanel.File{Path: "b.txt", Revision: "r1", OldText: "b0\n", NewText: "b1\n"}
		h := changespanel.File{Path: "c.txt", Revision: "r1", OldText: "c0\n", NewText: "c1\n"}
		d := changespanel.Data{
			AllowStaging: true,
			Files:        []changespanel.File{f, g, h},
			Notes:        []changespanel.ReviewNote{{ID: "s1", Path: "a.txt", Line: 1, Body: "saved note"}},
		}
		var st changespanel.State
		st.ExpandAll(d.Files)
		var added []changespanel.ReviewNote
		tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
			OnAttachToChat: func(changespanel.SelectionRef) {},
			OnAddNote:      func(n changespanel.ReviewNote) { added = append(added, n) },
		})
		clickCenter(t, tt, ui.RoleToggleButton, "Mark as viewed: b.txt")
		if st.ReviewedCount(d.Files) != 1 {
			t.Fatal("failed to mark b.txt viewed")
		}
		row, ok := tt.AccessNamed("new")
		if !ok {
			t.Fatal("missing diff line")
		}
		tt.ClickAt(ui.Point{X: max(float32(4), row.Bounds.X-12), Y: row.Bounds.Center().Y})
		tt.Frame()
		clickCenter(t, tt, ui.RoleButton, "Add note")
		for range 3 {
			tt.Frame()
		}
		tt.Type("still editing")
		tt.Frame()
		// Select a line on c.txt so display-hint backfill must keep line selection.
		cRow, ok := tt.AccessNamed("c1")
		if !ok {
			t.Fatal("missing c.txt diff line")
		}
		tt.ClickAt(ui.Point{X: max(float32(4), cRow.Bounds.X-12), Y: cRow.Bounds.Center().Y})
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, "Attach to chat"); !ok {
			t.Fatal("missing line selection bar before display-hint backfill")
		}
		if err := tt.Focus("Add note"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()

		// Backfill display hints below large threshold and stage the viewed file.
		f.ByteSize, f.LineCount, f.Added, f.Deleted = 4, 1, 1, 1
		g.ByteSize, g.LineCount, g.Added, g.Deleted, g.Staged = 3, 1, 1, 1, true
		h.ByteSize, h.LineCount, h.Added, h.Deleted = 3, 1, 1, 1
		next := d
		next.Files = []changespanel.File{f, g, h}
		src.Set(&next)
		for range 3 {
			tt.Frame()
		}
		if !tt.HasExactText("saved note") {
			t.Error("display hint backfill hid saved inline note")
		}
		if st.ReviewedCount(next.Files) != 1 {
			t.Errorf("display hint backfill lost viewed mark on staged move: count=%d", st.ReviewedCount(next.Files))
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Attach to chat"); !ok {
			t.Error("display hint backfill cleared line selection")
		}
		field, ok := tt.AccessByRole(ui.RoleTextField, "Add note")
		if !ok || !field.Focused || field.Value != "still editing" {
			t.Fatalf("draft interrupted by display hints: ok=%v focused=%v val=%q", ok, field.Focused, field.Value)
		}
		tt.Key(ui.Ctrl, ui.KeyEnter)
		tt.Frame()
		if len(added) != 1 || added[0].Body != "still editing" {
			t.Fatalf("draft failed to submit after display hint backfill: %+v", added)
		}
	})

	t.Run("disabled-staging-ignores-staged-flag", func(t *testing.T) {
		f := changespanel.File{Path: "a.txt", Revision: "r1", OldText: "old\n", NewText: "new\n", Staged: false}
		g := changespanel.File{Path: "b.txt", Revision: "r1", OldText: "b0\n", NewText: "b1\n", Staged: false}
		d := changespanel.Data{
			AllowStaging: false,
			Files:        []changespanel.File{f, g},
			Notes:        []changespanel.ReviewNote{{ID: "s1", Path: "a.txt", Line: 1, Body: "saved note"}},
		}
		var st changespanel.State
		st.ExpandAll(d.Files)
		var added []changespanel.ReviewNote
		tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
			OnAttachToChat: func(changespanel.SelectionRef) {},
			OnAddNote:      func(n changespanel.ReviewNote) { added = append(added, n) },
		})
		clickCenter(t, tt, ui.RoleToggleButton, "Mark as viewed: b.txt")
		row, ok := tt.AccessNamed("new")
		if !ok {
			t.Fatal("missing diff line")
		}
		tt.ClickAt(ui.Point{X: max(float32(4), row.Bounds.X-12), Y: row.Bounds.Center().Y})
		tt.Frame()
		clickCenter(t, tt, ui.RoleButton, "Add note")
		for range 3 {
			tt.Frame()
		}
		tt.Type("keep draft")
		tt.Frame()

		f.Staged, g.Staged = true, true
		next := d
		next.Files = []changespanel.File{f, g}
		src.Set(&next)
		for range 3 {
			tt.Frame()
		}
		if !tt.HasExactText("saved note") {
			t.Error("Staged flip with AllowStaging=false hid saved note")
		}
		if st.ReviewedCount(next.Files) != 1 {
			t.Errorf("Staged flip with AllowStaging=false lost viewed mark: count=%d", st.ReviewedCount(next.Files))
		}
		tt.Key(ui.Ctrl, ui.KeyEnter)
		tt.Frame()
		if len(added) != 1 || added[0].Body != "keep draft" {
			t.Fatalf("draft failed to submit after Staged flip with AllowStaging=false: %+v", added)
		}
	})
}

func TestReviewNoteSnippetBackfillAndMissingTextSide(t *testing.T) {
	t.Run("delayed-snippet-backfill", func(t *testing.T) {
		files := []changespanel.File{
			{Path: "a", Revision: "work", OldText: "w0\nw0", NewText: "w1\nw2"},
			{Path: "a", Revision: "index", Staged: true, OldText: "i0\ni0", NewText: "i1\ni2"},
		}
		d := changespanel.Data{
			AllowStaging: true,
			Files:        files,
			Notes:        []changespanel.ReviewNote{{ID: "m", Path: "a", Line: 2, Body: "two"}},
		}
		st := changespanel.State{NotesOpen: true}
		var sent []changespanel.ReviewNote
		tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
			OnSendNotes: func(ns []changespanel.ReviewNote) { sent = ns },
		})
		// Host later backfills Snippet "i2" on the existing note.
		next := d
		next.Notes = []changespanel.ReviewNote{{ID: "m", Path: "a", Line: 2, Snippet: "i2", Body: "two"}}
		src.Set(&next)
		for range 2 {
			tt.Frame()
		}
		clickCenter(t, tt, ui.RoleButton, "a:2")
		for range 3 {
			tt.Frame()
		}
		if !hasAccessContaining(tt, "i2") || hasAccessContaining(tt, "w2") {
			t.Fatalf("delayed snippet jump expanded wrong side: has i2=%v has w2=%v",
				hasAccessContaining(tt, "i2"), hasAccessContaining(tt, "w2"))
		}
		clickCenter(t, tt, ui.RoleButton, "Send to chat (1)")
		if len(sent) != 1 || sent[0].Revision != "index" || sent[0].Snippet != "i2" {
			t.Fatalf("unexpected sent note: %+v", sent)
		}
	})

	t.Run("missing-text-work-does-not-steal-snippet", func(t *testing.T) {
		d := changespanel.Data{
			AllowStaging: true,
			Files: []changespanel.File{
				{Path: "a", Revision: "work"},
				{Path: "a", Revision: "index", Staged: true, OldText: "i0\ni0", NewText: "i1\ni2"},
			},
			Notes: []changespanel.ReviewNote{{ID: "m", Path: "a", Line: 2, Snippet: "i2", Body: "two"}},
		}
		st := changespanel.State{NotesOpen: true}
		var sent []changespanel.ReviewNote
		tt, _ := reviewPanel(t, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
			OnSendNotes: func(ns []changespanel.ReviewNote) { sent = ns },
		})
		clickCenter(t, tt, ui.RoleButton, "a:2")
		for range 3 {
			tt.Frame()
		}
		if !hasAccessContaining(tt, "i2") {
			t.Fatalf("missing-text work side stole jump from verified index side: texts=%v", tt.Texts())
		}
		clickCenter(t, tt, ui.RoleButton, "Send to chat (1)")
		if len(sent) != 1 || sent[0].Revision != "index" || sent[0].Snippet != "i2" {
			t.Fatalf("missing-text work side polluted completion: %+v", sent)
		}
	})

	t.Run("single-missing-text-does-not-infer-revision", func(t *testing.T) {
		d := changespanel.Data{
			AllowStaging: true,
			Files:        []changespanel.File{{Path: "a", Revision: "work"}},
			Notes:        []changespanel.ReviewNote{{ID: "m", Path: "a", Line: 2, Snippet: "i2", Body: "two"}},
		}
		st := changespanel.State{NotesOpen: true}
		var sent []changespanel.ReviewNote
		tt, _ := reviewPanel(t, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
			OnSendNotes: func(ns []changespanel.ReviewNote) { sent = ns },
		})
		clickCenter(t, tt, ui.RoleButton, "Send to chat (1)")
		if len(sent) != 1 || sent[0].Revision != "" || sent[0].Snippet != "i2" {
			t.Fatalf("inferred revision from unverified missing-text file: %+v", sent)
		}
	})
}

func TestReviewNoteStagedMoveThenNewUnstagedEdit(t *testing.T) {
	for _, explicitSide := range []bool{true, false} {
		name := "path-only"
		if explicitSide {
			name = "explicit-unstaged"
		}
		t.Run(name, func(t *testing.T) {
			f := changespanel.File{Path: "a", Revision: "r1", OldText: "base", NewText: "reviewed"}
			n := changespanel.ReviewNote{ID: "n", Path: "a", Line: 1, Body: "keep"}
			if explicitSide {
				unstaged := false
				n.Staged = &unstaged
			}
			d := changespanel.Data{
				AllowStaging: true,
				Files:        []changespanel.File{f},
				Notes:        []changespanel.ReviewNote{n},
			}
			st := changespanel.State{NotesOpen: true}
			var sent []changespanel.ReviewNote
			calls := 0
			tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
				OnSelectFile: func(string) { calls++ },
				OnSendNotes:  func(ns []changespanel.ReviewNote) { sent = ns },
			})
			// Stage the entire file unchanged.
			staged := f
			staged.Staged = true
			src.Set(&changespanel.Data{AllowStaging: true, Files: []changespanel.File{staged}, Notes: d.Notes})
			tt.Frame()
			// Edit the working tree so both unstaged (edited) and staged (unchanged) exist.
			work := changespanel.File{Path: "a", Revision: "r2", OldText: "reviewed", NewText: "edited"}
			src.Set(&changespanel.Data{AllowStaging: true, Files: []changespanel.File{work, staged}, Notes: d.Notes})
			for range 2 {
				tt.Frame()
			}
			btn, ok := tt.AccessByRole(ui.RoleButton, "a:1")
			if !ok || btn.Disabled {
				t.Fatal("note became stale after unstaged edit despite unchanged staged side")
			}
			tt.ClickAt(btn.Bounds.Center())
			for range 3 {
				tt.Frame()
			}
			if calls != 1 || !hasAccessContaining(tt, "reviewed") || hasAccessContaining(tt, "edited") {
				t.Fatalf("jump did not open unchanged staged side: calls=%d reviewed=%v edited=%v",
					calls, hasAccessContaining(tt, "reviewed"), hasAccessContaining(tt, "edited"))
			}
			if !tt.HasExactText("keep") {
				t.Error("inline note missing on unchanged staged side")
			}
			clickCenter(t, tt, ui.RoleButton, "Send to chat (1)")
			if len(sent) != 1 || sent[0].Revision != "r1" || sent[0].Snippet != "reviewed" {
				t.Fatalf("sent origin mutated: %+v", sent)
			}
			if explicitSide && (sent[0].Staged == nil || *sent[0].Staged) {
				t.Fatalf("sent Staged flag mutated: %+v", sent[0].Staged)
			}
		})
	}
}

func TestReviewPartialSingleSideDoesNotMigrate(t *testing.T) {
	t.Run("modified-old-only-partial-delete", func(t *testing.T) {
		unstaged := false
		snap := func(staged bool) *changespanel.Data {
			return &changespanel.Data{
				AllowStaging: true,
				Files: []changespanel.File{{
					Path:    "a.txt",
					Kind:    changespanel.FileModified,
					Staged:  staged,
					OldText: "a\nb\nc\n",
					Deleted: 1,
				}},
				Notes: []changespanel.ReviewNote{{
					ID:      "n",
					Path:    "a.txt",
					Line:    1,
					OldSide: true,
					Staged:  &unstaged,
					Body:    "check",
				}},
			}
		}
		var st changespanel.State
		st.NotesOpen = true
		tt, src := reviewPanel(t, &st, snap(false), &changespanel.Prefs{IndexClosed: true}, changespanel.Options{})
		clickCenter(t, tt, ui.RoleToggleButton, "Mark as viewed: a.txt")
		if st.ReviewedCount(src.Peek().Files) != 1 {
			t.Fatal("initial mark failed")
		}
		src.Set(snap(true))
		tt.Frame()
		if n := st.ReviewedCount(src.Peek().Files); n != 0 {
			t.Fatalf("partial old-only modified file migrated viewed mark: count=%d", n)
		}
		if btn, ok := tt.AccessByRole(ui.RoleButton, "a.txt:1"); !ok || !btn.Disabled {
			t.Fatal("partial old-only modified file migrated note")
		}
	})

	t.Run("modified-new-only-partial-add", func(t *testing.T) {
		snap := func(staged bool) *changespanel.Data {
			return &changespanel.Data{
				AllowStaging: true,
				Files: []changespanel.File{{
					Path:    "a.txt",
					Kind:    changespanel.FileModified,
					Staged:  staged,
					NewText: "a\nb\nc\n",
					Added:   1,
				}},
			}
		}
		var st changespanel.State
		tt, src := reviewPanel(t, &st, snap(false), &changespanel.Prefs{IndexClosed: true}, changespanel.Options{})
		clickCenter(t, tt, ui.RoleToggleButton, "Mark as viewed: a.txt")
		src.Set(snap(true))
		tt.Frame()
		if n := st.ReviewedCount(src.Peek().Files); n != 0 {
			t.Fatalf("partial new-only modified file migrated viewed mark: count=%d", n)
		}
	})

	t.Run("whole-file-added-and-deleted-still-migrate", func(t *testing.T) {
		for _, kind := range []changespanel.FileKind{changespanel.FileAdded, changespanel.FileDeleted} {
			f := changespanel.File{Path: "a.txt", Kind: kind}
			if kind == changespanel.FileAdded {
				f.NewText = "added\n"
				f.Added = 1
			} else {
				f.OldText = "deleted\n"
				f.Deleted = 1
			}
			var st changespanel.State
			tt, src := reviewPanel(t, &st, &changespanel.Data{AllowStaging: true, Files: []changespanel.File{f}}, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{})
			clickCenter(t, tt, ui.RoleToggleButton, "Mark as viewed: a.txt")
			f.Staged = true
			src.Set(&changespanel.Data{AllowStaging: true, Files: []changespanel.File{f}})
			tt.Frame()
			if n := st.ReviewedCount(src.Peek().Files); n != 1 {
				t.Fatalf("kind=%v whole-file move lost viewed mark: count=%d", kind, n)
			}
		}
	})
}
