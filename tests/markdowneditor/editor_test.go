package markdowneditor_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func testOpts() ui.TesterOptions {
	return ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	}
}

func settleFrames(tt *ui.Tester, limit int) {
	for range limit {
		if !tt.FramePending() {
			return
		}
		tt.Frame()
	}
}

func mountEditor(t *testing.T, mode theme.AppearanceMode, state *markdowneditor.State, opts markdowneditor.Options, w, h int) *ui.Tester {
	t.Helper()
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, app)
		c.Key("test-md-editor")
		markdowneditor.MarkdownEditor(c, state, opts)
	}, w, h, testOpts())
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	return tt
}

func TestNilStatePanicsAndZeroValueSafe(t *testing.T) {
	var nilState *markdowneditor.State
	if nilState.Markdown() != "" || nilState.Dirty() || nilState.Mode() != markdowneditor.ModeRich ||
		nilState.CanUndo() || nilState.CanRedo() || nilState.WordCount() != 0 || nilState.CharCount() != 0 ||
		nilState.Info().HasLossyBlocks() || nilState.Document() != nil {
		t.Fatal("nil State accessors returned unexpected non-zero values")
	}
	nilState.SetMarkdown("ignored")
	nilState.MarkSaved()
	nilState.SetMode(markdowneditor.ModeSource)
	nilState.Undo()
	nilState.Redo()
	nilState.Close()

	var zero markdowneditor.State
	if zero.Markdown() != "" || zero.Dirty() || zero.Mode() != markdowneditor.ModeRich {
		t.Fatalf("unexpected zero State initial values: md=%q dirty=%v mode=%q", zero.Markdown(), zero.Dirty(), zero.Mode())
	}
	zero.Close()

	tt := mountEditor(t, theme.AppearanceDark, &zero, markdowneditor.Options{Placeholder: "Write here"}, 900, 520)
	if zero.Dirty() {
		t.Fatal("zero State became dirty on initial render")
	}
	settleFrames(tt, 6)
	if tt.FramePending() {
		t.Fatal("zero State editor left idle frame pending at rest")
	}

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic on nil state")
		}
		if msg, ok := r.(string); !ok || msg != "markdowneditor: a retained State is required" {
			t.Fatalf("unexpected panic value: %#v", r)
		}
	}()
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, app)
		markdowneditor.MarkdownEditor(c, nil, markdowneditor.Options{})
	}, 640, 420, testOpts())
}

func TestByteExactBeforeEditAndModeSwitch(t *testing.T) {
	raw := "---\r\ntitle:  Exact   Spacing\r\ntags: [a, b]\r\n---\r\n\r\n# Heading\r\n\r\n" +
		"| Col A | Col B |\r\n| :---: | ---: |\r\n| one   |  1   |\r\n\r\n" +
		"```go\r\npackage main\r\n```\r\n\r\n" +
		"<details>\r\n<summary>More</summary>\r\n</details>\r\n"

	var state markdowneditor.State
	state.SetMarkdown(raw)
	if a, z := state.Document().Selection(); a != 0 || z != 0 {
		t.Fatalf("SetMarkdown left selection at (%d, %d), want (0, 0)", a, z)
	}
	if got := state.Markdown(); got != raw {
		t.Fatalf("unedited Markdown() altered bytes:\ngot:  %q\nwant: %q", got, raw)
	}
	if state.Dirty() {
		t.Fatal("freshly loaded document reported Dirty() == true")
	}
	info := state.Info()
	if !info.HasFrontmatter || info.FrontmatterLines != 4 || info.CodeFenceCount != 1 ||
		!info.HasTables || !info.HasHTMLBlocks || !info.HasLossyBlocks() {
		t.Fatalf("unexpected RoundTripInfo: %+v", info)
	}

	// Switching Rich -> Source -> Rich without editing must preserve exact bytes.
	state.SetMode(markdowneditor.ModeSource)
	if state.Markdown() != raw || state.Dirty() {
		t.Fatal("switching to Source altered unedited Markdown or Dirty state")
	}
	state.SetMode(markdowneditor.ModeRich)
	if state.Markdown() != raw || state.Dirty() {
		t.Fatal("switching back to Rich altered unedited Markdown or Dirty state")
	}
}

