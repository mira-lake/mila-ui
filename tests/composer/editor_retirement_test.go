package composer_test

import (
	"runtime"
	"strings"
	"testing"
	"unsafe"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
)

func TestRetiringComposerReleasesNativeEditor(t *testing.T) {
	for _, reason := range []string{"unmount", "rebind"} {
		t.Run(reason, func(t *testing.T) {
			old := composer.NewState()
			t.Cleanup(old.Close)
			old.ReplaceDraft(strings.Repeat("line\n", 128))
			object := func() weak.Pointer[[64]byte] {
				owner := old
				marker := new([64]byte)
				ref := weak.Make(marker)
				onEditor := func(e ui.Element) {
					e.OnTextKey(func(ui.TextKey) bool { runtime.KeepAlive(marker); return false })
				}
				tt := newComposerTester(640, 480, false, func(c *ui.Context) {
					if owner != nil {
						composer.Composer(c.Key("prompt"), owner, composer.Options{OnEditor: onEditor})
					}
				})
				onEditor = nil
				owner = nil
				if reason == "rebind" {
					owner = composer.NewState()
					defer owner.Close()
				}
				tt.Frame()
				tt.Frame()
				return ref
			}()
			runtime.GC()
			if object.Value() != nil {
				t.Fatal("retired state retained an editor input callback")
			}
			tt := newComposerTester(640, 480, false, func(c *ui.Context) { composer.Composer(c, old, composer.Options{}) })
			click(t, tt, "Message composer")
			tt.Key(ui.Cmd, ui.KeyEnd)
			if old.EditorScroll().MaxY <= 0 {
				t.Fatal("remounted editor did not measure multiline text")
			}
		})
	}
}

func TestCloseReleasesRememberedVariantsAndDraftText(t *testing.T) {
	s := composer.NewState()
	draft, id := func() (weak.Pointer[byte], weak.Pointer[byte]) {
		old := strings.Repeat("draft", 4096)
		identity := strings.Repeat("item", 1024)
		rows := []composer.CompletionItem{{ID: identity, Label: "Row", Variants: []string{"one", "two"}}}
		mounted := true
		tt := newComposerTester(640, 480, false, func(c *ui.Context) {
			if !mounted {
				return
			}
			composer.Composer(c, s, composer.Options{Completion: composer.CompletionOptions{Query: func(composer.TriggerKind, string) []composer.CompletionItem { return rows }}})
		})
		click(t, tt, "Message composer")
		tt.Type("#")
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		if refs := s.References(); len(refs) != 1 || refs[0].Variant != "two" {
			t.Fatalf("variant not remembered: %+v", refs)
		}
		rows = nil
		mounted = false
		tt.Frame()
		tt.Frame()
		s.ReplaceDraft(old)
		return weak.Make(unsafe.StringData(old)), weak.Make(unsafe.StringData(identity))
	}()
	s.Text = "retained public text"
	s.Close()
	s.Close()
	if s.Text != "retained public text" {
		t.Fatalf("closed draft text %q", s.Text)
	}
	runtime.GC()
	if draft.Value() != nil || id.Value() != nil {
		t.Fatalf("closed state retained previous draft %v or catalog identity %v", draft.Value() != nil, id.Value() != nil)
	}
	runtime.KeepAlive(s)
}

func staticCatalogWithMetadata() ([]composer.CompletionItem, weak.Pointer[byte]) {
	value := strings.Repeat("metadata", 1024)
	rows := []composer.CompletionItem{{ID: "choice", Label: "Choice", Meta: map[string]string{"data": value}}}
	return rows, weak.Make(unsafe.StringData(value))
}

func TestWithdrawingStaticCatalogReleasesMetadata(t *testing.T) {
	s := composer.NewState()
	t.Cleanup(s.Close)
	rows, metadata := staticCatalogWithMetadata()
	tt := newComposerTester(640, 480, false, func(c *ui.Context) {
		composer.Composer(c, s, composer.Options{Completion: composer.CompletionOptions{Items: rows}})
	})
	click(t, tt, "Message composer")
	tt.Type("#")
	if _, ok := tt.Access("Choice"); !ok {
		t.Fatal("static catalog did not open")
	}
	rows = nil
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Access("Choice"); ok {
		t.Fatal("withdrawn choice still visible")
	}
	runtime.GC()
	if metadata.Value() != nil {
		t.Fatal("withdrawn catalog metadata still reachable")
	}
	rows = []composer.CompletionItem{{ID: "new", Label: "New choice"}}
	tt.Frame()
	if _, ok := tt.Access("New choice"); !ok {
		t.Fatal("replacement catalog did not open")
	}
	runtime.KeepAlive(tt)
}

func TestClosedCompletionReleasesReplacedStaticCatalog(t *testing.T) {
	query := func(composer.TriggerKind, string) []composer.CompletionItem { return nil }
	for _, tc := range []struct {
		name string
		next composer.CompletionOptions
	}{
		{"query", composer.CompletionOptions{Query: query}},
		{"query with items", composer.CompletionOptions{Query: query, Items: []composer.CompletionItem{{ID: "new"}}}},
		{"loading", composer.CompletionOptions{Loading: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := composer.NewState()
			t.Cleanup(s.Close)
			rows, metadata := staticCatalogWithMetadata()
			opts := composer.CompletionOptions{Items: rows}
			tt := newComposerTester(640, 480, false, func(c *ui.Context) {
				composer.Composer(c, s, composer.Options{Completion: opts})
			})
			click(t, tt, "Message composer")
			tt.Type("#")
			if _, ok := tt.Access("Choice"); !ok {
				t.Fatal("static catalog did not open")
			}
			tt.Key(0, ui.KeyBackspace)
			if _, ok := tt.Access("Choice"); ok {
				t.Fatal("removing the trigger left the popup open")
			}
			// Release the host's reference so the weak pointer measures the cached copy.
			rows[0].Meta = nil
			opts = tc.next
			tt.Frame()
			runtime.GC()
			if metadata.Value() != nil {
				t.Fatal("old static metadata survived the first frame with the new source")
			}
			runtime.KeepAlive(tt)
		})
	}
}
