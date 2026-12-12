package theme_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type tokenMap map[string]*ui.Signal[*theme.Tokens]

func (m tokenMap) Get() *theme.Tokens  { return m["active"].Get() }
func (m tokenMap) Peek() *theme.Tokens { return m["active"].Peek() }

func TestNestedScopesWithWrappedReader(t *testing.T) {
	active := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
	source := struct{ ui.Reader[*theme.Tokens] }{tokenMap{"active": active}}
	var current *theme.Tokens
	h := testkit.New(t, func() {
		theme.WithTokens(source, func() {
			theme.WithTokens(source, func() {
				ui.Watch(theme.TokensOf().Get, func(next, _ *theme.Tokens) {
					current = next
				})
			})
		})
	}, testkit.WithMode(theme.AppearanceLight))
	if current == nil || current.Mode != theme.AppearanceDark {
		t.Fatal("missing nested dark theme")
	}
	active.Set(theme.Resolve(theme.AppearanceBlack, false))
	h.Frame()
	if current == nil || current.Mode != theme.AppearanceBlack {
		t.Fatal("nested scope lost its subscription")
	}
}

func TestWrappedReaderScopeIdentity(t *testing.T) {
	outer := ui.NewSignal(theme.Resolve(theme.AppearanceDark, false))
	inner := ui.NewSignal(outer.Peek())
	wrap := func(source *ui.Signal[*theme.Tokens]) ui.Reader[*theme.Tokens] {
		return struct{ ui.Reader[*theme.Tokens] }{tokenMap{"active": source}}
	}
	var parent, reused *ui.Theme
	var current *theme.Tokens
	h := testkit.New(t, func() {
		theme.WithTokens(wrap(outer), func() {
			parent = ui.Untrack(ui.Current().Theme)
			theme.WithTokens(theme.TokensOf(), func() {
				reused = ui.Untrack(ui.Current().Theme)
			})
			theme.WithTokens(wrap(inner), func() {
				ui.Watch(theme.TokensOf().Get, func(next, _ *theme.Tokens) {
					current = next
				})
			})
		})
	}, testkit.WithMode(theme.AppearanceLight))
	if parent == nil || parent != reused {
		t.Error("passing the active reader created a second native theme boundary")
	}
	outer.Set(theme.Resolve(theme.AppearanceLight, false))
	h.Frame()
	if current == nil || current.Mode != theme.AppearanceDark {
		t.Fatal("equal initial tokens merged two distinct readers")
	}
	inner.Set(theme.Resolve(theme.AppearanceBlack, false))
	h.Frame()
	if current == nil || current.Mode != theme.AppearanceBlack {
		t.Fatal("nested reader did not track its own source")
	}
}
