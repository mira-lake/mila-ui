package changespanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestInlineNoteReusedIDAcrossRevisions(t *testing.T) {
	snapshot := func(rev, body string, line int) *changespanel.Data {
		return &changespanel.Data{
			Files: []changespanel.File{{Path: "a", Revision: rev, NewText: "one\ntwo"}},
			Notes: []changespanel.ReviewNote{{ID: "n", Path: "a", Line: line, Body: body}},
		}
	}
	src := ui.NewSignal(snapshot("r1", "obsolete", 1))
	var state changespanel.State
	state.ExpandAll(src.Peek().Files)
	var deleted []string
	tt := panelTester(t, func() {
		changespanel.Panel(&state, src, changespanel.Options{OnDeleteNote: func(id string) {
			deleted = append(deleted, src.Peek().Files[0].Revision+"/"+id)
		}})
	}, 800, 600)
	tt.SetLocale("en")
	for range 3 {
		tt.Frame()
	}
	if !tt.HasExactText("obsolete") {
		t.Fatal("missing original note")
	}
	src.Set(snapshot("r2", "replacement", 2))
	for range 4 {
		tt.Frame()
	}
	if tt.HasExactText("obsolete") {
		if err := tt.Click("Delete note"); err != nil {
			t.Fatal(err)
		}
		t.Fatalf("obsolete card after revision change, host received deletes %v", deleted)
	}
	if !tt.HasExactText("replacement") {
		t.Fatal("missing replacement card")
	}
	// Even identical content may belong to a different snapshot.
	del, ok := tt.Find("Delete note")
	if !ok {
		t.Fatal("missing delete action")
	}
	tt.Press(del.Center(), 0)
	src.Set(snapshot("r3", "replacement", 2))
	for range 4 {
		tt.Frame()
	}
	tt.Release(del.Center())
	if len(deleted) != 0 {
		t.Fatalf("press crossed revisions, host received deletes %v", deleted)
	}
	if err := tt.Click("Delete note"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(deleted) != 1 || deleted[0] != "r3/n" {
		t.Fatalf("host received deletes %v, want [r3/n]", deleted)
	}
}

func TestInlineDeleteBeforeLayout(t *testing.T) {
	for _, input := range []string{"pointer", "space", "enter"} {
		for _, change := range []string{"revision", "body", "removed", "refresh"} {
			t.Run(input+"/"+change, func(t *testing.T) {
				snapshot := func() *changespanel.Data {
					return &changespanel.Data{
						Files: []changespanel.File{{Path: "a", Revision: "r1", NewText: "one"}},
						Notes: []changespanel.ReviewNote{{Path: "a", Line: 1, ID: "n", Body: "original"}},
					}
				}
				d := snapshot()
				var state changespanel.State
				state.ExpandAll(d.Files)
				var deleted []string
				var src *ui.Signal[*changespanel.Data]
				tt, src := reviewPanel(t, &state, d, &changespanel.Prefs{}, changespanel.Options{OnDeleteNote: func(id string) {
					deleted = append(deleted, src.Peek().Files[0].Revision+"/"+id)
				}})
				const label = "Delete note"
				button, ok := tt.Find(label)
				if !ok {
					t.Fatal("missing delete button")
				}
				if input == "pointer" {
					tt.Press(button.Center(), 0)
				} else {
					if err := tt.Focus(label); err != nil {
						t.Fatal(err)
					}
					if input == "space" {
						tt.KeyPress(0, ui.KeySpace)
					}
				}
				next := snapshot()
				switch change {
				case "revision":
					next.Files[0].Revision = "r2"
				case "body":
					next.Notes[0].Body = "replacement"
				case "removed":
					next.Notes = nil
				}
				src.Set(next)
				// Deliver the activation before the editor lays out the new snapshot.
				switch input {
				case "pointer":
					tt.Release(button.Center())
				case "space":
					tt.KeyRelease(0, ui.KeySpace)
				case "enter":
					tt.Key(0, ui.KeyEnter)
				}
				if change == "refresh" {
					if len(deleted) != 1 || deleted[0] != "r1/n" {
						t.Fatalf("host received %v, want [r1/n]", deleted)
					}
				} else if len(deleted) > 0 {
					t.Fatalf("stale delete reached host: %v", deleted)
				}
			})
		}
	}
}

func TestNoteMetadataRefresh(t *testing.T) {
	for _, field := range []string{"end", "revision"} {
		t.Run(field, func(t *testing.T) {
			n := changespanel.ReviewNote{ID: "n", Path: "a.go", Line: 1, Body: "Check"}
			d := changespanel.Data{
				Files: []changespanel.File{{Path: n.Path, Revision: "r1", NewText: "one"}},
				Notes: []changespanel.ReviewNote{n},
			}
			var st changespanel.State
			st.ExpandAll(d.Files)
			var calls []string
			tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
				OnDeleteNote: func(id string) { calls = append(calls, id) },
			})
			if err := tt.Focus("Delete note"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.KeyPress(0, ui.KeySpace)
			if len(calls) != 0 {
				t.Fatal("activated on key down")
			}
			if field == "end" {
				n.EndLine = n.Line
			} else {
				n.Revision = "r1"
			}
			next := d
			next.Notes = []changespanel.ReviewNote{n}
			src.Set(&next)
			for range 3 {
				tt.Frame()
			}
			if !tt.Focused("Delete note") {
				t.Error("lost delete focus")
			}
			tt.KeyRelease(0, ui.KeySpace)
			tt.Frame()
			if len(calls) != 1 || calls[0] != "n" {
				t.Fatalf("deletes=%v", calls)
			}
		})
	}
}

