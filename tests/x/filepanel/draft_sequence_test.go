package filepanel_test

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

// The storage model owns the disk version and the expected committed bytes.
// Reopening a file uses only readers actually delivered by the panel.
func runDraftSequence(t *testing.T, path string, pair bool, steps []string) (int, string) {
	return walkDraft(t, path, pair, &steps, nil)
}

func walkDraft(t *testing.T, path string, pair bool, trace *[]string, r *rand.Rand) (int, string) {
	view := len(*trace) > 0 && (*trace)[0] == "view"
	ro := ui.NewSignal(false)
	t.Helper()
	w := &saveWindow{visible: ui.NewSignal(true), prefs: &filepanel.Prefs{TreeClosed: true, AutoSave: true, DisablePreview: true}}
	if path == "doc.md" {
		w.panel.Markdown.SetMode(markdowneditor.ModeSource)
		w.view.Markdown.SetMode(markdowneditor.ModeSource)
	}
	versionless := len(*trace) > 0 && (*trace)[0] == "versionless"
	rev := 1
	version := func() string {
		if versionless && rev == 1 {
			return ""
		}
		return strconv.Itoa(rev)
	}
	disk, want, base := "A", "A", version()
	drafts := map[string]func() string{}
	document := func() *filepanel.Document {
		d := &filepanel.Document{Path: path, Revision: version(), Content: disk}
		if read := drafts[path]; read != nil {
			d.Draft = new(read())
		}
		return d
	}
	w.data = ui.NewSignal(&filepanel.Data{Document: document()})
	w.doc = ui.NewSignal(document())
	root := ui.NewSignal("first")
	peer := func() {
		if pair {
			w.view.Reset()
			w.doc.Set(document())
		}
	}
	var pending *filepanel.SaveRequest
	var complete func(string, error)
	var manual, conflict, failed, moved, undoable bool
	var inline string
	var problem, delayed, prior string
	var reports int
	save := func(r filepanel.SaveRequest, done func(string, error)) {
		if pending != nil || r.Path != path || r.Revision != base || r.Content != want || conflict && !manual {
			problem = fmt.Sprintf("unexpected write %+v, want %q@%s, conflict=%t explicit=%t", r, want, base, conflict, manual)
		}
		if inline != "" {
			if inline == "reject" {
				done("", context.Canceled)
				failed = true
			} else {
				disk = r.Content
				done("", nil)
			}
			inline = ""
			return
		}
		pending, complete = &r, done
	}
	w.Tester = panelTester(t, func() {
		if view {
			filepanel.View(&w.view, w.doc, filepanel.ViewOptions{ScopeKey: "workspace", RootPath: root.Get, ReadOnly: ro.Get, Prefs: w.prefs, OnSave: save})
			return
		}
		ui.Row().Style(s.Size(s.Fill)).Children(func() {
			ui.Show(w.visible.Get, func() {
				filepanel.Panel(&w.panel, w.data, filepanel.Options{
					Width: 760, Prefs: w.prefs, OnSave: save, ReadOnly: ro.Get,
					OnDraftChange: func(p string, read func() string) {
						if read != nil {
							reports++
						} else if drafts[p] == nil {
							problem = "duplicate release"
						}
						drafts[p] = read
						peer()
					},
				})
			})
			if pair {
				ui.Column().Style(s.Width(s.Px(760)), s.Height(s.Fill)).Children(func() {
					filepanel.View(&w.view, w.doc, filepanel.ViewOptions{OnSave: save, OnChange: func(p, text string) {
						drafts[p] = func() string { return text }
						rev++
						base = version()
						w.data.Set(&filepanel.Data{Document: document()})
					}})
				})
			}
		})
	}, 1520, 560)
	w.SetLocale("en")
	w.Frame()
	active, mark := true, false
	show := func(d *filepanel.Document, keep bool) {
		if view {
			w.doc.Set(d)
			w.Frame()
			return
		}
		data := &filepanel.Data{Document: d}
		if keep {
			data.OpenFiles = []string{path, "other.go"}
		}
		w.data.Set(data)
		w.Frame()
	}
	focus := func() {
		if w.TextInputState().Client == nil {
			clickEditorBody(t, w.Tester, path)
		}
	}
	for i := 0; ; i++ {
		op := "idle"
		if i < len(*trace) {
			op = (*trace)[i]
		} else if r != nil {
			pick := func(ops ...string) string { return ops[r.IntN(len(ops))] }
			switch {
			case !w.visible.Peek():
				op = "mount"
			case !active:
				if pending != nil && r.IntN(2) == 0 {
					if delayed != "" {
						op = "late"
					} else {
						op = pick("ok", "fail")
					}
				} else if pending == nil && want == disk && !pair && !conflict && disk != "P" {
					op = pick("return", "replacement")
				} else {
					op = "return"
				}
			case ro.Peek():
				op = "rw"
			case delayed != "":
				op = "late"
			case mark && pending != nil:
				op = "fail"
			case mark && i > 0 && (*trace)[i-1] == "same":
				op = pick("body", "mode")
			case mark && want == "A" && !view:
				op = pick("ro", "cancel", "commit", "away", "close", "detach")
				if op == "away" && want == disk {
					*trace = append(*trace, "away", "return", "try-redo")
				}
			case mark:
				op = pick("ro", "cancel", "commit")
			case pending != nil && pending.Content != want:
				if conflict {
					op = "fail"
				} else if view {
					op = pick("fail", "ok", "unchanged", "supersede")
				} else {
					op = pick("empty", "unchanged", "reject", "accept", "supersede", "supersede", "fail")
					if want == "A" {
						op = pick(op, "mark", "mark")
						if i < 7 && (*trace)[i-1] == "undo" && r.IntN(5) == 0 {
							op = "redo"
						}
					}
				}
			case pending != nil:
				op = pick("fail", "ok", "empty", "unchanged")
				if !conflict && !pair && want != disk && i < 8 && r.IntN(6) == 0 {
					op = "reset"
					if view && root.Peek() == "first" && want != "C" && disk != "R" && r.IntN(2) == 0 {
						*trace = append(*trace, "move", "external", "C", "save", "drain-old")
						op = "move"
					}
					break
				}
				if i < 9 && !conflict {
					if undoable {
						op = pick(op, "undo", "C", "fail", "undo", "C")
					} else if !view && r.IntN(5) == 0 {
						op = pick("close", "away")
					}
				}
			case i >= 10 && (want == disk || conflict || failed):
				op = "idle"
			case i >= 10:
				op = "tick"
			case conflict:
				op = pick("tick", "tick", "save", "R", "R", "C")
				if !view && r.IntN(4) == 0 {
					op = "remount"
				}
			case failed:
				op = pick("C", "B", "save", "external")
				if op == want || op == disk {
					op = "mark"
				}
			case want == disk:
				op = pick("B", "C", "ro", "mark")
				if i < 2 {
					op = "B"
					if pair && r.IntN(5) == 0 {
						op = "peer"
					}
				}
				if op == disk {
					op = "mark"
				}
			default:
				op = pick("tick", "tick", "save", "external", "external", "mark")
				if !view && r.IntN(6) == 0 {
					op = pick("discard", "match", "loading")
				}
				if !view && path == "doc.md" && op == "mark" && i < 5 && w.panel.Markdown.Mode() == markdowneditor.ModeSource {
					op = "same"
				}
				if i >= 2 && (*trace)[i-2] == "fail" {
					op = "tick"
				}
			}
			if op != "idle" && i == len(*trace) {
				*trace = append(*trace, op)
			}
		}
		// Only an uninterrupted first replacement has a known undo target.
		if op != "tick" && op != "save" && op != "fail" {
			undoable = op == "B" && want == "A" && disk == "A" && pending == nil
		}
		before, rebase := reports, false
		switch op {
		case "view", "versionless":
		case "ro", "rw":
			mark = false
			ro.Set(op == "ro")
		case "remount":
			// Leave the published snapshot untouched, even if the host reader changed.
			w.visible.Set(false)
			w.Frame()
			w.visible.Set(true)
		case "replacement":
			want = "P"
			drafts[path] = func() string { return "P" }
			peer()
			active = true
			show(document(), true)
		case "try-redo":
			focus()
			w.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		case "move":
			root.Set("second")
		case "drain-old":
			pending = nil
			manual = true
			complete("old", nil)
			manual = false
			if pending == nil {
				return i + 1, "lost manual save after move"
			}
		case "reset":
			d := document()
			d.Draft = new(want)
			show(d, true)
			if view {
				w.view.Reset()
			} else {
				w.panel.Reset()
			}
			w.Frame()
			w.Advance(time.Second)
			if problem != "" {
				return i + 1, problem
			}
			pending = nil
			complete("", context.Canceled)
			failed = true
		case "peer":
			for _, field := range w.AccessAll() {
				if field.Name == path && field.Bounds.H > 40 && field.Bounds.X >= 760 {
					w.ClickAt(field.Bounds.Center())
					break
				}
			}
			want = "P"
			w.replace(want)
			clickEditorBody(t, w.Tester, path)
		case "B", "C", "R":
			focus()
			failed = false
			want = op
			w.replace(want)
		case "undo":
			focus()
			want = "A"
			w.Key(ui.Cmd, ui.KeyZ)
		case "redo":
			want = "B"
			w.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		case "mark", "same":
			focus()
			w.Key(0, ui.KeyEnd)
			if op == "same" {
				w.Key(ui.Cmd, ui.KeyA)
				w.Compose(want, len(want))
			} else {
				w.Compose("wen", 3)
			}
			mark = true
		case "commit":
			failed = false
			want += "文"
			mark = false
			w.Type("文")
		case "cancel":
			mark = false
			w.Compose("", 0)
		case "body":
			mark = false
			clickEditorBody(t, w.Tester, path)
		case "mode":
			mark = false
			label := "Rich"
			if w.panel.Markdown.Mode() == markdowneditor.ModeRich {
				label = "Source"
			}
			clickNamed(t, w.Tester, label)
		case "save":
			focus()
			manual = true
			w.save()
			manual = false
			if pending == nil {
				return i + 1, "explicit save did not reach host"
			}
		case "idle":
			w.Advance(time.Second)
		case "tick":
			w.Advance(time.Second)
			if !failed && !conflict && want != disk && pending == nil {
				return i + 1, "auto-save stalled"
			}
		case "ok", "empty", "unchanged", "fail", "reject", "accept":
			if pending == nil {
				return i + 1, "missing request"
			}
			if op == "reject" || op == "accept" {
				if want == disk {
					active = false
					show(&filepanel.Document{Path: "other.go", Content: "other", Revision: "1"}, true)
				} else {
					focus()
					w.save()
				}
				inline = op
			}
			r, reply := pending, complete
			pending = nil
			if op == "fail" || r.Revision != version() {
				failed = r.Content == want
				reply("", context.Canceled)
			} else {
				failed = false
				rebase = op != "accept" && want != r.Content && (disk != r.Content || op == "ok")
				disk = r.Content
				if op == "ok" {
					rev++
					base = version()
				}
				ack := base
				if op == "empty" {
					ack = ""
				}
				reply(ack, nil)
				if inline != "" {
					return i + 1, "missing synchronous follow-up"
				}
				if active {
					show(document(), true)
				}
				peer()
			}
		case "late":
			if !moved {
				base = delayed
				prior = pending.Content
				rebase = pending.Content != want
			}
			pending = nil
			complete(delayed, nil)
			delayed = ""
		case "external", "supersede", "discard", "match":
			if op == "supersede" {
				moved = !active
				// Storage accepted our request before the external write.
				// The old receipt is still in transit.
				if pending == nil || pending.Revision != version() {
					return i + 1, "missing write before external update"
				}
				rev++
				delayed = version()
			}
			prior = disk
			dirtyBefore := want != disk || pending != nil
			rev++
			disk = "R"
			if op == "match" {
				disk = want
			}
			d := document()
			if op == "discard" || !dirtyBefore && d.Draft == nil {
				d.Draft = nil
				want = disk
			}
			conflict = want != disk
			if !conflict {
				base = d.Revision
			}
			if active {
				show(d, true)
			}
			peer()
		case "loading":
			d := document()
			d.Loading = true
			show(d, true)
			show(document(), true)
		case "away", "close":
			active, mark = false, false
			show(&filepanel.Document{Path: "other.go", Content: "other", Revision: "1"}, op == "away")
		case "return", "open":
			active = true
			show(document(), true)
		case "detach":
			mark = false
			w.visible.Set(false)
		case "mount":
			w.data.Set(&filepanel.Data{Document: document()})
			w.visible.Set(true)
		default:
			panic(op)
		}
		w.Frame()
		if problem != "" {
			return i + 1, problem
		}
		if op == "idle" && (pending != nil || !active || mark || !w.visible.Peek()) {
			return i + 1, "sequence did not settle"
		}
		switch op {
		case "ok", "empty", "unchanged", "fail", "late", "reject", "accept":
			if view {
				break
			}
			if rebase && reports-before != 1 || !rebase && reports != before {
				return i + 1, fmt.Sprintf("receipt reported %d drafts, changed baseline under draft=%t", reports-before, rebase)
			}
		default:
			if reports-before > 1 {
				return i + 1, "duplicate draft"
			}
		}
		if !w.visible.Peek() {
			if want != disk && (drafts[path] == nil || drafts[path]() != want) {
				return i + 1, "lost detached draft"
			}
			continue
		}
		if !mark && pending == nil && conflict && (want == prior || want == disk) {
			want, base, conflict = disk, version(), false
		}
		if view {
			if !mark {
				dirty := want != disk || pending != nil && pending.Content != want
				if got := fileViewText(&w.view, path); got != want || w.view.HasUnsavedChanges() != dirty {
					return i + 1, fmt.Sprintf("view %q dirty=%t, want %q dirty=%t", got, w.view.HasUnsavedChanges(), want, dirty)
				}
			}
			if op == "idle" {
				break
			}
			continue
		}
		read := drafts[path]
		if !mark && active && w.panelText(path) != want {
			return i + 1, fmt.Sprintf("editor %q, want %q", w.panelText(path), want)
		}
		if read != nil && read() != want {
			return i + 1, fmt.Sprintf("host %q, want %q", read(), want)
		}
		if mark {
			if read == nil && (want != disk || pending != nil && pending.Content != want) {
				return i + 1, "released during preedit"
			}
			continue
		}
		if pair && pending == nil {
			if got := fileViewText(&w.view, path); got != want || w.view.HasUnsavedChanges() != (want != disk) {
				return i + 1, fmt.Sprintf("peer %q dirty=%t, want %q against %q", got, w.view.HasUnsavedChanges(), want, disk)
			}
		}
		dirty := want != disk || pending != nil && pending.Content != want
		if dirty != (read != nil) || w.panel.HasUnsavedChanges(path) != dirty {
			return i + 1, fmt.Sprintf("text %q disk %q host=%t dirty=%t want dirty=%t", want, disk, read != nil, w.panel.HasUnsavedChanges(path), dirty)
		}
		if op == "idle" {
			break
		}
	}
	return 0, ""
}

