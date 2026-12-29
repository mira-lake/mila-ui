package filepanel_test

import (
	"errors"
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
		seed := uint64(4700 + i)
		t.Run(strconv.Itoa(int(seed)), func(t *testing.T) { walkTransitions(t, rand.New(rand.NewPCG(seed, 1))) })
	}
}

// Keep storage and the last published snapshot independent. In particular,
// a successful write does not imply that a watcher has published it yet.
func walkTransitions(t *testing.T, r *rand.Rand) {
	view := r.IntN(2) == 0
	path := []string{"doc.go", "doc.md", "rich.md"}[r.IntN(3)]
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
		if path == "rich.md" && r.IntN(2) == 0 {
			doc.Reveal = &filepanel.Location{Line: 1}
		}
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
	var paused, detached, moved, loading, closed, parked, marked, failed bool
	var replacement *filepanel.Document
	var disabled, conflict, reopened, selection bool
	var count int
	show := func(d *filepanel.Document) {
		if view {
			w.doc.Set(d)
		} else {
			w.data.Set(&filepanel.Data{Document: d, OpenFiles: []string{path, "other.go"}})
		}
	}
	finish := func(empty, fail bool) {
		// A write detached by unmount cannot restart its old timer.
		// A panel remounted with a dirty buffer arms its own timer.
		newTimer := !view && (!w.visible.Peek() || text != disk)
		if !moved && !fail {
			disk = pending
			if !empty {
				rev = strconv.Itoa(count + 1)
			}
		}
		failed = !moved && fail && text == pending
		paused = failed || detached && !newTimer && text != disk
		pending, detached, moved = "", false, false
		ack := rev
		if empty {
			ack = ""
		}
		var err error
		if fail {
			ack, err = "", errors.New("write canceled")
		}
		w.replies[count-1](ack, err)
	}
	for step := range 12 {
		visible := w.visible.Peek()
		dirty := text != disk
		var choices []string
		add := func(ops ...string) { choices = append(choices, ops...) }
		if pending != "" && replacement == nil {
			add("ok", "empty", "empty", "fail")
			if !view && pending == text && !marked && !loading {
				add("external")
			}
		}
		switch {
		case replacement != nil:
			switch {
			case visible && !parked:
				add("park")
			case pending != "":
				add("ok")
			case parked:
				add("return")
			default:
				add("mount")
			}
		case disabled:
			add("enable")
			if !conflict {
				add("conflict", "conflict")
			}
		case conflict:
			add("save")
		case closed:
			add("open")
		case parked:
			add("return")
			if !dirty && disk != "B" {
				add("replacement", "replacement")
			}
		case !visible:
			add("mount", "mount")
			if !view && pending == "" && dirty {
				add("publish")
			}
		case marked:
			add("detach", "remount", "reset", "loading")
			// Native cancellation of a replacement can commit a selection deletion.
			if !selection {
				add("cancel", "cancel")
			}
		case loading:
			add("ready")
		default:
			add("edit", "edit", "mark", "detach", "remount", "reset", "close")
			if pending == "" {
				add("tick")
				if dirty {
					add("save", "save", "restore")
					if view && !paused {
						add("disable")
					}
					if !view && paused {
						add("park", "loading")
					}
				} else if !view {
					add("park", "away")
					if reopened && path != "doc.go" && disk != doc.Content {
						add("peer", "peer")
					}
				}
			}
			if undo != "" {
				add("undo")
			}
			if redo != "" {
				add("redo", "redo")
			}
		}
		if view && visible && !closed && !disabled && !conflict {
			if marked && doc.Reveal != nil {
				add("missing", "missing")
			}
			add("move")
			if pending != "" {
				add("move-receipt", "move-cancel")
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
		case "edit", "restore", "save", "mark", "undo", "redo":
			clickEditorBody(t, w.Tester, path)
		}
		switch op {
		case "edit", "restore":
			undo, redo, paused, detached = text, "", false, false
			text = fmt.Sprintf("C%d", step)
			if op == "restore" {
				text = disk
			}
			failed = false
			w.replace(text)
		case "undo":
			text, redo, undo, paused, detached = undo, text, "", false, false
			failed = false
			w.Key(ui.Cmd, ui.KeyZ)
		case "redo":
			if text != redo {
				failed = false
				paused, detached = false, false
			}
			text, redo = redo, ""
			w.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		case "mark":
			// A virtual rich mark at the caret preserves a real redo entry.
			if path != "rich.md" || doc.Reveal != nil || redo == "" {
				redo = text
			}
			undo, marked = "", true
			selection = path != "rich.md" && r.IntN(2) == 0
			if selection {
				w.Key(ui.Cmd, ui.KeyA)
			} else {
				w.Key(ui.Cmd, ui.KeyEnd)
			}
			w.Compose("pin", 3)
		case "cancel":
			marked = false
			w.Compose("", 0)
		case "save", "tick":
			if dirty && (op == "save" || !paused) {
				count++
				failed = false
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
		case "empty", "ok", "fail":
			finish(op == "empty", op == "fail")
		case "move", "move-receipt", "move-cancel":
			move := func() {
				w.root.Set(strconv.Itoa(step))
				moved = pending != ""
				paused = !moved && dirty
			}
			if op != "move" {
				w.ctx.Post(func() { move(); finish(false, op == "move-cancel") })
			} else {
				move()
			}
		case "external":
			replacement = &filepanel.Document{Path: path, Revision: "remote" + strconv.Itoa(step), Content: "remote", Draft: new("NEW" + strconv.Itoa(step))}
			panel.draft = func() string { return "NEW" + strconv.Itoa(step) }
			show(replacement)
		case "disable":
			disabled = true
			w.disabled.Set(true)
		case "conflict":
			conflict, paused = true, true
			show(&filepanel.Document{Path: path, Revision: "remote", Content: "remote"})
		case "enable":
			disabled = false
			w.disabled.Set(false)
		case "peer":
			disk = "PEER"
			w.panel.Markdown.MarkSavedAs(disk)
		case "missing":
			loading, marked = true, false
			show(nil)
		case "loading":
			loading, marked = true, false
			show(&filepanel.Document{Path: path, Loading: true})
		case "ready":
			loading = false
			show(doc)
		case "away":
			reopened = true
			parked = true
			undo, redo = "", ""
			panel.leaveDocument()
		case "park":
			parked = true
			show(&filepanel.Document{Path: "other.go"})
		case "replacement":
			text, undo, redo = "B", "", ""
			panel.draft = func() string { return "B" }
			doc = &filepanel.Document{Path: path, Content: disk, Revision: rev, Draft: new(text)}
			fallthrough
		case "return", "mount":
			if replacement != nil {
				doc, replacement = replacement, nil
				text, disk, rev = *doc.Draft, doc.Content, doc.Revision
				undo, redo = "", ""
				paused, failed = false, false
			}
			if parked {
				parked = false
				show(doc)
			} else {
				w.visible.Set(true)
			}
		case "detach", "remount":
			w.visible.Set(false)
			marked = false
			detached = pending != ""
			paused = failed || view && dirty && !detached
			if op == "remount" {
				w.Frame()
				w.visible.Set(true)
			}
		case "publish":
			doc = &filepanel.Document{Path: path, Content: disk, Revision: rev, Draft: new(text)}
			show(doc)
		case "reset", "close":
			marked, failed, reopened = false, false, false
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
		if conflict && op == "save" {
			return
		}
		if disabled || !w.visible.Peek() || loading || closed || parked || marked {
			continue
		}
		dirty = text != disk || !moved && pending != "" && text != pending
		if view {
			if got := fileViewText(&w.view, path); got != text {
				t.Fatalf("view=%q want %q", got, text)
			}
			w.expectSaveControls(t, dirty, paused)
		} else {
			if replacement != nil {
				if got := w.panelText(path); got != text {
					t.Fatalf("pending editor=%q want %q", got, text)
				}
			} else {
				panel.expectDraft(t, path, text, dirty)
			}
			panel.expectPanelControls(t, path, paused && dirty && pending == "")
			if t.Failed() {
				return
			}
		}
	}
}
