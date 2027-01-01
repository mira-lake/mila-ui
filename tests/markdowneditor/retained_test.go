package markdowneditor_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func access(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessNamed(name)
	if !ok {
		t.Fatalf("missing %q in %v", name, tt.Texts())
	}
	return info
}

func focus(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Focus(name); err != nil {
		t.Fatal(err)
	}
	if !access(t, tt, name).Focused {
		t.Fatalf("expected focus on %q, got %v", name, focusedNames(tt))
	}
}

func TestDirtyPublishesOncePerHostOperation(t *testing.T) {
	var state markdowneditor.State
	reads := 0
	testkit.New(t, func() {
		ui.Watch(func() bool {
			reads++
			return state.Dirty()
		}, func(bool, bool) {})
	})
	check := func(dirty bool) {
		t.Helper()
		if reads != 1 || state.Dirty() != dirty {
			t.Errorf("dirty read %d times, got %t, want %t", reads, state.Dirty(), dirty)
		}
		reads = 0
	}
	reads = 0
	state.RestoreDraft("old", "draft")
	check(true)
	state.MarkSaved()
	check(false)
	state.SetMarkdown("new")
	check(false)
}

func TestSnapshotAndHistorySurviveSaveAndRoundTrip(t *testing.T) {
	const prefix = "---\r\ntitle: Book\r\n---\r\n"
	const raw = prefix + "\r\nTitle\n\n| A | B |\r\n|---|---|\r\n| 1 | 2 |\r\n\r\n```go file=main.go\nalpha\n```\n```js\nbeta\n```\n"
	var state markdowneditor.State
	state.SetMarkdown(raw)
	doc := state.Document()
	fenceIDs := func() map[string]string {
		t.Helper()
		ids := map[string]string{}
		for _, p := range doc.Text().Paragraphs() {
			if p.Style.CodeBlock {
				ids[p.Style.CodeInfo] = p.Style.ID
			}
		}
		return ids
	}
	before := fenceIDs()
	if before["go file=main.go"] == "" || before["js"] == "" || before["js"] == before["go file=main.go"] {
		t.Fatalf("missing distinct fence IDs: %v", before)
	}
	doc.SetSelection(0, 5)
	doc.ToggleBold()
	edited := state.Markdown()
	if !strings.HasPrefix(edited, prefix) || !strings.Contains(edited, "```go file=main.go") || !strings.Contains(edited, "```js") || !state.Info().HasTables {
		t.Fatalf("structural data lost on rich edit: %q", edited)
	}
	state.MarkSaved()
	state.SetMode(markdowneditor.ModeSource)
	src := state.SourceState()
	src.Select(0, 0)
	src.Insert("!")
	if state.Markdown() != "!"+edited {
		t.Fatalf("source insertion rewrote line endings: %q", state.Markdown())
	}
	state.Undo()
	if state.Markdown() != edited || state.Dirty() {
		t.Fatalf("source undo did not restore saved bytes: %q", state.Markdown())
	}
	state.SetMode(markdowneditor.ModeRich)
	after := fenceIDs()
	if state.Document() != doc || after["go file=main.go"] != before["go file=main.go"] || after["js"] != before["js"] || !state.CanUndo() {
		t.Fatalf("lost history or paragraph identity on round trip: %v => %v", before, after)
	}
	state.Undo()
	if state.Markdown() != raw || !state.Dirty() {
		t.Fatalf("undo past save lost original bytes: %q", state.Markdown())
	}
	state.Redo()
	if state.Markdown() != edited || state.Dirty() {
		t.Fatal("redo did not restore the saved checkpoint")
	}
}

