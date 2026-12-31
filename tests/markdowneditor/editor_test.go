package markdowneditor_test

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func settleFrames(tt *ui.Tester, limit int) {
	for range limit {
		if !tt.FrameRequested() {
			return
		}
		tt.Frame()
	}
}

func focusedNames(tt *ui.Tester) []string {
	var out []string
	for _, info := range tt.AccessAll() {
		if info.Focused {
			out = append(out, info.Name)
		}
	}
	return out
}

func mountEditor(t *testing.T, mode theme.AppearanceMode, state *markdowneditor.State, opts markdowneditor.Options, w, h float32) *ui.Tester {
	t.Helper()

	tt := testkit.New(t, func() {
		markdowneditor.MarkdownEditor(state, opts)
	}, testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: mode}), testkit.WithSize(w, h), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	return tt
}

func TestNilStatePanicsAndZeroValueSafe(t *testing.T) {
	var nilState *markdowneditor.State
	if nilState.Markdown() != "" || nilState.Dirty() || nilState.Composing() || nilState.Mode() != markdowneditor.ModeRich ||
		nilState.FormattingOpen() || nilState.CodeStyle() != codeblock.CodeStyleAuto || nilState.ColorMode() != codeblock.CodeColorAuto ||
		nilState.CanUndo() || nilState.CanRedo() || nilState.WordCount() != 0 || nilState.CharCount() != 0 ||
		nilState.Info().HasLossyBlocks() || nilState.Document() != nil {
		t.Fatal("nil State accessors returned unexpected non-zero values")
	}
	nilState.SetMarkdown("ignored")
	nilState.MarkSaved()
	nilState.SetMode(markdowneditor.ModeSource)
	nilState.SetFormattingOpen(true)
	nilState.SetCodeStyle(codeblock.CodeStyleGitHub)
	nilState.SetColorMode(codeblock.CodeColorDark)
	nilState.Undo()
	nilState.Redo()
	nilState.Dismiss()

	var zero markdowneditor.State
	if zero.Markdown() != "" || zero.Dirty() || zero.Mode() != markdowneditor.ModeRich || zero.FormattingOpen() {
		t.Fatalf("unexpected zero State initial values: md=%q dirty=%v mode=%q fmtOpen=%v", zero.Markdown(), zero.Dirty(), zero.Mode(), zero.FormattingOpen())
	}
	zero.Dismiss()

	tt := mountEditor(t, theme.AppearanceDark, &zero, markdowneditor.Options{Placeholder: prop.Str("Write here")}, 900, 520)
	if zero.Dirty() {
		t.Fatal("zero State became dirty on initial render")
	}
	settleFrames(tt, 6)
	if tt.FrameRequested() {
		t.Fatal("zero State editor left idle frame pending at rest")
	}

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic on nil state")
		}
		if msg, ok := r.(string); !ok || msg != "markdowneditor: MarkdownEditor requires a non-nil *State" {
			t.Fatalf("unexpected panic value: %#v", r)
		}
	}()

	_ = testkit.New(t, func() {
		markdowneditor.MarkdownEditor(nil, markdowneditor.Options{})
	}, testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight}), testkit.WithSize(640, 420), testkit.WithReduceMotion(true)).Tester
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
	const header = "---\ntitle: Draft\n---\n"
	var state markdowneditor.State
	state.SetMarkdown(header + "Hello world\n")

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
	if el, ok := tt.AccessNamed("Markdown editor"); ok {
		tt.ClickAt(ui.Point{X: el.Bounds.X + 20, Y: el.Bounds.Y + 20})
	}
	tt.Key(ui.Cmd, ui.KeyS)
	if len(saved) != 0 {
		t.Fatalf("OnSave fired while clean: %v", saved)
	}

	// Expand formatting strip, select "Hello", and toggle bold via toolbar button.
	if err := tt.Click("Format"); err != nil {
		t.Fatalf("failed to click Format toggle button: %v", err)
	}
	settleFrames(tt, 4)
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
	if len(saved) != 1 || saved[0] != header+"**Hello** world\n" {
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

	if src, ok := tt.AccessNamed("Markdown source editor"); ok {
		tt.ClickAt(ui.Point{X: src.Bounds.X + 40, Y: src.Bounds.Y + 16})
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

	fmBtn, ok := tt.AccessByRole(ui.RoleButton, "YAML frontmatter · 3 lines")
	if !ok {
		t.Fatalf("compact header frontmatter trigger missing; all=%+v", tt.AccessAll())
	}
	undoBtn, ok := tt.AccessByRole(ui.RoleButton, "Undo")
	if !ok {
		t.Fatal("missing Undo button in header")
	}
	// Frontmatter trigger sits inside the single 36-DIP header row (no separate frontmatter-strip).
	if fmBtn.Bounds.W > 30 || math.Abs(float64(fmBtn.Bounds.Y-undoBtn.Bounds.Y)) > 1 {
		t.Fatalf("expected compact frontmatter trigger aligned inside header row: fm=%+v undo=%+v", fmBtn.Bounds, undoBtn.Bounds)
	}
	if !tt.HasText("Switch to Source") {
		t.Fatalf("lossy-block notice missing; texts=%v", tt.Texts())
	}

	// Hovering the {} trigger shows the read-only YAML HoverCard without stealing editor focus.
	edAcc, ok := tt.AccessNamed("Markdown editor")
	if !ok {
		t.Fatal("missing Markdown editor")
	}
	tt.ClickAt(ui.Point{X: edAcc.Bounds.X + 16, Y: edAcc.Bounds.Y + 16})
	tt.Frame()
	tt.MoveTo(ui.Point{X: fmBtn.Bounds.X + fmBtn.Bounds.W/2, Y: fmBtn.Bounds.Y + fmBtn.Bounds.H/2})
	tt.Advance(2 * theme.DurationSlow)
	if !tt.HasText("title: Report") || !tt.HasText("Click to edit in Source") {
		t.Fatalf("expected YAML HoverCard preview on hover; texts=%v", tt.Texts())
	}
	if edAfter, ok := tt.AccessNamed("Markdown editor"); !ok || !edAfter.Focused {
		t.Fatalf("hovering YAML HoverCard stole focus from Markdown editor: ok=%v focused=%v", ok, edAfter.Focused)
	}
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.Advance(2 * theme.DurationSlow)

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
	tt := mountEditor(t, theme.AppearanceDark, &state, markdowneditor.Options{Placeholder: prop.Str("Write")}, 900, 500)

	el, ok := tt.AccessNamed("Markdown editor")
	if !ok {
		t.Fatal("missing rich editor accessibility node")
	}
	tt.ClickAt(ui.Point{X: el.Bounds.X + 16, Y: el.Bounds.Y + 16})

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

	el, ok := tt.AccessNamed("Markdown editor")
	if !ok {
		t.Fatal("missing rich editor")
	}
	tt.ClickAt(ui.Point{X: el.Bounds.X + 16, Y: el.Bounds.Y + 16})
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

	// Expand formatting strip, re-open on linked range via toolbar Link button, and remove link.
	if err := tt.Click("Format"); err != nil {
		t.Fatalf("failed to click Format toggle button: %v", err)
	}
	settleFrames(tt, 4)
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

			tt := testkit.New(t, func() {
				markdowneditor.MarkdownEditor(&state, markdowneditor.Options{Height: 420})
			}, testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: tc.mode, HighContrast: tc.hc}), testkit.WithSize(960, 520), testkit.WithReduceMotion(true)).Tester
			tt.SetLocale("en")
			settleFrames(tt, 8)
			if tt.FrameRequested() {
				t.Fatalf("%s rich mode left idle animation frame pending at rest", tc.name)
			}
			img := tt.Image()
			if img.Bounds().Empty() {
				t.Fatalf("%s rendered empty image", tc.name)
			}

			state.SetMode(markdowneditor.ModeSource)
			tt.Frame()
			settleFrames(tt, 8)
			if tt.FrameRequested() {
				t.Fatalf("%s source mode left idle animation frame pending at rest", tc.name)
			}
		})
	}
}