// Replay shorter prefixes without optional round trips. Keep the same
// failure so a different missing precondition cannot mask the original.
func shortDraftFailure(t *testing.T, path string, pair bool, steps []string, why string) string {
	short := strings.Join(steps, " ")
	for _, optional := range []string{"undo redo ", "away return ", "close open ", "detach mount ", "mark cancel ", "loading "} {
		for strings.Contains(short, optional) {
			trial := strings.Fields(strings.Replace(short, optional, "", 1))
			n, problem := runDraftSequence(t, path, pair, trial)
			if problem != why {
				break
			}
			short = strings.Join(trial[:min(n, len(trial))], " ")
		}
	}
	return short
}

func TestDraftSequences(t *testing.T) {
	const seed = 7357
	r := rand.New(rand.NewPCG(seed, 1))
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, surface := range []string{"panel", "pair", "view"} {
			t.Run(path+"/"+surface, func(t *testing.T) {
				pair := surface == "pair"
				for n := range 18 {
					var steps []string
					if surface == "view" {
						steps = append(steps, "view")
					} else if !pair && n%3 == 0 {
						steps = append(steps, "versionless")
					}
					if n, why := walkDraft(t, path, pair, &steps, r); n != 0 {
						if n > len(steps) {
							steps = append(steps, "idle")
						}
						t.Fatalf("seed %d: %s: %s", seed, shortDraftFailure(t, path, pair, steps[:n], why), why)
					}
				}
			})
		}
	}
}

