package filepanel_test

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestDraftTransitionSequences(t *testing.T) {
	for i := range 100 {
		seed := uint64(4481 + i)
		t.Run(strconv.Itoa(int(seed)), func(t *testing.T) { walkTransitions(t, rand.New(rand.NewPCG(seed, 1))) })
	}
}

// Keep storage and the last published snapshot independent. In particular,
// a successful write does not imply that a watcher has published it yet.
func walkTransitions(t *testing.T, r *rand.Rand) {
	view := r.IntN(2) == 0
	path := []string{"doc.go", "doc.md"}[r.IntN(2)]
	disk, rev, text := "A", "1", "B"
	doc := &filepanel.Document{Path: path, Content: disk, Revision: rev, Draft: new(text)}
	if r.IntN(4) == 0 {
		doc.Draft = nil
		text = disk
	}
	var panel *sessionWindow
	var w *saveWindow
	var events *[]string
	if view {
		w = openFileWindow(t, true, true, doc)
	} else {
		panel = mountPanelDocument(t, doc, true, 760)
		w = panel.saveWindow
		if doc.Draft != nil {
			panel.draft = func() string { return "B" }
		}
		events = panel.recordDrafts()
	}
	t.Logf("view=%t path=%s draft=%s", view, path, text)
	var pending, undo, redo string
	var paused, detached, moved, loading, closed, parked, marked bool
	var count int
	show := func(d *filepanel.Document) {
		if view {
			w.doc.Set(d)
		} else {
			w.data.Set(&filepanel.Data{Document: d, OpenFiles: []string{path, "other.go"}})
		}
	}
	finish := func(empty bool) {
		// A write detached by unmount cannot restart its old timer.
		// A panel remounted with a dirty buffer arms its own timer.
		newTimer := !view && (!w.visible.Peek() || text != disk)
		if !moved {
			disk = pending
			if !empty {
				rev = strconv.Itoa(count + 1)
			}
		}
		paused = detached && !newTimer && text != disk
		pending, detached, moved = "", false, false
		ack := rev
		if empty {
			ack = ""
		}
		w.replies[count-1](ack, nil)
	}
	for step := range 12 {
		visible := w.visible.Peek()
		dirty := text != disk
		var choices []string
		add := func(ops ...string) { choices = append(choices, ops...) }
		if pending != "" {
			add("ok", "empty", "empty")
		}
		switch {
		case closed:
			add("open")
		case parked:
			add("return")
			if disk != "B" {
				add("replacement", "replacement")
			}
		case !visible:
			add("mount", "mount")
			if !view && pending == "" && dirty {
				add("publish")
			}
		case marked:
			add("detach", "remount")
		case loading:
			add("ready")
		default:
			add("edit", "edit", "mark", "detach", "remount", "reset", "close")
			if pending == "" {
				add("tick")
				if dirty {
					add("save", "save")
				} else if !view {
					add("park", "park")
				}
			}
			if undo != "" {
				add("undo")
			}
			if redo != "" {
				add("redo", "redo")
			}
		}
		if view && visible && !closed && !marked {
			add("move")
			if pending != "" {
				add("move-receipt", "move-receipt")
			}
			if !loading {
				add("loading")
			}
		}
		op := choices[r.IntN(len(choices))]
		t.Logf("%d %s", step, op)
		before := 0
		if !view {
			before = len(*events)
		}
		switch op {
		case "edit", "save", "mark", "undo", "redo":
			clickEditorBody(t, w.Tester, path)
		}
		switch op {
		case "edit":
			undo, redo, paused, detached = text, "", false, false
			text = fmt.Sprintf("C%d", step)
			w.replace(text)
		case "undo":
			text, redo, undo, paused, detached = undo, text, "", false, false
			w.Key(ui.Cmd, ui.KeyZ)
		case "redo":
			if text != redo {
				paused, detached = false, false
			}
			text, redo = redo, ""
			w.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		case "mark":
			undo, redo, marked = "", text, true
			w.Key(ui.Cmd, ui.KeyA)
			w.Compose("pin", 3)
		case "save", "tick":
			if dirty && (op == "save" || !paused) {
				count++
				pending, paused = text, false
			}
			if op == "save" {
				w.save()
			} else {
				w.Advance(time.Second)
			}
			if pending != "" {
				w.expectWrites(t, count, rev, text)
			}
		case "empty", "ok":
			finish(op == "empty")
		case "move", "move-receipt":
			move := func() {
				w.root.Set(strconv.Itoa(step))
				moved = pending != ""
				paused = !moved && dirty
			}
			if op == "move-receipt" {
				w.ctx.Post(func() { move(); finish(false) })
			} else {
				move()
			}
		case "loading":
			loading = true
			show(&filepanel.Document{Path: path, Loading: true})
		case "ready":
			loading = false
			show(doc)
		case "park":
			parked = true
			show(&filepanel.Document{Path: "other.go"})
		case "replacement":
			text, undo, redo = "B", "", ""
			panel.draft = func() string { return "B" }
			doc = &filepanel.Document{Path: path, Content: disk, Revision: rev, Draft: new(text)}
			fallthrough
		case "return":
			parked = false
			show(doc)
		case "detach", "remount":
			w.visible.Set(false)
			marked = false
			detached = pending != ""
			paused = view && dirty && !detached
			if op == "remount" {
				w.Frame()
				w.visible.Set(true)
			}
		case "publish":
			doc = &filepanel.Document{Path: path, Content: disk, Revision: rev, Draft: new(text)}
			show(doc)
		case "mount":
			w.visible.Set(true)
		case "reset", "close":
			if view {
				w.view.Reset()
			} else {
				w.panel.Reset()
			}
			closed = op == "close"
			if closed {
				show(nil)
			}
			pending, undo, redo = "", "", ""
			moved, detached = false, false
			disk, rev = doc.Content, doc.Revision
			text = disk
			if doc.Draft != nil {
				text = *doc.Draft
			}
			paused = text != disk
			if !view {
				panel.draft = nil
				if paused {
					snapshot := text
					panel.draft = func() string { return snapshot }
				}
			}
		case "open":
			closed, paused = false, false
			text = fmt.Sprintf("new%d", step)
			doc = &filepanel.Document{Path: path, Content: disk, Revision: rev, Draft: new(text)}
			if !view {
				snapshot := text
				panel.draft = func() string { return snapshot }
			}
			show(doc)
		}
		w.Frame()
		if len(w.requests) != count {
			t.Fatalf("writes=%v, want %d", w.requests, count)
		}
		if !view && len(*events) > before+1 {
			t.Fatalf("duplicate notifications %v", (*events)[before:])
		}
		if !w.visible.Peek() || loading || closed || parked || marked {
			continue
		}
		dirty = text != disk || !moved && pending != "" && text != pending
		if view {
			if got := fileViewText(&w.view, path); got != text {
				t.Fatalf("view=%q want %q", got, text)
			}
			w.expectSaveControls(t, dirty, paused)
		} else {
			panel.expectDraft(t, path, text, dirty)
			if t.Failed() {
				return
			}
		}
	}
}