func TestUnmountCleanupAndCloseDismissesOverlays(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("Hello world")
	mounted := ui.NewSignal(true)

	tt := testkit.New(t, func() {
		ui.Show(mounted, func() {
			markdowneditor.MarkdownEditor(&state, markdowneditor.Options{Height: 380})
		})
	}, testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark}), testkit.WithSize(900, 480), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Expand formatting strip, open link popover, then unmount.
	if err := tt.Click("Format"); err != nil {
		t.Fatalf("failed to expand formatting strip: %v", err)
	}
	settleFrames(tt, 4)
	state.Document().SetSelection(0, 5)
	tt.Frame()
	if err := tt.Click("Link"); err != nil {
		t.Fatalf("failed to open Link popover: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Insert link") {
		t.Fatal("expected Link popover to be open")
	}

	mounted.Set(false)
	tt.Frame()
	mounted.Set(true)
	tt.Frame()
	tt.Frame()
	if tt.HasText("Insert link") {
		t.Fatal("unmounting did not dismiss open Link popover during cleanup")
	}
	if !state.FormattingOpen() {
		t.Fatal("unmounting should preserve FormattingOpen preference via State.Close")
	}

	// Open slash popover, then call Close() explicitly.
	el, ok := tt.AccessNamed("Markdown editor")
	if !ok {
		t.Fatal("missing editor after remount")
	}
	tt.ClickAt(ui.Point{X: el.Bounds.X + 20, Y: el.Bounds.Y + 20})
	tt.Type(" /")
	tt.Frame()
	if !tt.HasText("Heading 1") {
		t.Fatal("expected slash popover to be open")
	}
	state.Dismiss()
	tt.Frame()
	if tt.HasText("Heading 1") {
		t.Fatal("State.Close() did not dismiss open slash popover")
	}
}

func TestLinkShortcutWinsOverOuterHostCommandPalette(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("Open guide here")
	readOnly := ui.NewSignal(false)
	outerScoped := 0
	outerWindow := 0

	tt := testkit.New(t, func() {
		ui.Shortcut(ui.Ctrl, ui.KeyK, func() { outerWindow++ })
		ui.Shortcut(ui.Cmd, ui.KeyK, func() { outerWindow++ })
		shell := ui.Column().Style(s.Size(s.Fill))
		shell.OnShortcut(ui.Ctrl, ui.KeyK, func() { outerScoped++ }).
			OnShortcut(ui.Cmd, ui.KeyK, func() { outerScoped++ })
		shell.Children(func() {
			ui.Box().Focusable().Role(ui.RoleButton).Label("Outside target").Style(s.Size(120, 28))

			markdowneditor.MarkdownEditor(&state, markdowneditor.Options{
				Height:   380,
				ReadOnly: readOnly.Get,
			})
		})
	}, testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark}), testkit.WithSize(920, 500), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Focused writable rich-editor claims Ctrl+K for Link popover over both
	// outer scoped OnShortcut and window-level OnWindowShortcut palettes.
	el, ok := tt.AccessNamed("Markdown editor")
	if !ok {
		t.Fatal("missing rich editor")
	}
	tt.ClickAt(ui.Point{X: el.Bounds.X + 16, Y: el.Bounds.Y + 16})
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
	readOnly.Set(true)
	tt.Frame()
	tt.ClickAt(ui.Point{X: el.Bounds.X + 16, Y: el.Bounds.Y + 16})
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
		el, ok := tt.AccessNamed("Markdown editor")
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
		if got != "Edit "+raw {
			t.Fatalf("untouched code blocks changed:\n%s", got)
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

func TestStatusLabelsSourceCounts(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("**one** two")
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{}, 640, 360)
	for _, mode := range []markdowneditor.Mode{markdowneditor.ModeRich, markdowneditor.ModeSource, markdowneditor.ModeRich} {
		state.SetMode(mode)
		tt.Frame()
		want := fmt.Sprintf("%d words · %d chars", state.WordCount(), state.CharCount())
		if mode == markdowneditor.ModeSource {
			want = "Source · " + want
		}
		if !tt.HasExactText(want) {
			t.Fatalf("mode %v: expected %q in %v", mode, want, tt.Texts())
		}
	}
}