func TestRichEditingPreservesFrontmatterAndFenceLanguages(t *testing.T) {
	raw := "---\ntitle: Spec\nowner: core\n---\n\nIntro\n\n```go\npackage main\n\nfunc main() {}\n```\n\nBetween\n\n```json\n{\"ok\": true}\n```\n"
	var state markdowneditor.State
	state.SetMarkdown(raw)
	doc := state.Document()

	// Insert a new paragraph ABOVE the Go code block and format it.
	doc.Edit(func(e *richtext.Edit) {
		e.ReplaceString(0, 0, "Title\n", richtext.Attributes{})
	})
	doc.SetSelection(0, 5)
	doc.SetHeading(1)

	// Toggle bold on "Intro".
	plain := doc.Text().PlainText()
	introIdx := strings.Index(plain, "Intro")
	if introIdx < 0 {
		t.Fatalf("missing Intro in %q", plain)
	}
	doc.SetSelection(introIdx, introIdx+len("Intro"))
	doc.ToggleBold()

	// Toggle quote and list styles on dedicated paragraphs.
	betweenIdx := strings.Index(doc.Text().PlainText(), "Between")
	doc.SetSelection(betweenIdx, betweenIdx)
	doc.ToggleQuote()
	doc.ToggleList(richtext.Bullets)

	exported := state.Markdown()
	if !state.Dirty() {
		t.Fatal("expected Dirty() == true after rich edits")
	}
	if !strings.HasPrefix(exported, "---\ntitle: Spec\nowner: core\n---\n") {
		t.Fatalf("frontmatter lost or altered:\n%s", exported)
	}
	if !strings.Contains(exported, "# Title") {
		t.Fatalf("heading not exported:\n%s", exported)
	}
	if !strings.Contains(exported, "**Intro**") {
		t.Fatalf("bold not exported:\n%s", exported)
	}
	if !strings.Contains(exported, "> - Between") {
		t.Fatalf("quote + bullet list not exported:\n%s", exported)
	}
	if !strings.Contains(exported, "```go\npackage main") {
		t.Fatalf("go fence language lost after inserting paragraph above:\n%s", exported)
	}
	if !strings.Contains(exported, "```json\n{\"ok\": true}") {
		t.Fatalf("json fence language lost:\n%s", exported)
	}

	// Inserting a brand-new code block above the Go fence must NOT steal "go".
	doc.Edit(func(e *richtext.Edit) {
		e.ReplaceString(0, 0, "new code\n", richtext.Attributes{})
	})
	doc.SetSelection(0, 8)
	doc.ToggleCodeBlock()
	withNewFence := state.Markdown()
	if !strings.Contains(withNewFence, "```\nnew code\n```") {
		t.Fatalf("new code block should stay bare fence:\n%s", withNewFence)
	}
	if !strings.Contains(withNewFence, "```go\npackage main") {
		t.Fatalf("existing go fence lost tag when new fence added above:\n%s", withNewFence)
	}

	// Deleting the first line ("package main") of the Go block still preserves "go".
	curPlain := doc.Text().PlainText()
	pkgIdx := strings.Index(curPlain, "package main\n")
	if pkgIdx < 0 {
		t.Fatalf("missing package main in %q", curPlain)
	}
	doc.Edit(func(e *richtext.Edit) {
		e.ReplaceString(pkgIdx, pkgIdx+len("package main\n"), "", richtext.Attributes{})
	})
	if !strings.Contains(state.Markdown(), "```go\n") {
		t.Fatalf("go fence lost tag after deleting first line:\n%s", state.Markdown())
	}

	// Undoing every edit restores exact original bytes and clears Dirty().
	for state.CanUndo() {
		state.Undo()
	}
	if state.Dirty() {
		t.Fatal("Dirty() remained true after undoing all rich edits")
	}
	if state.Markdown() != raw {
		t.Fatalf("undoing all edits did not restore exact bytes:\ngot:\n%q\nwant:\n%q", state.Markdown(), raw)
	}
}

