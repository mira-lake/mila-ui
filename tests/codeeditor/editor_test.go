package codeeditor_test

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func focusNativeCode(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("missing native editor %q", label)
	}
	tt.Press(ui.Point{X: a.Bounds.X + 80, Y: a.Bounds.Y + 12}, 0)
	tt.Release(ui.Point{X: a.Bounds.X + 80, Y: a.Bounds.Y + 12})
}

func TestCodeEditorDefaultAccessibleLabelFollowsLocale(t *testing.T) {
	var s editor.State
	label := ui.NewSignal("")
	rev := ui.NewSignal(uint64(0))
	o := codeeditor.Options{Label: label.Get, Revision: rev.Get}
	tt := testkit.New(t, func() { codeeditor.CodeEditor(&s, o) }, testkit.WithSize(550, 480))
	tt.SetLocale("en")
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Code editor"); !ok {
		t.Fatalf("missing live English editor label: %v", tt.Texts())
	}
	s.Label = "Caller buffer"
	rev.Set(1)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Caller buffer"); !ok {
		t.Fatal("default masked the native caller label")
	}
	label.Set("Caller view")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, "Caller view"); !ok || s.Label != "Caller buffer" {
		t.Fatal("explicit view label should win without changing the native caller label")
	}
}

func TestCodeEditorEditingUndoPresentationAndUnicodePosition(t *testing.T) {
	state := editor.State{Buffer: editor.NewBuffer("original\n")}
	type presentation struct {
		style    codeblock.CodeStyle
		mode     codeblock.CodeColorMode
		controls bool
	}
	pres := ui.NewSignal(presentation{codeblock.CodeStyleMila, codeblock.CodeColorAuto, true})
	tt := testkit.New(t, func() {
		ui.DynamicOn(pres.Get, func(p presentation) {
			codeeditor.CodeEditor(&state, codeeditor.Options{Title: prop.Str("sample"), Style: p.style, ColorMode: p.mode, Controls: p.controls, Copy: true})
		})
	}, testkit.WithSize(480, 500))
	buffer := state.Buffer
	focusNativeCode(t, tt.Tester, "sample")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("你好a")
	if state.Buffer.String() != "你好a" || !state.Buffer.CanUndo() {
		t.Fatal("native editing did not retain Unicode and undo")
	}
	state.Select(6, 6)
	state.Refresh()
	tt.Frame()
	if !tt.HasText("行 1 · 列 3") {
		t.Fatal("cursor status did not use Unicode scalar columns")
	}
	selected := state.Selection()
	pres.Set(presentation{codeblock.CodeStyleCatppuccin, codeblock.CodeColorDark, false})
	tt.Frame()
	if state.Buffer != buffer || state.Selection() != selected || !state.Buffer.CanUndo() {
		t.Fatal("presentation recreated native editor state")
	}
	focusNativeCode(t, tt.Tester, "sample")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if state.Buffer.String() != "original\n" {
		t.Fatalf("theme switch lost native undo: %q", state.Buffer.String())
	}
	tt.Key(ui.Ctrl, ui.KeyY)
	if state.Buffer.String() != "你好a" {
		t.Fatal("native redo failed")
	}
}

func TestCodeEditorReadonlyAndNativeBufferCopy(t *testing.T) {
	state := editor.State{Buffer: editor.NewBuffer("中文  \r\nnext\r\n"), ReadOnly: true}
	tt := testkit.New(t, func() {
		codeeditor.CodeEditor(&state, codeeditor.Options{Title: prop.Str("readonly"), Controls: true, Copy: true})
	}, testkit.WithSize(400, 460))
	focusNativeCode(t, tt.Tester, "readonly")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("overwrite")
	tt.Key(0, ui.KeyBackspace)
	if state.Buffer.String() != "中文  \nnext\n" {
		t.Fatal("read-only native state accepted edits")
	}
	before := state.Selection()
	tt.Click("复制编辑内容")
	if tt.Clipboard() != state.Buffer.String() || state.Selection() != before {
		t.Fatal("copy changed reading selection or used stale text")
	}
	tt.Advance(3 * time.Second)
	if tt.HasText("已复制编辑内容") {
		t.Fatal("copy confirmation did not expire")
	}
	state.ReadOnly = false
	state.Refresh()
	tt.Frame()
	focusNativeCode(t, tt.Tester, "readonly")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("editable")
	if state.Buffer.String() != "editable" {
		t.Fatal("restoring edit mode failed")
	}
}

