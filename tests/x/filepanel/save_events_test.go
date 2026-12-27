package filepanel_test

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

// A second save is an intent, never an independent write. Each sequence
// therefore completes the first request before inspecting the next one.
func TestSaveEventOrder(t *testing.T) {
	for _, tc := range []struct {
		name                string
		edit, before, after bool
	}{
		{"empty-reply-after-newer-host", false, false, false},
		{"conflict-rollback", true, true, false},
		{"external-after-reply-next-frame", true, false, false},
		{"external-after-reply-same-frame", true, false, true},
		{"external-before-reply-same-frame", false, true, true},
		{"edit-during-conflict-retry", true, false, false},
		{"matched-publication-during-conflict", true, true, false},
		{"rejected-conflict-retry", true, false, false},
	} {
		t.Run("view/"+tc.name, func(t *testing.T) {
			w := newSaveWindow(t, true, true)
			w.save()
			if tc.edit {
				w.Type("C")
				w.Frame()
			}
			finish := func() { w.replies[0]("2", nil) }
			publish := func() { w.publish("3", "remote") }
			if tc.name == "empty-reply-after-newer-host" {
				finish()
				w.Frame()
				w.Type("C")
				w.save()
				w.expectWrites(t, 2, "2", "BC")
				publish()
				w.Frame()
				w.replies[1]("", nil)
				w.Frame()
				if w.view.Code.Buffer.String() != "remote" || w.view.HasUnsavedChanges() {
					t.Fatal("clean view missed publication")
				}
				return
			}
			if tc.name == "conflict-rollback" {
				publish()
				w.Frame()
				w.publish("1", "")
				w.Frame()
				finish()
				w.Frame()
				w.Advance(time.Second)
				w.expectWrites(t, 2, "2", "BC")
				return
			}
			if tc.after {
				w.ctx.Post(func() {
					if tc.before {
						publish()
						finish()
					} else {
						finish()
						publish()
					}
				})
			} else if tc.before {
				publish()
				w.Frame()
				w.publish("4", "BC")
				w.Frame()
				finish()
			} else {
				finish()
				w.Frame()
				publish()
			}
			w.Frame()
			if !tc.edit {
				if w.view.Code.Buffer.String() != "remote" || w.view.HasUnsavedChanges() {
					t.Fatal("clean view did not reload")
				}
				return
			}
			w.Advance(time.Second)
			w.expectWrites(t, 1, "1", "B")
			w.save()
			w.expectWrites(t, 2, "2", "BC")
			if tc.name == "rejected-conflict-retry" {
				w.replies[1]("", context.Canceled)
				w.Advance(time.Second)
				w.expectWrites(t, 2, "2", "BC")
				w.save()
				w.expectWrites(t, 3, "2", "BC")
			}
			if tc.name == "edit-during-conflict-retry" {
				w.Type("D")
			}
			n := len(w.requests)
			w.replies[n-1]("", nil)
			w.Frame()
			w.Type("X")
			w.Advance(time.Second)
			base, text := "3", "BCX"
			if tc.before {
				base = "4"
			}
			if tc.name == "edit-during-conflict-retry" {
				text = "BCDX"
			}
			w.expectWrites(t, n+1, base, text)
		})
	}
	for _, surface := range []string{"panel", "view"} {
		for _, tc := range []struct {
			name, version string
			fail          bool
		}{
			{"merged-before-older-empty", "", false},
			{"merged-before-older-failure", "", true},
			{"merged-before-older-pending", "3", false},
			{"merged-before-older-version", "3", false},
			{"merged-and-empty-same-frame", "", false},
			{"duplicate-text-coalesces", "", false},
			{"duplicate-cancel-leaves-one", "", true},
			{"first-snapshot-second-reply", "3", false},
			{"failure-then-merged", "3", false},
			{"external-rollback-version", "3", false},
			{"external-rollback-empty", "", false},
			{"external-rollback-failure", "", true},
		} {
			t.Run(surface+"/"+tc.name, func(t *testing.T) {
				w := newSaveWindow(t, surface == "view", false)
				w.save()
				duplicate := tc.name == "duplicate-text-coalesces" || tc.name == "duplicate-cancel-leaves-one"
				if !duplicate {
					w.Type("C")
				}
				w.save()
				w.expectWrites(t, 1, "1", "B")
				if duplicate {
					var err error
					if tc.fail {
						err = context.Canceled
					}
					w.replies[0]("2", err)
					w.Frame()
					w.expectWrites(t, 1, "1", "B")
					if w.dirtyState(surface) == tc.fail {
						return
					}
					t.Fatal("duplicate save changed acknowledgment")
				}
				base := "2"
				switch tc.name {
				case "external-rollback-version", "external-rollback-empty", "external-rollback-failure":
					w.publish("remote", "other")
					w.Frame()
					w.publish("1", "")
					w.Frame()
				case "failure-then-merged":
					base = "1"
				default:
					w.publish("2", "B")
					w.Frame()
				}
				if base == "1" {
					w.replies[0]("", context.Canceled)
				} else {
					w.replies[0]("2", nil)
				}
				w.Frame()
				w.expectWrites(t, 2, base, "BC")
				if tc.name == "merged-before-older-pending" {
					w.Type("D")
					w.save()
					w.expectWrites(t, 2, base, "BC")
				}
				finish := func() {
					w.replies[0]("ignored", nil)
					if tc.fail {
						w.replies[1]("", context.Canceled)
					} else {
						w.replies[1](tc.version, nil)
					}
				}
				if tc.name == "merged-and-empty-same-frame" {
					w.ctx.Post(func() { w.publish("2", "BC"); finish() })
				} else {
					finish()
				}
				w.Frame()
				if tc.name == "merged-before-older-pending" {
					w.expectWrites(t, 3, "3", "BCD")
					return
				}
				if tc.version != "" {
					base = tc.version
				}
				if w.dirtyState(surface) != tc.fail {
					t.Fatal("wrong saved baseline")
				}
				w.Type("X")
				w.save()
				w.expectWrites(t, 3, base, "BCX")
			})
		}
	}
}