func TestModeSwitchSyncDirtySaveAndShortcuts(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("Hello world\n")

	var saved []string
	var changes []string
	var modeEvents []markdowneditor.Mode
	opts := markdowneditor.Options{
		OnChange:     func(md string) { changes = append(changes, md) },
		OnSave:       func(md string) { saved = append(saved, md) },
		OnModeChange: func(m markdowneditor.Mode) { modeEvents = append(modeEvents, m) },
	}
	tt := mountEditor(t, theme.AppearanceLight, &state, opts, 980, 500)

	// Clean Cmd+S must NOT trigger OnSave.
	if el, ok := tt.Access("Markdown editor"); ok {
		tt.ClickAt(el.Bounds.X+20, el.Bounds.Y+20)
	}
	tt.Key(ui.Cmd, ui.KeyS)
	if len(saved) != 0 {
		t.Fatalf("OnSave fired while clean: %v", saved)
	}

	// Select "Hello" and toggle bold via toolbar button.
	state.Document().SetSelection(0, 5)
	tt.Frame()
	if err := tt.Click("Bold"); err != nil {
		t.Fatalf("failed to click Bold toolbar button: %v", err)
	}
	if !strings.Contains(state.Markdown(), "**Hello** world") {
		t.Fatalf("expected bold markdown, got %q", state.Markdown())
	}
	if !state.Dirty() || len(changes) == 0 {
		t.Fatalf("expected Dirty and OnChange after Bold click (dirty=%v changes=%d)", state.Dirty(), len(changes))
	}

	// Trigger save via Cmd+S.
	tt.Key(ui.Cmd, ui.KeyS)
	if len(saved) != 1 || !strings.Contains(saved[0], "**Hello** world") {
		t.Fatalf("Cmd+S did not fire OnSave with latest markdown: %v", saved)
	}
	state.MarkSaved()
	tt.Frame()
	if state.Dirty() {
		t.Fatal("Dirty() stayed true after MarkSaved()")
	}

	// Switch to Source via segmented control and edit raw Markdown.
	if err := tt.Click("Source"); err != nil {
		t.Fatalf("failed to click Source mode switch: %v", err)
	}
	if state.Mode() != markdowneditor.ModeSource {
		t.Fatalf("mode = %q, want source", state.Mode())
	}
	if len(modeEvents) != 1 || modeEvents[0] != markdowneditor.ModeSource {
		t.Fatalf("unexpected OnModeChange events: %v", modeEvents)
	}
	if !strings.Contains(state.Markdown(), "**Hello** world") {
		t.Fatalf("Rich -> Source sync lost edit: %q", state.Markdown())
	}

	if src, ok := tt.Access("Markdown source editor"); ok {
		tt.ClickAt(src.Bounds.X+40, src.Bounds.Y+16)
	}
	tt.Type("!")
	tt.Frame()
	if !state.Dirty() || !strings.Contains(state.Markdown(), "!") {
		t.Fatalf("source edit not captured: dirty=%v md=%q", state.Dirty(), state.Markdown())
	}

	// Ctrl+S inside Source mode also calls OnSave.
	tt.Key(ui.Ctrl, ui.KeyS)
	if len(saved) != 2 {
		t.Fatalf("Ctrl+S in Source mode did not fire OnSave: count=%d", len(saved))
	}

	// Switch back to Rich and confirm Source -> Rich sync.
	if err := tt.Click("Rich"); err != nil {
		t.Fatalf("failed to click Rich mode switch: %v", err)
	}
	if state.Mode() != markdowneditor.ModeRich {
		t.Fatalf("mode = %q, want rich", state.Mode())
	}
	if !strings.Contains(state.Document().Text().PlainText(), "!") {
		t.Fatalf("Source -> Rich sync lost edit: %q", state.Document().Text().PlainText())
	}
}

func TestLossyNoticeAndFrontmatterPill(t *testing.T) {
	raw := "---\ntitle: Report\n---\n\n| A | B |\n| --- | --- |\n| 1 | 2 |\n"
	var state markdowneditor.State
	state.SetMarkdown(raw)
	tt := mountEditor(t, theme.AppearanceDark, &state, markdowneditor.Options{}, 960, 500)

	if !tt.HasText("YAML frontmatter · 3 lines") {
		t.Fatalf("frontmatter pill missing; texts=%v", tt.Texts())
	}
	if !tt.HasText("Switch to Source") {
		t.Fatalf("lossy-block notice missing; texts=%v", tt.Texts())
	}

	// Clicking Switch to Source moves to ModeSource.
	if err := tt.Click("Switch to Source"); err != nil {
		t.Fatalf("failed to click Switch to Source: %v", err)
	}
	if state.Mode() != markdowneditor.ModeSource {
		t.Fatalf("mode = %q, want source", state.Mode())
	}

	// Return to Rich and dismiss the notice.
	state.SetMode(markdowneditor.ModeRich)
	tt.Frame()
	if err := tt.Click("Dismiss notice"); err != nil {
		t.Fatalf("failed to click Dismiss notice: %v", err)
	}
	if tt.HasText("Switch to Source") {
		t.Fatal("lossy notice remained visible after dismiss")
	}

	// Clicking frontmatter pill switches to Source.
	if err := tt.Click("YAML frontmatter · 3 lines"); err != nil {
		t.Fatalf("failed to click frontmatter pill: %v", err)
	}
	if state.Mode() != markdowneditor.ModeSource {
		t.Fatalf("mode = %q after frontmatter pill click, want source", state.Mode())
	}

	// Reloading a document via SetMarkdown resets dismissal.
	state.SetMode(markdowneditor.ModeRich)
	state.SetMarkdown(raw)
	tt.Frame()
	if !tt.HasText("Switch to Source") {
		t.Fatal("SetMarkdown should reset lossy-notice dismissal")
	}
}

