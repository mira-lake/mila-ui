package composer_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

type mentionEvent struct {
	query  string
	active bool
}

func TestMentionQueryAsyncResults(t *testing.T) {
	f := newCompletionInputTest(t)
	f.items = nil
	loading := ui.NewSignal(false)
	var events []mentionEvent
	f.opts.Completion = composer.CompletionOptions{
		Loading: loading.Get, EmptyText: prop.Str("No files"),
		OnMentionQuery: func(q string, active bool) {
			events = append(events, mentionEvent{q, active})
			loading.Set(active)
		},
	}
	f.remount()
	click(t, f.Harness, "Message composer")
	f.Type("@")
	if _, ok := f.AccessNamed("Loading suggestions…"); !ok {
		t.Fatalf("missing initial loading state, events = %v", events)
	}
	f.Type("f:.Go")
	f.Key(0, ui.KeyLeft)
	f.Key(0, ui.KeyRight)
	f.Key(0, ui.KeyBackspace)
	loading.Set(false)
	f.publish()
	if _, ok := f.AccessNamed("No files"); !ok {
		t.Fatal("empty results closed the popup")
	}
	f.Key(0, ui.KeyEscape)
	f.items = folderCompletionItems()
	f.publish()
	if _, ok := f.AccessNamed("Completion suggestions"); ok {
		t.Fatal("late results reopened the popup")
	}
	want := []mentionEvent{{"", true}, {".Go", true}, {".G", true}, {".Go", true}, {".G", true}, {}}
	if !slices.Equal(events, want) {
		t.Fatalf("events = %#v, want %#v", events, want)
	}
}

func TestMentionQueryFolderNavigation(t *testing.T) {
	for _, mode := range []string{"draft", "chooser"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.items = nil
			var events []mentionEvent
			f.opts.Completion.OnMentionQuery = func(q string, active bool) {
				events = append(events, mentionEvent{q, active})
			}
			f.remount()
			if mode == "draft" {
				click(t, f.Harness, "Message composer")
				f.Type("@")
			} else {
				f.openChooser(t)
			}
			f.Type("Doc")
			folder := []composer.CompletionItem{{ID: "docs", Trigger: composer.TriggerMention, Category: "folder", Label: "Docs/", ShortToken: "Docs"}}
			f.items = folder
			f.publish()
			f.Key(0, ui.KeyTab)
			f.items = nil
			f.publish()
			want := []mentionEvent{{"", true}, {"Doc", true}, {"Docs/", true}}
			if mode == "draft" {
				f.Key(0, ui.KeyBackspace)
				f.items = folder
				f.publish()
				f.Key(0, ui.KeyTab)
				want = append(want, mentionEvent{"", true}, mentionEvent{"Docs/", true})
			}
			f.items = []composer.CompletionItem{{ID: "file", Trigger: composer.TriggerMention, Category: "file", Label: "main.go", ShortToken: "Docs/main.go"}}
			f.publish()
			f.publish()
			f.Key(0, ui.KeyEnter)
			want = append(want, mentionEvent{})
			if !slices.Equal(events, want) {
				t.Fatalf("events = %#v, want %#v, draft = %q", events, want, f.state.Text)
			}
			if refs := f.state.References(); len(refs) != 1 || refs[0].FullToken != "@Docs/main.go" || f.state.Text != "@main.go " {
				t.Fatalf("draft = %q, refs = %+v", f.state.Text, refs)
			}
		})
	}
}

func TestMentionQueryDisableAndUnmount(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	mounted, disabled := ui.NewSignal(true), ui.NewSignal(true)
	pending := ui.NewSignal(false)
	var events []mentionEvent
	builds := 0
	h := testkit.NewToolbar(t, 640, 480, false, func() {
		ui.Button("Other")
		ui.Show(mounted.Get, func() {
			builds++
			composer.Composer(st, composer.Options{Completion: composer.CompletionOptions{
				DisableMentionQuery: disabled.Get,
				Loading:             pending.Get,
				OnMentionQuery: func(q string, active bool) {
					events = append(events, mentionEvent{q, active})
					pending.Set(active)
				},
			}})
		})
	})
	click(t, h, "Message composer")
	h.Type("@Src")
	if _, ok := h.AccessNamed("Completion suggestions"); ok || len(events) != 0 {
		t.Fatalf("disabled query opened, events = %v", events)
	}
	disabled.Set(false)
	h.Frame()
	disabled.Set(true)
	h.Frame()
	if _, ok := h.AccessNamed("Completion suggestions"); ok || pending.Peek() {
		t.Fatal("disabling left the query open")
	}
	disabled.Set(false)
	h.Frame()
	h.MustFocus("Other")
	h.Frame()
	h.MustFocus("Message composer")
	h.SetWindowActive(false)
	h.SetWindowActive(true)
	mounted.Set(false)
	h.Frame()
	h.Frame()
	want := []mentionEvent{{"Src", true}, {}, {"Src", true}, {}, {"Src", true}, {}, {"Src", true}, {}}
	if !slices.Equal(events, want) || builds != 1 || pending.Peek() {
		t.Fatalf("events = %#v, want %#v, builds = %d, pending = %t", events, want, builds, pending.Peek())
	}
}

