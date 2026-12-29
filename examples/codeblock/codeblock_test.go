package codeblockexamples_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	codeblockexamples "github.com/mira-lake/mila-ui/examples/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const sampleGo = `package sample

// Greet returns a greeting.
func Greet(name string) string {
	if name == "" {
		return "Hello, world"
	}
	return "Hello, " + name
}
`

const sampleTS = "// Long line kept intact.\nexport const report = { title: \"Summary\", url: \"https://example.test/reports/a-very-long-original-path?format=json&include=metadata\" };\n"
const sampleJSON = "{\r\n  \"title\": \"Keep CRLF\",\r\n  \"enabled\": true,\r\n  \"amount\": 9007199254740993\r\n}\r\n"

func TestCodeBlock01Through07Smoke(t *testing.T) {
	t.Run("CodeBlock-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state codeblock.State
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeblockexamples.CodeBlock01(&state, sampleGo)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if _, ok := tt.AccessByRole(ui.RoleTextField, "greet.go"); !ok {
			t.Fatal("missing CodeBlock-01 reader")
		}
		if err := tt.Click("Copy original source"); err != nil {
			t.Fatalf("copy original: %v", err)
		}
		if tt.Clipboard() != sampleGo {
			t.Fatalf("clipboard = %q, want sampleGo", tt.Clipboard())
		}
	})

	t.Run("CodeBlock-02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state codeblock.State
		state.SetLineNumbers(true)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeblockexamples.CodeBlock02(&state, sampleGo)
			})
		}, 960, 640)
		defer tt.Close()
		if !state.LineNumbers() {
			t.Fatal("CodeBlock-02 lost line numbers")
		}
		if _, ok := tt.AccessByRole(ui.RoleTextField, "greet.go"); !ok {
			t.Fatal("missing CodeBlock-02 reader")
		}
	})

	t.Run("CodeBlock-03", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state codeblock.State
		state.SetWrap(true)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeblockexamples.CodeBlock03(&state, sampleTS)
			})
		}, 960, 640)
		defer tt.Close()
		if !state.Wrap() {
			t.Fatal("CodeBlock-03 lost wrap setting")
		}
		if _, ok := tt.AccessByRole(ui.RoleTextField, "report.tsx"); !ok {
			t.Fatal("missing CodeBlock-03 reader")
		}
	})

	t.Run("CodeBlock-04", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state codeblock.State
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeblockexamples.CodeBlock04(&state, sampleJSON)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Collapse code"); err != nil {
			t.Fatalf("collapse: %v", err)
		}
		if !state.Collapsed() {
			t.Fatal("CodeBlock-04 did not collapse")
		}
		if err := tt.Click("Copy original source"); err != nil {
			t.Fatalf("copy collapsed: %v", err)
		}
		if tt.Clipboard() != sampleJSON {
			t.Fatalf("collapsed copy altered bytes: %q", tt.Clipboard())
		}
	})

	t.Run("CodeBlock-05", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state codeblock.State
		lang := ui.NewSignal("go")
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeblockexamples.CodeBlock05(&state, sampleGo, lang)
			})
		}, 960, 640)
		defer tt.Close()
		lang.Set("unknown-language")
		tt.Frame()
		if state.Source() != sampleGo {
			t.Fatal("language fallback altered source")
		}
	})

	t.Run("CodeBlock-06", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state codeblock.State
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeblockexamples.CodeBlock06(&state, sampleGo)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Copy filename"); err != nil {
			t.Fatalf("click Copy filename: %v", err)
		}
		if tt.Clipboard() != "greet.go" {
			t.Fatalf("clipboard = %q, want greet.go", tt.Clipboard())
		}
	})

	t.Run("CodeBlock-07", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state codeblock.State
		state.SetLineNumbers(true)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeblockexamples.CodeBlock07(&state, sampleGo)
			})
		}, 960, 640)
		defer tt.Close()
		if _, ok := tt.AccessByRole(ui.RoleTextField, "greet.go"); !ok {
			t.Fatal("missing CodeBlock-07 reader")
		}
	})
}

func TestCodeBlock08Through11Smoke(t *testing.T) {
	t.Run("CodeBlock-08", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state codeblock.State
		src := ui.NewSignal("record A\nrecord B\n")
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeblockexamples.CodeBlock08(&state, src)
			})
		}, 960, 640)
		defer tt.Close()
		src.Set(src.Peek() + strings.Repeat("batch-1 line\n", 45) + "tail-batch-1\n")
		tt.Frame()
		tt.Frame()
		ed := state.Editor()
		wantEnd1 := max(0.0, ed.LineTop(strings.Count(state.Source(), "\n"))-ed.ViewportHeight())
		scroll1 := ed.ScrollY()
		if wantEnd1 <= 0 || scroll1 < wantEnd1-2 {
			t.Fatalf("batch 1 did not follow bottom: scrollY=%v wantEnd=%v", scroll1, wantEnd1)
		}
		src.Set(src.Peek() + strings.Repeat("batch-2 line\n", 30) + "tail-batch-2\n")
		tt.Frame()
		tt.Frame()
		wantEnd2 := max(0.0, ed.LineTop(strings.Count(state.Source(), "\n"))-ed.ViewportHeight())
		scroll2 := ed.ScrollY()
		if scroll2 <= scroll1 || scroll2 < wantEnd2-2 {
			t.Fatalf("batch 2 did not keep following bottom: scroll1=%v scroll2=%v wantEnd2=%v", scroll1, scroll2, wantEnd2)
		}
		state.Select(0, 8)
		tt.Frame()
		if state.SelectedSource() != "record A" {
			t.Fatalf("initial selection = %q, want record A", state.SelectedSource())
		}
		src.Set("record Z\n" + src.Peek())
		tt.Frame()
		if state.SelectedSource() != "record A" {
			t.Fatalf("prepended log line shifted selection to %q, want record A", state.SelectedSource())
		}
	})

	t.Run("CodeBlock-09", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state codeblock.State
		state.SetLineNumbers(true)
		var b strings.Builder
		for i := 1; i <= 10000; i++ {
			fmt.Fprintf(&b, "export const item%05d = \"value%05d\";\n", i, i)
		}
		large := b.String()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeblockexamples.CodeBlock09(&state, large)
			})
		}, 960, 640)
		defer tt.Close()

		if err := tt.Click("Jump to line 5,000"); err != nil {
			t.Fatalf("click jump: %v", err)
		}
		if state.Editor().ScrollY() <= 0 {
			t.Fatal("CodeBlock-09 did not scroll to line 5,000")
		}
	})

	t.Run("CodeBlock-10", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var state codeblock.State
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeblockexamples.CodeBlock10(&state, sampleGo)
			})
		}, 960, 640)
		defer tt.Close()
		if _, ok := tt.AccessByRole(ui.RoleTextField, "greet.go"); !ok {
			t.Fatal("missing CodeBlock-10 reader")
		}
	})

	t.Run("CodeBlock-11", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		var readers [3]codeblock.State
		for i := range readers {
			readers[i].SetWrap(true)
			readers[i].SetLineNumbers(true)
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				codeblockexamples.CodeBlock11(&readers, sampleGo)
			})
		}, 960, 900)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Collapse code"); err != nil {
			t.Fatalf("collapse first panel: %v", err)
		}
		if !readers[0].Collapsed() || readers[1].Collapsed() || readers[2].Collapsed() {
			t.Fatal("collapsing first panel affected independent comparison readers")
		}
	})
}
