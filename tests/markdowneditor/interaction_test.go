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
			var committed []string
			show, ro, placeholder := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal("Write")
			tt := testkit.New(t, func() {
				ui.Show(show.Get, func() {
					markdowneditor.MarkdownEditor(&s, markdowneditor.Options{Label: prop.Str("Draft"), ReadOnly: ro.Get, Placeholder: placeholder.Get, OnChange: func(md string) {
						if !s.Composing() {
							committed = append(committed, md)
						}
					}})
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
			if change != "placeholder" {
				if s.Composing() || s.Markdown() != "abc" || s.Dirty() || s.CanUndo() || len(committed) != 0 {
					t.Fatalf("retired draft %q composing %t changes %q", s.Markdown(), s.Composing(), committed)
				}
				show.Set(true)
				tt.Frame()
				if a, b := s.Document().Selection(); a != 0 || b != 1 || s.Markdown() != "abc" || len(committed) != 0 {
					t.Fatalf("remounted draft %q selection %d:%d changes %q", s.Markdown(), a, b, committed)
				}
				return
			}
			if s.Composing() || s.Markdown() != "zhbc" || !s.Dirty() {
				t.Fatalf("after teardown %q composing %t", s.Markdown(), s.Composing())
			}
			tt.Frame()
			if len(committed) != 1 || committed[0] != "zhbc" {
				t.Errorf("committed changes %q", committed)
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
	for _, query := range []string{"ordered", "ord", "order", "zzz"} {
		var s markdowneditor.State
		s.SetMarkdown("first\n\nsecond")
		tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{Label: prop.Str("Draft")}, 940, 500)
		focus(t, tt, "Draft")
		s.Document().SetSelection(6, 6)
		tt.Type("/" + query)
		tt.Frame()
		if query != "zzz" {
			tt.Key(0, ui.KeyEnter)
			tt.Type("x")
			if s.Markdown() != "first\n\n1. xsecond" {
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

func TestMetricsPauseAndDismiss(t *testing.T) {
	for _, reason := range []string{"dismiss", "hidden", "inactive"} {
		t.Run(reason, func(t *testing.T) {
			var s markdowneditor.State
			s.SetMode(markdowneditor.ModeSource)
			s.SetMarkdown(strings.Repeat("a b\n", 32768))
			tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{Label: prop.Str("Draft")}, 940, 500)
			focus(t, tt, "Draft")
			tt.Type("x")
			if tt.Timers() == 0 {
				t.Fatal("no pending metrics refresh")
			}
			switch reason {
			case "dismiss":
				s.Dismiss()
				tt.Frame()
			case "hidden":
				tt.SetWindowHidden(true)
			case "inactive":
				tt.SetWindowActive(false)
			}
			if tt.Timers() != 0 {
				t.Errorf("pending timers %d", tt.Timers())
			}
			tt.SetWindowHidden(false)
			tt.SetWindowActive(true)
			tt.Frame()
			if !tt.HasText("Source · 65,536 words · 131,072 chars") {
				t.Error("counts stale on resume")
			}
		})
	}
}

func TestShortEditsNeedNoTimer(t *testing.T) {
	var s markdowneditor.State
	s.SetMarkdown("abc")
	tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{}, 940, 500)
	s.Document().InsertText("x")
	s.Document().InsertText("y")
	if tt.Timers() != 0 {
		t.Errorf("pending timers %d", tt.Timers())
	}
	tt.Frame()
	if !tt.HasText("1 words · 5 chars") {
		t.Errorf("counts not refreshed %v", tt.Texts())
	}
}

func TestMixedHeadingLabel(t *testing.T) {
	var s markdowneditor.State
	s.SetMarkdown("# Heading\n\nbody")
	tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{FormattingDefaultOpen: true}, 940, 500)
	s.Document().SetSelection(0, s.Document().Text().Len())
	tt.Frame()
	access(t, tt, "Text style")
}

func TestRichCompositionRebuildNotificationOwner(t *testing.T) {
	for _, action := range []string{"commit", "load", "source"} {
		var s markdowneditor.State
		s.SetMarkdown("abc")
		placeholder := ui.NewSignal("Write")
		var changes []string
		tt := testkit.New(t, func() {
			markdowneditor.MarkdownEditor(&s, markdowneditor.Options{Label: prop.Str("Draft"), Placeholder: placeholder.Get, OnChange: func(md string) {
				changes = append(changes, md)
				s.SetMarkdown("received")
			}})
		}).Tester
		tt.Frame()
		focus(t, tt, "Draft")
		tt.Compose("zh", 2)
		placeholder.Set("New")
		switch action {
		case "load":
			s.SetMarkdown("new")
		case "source":
			s.SetMode(markdowneditor.ModeSource)
		}
		tt.Frame()
		tt.Frame()
		if action == "source" {
			if len(changes) != 0 || s.Markdown() != "zhabc" {
				t.Fatalf("source callback %v text %q", changes, s.Markdown())
			}
		} else if action == "load" {
			if len(changes) != 0 || s.Markdown() != "new" {
				t.Fatalf("stale callback %v, text %q", changes, s.Markdown())
			}
		} else if len(changes) != 1 || changes[0] != "zhabc" || s.Markdown() != "received" {
			t.Fatalf("unexpected changes %v, text %q", changes, s.Markdown())
		}
		if writes := tt.OwnedWrites(); len(writes) > 0 {
			t.Fatalf("unexpected owned writes %v", writes)
		}
	}
}

func TestSlashHoverEnter(t *testing.T) {
	var s markdowneditor.State
	s.SetMarkdown("")
	tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{Label: prop.Str("Draft")}, 940, 650)
	focus(t, tt, "Draft")
	tt.Type("/")
	settleFrames(tt, 8)
	tt.MoveTo(access(t, tt, "Code block").Bounds.Center())
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Type("x")
	if !strings.Contains(s.Markdown(), "```") {
		t.Fatalf("hovered code block, got %q", s.Markdown())
	}
}

func TestReadOnlyUnsaved(t *testing.T) {
	var s markdowneditor.State
	s.RestoreDraft("a", "b")
	tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{ReadOnly: func() bool { return true }}, 940, 500)
	if !tt.HasText("Unsaved") || !tt.HasText("Read-only") {
		t.Fatalf("status %v", tt.Texts())
	}
}

func TestSlashWheelSelection(t *testing.T) {
	for _, keyboard := range []bool{false, true} {
		var s markdowneditor.State
		s.SetMarkdown(strings.Repeat("line\n\n", 16) + "end")
		tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{Label: prop.Str("Draft")}, 940, 290)
		focus(t, tt, "Draft")
		tt.Key(ui.Cmd, ui.KeyEnd)
		tt.Key(0, ui.KeyEnter)
		tt.Type("/")
		settleFrames(tt, 8)
		menu, ok := tt.AccessByRole(ui.RoleMenu, "Insert block")
		if !ok {
			t.Fatalf("no menu in %v", tt.Texts())
		}
		point := menu.Bounds.Center()
		tt.Scroll(point, 0, 350)
		settleFrames(tt, 8)
		code := access(t, tt, "Code block").Bounds.Center()
		tt.Scroll(point, 0, -350)
		settleFrames(tt, 8)
		tt.MoveTo(code)
		tt.Frame()
		tt.Scroll(code, 0, 350)
		settleFrames(tt, 8)
		if got := access(t, tt, "Code block").Bounds.Center(); got != code {
			t.Fatalf("code moved from %v to %v", code, got)
		}
		want := "```"
		if keyboard {
			tt.Key(0, ui.KeyUp)
			settleFrames(tt, 4)
			want = "> "
		}
		tt.Key(0, ui.KeyEnter)
		tt.Type("x")
		if !strings.Contains(s.Markdown(), want) {
			t.Errorf("menu %v, pointer %v, keyboard %t: %q", menu.Bounds, code, keyboard, s.Markdown())
		}
	}
}

func TestSlashOpensUnderStationaryPointer(t *testing.T) {
	var s markdowneditor.State
	s.SetMarkdown("")
	tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{Label: prop.Str("Draft")}, 940, 650)
	focus(t, tt, "Draft")
	tt.Type("/")
	settleFrames(tt, 8)
	point := access(t, tt, "Code block").Bounds.Center()
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyBackspace)
	settleFrames(tt, 8)
	tt.MoveTo(point)
	tt.Type("/")
	settleFrames(tt, 8)
	tt.Key(0, ui.KeyEnter)
	tt.Type("x")
	if got := s.Markdown(); got != "# x" {
		t.Fatalf("default command produced %q", got)
	}
}