func TestDocumentConsistencyInSourceMode(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("Hello\n")
	tt := mountEditor(t, theme.AppearanceLight, &state, markdowneditor.Options{}, 920, 460)

	state.SetMode(markdowneditor.ModeSource)
	tt.Frame()
	src, ok := tt.AccessNamed("Markdown source editor")
	if !ok {
		t.Fatal("missing source editor")
	}
	tt.ClickAt(ui.Point{X: src.Bounds.X + 160, Y: src.Bounds.Y + 16})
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
	if err := tt.Click("Format"); err != nil {
		t.Fatalf("failed to click Format toggle button: %v", err)
	}
	settleFrames(tt, 4)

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
	state.Dismiss()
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

	el, ok := tt.AccessNamed("Markdown editor")
	if !ok {
		t.Fatal("missing rich editor")
	}
	tt.ClickAt(ui.Point{X: el.Bounds.X + 16, Y: el.Bounds.Y + 16})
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
	src, ok := tt.AccessNamed("Markdown source editor")
	if !ok {
		t.Fatal("missing source editor")
	}
	tt.ClickAt(ui.Point{X: src.Bounds.X + 30, Y: src.Bounds.Y + 16})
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
	el, ok := tt.AccessNamed("Markdown editor")
	if !ok {
		t.Fatal("missing rich editor")
	}
	tt.ClickAt(ui.Point{X: el.Bounds.X + 16, Y: el.Bounds.Y + 16})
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

func TestMinimalToolbarCollapsedByDefault(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("# Title\n\nBody copy\n")
	tt := testkit.New(t, func() {
		markdowneditor.MarkdownEditor(&state, markdowneditor.Options{
			OnSave: func(string) {},
			Actions: func() {
				ui.Text("HostAction")
			},
		})
	}, testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight}), testkit.WithSize(960, 460)).Tester
	tt.SetLocale("en")
	settleFrames(tt, 4)

	if state.FormattingOpen() {
		t.Fatal("expected zero-value editor to mount with FormattingOpen() == false")
	}
	for _, hidden := range []string{"H1", "Body", "Bold", "Italic", "Bullet list", "Code block", "Close formatting controls"} {
		if _, ok := tt.AccessNamed(hidden); ok {
			t.Fatalf("expected formatting control %q to be absent when collapsed", hidden)
		}
	}
	undo, ok := tt.AccessNamed("Undo")
	if !ok {
		t.Fatal("missing Undo button in default collapsed toolbar")
	}
	if !undo.Disabled {
		t.Fatal("expected Undo button to be disabled on clean document")
	}
	redo, ok := tt.AccessNamed("Redo")
	if !ok {
		t.Fatal("missing paired Redo button in default collapsed toolbar")
	}
	if !redo.Disabled {
		t.Fatal("expected Redo button to be disabled on clean document")
	}
	if redo.Bounds.X <= undo.Bounds.X || math.Abs(float64(redo.Bounds.Y-undo.Bounds.Y)) > 1 {
		t.Fatalf("expected Redo beside Undo in header: undo=%+v redo=%+v", undo.Bounds, redo.Bounds)
	}
	toggle, ok := tt.AccessNamed("Format")
	if !ok {
		t.Fatal("missing Format toggle button in default collapsed toolbar")
	}
	if toggle.Expanded || toggle.Checked {
		t.Fatalf("expected Format toggle collapsed & unselected, got expanded=%v checked=%v", toggle.Expanded, toggle.Checked)
	}
	if _, ok := tt.AccessNamed("Save"); !ok {
		t.Fatal("missing Save button in default collapsed toolbar")
	}
	if _, ok := tt.AccessNamed("Rich"); !ok {
		t.Fatal("missing Rich segment in default collapsed toolbar")
	}
	if _, ok := tt.AccessNamed("Source"); !ok {
		t.Fatal("missing Source segment in default collapsed toolbar")
	}
	if !tt.HasText("HostAction") {
		t.Fatal("expected Options.Actions to remain rendered in trailing toolbar slot")
	}

	// Localized zh-Hans label.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.AccessNamed("格式"); !ok {
		t.Fatalf("expected localized Format toggle label in zh-Hans; texts=%v", tt.Texts())
	}

	// HideToolbar suppresses the entire toolbar including Undo and Format.
	var hiddenState markdowneditor.State
	hiddenState.SetMarkdown("Plain")
	ttHidden := mountEditor(t, theme.AppearanceDark, &hiddenState, markdowneditor.Options{
		HideToolbar: true,
		OnSave:      func(string) {},
	}, 900, 420)
	for _, label := range []string{"Undo", "Format", "Save", "Editor mode", "Source"} {
		if _, ok := ttHidden.AccessNamed(label); ok {
			t.Fatalf("HideToolbar=true unexpectedly rendered %q", label)
		}
	}
	if _, ok := ttHidden.AccessByRole(ui.RoleRadio, "Rich"); ok {
		t.Fatal("HideToolbar=true unexpectedly rendered Rich mode segment")
	}
}