func TestLivePresentationKeepsNativeSelectionAndComposition(t *testing.T) {
	for _, mode := range []markdowneditor.Mode{markdowneditor.ModeRich, markdowneditor.ModeSource} {
		t.Run(string(mode), func(t *testing.T) {
			var state markdowneditor.State
			state.SetMode(mode)
			state.SetMarkdown("abc")
			label := ui.NewSignal("Draft")
			autoSave := ui.NewSignal(false)
			h := testkit.New(t, func() {
				markdowneditor.MarkdownEditor(&state, markdowneditor.Options{
					Label: label.Get, AutoSave: autoSave.Get,
				})
			}, testkit.WithSize(940, 500), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.Frame()
			focus(t, tt, "Draft")
			tt.Key(0, ui.KeyRight)
			tt.Key(ui.Shift, ui.KeyRight)
			client := tt.TextInputState().Client
			if client == nil {
				t.Fatal("missing input client")
			}
			selection := client.Selection()
			label.Set("Notes")
			autoSave.Set(true)
			h.SetMode(theme.AppearanceDark)
			tt.Frame()
			if !access(t, tt, "Notes").Focused || tt.TextInputState().Client != client || client.Selection() != selection {
				t.Fatalf("presentation changed selection or focus: %v -> %v", selection, client.Selection())
			}
			tt.Key(0, ui.KeyRight)
			tt.Compose("zh", 2)
			if _, ok := client.MarkedRange(); !ok || !state.Composing() {
				t.Fatal("composition did not start")
			}
			autoSave.Set(false)
			h.SetMode(theme.AppearanceBlack)
			state.SetFormattingOpen(true)
			tt.Frame()
			if _, ok := client.MarkedRange(); !ok || !state.Composing() || tt.TextInputState().Client != client {
				t.Fatal("lost active composition on presentation change")
			}
			tt.Type("中")
			if got := state.Markdown(); got != "ab中c" || state.Composing() {
				t.Fatalf("commit got %q", got)
			}
			tt.Key(ui.Cmd, ui.KeyZ)
			if state.Markdown() != "abc" || state.Dirty() {
				t.Fatalf("one undo didn't reverse the composition: %q", state.Markdown())
			}
			tt.Compose("yu", 2)
			if mode == markdowneditor.ModeRich {
				state.SetMode(markdowneditor.ModeSource)
			} else {
				state.SetMode(markdowneditor.ModeRich)
			}
			tt.Frame()
			committed := state.Markdown()
			tt.Type("late")
			if active, _ := tt.TextInputActive(); active || state.Composing() || state.Markdown() != committed {
				t.Fatalf("focus or composition crossed mode switch: %q -> %q", committed, state.Markdown())
			}
		})
	}
}

func TestReloadAndReentrantChangeIsolateDocuments(t *testing.T) {
	for _, mode := range []markdowneditor.Mode{markdowneditor.ModeRich, markdowneditor.ModeSource} {
		t.Run(string(mode), func(t *testing.T) {
			var state markdowneditor.State
			state.SetMode(mode)
			state.SetMarkdown("old")
			retired := state.Document()
			oldBuffer := state.SourceState().Buffer
			var changes []string
			tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{Label: prop.Str("Document"), OnChange: func(text string) {
				changes = append(changes, text)
				state.SetMarkdown("next")
			}}, 940, 500)
			focus(t, tt, "Document")
			state.SetMarkdown("new")
			tt.Frame()
			if mode == markdowneditor.ModeSource && (state.SourceState().Buffer == oldBuffer || oldBuffer.Version() != state.SourceState().Buffer.Version()) {
				t.Fatal("expected distinct buffers at the same version")
			}
			retired.InsertText("stale")
			tt.Type("late")
			tt.Frame()
			if state.Document() == retired || state.Markdown() != "new" || state.Dirty() || state.CanUndo() || len(changes) != 0 || access(t, tt, "Document").Focused {
				t.Fatalf("stale document survived reload: %q, changes %v", state.Markdown(), changes)
			}
			focus(t, tt, "Document")
			tt.Type("!")
			tt.Frame()
			if len(changes) != 1 || changes[0] != "!new" || state.Markdown() != "next" || state.Dirty() || state.CanUndo() {
				t.Fatalf("reentrant reload got %q, changes %v", state.Markdown(), changes)
			}
		})
	}
}

func TestMountedSourceReflectsProgrammaticRichEdits(t *testing.T) {
	var state markdowneditor.State
	state.SetMode(markdowneditor.ModeSource)
	state.SetMarkdown("first")
	changes := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.Text(func() string {
				if state.Dirty() {
					return "Modified draft"
				}
				return "Clean draft"
			})
			markdowneditor.MarkdownEditor(&state, markdowneditor.Options{Label: prop.Str("Document"), OnChange: func(string) { changes++ }})
		})
	}, testkit.WithSize(940, 500), testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	focus(t, tt, "Document")
	doc := state.Document()
	doc.InsertText("X")
	tt.Type("late")
	tt.Frame()
	if !tt.HasText("Modified draft") || state.Markdown() != "Xfirst" || changes != 0 {
		t.Fatalf("host edit was lost or echoed: %q, %v, changes %d", state.Markdown(), tt.Texts(), changes)
	}
	focus(t, tt, "Document")
	tt.Type("Y")
	doc.InsertText("stale")
	tt.Frame()
	if got := state.Markdown(); got != "YXfirst" || changes != 1 {
		t.Fatalf("active source overwritten: %q, changes %d", got, changes)
	}
	state.SetMode(markdowneditor.ModeRich)
	tt.Frame()
	if state.Document().Text().PlainText() != "YXfirst" {
		t.Fatal("source did not reach rich view")
	}
}