// Start random walks at ownership transitions that require several
// consecutive actions. Each prefix is replayable by the same model.
func TestDraftTransitionSequences(t *testing.T) {
	const seed = 4481
	r := rand.New(rand.NewPCG(seed, 1))
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		for _, prefix := range []string{
			"B external C remount", "B save ok away replacement",
			"B save ok close replacement", "mark away return try-redo",
			"view B save move external C save drain-old", "B save reset", "view B save reset",
		} {
			t.Run(path+"/"+prefix, func(t *testing.T) {
				steps := strings.Fields(prefix)
				if n, why := walkDraft(t, path, false, &steps, r); n != 0 {
					t.Fatalf("seed %d: %s: %s", seed, strings.Join(steps[:min(n, len(steps))], " "), why)
				}
			})
		}
	}
}

func TestDraftSettlement(t *testing.T) {
	for _, tc := range []struct{ name, path, sequence string }{
		{"rejected", "doc.go", "B save C reject B"},
		{"no-revision", "doc.go", "versionless B save C reject B"},
		{"parked", "doc.go", "versionless B save undo reject return"},
		{"retry", "doc.go", "B tick fail C tick ok"},
		{"conflict", "doc.md", "B external C tick R C tick ok"},
		{"inline", "doc.go", "B save C accept"},
		{"unversioned", "doc.go", "B tick undo unchanged save ok"},
		{"depart", "doc.go", "B save undo mark fail close external open tick"},
		{"unmount", "rich.md", "B save undo mark fail detach mount external tick"},
		{"interrupted", "doc.md", "B save away external return undo close fail open tick"},
		{"late", "doc.go", "B save away supersede return undo close late open tick"},
		{"click", "doc.md", "B save undo same external fail body"},
		{"mode", "doc.md", "B save undo same fail mode"},
		{"match", "rich.md", "B external save R mark fail cancel C tick ok"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			steps := strings.Fields(tc.sequence)
			if n, why := runDraftSequence(t, tc.path, false, steps); n != 0 {
				t.Fatalf("%s: %s", strings.Join(steps[:min(n, len(steps))], " "), why)
			}
		})
	}
}

