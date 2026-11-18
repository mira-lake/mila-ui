package codeeditor_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"strings"
	"testing"
	"time"
)

func focusNativeCode(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("missing native editor %q", label)
	}
	tt.Press(a.Bounds.X+80, a.Bounds.Y+12)
	tt.Release(a.Bounds.X+80, a.Bounds.Y+12)
}
func TestCodeEditorEditingUndoPresentationAndUnicodePosition(t *testing.T) {
	state := editor.State{Buffer: editor.NewBuffer("original\n")}
	style, mode := codeblock.CodeStyleMila, codeblock.CodeColorAuto
	controls := true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		codeeditor.CodeEditor(c, &state, codeeditor.CodeEditorOptions{Title: "sample", Style: style, ColorMode: mode, Controls: controls, Copy: true})
	}, 480, 500)
	buffer := state.Buffer
	focusNativeCode(t, tt, "sample")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("你好a")
	if state.Buffer.String() != "你好a" || !state.Buffer.CanUndo() {
		t.Fatal("native editing did not retain Unicode and undo")
	}
	state.Select(6, 6)
	tt.Frame()
	if !tt.HasText("行 1 · 列 3") {
		t.Fatal("cursor status did not use Unicode scalar columns")
	}
	selected := state.Selection()
	style, mode, controls = codeblock.CodeStyleCatppuccin, codeblock.CodeColorDark, false
	tt.Frame()
	if state.Buffer != buffer || state.Selection() != selected || !state.Buffer.CanUndo() {
		t.Fatal("presentation recreated native editor state")
	}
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
	tt := ui.NewTester(func(c *ui.Context) {
		codeeditor.CodeEditor(c, &state, codeeditor.CodeEditorOptions{Title: "readonly", Controls: true, Copy: true})
	}, 400, 460)
	focusNativeCode(t, tt, "readonly")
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
	tt.Frame()
	focusNativeCode(t, tt, "readonly")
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
			tt := ui.NewTester(func(c *ui.Context) {
				codeeditor.CodeEditor(c, &state, codeeditor.CodeEditorOptions{Title: "replace", Controls: true, Copy: true, Height: 260})
			}, width, 420)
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
	for _, panel := range []struct{ button, field string }{
		{"查找代码", "查找内容"}, {"查找与替换", "替换内容"}, {"跳转到行", "共 3 行"},
	} {
		t.Run(panel.button, func(t *testing.T) {
			state := editor.State{Buffer: editor.NewBuffer("alpha alpha\nsecond\n")}
			tt := ui.NewTester(func(c *ui.Context) {
				codeeditor.CodeEditor(c, &state, codeeditor.CodeEditorOptions{Title: "toggle.go", Controls: true})
			}, 390, 480)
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
			if err := tt.Click("关闭查找"); err != nil {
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
	tt := ui.NewTester(func(c *ui.Context) {
		codeeditor.CodeEditor(c, &state, codeeditor.CodeEditorOptions{Title: "switch.go", Controls: true})
	}, 390, 480)
	focusNativeCode(t, tt, "switch.go")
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
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Children(func() {
			codeeditor.CodeEditor(c.Key("left"), &left, codeeditor.CodeEditorOptions{Title: "left", Height: 100, Controls: true})
			codeeditor.CodeEditor(c.Key("right"), &right, codeeditor.CodeEditorOptions{Title: "right", Height: 100, Controls: true})
		})
	}, 600, 520)
	focusNativeCode(t, tt, "left")
	left.Select(0, 3)
	left.Run(editor.SelectAllMatches)
	tt.Frame()
	tt.Type("blue")
	if buffer.String() != "blue blue blue" || len(left.Selections()) != 3 {
		t.Fatal("native multi-cursor edit failed")
	}
	focusNativeCode(t, tt, "right")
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
	blocked := false
	hostModified := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Children(func() {
			codeeditor.CodeEditor(c.Key("left"), &left, codeeditor.CodeEditorOptions{Title: "left", Height: 100, Modified: &hostModified, SaveDisabled: blocked, Save: func() { calls[0]++ }})
			codeeditor.CodeEditor(c.Key("right"), &right, codeeditor.CodeEditorOptions{Title: "right", Height: 100, HideStatus: true, Save: func() { calls[1]++ }})
		})
	}, 600, 500)
	focusNativeCode(t, tt, "left")
	tt.Key(ui.Ctrl, ui.KeyS)
	if calls != [2]int{1, 0} {
		t.Fatalf("save escaped original editor scope: %v", calls)
	}
	blocked = true
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyS)
	left.ReadOnly = true
	blocked = false
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyS)
	if calls != [2]int{1, 0} {
		t.Fatal("blocked/read-only editor emitted save")
	}
	focusNativeCode(t, tt, "right")
	tt.Key(ui.Ctrl, ui.KeyS)
	if calls != [2]int{1, 1} {
		t.Fatal("second editor did not retain its own save intent with hidden status")
	}
	right.Buffer.MarkSaved()
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyS)
	if calls != [2]int{1, 1} {
		t.Fatal("save ignored the host's new native baseline")
	}
}

func TestCodeEditorPreservesHostRendererAndNativeHandle(t *testing.T) {
	state := editor.State{Buffer: editor.NewBuffer("host host")}
	state.RenderFindBar = func(c *ui.Context, bar ui.Element, f *editor.FindBar) {
		bar.Children(func() { f.QueryInput(ui.TextInputBase(c, f.Query()).Label("host query").Width(150)) })
	}
	var handle ui.Handle
	focus := false
	tt := ui.NewTester(func(c *ui.Context) {
		codeeditor.CodeEditor(c, &state, codeeditor.CodeEditorOptions{Title: "host", Controls: true}).Bind(&handle)
		if focus {
			handle.Focus(c)
		}
	}, 400, 420)
	focus = true
	tt.Frame()
	focus = false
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
			tt := ui.NewTester(func(c *ui.Context) {
				codeeditor.CodeEditor(c, &state, codeeditor.CodeEditorOptions{Controls: true, Copy: true, Height: 260})
			}, 620, 400)
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}