func TestSlashCommandOpenFilterApplyAndEscape(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("")
	tt := mountEditor(t, theme.AppearanceDark, &state, markdowneditor.Options{Placeholder: "Write"}, 900, 500)

	el, ok := tt.Access("Markdown editor")
	if !ok {
		t.Fatal("missing rich editor accessibility node")
	}
	tt.ClickAt(el.Bounds.X+16, el.Bounds.Y+16)

	// Type "/" to open the 8-command slash menu.
	tt.Type("/")
	tt.Frame()
	if !tt.HasText("Heading 1") || !tt.HasText("Code block") {
		t.Fatalf("slash menu did not open on '/'; texts=%v", tt.Texts())
	}

	// Type "h2" to filter to Heading 2, then press Enter to apply.
	tt.Type("h2")
	tt.Frame()
	if !tt.HasText("Insert block") || !tt.HasText("Heading 2") || tt.HasText("Heading 1") {
		t.Fatalf("slash filter 'h2' failed; texts=%v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if tt.HasText("Insert block") {
		t.Fatal("slash menu did not close after Enter")
	}
	tt.Type("Section")
	tt.Frame()
	if got := state.Markdown(); got != "## Section" {
		t.Fatalf("slash h2 result = %q, want %q", got, "## Section")
	}

	// New paragraph, open slash menu, navigate down, then Escape to dismiss.
	tt.Key(0, ui.KeyEnter)
	tt.Type("/")
	tt.Frame()
	if !tt.HasText("Heading 1") {
		t.Fatal("slash menu did not reopen on new line")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("Heading 1") {
		t.Fatal("slash menu did not dismiss on Escape")
	}

	// Typing URLs containing "/" must not open the slash menu.
	tt.Type("https://example.test")
	tt.Frame()
	if tt.HasText("Insert block") {
		t.Fatal("slash menu unexpectedly opened inside URL")
	}
}

func TestLinkPopoverApplyRemoveAndEscape(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("Click here now")
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{}, 960, 500)

	el, ok := tt.Access("Markdown editor")
	if !ok {
		t.Fatal("missing rich editor")
	}
	tt.ClickAt(el.Bounds.X+16, el.Bounds.Y+16)
	state.Document().SetSelection(6, 10) // "here"
	tt.Frame()

	// Open via Cmd+K shortcut.
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	if !tt.HasText("Insert link") {
		t.Fatalf("link popover did not open on Cmd+K; texts=%v", tt.Texts())
	}
	tt.Type("https://example.test/guide")
	tt.Frame()
	if err := tt.Click("Apply"); err != nil {
		t.Fatalf("failed to click Apply in link popover: %v", err)
	}
	tt.Frame()
	if tt.HasText("Insert link") {
		t.Fatal("link popover stayed open after Apply")
	}
	if got := state.Markdown(); got != "Click [here](https://example.test/guide) now" {
		t.Fatalf("applied link markdown = %q", got)
	}

	// Re-open on linked range via toolbar Link button and remove link.
	state.Document().SetSelection(6, 10)
	tt.Frame()
	if err := tt.Click("Link"); err != nil {
		t.Fatalf("failed to click Link toolbar button: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Edit link") || !tt.HasText("Remove link") {
		t.Fatalf("expected Edit link popover with Remove link; texts=%v", tt.Texts())
	}
	if err := tt.Click("Remove link"); err != nil {
		t.Fatalf("failed to click Remove link: %v", err)
	}
	tt.Frame()
	if got := state.Markdown(); got != "Click here now" {
		t.Fatalf("markdown after Remove link = %q, want %q", got, "Click here now")
	}

	// Open again and dismiss with Escape.
	state.Document().SetSelection(6, 10)
	tt.Frame()
	if err := tt.Click("Link"); err != nil {
		t.Fatalf("failed to reopen Link popover: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Insert link") {
		t.Fatal("link popover did not reopen")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("Insert link") {
		t.Fatal("link popover did not close on Escape")
	}
}

func TestAppearancesAndZeroIdleFramesAtRest(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
		hc   bool
	}{
		{"light", theme.AppearanceLight, false},
		{"dark", theme.AppearanceDark, false},
		{"oled", theme.AppearanceBlack, false},
		{"oled-high-contrast", theme.AppearanceBlack, true},
	}
	sample := "---\ntitle: Check\n---\n\n# Heading\n\n你好 world with `inline` code.\n\n```go\npackage main\n```\n"
	for _, tc := range modes {
		t.Run(tc.name, func(t *testing.T) {
			var state markdowneditor.State
			state.SetMarkdown(sample)
			if state.WordCount() == 0 || state.CharCount() == 0 {
				t.Fatalf("expected positive cached counts, got (%d, %d)", state.WordCount(), state.CharCount())
			}
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode, HighContrast: tc.hc})
			tt := ui.NewTesterWith(func(c *ui.Context) {
				theme.Adopt(c, app)
				c.Key("ed")
				markdowneditor.MarkdownEditor(c, &state, markdowneditor.Options{Height: 420})
			}, 960, 520, testOpts())
			tt.SetLocale("en")
			settleFrames(tt, 8)
			if tt.FramePending() {
				t.Fatalf("%s rich mode left idle animation frame pending at rest", tc.name)
			}
			img := tt.Image()
			if img.Bounds().Empty() {
				t.Fatalf("%s rendered empty image", tc.name)
			}

			state.SetMode(markdowneditor.ModeSource)
			tt.Frame()
			settleFrames(tt, 8)
			if tt.FramePending() {
				t.Fatalf("%s source mode left idle animation frame pending at rest", tc.name)
			}
		})
	}
}

func TestUnmountCleanupAndCloseDismissesOverlays(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("Hello world")
	mounted := true
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, app)
		if mounted {
			c.Key("ed")
			markdowneditor.MarkdownEditor(c, &state, markdowneditor.Options{Height: 380})
		}
	}, 900, 480, testOpts())
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Open link popover, then unmount.
	state.Document().SetSelection(0, 5)
	tt.Frame()
	if err := tt.Click("Link"); err != nil {
		t.Fatalf("failed to open Link popover: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Insert link") {
		t.Fatal("expected Link popover to be open")
	}

	mounted = false
	tt.Frame()
	mounted = true
	tt.Frame()
	tt.Frame()
	if tt.HasText("Insert link") {
		t.Fatal("unmounting did not dismiss open Link popover via mount.Bind")
	}

	// Open slash popover, then call Close() explicitly.
	el, ok := tt.Access("Markdown editor")
	if !ok {
		t.Fatal("missing editor after remount")
	}
	tt.ClickAt(el.Bounds.X+20, el.Bounds.Y+20)
	tt.Type(" /")
	tt.Frame()
	if !tt.HasText("Heading 1") {
		t.Fatal("expected slash popover to be open")
	}
	state.Close()
	tt.Frame()
	if tt.HasText("Heading 1") {
		t.Fatal("State.Close() did not dismiss open slash popover")
	}
}