func TestReadOnlyKeepsReadingPosition(t *testing.T) {
	var s markdowneditor.State
	s.SetMarkdown(strings.Repeat("line\n\n", 40))
	placeholder := ui.NewSignal("empty")
	readOnly := ui.NewSignal(false)
	tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{Label: prop.Str("Draft"), ReadOnly: readOnly.Get, Placeholder: placeholder.Get}, 940, 500)
	tt.Scroll(access(t, tt, "Draft").Bounds.Center(), 0, 350)
	settleFrames(tt, 8)
	doc := s.Document()
	first := doc.VisibleParagraphs()[0].Index
	if first < 3 {
		t.Fatal("did not scroll")
	}
	readOnly.Set(true)
	settleFrames(tt, 8)
	if got := doc.VisibleParagraphs()[0].Index; got < first-1 || got > first+1 {
		t.Fatalf("first paragraph changed from %d to %d", first, got)
	}
	placeholder.Set("new placeholder")
	settleFrames(tt, 8)
	if got := doc.VisibleParagraphs()[0].Index; got < first-1 || got > first+1 {
		t.Fatalf("placeholder change scrolled from %d to %d", first, got)
	}
}

func TestStationaryPointerKeepsSlashKeyboardChoice(t *testing.T) {
	for _, filter := range []bool{false, true} {
		var s markdowneditor.State
		s.SetMarkdown("")
		tt := mountEditor(t, theme.AppearanceLight, &s, markdowneditor.Options{Label: prop.Str("Draft")}, 940, 650)
		focus(t, tt, "Draft")
		tt.Type("/")
		settleFrames(tt, 8)
		want := "# x"
		if filter {
			tt.MoveTo(access(t, tt, "Heading 3").Bounds.Center())
			tt.Frame()
			tt.Type("list")
			want = "- x"
		} else {
			point := access(t, tt, "Code block").Bounds.Center()
			tt.Key(0, ui.KeyEscape)
			tt.Key(0, ui.KeyBackspace)
			settleFrames(tt, 8)
			tt.MoveTo(point)
			tt.Type("/")
			settleFrames(tt, 8)
			tt.HoldModifiers(ui.Shift)
			tt.HoldModifiers(0)
		}
		settleFrames(tt, 8)
		tt.Key(0, ui.KeyEnter)
		tt.Type("x")
		if got := s.Markdown(); got != want {
			t.Errorf("filter %v: got %q, want %q", filter, got, want)
		}
	}
}
