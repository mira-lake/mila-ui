package diffviewer_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDiffViewerNativeEditingLayoutAndCopy(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("old\n"), New: editor.NewBuffer("new\n"), Editable: true}
	style := codeblock.CodeStyleMila
	tt := ui.NewTester(func(c *ui.Context) {
		diffviewer.DiffViewer(c, &d, diffviewer.DiffViewerOptions{Controls: true, CopyNew: true, Style: style, Height: 240})
	}, 620, 420)
	old, new := d.Old, d.New
	focusNativeCode(t, tt, "Old text")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("illegal")
	if d.Old.String() != "old\n" {
		t.Fatal("old side accepted editing")
	}
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("edited")
	if d.New.String() != "edited" || !d.New.CanUndo() {
		t.Fatal("new side did not use native buffer/undo")
	}
	tt.Click("统一视图")
	style = codeblock.CodeStyleCatppuccin
	tt.Frame()
	if d.Layout != editor.DiffUnified || d.Old != old || d.New != new {
		t.Fatal("presentation replaced original buffers")
	}
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if d.New.String() != "new\n" {
		t.Fatal("layout/theme change lost native undo")
	}
	tt.Click("复制新版本文本")
	if tt.Clipboard() != d.New.String() {
		t.Fatal("copy did not use current new buffer")
	}
	tt.Advance(3 * time.Second)
	tt.Click("统一视图")
	d.Editable = false
	tt.Frame()
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("illegal")
	if d.New.String() != "new\n" {
		t.Fatal("readonly new side accepted typing")
	}
}

func TestDiffViewerToolbarPanelsBothSidesAndNarrow(t *testing.T) {
	for _, width := range []int{280, 390, 720} {
		for _, side := range []string{"Old text", "New text"} {
			t.Run(fmt.Sprintf("%d/%s", width, side), func(t *testing.T) {
				d := editor.DiffState{Old: editor.NewBuffer("one\ntwo\n"), New: editor.NewBuffer("one\nthree\n")}
				tt := ui.NewTester(func(c *ui.Context) {
					diffviewer.DiffViewer(c, &d, diffviewer.DiffViewerOptions{Controls: true, CopyNew: true, Height: 240})
				}, width, 440)
				focusNativeCode(t, tt, side)
				for _, panel := range []struct{ button, field string }{{"查找代码", "查找内容"}, {"跳转到行", "共 3 行"}} {
					if err := tt.Click(panel.button); err != nil {
						t.Fatal(err)
					}
					if _, ok := tt.Find(panel.field); !ok {
						t.Fatalf("panel did not open on %s: %s", side, panel.field)
					}
					a, ok := tt.AccessByRole(ui.RoleButton, panel.button)
					if !ok || !a.Checked || !a.Expanded {
						t.Fatal("toolbar did not reflect native panel")
					}
					tt.Click(panel.button)
					if _, ok := tt.Find(panel.field); ok {
						t.Fatal("second click did not close native panel")
					}
				}
				focusNativeCode(t, tt, side)
				tt.Key(ui.Ctrl, ui.KeyF)
				if _, ok := tt.Find("查找内容"); !ok {
					t.Fatal("native find shortcut failed")
				}
				tt.Click("查找代码")
				if _, ok := tt.Find("查找内容"); ok {
					t.Fatal("toolbar did not close shortcut-opened panel")
				}
				for _, label := range []string{"上一个差异", "下一个差异", "统一视图", "复制新版本文本", "跳转到行"} {
					r, ok := tt.Find(label)
					if !ok || r.X < 0 || r.X+r.W > float32(width)+1 {
						t.Fatalf("clipped toolbar %s: %+v", label, r)
					}
				}
			})
		}
	}
}