func TestPressOwnerAcrossButtonsAndDocumentReplacement(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("word")
	var saves, changes int
	tt := mountEditor(t, theme.AppearanceDark, &state, markdowneditor.Options{
		FormattingDefaultOpen: true, OnSave: func(string) { saves++ }, OnChange: func(string) { changes++ },
	}, 960, 540)
	state.Document().InsertText("x")
	state.Document().SetSelection(1, 5)
	tt.Frame()
	takeover := func(a, b string, button int) {
		t.Helper()
		first := access(t, tt, a).Bounds.Center()
		second := access(t, tt, b).Bounds.Center()
		tt.Press(first, 0)
		tt.PressButton(second, button, 1)
		tt.Release(second)
		tt.ReleaseButton(second, button)
	}
	for _, button := range []int{1, 2} {
		takeover("Save", "Undo", button)
		takeover("Undo", "Save", button)
		takeover("Bold", "Italic", button)
		if state.Markdown() != "xword" || saves != 0 || changes != 0 {
			t.Fatalf("button %d takeover activated a control: %q, saves %d, changes %d", button, state.Markdown(), saves, changes)
		}
	}
	save := access(t, tt, "Save").Bounds.Center()
	tt.Press(save, 0)
	state.SetMarkdown("second")
	state.Document().InsertText("y")
	tt.Release(save)
	focus(t, tt, "Save")
	tt.KeyPress(0, ui.KeySpace)
	state.SetMarkdown("third")
	state.Document().InsertText("z")
	tt.KeyRelease(0, ui.KeySpace)
	if saves != 0 {
		t.Fatal("held action crossed document replacement")
	}
	focus(t, tt, "Save")
	tt.KeyPress(0, ui.KeySpace)
	tt.KeyRelease(0, ui.KeySpace)
	if saves != 1 {
		t.Fatalf("fresh save did not activate once, saves %d", saves)
	}

	focus(t, tt, "Markdown editor")
	state.Document().SetSelection(0, 1)
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("https://example.test")
	tt.Frame()
	for _, button := range []int{1, 2} {
		takeover("Cancel", "Apply", button)
		if !tt.HasText("Insert link") || changes != 0 {
			t.Fatalf("button %d takeover committed or dismissed the link", button)
		}
	}
	tt.Key(0, ui.KeyEscape)
	state.Document().SetSelection(0, 0)
	tt.Type("/")
	tt.Frame()
	for _, button := range []int{1, 2} {
		takeover("Heading 1", "Heading 2", button)
		if !tt.HasText("Insert block") || changes != 1 {
			t.Fatalf("button %d takeover applied a command: %q, changes %d", button, state.Markdown(), changes)
		}
	}
}

func TestWindowAndCloseRetireOverlaysAndInput(t *testing.T) {
	for _, scenario := range []string{"link", "slash", "heading", "source", "preview"} {
		t.Run(scenario, func(t *testing.T) {
			var state markdowneditor.State
			state.SetMarkdown("---\ntitle: Book\n---\n# Test")
			if scenario == "source" {
				state.SetMode(markdowneditor.ModeSource)
			}
			tt := mountEditor(t, theme.AppearanceDark, &state, markdowneditor.Options{FormattingDefaultOpen: true, Label: prop.Str("Document")}, 960, 540)
			for _, reason := range []string{"close", "deactivate", "hide"} {
				focus(t, tt, "Document")
				switch scenario {
				case "link":
					tt.Key(ui.Cmd, ui.KeyK)
					tt.Frame()
					if !access(t, tt, "Link URL").Focused {
						t.Fatal("link field did not take focus")
					}
					tt.Compose("zh", 2)
				case "slash":
					state.Document().SetSelection(0, 0)
					tt.Type("/")
					tt.Frame()
					if !tt.HasText("Insert block") {
						t.Fatal("slash menu missing")
					}
				case "heading":
					if err := tt.Click("H1"); err != nil {
						t.Fatal(err)
					}
					tt.Frame()
					menu, ok := tt.AccessByRole(ui.RoleMenu, "H1")
					if !ok {
						t.Fatal("heading menu missing")
					}
					tt.MoveTo(menu.Bounds.Center())
				case "source":
					tt.Compose("zh", 2)
				case "preview":
					tt.MoveTo(access(t, tt, "YAML frontmatter · 3 lines").Bounds.Center())
					tt.Frame()
					if tt.Timers() == 0 {
						t.Fatal("missing preview timer")
					}
				}
				switch reason {
				case "close":
					state.Dismiss()
					state.Dismiss()
					tt.Frame()
				case "deactivate":
					tt.SetWindowActive(false)
				case "hide":
					tt.SetWindowHidden(true)
				}
				if tt.Timers() != 0 {
					d, _ := tt.NextTimer()
					t.Fatalf("%s left %d timers running, next %v, focus %v", reason, tt.Timers(), d, focusedNames(tt))
				}
				tt.SetWindowHidden(false)
				tt.SetWindowActive(true)
				settleFrames(tt, 10)
				_, menu := tt.AccessByRole(ui.RoleMenu, "H1")
				if active, _ := tt.TextInputActive(); active || tt.HasText("Insert link") || tt.HasText("Insert block") || menu || tt.FrameRequested() || tt.Timers() != 0 {
					t.Fatalf("%s revived input or overlays, focus %v timers %d frames %v texts %v", reason, focusedNames(tt), tt.Timers(), tt.FrameRequested(), tt.Texts())
				}
				tt.MoveTo(ui.Point{X: 2, Y: 2})
			}
		})
	}
}