func (w *saveWindow) dirtyState(surface string) bool {
	if surface == "view" {
		return w.view.HasUnsavedChanges()
	}
	return w.panel.HasUnsavedChanges(w.doc.Peek().Path)
}

func TestSaveConflictAfterUndo(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := newDraftWindow(t, true, true, path)
			w.publish("2", "remote")
			w.Frame()
			w.Key(ui.Cmd, ui.KeyZ)
			w.Frame()
			w.Frame()
			if w.view.HasUnsavedChanges() || fileViewText(&w.view, path) != "remote" {
				t.Fatalf("after undo: %q", fileViewText(&w.view, path))
			}
		})
	}
}

// Even if an external document contains exactly the queued draft, its
// revision cannot acknowledge a write that has not been dispatched.
func TestSaveMergedPublicationBeforeFirstReply(t *testing.T) {
	for _, surface := range []string{"panel", "view"} {
		for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
			t.Run(surface+"/"+path, func(t *testing.T) {
				w := newDraftWindow(t, surface == "view", true, path)
				w.save()
				w.replace("BC")
				w.save()
				d := &filepanel.Document{Path: path, Revision: "3", Content: "BC"}
				w.doc.Set(d)
				w.data.Set(&filepanel.Data{Document: d})
				w.Frame()
				w.expectWrites(t, 1, "1", "B")
				w.replies[0]("2", nil)
				w.Frame()
				w.Advance(time.Second)
				w.expectWrites(t, 1, "1", "B")
				if w.dirtyState(surface) != (surface == "view") {
					t.Fatal("same text was treated as a receipt")
				}
				if surface == "view" {
					w.save()
					w.expectWrites(t, 2, "2", "BC")
					w.replies[1]("", nil)
					w.Frame()
				} else {
					clickEditorBody(t, w.Tester, path)
				}
				w.replace("D")
				w.Advance(time.Second)
				count := 2
				if surface == "view" {
					count++
				}
				w.expectWrites(t, count, "3", "D")
			})
		}
	}
}