func TestDiffViewerHunksActionsAndHostRenderers(t *testing.T) {
	old := "a\nb\nc\nd\ne\nf\ng\nh\ni\nj\nk\nl\n"
	new := strings.ReplaceAll(strings.ReplaceAll(old, "b\n", "B\n"), "k\n", "K\n")
	d := editor.DiffState{Old: editor.NewBuffer(old), New: editor.NewBuffer(new), ContextLines: 1, HunkActions: true}
	custom := 0
	d.RenderFindBar = func(c *ui.Context, bar ui.Element, f *editor.FindBar) { custom++; editor.DefaultFindBar(c, bar, f) }
	tt := ui.NewTester(func(c *ui.Context) {
		diffviewer.DiffViewer(c, &d, diffviewer.DiffViewerOptions{Controls: true, Height: 260})
	}, 620, 430)
	if len(d.Hunks()) != 2 {
		t.Fatal("fixture does not have two hunks")
	}
	d.GoToHunk(0)
	tt.Frame()
	tt.Click("下一个差异")
	if i, ok := d.CurrentHunk(); i != 1 || !ok {
		t.Fatalf("next hunk did not navigate: %d %t", i, ok)
	}
	tt.Click("上一个差异")
	if i, ok := d.CurrentHunk(); i != 0 || !ok {
		t.Fatal("previous hunk did not navigate")
	}
	tt.Click("展开全部上下文")
	if !d.ExpandUnchanged {
		t.Fatal("expand failed")
	}
	tt.Click("展开全部上下文")
	if d.ExpandUnchanged {
		t.Fatal("collapse failed")
	}
	tt.Click("查找代码")
	if custom == 0 {
		t.Fatal("host renderer was overwritten")
	}
	tt.Click("查找代码")
	d.Revert(0)
	tt.Frame()
	if !strings.Contains(d.New.String(), "b\n") || d.Old.String() != old {
		t.Fatal("revert modified wrong buffer")
	}
	d.Accept(0)
	tt.Frame()
	if d.Old.String() != d.New.String() || !tt.HasText("没有文本差异") {
		t.Fatal("keep/status did not follow baseline change")
	}
}

func TestDiffViewerPatchOriginalCoordinatesAndSharedNew(t *testing.T) {
	raw := "--- a/config.go\n+++ b/config.go\n@@ -41,2 +41,2 @@\n x\n-old\n+new\n"
	patches, err := editor.ParsePatch(raw)
	if err != nil {
		t.Fatal(err)
	}
	d := editor.DiffState{}
	d.SetPatch(patches[0])
	tt := ui.NewTester(func(c *ui.Context) { diffviewer.DiffViewer(c, &d, diffviewer.DiffViewerOptions{Controls: true}) }, 620, 450)
	if !tt.HasText("@@ -41,2 +41,2 @@") {
		t.Fatal("partial patch lost original coordinates")
	}
	d2 := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("new"), Editable: true}
	editing := editor.State{Buffer: d2.New}
	tt = ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			diffviewer.DiffViewer(c.Key("diff"), &d2, diffviewer.DiffViewerOptions{Height: 140})
			codeeditor.CodeEditor(c.Key("editor"), &editing, codeeditor.CodeEditorOptions{Title: "shared", Height: 140})
		})
	}, 620, 460)
	focusNativeCode(t, tt, "shared")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("from editor")
	if d2.New.String() != "from editor" {
		t.Fatal("shared editing did not update diff")
	}
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if d2.New.String() != "new" {
		t.Fatal("shared diff did not undo the same buffer")
	}
}

func BenchmarkDiffViewerReading(b *testing.B) {
	for _, n := range []int{100, 10000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			var text strings.Builder
			for i := 0; i < n; i++ {
				fmt.Fprintf(&text, "var item%d = %d\n", i, i)
			}
			old := text.String()
			d := editor.DiffState{Old: editor.NewBuffer(old), New: editor.NewBuffer(strings.Replace(old, "item50 = 50", "item50 = 500", 1))}
			tt := ui.NewTester(func(c *ui.Context) {
				diffviewer.DiffViewer(c, &d, diffviewer.DiffViewerOptions{Controls: true, Height: 260})
			}, 620, 420)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				tt.Frame()
			}
		})
	}
}