func TestFormattingToggleExpandCollapseMenusAndFocus(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("# Title\n\nBody text\n")
	tt := mountEditor(t, theme.AppearanceDark, &state, markdowneditor.Options{
		OnSave: func(string) {},
	}, 1100, 480)

	// Record rich-editor Y before opening floating format pill so we verify zero downward text shift.
	edBefore, ok := tt.AccessNamed("Markdown editor")
	if !ok {
		t.Fatal("missing Markdown editor before expanding formatting pill")
	}

	// Clicking Format expands the top-right floating formatting pill without shifting body text.
	if err := tt.Click("Format"); err != nil {
		t.Fatalf("failed to click Format toggle: %v", err)
	}
	settleFrames(tt, 4)
	if !state.FormattingOpen() {
		t.Fatal("expected FormattingOpen() == true after clicking Format")
	}
	edExpanded, ok := tt.AccessNamed("Markdown editor")
	if !ok {
		t.Fatal("missing Markdown editor after expanding formatting pill")
	}
	if math.Abs(float64(edExpanded.Bounds.Y-edBefore.Bounds.Y)) > 0.5 {
		t.Fatalf("floating format pill shifted rich editor vertically: before=%.2f after=%.2f", edBefore.Bounds.Y, edExpanded.Bounds.Y)
	}
	toggle, ok := tt.AccessNamed("Format")
	if !ok || !toggle.Expanded || !toggle.Checked {
		t.Fatalf("expected Format toggle expanded & active, got ok=%v expanded=%v checked=%v", ok, toggle.Expanded, toggle.Checked)
	}
	// Exactly one Undo and one Redo button (no duplicate Redo inside fmt-toolbar).
	redoCount := 0
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleButton && info.Name == "Redo" {
			redoCount++
		}
	}
	if redoCount != 1 {
		t.Fatalf("expected exactly 1 Redo button (header only, none in fmt-toolbar), got %d", redoCount)
	}
	for _, shown := range []string{
		"H1", "Bold", "Italic", "Strikethrough", "Inline code", "Link",
		"Bullet list", "Numbered list", "Close formatting controls",
	} {
		if _, ok := tt.AccessNamed(shown); !ok {
			t.Fatalf("expected expanded formatting control %q to be present", shown)
		}
	}

	// Clicking fmt-close dismisses the floating pill cleanly.
	if err := tt.Click("Close formatting controls"); err != nil {
		t.Fatalf("failed to click fmt-close: %v", err)
	}
	settleFrames(tt, 4)
	if state.FormattingOpen() {
		t.Fatal("expected FormattingOpen() == false after clicking fmt-close")
	}
	for _, hidden := range []string{"H1", "Bold", "Bullet list", "Close formatting controls"} {
		if _, ok := tt.AccessNamed(hidden); ok {
			t.Fatalf("expected %q absent after closing floating pill", hidden)
		}
	}
	// Paired Redo stays mounted in the header after collapsing.
	if _, ok := tt.AccessNamed("Redo"); !ok {
		t.Fatal("expected header Redo to stay mounted when floating pill closes")
	}

	// Pressing Escape while editor is focused collapses the floating pill and keeps focus on editor.
	tt.ClickAt(ui.Point{X: edBefore.Bounds.X + 16, Y: edBefore.Bounds.Y + 16})
	tt.Frame()
	if err := tt.Click("Format"); err != nil {
		t.Fatalf("failed to re-expand floating pill: %v", err)
	}
	settleFrames(tt, 4)
	if edFocused, ok := tt.AccessNamed("Markdown editor"); !ok || !edFocused.Focused {
		t.Fatalf("clicking Format with KeepFocus stole focus from Markdown editor (ok=%v focused=%v)", ok, edFocused.Focused)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	settleFrames(tt, 4)
	if state.FormattingOpen() {
		t.Fatal("expected Escape in focused rich editor to close floating format pill")
	}
	if edAfterEsc, ok := tt.AccessNamed("Markdown editor"); !ok || !edAfterEsc.Focused {
		t.Fatalf("Escape closing floating pill lost editor focus (ok=%v focused=%v)", ok, edAfterEsc.Focused)
	}

	// Collapsing while keyboard focus sits inside the floating formatting pill restores focus to Format toggle.
	state.SetFormattingOpen(true)
	tt.Frame()
	settleFrames(tt, 4)
	tabIntoPill := func() {
		for range 12 {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if h1, ok := tt.AccessNamed("H1"); ok && h1.Focused {
				return
			}
		}
		t.Fatalf("could not Tab focus onto H1 inside floating pill; focused=%v", focusedNames(tt))
	}
	tabIntoPill()
	state.SetFormattingOpen(false)
	tt.Frame()
	tt.Frame()
	if toggle, ok := tt.AccessNamed("Format"); !ok || !toggle.Focused {
		t.Fatalf("expected collapsing while focus was inside formatting toolbar to restore focus to Format toggle (ok=%v focused=%v)", ok, toggle.Focused)
	}

	// Collapsing while an inline heading dropdown is open dismisses the menu cleanly.
	state.SetFormattingOpen(true)
	tt.Frame()
	settleFrames(tt, 4)
	if err := tt.Click("H1"); err != nil {
		t.Fatalf("failed to open H1 heading dropdown: %v", err)
	}
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleMenu, "H1"); !open {
		t.Fatal("expected H1 heading menu to be open")
	}
	state.SetFormattingOpen(false)
	tt.Frame()
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleMenu, "H1"); open {
		t.Fatal("collapsing formatting toolbar left H1 heading menu orphaned")
	}
	if _, ok := tt.AccessNamed("Bold"); ok {
		t.Fatal("expected Bold absent after collapsing with heading menu open")
	}

	// ModeSource disables Format toggle and hides floating formatting pill.
	state.SetFormattingOpen(true)
	state.SetMode(markdowneditor.ModeSource)
	tt.Frame()
	if fmtBtn, ok := tt.AccessNamed("Format"); !ok || !fmtBtn.Disabled {
		t.Fatalf("expected Format toggle disabled in ModeSource (ok=%v disabled=%v)", ok, fmtBtn.Disabled)
	}
	if _, ok := tt.AccessNamed("Bold"); ok {
		t.Fatal("expected floating format pill hidden in ModeSource")
	}
	state.SetMode(markdowneditor.ModeRich)
	tt.Frame()

	// Collapsing while a keyboard-opened heading dropdown holds overlay focus
	// also dismisses the menu and restores focus to Format toggle.
	settleFrames(tt, 4)
	tabIntoPill()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleMenu, "H1"); !open {
		t.Fatalf("expected keyboard Enter on H1 to open heading menu (focused=%v)", focusedNames(tt))
	}
	state.SetFormattingOpen(false)
	tt.Frame()
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleMenu, "H1"); open {
		t.Fatal("collapsing formatting toolbar left keyboard-opened H1 menu orphaned")
	}
	if toggle, ok := tt.AccessNamed("Format"); !ok || !toggle.Focused {
		t.Fatalf("expected collapsing keyboard-opened H1 menu to restore focus to Format toggle (ok=%v focused=%v allFocused=%v)", ok, toggle.Focused, focusedNames(tt))
	}

	// Collapsing while focus is on the editor canvas must NOT steal focus away.
	state.SetFormattingOpen(true)
	tt.Frame()
	settleFrames(tt, 4)
	ed, ok := tt.AccessNamed("Markdown editor")
	if !ok {
		t.Fatal("missing Markdown editor accessibility node")
	}
	tt.ClickAt(ui.Point{X: ed.Bounds.X + 16, Y: ed.Bounds.Y + 16})
	tt.Frame()
	state.SetFormattingOpen(false)
	tt.Frame()
	tt.Frame()
	if edAfter, ok := tt.AccessNamed("Markdown editor"); !ok || !edAfter.Focused {
		t.Fatalf("collapsing formatting stole focus from Markdown editor (ok=%v focused=%v)", ok, edAfter.Focused)
	}

	// Narrow width: collapsing while overflow menu is open dismisses the overflow menu cleanly.
	var narrowState markdowneditor.State
	narrowState.SetMarkdown("# Title\n\nBody\n")
	ttNarrow := mountEditor(t, theme.AppearanceLight, &narrowState, markdowneditor.Options{
		FormattingDefaultOpen: true,
		OnSave:                func(string) {},
	}, 420, 420)
	settleFrames(ttNarrow, 6)
	var moreName string
	for _, info := range ttNarrow.AccessAll() {
		if info.Role == ui.RoleMenuButton && info.Name != "H1" {
			moreName = info.Name
			break
		}
	}
	if moreName == "" {
		t.Fatal("expected narrow expanded formatting toolbar to expose an overflow menu button")
	}
	if err := ttNarrow.Click(moreName); err != nil {
		t.Fatalf("failed to open overflow menu %q: %v", moreName, err)
	}
	ttNarrow.Frame()
	hasOpenMenu := false
	for _, info := range ttNarrow.AccessAll() {
		if info.Role == ui.RoleMenu {
			hasOpenMenu = true
			break
		}
	}
	if !hasOpenMenu {
		t.Fatal("expected overflow RoleMenu to be open")
	}
	narrowState.SetFormattingOpen(false)
	ttNarrow.Frame()
	ttNarrow.Frame()
	for _, info := range ttNarrow.AccessAll() {
		if info.Role == ui.RoleMenu {
			t.Fatalf("collapsing narrow toolbar left orphaned overflow menu: %+v", info)
		}
	}
}

func TestFormattingDefaultOpenAndPreMountPrecedence(t *testing.T) {
	// (a) FormattingDefaultOpen: true starts expanded, and user collapse sticks across frames.
	var sDefault markdowneditor.State
	sDefault.SetMarkdown("# Heading\n")
	ttDefault := mountEditor(t, theme.AppearanceLight, &sDefault, markdowneditor.Options{
		FormattingDefaultOpen: true,
	}, 1000, 440)
	settleFrames(ttDefault, 4)
	if !sDefault.FormattingOpen() {
		t.Fatal("expected FormattingDefaultOpen=true to start expanded")
	}
	if _, ok := ttDefault.AccessNamed("Bold"); !ok {
		t.Fatal("expected Bold visible when FormattingDefaultOpen=true")
	}
	if err := ttDefault.Click("Format"); err != nil {
		t.Fatalf("failed to collapse FormattingDefaultOpen editor: %v", err)
	}
	ttDefault.Frame()
	if sDefault.FormattingOpen() {
		t.Fatal("FormattingDefaultOpen=true re-opened formatting after user collapsed it")
	}

	// (b) SetFormattingOpen(true) before first mount overrides zero FormattingDefaultOpen.
	var sPreOpen markdowneditor.State
	sPreOpen.SetMarkdown("Hello")
	sPreOpen.SetFormattingOpen(true)
	ttPreOpen := mountEditor(t, theme.AppearanceDark, &sPreOpen, markdowneditor.Options{}, 1000, 440)
	settleFrames(ttPreOpen, 4)
	if !sPreOpen.FormattingOpen() {
		t.Fatal("first mount overwrote caller SetFormattingOpen(true)")
	}
	if _, ok := ttPreOpen.AccessNamed("Bold"); !ok {
		t.Fatal("expected Bold visible when SetFormattingOpen(true) called before first mount")
	}

	// (c) SetFormattingOpen(false) before first mount overrides FormattingDefaultOpen: true.
	var sPreClosed markdowneditor.State
	sPreClosed.SetMarkdown("Hello")
	sPreClosed.SetFormattingOpen(false)
	ttPreClosed := mountEditor(t, theme.AppearanceBlack, &sPreClosed, markdowneditor.Options{
		FormattingDefaultOpen: true,
	}, 1000, 440)
	settleFrames(ttPreClosed, 4)
	if sPreClosed.FormattingOpen() {
		t.Fatal("first mount overwrote caller SetFormattingOpen(false)")
	}
	if _, ok := ttPreClosed.AccessNamed("Bold"); ok {
		t.Fatal("expected Bold hidden when SetFormattingOpen(false) called before first mount")
	}

	// (d) Close() preserves FormattingOpen while dismissing open toolbar menus.
	sPreOpen.SetMarkdown("# One\n")
	ttPreOpen.Frame()
	if err := ttPreOpen.Click("H1"); err != nil {
		t.Fatalf("failed to open H1 menu: %v", err)
	}
	ttPreOpen.Frame()
	sPreOpen.Dismiss()
	ttPreOpen.Frame()
	if !sPreOpen.FormattingOpen() {
		t.Fatal("Close() reset FormattingOpen() preference")
	}
	if _, open := ttPreOpen.AccessByRole(ui.RoleMenu, "H1"); open {
		t.Fatal("Close() did not dismiss open H1 menu")
	}
}

