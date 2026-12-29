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
	t.Helper()
	w := &saveWindow{visible: ui.NewSignal(true), prefs: &filepanel.Prefs{TreeClosed: true, AutoSave: true, DisablePreview: true}}
	if path == "doc.md" {
		w.panel.Markdown.SetMode(markdowneditor.ModeSource)
		w.view.Markdown.SetMode(markdowneditor.ModeSource)
	}
	disk, rev, want, base := "A", 1, "A", "1"
	drafts := map[string]func() string{}
	document := func() *filepanel.Document {
		d := &filepanel.Document{Path: path, Revision: strconv.Itoa(rev), Content: disk}
		if read := drafts[path]; read != nil {
			d.Draft = new(read())
		}
		return d
	}
	w.data = ui.NewSignal(&filepanel.Data{Document: document()})
	w.doc = ui.NewSignal(document())
	peer := func() {
		if pair {
			w.view.Reset()
			w.doc.Set(document())
		}
	}
	var pending *filepanel.SaveRequest
	var complete func(string, error)
	var manual, conflict bool
	var problem, delayed string
	var reports int
	save := func(r filepanel.SaveRequest, done func(string, error)) {
		if pending != nil || r.Path != path || r.Revision != base || r.Content != want || conflict && !manual {
			problem = fmt.Sprintf("unexpected write %+v, want %q@%s, conflict=%t explicit=%t", r, want, base, conflict, manual)
		}
		pending, complete = &r, done
	}
	w.Tester = panelTester(t, func() {
		ui.Row().Style(s.Size(s.Fill)).Children(func() {
			ui.Show(w.visible.Get, func() {
				filepanel.Panel(&w.panel, w.data, filepanel.Options{
					Width: 760, Prefs: w.prefs, OnSave: save,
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
						base = strconv.Itoa(rev)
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
	for i, op := range append(steps[:len(steps):len(steps)], "idle") {
		before, rebase := reports, false
		switch op {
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
			if pending != nil || !active || mark || !w.visible.Peek() {
				return i + 1, "sequence did not settle"
			}
		case "tick":
			w.Advance(time.Second)
			if !conflict && want != disk && pending == nil {
				return i + 1, "auto-save stalled"
			}
		case "ok", "empty", "unchanged", "fail":
			if pending == nil {
				return i + 1, "missing request"
			}
			r, reply := pending, complete
			pending = nil
			if op == "fail" || r.Revision != strconv.Itoa(rev) {
				reply("", context.Canceled)
			} else {
				rebase = want != r.Content && (disk != r.Content || op == "ok")
				disk = r.Content
				if op == "ok" {
					rev++
					base = strconv.Itoa(rev)
				}
				ack := base
				if op == "empty" {
					ack = ""
				}
				reply(ack, nil)
				if active {
					show(document(), true)
				}
				peer()
			}
		case "late":
			pending = nil
			complete(delayed, nil)
		case "external", "supersede", "discard", "match":
			if op == "supersede" {
				// Storage accepted our request before the external write.
				// The old receipt is still in transit.
				if pending == nil || pending.Revision != strconv.Itoa(rev) {
					return i + 1, "missing write before external update"
				}
				rev++
				delayed = strconv.Itoa(rev)
			}
			rev++
			disk = "R"
			if op == "match" {
				disk = want
			}
			d := document()
			if op == "discard" || d.Draft == nil {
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
		switch op {
		case "ok", "empty", "unchanged", "fail", "late":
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
		if !mark && pending == nil && conflict && (want == "A" || want == disk) {
			want, base, conflict = disk, strconv.Itoa(rev), false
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
	}
	return 0, ""
}

func draftSequences(r *rand.Rand, path string, pair bool) []string {
	pick := func(items ...string) string { return items[r.IntN(len(items))] }
	edit := pick("B", "B undo redo")
	save := pick("save", "tick")
	leave := pick("away return", "close open", "detach mount")
	confirm := pick("ok", "unchanged", "empty")
	traces := []string{
		edit + " " + save + " undo mark " + pick("", "external ") + "fail " + leave + " tick",
		edit + " " + save + " away external return undo " + pick("away", "close") + " fail open tick",
		edit + " " + save + " away supersede return undo " + pick("away", "close") + " late open tick",
		edit + " external save R mark fail cancel C tick ok",
		edit + " " + save + " undo mark fail " + pick("commit tick ok", "cancel", "cancel C tick ok"),
		edit + " " + pick("loading ", "") + save + " " + confirm + " C tick ok",
		edit + " " + pick("discard", "match") + " C tick ok",
		edit + " " + save + " " + pick("close", "away") + " " + confirm + " return",
		edit + " " + save + " undo " + confirm + " save ok",
		edit + " " + save + " C " + pick("fail", "ok") + " save ok",
	}
	if path == "doc.md" {
		traces = append(traces, edit+" save undo same "+pick("external ", "")+"fail "+pick("body", "mode"))
	}
	if path == "rich.md" {
		traces = append(traces, edit+" mode C tick ok")
	}
	if pair {
		traces = append(traces, "peer B "+save+" "+confirm)
	}
	// Walk through several saved versions without recreating the editor.
	for range 2 {
		var commands []string
		for _, text := range []string{"B", "C", "B", "C"} {
			commands = append(commands, text, pick("", "mark commit", "mark cancel", "loading"))
			switch r.IntN(4) {
			case 0:
				commands = append(commands, pick("discard", "match"))
			case 1:
				commands = append(commands, "save", pick("close", "away"), "ok", "return")
			default:
				commands = append(commands, pick("tick", "save"), pick("empty", "ok", "unchanged"), pick("", "detach mount", "away return"))
			}
		}
		traces = append(traces, strings.Join(commands, " "))
	}
	return traces
}

// Replay shorter prefixes without optional round trips. Keep the same
// failure so a different missing precondition cannot mask the original.
func shortDraftFailure(t *testing.T, path string, pair bool, steps []string, why string) string {
	short := strings.Join(steps, " ")
	for _, optional := range []string{"undo redo ", "away return ", "close open ", "detach mount ", "mark cancel ", "loading ", "external "} {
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
		for _, pair := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/pair=%t", path, pair), func(t *testing.T) {
				for _, seq := range draftSequences(r, path, pair) {
					steps := strings.Fields(seq)
					if n, why := runDraftSequence(t, path, pair, steps); n != 0 {
						t.Errorf("seed %d: %s: %s", seed, shortDraftFailure(t, path, pair, steps[:min(n, len(steps))], why), why)
					}
				}
			})
		}
	}
}

func TestDraftSettlement(t *testing.T) {
	for _, tc := range []struct{ name, path, sequence string }{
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