func TestDisabledAcrossOverlayAndEditor(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("word")
	ancestor, chain := ui.NewSignal(false), ui.NewSignal(false)
	changes := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Pose(s.Transform{X: 14, Y: 8})).Disabled(ancestor).Children(func() {
			markdowneditor.MarkdownEditor(&state, markdowneditor.Options{OnChange: func(string) { changes++ }}).Disabled(chain)
		})
	}, testkit.WithSize(960, 540), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	for i, gate := range []*ui.Signal[bool]{ancestor, chain} {
		focus(t, tt, "Markdown editor")
		state.Document().SetSelection(0, 4)
		tt.Key(ui.Cmd, ui.KeyK)
		tt.Type("https://example.test")
		tt.Frame()
		pt := access(t, tt, "Apply").Bounds.Center()
		tt.Press(pt, 0)
		gate.Set(true)
		tt.Release(pt)
		tt.Type("late")
		tt.Frame()
		if state.Markdown() != "word" || changes != 0 || tt.HasText("Insert link") || !access(t, tt, "Markdown editor").Disabled {
			t.Fatalf("gate %d allowed a stale action: %q, changes %d, %v", i, state.Markdown(), changes, tt.Texts())
		}
		gate.Set(false)
		tt.Frame()
	}
	ancestor.Set(true)
	chain.Set(true)
	tt.Frame()
	chain.Set(false)
	tt.Frame()
	if !access(t, tt, "Markdown editor").Disabled {
		t.Fatal("chained enable overrode ancestor disable")
	}
	ancestor.Set(false)
	tt.Frame()
	focus(t, tt, "Markdown editor")
	state.Document().SetSelection(0, 0)
	tt.Type("/")
	tt.Frame()
	menu, ok := tt.AccessByRole(ui.RoleMenu, "Insert block")
	r, caretOK := state.Document().CaretRect()
	b := access(t, tt, "Markdown editor").Bounds
	if !ok || !caretOK || menu.Bounds.X < b.X+r.X-2 || menu.Bounds.X > b.X+r.X+2 || menu.Bounds.Y < b.Y+r.Y {
		t.Fatalf("translated menu detached from caret: menu %+v, text %+v, caret %+v", menu.Bounds, b, r)
	}
	ancestor.Set(true)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if state.Markdown() != "/word" || changes != 1 || tt.HasText("Insert block") {
		t.Fatalf("disabled command applied: %q, changes %d", state.Markdown(), changes)
	}
}

func TestReadOnlyLinksUseOwnerAndURLPolicy(t *testing.T) {
	const url = "https://example.test/guide"
	for _, kind := range []string{"callback", "default", "unsafe"} {
		t.Run(kind, func(t *testing.T) {
			var state markdowneditor.State
			if kind == "unsafe" {
				state.SetMarkdown("[guide](javascript:bad)")
			} else {
				state.SetMarkdown("[guide](" + url + ")")
			}
			var opened []string
			opts := markdowneditor.Options{ReadOnly: prop.True}
			if kind == "callback" {
				opts.OnLink = func(u string) { opened = append(opened, u) }
			}
			tt := mountEditor(t, theme.AppearanceBlack, &state, opts, 900, 500)
			b := access(t, tt, "Markdown editor").Bounds
			pt := ui.Point{X: b.X + 7, Y: b.Y + 10}
			for _, button := range []int{1, 2} {
				tt.Press(pt, 0)
				tt.PressButton(pt, button, 1)
				tt.Release(pt)
				tt.ReleaseButton(pt, button)
			}
			tt.Press(pt, 0)
			state.Dismiss()
			tt.Release(pt)
			if len(opened) != 0 || len(tt.OpenedURLs()) != 0 {
				t.Fatal("canceled press opened a URL")
			}
			tt.ClickAt(pt)
			switch kind {
			case "callback":
				if len(opened) != 1 || opened[0] != url || len(tt.OpenedURLs()) != 0 {
					t.Fatalf("callback opened %v, system %v", opened, tt.OpenedURLs())
				}
			case "default":
				if urls := tt.OpenedURLs(); len(urls) != 1 || urls[0] != url {
					t.Fatalf("system opened %v", urls)
				}
			case "unsafe":
				if len(tt.OpenedURLs()) != 0 {
					t.Fatal("unsafe URL reached host")
				}
			}
		})
	}
}