func TestCodeEditorFindReplaceAndGotoNarrow(t *testing.T) {
	for _, width := range []int{280, 390, 720} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			state := editor.State{Buffer: editor.NewBuffer("cat dog cat\ncat\n")}
			tt := testkit.New(t, func() {
				codeeditor.CodeEditor(&state, codeeditor.Options{Title: prop.Str("replace"), Controls: true, Copy: true, Height: 260})
			}, testkit.WithSize(float32(width), 420))
			tt.Click("查找与替换")
			tt.Type("cat")
			if n, _ := state.FindMatches(); n != 3 {
				t.Fatalf("native find returned %d", n)
			}
			for _, label := range []string{"查找内容", "替换内容", "全部替换"} {
				r, ok := tt.Find(label)
				if !ok || r.W <= 0 || r.X < 0 || r.X+r.W > float32(width) {
					t.Fatalf("unreachable find control %q: %v", label, r)
				}
			}
			tt.Click("替换内容")
			tt.Type("owl")
			tt.Click("全部替换")
			if state.Buffer.String() != "owl dog owl\nowl\n" {
				t.Fatalf("native replacement failed: %q", state.Buffer.String())
			}
			tt.Key(0, ui.KeyEscape)
			tt.Key(ui.Ctrl, ui.KeyZ)
			if state.Buffer.String() != "cat dog cat\ncat\n" {
				t.Fatal("replace-all was not one native undo step")
			}
			tt.Click("跳转到行")
			tt.Type("2")
			tt.Key(0, ui.KeyEnter)
			if state.CursorPos().Line != 1 {
				t.Fatal("native go-to-line failed")
			}
		})
	}
}

func TestCodeEditorToolbarPanelsToggleAndTrackNativeClose(t *testing.T) {
	for _, panel := range []struct{ button, field, close string }{
		{"查找代码", "查找内容", "关闭查找"}, {"查找与替换", "替换内容", "关闭查找"}, {"跳转到行", "共 3 行", "关闭跳转到行"},
	} {
		t.Run(panel.button, func(t *testing.T) {
			state := editor.State{Buffer: editor.NewBuffer("alpha alpha\nsecond\n")}
			tt := testkit.New(t, func() {
				codeeditor.CodeEditor(&state, codeeditor.Options{Title: prop.Str("toggle.go"), Controls: true})
			}, testkit.WithSize(390, 480))
			click := func() {
				t.Helper()
				if err := tt.Click(panel.button); err != nil {
					t.Fatal(err)
				}
			}
			open := func() bool { _, ok := tt.Find(panel.field); return ok }
			click()
			if !open() {
				t.Fatal("first click did not open native panel")
			}
			if a, ok := tt.AccessByRole(ui.RoleButton, panel.button); !ok || !a.Checked || !a.Expanded {
				t.Fatal("open panel was not reflected by its toolbar button")
			}
			selection := state.Selection()
			click()
			if open() {
				t.Fatal("second click did not close native panel")
			}
			if a, ok := tt.AccessByRole(ui.RoleButton, panel.button); !ok || a.Checked || a.Expanded {
				t.Fatal("closed panel left its toolbar button active")
			}
			if state.Selection() != selection {
				t.Fatal("closing a panel collapsed the native selection")
			}
			click()
			tt.Key(0, ui.KeyEscape)
			if open() {
				t.Fatal("Escape did not close native panel")
			}
			click()
			if !open() {
				t.Fatal("toolbar disagreed with native Escape close")
			}
			if err := tt.Click(panel.close); err != nil {
				t.Fatal(err)
			}
			click()
			if !open() {
				t.Fatal("toolbar disagreed with native close button")
			}
		})
	}
}