func TestDiffViewerPanelsStayAboveContextAndHideWithOwner(t *testing.T) {
	for _, layout := range []editor.DiffLayout{editor.DiffSplit, editor.DiffUnified} {
		t.Run(fmt.Sprint(layout), func(t *testing.T) {
			var source strings.Builder
			for i := 0; i < 80; i++ {
				fmt.Fprintf(&source, "var item%02d = %d\n", i, i)
			}
			d := editor.DiffState{Old: editor.NewBuffer(source.String()), New: editor.NewBuffer(strings.Replace(source.String(), "item50 = 50", "item50 = 500", 1)), Layout: layout, ContextLines: 2}
			hidden := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c.Key("owner")).FillWidth().Hidden(hidden).Children(func() { diffviewer.DiffViewer(c, &d, diffviewer.DiffViewerOptions{Controls: true, Height: 260}) })
			}, 620, 440)
			tt.Click("查找代码")
			query, ok := tt.AccessByRole(ui.RoleTextField, "查找内容")
			if !ok {
				t.Fatal("missing query")
			}
			tt.Press(query.Bounds.X+query.Bounds.W/2, query.Bounds.Y+query.Bounds.H/2)
			tt.Release(query.Bounds.X+query.Bounds.W/2, query.Bounds.Y+query.Bounds.H/2)
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("item50")
			query, ok = tt.AccessByRole(ui.RoleTextField, "查找内容")
			if !ok || query.Value != "item50" {
				t.Fatalf("separator intercepted query input: %+v", query)
			}
			if dir := os.Getenv("MILA_DIFF_EVIDENCE"); dir != "" {
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				f, err := os.Create(filepath.Join(dir, fmt.Sprintf("find-above-context-%d.png", layout)))
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(f, tt.Image())
				f.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
			hidden = true
			tt.Frame()
			if _, ok := tt.Find("查找内容"); ok {
				t.Fatal("hidden owner leaked a global tool overlay")
			}
			hidden = false
			tt.Frame()
			if _, ok := tt.Find("查找内容"); !ok {
				t.Fatal("owner return lost native find state")
			}
			tt.Click("查找代码")
			tt.Click("跳转到行")
			field, ok := tt.AccessByRole(ui.RoleTextField, "跳转到行")
			if !ok {
				t.Fatal("missing line input")
			}
			tt.Press(field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2)
			tt.Release(field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2)
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("51")
			tt.Key(0, ui.KeyEnter)
			if d.CursorPos().Line != 50 {
				t.Fatal("separator intercepted go-to-line input")
			}
		})
	}
}

func focusNativeCode(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("missing native editor %q", label)
	}
	tt.Press(a.Bounds.X+80, a.Bounds.Y+12)
	tt.Release(a.Bounds.X+80, a.Bounds.Y+12)
}

func TestDiffViewerToolbarEnterInsideNativeList(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("old\n"), New: editor.NewBuffer("new\n")}
	selected, submitted := 0, 0
	list := ui.ListState{Selected: &selected}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.List(c, &list, 1, func(int) {
			diffviewer.DiffViewer(c, &d, diffviewer.DiffViewerOptions{Controls: true, CopyNew: true, Height: 140})
		}).Height(332).OnSubmit(func() { submitted++ })
	}, 680, 350)
	tt.SetLocale("en")
	focusButton := func(label string) {
		t.Helper()
		for range 20 {
			if a, ok := tt.AccessByRole(ui.RoleButton, label); ok && a.Focused {
				return
			}
			tt.Key(0, ui.KeyTab)
		}
		t.Fatalf("did not focus toolbar button %q", label)
	}
	focusButton("Copy new text")
	tt.Key(0, ui.KeyEnter)
	if tt.Clipboard() != d.New.String() || !tt.HasText("New text copied") || submitted != 0 {
		t.Fatalf("copy via Enter: clipboard %q, parent submissions %d", tt.Clipboard(), submitted)
	}

	focusButton("Unified view")
	tt.Key(0, ui.KeyEnter)
	if d.Layout != editor.DiffUnified || submitted != 0 {
		t.Fatalf("layout=%v parent submissions=%d", d.Layout, submitted)
	}

	focusButton("Find in code")
	tt.Key(0, ui.KeyEnter)
	query, ok := tt.AccessByRole(ui.RoleTextField, "Find text")
	if !ok || !query.Focused || submitted != 0 {
		t.Fatalf("Find input did not receive focus: %+v, parent submissions=%d", query, submitted)
	}
}

