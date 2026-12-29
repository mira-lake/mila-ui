package composer_test

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func openDraftTrigger(t *testing.T, f *completionInputTest, text string) {
	t.Helper()
	f.remount()
	click(t, f.Harness, "Message composer")
	f.Type(text)
	f.Frame()
}

func TestCompletionSessionPending(t *testing.T) {
	f := newCompletionInputTest(t)
	f.items = nil
	loading := ui.NewSignal(false)
	f.opts.SubmitShortcut = composer.SubmitEnter
	f.opts.Completion.Loading = loading.Get
	f.opts.Completion.OnMentionQuery = func(_ string, active bool) { loading.Set(active) }
	var sent []string
	f.onSubmit = func(e composer.SubmitEvent) { sent = append(sent, e.Text) }
	openDraftTrigger(t, f, "@ma")
	enter := func() { f.Key(0, ui.KeyEnter) }
	f.batch(func() { f.Type("in") }, enter)
	if len(sent) != 0 || f.state.Text != "@main" {
		t.Fatalf("sent %q, draft %q", sent, f.state.Text)
	}
	f.batch(func() { f.Type(" ") }, enter)
	if len(sent) != 1 {
		t.Fatalf("submission after leaving trigger: %q", sent)
	}
}

func TestCompletionSessionReadOnly(t *testing.T) {
	for _, mode := range []string{"enter", "pointer", "command"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			ro := ui.NewSignal(false)
			f.opts.ReadOnly = ro.Get
			f.items[0].ExecuteOnSelect = mode == "command"
			f.opts.Completion.OnCommand = func(composer.CompletionItem, string) { t.Error("command executed") }
			f.onSelect = func(composer.Reference) { t.Error("selected while read-only") }
			openDraftTrigger(t, f, "@")
			accept := func() { f.Key(0, ui.KeyEnter) }
			if mode == "pointer" {
				node, ok := f.AccessNamed("alpha.go")
				if !ok {
					t.Fatal("missing row")
				}
				p := ui.Point{X: node.Bounds.X + 8, Y: node.Bounds.Y + 8}
				f.Press(p, 0)
				accept = func() { f.Release(p) }
			}
			f.batch(func() { ro.Set(true) }, accept)
			if f.state.Text != "@" {
				t.Fatalf("read-only draft %q", f.state.Text)
			}
		})
	}
}

func TestCompletionSessionCategory(t *testing.T) {
	for _, mode := range []string{"static", "query", "removed", "batch", "twice"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.items[0].Category = "folder"
			f.items[1].Category = "file"
			if mode == "query" || mode == "static" {
				f.items = append(f.items, composer.CompletionItem{ID: "third", Label: "third", Category: " Folder "})
			}
			if mode == "query" {
				f.query = func(composer.TriggerKind, string) []composer.CompletionItem { return f.items }
			}
			openDraftTrigger(t, f, "@")
			cycle := func() { f.Key(ui.Ctrl, ui.KeyTab) }
			if mode == "batch" || mode == "twice" {
				// Start on folder and switch to file or All before the next frame.
				cycle()
				var id string
				f.onSelect = func(r composer.Reference) { id = r.ID }
				enter := func() { f.Key(0, ui.KeyEnter) }
				if mode == "batch" {
					f.batch(cycle, enter)
					if id != "second" {
						t.Fatalf("selected %q", id)
					}
				} else {
					f.batch(cycle, cycle)
					if _, ok := f.AccessNamed("alpha.go"); !ok {
						t.Fatal("All did not return")
					}
				}
				return
			}
			cycle()
			if mode == "removed" {
				f.items = f.items[1:]
				f.publish()
				f.Frame()
				if _, ok := f.AccessNamed("beta.go"); !ok {
					t.Fatal("orphaned filter")
				}
			} else if _, ok := f.AccessNamed("third"); !ok {
				t.Fatal("filtered out matching category")
			}
		})
	}
}

