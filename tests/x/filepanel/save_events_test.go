package filepanel_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

// Replay each prefix independently so the probe write cannot supersede a
// pending attempt or resolve a conflict in the next step.
func TestSaveEventOrder(t *testing.T) {
	type action func(*saveWindow)
	type step struct {
		run             action
		base            string
		dirty, conflict bool
	}
	save := (*saveWindow).save
	edit := func(w *saveWindow) { w.Type("C") }
	reply := func(i int, revision string, err error) action {
		return func(w *saveWindow) { w.replies[i](revision, err) }
	}
	publish := func(revision, text string) action {
		return func(w *saveWindow) {
			doc := &filepanel.Document{Path: "doc.go", Revision: revision, Content: text}
			w.doc.Set(doc)
			w.data.Set(&filepanel.Data{Document: doc})
		}
	}
	first := step{save, "1", true, false}
	typing := step{edit, "1", true, false}
	second := step{save, "1", true, false}
	ok := reply(0, "2", nil)
	empty := reply(1, "", nil)
	fail := reply(1, "", context.Canceled)
	external := publish("3", "remote")
	rollback := publish("1", "A")
	run := func(name string, view bool, steps ...step) {
		surface := "panel"
		if view {
			surface = "view"
		}
		t.Run(surface+"/"+name, func(t *testing.T) {
			for i, want := range steps {
				t.Run("step-"+strconv.Itoa(i+1), func(t *testing.T) {
					w := newSaveWindow(t, view, true)
					for _, event := range steps[:i+1] {
						event.run(w)
						w.Frame()
					}
					dirty := w.panel.HasUnsavedChanges("doc.go")
					if view {
						dirty = w.view.HasUnsavedChanges()
					}
					if dirty != want.dirty {
						t.Errorf("dirty = %v, want %v", dirty, want.dirty)
					}
					// A fresh edit clears a failure pause, but not a conflict.
					clickEditorBody(t, w.Tester, "doc.go")
					w.Type("x")
					w.Frame()
					_, manual := w.AccessByRole(ui.RoleButton, "Save")
					if manual != want.conflict {
						t.Errorf("manual save = %v, want conflict %v", manual, want.conflict)
					}
					n := len(w.requests)
					if want.conflict {
						w.Advance(time.Second)
						if len(w.requests) != n {
							t.Errorf("conflict allowed automatic write: %+v", w.requests[n:])
							return
						}
					}
					w.save()
					if len(w.requests) != n+1 || w.requests[n].Revision != want.base {
						t.Fatalf("next write = %+v, want base %q", w.requests[n:], want.base)
					}
				})
			}
		})
	}

	run("empty-reply-after-newer-host", true, first,
		step{ok, "2", false, false}, step{edit, "2", true, false}, step{save, "2", true, false},
		step{external, "2", true, true}, step{empty, "2", false, true},
		step{edit, "2", true, true}, step{save, "2", true, true}, step{reply(2, "", nil), "3", false, false})
	run("conflict-rollback", true, first, step{publish("2", "remote"), "1", true, true},
		step{rollback, "1", true, true}, step{ok, "2", false, true})
	run("external-after-reply-next-frame", true, first, typing, step{ok, "2", true, false},
		step{save, "2", true, false}, step{external, "2", true, true}, step{empty, "2", false, true})
	run("external-after-reply-same-frame", true, first, typing,
		step{func(w *saveWindow) { w.ctx.Post(func() { ok(w); external(w) }) }, "2", true, true},
		step{func(w *saveWindow) { w.view.Refresh() }, "2", true, true})
	run("external-before-reply-same-frame", true, first,
		step{func(w *saveWindow) { w.ctx.Post(func() { external(w); ok(w) }) }, "2", false, true})
	run("edit-during-conflict-retry", true, first, typing, step{ok, "2", true, false},
		step{external, "2", true, true}, step{save, "2", true, true}, step{edit, "2", true, true},
		step{empty, "3", true, true}, step{save, "3", true, true}, step{reply(2, "4", nil), "4", false, false})

	run("matched-publication-during-conflict", true, first, typing, second,
		step{external, "1", true, true}, step{publish("4", "BC"), "4", true, true},
		step{ok, "4", true, true}, step{empty, "4", false, true})
	run("rejected-conflict-retry", true, first, step{external, "1", true, true},
		step{save, "1", true, true}, step{fail, "1", true, true},
		step{save, "1", true, true}, step{reply(2, "", nil), "3", false, false})

	for _, view := range []bool{false, true} {
		merged := step{publish("3", "BC"), "3", true, false}
		older := step{ok, "3", true, false}
		for _, tc := range []struct {
			name string
			next step
		}{
			{"merged-before-older-empty", step{empty, "3", false, false}},
			{"merged-before-older-failure", step{fail, "3", true, false}},
			{"merged-before-older-pending", step{save, "3", true, false}},
			{"merged-before-older-version", step{reply(1, "2", nil), "3", false, false}},
		} {
			run(tc.name, view, first, typing, second, merged, older, tc.next)
		}
		run("merged-and-empty-same-frame", view, first, typing, second, typing,
			step{func(w *saveWindow) { w.ctx.Post(func() { merged.run(w); empty(w) }) }, "3", true, false})
		run("duplicate-text-uses-highest-id", view, first, second,
			step{publish("3", "B"), "1", true, false}, step{ok, "3", false, false},
			step{reply(1, "3", nil), "3", false, false})
		run("duplicate-cancel-leaves-one", view, first, second,
			step{publish("3", "B"), "1", true, false}, step{fail, "3", true, false})
		run("first-snapshot-second-reply", view, first, typing, second,
			step{publish("2", "B"), "2", true, false}, step{reply(1, "3", nil), "3", false, false}, step{ok, "3", false, false})
		run("failure-then-merged", view, first, typing, second,
			step{reply(0, "", context.Canceled), "1", true, false}, merged, step{empty, "3", false, false})
		for _, tc := range []struct {
			name   string
			result action
			base   string
			dirty  bool
		}{
			{"version", reply(1, "4", nil), "4", false},
			{"empty", empty, "1", false},
			{"failure", fail, "1", true},
		} {
			remote := step{external, "3", false, false}
			back := step{rollback, "1", false, false}
			last := step{tc.result, "1", false, false}
			if view {
				remote = step{external, "1", true, true}
				back = step{rollback, "1", true, true}
				last = step{tc.result, tc.base, tc.dirty, true}
			}
			run("external-rollback-"+tc.name, view, first, typing, second, remote, back, last)
		}
	}
}