func TestUndoRedoKeyboardShortcutsWhileCollapsed(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("Alpha")
	readOnly := ui.NewSignal(false)
	outerUndo := 0
	outerRedo := 0
	var changes []string

	tt := testkit.New(t, func() {
		ui.Shortcut(ui.Cmd, ui.KeyZ, func() { outerUndo++ })
		ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyZ, func() { outerRedo++ })
		shell := ui.Column().Style(s.Size(s.Fill))
		shell.OnShortcut(ui.Cmd, ui.KeyZ, func() { outerUndo++ }).
			OnShortcut(ui.Cmd|ui.Shift, ui.KeyZ, func() { outerRedo++ })
		shell.Children(func() {
			markdowneditor.MarkdownEditor(&state, markdowneditor.Options{
				Height:   400,
				ReadOnly: readOnly.Get,
				OnChange: func(md string) { changes = append(changes, md) },
			})
		})
	}, testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark}), testkit.WithSize(960, 480), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	if state.FormattingOpen() {
		t.Fatal("expected formatting pill to start collapsed")
	}
	if redoBtn, ok := tt.AccessNamed("Redo"); !ok || !redoBtn.Disabled {
		t.Fatalf("expected paired Redo button present and disabled before undo (ok=%v disabled=%v)", ok, redoBtn.Disabled)
	}

	// Focus rich canvas and make two distinct undo steps.
	ed, ok := tt.AccessNamed("Markdown editor")
	if !ok {
		t.Fatal("missing Markdown editor")
	}
	tt.ClickAt(ui.Point{X: ed.Bounds.X + 80, Y: ed.Bounds.Y + 16})
	tt.Type(" one")
	tt.Frame()
	state.Document().BreakUndoCoalescing()
	tt.Type(" two")
	tt.Frame()
	if got := state.Markdown(); got != "Alpha one two" {
		t.Fatalf("setup markdown = %q, want %q", got, "Alpha one two")
	}

	// Single Cmd+Z undoes exactly one step (no double-undo) and fires OnChange once.
	beforeChanges := len(changes)
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if got := state.Markdown(); got != "Alpha one" {
		t.Fatalf("after Cmd+Z markdown = %q, want %q", got, "Alpha one")
	}
	if len(changes) != beforeChanges+1 {
		t.Fatalf("OnChange count delta after Cmd+Z = %d, want 1", len(changes)-beforeChanges)
	}
	if outerUndo != 0 || outerRedo != 0 {
		t.Fatalf("outer host undo/redo fired while editor focused: undo=%d redo=%d", outerUndo, outerRedo)
	}

	// Cmd+Shift+Z redoes while formatting strip (and Redo button) is unmounted.
	beforeChanges = len(changes)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	tt.Frame()
	if got := state.Markdown(); got != "Alpha one two" {
		t.Fatalf("after Cmd+Shift+Z markdown = %q, want %q", got, "Alpha one two")
	}
	if len(changes) != beforeChanges+1 {
		t.Fatalf("OnChange count delta after Cmd+Shift+Z = %d, want 1", len(changes)-beforeChanges)
	}

	// Undo/Redo via Ctrl+Z / Ctrl+Shift+Z also work when focus sits on a toolbar button (Undo).
	if err := tt.Click("Undo"); err != nil {
		t.Fatalf("failed to click Undo button: %v", err)
	}
	tt.Frame()
	if got := state.Markdown(); got != "Alpha one" {
		t.Fatalf("after clicking Undo button markdown = %q, want %q", got, "Alpha one")
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	tt.Frame()
	if got := state.Markdown(); got != "Alpha one two" {
		t.Fatalf("after Ctrl+Shift+Z with toolbar focus markdown = %q, want %q", got, "Alpha one two")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	tt.Frame()
	if got := state.Markdown(); got != "Alpha one" {
		t.Fatalf("after Ctrl+Z with toolbar focus markdown = %q, want %q", got, "Alpha one")
	}

	// While Link popover is open, Cmd+Z must NOT undo the underlying document.
	tt.ClickAt(ui.Point{X: ed.Bounds.X + 16, Y: ed.Bounds.Y + 16})
	state.Document().SetSelection(0, 5)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	if !tt.HasText("Insert link") {
		t.Fatal("expected Link popover to open on Cmd+K while collapsed")
	}
	tt.Type("https://example.test")
	tt.Frame()
	beforeLinkMD := state.Markdown()
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if state.Markdown() != beforeLinkMD {
		t.Fatalf("Cmd+Z inside link popover altered document: got %q, want %q", state.Markdown(), beforeLinkMD)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// ModeSource undo & redo while formatting strip stays collapsed.
	state.SetMode(markdowneditor.ModeSource)
	tt.Frame()
	src, ok := tt.AccessNamed("Markdown source editor")
	if !ok {
		t.Fatal("missing source editor")
	}
	tt.ClickAt(ui.Point{X: src.Bounds.X + 80, Y: src.Bounds.Y + 16})
	tt.Type(" src")
	tt.Frame()
	withSrc := state.Markdown()
	if !strings.Contains(withSrc, "src") {
		t.Fatalf("source edit missing: %q", withSrc)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if state.Markdown() == withSrc {
		t.Fatalf("Cmd+Z in ModeSource did not undo while collapsed: %q", state.Markdown())
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	tt.Frame()
	if state.Markdown() != withSrc {
		t.Fatalf("Cmd+Shift+Z in ModeSource did not redo while collapsed: got %q, want %q", state.Markdown(), withSrc)
	}

	// In ReadOnly mode, editor must not hijack outer host undo shortcut.
	state.SetMode(markdowneditor.ModeRich)
	readOnly.Set(true)
	tt.Frame()
	tt.ClickAt(ui.Point{X: ed.Bounds.X + 16, Y: ed.Bounds.Y + 16})
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if outerUndo != 1 {
		t.Fatalf("expected outer host Cmd+Z to fire in ReadOnly mode, outerUndo=%d", outerUndo)
	}
}

func TestCompactIconSaveButtonSemantics(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("Clean note\n")
	readOnly := ui.NewSignal(false)
	var saved []string

	tt := testkit.New(t, func() {
		markdowneditor.MarkdownEditor(&state, markdowneditor.Options{
			ReadOnly: readOnly.Get,
			OnSave:   func(md string) { saved = append(saved, md) },
		})
	}, testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight}), testkit.WithSize(900, 420), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	saveInfo, ok := tt.AccessNamed("Save")
	if !ok {
		t.Fatal("missing accessible Save icon button")
	}
	if !saveInfo.Disabled {
		t.Fatal("expected Save icon button disabled when document is clean")
	}
	if saveInfo.Bounds.W != theme.ControlHeightCompact || saveInfo.Bounds.H != theme.ControlHeightCompact {
		t.Fatalf("expected compact square Save icon button bounds (%.0fx%.0f), got %+v",
			theme.ControlHeightCompact, theme.ControlHeightCompact, saveInfo.Bounds)
	}
	if !strings.Contains(saveInfo.Description, "Save (") || !strings.Contains(saveInfo.Description, "S)") {
		t.Fatalf("expected Save tooltip shortcut hint in description, got %q", saveInfo.Description)
	}

	// Clicking clean disabled Save must not fire OnSave.
	_ = tt.Click("Save")
	tt.Frame()
	if len(saved) != 0 {
		t.Fatalf("disabled Save fired OnSave: %v", saved)
	}

	// Dirty document enables Save and fires OnSave on click.
	state.Document().Edit(func(e *richtext.Edit) {
		e.ReplaceString(0, 0, "Updated ", richtext.Attributes{})
	})
	tt.Frame()
	saveInfo, ok = tt.AccessNamed("Save")
	if !ok || saveInfo.Disabled {
		t.Fatalf("expected Save icon button enabled when dirty (ok=%v disabled=%v)", ok, saveInfo.Disabled)
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatalf("failed to click enabled Save icon button: %v", err)
	}
	if len(saved) != 1 || !strings.HasPrefix(saved[0], "Updated Clean note") {
		t.Fatalf("unexpected OnSave payload: %v", saved)
	}

	// ReadOnly disables Save even while dirty.
	readOnly.Set(true)
	tt.Frame()
	if roInfo, ok := tt.AccessNamed("Save"); !ok || !roInfo.Disabled {
		t.Fatalf("expected Save disabled in ReadOnly mode while dirty (ok=%v disabled=%v)", ok, roInfo.Disabled)
	}

	// Localized zh-Hans accessible name and tooltip.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	zhSave, ok := tt.AccessNamed("保存")
	if !ok {
		t.Fatal("missing zh-Hans accessible label for Save icon button")
	}
	if !strings.Contains(zhSave.Description, "保存 (") {
		t.Fatalf("expected zh-Hans Save tooltip shortcut hint, got %q", zhSave.Description)
	}
}

func TestExpandedAndCollapsedZeroIdleFramesAcrossAppearances(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"oled", theme.AppearanceBlack},
	}
	for _, tc := range modes {
		t.Run(tc.name, func(t *testing.T) {
			var state markdowneditor.State
			state.SetMarkdown("# Title\n\nBody paragraph.\n")
			tt := mountEditor(t, tc.mode, &state, markdowneditor.Options{
				Height: 420,
				OnSave: func(string) {},
			}, 1020, 500)
			settleFrames(tt, 8)
			if tt.FrameRequested() {
				t.Fatalf("%s collapsed toolbar left idle animation frame pending", tc.name)
			}

			if err := tt.Click("Format"); err != nil {
				t.Fatalf("%s: failed to expand toolbar: %v", tc.name, err)
			}
			settleFrames(tt, 8)
			if tt.FrameRequested() {
				t.Fatalf("%s expanded toolbar left idle animation frame pending", tc.name)
			}

			if err := tt.Click("Format"); err != nil {
				t.Fatalf("%s: failed to collapse toolbar: %v", tc.name, err)
			}
			settleFrames(tt, 8)
			if tt.FrameRequested() {
				t.Fatalf("%s re-collapsed toolbar left idle animation frame pending", tc.name)
			}
		})
	}
}

func TestUnifiedHeaderOptionsAndSourcePrefsPreservation(t *testing.T) {
	var state markdowneditor.State
	raw := "---\nauthor: dev\n---\n\nHello world\n"
	state.SetMarkdown(raw)
	if !strings.Contains(state.Frontmatter(), "author: dev") {
		t.Fatalf("Frontmatter() = %q, want author: dev", state.Frontmatter())
	}

	// SourceState initializes SoftWrap: true once and preserves caller edits across mode switches and SetMarkdown.
	src := state.SourceState()
	if src == nil || !src.SoftWrap {
		t.Fatalf("expected SourceState() initialized with SoftWrap=true, got %+v", src)
	}
	src.SoftWrap = false
	src.LineNumbers = editor.LineNumbersOff
	src.NoIndentGuides = true
	src.Whitespace = editor.WhitespaceAll
	src.TabSize = 2

	state.SetMode(markdowneditor.ModeSource)
	state.SetMode(markdowneditor.ModeRich)
	state.SetMarkdown("---\ntitle: Reloaded\n---\n\nBody\n")
	state.SetMode(markdowneditor.ModeSource)
	srcAfter := state.SourceState()
	if srcAfter.SoftWrap || srcAfter.LineNumbers != editor.LineNumbersOff || !srcAfter.NoIndentGuides || srcAfter.Whitespace != editor.WhitespaceAll || srcAfter.TabSize != 2 {
		t.Fatalf("source editor preferences were overwritten across mode switch / SetMarkdown: %+v", srcAfter)
	}
	state.SetMode(markdowneditor.ModeRich)

	autoSave := ui.NewSignal(false)
	hideClean := true
	savedCount := 0

	wide := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Show(wide, func() {
			markdowneditor.MarkdownEditor(&state, markdowneditor.Options{
				Frameless:         true,
				HideSaveWhenClean: hideClean,
				AutoSave:          autoSave.Get,
				Leading: func() {
					ui.Text("doc.md")
				},
				LeadingActions: func() {
					ui.Text("LeadAct")
				},
				TrailingActions: func() {
					ui.Text("TrailAct")
				},
				OnSave: func(string) { savedCount++ },
			})
		})
	}, testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight}), testkit.WithSize(640, 420), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	for _, want := range []string{"doc.md", "LeadAct", "TrailAct"} {
		if !tt.HasText(want) {
			t.Fatalf("missing host slot text %q; texts=%v", want, tt.Texts())
		}
	}
	// HideSaveWhenClean omits disabled Save icon while clean.
	if _, ok := tt.AccessNamed("Save"); ok {
		t.Fatal("expected Save hidden while clean with HideSaveWhenClean=true")
	}
	// Make dirty: Save appears and status shows Unsaved.
	state.Document().Edit(func(e *richtext.Edit) {
		e.ReplaceString(0, 0, "Edit ", richtext.Attributes{})
	})
	tt.Frame()
	if saveBtn, ok := tt.AccessNamed("Save"); !ok || saveBtn.Disabled {
		t.Fatalf("expected enabled Save when dirty (ok=%v disabled=%v)", ok, saveBtn.Disabled)
	}
	if !tt.HasText("Unsaved") {
		t.Fatal("expected Unsaved indicator in status bar when AutoSave=false")
	}

	// AutoSave suppresses Save button and shows Auto-save in status bar instead of Unsaved.
	autoSave.Set(true)
	tt.Frame()
	if _, ok := tt.AccessNamed("Save"); ok {
		t.Fatal("expected Save button suppressed when AutoSave=true")
	}
	if !tt.HasText("Auto-save") || tt.HasText("Unsaved") {
		t.Fatalf("expected Auto-save indicator instead of Unsaved; texts=%v", tt.Texts())
	}

	// Narrow header (< 420 DIP) with Leading auto-compacts mode switch to single icon toggle.
	wide.Set(false)
	tt.Frame()
	ttNarrow := testkit.New(t, func() {
		markdowneditor.MarkdownEditor(&state, markdowneditor.Options{
			Frameless: true,
			Leading: func() {
				ui.Text("narrow.md")
			},
		})
	}, testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark}), testkit.WithSize(360, 420)).Tester
	ttNarrow.SetLocale("en")
	settleFrames(ttNarrow, 4)
	if _, ok := ttNarrow.AccessByRole(ui.RoleRadio, "Rich"); ok {
		t.Fatal("expected segmented mode switch auto-compacted below 420 DIP when Leading != nil")
	}
	compactToggle, ok := ttNarrow.AccessByRole(ui.RoleButton, "Switch to Source")
	if !ok || compactToggle.Bounds.W > 30 {
		t.Fatalf("expected single compact Switch to Source icon button below 420 DIP, got ok=%v bounds=%+v", ok, compactToggle.Bounds)
	}
	if err := ttNarrow.Click("Switch to Source"); err != nil {
		t.Fatalf("click compact mode toggle: %v", err)
	}
	ttNarrow.Frame()
	if state.Mode() != markdowneditor.ModeSource {
		t.Fatalf("mode = %q after compact toggle click, want source", state.Mode())
	}
	if _, ok := ttNarrow.AccessByRole(ui.RoleButton, "Switch to Rich"); !ok {
		t.Fatal("expected compact toggle label Switch to Rich in ModeSource")
	}
	_ = savedCount
}