func TestMentionQuerySwitchAndDisableWithCandidates(t *testing.T) {
	for _, provider := range []string{"Items", "Query"} {
		t.Run(provider, func(t *testing.T) {
			f := newCompletionInputTest(t)
			disabled := ui.NewSignal(false)
			var events []mentionEvent
			f.opts.Completion.DisableMentionQuery = disabled.Get
			f.opts.Completion.OnMentionQuery = func(q string, active bool) {
				events = append(events, mentionEvent{q, active})
			}
			if provider == "Query" {
				f.items = nil
				f.query = func(k composer.TriggerKind, q string) []composer.CompletionItem {
					if k == composer.TriggerMention && q == "alpha" {
						return []composer.CompletionItem{{ID: "first", Label: "alpha.go"}}
					}
					return nil
				}
			}
			f.remount()
			click(t, f.Harness, "Message composer")
			f.Type("@alpha")
			f.Key(0, ui.KeyHome)
			f.Key(0, ui.KeyEnd)
			for _, text := range []string{"#model", "$task", "/help", "@alpha"} {
				f.state.ReplaceDraft(text)
				f.Frame()
			}
			disabled.Set(true)
			f.Frame()
			f.Key(0, ui.KeyEnter)
			want := []mentionEvent{{"alpha", true}, {}, {"alpha", true}, {}, {"alpha", true}, {}}
			if !slices.Equal(events, want) || f.state.Text != "@alpha.go " {
				t.Fatalf("events = %#v, want %#v, draft = %q", events, want, f.state.Text)
			}
		})
	}
}

func TestMentionQueryChooserBlur(t *testing.T) {
	f := newCompletionInputTest(t)
	f.items = nil
	var events []mentionEvent
	disabled := ui.NewSignal(true)
	f.opts.Completion.DisableMentionQuery = disabled.Get
	f.opts.Completion.OnMentionQuery = func(q string, active bool) {
		events = append(events, mentionEvent{q, active})
	}
	f.remount()
	click(t, f.Harness, "More actions")
	click(t, f.Harness, "References")
	disabled.Set(false)
	f.Frame()
	if _, ok := f.AccessNamed("Completion suggestions"); ok || len(events) != 0 {
		t.Fatalf("disabled chooser request replayed, events = %v", events)
	}
	f.openChooser(t)
	f.Key(0, ui.KeyEscape)
	f.openChooser(t)
	f.MustFocus("More actions")
	f.Frame()
	if _, ok := f.AccessNamed("Completion suggestions"); ok || !slices.Equal(events, []mentionEvent{{"", true}, {}, {"", true}, {}}) {
		t.Fatalf("open = %t, events = %#v", ok, events)
	}
}

func TestMentionChooserLoadingBeforeFocus(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	active, loading := ui.NewSignal(false), ui.NewSignal(false)
	h := testkit.NewToolbar(t, 640, 480, false, func() {
		ui.Watch(active.Get, func(v, _ bool) { loading.Set(v) })
		composer.Composer(st, composer.Options{
			Toolbar: composer.ToolbarOptions{Actions: func() []composer.ToolbarAction {
				return []composer.ToolbarAction{{ID: "files", Label: "References", Completion: composer.TriggerMention}}
			}},
			Completion: composer.CompletionOptions{
				Loading:        loading.Get,
				OnMentionQuery: func(_ string, open bool) { active.Set(open) },
			},
		})
	})
	click(t, h, "More actions")
	click(t, h, "References")
	if !h.Focused("Filter…") || !loading.Peek() {
		t.Fatal("chooser closed before the filter received focus")
	}
	click(t, h, "Loading suggestions…")
	if !h.Focused("Filter…") || !active.Peek() {
		t.Fatal("clicking inside the loading panel dismissed the query")
	}
	h.Key(0, ui.KeyEscape)
	if active.Peek() || loading.Peek() {
		t.Fatal("dismissed chooser still loading")
	}
}

func TestMentionQueryPendingEnter(t *testing.T) {
	f := newCompletionInputTest(t)
	f.items = nil
	loading := ui.NewSignal(false)
	submits := 0
	f.opts.SubmitShortcut = composer.SubmitEnter
	f.onSubmit = func(composer.SubmitEvent) { submits++ }
	f.opts.Completion.Loading = loading.Get
	f.opts.Completion.OnMentionQuery = func(_ string, active bool) { loading.Set(active) }
	f.remount()
	click(t, f.Harness, "Message composer")
	f.Type("@main")
	f.Key(0, ui.KeyEnter)
	if submits != 0 || f.state.Text != "@main" || !loading.Peek() {
		t.Fatalf("pressed Enter during lookup: submits=%d, draft=%q, loading=%v", submits, f.state.Text, loading.Peek())
	}
	f.items = []composer.CompletionItem{{ID: "main", Trigger: composer.TriggerMention, Category: "file", Label: "main.go", ShortToken: "src/main.go"}}
	loading.Set(false)
	f.publish()
	f.Key(0, ui.KeyEnter)
	if submits != 0 || len(f.state.References()) != 1 {
		t.Fatalf("did not select the ready file: submits=%d, draft=%q", submits, f.state.Text)
	}
	f.Key(0, ui.KeyEnter)
	if submits != 1 {
		t.Fatalf("submits after completion = %d", submits)
	}
}