func TestLinkShortcutWinsOverOuterHostCommandPalette(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("Open guide here")
	readOnly := false
	outerScoped := 0
	outerWindow := 0

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, app)
		c.OnWindowShortcut(ui.Ctrl, ui.KeyK, func() { outerWindow++ })
		c.OnWindowShortcut(ui.Cmd, ui.KeyK, func() { outerWindow++ })
		shell := ui.Column(c.Key("host-shell")).Fill()
		shell.OnShortcut(ui.Ctrl, ui.KeyK, func() { outerScoped++ }).
			OnShortcut(ui.Cmd, ui.KeyK, func() { outerScoped++ })
		shell.Children(func() {
			c.Key("outside-focus")
			ui.Box(c).Focusable().Role(ui.RoleButton).Label("Outside target").Size(120, 28)
			c.Key("ed")
			markdowneditor.MarkdownEditor(c, &state, markdowneditor.Options{
				Height:   380,
				ReadOnly: readOnly,
			})
		})
	}, 920, 500, testOpts())
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Focused writable rich-editor claims Ctrl+K for Link popover over both
	// outer scoped OnShortcut and window-level OnWindowShortcut palettes.
	el, ok := tt.Access("Markdown editor")
	if !ok {
		t.Fatal("missing rich editor")
	}
	tt.ClickAt(el.Bounds.X+16, el.Bounds.Y+16)
	state.Document().SetSelection(5, 10)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	if !tt.HasText("Insert link") {
		t.Fatalf("Ctrl+K did not open Link popover over host palette; outerScoped=%d outerWindow=%d", outerScoped, outerWindow)
	}
	if outerScoped != 0 || outerWindow != 0 {
		t.Fatalf("host Ctrl+K fired while rich editor focused: scoped=%d window=%d", outerScoped, outerWindow)
	}

	// Dismiss popover, move focus outside editor: host shortcut works again.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if err := tt.Click("Outside target"); err != nil {
		t.Fatalf("failed to focus outside target: %v", err)
	}
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	if outerScoped != 1 || tt.HasText("Insert link") {
		t.Fatalf("expected outer Ctrl+K when unfocused: scoped=%d linkOpen=%v", outerScoped, tt.HasText("Insert link"))
	}

	// In ReadOnly mode, rich-editor must not hijack host Ctrl+K.
	readOnly = true
	tt.Frame()
	tt.ClickAt(el.Bounds.X+16, el.Bounds.Y+16)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	if outerScoped != 2 || tt.HasText("Insert link") {
		t.Fatalf("expected outer Ctrl+K in ReadOnly mode: scoped=%d linkOpen=%v", outerScoped, tt.HasText("Insert link"))
	}
}