func TestToolbarButtonsSingleDescriptionWithoutDuplication(t *testing.T) {
	var state markdowneditor.State
	state.SetMarkdown("# Clean note\n")
	tt := mountEditor(t, theme.AppearanceDark, &state, markdowneditor.Options{
		OnSave: func(string) {},
	}, 900, 420)

	undoHint, redoHint, saveHint := "Ctrl+Z", "Ctrl+Shift+Z", "Ctrl+S"
	if runtime.GOOS == "darwin" {
		undoHint, redoHint, saveHint = "⌘Z", "⇧⌘Z", "⌘S"
	}

	// Disabled state (clean document, empty history): descriptions remain populated and non-duplicated.
	for _, tc := range []struct {
		name string
		want string
	}{
		{"Undo", "Undo (" + undoHint + ")"},
		{"Redo", "Redo (" + redoHint + ")"},
		{"Save", "Save (" + saveHint + ")"},
	} {
		info, ok := tt.AccessNamed(tc.name)
		if !ok {
			t.Fatalf("missing toolbar button %q", tc.name)
		}
		if info.Description != tc.want {
			t.Fatalf("disabled %q Description = %q, want single %q", tc.name, info.Description, tc.want)
		}
	}

	// Enabled state after edit + undo: still single non-duplicated descriptions.
	state.Document().Edit(func(e *richtext.Edit) {
		e.ReplaceString(0, 0, "Edit ", richtext.Attributes{})
	})
	tt.Frame()
	if saveInfo, ok := tt.AccessNamed("Save"); !ok || saveInfo.Disabled || saveInfo.Description != "Save ("+saveHint+")" {
		t.Fatalf("enabled Save = (%+v, ok=%v), want single %q", saveInfo, ok, "Save ("+saveHint+")")
	}
	if undoInfo, ok := tt.AccessNamed("Undo"); !ok || undoInfo.Disabled || undoInfo.Description != "Undo ("+undoHint+")" {
		t.Fatalf("enabled Undo = (%+v, ok=%v), want single %q", undoInfo, ok, "Undo ("+undoHint+")")
	}

	// Locale switch to zh-Hans keeps single localized shortcut hint without duplication.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	for _, tc := range []struct {
		name string
		want string
	}{
		{"撤销", "撤销 (" + undoHint + ")"},
		{"重做", "重做 (" + redoHint + ")"},
		{"保存", "保存 (" + saveHint + ")"},
	} {
		info, ok := tt.AccessNamed(tc.name)
		if !ok {
			t.Fatalf("missing zh-Hans toolbar button %q", tc.name)
		}
		if info.Description != tc.want {
			t.Fatalf("zh-Hans %q Description = %q, want single %q", tc.name, info.Description, tc.want)
		}
	}
}