func TestHostSwitchesAndReentrantSave(t *testing.T) {
	var first, second markdowneditor.State
	first.SetMarkdown("")
	second.SetMarkdown("next")
	active := ui.NewSignal(&first)
	visible := ui.NewSignal(true)
	var saved []string
	var modes []markdowneditor.Mode
	tt := testkit.New(t, func() {
		ui.Show(visible, func() {
			ui.DynamicOn(active.Get, func(state *markdowneditor.State) {
				markdowneditor.MarkdownEditor(state, markdowneditor.Options{
					Label: prop.Str("Notes"), OnSave: func(md string) { saved = append(saved, md); state.MarkSaved() },
					OnModeChange: func(mode markdowneditor.Mode) { modes = append(modes, mode); state.SetMode(markdowneditor.ModeRich) },
				})
			})
		})
	}, testkit.WithSize(960, 520), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	focus(t, tt, "Notes")
	tt.Type("/")
	tt.Frame()
	if !tt.HasText("Insert block") {
		t.Fatal("command menu did not appear")
	}
	tt.Key(ui.Cmd, ui.KeyS)
	if first.Dirty() || len(saved) != 1 || saved[0] != "/" {
		t.Fatalf("save did not reach host with active command: %v", saved)
	}
	// DynamicOn carries focus by position. Retire the editor before swapping owners.
	first.Dismiss()
	active.Set(&second)
	tt.Frame()
	tt.Type("late")
	if second.Markdown() != "next" || tt.HasText("Insert block") {
		t.Fatalf("switch retained prior client: %q", second.Markdown())
	}
	active.Set(&first)
	tt.Frame()
	if tt.HasText("Insert block") {
		t.Fatal("ordinary remount reopened retired commands")
	}
	if err := tt.Click("Source"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(modes) != 1 || modes[0] != markdowneditor.ModeSource || first.Mode() != markdowneditor.ModeRich || !access(t, tt, "Rich").Checked {
		t.Fatalf("host mode override did not settle: %v, %q", modes, first.Mode())
	}
	focus(t, tt, "Notes")
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Compose("ime", 3)
	visible.Set(false)
	tt.Frame()
	if tt.Timers() != 0 || tt.HasText("Insert link") {
		t.Fatalf("unmount kept a link field or timer: %d", tt.Timers())
	}
	visible.Set(true)
	tt.Frame()
	if tt.HasText("Insert link") || first.Dirty() {
		t.Fatalf("remount restored link or composition: %q", first.Markdown())
	}
}

func TestInputDeliveryFollowsCurrentAccess(t *testing.T) {
	for _, mode := range []markdowneditor.Mode{markdowneditor.ModeRich, markdowneditor.ModeSource} {
		t.Run(string(mode), func(t *testing.T) {
			var state markdowneditor.State
			state.SetMode(mode)
			state.SetMarkdown("text")
			readOnly := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			changes := 0
			tt := testkit.New(t, func() {
				markdowneditor.MarkdownEditor(&state, markdowneditor.Options{
					Label: prop.Str("Draft"), ReadOnly: readOnly.Get, OnChange: func(string) { changes++ },
				}).Disabled(disabled)
			}, testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark}), testkit.WithSize(940, 500), testkit.WithReduceMotion(true)).Tester
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()
			focus(t, tt, "Draft")
			tt.Compose("old", 3)
			state.SetMarkdown("text")
			tt.Type("late")
			tt.Frame()
			if state.Markdown() != "text" || state.Dirty() || state.CanUndo() || access(t, tt, "Draft").Focused {
				t.Fatalf("composition crossed reload: %q", state.Markdown())
			}
			changes = 0
			focus(t, tt, "Draft")
			readOnly.Set(true)
			tt.Type("late")
			if mode == markdowneditor.ModeRich {
				// In source mode this is a native chord prefix.
				tt.Key(ui.Cmd, ui.KeyK)
			}
			if state.Markdown() != "text" || tt.HasText("Insert link") || changes != 0 {
				t.Fatalf("new read-only gate ignored: %q, changes %d", state.Markdown(), changes)
			}
			readOnly.Set(false)
			tt.Frame()
			focus(t, tt, "Draft")
			disabled.Set(true)
			tt.Type("late")
			if state.Markdown() != "text" || changes != 0 {
				t.Fatalf("new disabled gate ignored: %q", state.Markdown())
			}
			disabled.Set(false)
			tt.Frame()
			focus(t, tt, "Draft")
			tt.Type("!")
			if state.Markdown() != "!text" || changes != 1 {
				t.Fatalf("fresh input after enabling: %q, changes %d", state.Markdown(), changes)
			}
			tt.Key(ui.Cmd, ui.KeyZ)
			if state.Markdown() != "text" || changes != 2 {
				t.Fatalf("unexpected undo notifications: %q, changes %d", state.Markdown(), changes)
			}
			tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
			if state.Markdown() != "!text" || changes != 3 {
				t.Fatalf("unexpected history notifications: %q, changes %d", state.Markdown(), changes)
			}
		})
	}
}

func TestRTLFormattingAndUndoAreBoundToSelection(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("guide")
	state.SetFormattingOpen(true)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Direction(ui.RightToLeft).Children(func() {
			markdowneditor.MarkdownEditor(&state, markdowneditor.Options{Label: prop.Str("Notes")})
		})
	}, testkit.WithSize(940, 520), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	focus(t, tt, "Notes")
	state.Document().SetSelection(0, 5)
	tt.Frame()
	bold, italic := access(t, tt, "Bold"), access(t, tt, "Italic")
	if bold.Bounds.X <= italic.Bounds.X {
		t.Fatal("formatting toolbar did not mirror in RTL")
	}
	tt.ClickAt(bold.Bounds.Center())
	tt.Frame()
	if state.Markdown() != "**guide**" || !access(t, tt, "Notes").Focused || !access(t, tt, "Bold").Checked {
		t.Fatalf("selection formatting failed: %q, focus %v", state.Markdown(), focusedNames(tt))
	}
	if err := tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if state.Markdown() != "guide" || access(t, tt, "Bold").Checked || !access(t, tt, "Notes").Focused {
		t.Fatal("undo did not restore formatting controls and focus")
	}
}