func TestDiffViewerEscapeFromToolButton(t *testing.T) {
	for _, tool := range []struct {
		trigger, input, side string
		key                  ui.Key
	}{
		{"Find in code", "Find text", "Old text", ui.KeyF},
		{"Go to line", "Go to line", "New text", ui.KeyG},
	} {
		t.Run(tool.trigger, func(t *testing.T) {
			d := editor.DiffState{Old: editor.NewBuffer("old\n"), New: editor.NewBuffer("new\n")}
			tt := ui.NewTester(func(c *ui.Context) {
				diffviewer.DiffViewer(c, &d, diffviewer.DiffViewerOptions{Controls: true, Height: 140})
			}, 680, 350)
			tt.SetLocale("en")
			focusNativeCode(t, tt, tool.side)
			tt.Key(ui.Ctrl, tool.key)
			a, ok := tt.AccessByRole(ui.RoleTextField, tool.input)
			if !ok || !a.Focused {
				t.Fatalf("tool did not focus input: %+v", a)
			}
			tt.Key(0, ui.KeyTab)
			closeButton, ok := tt.AccessByRole(ui.RoleButton, "Close find")
			if !ok || !closeButton.Focused {
				t.Fatal("did not tab to close button")
			}
			tt.Key(0, ui.KeyEscape)
			if _, ok := tt.AccessByRole(ui.RoleTextField, tool.input); ok {
				t.Fatal("Escape left the tool open")
			}
			side, ok := tt.AccessByRole(ui.RoleTextField, tool.side)
			if !ok || !side.Focused {
				t.Fatalf("Escape failed to restore focus to %q", tool.side)
			}
		})
	}
}

func TestDiffViewerToolOverlaySuspendsWithDisabledAncestor(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("original"), New: editor.NewBuffer("updated")}
	disabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Disabled(disabled).Children(func() {
			diffviewer.DiffViewer(c, &d, diffviewer.DiffViewerOptions{Controls: true, Height: 180})
		})
	}, 520, 330)
	if err := tt.Click("查找代码"); err != nil {
		t.Fatal(err)
	}
	tt.Type("original")
	disabled = true
	tt.Frame()
	if node, ok := tt.AccessByRole(ui.RoleTextField, "查找内容"); ok && !node.Disabled {
		t.Errorf("disabled ancestor left the overlay query interactive: %+v", node)
	}
	disabled = false
	tt.Frame()
	if node, ok := tt.AccessByRole(ui.RoleTextField, "查找内容"); !ok || node.Value != "original" {
		t.Fatalf("reenabling lost native find state: %+v", node)
	}
}

func TestDiffViewerInvalidHeightUsesDefaultViewport(t *testing.T) {
	for _, height := range []float32{0, -1, float32(math.NaN()), float32(math.Inf(1))} {
		t.Run(fmt.Sprint(height), func(t *testing.T) {
			d := editor.DiffState{}
			ui.NewTester(func(c *ui.Context) {
				diffviewer.DiffViewer(c, &d, diffviewer.DiffViewerOptions{Height: height})
			}, 440, 480)
			if got := d.ViewportHeight(); got != 340 {
				t.Fatalf("invalid height produced viewport %g", got)
			}
		})
	}
}
