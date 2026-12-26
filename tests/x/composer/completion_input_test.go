package composer_test

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/composer"
)

type completionInputTest struct {
	*testkit.Harness
	editor   *ui.TextAreaElement
	state    composer.State
	opts     composer.Options
	items    []composer.CompletionItem
	actions  []composer.ToolbarAction
	query    func(composer.TriggerKind, string) []composer.CompletionItem
	onSelect func(composer.Reference)
	onSubmit func(composer.SubmitEvent)
	enqueue  func([]func())
	settings *ui.Signal[int]
	structID *ui.Signal[int]
	escapes  int
}

func newCompletionInputTest(t *testing.T) *completionInputTest {
	t.Helper()
	f := &completionInputTest{}
	t.Cleanup(f.state.Close)
	f.actions = []composer.ToolbarAction{
		{ID: "files", Label: "References", Completion: composer.TriggerMention},
	}
	f.items = []composer.CompletionItem{
		{ID: "first", Trigger: composer.TriggerMention, Label: "alpha.go"},
		{ID: "second", Trigger: composer.TriggerMention, Label: "beta.go"},
	}
	f.settings = ui.NewSignal(0)
	f.structID = ui.NewSignal(0)
	builds := 0
	f.Harness = testkit.NewDeferred(t, func() {
		c := ui.Current()
		builds++
		ui.Shortcut(0, ui.KeyEscape, func() { f.escapes++ })
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
			ui.DynamicOn(f.structID.Get, func(_ int) {
				o := f.opts
				o.Toolbar.Actions = func() []composer.ToolbarAction { f.settings.Get(); return f.actions }
				o.Completion.Items = func() []composer.CompletionItem { f.settings.Get(); return f.items }
				if f.query != nil {
					o.Completion.Query = func(k composer.TriggerKind, q string) []composer.CompletionItem {
						return f.query(k, q)
					}
				}
				if o.Completion.OnSelect == nil {
					o.Completion.OnSelect = func(r composer.Reference) {
						if f.onSelect != nil {
							f.onSelect(r)
						}
					}
				}
				if o.OnSubmit == nil {
					o.OnSubmit = func(ev composer.SubmitEvent) {
						if f.onSubmit != nil {
							f.onSubmit(ev)
						}
					}
				}
				o.OnEditor = func(ed *ui.TextAreaElement) { f.editor = ed }
				composer.Composer(&f.state, o)
			})
		})
		f.enqueue = func(events []func()) {
			frame := builds
			// Clipboard callbacks in Tester deliver each event before the next build.
			c.Post(func() {
				for _, event := range events {
					if builds != frame {
						t.Fatal("unexpected rebuild between input events")
					}
					event()
				}
			})
		}
	}, 640, 560)
	f.SetLocale("en")
	f.Frame()
	return f
}

func (f *completionInputTest) publish() {
	f.settings.Set(f.settings.Peek() + 1)
	f.state.Refresh()
	f.Harness.Frame()
}

func (f *completionInputTest) remount() {
	f.structID.Set(f.structID.Peek() + 1)
	f.settings.Set(f.settings.Peek() + 1)
	f.state.Refresh()
	f.Harness.Frame()
}

func (f *completionInputTest) batch(events ...func()) {
	f.enqueue(events)
	f.Frame()
}

func (f *completionInputTest) openChooser(t *testing.T) {
	t.Helper()
	click(t, f.Harness, "More actions")
	click(t, f.Harness, "References")
	if !f.Focused("Filter…") {
		t.Fatal("chooser filter did not take focus")
	}
}

func TestChooserFilterKeyBetweenBuilds(t *testing.T) {
	for _, tc := range []struct {
		name, filter string
		key          ui.Key
		wantText     string
		keepOpen     bool
	}{
		{"accept filtered row", "beta", ui.KeyEnter, "draft @beta.go ", false},
		{"empty results", "missing", ui.KeyEnter, "draft", true},
		{"dismiss filtered rows", "beta", ui.KeyEscape, "draft", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.state.ReplaceDraft("draft")
			var selected []string
			f.onSelect = func(r composer.Reference) { selected = append(selected, r.ID) }
			f.publish()
			f.openChooser(t)
			f.batch(func() { f.Type(tc.filter) }, func() { f.Key(0, tc.key) })
			_, open := f.AccessNamed("Completion suggestions")
			if open != tc.keepOpen || f.escapes != 0 || f.state.Text != tc.wantText {
				t.Fatalf("open=%t outer escapes=%d draft=%q", open, f.escapes, f.state.Text)
			}
			if open != f.Focused("Filter…") || !open && !f.Focused("Message composer") {
				t.Fatal("focus did not follow the chooser")
			}
			var want []string
			if tc.wantText != "draft" {
				want = []string{"second"}
			}
			if !slices.Equal(selected, want) {
				t.Fatalf("selected IDs = %q, want %q", selected, want)
			}
		})
	}
}

func TestChooserFiltersProviderBeforeNavigation(t *testing.T) {
	f := newCompletionInputTest(t)
	filteredQueries := 0
	f.query = func(_ composer.TriggerKind, q string) []composer.CompletionItem {
		if q == "d:src" {
			filteredQueries++
			return []composer.CompletionItem{{ID: "one", Label: "main.go"}, {ID: "two", Label: "lib.go"}}
		}
		return f.items
	}
	f.remount()
	f.openChooser(t)
	f.batch(func() { f.Type("d:src") }, func() { f.Key(0, ui.KeyDown) }, func() { f.Key(0, ui.KeyEnter) })
	if f.state.Text != "@lib.go " || filteredQueries != 1 {
		t.Fatalf("after filter, Down and Enter: draft=%q filtered queries=%d", f.state.Text, filteredQueries)
	}
}