func TestLinkCompositionAndSelectionChange(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("guide text")
	var changed []string
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{
		FormattingDefaultOpen: true, OnChange: func(md string) { changed = append(changed, md) },
	}, 960, 540)
	focus(t, tt, "Markdown editor")
	state.Document().SetSelection(0, 5)
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Compose("url", 3)
	tt.Key(0, ui.KeyEnter)
	if !access(t, tt, "Link URL").Focused || state.Dirty() {
		t.Fatal("candidate selection submitted the link")
	}
	tt.Type("https://example.test")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(changed) != 1 || state.Markdown() != "[guide](https://example.test) text" || !access(t, tt, "Markdown editor").Focused || !state.FormattingOpen() {
		t.Fatalf("unexpected link submission: %q, changes %v, focus %v", state.Markdown(), changed, focusedNames(tt))
	}
	state.Document().SetSelection(0, 5)
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	if !tt.HasText("Edit link") {
		t.Fatal("existing link not detected")
	}
	remove := access(t, tt, "Remove link").Bounds.Center()
	tt.Press(remove, 0)
	state.Document().SetSelection(6, 10)
	tt.Release(remove)
	tt.Frame()
	if tt.HasText("Edit link") || len(changed) != 1 || state.Markdown() != changed[0] {
		t.Fatalf("link applied to a new selection: %q, changes %v", state.Markdown(), changed)
	}
}

func TestHostBindingsBeforeFirstMount(t *testing.T) {
	var state markdowneditor.State
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.Text(func() string {
				if state.Dirty() && state.CanUndo() {
					return "Draft: " + state.Markdown()
				}
				return "Saved"
			})
			markdowneditor.MarkdownEditor(&state, markdowneditor.Options{Label: prop.Str("Document"), Frameless: true, HideToolbar: true, HideStatus: true})
		})
	}, testkit.WithSize(960, 540), testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	focus(t, tt, "Document")
	tt.Type("new")
	if !tt.HasText("Draft: new") {
		t.Fatalf("host missed the first edit: %v", tt.Texts())
	}
	state.MarkSaved()
	tt.Frame()
	if !tt.HasText("Saved") {
		t.Fatal("host missed MarkSaved")
	}
}

func TestScopedThemeReturnsToBaseline(t *testing.T) {
	light, dark := theme.Theme(false), theme.Theme(true)
	current := ui.NewSignal(light)
	var state markdowneditor.State
	state.SetMarkdown("body")
	tt := testkit.New(t, func() {
		ui.Themed(current.Get).Style(s.Width(s.Fill)).Children(func() {
			markdowneditor.MarkdownEditor(&state, markdowneditor.Options{Label: prop.Str("Document")})
		})
	}, testkit.WithoutTheme(), testkit.WithSize(920, 500), testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	focus(t, tt, "Document")
	client := tt.TextInputState().Client
	b := access(t, tt, "Document").Bounds
	x, y := int(b.X+b.W/2), int(b.Y+b.H/2)
	original := tt.Image().RGBAAt(x, y)
	current.Set(dark)
	tt.Frame()
	tt.Frame()
	if tt.Image().RGBAAt(x, y) == original || tt.TextInputState().Client != client {
		t.Fatal("scoped theme did not reach the retained client")
	}
	current.Set(light)
	tt.Frame()
	current.Set(dark)
	current.Set(light)
	tt.Frame()
	tt.Frame()
	if tt.Image().RGBAAt(x, y) != original || tt.TextInputState().Client != client {
		t.Fatal("scoped theme failed to settle on the final sample")
	}
}

func TestUnmountWhileHeadingTriggerIsHovered(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("# Title")
	mounted := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Show(mounted, func() {
			markdowneditor.MarkdownEditor(&state, markdowneditor.Options{FormattingDefaultOpen: true})
		})
	}, testkit.WithSize(960, 540), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	for i := range 2 {
		if err := tt.Click("H1"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if _, open := tt.AccessByRole(ui.RoleMenu, "H1"); !open {
			t.Fatal("heading menu missing")
		}
		state.Dismiss()
		tt.Frame()
		if _, open := tt.AccessByRole(ui.RoleMenu, "H1"); open {
			t.Fatal("Close left the heading menu open")
		}
		// While still mounted, the trigger can show its native tooltip.
		// Check teardown both with the tip visible and during its delay.
		if d, armed := tt.NextTimer(); i == 0 && armed {
			tt.Advance(d)
			if !tt.HasText("Text style") || tt.Timers() != 0 {
				t.Fatalf("unexpected work after closing the menu: %v, timers %d", tt.Texts(), tt.Timers())
			}
		}
		// Retire the whole view with the pointer still on the trigger.
		mounted.Set(false)
		tt.Frame()
		if tt.Timers() != 0 {
			t.Fatalf("unmount left %d timers", tt.Timers())
		}
		mounted.Set(true)
		tt.Frame()
		tt.Frame()
	}
}

func TestRestoreDraftKeepsExactTextAndBaseline(t *testing.T) {
	for _, mode := range []markdowneditor.Mode{markdowneditor.ModeRich, markdowneditor.ModeSource} {
		var state markdowneditor.State
		state.SetMode(mode)
		for _, draft := range []string{"", "saved", "---\r\ntitle: Sample\r\n---\r\n# Title\n\nbody\r\n"} {
			state.RestoreDraft("saved", draft)
			if state.Dirty() != (draft != "saved") || state.Markdown() != draft {
				t.Fatalf("mode %v loaded %q, dirty=%t", mode, state.Markdown(), state.Dirty())
			}
			state.MarkSaved()
			if state.Dirty() || state.Markdown() != draft {
				t.Fatal("save rewrote the restored text")
			}
		}
		state.Dismiss()
	}
}

func TestMarkdownEditorDisabledContract(t *testing.T) {
	for _, mode := range []markdowneditor.Mode{markdowneditor.ModeRich, markdowneditor.ModeSource} {
		t.Run(string(mode), func(t *testing.T) {
			var states [2]markdowneditor.State
			for i := range states {
				states[i].SetMode(mode)
				states[i].SetMarkdown("contract body")
			}
			buildIdx := 0
			var activeState *markdowneditor.State
			changes := 0
			testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
				Build: func() ui.Element {
					st := &states[buildIdx]
					buildIdx++
					activeState = st
					changes = 0
					return markdowneditor.MarkdownEditor(st, markdowneditor.Options{
						Height:   140,
						Label:    prop.Str("Contract editor"),
						OnChange: func(string) { changes++ },
					})
				},
				ChurnInternal: func(h *testkit.Harness) {
					activeState.SetFormattingOpen(!activeState.FormattingOpen())
					h.Frame()
				},
				Trigger: func(h *testkit.Harness) {
					if info, ok := h.AccessNamed("Contract editor"); ok {
						h.ClickAt(info.Bounds.Center())
						h.Type("x")
						h.Frame()
					}
				},
				Fires: func() int { return changes },
			})
		})
	}
}