func TestCodeEditorToolbarSwitchesPanelsAndPreservesEditing(t *testing.T) {
	state := editor.State{Buffer: editor.NewBuffer("alpha alpha\nsecond\n")}
	tt := testkit.New(t, func() {
		codeeditor.CodeEditor(&state, codeeditor.Options{Title: prop.Str("switch.go"), Controls: true})
	}, testkit.WithSize(390, 480))
	focusNativeCode(t, tt.Tester, "switch.go")
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("draft")
	tt.Key(ui.Ctrl, ui.KeyF)
	if _, ok := tt.Find("查找内容"); !ok {
		t.Fatal("native shortcut did not open search")
	}
	tt.Click("查找代码")
	if _, ok := tt.Find("查找内容"); ok {
		t.Fatal("toolbar did not close keyboard-opened search")
	}
	tt.Click("查找代码")
	tt.Click("跳转到行")
	if _, ok := tt.Find("查找内容"); ok {
		t.Fatal("switching to line navigation left search open")
	}
	tt.Click("查找与替换")
	if _, ok := tt.Find("共 3 行"); ok {
		t.Fatal("switching to replace left line navigation open")
	}
	if _, ok := tt.Find("替换内容"); !ok {
		t.Fatal("replace did not open")
	}
	tt.Click("查找与替换")
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("!")
	if !strings.HasSuffix(state.Buffer.String(), "draft!") || !state.Buffer.CanUndo() {
		t.Fatal("panel close lost editing focus, draft or undo")
	}
	wrap, numbers := state.SoftWrap, state.LineNumbers
	for range 2 {
		tt.Click("自动换行")
		tt.Click("显示行号")
	}
	if state.SoftWrap != wrap || state.LineNumbers != numbers {
		t.Fatal("wrap/line-number toggles did not return to their original state")
	}
	state.LineNumbers = editor.LineNumbersRelative
	state.Refresh()
	tt.Frame()
	for range 2 {
		tt.Click("显示行号")
	}
	if state.LineNumbers != editor.LineNumbersRelative {
		t.Fatal("line-number toggle lost the host's relative mode")
	}
}

func TestCodeEditorMultipleCaretsAndSharedUndo(t *testing.T) {
	buffer := editor.NewBuffer("red red red")
	left, right := editor.State{Buffer: buffer}, editor.State{Buffer: buffer, SoftWrap: true}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			codeeditor.CodeEditor(&left, codeeditor.Options{Title: prop.Str("left"), Height: 100, Controls: true})
			codeeditor.CodeEditor(&right, codeeditor.Options{Title: prop.Str("right"), Height: 100, Controls: true})
		})
	}, testkit.WithSize(600, 520))
	focusNativeCode(t, tt.Tester, "left")
	left.Select(0, 3)
	left.Run(editor.SelectAllMatches)
	tt.Frame()
	tt.Type("blue")
	if buffer.String() != "blue blue blue" || len(left.Selections()) != 3 {
		t.Fatal("native multi-cursor edit failed")
	}
	focusNativeCode(t, tt.Tester, "right")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if left.Buffer != right.Buffer || buffer.String() != "red red red" || left.SoftWrap || !right.SoftWrap {
		t.Fatal("shared buffer lost common undo or independent views")
	}
}

func TestCodeEditorSaveIntentIsScopedAndHostGated(t *testing.T) {
	left, right := editor.State{Buffer: editor.NewBuffer("left")}, editor.State{Buffer: editor.NewBuffer("right")}
	left.Buffer.Set("left draft")
	right.Buffer.Set("right draft")
	calls := [2]int{}
	blocked := ui.NewSignal(false)
	hostModified := true
	leftRevision, rightRevision := ui.NewSignal(uint64(0)), ui.NewSignal(uint64(0))
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			codeeditor.CodeEditor(&left, codeeditor.Options{Title: prop.Str("left"), Height: 100, Modified: func() bool { return hostModified }, Revision: leftRevision.Get, SaveDisabled: blocked.Get, OnSave: func() { calls[0]++ }})
			codeeditor.CodeEditor(&right, codeeditor.Options{Title: prop.Str("right"), Height: 100, HideStatus: true, Revision: rightRevision.Get, OnSave: func() { calls[1]++ }})
		})
	}, testkit.WithSize(600, 500))
	tt.SetLocale("en")
	focusNativeCode(t, tt.Tester, "left")
	tt.Key(ui.Ctrl, ui.KeyS)
	if calls != [2]int{1, 0} {
		t.Fatalf("save escaped original editor scope: %v", calls)
	}
	blocked.Set(true)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyS)
	left.ReadOnly = true
	left.Refresh()
	leftRevision.Set(1)
	blocked.Set(false)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyS)
	if calls != [2]int{1, 0} {
		t.Fatal("blocked/read-only editor emitted save")
	}
	focusNativeCode(t, tt.Tester, "right")
	tt.Key(ui.Ctrl, ui.KeyS)
	if calls != [2]int{1, 1} {
		t.Fatal("second editor did not retain its own save intent with hidden status")
	}
	checkRightSave := func(disabled bool) {
		t.Helper()
		var buttons []bool
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleButton && a.Name == "Save edited text" {
				buttons = append(buttons, a.Disabled)
			}
		}
		if len(buttons) != 2 || !buttons[0] || buttons[1] != disabled {
			t.Fatalf("save button states %v, want left disabled and right disabled=%t", buttons, disabled)
		}
	}
	checkRightSave(false)
	right.Buffer.MarkSaved()
	rightRevision.Set(1)
	tt.Frame()
	checkRightSave(true)
	tt.Key(ui.Ctrl, ui.KeyS)
	if calls != [2]int{1, 1} {
		t.Fatal("save ignored the host's new native baseline")
	}
}