func TestRichEditorBoundsStayAboveStatusBar(t *testing.T) {
	raw := "# Guardrail\n\nIntro line.\n\n| A | B | C |\n| --- | --- | --- |\n" +
		strings.Repeat("| row | value | detail |\n", 18)
	for _, frameless := range []bool{false, true} {
		var state markdowneditor.State
		state.SetMarkdown(raw)
		const edHeight float32 = 340
		tt := mountEditor(t, theme.AppearanceBlack, &state, markdowneditor.Options{
			Height:    edHeight,
			Frameless: frameless,
		}, 900, 480)
		el, ok := tt.Access("Markdown editor")
		if !ok {
			t.Fatalf("frameless=%v: missing rich editor", frameless)
		}
		statusTop := edHeight - 26
		if !frameless {
			statusTop -= 1
		}
		if el.Bounds.Y+el.Bounds.H > statusTop {
			t.Fatalf("frameless=%v: rich editor bottom %.1f overlaps status bar top %.1f (bounds=%+v)",
				frameless, el.Bounds.Y+el.Bounds.H, statusTop, el.Bounds)
		}
	}
}

func TestIndentedCodeBlocksDoNotStealFenceLanguages(t *testing.T) {
	t.Run("separated by prose", func(t *testing.T) {
		raw := "Intro\n\n    plain before\n\nMiddle\n\n```go\npackage main\n```\n\nAfter\n\n\tplain after\n"
		var state markdowneditor.State
		state.SetMarkdown(raw)
		doc := state.Document()
		doc.Edit(func(e *richtext.Edit) {
			e.ReplaceString(0, 0, "Edit ", richtext.Attributes{})
		})
		got := state.Markdown()
		if !strings.Contains(got, "```\nplain before\n```") {
			t.Fatalf("leading indented block should stay bare fence:\n%s", got)
		}
		if !strings.Contains(got, "```go\npackage main\n```") {
			t.Fatalf("go fence lost its language tag:\n%s", got)
		}
		if !strings.Contains(got, "```\nplain after\n```") {
			t.Fatalf("trailing indented block should stay bare fence:\n%s", got)
		}
	})

	t.Run("adjacent indented block before fenced code", func(t *testing.T) {
		raw := "Intro\n\n    plain first\n\n```go\npackage main\n```\n\nBetween\n\n```json\n{\"ok\": true}\n```\n"
		var state markdowneditor.State
		state.SetMarkdown(raw)
		doc := state.Document()
		doc.Edit(func(e *richtext.Edit) {
			e.ReplaceString(0, 0, "Lead ", richtext.Attributes{})
		})
		got := state.Markdown()
		if strings.Contains(got, "```go\nplain first") {
			t.Fatalf("plain indented block was mislabeled as go:\n%s", got)
		}
		if !strings.Contains(got, "```json\n{\"ok\": true}\n```") {
			t.Fatalf("json fence lost its language after adjacent indented+fenced blocks:\n%s", got)
		}
	})

	t.Run("indented pipe table does not show lossy notice", func(t *testing.T) {
		raw := "Example:\n\n    | A | B |\n    | --- | --- |\n    | 1 | 2 |\n"
		var state markdowneditor.State
		state.SetMarkdown(raw)
		if state.Info().HasTables || state.Info().HasLossyBlocks() {
			t.Fatalf("indented table should not report lossy blocks: %+v", state.Info())
		}
		tt := mountEditor(t, theme.AppearanceDark, &state, markdowneditor.Options{}, 900, 420)
		if tt.HasText("Switch to Source") {
			t.Fatal("indented pipe table unexpectedly displayed lossy-block notice")
		}
	})
}

