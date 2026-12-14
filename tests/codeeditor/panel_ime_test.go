package codeeditor_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type panelInputTest struct {
	*ui.Tester
	state        editor.State
	ctx          *ui.Context
	markOnKey    bool
	mark         string
	outerEscapes int
}

func newPanelInputTest(t *testing.T, source string) *panelInputTest {
	t.Helper()
	p := &panelInputTest{state: editor.State{Buffer: editor.NewBuffer(source)}, mark: "tihuan"}
	p.Tester = testkit.New(t, func() {
		p.ctx = ui.Current()
		ui.Column().Style(s.Size(s.Fill)).OnShortcut(0, ui.KeyEscape, func() { p.outerEscapes++ }).
			ObserveInput(func(ev ui.InputEvent) {
				// Mark during capture so Tester delivers the raw key to the mounted field.
				if p.markOnKey && ev.Kind == ui.InputKeyDown {
					p.markOnKey = false
					p.Compose(p.mark, len(p.mark))
				}
			}).Children(func() {
			codeeditor.CodeEditor(&p.state, codeeditor.Options{Title: prop.Str("Source"), Controls: true})
		})
	}, testkit.WithSize(700, 480)).Tester
	p.SetLocale("en")
	return p
}

func (p *panelInputTest) betweenBuilds(batch func()) {
	p.ctx.Post(batch)
	p.Frame()
}

func (p *panelInputTest) candidateKey(t *testing.T, mods ui.Modifiers, key ui.Key) {
	t.Helper()
	p.markOnKey = true
	p.Key(mods, key)
	if p.markOnKey {
		t.Fatal("raw key did not reach the focused field")
	}
}

func TestReplaceCandidateEnterKeepsBuffer(t *testing.T) {
	const source = "alpha one\nalpha two"
	p := newPanelInputTest(t, source)
	if err := p.Click("Find and replace"); err != nil {
		t.Fatal(err)
	}
	p.Type("alpha")
	p.Key(0, ui.KeyTab)
	if !p.Focused("Replacement text") {
		t.Fatal("replacement field did not take focus")
	}
	selection, version := p.state.Selection(), p.state.Buffer.Version()
	p.betweenBuilds(func() { p.candidateKey(t, 0, ui.KeyEnter) })
	if got := p.state.Buffer.String(); got != source || p.state.Buffer.Version() != version || p.state.Selection() != selection {
		t.Fatalf("candidate Enter changed the document: text=%q selection=%v version=%d", got, p.state.Selection(), p.state.Buffer.Version())
	}
	p.betweenBuilds(func() {
		p.Type("替换")
		p.Key(0, ui.KeyEnter)
	})
	if got := p.state.Buffer.String(); got != "替换 one\nalpha two" {
		t.Fatalf("committed replacement followed by Enter produced %q", got)
	}
}

func TestFindAndGoToLineCandidateEnter(t *testing.T) {
	const source = "alpha\nalpha\nalpha"
	t.Run("find", func(t *testing.T) {
		p := newPanelInputTest(t, source)
		if err := p.Click("Find in code"); err != nil {
			t.Fatal(err)
		}
		p.Type("alpha")
		before := p.state.Selection()
		p.betweenBuilds(func() { p.candidateKey(t, 0, ui.KeyEnter) })
		if p.state.Selection() != before || !p.Focused("Find text") {
			t.Fatal("candidate Enter moved to another match or left the query")
		}
		p.betweenBuilds(func() {
			p.Compose("", 0)
			p.Key(0, ui.KeyEnter)
		})
		if p.state.Selection() == before || p.state.SelectedText() != "alpha" {
			t.Fatalf("ordinary Enter did not select the next match: %v", p.state.Selection())
		}
	})
	t.Run("line", func(t *testing.T) {
		p := newPanelInputTest(t, source)
		if err := p.Click("Go to line"); err != nil {
			t.Fatal(err)
		}
		p.mark = "2"
		before := p.state.Selection()
		p.betweenBuilds(func() { p.candidateKey(t, 0, ui.KeyEnter) })
		if p.state.Selection() != before || !p.Focused("Go to line") {
			t.Fatal("candidate Enter accepted a line number")
		}
		p.betweenBuilds(func() {
			p.Type("3")
			p.Key(0, ui.KeyEnter)
		})
		if p.state.CursorPos().Line != 2 || !p.state.Focused() {
			t.Fatalf("committed line number did not move the cursor: %v", p.state.CursorPos())
		}
	})
}