func TestCodeEditorPreservesHostRendererAndNativeHandle(t *testing.T) {
	state := editor.State{Buffer: editor.NewBuffer("host host")}
	state.RenderFindBar = func(bar ui.Element, f *editor.FindBar) {
		bar.Children(func() { f.QueryInput(ui.TextInputBase(f.Query())).Element.Label("host query").Style(s.Width(150)) })
	}
	var handle ui.Element
	tt := testkit.New(t, func() {
		codeeditor.CodeEditor(&state, codeeditor.Options{Title: prop.Str("host"), Controls: true}).Ref(&handle)
	}, testkit.WithSize(400, 420))
	handle.Focus()
	tt.Frame()

	tt.Type("x")
	if !strings.Contains(state.Buffer.String(), "x") {
		t.Fatal("returned handle did not address the native input")
	}
	state.Run(editor.Find)
	tt.Frame()
	if _, ok := tt.Find("host query"); !ok {
		t.Fatal("component replaced host-supplied renderer")
	}
	tt.Click("查找代码")
	if _, ok := tt.Find("host query"); ok {
		t.Fatal("toolbar did not close host-rendered search")
	}
	tt.Click("查找代码")
	if _, ok := tt.Find("host query"); !ok {
		t.Fatal("reopening lost the host renderer")
	}
}