func TestDocumentConsistencyInSourceMode(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("Hello\n")
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{}, 920, 460)

	state.SetMode(markdowneditor.ModeSource)
	tt.Frame()
	src, ok := tt.Access("Markdown source editor")
	if !ok {
		t.Fatal("missing source editor")
	}
	tt.ClickAt(src.Bounds.X+160, src.Bounds.Y+16)
	tt.Type(" world")
	tt.Frame()

	// Document() reflects edits typed in ModeSource.
	doc := state.Document()
	if plain := doc.Text().PlainText(); plain != "Hello world" {
		t.Fatalf("Document() stale after source typing: got %q, want %q", plain, "Hello world")
	}
	beforeWords, beforeChars := state.WordCount(), state.CharCount()

	// Programmatic mutations on Document() while in ModeSource flush to all accessors.
	doc.Edit(func(e *richtext.Edit) {
		e.ReplaceString(0, 0, "Prefix ", richtext.Attributes{})
	})
	md := state.Markdown()
	if md != "Prefix Hello world\n" {
		t.Fatalf("Markdown() did not reflect Document() mutation in ModeSource: got %q, want %q", md, "Prefix Hello world\n")
	}
	if !state.Dirty() {
		t.Fatal("Dirty() should be true after Document() mutation in ModeSource")
	}
	if state.WordCount() != beforeWords+1 || state.CharCount() != beforeChars+len("Prefix ") {
		t.Fatalf("counts did not reflect Document() mutation: got (%d, %d), want (%d, %d) for %q",
			state.WordCount(), state.CharCount(), beforeWords+1, beforeChars+len("Prefix "), md)
	}
	// Calling Document() again must not overwrite the flushed mutation.
	if plain := state.Document().Text().PlainText(); !strings.HasPrefix(plain, "Prefix ") {
		t.Fatalf("second Document() call dropped mutation: %q", plain)
	}
	// MarkSaved in ModeSource keeps the retained doc pointer live for further edits.
	state.MarkSaved()
	if state.Dirty() {
		t.Fatal("Dirty() stayed true after MarkSaved()")
	}
	doc.Edit(func(e *richtext.Edit) {
		e.ReplaceString(0, 0, "code line\n", richtext.Attributes{})
		e.FormatParagraphs(0, 9, func(p *richtext.ParagraphStyle) { p.CodeBlock = true })
	})
	if !state.Dirty() || state.Info().CodeFenceCount != 1 {
		t.Fatalf("Info() did not flush rich code block in ModeSource: dirty=%v info=%+v md=%q",
			state.Dirty(), state.Info(), state.Markdown())
	}
	// Undoing on the retained doc restores the saved snapshot and clears Dirty().
	doc.Undo()
	if state.Dirty() {
		t.Fatalf("Dirty() stayed true after doc.Undo() back to saved snapshot: md=%q", state.Markdown())
	}
	doc.Redo()
	if !state.Dirty() || state.Info().CodeFenceCount != 1 {
		t.Fatalf("doc.Redo() did not re-flush to ModeSource: dirty=%v info=%+v", state.Dirty(), state.Info())
	}
	tt.Frame()

	// Switching back to ModeRich preserves the programmatic mutation.
	state.SetMode(markdowneditor.ModeRich)
	tt.Frame()
	if !strings.Contains(state.Document().Text().PlainText(), "Prefix ") {
		t.Fatalf("ModeSource -> ModeRich lost programmatic Document() mutation: %q", state.Document().Text().PlainText())
	}
}

func TestSetMarkdownAndCloseDismissMountedHeadingMenu(t *testing.T) {
	var state markdowneditor.State
	const docA = "# Title\n\nBody\n"
	const docB = "# Other\n\nParagraph\n"
	state.SetMarkdown(docA)
	tt := mountEditor(t, theme.AppearanceDark, &state, markdowneditor.Options{}, 960, 480)

	openHeading := func() {
		t.Helper()
		if err := tt.Click("H1"); err != nil {
			t.Fatalf("failed to click H1 heading menu trigger: %v", err)
		}
		tt.Frame()
		if _, open := tt.AccessByRole(ui.RoleMenu, "H1"); !open {
			t.Fatalf("heading dropdown did not open; texts=%v", tt.Texts())
		}
	}

	// (a) SetMarkdown with different content dismisses the inline heading menu.
	openHeading()
	state.SetMarkdown(docB)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleMenu, "H1"); open {
		t.Fatal("SetMarkdown(different) left mounted Heading menu open")
	}

	// (b) SetMarkdown with identical content also dismisses the inline heading menu.
	openHeading()
	state.SetMarkdown(docB)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleMenu, "H1"); open {
		t.Fatal("SetMarkdown(identical) left mounted Heading menu open")
	}

	// (c) Explicit Close() dismisses the menu and keeps the toolbar usable.
	openHeading()
	state.Close()
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleMenu, "H1"); open {
		t.Fatal("State.Close() left mounted Heading menu open")
	}

	openHeading()
	if err := tt.Click("Heading 2"); err != nil {
		t.Fatalf("failed to choose Heading 2 after Close(): %v", err)
	}
	tt.Frame()
	if !strings.HasPrefix(state.Markdown(), "## Other") {
		t.Fatalf("heading selection after Close() = %q, want prefix %q", state.Markdown(), "## Other")
	}
}