func TestCompletionSessionAnonymous(t *testing.T) {
	f := newCompletionInputTest(t)
	label := "First"
	f.query = func(composer.TriggerKind, string) []composer.CompletionItem {
		return []composer.CompletionItem{{Label: label, Variants: []string{"base", "pro"}}}
	}
	var got []string
	f.onSelect = func(r composer.Reference) { got = append(got, r.Variant) }
	openDraftTrigger(t, f, "#")
	f.Key(0, ui.KeyTab)
	f.Key(0, ui.KeyEnter)
	for _, label = range []string{"Second", "First"} {
		f.Type("#")
		f.Key(0, ui.KeyEnter)
	}
	if strings.Join(got, ",") != "pro,base,pro" {
		t.Fatalf("variants %v", got)
	}
}

func sessionRows(n int) []composer.CompletionItem {
	rows := make([]composer.CompletionItem, n)
	for i := range rows {
		label := fmt.Sprintf("item%03d", i)
		rows[i] = composer.CompletionItem{ID: label, Label: label}
	}
	return rows
}

func TestCompletionSessionViewport(t *testing.T) {
	for _, mode := range []string{"reorder", "variant", "resize", "maximum"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			rows := sessionRows(240)
			f.query = func(composer.TriggerKind, string) []composer.CompletionItem { return rows }
			if mode == "variant" {
				rows[1].Variants = []string{"base"}
			}
			if mode == "maximum" {
				f.opts.Completion.MaxVisible = math.MaxInt
			}
			openDraftTrigger(t, f, "#")
			f.Key(0, ui.KeyDown)
			switch mode {
			case "reorder":
				rows[1], rows[239] = rows[239], rows[1]
				f.publish()
			case "resize":
				f.Resize(860, 740)
			case "variant":
				if _, ok := f.AccessNamed("item200"); ok {
					t.Error("mounted offscreen row")
				}
			}
			f.Frame()
			f.Frame()
			p, ok := f.AccessNamed("Completion suggestions")
			a, found := f.AccessNamed("item001")
			if !ok || !found || !a.Selected || a.Bounds.Y < p.Bounds.Y || a.Bounds.Y+a.Bounds.H > p.Bounds.Y+p.Bounds.H+1 || p.Bounds.Y < 0 {
				t.Fatalf("popup %+v, selected %+v", p.Bounds, a.Bounds)
			}
			f.Key(0, ui.KeyEnter)
			if refs := f.state.References(); len(refs) != 1 || refs[0].ID != "item001" {
				t.Fatalf("accepted %q", f.state.Text)
			}
		})
	}
}

func TestCompletionSessionRefresh(t *testing.T) {
	f := newCompletionInputTest(t)
	rows := sessionRows(2)
	idx := ui.NewSignal(0)
	calls := 0
	f.query = func(composer.TriggerKind, string) []composer.CompletionItem { calls++; return rows[idx.Get():] }
	openDraftTrigger(t, f, "#")
	before := calls
	f.Key(0, ui.KeyDown)
	if calls != before {
		t.Errorf("navigation queried provider %d times", calls-before)
	}
	idx.Set(1)
	f.Frame()
	f.Frame()
	if _, ok := f.AccessNamed("item000"); ok {
		t.Error("provider signal ignored")
	}
	f.state.Close()
	f.Frame()
	f.Frame()
	if _, ok := f.AccessNamed("Completion suggestions"); ok {
		t.Error("popup survived Close")
	}
}

func TestCompletionSessionCache(t *testing.T) {
	f := newCompletionInputTest(t)
	rows, metadata := staticCatalogWithMetadata()
	f.items = rows
	openDraftTrigger(t, f, "#")
	f.Key(0, ui.KeyEscape)
	rows[0].Meta = nil
	f.items = sessionRows(1)
	f.publish()
	f.Frame()
	runtime.GC()
	if metadata.Value() != nil {
		t.Error("closed catalog retained metadata")
	}
	runtime.KeepAlive(f)
}