func BenchmarkCodeEditorReading(b *testing.B) {
	for _, lines := range []int{100, 10000} {
		b.Run(fmt.Sprint(lines), func(b *testing.B) {
			state := editor.State{Buffer: editor.NewBuffer(strings.Repeat("const value = 42; // source\n", lines))}
			tt := testkit.New(b, func() {
				codeeditor.CodeEditor(&state, codeeditor.Options{Controls: true, Copy: true, Height: 260})
			}, testkit.WithSize(620, 400))
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func TestCodeEditorNarrowToolbarKeepsCopyReachable(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		s := editor.State{Buffer: editor.NewBuffer("copy this")}
		tt := testkit.New(t, func() {
			codeeditor.CodeEditor(&s, codeeditor.Options{Controls: true, Copy: true, Height: 140})
		}, testkit.WithSize(280, 330))
		tt.SetLocale("en")
		tt.SetDirection(direction)
		tt.SetZoom(1.25)
		if err := tt.Click("Copy edited text"); err != nil {
			t.Fatal(err)
		}
		if got := tt.Clipboard(); got != "copy this" {
			t.Errorf("direction %v: narrow toolbar copy was clipped, clipboard = %q", direction, got)
		}
	}
}

func TestCodeEditorLineNumberPreferenceFollowsViewOwner(t *testing.T) {
	first := editor.State{Buffer: editor.NewBuffer("first"), LineNumbers: editor.LineNumbersRelative}
	second := editor.State{Buffer: editor.NewBuffer("second"), LineNumbers: editor.LineNumbersOff}
	state := ui.NewSignal(&first)
	tt := testkit.New(t, func() {
		ui.DynamicOn(state.Get, func(owner *editor.State) { codeeditor.CodeEditor(owner, codeeditor.Options{Controls: true}) })
	}, testkit.WithSize(600, 450))
	tt.SetLocale("en")
	if err := tt.Click("Line numbers"); err != nil {
		t.Fatal(err)
	}
	if first.LineNumbers != editor.LineNumbersOff {
		t.Fatal("line numbers did not turn off")
	}
	state.Set(&second)
	tt.Frame()
	if err := tt.Click("Line numbers"); err != nil {
		t.Fatal(err)
	}
	if second.LineNumbers != editor.LineNumbersOn {
		t.Errorf("second editor inherited the first editor's number mode: %v", second.LineNumbers)
	}
	state.Set(&first)
	tt.Frame()
	if err := tt.Click("Line numbers"); err != nil {
		t.Fatal(err)
	}
	if first.LineNumbers != editor.LineNumbersOn {
		t.Errorf("remounted editor restored %v, want absolute numbers", first.LineNumbers)
	}
}

func TestCodeEditorInvalidHeightUsesDefaultViewport(t *testing.T) {
	for _, height := range []float32{0, -1, float32(math.NaN()), float32(math.Inf(1))} {
		t.Run(fmt.Sprint(height), func(t *testing.T) {
			s := editor.State{Buffer: editor.NewBuffer("source")}
			tt := testkit.New(t, func() {
				codeeditor.CodeEditor(&s, codeeditor.Options{Label: prop.Str("Source"), Height: height})
			}, testkit.WithSize(440, 480))
			node, ok := tt.AccessByRole(ui.RoleTextField, "Source")
			if !ok || node.Bounds.H != 320 {
				t.Fatalf("invalid height produced viewport %+v", node.Bounds)
			}
		})
	}
}

func TestCodeEditorRetainsDraftAndSearchAcrossVisibility(t *testing.T) {
	buffer := editor.NewBuffer("alpha beta\nalpha gamma\n")
	buffer.SetLanguage(editor.LanguageNamed("go"))
	state := editor.State{Buffer: buffer}
	hidden := ui.NewSignal(false)
	rev := ui.NewSignal(uint64(0))
	tt := testkit.New(t, func() {
		ui.Column().Hidden(hidden).Children(func() {
			codeeditor.CodeEditor(&state, codeeditor.Options{Label: prop.Str("Source"), Controls: true, Revision: rev.Get})
		})
	}, testkit.WithSize(520, 450))
	tt.SetLocale("en")
	focusNativeCode(t, tt.Tester, "Source")
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("draft")
	state.Find("alpha")
	tt.Frame()
	if _, ok := tt.Find("Find text"); !ok {
		t.Fatalf("fixture did not show query before hide: %v", tt.Texts())
	}
	selection := state.Selection()
	for _, hideWindow := range []bool{true, false} {
		if hideWindow {
			tt.SetWindowHidden(true)
		} else {
			hidden.Set(true)
			tt.Frame()
		}
		if state.Buffer != buffer || state.Selection() != selection || !buffer.CanUndo() {
			t.Fatal("hiding the editor disturbed its native state")
		}
		hidden.Set(false)
		tt.SetWindowHidden(false)
		tt.Frame()
		if _, ok := tt.Find("Find text"); !ok {
			t.Fatalf("returning to the editor lost the native search panel (window hidden=%t): %v", hideWindow, tt.Texts())
		}
		if matches, _ := state.FindMatches(); matches != 2 {
			t.Fatalf("returning to the editor lost the native search results: got %d matches", matches)
		}
		if buffer.String() != "alpha beta\nalpha gamma\ndraft" {
			t.Fatalf("returning to the editor lost the draft: %q", buffer.String())
		}
	}
	state.Buffer = editor.NewBuffer("alpha one")
	state.Buffer.SetLanguage(editor.LanguageNamed("python"))
	state.ReadOnly = true
	rev.Set(1)
	tt.Frame()
	if matches, _ := state.FindMatches(); matches != 1 || !tt.HasText("Python") || !buffer.CanUndo() {
		t.Fatalf("source or language replacement returned stale state: matches=%d, texts=%v", matches, tt.Texts())
	}
	if a, ok := tt.AccessByRole(ui.RoleButton, "Find and replace"); ok && !a.Disabled {
		t.Fatal("replacement read-only editor still enables replace")
	}
}

func TestEditorScopedFontLeavesCallerFontIntact(t *testing.T) {
	state := editor.State{Buffer: editor.NewBuffer("one\ntwo")}
	opts := theme.AppearanceOptions{Typography: theme.TypographyOptions{MonoFont: "Courier Prime"}}
	show := ui.NewSignal(true)

	tt := testkit.New(t, func() {
		ui.Show(show, func() { codeeditor.CodeEditor(&state, codeeditor.Options{}) })
	}, testkit.WithSize(400, 260), testkit.WithAppearanceOptions(opts))
	if state.Font.Family != tt.Tokens().Peek().Typography.MonoFont {
		t.Fatalf("missing scoped font: %+v", state.Font)
	}
	show.Set(false)
	tt.Frame()
	if state.Font != (editor.Font{}) {
		t.Fatalf("font after unmount = %+v", state.Font)
	}
	state.Buffer = editor.NewBuffer("new\nbuffer")
	state.LineTop(1)
	state.SetScrollY(0)
	show.Set(true)
	state.Font = editor.Font{Family: "Courier", Size: 15}
	tt.Frame()
	if during := state.Font; during.Family != "Courier" || during.Size != 15 {
		t.Fatalf("explicit font after buffer replacement = %+v", during)
	}
}

func TestCodeEditorFramelessOmitsOuterBorder(t *testing.T) {
	const hostW, hostH = 420, 260
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {

		var framedState, framelessState editor.State
		framedState.Buffer = editor.NewBuffer("package main\n")
		framelessState.Buffer = editor.NewBuffer("package main\n")

		ttFramed := testkit.New(t, func() {
			codeeditor.CodeEditor(&framedState, codeeditor.Options{
				Label:      prop.Str("framed-ed"),
				Height:     200,
				HideHeader: true,
				HideStatus: true,
			})
		}, testkit.WithSize(hostW, hostH), testkit.WithMode(mode))
		ttFrameless := testkit.New(t, func() {
			codeeditor.CodeEditor(&framelessState, codeeditor.Options{
				Label:      prop.Str("frameless-ed"),
				Height:     200,
				HideHeader: true,
				HideStatus: true,
				Frameless:  true,
			})
		}, testkit.WithSize(hostW, hostH), testkit.WithMode(mode))

		framed, ok := ttFramed.AccessByRole(ui.RoleTextField, "framed-ed")
		if !ok {
			t.Fatalf("mode %v: missing framed editor", mode)
		}
		frameless, ok := ttFrameless.AccessByRole(ui.RoleTextField, "frameless-ed")
		if !ok {
			t.Fatalf("mode %v: missing frameless editor", mode)
		}
		if frameless.Bounds.X != 0 || frameless.Bounds.Y != 0 {
			t.Fatalf("mode %v: frameless editor inset at (%.1f, %.1f), want (0, 0)", mode, frameless.Bounds.X, frameless.Bounds.Y)
		}
		if frameless.Bounds.W != hostW {
			t.Fatalf("mode %v: frameless editor width = %.1f, want %d", mode, frameless.Bounds.W, hostW)
		}
		if !(framed.Bounds.X >= 1 && framed.Bounds.Y >= 1 && framed.Bounds.W <= hostW-2) {
			t.Fatalf("mode %v: framed editor bounds = %+v, expected 1 DIP border inset", mode, framed.Bounds)
		}
	}
}

func TestCodeEditorRestoresInjectedRenderCallbacks(t *testing.T) {
	s := editor.State{Buffer: editor.NewBuffer("hello\nworld\n")}
	show := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Show(show, func() { codeeditor.CodeEditor(&s, codeeditor.Options{Controls: true, Height: 180}) })
	}, testkit.WithSize(520, 320))
	show.Set(false)
	tt.Frame()
	if s.RenderFindBar != nil || s.RenderGoToLine != nil {
		t.Fatalf("unmount leaked injected callbacks: find=%v goto=%v",
			s.RenderFindBar != nil, s.RenderGoToLine != nil)
	}
	if s.Theme == nil {
		t.Fatal("CodeEditor must retain resolved s.Theme after build")
	}

	// Early return via panic inside caller Actions slot must also restore callbacks.
	s2 := editor.State{Buffer: editor.NewBuffer("alpha\n")}
	recovered := false
	func() {
		defer func() {
			if recover() != nil {
				recovered = true
			}
		}()
		testkit.New(t, func() {
			codeeditor.CodeEditor(&s2, codeeditor.Options{
				Height: 180,
				Actions: func() {
					panic("abort build")
				},
			})
		}, testkit.WithSize(520, 320))
	}()
	if !recovered {
		t.Fatal("expected panic from Actions slot")
	}
	if s2.RenderFindBar != nil || s2.RenderGoToLine != nil {
		t.Fatalf("early return leaked injected callbacks: find=%v goto=%v",
			s2.RenderFindBar != nil, s2.RenderGoToLine != nil)
	}

	// Host callback dynamically installed inside Options.Actions must persist across frames.
	s3 := editor.State{Buffer: editor.NewBuffer("hello\n")}
	installed := false
	customFindCalled := false
	customFind := func(bar ui.Element, f *editor.FindBar) {
		customFindCalled = true
		bar.Children(func() { ui.Text("host-dynamic-find") })
	}
	tt3 := testkit.New(t, func() {
		codeeditor.CodeEditor(&s3, codeeditor.Options{
			Height: 180,
			Actions: func() {
				if !installed {
					installed = true
					s3.RenderFindBar = customFind
				}
			},
		})
	}, testkit.WithSize(520, 320))
	tt3.Frame()
	if s3.RenderFindBar == nil {
		t.Fatal("CodeEditor cleared RenderFindBar dynamically installed in Actions")
	}
	s3.Run(editor.Find)
	tt3.Frame()
	if !customFindCalled || !tt3.HasText("host-dynamic-find") {
		t.Fatalf("dynamically installed RenderFindBar did not persist across frames: called=%v", customFindCalled)
	}
}

func TestCodeEditorHeaderTooltipOnlyWhenTruncated(t *testing.T) {
	buf := editor.NewBuffer("export const x = 1;\n")
	buf.SetLanguage(editor.LanguageNamed("typescript"))
	st := editor.State{Buffer: buf}
	title := ui.NewSignal("index.ts")
	width := ui.NewSignal(float32(560))
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20), s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
			codeeditor.CodeEditor(&st, codeeditor.Options{
				Title:  title.Get,
				Height: 140,
			})
		})
	}, testkit.WithSize(640, 260))
	tt.SetLocale("en")
	tt.Frame()

	hoverTip := func(target string) (ui.AccessInfo, bool) {
		r, ok := tt.Find(target)
		if !ok {
			t.Fatalf("missing CodeEditor header text %q", target)
		}
		tt.MoveTo(r.Center())
		tt.Advance(time.Second)
		return tt.AccessByRole(ui.RoleTooltip, "")
	}

	if tip, ok := hoverTip("index.ts"); ok {
		t.Fatalf("untruncated CodeEditor title showed tooltip: %+v", tip)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	if tip, ok := hoverTip("TypeScript"); ok {
		t.Fatalf("untruncated CodeEditor language subtitle showed tooltip: %+v", tip)
	}

	tt.MoveTo(ui.Point{X: 2, Y: 2})
	longTitle := "packages/workbench/src/components/very-long-code-editor-file-name.ts"
	title.Set(longTitle)
	width.Set(220)
	tt.Frame()

	if tip, ok := hoverTip(longTitle); !ok || tip.Name != longTitle {
		t.Fatalf("truncated CodeEditor title missing tooltip: ok=%t tip=%+v", ok, tip)
	}
}

