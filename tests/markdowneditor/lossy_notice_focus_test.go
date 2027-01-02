package markdowneditor_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestLossyNoticeDismissHandsFocusToEditor(t *testing.T) {
	const raw = "<div>raw html</div>\n\nhello"

	for _, tc := range []struct {
		name     string
		key      ui.Key
		readOnly bool
	}{
		{name: "enter", key: ui.KeyEnter},
		{name: "space", key: ui.KeySpace},
		{name: "readonly-enter", key: ui.KeyEnter, readOnly: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st markdowneditor.State
			st.SetMarkdown(raw)
			var ctx *ui.Context
			tt := testkit.New(t, func() {
				ctx = ui.Current()
				ro := prop.False
				if tc.readOnly {
					ro = prop.True
				}
				markdowneditor.MarkdownEditor(&st, markdowneditor.Options{
					Label:    prop.Str("Draft"),
					ReadOnly: ro,
				})
			}, testkit.WithSize(840, 480), testkit.WithReduceMotion(true)).Tester
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			if _, ok := tt.AccessNamed("Dismiss notice"); !ok {
				t.Fatal("lossy notice dismiss button not rendered")
			}
			focus(t, tt, "Dismiss notice")
			if !tt.Focused("Dismiss notice") {
				t.Fatal("dismiss button did not receive focus")
			}

			tt.Key(0, tc.key)
			tt.Frame()
			tt.Frame()

			if _, ok := tt.AccessNamed("Dismiss notice"); ok {
				t.Fatal("dismiss button remained mounted after keyboard activation")
			}
			if !ctx.Root().FocusWithin() || !tt.Focused("Draft") {
				t.Fatalf("dismissing lossy notice via %s did not return focus to editor: rootFocusWithin=%v focused=%v",
					tc.name, ctx.Root().FocusWithin(), focusedNames(tt))
			}
			if got := st.Markdown(); got != raw {
				t.Fatalf("dismissing notice altered markdown: got %q want %q", got, raw)
			}
		})
	}
}

func TestLossyNoticeUnfocusedRemovalKeepsExternalFocus(t *testing.T) {
	var st markdowneditor.State
	st.SetMarkdown("<div>raw html</div>\n\nhello")
	var outside ui.Element

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Gap(8)).Children(func() {
			outside = ui.Button("Outside")
			markdowneditor.MarkdownEditor(&st, markdowneditor.Options{
				Label: prop.Str("Draft"),
			})
		})
	}, testkit.WithSize(840, 520), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	if _, ok := tt.AccessNamed("Dismiss notice"); !ok {
		t.Fatal("lossy notice dismiss button not rendered")
	}
	outside.Focus()
	tt.Frame()
	if !outside.Focused() {
		t.Fatal("outside button did not take focus")
	}

	st.SetMarkdown("plain text")
	tt.Frame()
	tt.Frame()

	if _, ok := tt.AccessNamed("Dismiss notice"); ok {
		t.Fatal("lossy notice remained mounted after plain markdown replacement")
	}
	if !outside.Focused() {
		t.Fatalf("unfocused lossy notice removal stole focus from outside button: focused=%v", focusedNames(tt))
	}
}

func TestLossyNoticeHeldEnterDoesNotMutateMarkdown(t *testing.T) {
	const raw = "<div>raw html</div>\n\nhello"
	var st markdowneditor.State
	st.SetMarkdown(raw)
	var ctx *ui.Context

	tt := testkit.New(t, func() {
		ctx = ui.Current()
		markdowneditor.MarkdownEditor(&st, markdowneditor.Options{
			Label: prop.Str("Draft"),
		})
	}, testkit.WithSize(840, 480), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	focus(t, tt, "Dismiss notice")
	tt.KeyPress(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()

	if _, ok := tt.AccessNamed("Dismiss notice"); ok {
		t.Fatal("dismiss button remained mounted after Enter press")
	}
	if !ctx.Root().FocusWithin() || !tt.Focused("Draft") {
		t.Fatalf("dismissing notice via Enter press did not focus editor: focused=%v", focusedNames(tt))
	}
	if got := st.Markdown(); got != raw {
		t.Fatalf("Enter press altered markdown: got %q want %q", got, raw)
	}

	tt.KeyRepeat(0, ui.KeyEnter)
	tt.Frame()
	if got := st.Markdown(); got != raw {
		t.Fatalf("inherited Enter repeat altered markdown: got %q want %q", got, raw)
	}
	if !tt.Focused("Draft") {
		t.Fatalf("editor lost focus on inherited Enter repeat: focused=%v", focusedNames(tt))
	}

	tt.KeyRelease(0, ui.KeyEnter)
	tt.Frame()

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := st.Markdown(); got == raw {
		t.Fatalf("fresh Enter after release did not edit markdown: still %q", got)
	}
}

func TestLossyNoticeClickPreservesExternalFocus(t *testing.T) {
	var st markdowneditor.State
	st.SetMarkdown("<div>raw html</div>\n\nhello")
	var outside ui.Element

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Gap(8)).Children(func() {
			outside = ui.Button("Outside")
			markdowneditor.MarkdownEditor(&st, markdowneditor.Options{
				Label: prop.Str("Draft"),
			})
		})
	}, testkit.WithSize(840, 520), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	outside.Focus()
	tt.Frame()
	if !outside.Focused() {
		t.Fatal("outside button did not take focus")
	}

	if err := tt.Click("Dismiss notice"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()

	if _, ok := tt.AccessNamed("Dismiss notice"); ok {
		t.Fatal("dismiss button remained mounted after click")
	}
	if !outside.Focused() {
		t.Fatalf("mouse click on Dismiss notice stole focus from Outside: focused=%v", focusedNames(tt))
	}
}
