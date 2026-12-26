package markdowneditor_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSaveDuringComposition(t *testing.T) {
	for _, mode := range []markdowneditor.Mode{markdowneditor.ModeRich, markdowneditor.ModeSource} {
		t.Run(string(mode), func(t *testing.T) {
			var s markdowneditor.State
			s.SetMode(mode)
			s.RestoreDraft("old", "abc")
			var saves []string
			tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{Label: prop.Str("Draft"), OnSave: func(md string) { saves = append(saves, md) }}, 940, 500)
			focus(t, tt, "Draft")
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Compose("zh", 2)
			tt.Frame()
			if !s.Composing() || !access(t, tt, "Save").Disabled {
				t.Error("save available during composition")
			}
			tt.Key(ui.Cmd, ui.KeyS)
			tt.ClickAt(access(t, tt, "Save").Bounds.Center())
			tt.Frame()
			if len(saves) != 0 {
				t.Fatalf("saved preedit %q", saves)
			}
			tt.Type("中")
			tt.Frame()
			tt.Key(ui.Cmd, ui.KeyS)
			if len(saves) != 1 || saves[0] != "中" {
				t.Fatalf("saved %q", saves)
			}
		})
	}
}

func TestRichCompositionTeardown(t *testing.T) {
	for _, change := range []string{"placeholder", "readonly", "unmount"} {
		t.Run(change, func(t *testing.T) {
			var s markdowneditor.State
			s.SetMarkdown("abc")
			show, ro, placeholder := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal("Write")
			tt := testkit.New(t, func() {
				ui.Show(show.Get, func() {
					markdowneditor.MarkdownEditor(&s, markdowneditor.Options{Label: prop.Str("Draft"), ReadOnly: ro.Get, Placeholder: placeholder.Get})
				})
			}, testkit.WithSize(940, 500)).Tester
			tt.Frame()
			focus(t, tt, "Draft")
			tt.Key(ui.Shift, ui.KeyRight)
			tt.Compose("zh", 2)
			tt.Frame()
			if !s.Composing() || s.Markdown() != "bc" {
				t.Fatal("missing selection replacement")
			}
			switch change {
			case "placeholder":
				placeholder.Set("New")
			case "readonly":
				ro.Set(true)
			case "unmount":
				show.Set(false)
			}
			tt.Frame()
			if s.Composing() || s.Markdown() != "zhbc" || !s.Dirty() {
				t.Fatalf("after teardown %q composing %t", s.Markdown(), s.Composing())
			}
			s.Undo()
			if s.Dirty() || s.Markdown() != "abc" {
				t.Fatalf("undo %q", s.Markdown())
			}
		})
	}
}

func TestDismissCancelsToolbarPress(t *testing.T) {
	for _, name := range []string{"Bold", "Source"} {
		t.Run(name, func(t *testing.T) {
			var s markdowneditor.State
			s.SetMarkdown("abc")
			tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{FormattingDefaultOpen: true}, 940, 500)
			s.Document().SetSelection(0, 1)
			tt.Frame()
			p := access(t, tt, name).Bounds.Center()
			tt.Press(p, 0)
			s.Dismiss()
			tt.Frame()
			tt.Release(p)
			tt.Frame()
			if s.Markdown() != "abc" || s.Mode() != markdowneditor.ModeRich || access(t, tt, "Bold").Checked {
				t.Fatalf("released stale press %s %q", s.Mode(), s.Markdown())
			}
		})
	}
}

func TestMixedListSelection(t *testing.T) {
	var s markdowneditor.State
	s.SetMarkdown("- first\n\nsecond")
	tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{FormattingDefaultOpen: true}, 940, 500)
	s.Document().SetSelection(0, s.Document().Text().Len())
	tt.Frame()
	if access(t, tt, "Bullet list").Checked {
		t.Error("mixed selection marked checked")
	}
	if err := tt.Click("Bullet list"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !access(t, tt, "Bullet list").Checked || !strings.Contains(s.Markdown(), "- second") {
		t.Fatalf("list state after toggle %q", s.Markdown())
	}
}