func TestFloatingFormatBarAlignsWithTriggerSide(t *testing.T) {
	findFormatPill := func(t *testing.T, tt *ui.Tester) ui.AccessInfo {
		t.Helper()
		closeBtn, ok := tt.AccessNamed("Close formatting controls")
		if !ok {
			t.Fatal("missing Close formatting controls button")
		}
		boldBtn, ok := tt.AccessNamed("Bold")
		if !ok {
			t.Fatal("missing Bold button in floating format bar")
		}
		x0 := min(boldBtn.Bounds.X, closeBtn.Bounds.X)
		x1 := max(boldBtn.Bounds.X+boldBtn.Bounds.W, closeBtn.Bounds.X+closeBtn.Bounds.W)
		return ui.AccessInfo{Bounds: ui.Rect{X: x0, Y: boldBtn.Bounds.Y, W: x1 - x0, H: boldBtn.Bounds.H}}
	}

	t.Run("default-leading-start-ltr", func(t *testing.T) {
		var state markdowneditor.State
		state.SetMarkdown("# Title\n\nBody\n")
		tt := mountEditor(t, theme.AppearanceDark, &state, markdowneditor.Options{
			OnSave: func(string) {},
		}, 1100, 480)
		fmtBtn, ok := tt.AccessNamed("Format")
		if !ok {
			t.Fatal("missing Format toggle")
		}
		if err := tt.Click("Format"); err != nil {
			t.Fatalf("click Format: %v", err)
		}
		settleFrames(tt, 4)
		pill := findFormatPill(t, tt)
		// Trigger is on the left; floating format bar must anchor near start (not pinned to right edge ~700+).
		if pill.Bounds.X > 160 || math.Abs(float64(pill.Bounds.X-fmtBtn.Bounds.X)) > 160 {
			t.Fatalf("floating format bar detached from start-side Format trigger: trigger=%+v pill=%+v", fmtBtn.Bounds, pill.Bounds)
		}
	})

	t.Run("default-leading-start-rtl", func(t *testing.T) {
		var state markdowneditor.State
		state.SetMarkdown("# Title\n\nBody\n")
		tt := mountEditor(t, theme.AppearanceDark, &state, markdowneditor.Options{
			OnSave: func(string) {},
		}, 1100, 480)
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		fmtBtn, ok := tt.AccessNamed("Format")
		if !ok {
			t.Fatal("missing Format toggle in RTL")
		}
		if err := tt.Click("Format"); err != nil {
			t.Fatalf("click Format in RTL: %v", err)
		}
		settleFrames(tt, 4)
		pill := findFormatPill(t, tt)
		pillRight := pill.Bounds.X + pill.Bounds.W
		if pillRight < 940 || math.Abs(float64(pillRight-(fmtBtn.Bounds.X+fmtBtn.Bounds.W))) > 160 {
			t.Fatalf("RTL floating format bar detached from start-side Format trigger: trigger=%+v pill=%+v", fmtBtn.Bounds, pill.Bounds)
		}
	})

	t.Run("custom-leading-end-ltr", func(t *testing.T) {
		var state markdowneditor.State
		state.SetMarkdown("# Title\n\nBody\n")
		tt := mountEditor(t, theme.AppearanceDark, &state, markdowneditor.Options{
			Leading: func() { ui.Text("notes.md") },
			OnSave:  func(string) {},
		}, 1100, 480)
		fmtBtn, ok := tt.AccessNamed("Format")
		if !ok {
			t.Fatal("missing Format toggle with custom Leading")
		}
		if err := tt.Click("Format"); err != nil {
			t.Fatalf("click Format with Leading: %v", err)
		}
		settleFrames(tt, 4)
		pill := findFormatPill(t, tt)
		// With Leading != nil, Format sits in the trailing cluster; pill anchors on the end side.
		if pill.Bounds.X+pill.Bounds.W < 900 || fmtBtn.Bounds.X < 600 {
			t.Fatalf("custom-Leading floating format bar not anchored on end side: trigger=%+v pill=%+v", fmtBtn.Bounds, pill.Bounds)
		}
	})
}