func TestChooserQueryReplacingDraftRetiresRows(t *testing.T) {
	f := newCompletionInputTest(t)
	f.query = func(_ composer.TriggerKind, query string) []composer.CompletionItem {
		if query == "beta" {
			f.state.Text = "替换"
		}
		return f.items
	}
	f.remount()
	f.openChooser(t)
	f.batch(func() { f.Type("beta") }, func() { f.Key(0, ui.KeyEnter) })
	if _, open := f.AccessNamed("Completion suggestions"); open || f.state.Text != "替换" || len(f.state.References()) != 0 {
		t.Fatalf("after provider edit: open=%t draft=%q references=%+v", open, f.state.Text, f.state.References())
	}
	f.openChooser(t)
}

func TestComposerPreeditBetweenBuilds(t *testing.T) {
	f := newCompletionInputTest(t)
	var sent []string
	f.onSubmit = func(ev composer.SubmitEvent) { sent = append(sent, ev.Text) }
	sawCompose := false
	f.editor.ObserveInput(func(ev ui.InputEvent) {
		sawCompose = sawCompose || ev.Kind == ui.InputCompose
	})
	f.publish()
	click(t, f.Harness, "Message composer")
	f.Type("draft")
	f.batch(
		func() { f.Compose("ni", 2) },
		func() { f.Key(ui.Shift, ui.KeyTab) },
		func() { f.Key(ui.Ctrl, ui.KeyEnter) },
	)
	if !sawCompose || len(sent) != 0 || f.state.PlanMode || !f.Focused("Message composer") {
		t.Fatalf("preedit fired an action: sends=%q plan=%t", sent, f.state.PlanMode)
	}
	f.batch(func() { f.Type("你") }, func() { f.Key(ui.Ctrl, ui.KeyEnter) })
	if !slices.Equal(sent, []string{"draft你"}) {
		t.Fatalf("submits after IME commit = %q", sent)
	}
}

func TestChooserPreeditBetweenBuilds(t *testing.T) {
	for name, key := range map[string]ui.Key{"Enter": ui.KeyEnter, "Escape": ui.KeyEscape} {
		t.Run(name, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.openChooser(t)
			f.Type("beta")
			f.batch(func() { f.Compose("x", 1) }, func() { f.Key(0, key) })
			if f.escapes != 0 || f.state.Text != "" || !f.Focused("Filter…") {
				t.Fatalf("preedit key left chooser: draft=%q outer escapes=%d", f.state.Text, f.escapes)
			}
			if field, ok := f.AccessByRole(ui.RoleTextField, "Filter…"); !ok || !strings.Contains(field.Value, "beta") {
				t.Fatalf("preedit key cleared the chooser query: %q", field.Value)
			}
			f.batch(func() { f.Compose("", 0) }, func() { f.Key(0, key) })
			want := ""
			if key == ui.KeyEnter {
				want = "@beta.go "
			}
			if f.state.Text != want || f.escapes != 0 || !f.Focused("Message composer") {
				t.Fatalf("after preedit cleared: draft=%q want=%q outer escapes=%d", f.state.Text, want, f.escapes)
			}
		})
	}
}

func TestChooserCandidateChordPreservesVariant(t *testing.T) {
	f := newCompletionInputTest(t)
	f.items[0].Variants = []string{"short", "full"}
	f.opts.Completion.VariantCycleKey = composer.VariantCycleKey{Mods: ui.Ctrl, Key: ui.KeyEnter}
	f.remount()
	f.openChooser(t)
	f.batch(
		func() { f.Compose("al", 2) },
		func() { f.Key(ui.Ctrl, ui.KeyEnter) },
		func() { f.Compose("", 0) },
		func() { f.Key(0, ui.KeyEnter) },
	)
	refs := f.state.References()
	if len(refs) != 1 || refs[0].ID != "first" || refs[0].Variant != "short" {
		t.Fatalf("reference after IME candidate chord = %+v", refs)
	}
}

func TestCategoryClickPreservesReplacedDraft(t *testing.T) {
	for _, replacement := range []string{"界面文字", "@f:another", "中 @d:目录", "@docs"} {
		t.Run(replacement, func(t *testing.T) {
			var state composer.State
			t.Cleanup(state.Close)

			tt := testkit.NewToolbar(t, 680, 560, false, func() {
				composer.Composer(&state, composer.Options{
					Completion: composer.CompletionOptions{Items: itemsVal(folderCompletionItems())},
				})
			})
			click(t, tt, "Message composer")
			tt.Type("@d:docs")
			files, ok := tt.AccessByRole(ui.RoleButton, "Files")
			if !ok {
				t.Fatal("missing Files category")
			}
			x, y := files.Bounds.X+8, files.Bounds.Y+8
			tt.Press(ui.Point{X: x, Y: y}, 0)
			state.Text = replacement
			tt.Release(ui.Point{X: x, Y: y})
			if !utf8.ValidString(state.Text) || state.Text != replacement {
				t.Fatalf("category click changed replacement to %q", state.Text)
			}
			if replacement == "@docs" {
				// Accept the active row to check which category actually handles Enter.
				tt.Key(0, ui.KeyEnter)
				refs := state.References()
				if len(refs) != 1 || refs[0].Category != "file" {
					t.Fatalf("references after switching to Files = %+v", refs)
				}
			}
		})
	}
}