func TestFindStatusFollowsLocale(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("one")}
	tt := testkit.New(t, func() { codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true}) }, testkit.WithSize(720, 480))
	tt.SetLocale("en")
	tt.MustClick("Find in code")
	tt.Type("one")
	tt.SetLocale("zh-Hans")
	if !tt.HasText("第 1 项，共 1 项") {
		t.Fatalf("stale count: %v", tt.Texts())
	}
	tt.SetLocale("en")
	tt.Type("z")
	if !tt.HasText("No results") {
		t.Fatalf("stale empty status: %v", tt.Texts())
	}
}

func TestPositionTracksNewFindQuery(t *testing.T) {
	for _, custom := range []bool{false, true} {

		st := editor.State{Buffer: editor.NewBuffer("message\nreturn")}
		if custom {
			st.RenderFindBar = func(bar ui.Element, f *editor.FindBar) {
				bar.Children(func() { f.QueryInput(ui.TextInputBase(f.Query())).Element.Style(s.Width(150)) })
			}
		}
		tt := testkit.New(t, func() { codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true}) }, testkit.WithSize(720, 480))
		tt.SetLocale("en")
		tt.MustClick("Find in code")
		tt.Type("message")
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type("return")
		tt.Frame()
		if !tt.HasText("Ln 2 · Col 7") {
			t.Fatalf("cursor %v, status %v", st.CursorPos(), tt.Texts())
		}
	}
}