func TestLinkOutsideFocus(t *testing.T) {
	var state markdowneditor.State
	var editor, blank ui.Element
	state.SetMarkdown("guide")
	other := ui.NewSignal("")
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.ScrollView().Focusable().Style(s.Width(s.Fill), s.Height(450)).Children(func() {
				ui.TextInput(other).Label("Outside").Style(s.Height(36))
				editor = markdowneditor.MarkdownEditor(&state, markdowneditor.Options{Height: 380})
				ui.Box().Style(s.Width(s.Fill), s.Height(200))
			})
			blank = ui.Box().Style(s.Width(s.Fill), s.Height(50))
		})
	}, testkit.WithSize(920, 500), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	tt.Frame()
	for _, target := range []string{"blank", "header", "status", "format", "field"} {
		focus(t, tt, "Markdown editor")
		tt.Key(ui.Ctrl, ui.KeyK)
		tt.Frame()
		if !tt.HasText("Insert link") {
			t.Fatal("link did not open")
		}
		switch target {
		case "field":
			if err := tt.Click("Outside"); err != nil {
				t.Fatal(err)
			}
		case "blank":
			tt.ClickAt(blank.Bounds().Center())
		case "format":
			if err := tt.Click("Format"); err != nil {
				t.Fatal(err)
			}
		case "status":
			b := editor.Bounds()
			tt.ClickAt(ui.Point{X: b.Center().X, Y: b.Y + b.H - 12})
		case "header":
			header := editor.Bounds()
			header.H = 36
			tt.ClickAt(header.Center())
		}
		tt.Frame()
		tt.Frame()
		if tt.HasText("Insert link") {
			t.Fatal("link still open")
		}
		before := state.Markdown()
		tt.Type("x")
		tt.Frame()
		if target == "field" && (other.Peek() != "x" || before != state.Markdown()) {
			t.Errorf("outside input received %q", other.Peek())
		}
		if target != "field" && state.Markdown() == before {
			t.Errorf("%s dismissal lost typing focus", target)
		}
	}
}

func TestLinkDismissalKeepsHostInput(t *testing.T) {
	for _, target := range []string{"anchor then button", "slot button", "slot selectable"} {
		t.Run(target, func(t *testing.T) {
			var state markdowneditor.State
			state.SetMarkdown("guide")
			var outside ui.Element
			presses := 0
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill)).Children(func() {
					if target == "slot selectable" {
						outside = ui.Text("Outside").Selectable()
					} else {
						outside = ui.Button("Outside")
					}
					root := markdowneditor.MarkdownEditor(&state, markdowneditor.Options{Height: 380, Actions: func() {
						ui.Button("Move focus").OnPointer(func(e ui.PointerEvent) {
							if e.Kind == ui.PointerPress {
								outside.Focus()
							}
						})
					}})
					root.ObserveInput(func(e ui.InputEvent) {
						if e.Kind == ui.InputPointerDown {
							presses++
						}
					})
				})
			}, testkit.WithSize(920, 500), testkit.WithReduceMotion(true)).Tester
			tt.SetLocale("en")
			tt.Frame()
			focus(t, tt, "Markdown editor")
			tt.Key(ui.Ctrl, ui.KeyK)
			tt.Frame()
			tt.Frame()
			if !tt.HasText("Insert link") {
				t.Fatal("link did not open")
			}
			if target == "anchor then button" {
				caret, ok := state.Document().CaretRect()
				if !ok {
					t.Fatal("missing caret")
				}
				bounds := access(t, tt, "Markdown editor").Bounds
				tt.ClickAt(ui.Point{X: bounds.X + caret.X + 0.5, Y: bounds.Y + caret.Y + caret.H/2})
				tt.Frame()
				if !tt.HasText("Insert link") {
					t.Fatal("anchor closed the link")
				}
				tt.ClickAt(outside.Bounds().Center())
			} else if err := tt.Click("Move focus"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Frame()
			if presses != 1 {
				t.Errorf("host observed %d presses", presses)
			}
			if tt.HasText("Insert link") || !outside.Focused() {
				t.Errorf("open=%t, outside focus=%t, editor focus=%t", tt.HasText("Insert link"), outside.Focused(), tt.Focused("Markdown editor"))
			}
		})
	}
}

func TestFormatBarClearsFirstLine(t *testing.T) {
	var st markdowneditor.State
	st.SetMarkdown("# Title")
	tt := mountEditor(t, theme.AppearanceDark, &st, markdowneditor.Options{Label: prop.Str("Draft"), FormattingDefaultOpen: true}, 940, 500)
	b := access(t, tt, "Bold").Bounds
	first := st.Document().VisibleParagraphs()[0]
	if top := access(t, tt, "Draft").Bounds.Y + first.Top; top < b.Y+b.H {
		t.Fatalf("first line at %g under formatting control %v", top, b)
	}
}