func TestConflictQueuedSaveDuringLoading(t *testing.T) {
	for _, path := range []string{"doc.go", "doc.md", "rich.md"} {
		t.Run(path, func(t *testing.T) {
			w := openSession(t, path, true)
			w.leaveDocument()
			doc := &filepanel.Document{Path: path, Revision: "3", Content: "R", Draft: new(w.draft())}
			w.selectDocument(doc)
			clickEditorBody(t, w.Tester, path)
			w.replace("D")
			w.save()
			load := *doc
			load.Loading = true
			load.Draft = new(w.draft())
			w.selectDocument(&load)
			w.replies[0]("2", nil)
			w.Frame()
			w.expectWrites(t, 1, "1", "B")
			w.selectDocument(&filepanel.Document{Path: path, Revision: "3", Content: "R", Draft: new(w.draft())})
			w.expectDraft(t, path, "D", true)
			w.expectWrites(t, 2, "1", "D")
		})
	}
}

func TestMatchingDraftWithoutCallbacks(t *testing.T) {
	for _, path := range []string{"doc.md", "rich.md", "doc.go"} {
		t.Run(path, func(t *testing.T) {
			var state filepanel.State
			if path == "doc.md" {
				state.Markdown.SetMode(markdowneditor.ModeSource)
			}
			doc := func(rev, text string) *filepanel.Data {
				return &filepanel.Data{Document: &filepanel.Document{Path: path, Revision: rev, Content: text, Draft: new("B")}}
			}
			data := ui.NewSignal(doc("1", "A"))
			w := &saveWindow{}
			prefs := &filepanel.Prefs{TreeClosed: true, AutoSave: true}
			w.Tester = panelTester(t, func() {
				filepanel.Panel(&state, data, filepanel.Options{Prefs: prefs, Width: 760, OnSave: func(req filepanel.SaveRequest, _ func(string, error)) { w.requests = append(w.requests, req) }})
			}, 760, 560)
			w.SetLocale("en")
			w.Frame()
			clickEditorBody(t, w.Tester, path)
			w.replace("R")
			if path != "doc.go" && state.Markdown.Markdown() != "R" {
				t.Fatalf("first edit = %q", state.Markdown.Markdown())
			}
			w.Key(0, ui.KeyHome)
			w.Type("C")
			w.Frame()
			if path != "doc.go" && state.Markdown.Markdown() != "CR" {
				t.Fatalf("second edit = %q", state.Markdown.Markdown())
			}
			data.Set(doc("2", "R"))
			w.Frame()
			if path == "doc.go" {
				w.replace("R")
			} else {
				clickNamed(t, w.Tester, "Undo")
			}
			if state.HasUnsavedChanges(path) {
				t.Errorf("matching edit remained dirty at %q", state.Markdown.Markdown())
			}
			clickEditorBody(t, w.Tester, path)
			w.replace("D")
			if path == "doc.go" {
				data.Set(doc("3", "S"))
				w.Frame()
				if got := state.Code.Buffer.String(); got != "B" {
					t.Errorf("replacement draft %q", got)
				}
				w.Advance(time.Second)
				w.expectWrites(t, 1, "3", "B")
			} else {
				w.Advance(time.Second)
				w.expectWrites(t, 1, "2", "D")
			}
		})
	}
}