func TestSlashMenuAllowsModifiedArrowKeys(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("First line\n\nSecond line")
	tt := mountEditor(t, theme.AppearanceDark, &state, markdowneditor.Options{}, 920, 480)

	el, ok := tt.Access("Markdown editor")
	if !ok {
		t.Fatal("missing rich editor")
	}
	tt.ClickAt(el.Bounds.X+16, el.Bounds.Y+16)
	endFirst := len("First line")
	state.Document().SetSelection(endFirst, endFirst)
	tt.Frame()

	tt.Type(" /")
	tt.Frame()
	if !tt.HasText("Insert block") {
		t.Fatalf("slash menu did not open; texts=%v", tt.Texts())
	}

	// Shift+Down closes the slash menu and passes through to extend selection.
	tt.Key(ui.Shift, ui.KeyDown)
	tt.Frame()
	if tt.HasText("Insert block") {
		t.Fatal("Shift+Down did not close slash menu")
	}
	if a, z := state.Document().Selection(); a == z {
		t.Fatalf("Shift+Down was swallowed instead of extending selection (selection=%d..%d)", a, z)
	}

	// Reopen on the second line and verify Shift+Up also closes and extends selection.
	plain := state.Document().Text().PlainText()
	state.Document().SetSelection(len(plain), len(plain))
	tt.Frame()
	tt.Type(" /")
	tt.Frame()
	if !tt.HasText("Insert block") {
		t.Fatalf("slash menu did not reopen on second line; texts=%v", tt.Texts())
	}
	tt.Key(ui.Shift, ui.KeyUp)
	tt.Frame()
	if tt.HasText("Insert block") {
		t.Fatal("Shift+Up did not close slash menu")
	}
	if a, z := state.Document().Selection(); a == z {
		t.Fatalf("Shift+Up was swallowed instead of extending selection (selection=%d..%d)", a, z)
	}
}

func TestSourceMarkdownCacheAndLazySlashLocaleRefresh(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("alpha")
	var changes []string
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{
		OnChange: func(md string) { changes = append(changes, md) },
	}, 920, 460)

	// Switch to Source, type, call Markdown() repeatedly, then undo/redo.
	state.SetMode(markdowneditor.ModeSource)
	tt.Frame()
	src, ok := tt.Access("Markdown source editor")
	if !ok {
		t.Fatal("missing source editor")
	}
	tt.ClickAt(src.Bounds.X+30, src.Bounds.Y+16)
	tt.Type(" beta")
	tt.Frame()
	first := state.Markdown()
	second := state.Markdown()
	if first != second || !strings.Contains(first, "beta") {
		t.Fatalf("cached source Markdown mismatch: first=%q second=%q", first, second)
	}
	if len(changes) == 0 || changes[len(changes)-1] != first {
		t.Fatalf("OnChange did not receive latest source Markdown: changes=%v want=%q", changes, first)
	}
	tt.Type(" gamma")
	tt.Frame()
	third := state.Markdown()
	if third == first || !strings.Contains(third, "gamma") {
		t.Fatalf("source Markdown cache did not invalidate on edit: got %q", third)
	}
	if !state.CanUndo() {
		t.Fatal("expected CanUndo() in ModeSource after typing")
	}
	state.Undo()
	if undone := state.Markdown(); undone == third {
		t.Fatalf("source Markdown cache did not invalidate on Undo(): %q", undone)
	}

	// Return to Rich and verify lazy slash labels reflect live locale switching.
	state.SetMode(markdowneditor.ModeRich)
	state.SetMarkdown("")
	tt.Frame()
	el, ok := tt.Access("Markdown editor")
	if !ok {
		t.Fatal("missing rich editor")
	}
	tt.ClickAt(el.Bounds.X+16, el.Bounds.Y+16)
	tt.Type("/")
	tt.Frame()
	if !tt.HasText("Heading 1") {
		t.Fatalf("expected English slash label on first open; texts=%v", tt.Texts())
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("一级标题") {
		t.Fatalf("expected localized slash label after locale change; texts=%v", tt.Texts())
	}
}