func TestClosedComposerReleasesReplacedCatalog(t *testing.T) {
	for _, source := range []string{"items", "query"} {
		t.Run(source, func(t *testing.T) {
			f := newCompletionInputTest(t)
			rows, metadata := staticCatalogWithMetadata()
			f.items = rows
			if source == "query" {
				f.query = func(composer.TriggerKind, string) []composer.CompletionItem { return nil }
			}
			openDraftTrigger(t, f, "#")
			f.state.Close()
			f.Frame()
			f.items = sessionRows(1)
			f.publish()
			f.Frame()
			runtime.GC()
			if metadata.Value() != nil {
				t.Error("closed composer retained the previous catalog after replacement")
			}
			runtime.KeepAlive(f)
		})
	}
}

func TestCompletionSessionHint(t *testing.T) {
	f := newCompletionInputTest(t)
	f.items[0].Variants = []string{"a", "b"}
	f.opts.Completion.VariantCycleKey = composer.VariantCycleKey{Key: ui.KeySpace, Mods: ui.Ctrl}
	openDraftTrigger(t, f, "@")
	if _, ok := f.AccessNamed("Tab variant"); ok {
		t.Fatal("incorrect shortcut")
	}
}

func TestCompletionSessionSubmit(t *testing.T) {
	for _, closeState := range []bool{true, false} {
		f := newCompletionInputTest(t)
		f.opts.CollapseOnSubmit = true
		f.state.Expanded = true
		calls := 0
		f.opts.OnExpandedChange = func(bool) { calls++ }
		f.onSubmit = func(composer.SubmitEvent) {
			if closeState {
				f.state.Close()
			} else {
				f.state.ClearDraft()
			}
		}
		openDraftTrigger(t, f, "hello")
		f.Key(ui.Cmd, ui.KeyEnter)
		if f.state.Expanded != closeState || calls != map[bool]int{true: 0, false: 1}[closeState] {
			t.Errorf("close=%v expanded=%v calls=%d", closeState, f.state.Expanded, calls)
		}
	}
}

func TestCompletionSessionAttachment(t *testing.T) {
	for _, atomic := range []bool{false, true} {
		f := newCompletionInputTest(t)
		f.opts.Attachments.Enabled = prop.True
		sn := f.state.AddPastedSnippet("sample")
		f.state.InsertAttachmentAnchor(sn.ID, "paste", "old", "[Paste]", "Paste", -1, -1)
		f.opts.Attachments.OnAttachmentsChange = func() { f.state.ReplaceDraft("replacement") }
		f.opts.OnTextChange = func(s string) { t.Errorf("atomic=%v unexpected notification %q", atomic, s) }
		f.remount()
		click(t, f.Harness, "Message composer")
		f.Key(ui.Cmd, ui.KeyA)
		if atomic {
			f.Key(0, ui.KeyDelete)
		} else {
			f.Type("z")
		}
		if f.state.Text != "replacement" {
			t.Fatalf("atomic=%v text=%q", atomic, f.state.Text)
		}
	}
}

func BenchmarkCompletionSessionNavigation(b *testing.B) {
	for _, mode := range []string{"query", "static", "mixed"} {
		b.Run(mode, func(b *testing.B) {
			var st composer.State
			defer st.Close()
			rows := sessionRows(10000)
			calls := 0
			var o composer.Options
			if mode == "query" {
				o.Completion.Query = func(composer.TriggerKind, string) []composer.CompletionItem { calls++; return rows }
			} else {
				if mode == "mixed" {
					rows = rows[:240]
					rows[1].Variants = []string{"base"}
				}
				o.Completion.Items = func() []composer.CompletionItem { return rows }
			}
			h := testkit.NewToolbar(b, 680, 500, false, func() { composer.Composer(&st, o) })
			h.MustClick("Message composer")
			h.Type("#")
			h.Frame()
			calls = 0
			b.ReportAllocs()
			for b.Loop() {
				h.Key(0, ui.KeyDown)
			}
			b.ReportMetric(float64(calls)/float64(b.N), "queries/op")
		})
	}
}