func TestCodeStyleAndColorModeStateUpdates(t *testing.T) {
	var state markdowneditor.State
	state.SetMode(markdowneditor.ModeSource)
	state.SetMarkdown("# Heading\n\n```go\npackage main\n```\n")
	state.SetCodeStyle(codeblock.CodeStyleTokyoNight)
	state.SetColorMode(codeblock.CodeColorDark)
	if state.CodeStyle() != codeblock.CodeStyleTokyoNight || state.ColorMode() != codeblock.CodeColorDark {
		t.Fatalf("pre-mount syntax overrides lost: style=%q color=%q", state.CodeStyle(), state.ColorMode())
	}

	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{
		Label:     prop.Str("Source doc"),
		CodeStyle: codeblock.CodeStyleGitHub,
		ColorMode: codeblock.CodeColorLight,
	}, 920, 460)

	focus(t, tt, "Source doc")
	tt.Type("!")
	tt.Frame()
	if !strings.HasPrefix(state.Markdown(), "!") || !state.CanUndo() {
		t.Fatalf("source edit missing before style switch: %q", state.Markdown())
	}

	state.SetCodeStyle(codeblock.CodeStyleGitHub)
	state.SetColorMode(codeblock.CodeColorLight)
	tt.Frame()
	state.SetCodeStyle(codeblock.CodeStyleAuto)
	state.SetColorMode(codeblock.CodeColorAuto)
	tt.Frame()

	if state.CodeStyle() != codeblock.CodeStyleAuto || state.ColorMode() != codeblock.CodeColorAuto {
		t.Fatalf("failed to revert style/color overrides to Auto: style=%q color=%q", state.CodeStyle(), state.ColorMode())
	}
	if !strings.HasPrefix(state.Markdown(), "!") || !state.CanUndo() {
		t.Fatalf("syntax style update lost source buffer or undo stack: %q", state.Markdown())
	}
	settleFrames(tt, 6)
	if tt.FrameRequested() {
		t.Fatal("syntax style update left idle frame pending")
	}
}

func TestKeepFocusToolbarNoLayoutDoubleFlushDisableRejectsRelease(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("hello")
	ancDis := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Disabled(ancDis).Children(func() {
			markdowneditor.MarkdownEditor(&state, markdowneditor.Options{
				Label: prop.Str("KeepFocus editor"),
			})
		})
	}, testkit.WithSize(920, 480), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()

	// Make a rich edit so Undo is enabled while editor keeps focus.
	focus(t, tt, "KeepFocus editor")
	state.Document().InsertText("!")
	tt.Frame()
	if !state.CanUndo() || state.Markdown() != "!hello" {
		t.Fatalf("unexpected pre-test state: canUndo=%v md=%q", state.CanUndo(), state.Markdown())
	}

	// 1. Undo (KeepFocus button): press -> ancestor disable -> ui.Flush -> re-enable -> ui.Flush -> release (no Frame).
	undoPt := access(t, tt, "Undo").Bounds.Center()
	tt.Press(undoPt, 0)
	ancDis.Set(true)
	ui.Flush()
	ancDis.Set(false)
	ui.Flush()
	tt.Release(undoPt)
	if state.Markdown() != "!hello" || !state.CanUndo() {
		t.Fatalf("KeepFocus Undo fired after no-layout double-Flush disable/re-enable: md=%q canUndo=%v", state.Markdown(), state.CanUndo())
	}

	// 2. Format toggle (KeepFocus button): same no-layout double-Flush disable/re-enable sequence.
	fmtPt := access(t, tt, "Format").Bounds.Center()
	tt.Press(fmtPt, 0)
	ancDis.Set(true)
	ui.Flush()
	ancDis.Set(false)
	ui.Flush()
	tt.Release(fmtPt)
	if state.FormattingOpen() {
		t.Fatal("KeepFocus Format toggle fired after no-layout double-Flush disable/re-enable")
	}

	// 3. Fresh clicks on Format and Undo still work cleanly.
	tt.ClickAt(fmtPt)
	tt.Frame()
	if !state.FormattingOpen() {
		t.Fatal("fresh Format click did not open formatting controls")
	}
	tt.ClickAt(undoPt)
	tt.Frame()
	if state.Markdown() != "hello" {
		t.Fatalf("fresh Undo click did not undo: md=%q", state.Markdown())
	}
}