func TestInlineDeleteBeforeLayoutAcrossOrigin(t *testing.T) {
	for _, change := range []string{"root", "scope"} {
		for _, timing := range []string{"before-layout", "after-frame"} {
			for _, input := range []string{"space", "pointer"} {
				t.Run(change+"/"+timing+"/"+input, func(t *testing.T) {
					snap := func(root string, scope changespanel.Scope) *changespanel.Data {
						return &changespanel.Data{
							RootPath: root,
							Scope:    scope,
							Files:    []changespanel.File{{Path: "a", Revision: "r1", OldText: "old", NewText: "one"}},
							Notes:    []changespanel.ReviewNote{{Path: "a", Line: 1, ID: "n", Body: "original"}},
						}
					}
					d := snap("/one", changespanel.ScopeUncommitted)
					var state changespanel.State
					state.ExpandAll(d.Files)
					var deleted []string
					var src *ui.Signal[*changespanel.Data]
					tt, src := reviewPanel(t, &state, d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{
						OnDeleteNote: func(id string) {
							cur := src.Peek()
							deleted = append(deleted, cur.RootPath+":"+string(cur.Scope)+":"+id)
						},
					})
					const label = "Delete note"
					btn, ok := tt.Find(label)
					if !ok {
						t.Fatal("missing delete button")
					}
					if input == "pointer" {
						tt.Press(btn.Center(), 0)
					} else {
						if err := tt.Focus(label); err != nil {
							t.Fatal(err)
						}
						tt.KeyPress(0, ui.KeySpace)
					}
					if change == "root" {
						src.Set(snap("/two", changespanel.ScopeUncommitted))
					} else {
						src.Set(snap("/one", changespanel.ScopeBranch))
					}
					if timing == "after-frame" {
						for range 3 {
							tt.Frame()
						}
					}
					if input == "pointer" {
						tt.Release(btn.Center())
					} else {
						tt.KeyRelease(0, ui.KeySpace)
					}
					if len(deleted) != 0 {
						t.Fatalf("stale delete crossed %s boundary (%s): %v", change, timing, deleted)
					}
					for range 3 {
						tt.Frame()
					}
					// A fresh click on the new card must still delete in the new origin.
					if err := tt.Click(label); err != nil {
						t.Fatal(err)
					}
					tt.Frame()
					if len(deleted) != 1 {
						t.Fatalf("fresh delete after %s switch failed: %v", change, deleted)
					}
				})
			}
		}
	}
}