func TestCompletionSessionPrefixBatch(t *testing.T) {
	f := newCompletionInputTest(t)
	f.items[0].Category = "folder"
	f.items[1].Category = "file"
	var id string
	f.onSelect = func(r composer.Reference) { id = r.ID }
	openDraftTrigger(t, f, "@d:")
	f.batch(func() { f.Key(ui.Ctrl, ui.KeyTab) }, func() { f.Key(0, ui.KeyEnter) })
	if id != "second" {
		t.Fatalf("selected %q after clearing prefix, draft %q", id, f.state.Text)
	}
}

func TestCompletionSessionWheel(t *testing.T) {
	f := newCompletionInputTest(t)
	f.items = sessionRows(240)
	openDraftTrigger(t, f, "#")
	row, ok := f.AccessNamed("item000")
	if !ok {
		t.Fatal("missing first result")
	}
	f.Scroll(ui.Point{X: row.Bounds.X + 8, Y: row.Bounds.Y + 8}, 0, 800)
	f.Frame()
	if a, found := f.AccessNamed("item000"); found && !a.Offscreen {
		t.Fatal("first row still visible")
	}
	f.Key(0, ui.KeyEnter)
	if f.state.Text != "#" {
		t.Fatalf("accepted hidden row %q", f.state.Text)
	}
}

func TestCompletionSessionChooserCategory(t *testing.T) {
	for _, preset := range []bool{false, true} {
		f := newCompletionInputTest(t)
		f.items[0].Category = "folder"
		f.items[1].Category = "file"
		if preset {
			f.actions[0].CompletionCategory = "folder"
		}
		f.remount()
		f.openChooser(t)
		if !preset {
			f.Key(ui.Ctrl, ui.KeyTab)
		}
		if _, ok := f.AccessNamed("beta.go"); ok {
			t.Fatal("folder tab inactive")
		}
		f.items = f.items[1:]
		f.publish()
		f.Frame()
		if _, ok := f.AccessNamed("beta.go"); ok == preset {
			t.Errorf("preset=%t, file visible=%t", preset, ok)
		}
	}
}

func TestCompletionSessionInterveningKey(t *testing.T) {
	f := newCompletionInputTest(t)
	f.items = nil
	f.opts.SubmitShortcut = composer.SubmitEnter
	f.opts.Completion.Loading = prop.True
	f.opts.Completion.OnMentionQuery = func(string, bool) {}
	f.onSubmit = func(e composer.SubmitEvent) { t.Errorf("submitted while loading: %q", e.Text) }
	openDraftTrigger(t, f, "@ma")
	f.batch(func() { f.Type("in") }, func() { f.Key(0, ui.KeyDown) }, func() { f.Key(0, ui.KeyEnter) })
}

func TestCompletionSessionFolderSuffix(t *testing.T) {
	f := newCompletionInputTest(t)
	f.items = []composer.CompletionItem{{ID: "dir", Trigger: composer.TriggerMention, Category: "folder", Label: "src/", ShortToken: "src/"}}
	openDraftTrigger(t, f, "@srZZ")
	f.editor.SetTextSelection(3, 3)
	f.publish()
	f.batch(func() { f.Key(0, ui.KeyEnd) }, func() { f.Type("/") })
	if f.state.Text != "@srZZ/" {
		t.Fatalf("text %q", f.state.Text)
	}
}

func TestCompletionSessionReplacement(t *testing.T) {
	for _, trigger := range []string{"@", "/"} {
		t.Run(trigger, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.opts.Completion.OnCommand = func(composer.CompletionItem, string) { t.Error("stale command") }
			f.onSelect = func(composer.Reference) { t.Error("stale selection") }
			if trigger == "/" {
				f.items = []composer.CompletionItem{{ID: "run", Trigger: composer.TriggerCommand, Label: "/run", ShortToken: "/run", ExecuteOnSelect: true}}
			}
			armed := false
			f.opts.OnTextChange = func(string) {
				if armed {
					f.state.ReplaceDraft("other")
				}
			}
			openDraftTrigger(t, f, trigger)
			armed = true
			f.Key(0, ui.KeyEnter)
			if f.state.Text != "other" {
				t.Fatalf("draft %q", f.state.Text)
			}
		})
	}
}