func TestSourceWriteAfterRichEdit(t *testing.T) {
	var state markdowneditor.State
	state.SetMode(markdowneditor.ModeSource)
	state.SetMarkdown("abc")
	state.Document().InsertText("x")
	state.SourceState().Insert("y")
	state.SetMode(markdowneditor.ModeRich)
	checkBaseline(t, &state, "yxabc", true)
}

func TestDocumentInterruptedTwice(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("abc")
	doc := state.Document()
	state.SetMode(markdowneditor.ModeSource)
	state.SourceState().Insert("X")
	edits := 0
	version := doc.Version()
	testkit.New(t, func() {
		ui.Watch(doc.Version, func(next, prev uint64) {
			if next > version && edits < 2 {
				edits++
				state.SourceState().Insert("y")
			}
		})
	})
	current := state.Document()
	if got := current.Text().PlainText(); got != "Xyyabc" {
		t.Errorf("returned %q after %d edits", got, edits)
	}
	current.InsertText("Z")
	checkBaseline(t, &state, "ZXyyabc", true)
}

func TestReentrantRichUndoRestoresSource(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("__bold__")
	doc := state.Document()
	version := doc.Version()
	state.SetMode(markdowneditor.ModeSource)
	state.SourceState().Insert("X ")
	state.MarkSaved()
	testkit.New(t, func() {
		ui.Watch(doc.Version, func(next, _ uint64) {
			if next == version+1 {
				doc.InsertText("Y")
			}
		})
	})
	current := state.Document()
	if !current.CanUndo() {
		t.Fatal("missing edit")
	}
	current.Undo()
	checkBaseline(t, &state, "X __bold__", false)
}

func TestDocumentSyncPublishesLatestSource(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("abc")
	doc := state.Document()
	doc.InsertText("123")
	state.SetMode(markdowneditor.ModeSource)
	src := state.SourceState()
	src.Select(0, 0)
	version := doc.Version()
	edits := 0
	var observed string
	wrote := false
	testkit.New(t, func() {
		ui.Watch(doc.Version, func(next, _ uint64) {
			if next > version && edits < 2 {
				edits++
				state.SourceState().Insert("y")
			}
		})
		ui.Watch(doc.Version, func(_, _ uint64) { observed = doc.Text().PlainText() })
		ui.WatchFunc(state.Mode, func(_, _ markdowneditor.Mode) {
			if edits == 2 && !wrote {
				wrote = true
				state.SourceState().Insert("W")
			}
		}, nil)
	})
	src.Insert("X")
	current := state.Document()
	if current != doc || current.Version() <= version || observed != "XyyW123abc" || current.Text().PlainText() != observed {
		t.Errorf("same=%v observed=%q returned=%q revision write=%v", current == doc, observed, current.Text().PlainText(), wrote)
	}
	current.InsertText("Z")
	checkBaseline(t, &state, "ZXyyW123abc", true)
}

func TestModeSwitchFinishesReentrantEdit(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("abc")
	doc := state.Document()
	version := doc.Version()
	state.SetMode(markdowneditor.ModeSource)
	state.SourceState().Insert("X")
	testkit.New(t, func() {
		ui.Watch(doc.Version, func(next, _ uint64) {
			if next == version+1 {
				doc.InsertText("Y")
			}
		})
	})
	state.SetMode(markdowneditor.ModeRich)
	if state.Mode() != markdowneditor.ModeRich || state.Markdown() != "XabcY" {
		t.Fatalf("mode %s text %q", state.Mode(), state.Markdown())
	}
}

func TestDocumentSyncBoundsPersistentWriter(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("abc")
	doc := state.Document()
	version := doc.Version()
	state.SetMode(markdowneditor.ModeSource)
	state.SourceState().Insert("X")
	edits := 0
	testkit.New(t, func() {
		ui.Watch(doc.Version, func(next, _ uint64) {
			if next > version {
				edits++
				if edits > 4 {
					t.Fatal("document sync did not converge")
				}
				state.SourceState().Insert("y")
			}
		})
		wrote := false
		ui.WatchFunc(state.Mode, func(_, _ markdowneditor.Mode) {
			if edits >= 2 && !wrote {
				wrote = true
				state.SourceState().Insert("W")
			}
		}, nil)
	})
	current := state.Document()
	before := state.Markdown()
	if edits == 0 || current.Text().PlainText() != before {
		t.Fatalf("returned %q source %q after %d edits", current.Text().PlainText(), before, edits)
	}
	current.InsertText("Z")
	checkBaseline(t, &state, "Z"+before, true)
}
