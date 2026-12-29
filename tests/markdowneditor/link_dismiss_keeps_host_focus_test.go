package markdowneditor_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	md "github.com/mira-lake/mila-ui/ui/markdowneditor"
)

func TestLinkDismissKeepsHostFocus(t *testing.T) {
	var st md.State
	st.SetMarkdown("abc")

	var root, button ui.Element
	moved := false

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			button = ui.Button("Outside")

			root = md.MarkdownEditor(&st, md.Options{
				Height: 380,
			})

			root.OnPointer(func(e ui.PointerEvent) {
				if e.Kind == ui.PointerPress {
					button.Focus()
					moved = button.Focused()
				}
			})
		})
	}, testkit.WithSize(920, 500),
		testkit.WithReduceMotion(true)).Tester

	tt.SetLocale("en")
	tt.Frame()

	if err := tt.Focus("Markdown editor"); err != nil {
		t.Fatal(err)
	}

	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	tt.Frame()

	if !tt.HasText("Insert link") {
		t.Fatal("no popover")
	}

	b := root.Bounds()
	tt.ClickAt(ui.Point{
		X: b.Center().X,
		Y: b.Y + b.H - 12,
	})

	tt.Frame()
	tt.Frame()
	tt.Type("x")

	if !moved || tt.HasText("Insert link") ||
		!button.Focused() || st.Markdown() != "abc" {
		t.Fatalf("moved=%t focused=%t md=%q",
			moved, button.Focused(), st.Markdown())
	}
}