func TestNarrowHeaderAndFormatting(t *testing.T) {
	for _, w := range []float32{280, 240, 155, 120} {
		var s markdowneditor.State
		s.RestoreDraft("", "---\na: b\n---\nabc")
		saved := false
		tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{OnSave: func(string) { saved = true }, FormattingDefaultOpen: true}, w, 500)
		settleFrames(tt, 5)
		closeButton := access(t, tt, "Close formatting controls").Bounds
		if closeButton.W < 24 || closeButton.X < 0 || closeButton.X+closeButton.W > w {
			t.Errorf("width %.0f close %+v", w, closeButton)
		}
		tt.ClickAt(closeButton.Center())
		tt.Frame()
		if s.FormattingOpen() {
			t.Errorf("width %.0f close missed", w)
		}
		if w >= 240 {
			yaml := access(t, tt, "YAML frontmatter · 3 lines").Bounds
			save := access(t, tt, "Save").Bounds
			tt.ClickAt(yaml.Center())
			tt.Frame()
			if yaml.X+yaml.W > save.X || saved || s.Mode() != markdowneditor.ModeSource {
				t.Errorf("width %.0f yaml %+v save %+v saved %t", w, yaml, save, saved)
			}
		}
	}
}

func TestSlashKeyboardDispatch(t *testing.T) {
	for _, query := range []string{"ordered", "zzz"} {
		var s markdowneditor.State
		s.SetMarkdown("first\n\nsecond")
		tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{Label: prop.Str("Draft")}, 940, 500)
		focus(t, tt, "Draft")
		s.Document().SetSelection(6, 6)
		tt.Type("/" + query)
		tt.Frame()
		if query == "ordered" {
			tt.Key(0, ui.KeyEnter)
			tt.Type("x")
			if !strings.Contains(s.Markdown(), "1. x") {
				t.Errorf("ordered result %q", s.Markdown())
			}
		} else {
			_, before := s.Document().Selection()
			tt.Key(0, ui.KeyUp)
			if _, after := s.Document().Selection(); after >= before {
				t.Error("empty menu consumed up")
			}
		}
	}
}

func TestOverlayScrollDismissal(t *testing.T) {
	for _, name := range []string{"Heading 1", "Link URL"} {
		t.Run(name, func(t *testing.T) {
			var s markdowneditor.State
			s.SetMarkdown(strings.Repeat("line\n\n", 80))
			tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{Label: prop.Str("Draft")}, 940, 500)
			focus(t, tt, "Draft")
			if name == "Heading 1" {
				tt.Type("/")
			} else {
				tt.Key(ui.Cmd, ui.KeyK)
			}
			settleFrames(tt, 8)
			access(t, tt, name)
			r := access(t, tt, "Draft").Bounds
			tt.Scroll(ui.Point{X: r.X + r.W - 40, Y: r.Y + 100}, 0, 500)
			for range 8 {
				tt.Frame()
			}
			if _, ok := tt.AccessNamed(name); ok {
				t.Fatal("popup remains accessible offscreen")
			}
		})
	}
}

func TestHideToolbarRetainsExplicitFormatting(t *testing.T) {
	var s markdowneditor.State
	s.SetFormattingOpen(true)
	tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{HideToolbar: true}, 940, 500)
	access(t, tt, "Bold")
}

func TestHigherHeadingLabel(t *testing.T) {
	var s markdowneditor.State
	s.SetMarkdown("#### title")
	tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{FormattingDefaultOpen: true}, 940, 500)
	access(t, tt, "H4")
}

func TestSourceMetricsCoalescedDuringTyping(t *testing.T) {
	var s markdowneditor.State
	s.SetMode(markdowneditor.ModeSource)
	s.SetMarkdown(strings.Repeat("a b\n", 32768))
	tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{Label: prop.Str("Draft")}, 940, 500)
	focus(t, tt, "Draft")
	tt.Type("x")
	tt.Frame()
	if !tt.HasText("Source · 65,536 words · 131,071 chars") {
		t.Errorf("unexpected early refresh %v", tt.Texts())
	}
	tt.Type("y")
	tt.Frame()
	if s.CharCount() != 131073 {
		t.Fatal("public count stale")
	}
	for range 16 {
		tt.Frame()
	}
	if !tt.HasText("Source · 65,536 words · 131,073 chars") {
		t.Errorf("stale count %v", tt.Texts())
	}
}