func TestPanelCandidateEscapeOwnsOnlyItsPress(t *testing.T) {
	for _, tc := range []struct{ open, field string }{
		{"Find in code", "Find text"},
		{"Find and replace", "Replacement text"},
		{"Go to line", "Go to line"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			p := newPanelInputTest(t, "alpha\nbeta")
			if err := p.Click(tc.open); err != nil {
				t.Fatal(err)
			}
			if tc.field == "Replacement text" {
				p.Key(0, ui.KeyTab)
			}
			p.betweenBuilds(func() {
				p.candidateKey(t, 0, ui.KeyEscape)
				p.Compose("", 0)
			})
			if !p.Focused(tc.field) || p.outerEscapes != 0 {
				t.Fatalf("candidate Escape left %s: outer escapes=%d", tc.field, p.outerEscapes)
			}
			p.Key(0, ui.KeyEscape)
			if _, open := p.AccessByRole(ui.RoleTextField, tc.field); open || !p.state.Focused() || p.outerEscapes != 0 {
				t.Fatal("ordinary Escape did not close just the panel")
			}
		})
	}
}

func TestCandidateTabKeepsPanelField(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		mods     ui.Modifiers
	}{
		{"Find text", "Replacement text", 0},
		{"Replacement text", "Find text", ui.Shift},
	} {
		t.Run(tc.from, func(t *testing.T) {
			p := newPanelInputTest(t, "alpha\nbeta")
			if err := p.Click("Find and replace"); err != nil {
				t.Fatal(err)
			}
			if tc.from == "Replacement text" {
				p.Key(0, ui.KeyTab)
			}
			p.betweenBuilds(func() {
				p.candidateKey(t, tc.mods, ui.KeyTab)
				p.Type("你")
			})
			if !p.Focused(tc.from) {
				t.Fatalf("candidate Tab left %s", tc.from)
			}
			p.Key(tc.mods, ui.KeyTab)
			if !p.Focused(tc.to) {
				t.Fatalf("ordinary Tab did not focus %s", tc.to)
			}
		})
	}
}

func TestFindPlainSubmitAndEscapeInOneBatch(t *testing.T) {
	p := newPanelInputTest(t, "alpha\nalpha")
	if err := p.Click("Find in code"); err != nil {
		t.Fatal(err)
	}
	p.Type("alpha")
	before := p.state.Selection()
	p.betweenBuilds(func() {
		p.Key(0, ui.KeyEnter)
		p.Key(0, ui.KeyEscape)
	})
	if _, open := p.AccessByRole(ui.RoleTextField, "Find text"); open || p.outerEscapes != 0 || p.state.Selection() == before {
		t.Fatalf("find after submit and Escape: open=%v outer=%d selection=%v", open, p.outerEscapes, p.state.Selection())
	}
}

func TestTabThenCandidateEscapeStaysInPanel(t *testing.T) {
	p := newPanelInputTest(t, "alpha")
	if err := p.Click("Find and replace"); err != nil {
		t.Fatal(err)
	}
	p.betweenBuilds(func() {
		p.Key(0, ui.KeyTab)
		p.candidateKey(t, 0, ui.KeyEscape)
		p.Type("你")
	})
	if !p.Focused("Replacement text") || p.outerEscapes != 0 {
		t.Fatalf("candidate Escape followed Tab into the new field: outer=%d", p.outerEscapes)
	}
	p.Key(0, ui.KeyEscape)
	if _, open := p.AccessByRole(ui.RoleTextField, "Replacement text"); open {
		t.Fatal("ordinary Escape from the replacement field did not close the panel")
	}
}
