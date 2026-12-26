package diffviewer_test

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDiffViewerNativeEditingLayoutAndCopy(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("old\n"), New: editor.NewBuffer("new\n"), Editable: true}
	style := ui.NewSignal(codeblock.CodeStyleMila)
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() {
		ui.DynamicOn(style.Get, func(cs codeblock.CodeStyle) {
			diffviewer.DiffViewer(&d, diffviewer.Options{Revision: rev.Get, Controls: true, CopyNew: true, Style: cs, Height: 240})
		})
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
	style.Set(codeblock.CodeStyleCatppuccin)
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
	rev.Set(rev.Peek() + 1)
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
				tt := tester(t, func() {
					diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, CopyNew: true, Height: 240})
				}, float32(width), 440)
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
	d.RenderFindBar = func(bar ui.Element, f *editor.FindBar) { custom++; editor.DefaultFindBar(bar, f) }
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 260})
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
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true}) }, 620, 450)
	if !tt.HasText("@@ -41,2 +41,2 @@") {
		t.Fatal("partial patch lost original coordinates")
	}
	d2 := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("new"), Editable: true}
	editing := editor.State{Buffer: d2.New}
	tt = tester(t, func() {
		ui.Column().Style(st.Size(st.Fill)).Children(func() {
			diffviewer.DiffViewer(&d2, diffviewer.Options{Height: 140})
			codeeditor.CodeEditor(&editing, codeeditor.Options{Title: prop.Str("shared"), Height: 140})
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
			tt := tester(b, func() {
				diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 260})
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
			hidden := ui.NewSignal(false)
			tt := tester(t, func() {
				ui.Column().Style(st.Width(st.Fill)).Hidden(hidden).Children(func() { diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 260}) })
			}, 620, 440)
			tt.Click("查找代码")
			query, ok := tt.AccessByRole(ui.RoleTextField, "查找内容")
			if !ok {
				t.Fatal("missing query")
			}
			tt.Press(ui.Point{X: query.Bounds.X + query.Bounds.W/2, Y: query.Bounds.Y + query.Bounds.H/2}, 0)
			tt.Release(ui.Point{X: query.Bounds.X + query.Bounds.W/2, Y: query.Bounds.Y + query.Bounds.H/2})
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
			hidden.Set(true)
			tt.Frame()
			if _, ok := tt.Find("查找内容"); ok {
				t.Fatal("hidden owner leaked a global tool overlay")
			}
			hidden.Set(false)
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
			tt.Press(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2}, 0)
			tt.Release(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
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
	tt.Press(ui.Point{X: a.Bounds.X + 80, Y: a.Bounds.Y + 12}, 0)
	tt.Release(ui.Point{X: a.Bounds.X + 80, Y: a.Bounds.Y + 12})
}

func TestDiffViewerToolbarEnterInsideNativeList(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("old\n"), New: editor.NewBuffer("new\n")}
	selected, submitted := 0, 0
	sel := ui.NewSignal(selected)
	tt := tester(t, func() {
		ui.List(func() []int { return []int{0} }, func(i int) int { return i }, func(int, ui.ListRow) {
			diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, CopyNew: true, Height: 140})
		}).Style(st.Height(332)).Select(sel).OnActivate(func(int) { submitted++ })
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
		trigger, input, side, close string
		key                         ui.Key
	}{
		{"Find in code", "Find text", "Old text", "Close find", ui.KeyF},
		{"Go to line", "Go to line", "New text", "Close go to line", ui.KeyG},
	} {
		t.Run(tool.trigger, func(t *testing.T) {
			d := editor.DiffState{Old: editor.NewBuffer("old\n"), New: editor.NewBuffer("new\n")}
			tt := tester(t, func() {
				diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 140})
			}, 680, 350)
			tt.SetLocale("en")
			focusNativeCode(t, tt, tool.side)
			tt.Key(ui.Ctrl, tool.key)
			a, ok := tt.AccessByRole(ui.RoleTextField, tool.input)
			if !ok || !a.Focused {
				t.Fatalf("tool did not focus input: %+v", a)
			}
			tt.Key(0, ui.KeyTab)
			closeButton, ok := tt.AccessByRole(ui.RoleButton, tool.close)
			if !ok || !closeButton.Focused {
				t.Fatal("did not tab to close button")
			}
			tt.Key(0, ui.KeyEscape)
			if _, ok := tt.AccessByRole(ui.RoleTextField, tool.input); ok {
				t.Fatal("Escape left the tool open")
			}
			// Unified split Find returns focus to the New side; Go to line stays per-side.
			wantSide := tool.side
			if tool.key == ui.KeyF {
				wantSide = "New text"
			}
			side, ok := tt.AccessByRole(ui.RoleTextField, wantSide)
			if !ok || !side.Focused {
				t.Fatalf("Escape failed to restore focus to %q", wantSide)
			}
		})
	}
}

func TestDiffViewerToolOverlaySuspendsWithDisabledAncestor(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("original"), New: editor.NewBuffer("updated")}
	disabled := ui.NewSignal(false)
	tt := tester(t, func() {
		ui.Column().Disabled(disabled).Children(func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 180})
		})
	}, 520, 330)
	if err := tt.Click("查找代码"); err != nil {
		t.Fatal(err)
	}
	tt.Type("original")
	disabled.Set(true)
	tt.Frame()
	if node, ok := tt.AccessByRole(ui.RoleTextField, "查找内容"); ok && !node.Disabled {
		t.Errorf("disabled ancestor left the overlay query interactive: %+v", node)
	}
	disabled.Set(false)
	tt.Frame()
	if node, ok := tt.AccessByRole(ui.RoleTextField, "查找内容"); !ok || node.Value != "original" {
		t.Fatalf("reenabling lost native find state: %+v", node)
	}
}

func TestDiffViewerInvalidHeightUsesDefaultViewport(t *testing.T) {
	for _, height := range []float32{0, -1, float32(math.NaN()), float32(math.Inf(1))} {
		t.Run(fmt.Sprint(height), func(t *testing.T) {
			d := editor.DiffState{}
			tester(t, func() {
				diffviewer.DiffViewer(&d, diffviewer.Options{Height: height})
			}, 440, 480)
			if got := d.ViewportHeight(); got != 340 {
				t.Fatalf("invalid height produced viewport %g", got)
			}
		})
	}
}

func TestDiffViewerHunkActionHoverAndClickNoPassThrough(t *testing.T) {
	oldText := "package config\n\ntype Options struct {\n\tName string\n\tTimeout int\n}\n\nfunc Default() Options {\n\treturn Options{\n\t\tName: \"preview\",\n\t\tTimeout: 10,\n\t}\n}\n"
	newText := strings.ReplaceAll(oldText, "Timeout: 10", "Timeout: 30")
	for _, layout := range []editor.DiffLayout{editor.DiffSplit, editor.DiffUnified} {
		t.Run(fmt.Sprint(layout), func(t *testing.T) {
			d := editor.DiffState{
				Old:         editor.NewBuffer(oldText),
				New:         editor.NewBuffer(newText),
				Layout:      layout,
				Editable:    true,
				HunkActions: true,
			}
			clicks := 0
			d.RenderHunkActions = func(bar ui.Element, _ *editor.DiffHunkActions) {
				bar.Style(st.Direction(st.Horizontal)).Children(func() {
					ui.Button("Request review").Style(st.Height(20)).KeepFocus().OnClick(func() { clicks++ })
				})
			}
			tt := tester(t, func() {
				diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 340})
			}, 740, 440)
			tt.SetLocale("en")

			delLine, ok := tt.AccessByRole(ui.RoleDeletion, "\t\tTimeout: 10,")
			if !ok {
				t.Fatal("missing deleted hunk line")
			}
			insLine, ok := tt.AccessByRole(ui.RoleInsertion, "\t\tTimeout: 30,")
			if !ok {
				t.Fatal("missing inserted hunk line")
			}
			initialCursor := d.CursorPos()

			// Hover on the deletion line (Old side in split view), then move onto the floating button and click.
			tt.MoveTo(ui.Point{X: delLine.Bounds.X + 40, Y: delLine.Bounds.Y + delLine.Bounds.H/2})
			tt.Frame()
			btn, ok := tt.AccessByRole(ui.RoleButton, "Request review")
			if !ok || btn.Bounds.W <= 0 || btn.Bounds.H <= 0 {
				t.Fatalf("floating hunk action did not appear on hover: %+v", btn)
			}
			beforeHover := tt.Image()
			bx, by := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
			tt.MoveTo(ui.Point{X: bx, Y: by})
			afterHover := tt.Image()
			hoverDiff := 0
			for y := int(btn.Bounds.Y); y < int(btn.Bounds.Y+btn.Bounds.H); y++ {
				for x := int(btn.Bounds.X); x < int(btn.Bounds.X+btn.Bounds.W); x++ {
					if beforeHover.RGBAAt(x, y) != afterHover.RGBAAt(x, y) {
						hoverDiff++
					}
				}
			}
			if hoverDiff == 0 {
				t.Fatal("floating hunk action produced no visual hover feedback")
			}
			tt.Press(ui.Point{X: bx, Y: by}, 0)
			tt.Release(ui.Point{X: bx, Y: by})
			if clicks != 1 {
				t.Fatalf("click after old-side hover triggered %d callbacks, want 1", clicks)
			}
			if newSide, ok := tt.AccessByRole(ui.RoleTextField, "New text"); !ok || newSide.Focused {
				t.Fatalf("click leaked focus to editable new pane: %+v", newSide)
			}
			if d.CursorPos() != initialCursor {
				t.Fatalf("click leaked caret movement to editor: got %+v, want %+v", d.CursorPos(), initialCursor)
			}

			// Hover on the inserted line, drift 1 DIP onto the unchanged line below, then click within grace.
			tt.MoveTo(ui.Point{X: insLine.Bounds.X + 40, Y: insLine.Bounds.Y + insLine.Bounds.H/2})
			tt.MoveTo(ui.Point{X: insLine.Bounds.X + 40, Y: insLine.Bounds.Y + insLine.Bounds.H + 1})
			btn, ok = tt.AccessByRole(ui.RoleButton, "Request review")
			if !ok {
				t.Fatal("floating hunk action vanished immediately on 1-DIP vertical drift")
			}
			tt.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
			if clicks != 2 {
				t.Fatalf("click after brief drift triggered %d callbacks, want 2", clicks)
			}
			if newSide, ok := tt.AccessByRole(ui.RoleTextField, "New text"); !ok || newSide.Focused {
				t.Fatalf("drift click leaked focus to editable new pane: %+v", newSide)
			}

			// Moving away from both hunk and button dismisses the bar once grace expires.
			tt.MoveTo(ui.Point{X: 10, Y: 10})
			tt.Advance(250 * time.Millisecond)
			if _, stillOpen := tt.AccessByRole(ui.RoleButton, "Request review"); stillOpen {
				t.Fatal("floating hunk action remained visible after pointer left and grace elapsed")
			}

			// Pressing inside a hunk button and releasing outside the viewer must not stick the bar open.
			tt.MoveTo(ui.Point{X: delLine.Bounds.X + 40, Y: delLine.Bounds.Y + delLine.Bounds.H/2})
			tt.Frame()
			btn, ok = tt.AccessByRole(ui.RoleButton, "Request review")
			if !ok {
				t.Fatal("floating hunk action did not reappear for outside-release test")
			}
			tt.Press(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}, 0)
			tt.MoveTo(ui.Point{X: 10, Y: 10})
			tt.Release(ui.Point{X: 10, Y: 10})
			tt.Advance(250 * time.Millisecond)
			if _, stuck := tt.AccessByRole(ui.RoleButton, "Request review"); stuck {
				t.Fatal("floating hunk action remained stuck open after pointer release outside viewer")
			}
		})
	}
}

func TestDiffViewerActiveHunkVisualHighlight(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 40; i++ {
		fmt.Fprintf(&b, "var item%02d = %d\n", i, i)
	}
	oldText := b.String()
	newText := strings.ReplaceAll(strings.ReplaceAll(oldText, "item04 = 4", "item04 = 40"), "item20 = 20", "item20 = 200")
	for _, opts := range allPresetAppearances() {
		app := theme.NewAppearance(opts)
		for _, layout := range []editor.DiffLayout{editor.DiffSplit, editor.DiffUnified} {
			t.Run(fmt.Sprintf("%s/%s/%v", opts.Mode, opts.LightPreset, layout), func(t *testing.T) {
				d := editor.DiffState{Old: editor.NewBuffer(oldText), New: editor.NewBuffer(newText), Layout: layout, ContextLines: 2}
				tt := tester(t, func() {
					theme.AdoptAppearance(app)
					diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 260})
				}, 680, 420)
				tt.SetLocale("en")
				before := tt.Image()
				if err := tt.Click("Next change"); err != nil {
					t.Fatal(err)
				}
				if idx, inside := d.CurrentHunk(); !inside || idx != 0 {
					t.Fatalf("expected active hunk 0, got %d (inside=%t)", idx, inside)
				}
				after := tt.Image()
				hunkLine, ok := tt.AccessByRole(ui.RoleInsertion, "var item04 = 40")
				if !ok {
					t.Fatal("missing navigated hunk line")
				}
				oldSide, ok := tt.AccessByRole(ui.RoleTextField, "Old text")
				if !ok {
					oldSide, ok = tt.AccessByRole(ui.RoleTextField, "New text")
					if !ok {
						t.Fatal("missing diff viewport")
					}
				}
				changed := 0
				for y := int(hunkLine.Bounds.Y); y < int(hunkLine.Bounds.Y+hunkLine.Bounds.H); y++ {
					for x := int(oldSide.Bounds.X); x < int(oldSide.Bounds.X)+6; x++ {
						if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
							changed++
						}
					}
				}
				if changed == 0 {
					t.Fatal("navigating to active hunk did not paint a visible left-edge highlight in the diff pane")
				}
				r := hunkLine.Bounds
				y := int(r.Y + r.H/2)
				for x := int(r.X) + 8; x < int(r.X+r.W)-8; x++ {
					if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
						t.Fatalf("hunk marker changed an interior pixel at (%d,%d)", x, y)
					}
				}
			})
		}
	}
}

func TestDiffViewerEditableToggleRefreshesStatsHunksAndActions(t *testing.T) {
	t.Run("stats-and-hunks-on-trailing-newline", func(t *testing.T) {
		d := editor.DiffState{
			Old:      editor.NewBuffer("a\n"),
			New:      editor.NewBuffer("a"),
			Editable: false,
		}
		rev := ui.NewSignal(uint64(0))
		tt := tester(t, func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{Revision: rev.Get, Controls: true, Height: 220})
		}, 600, 320)
		tt.SetLocale("en")

		oldVer, newVer := d.Old.Version(), d.New.Version()
		readOnlyHunks := len(d.Hunks())
		readOnlyAdded, readOnlyDeleted := d.Stats()

		// Toggle Editable without changing buffer versions; stats and toolbar count must refresh.
		d.Editable = true
		rev.Set(rev.Peek() + 1)
		tt.Frame()
		tt.Frame()
		if d.Old.Version() != oldVer || d.New.Version() != newVer {
			t.Fatal("test precondition: buffer versions changed")
		}
		editHunks := len(d.Hunks())
		editAdded, editDeleted := d.Stats()
		if editHunks == readOnlyHunks && editAdded == readOnlyAdded && editDeleted == readOnlyDeleted {
			t.Fatalf("test precondition: toggling Editable on \"a\\n\" vs \"a\" did not change native diff (hunks=%d +%d -%d)",
				editHunks, editAdded, editDeleted)
		}
		if editHunks == 0 {
			if !tt.HasText("No changes") && !tt.HasText("无改动") {
				t.Fatalf("toolbar did not refresh to the equal state after Editable=true: texts=%v", tt.Texts())
			}
			if !tt.HasText("No text differences") && !tt.HasText("没有文本差异") {
				t.Fatalf("status bar did not refresh to equal state after Editable=true: texts=%v", tt.Texts())
			}
		}

		// Toggle Editable back to false with unchanged buffer versions; stats and hunks must refresh back.
		d.Editable = false
		rev.Set(rev.Peek() + 1)
		tt.Frame()
		tt.Frame()
		if gotHunks := len(d.Hunks()); gotHunks != readOnlyHunks {
			t.Fatalf("toggling Editable back gave %d hunks, want %d", gotHunks, readOnlyHunks)
		}
		gotAdded, gotDeleted := d.Stats()
		if gotAdded != readOnlyAdded || gotDeleted != readOnlyDeleted {
			t.Fatalf("stats mismatch after toggling back: got (+%d,-%d), want (+%d,-%d)", gotAdded, gotDeleted, readOnlyAdded, readOnlyDeleted)
		}
		if readOnlyHunks > 0 && !tt.HasText(fmt.Sprintf("0 / %d", readOnlyHunks)) && !tt.HasText(fmt.Sprintf("1 / %d", readOnlyHunks)) {
			t.Fatalf("toolbar hunk count did not refresh after toggling Editable back to false: texts=%v", tt.Texts())
		}
	})

	t.Run("sticky-hunk-bar-clears-on-editable-toggle", func(t *testing.T) {
		d := editor.DiffState{
			Old:         editor.NewBuffer("alpha\nbeta\ngamma\n"),
			New:         editor.NewBuffer("alpha\nBETA\ngamma\n"),
			Editable:    true,
			HunkActions: true,
		}
		d.RenderHunkActions = func(bar ui.Element, _ *editor.DiffHunkActions) {
			bar.Style(st.Direction(st.Horizontal)).Children(func() {
				ui.Button("HunkAction").Style(st.Height(20)).KeepFocus()
			})
		}
		rev := ui.NewSignal(uint64(0))
		tt := tester(t, func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{Revision: rev.Get, Controls: true, Height: 240})
		}, 640, 340)
		tt.SetLocale("en")

		oldVer, newVer := d.Old.Version(), d.New.Version()
		delLine, ok := tt.AccessByRole(ui.RoleDeletion, "beta")
		if !ok {
			t.Fatal("missing deleted hunk line")
		}
		// Hover the hunk line and verify the floating action bar actually mounts.
		tt.MoveTo(ui.Point{X: delLine.Bounds.X + 24, Y: delLine.Bounds.Y + delLine.Bounds.H/2})
		tt.Frame()
		btn, ok := tt.AccessByRole(ui.RoleButton, "HunkAction")
		if !ok || btn.Bounds.W <= 0 || btn.Bounds.H <= 0 {
			t.Fatalf("precondition: hunk action button did not mount on hover: %+v", btn)
		}
		// Move pointer onto the floating sibling bar itself so native diff stops
		// supplying observed hunk actions while bar.Hovered() keeps the sticky bar alive.
		tt.MoveTo(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
		tt.Frame()
		if _, stillOpen := tt.AccessByRole(ui.RoleButton, "HunkAction"); !stillOpen {
			t.Fatal("precondition: sticky hunk bar did not remain open while pointer hovered it")
		}

		// Toggle Editable with unchanged buffer versions; the cached sticky hunk bar must exit immediately.
		d.Editable = false
		rev.Set(rev.Peek() + 1)
		tt.Frame()
		if d.Old.Version() != oldVer || d.New.Version() != newVer {
			t.Fatal("test precondition: buffer versions changed")
		}
		if _, dangling := tt.AccessByRole(ui.RoleButton, "HunkAction"); dangling {
			t.Fatal("sticky hunk action bar stayed dangling after toggling Editable with unchanged buffer versions")
		}
	})
}

func TestDiffViewerWrappedGutterAnnotationReuseAndOwnerSwap(t *testing.T) {
	longOld := strings.Repeat("oldword ", 30) + "\nunchanged\n"
	longNew := strings.Repeat("newword ", 30) + "\nunchanged\n"
	renderAnn := func(a editor.DiffAnnotation) {
		ui.Text(fmt.Sprint(a.Key))
	}
	renderFresh := func(oldText, newText string, anns []editor.DiffAnnotation) (*image.RGBA, ui.Rect, ui.Rect) {
		t.Helper()
		fresh := &editor.DiffState{
			Old:              editor.NewBuffer(oldText),
			New:              editor.NewBuffer(newText),
			Wrap:             true,
			Annotations:      anns,
			RenderAnnotation: renderAnn,
		}
		ft := tester(t, func() {
			diffviewer.DiffViewer(fresh, diffviewer.Options{Height: 260, HideHeader: true, HideStatus: true})
		}, 520, 320)
		ft.SetLocale("en")
		ft.Frame()
		oldPane, okOld := ft.AccessByRole(ui.RoleTextField, "Old text")
		newPane, okNew := ft.AccessByRole(ui.RoleTextField, "New text")
		if !okOld || !okNew {
			t.Fatalf("missing diff panes in fresh render: old=%v new=%v", okOld, okNew)
		}
		return ft.Image(), oldPane.Bounds, newPane.Bounds
	}
	assertGuttersMatch := func(stage string, got, want *image.RGBA, oldPane, newPane ui.Rect) {
		t.Helper()
		const gutterSampleW = 46
		for _, pane := range []struct {
			name string
			r    ui.Rect
		}{
			{"old-gutter", oldPane},
			{"new-gutter", newPane},
		} {
			x0, x1 := int(pane.r.X), min(int(pane.r.X)+gutterSampleW, got.Bounds().Max.X)
			y0, y1 := int(pane.r.Y), min(int(pane.r.Y+pane.r.H), got.Bounds().Max.Y)
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					gp, wp := got.RGBAAt(x, y), want.RGBAAt(x, y)
					if gp != wp {
						t.Fatalf("%s %s pixel mismatch at (%d,%d): got %v, want %v", stage, pane.name, x, y, gp, wp)
					}
				}
			}
		}
	}

	twoAnns := []editor.DiffAnnotation{
		{Side: editor.DiffNew, Line: 0, Height: 48, Key: "n1"},
		{Side: editor.DiffNew, Line: 0, Height: 24, Key: "n2"},
	}
	oneAnn := twoAnns[:1]

	first := &editor.DiffState{
		Old:              editor.NewBuffer(longOld),
		New:              editor.NewBuffer(longNew),
		Wrap:             true,
		Annotations:      append([]editor.DiffAnnotation(nil), twoAnns...),
		RenderAnnotation: renderAnn,
	}
	secondOld := strings.Repeat("alpha ", 30) + "\nkeep\n"
	secondNew := strings.Repeat("omega ", 30) + "\nkeep\n"
	second := &editor.DiffState{
		Old:  editor.NewBuffer(secondOld),
		New:  editor.NewBuffer(secondNew),
		Wrap: true,
	}
	active := ui.NewSignal(first)
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() {
		ui.DynamicOn(active.Get, func(d *editor.DiffState) {
			diffviewer.DiffViewer(d, diffviewer.Options{Revision: rev.Get, Height: 260, HideHeader: true, HideStatus: true})
		})
	}, 520, 320)
	tt.SetLocale("en")
	tt.Frame()

	// 1. Reduce from 2 annotations to 1 on the same owner: wrapped gutter tint must match a fresh mount pixel-for-pixel.
	first.Annotations = append([]editor.DiffAnnotation(nil), oneAnn...)
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	wantOne, oldPane, newPane := renderFresh(longOld, longNew, oneAnn)
	assertGuttersMatch("after-reducing-to-one-annotation", tt.Image(), wantOne, oldPane, newPane)

	// 2. Close all annotations on the same owner: wrapped gutter tint must match a fresh zero-annotation mount pixel-for-pixel.
	first.Annotations = nil
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	wantNone, oldPane, newPane := renderFresh(longOld, longNew, nil)
	assertGuttersMatch("after-closing-all-annotations", tt.Image(), wantNone, oldPane, newPane)

	// 3. Repopulate annotations on first, then swap to a second owner with wrapped changed line 0 and no annotations:
	//    stale annotation heights from first must not clip second's wrapped gutter tint.
	first.Annotations = append([]editor.DiffAnnotation(nil), twoAnns...)
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	active.Set(second)
	tt.Frame()
	wantSecond, oldPane, newPane := renderFresh(secondOld, secondNew, nil)
	assertGuttersMatch("after-owner-swap", tt.Image(), wantSecond, oldPane, newPane)
}

func TestDiffViewerRestoresInjectedRenderCallbacks(t *testing.T) {
	d := editor.DiffState{
		Old: editor.NewBuffer("alpha\nbeta\n"),
		New: editor.NewBuffer("alpha\ngamma\n"),
	}
	var called bool
	d.RenderAnnotation = func(editor.DiffAnnotation) { called = true }
	mounted := ui.NewSignal(true)
	tt := tester(t, func() {
		ui.Show(mounted, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 180}) })
	}, 520, 320)
	mounted.Set(false)
	tt.Frame()
	// The original callback can run outside the retired viewer's UI scope.
	d.RenderAnnotation(editor.DiffAnnotation{})
	if !called {
		t.Fatal("unmount lost host annotation renderer")
	}
	if d.RenderFindBar != nil || d.RenderGoToLine != nil || d.RenderHunkActions != nil {
		t.Fatalf("unmount leaked injected callbacks: find=%v goto=%v hunk=%v",
			d.RenderFindBar != nil, d.RenderGoToLine != nil, d.RenderHunkActions != nil)
	}
	if d.Theme == nil {
		t.Fatal("DiffViewer must retain resolved s.Theme after build")
	}

	// Early return via panic inside caller Actions slot must also restore callbacks.
	d2 := editor.DiffState{
		Old: editor.NewBuffer("one\n"),
		New: editor.NewBuffer("two\n"),
	}
	recovered := false
	func() {
		defer func() {
			if recover() != nil {
				recovered = true
			}
		}()
		tester(t, func() {
			diffviewer.DiffViewer(&d2, diffviewer.Options{
				Height: 180,
				Actions: func() {
					panic("abort build")
				},
			})
		}, 520, 320)
	}()
	if !recovered {
		t.Fatal("expected panic from Actions slot")
	}
	if d2.RenderFindBar != nil || d2.RenderGoToLine != nil || d2.RenderHunkActions != nil {
		t.Fatalf("early return leaked injected callbacks: find=%v goto=%v hunk=%v",
			d2.RenderFindBar != nil, d2.RenderGoToLine != nil, d2.RenderHunkActions != nil)
	}

	// Host callback dynamically installed inside Options.Actions must persist across frames.
	d3 := editor.DiffState{
		Old: editor.NewBuffer("alpha\n"),
		New: editor.NewBuffer("beta\n"),
	}
	installed := false
	customFindCalled := false
	customFind := func(bar ui.Element, f *editor.FindBar) {
		customFindCalled = true
		bar.Children(func() { ui.Text("host-dynamic-find") })
	}
	tt3 := tester(t, func() {
		diffviewer.DiffViewer(&d3, diffviewer.Options{
			Height: 180,
			Actions: func() {
				if !installed {
					installed = true
					d3.RenderFindBar = customFind
				}
			},
		})
	}, 520, 320)
	tt3.Frame()
	if d3.RenderFindBar == nil {
		t.Fatal("DiffViewer cleared RenderFindBar dynamically installed in Actions")
	}
	d3.Run(editor.Find)
	tt3.Frame()
	if !customFindCalled || !tt3.HasText("host-dynamic-find") {
		t.Fatalf("dynamically installed RenderFindBar did not persist across frames: called=%v", customFindCalled)
	}
}

func TestExpandUnchangedIdleZeroFrames(t *testing.T) {
	var oldLines, newLines strings.Builder
	for i := range 60 {
		line := fmt.Sprintf("line %02d unchanged content\n", i)
		oldLines.WriteString(line)
		if i == 30 {
			newLines.WriteString("line 30 modified content\n")
		} else {
			newLines.WriteString(line)
		}
	}
	d := editor.DiffState{
		Old:             editor.NewBuffer(oldLines.String()),
		New:             editor.NewBuffer(newLines.String()),
		ExpandUnchanged: true,
	}
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 240})
	}, 640, 360)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("ExpandUnchanged diff viewer kept scheduling layout frames while idle")
	}
}

func TestDiffViewerEmptySideAnnotationKeySemantics(t *testing.T) {
	type typedNilKey struct{ tag string }

	t.Run("nil vs typed-nil triggers re-render", func(t *testing.T) {
		var renderedKeys []string
		d := editor.DiffState{
			Old: editor.NewBuffer(""),
			New: editor.NewBuffer("added line\n"),
			Annotations: []editor.DiffAnnotation{
				{Side: editor.DiffOld, Line: 0, Height: 24, Key: nil},
			},
			RenderAnnotation: func(a editor.DiffAnnotation) {
				if a.Key == nil {
					renderedKeys = append(renderedKeys, "untyped-nil")
					ui.Text("untyped-nil-note")
				} else {
					renderedKeys = append(renderedKeys, "typed-nil")
					ui.Text("typed-nil-note")
				}
			},
		}
		rev := ui.NewSignal(uint64(1))
		tt := tester(t, func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{Revision: rev.Get, Height: 220, HideHeader: true, HideStatus: true})
		}, 520, 260)
		tt.SetLocale("en")
		tt.Frame()
		before := len(renderedKeys)
		if !tt.HasText("untyped-nil-note") || before == 0 || renderedKeys[before-1] != "untyped-nil" {
			t.Fatalf("initial nil annotation did not render: keys=%v", renderedKeys)
		}

		var tk *typedNilKey
		d.Annotations = []editor.DiffAnnotation{
			{Side: editor.DiffOld, Line: 0, Height: 24, Key: tk},
		}
		rev.Set(2)
		tt.Frame()
		if !tt.HasText("typed-nil-note") || len(renderedKeys) <= before || renderedKeys[len(renderedKeys)-1] != "typed-nil" {
			t.Fatalf("switching Key from nil to typed-nil did not re-render: before=%d keys=%v", before, renderedKeys)
		}
	})

	t.Run("equal byte-slice keys preserve mounted note without remount", func(t *testing.T) {
		renderCount := 0
		d := editor.DiffState{
			Old: editor.NewBuffer(""),
			New: editor.NewBuffer("added line\n"),
			Annotations: []editor.DiffAnnotation{
				{Side: editor.DiffOld, Line: 0, Height: 24, Key: []byte("k1")},
			},
			RenderAnnotation: func(a editor.DiffAnnotation) {
				renderCount++
				ui.Text("byte-key-note")
			},
		}
		rev := ui.NewSignal(uint64(1))
		tt := tester(t, func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{Revision: rev.Get, Height: 220, HideHeader: true, HideStatus: true})
		}, 520, 260)
		tt.SetLocale("en")
		tt.Frame()
		before := renderCount
		if before == 0 {
			t.Fatal("initial []byte annotation did not render")
		}

		// Replace with a distinct []byte slice of equal contents and bump Revision:
		// the empty-side fileNote memo must recognize equal keys and skip remounting.
		d.Annotations = []editor.DiffAnnotation{
			{Side: editor.DiffOld, Line: 0, Height: 24, Key: []byte("k1")},
		}
		rev.Set(2)
		tt.Frame()
		if renderCount != before {
			t.Fatalf("equal []byte annotation keys spuriously remounted: before=%d after=%d", before, renderCount)
		}
	})
}

func TestDiffViewerHeaderTooltipOnlyWhenTruncated(t *testing.T) {
	d := editor.DiffState{
		Old: editor.NewBuffer("old\n"),
		New: editor.NewBuffer("new\n"),
	}
	title := ui.NewSignal("config.go")
	oldTitle := ui.NewSignal("base")
	newTitle := ui.NewSignal("working")
	width := ui.NewSignal(float32(560))
	tt := tester(t, func() {
		ui.Column().Style(st.Padding(20), st.Dynamic(func() st.Attr { return st.Width(width.Get()) })).Children(func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{
				Title:    title.Get,
				OldTitle: oldTitle.Get,
				NewTitle: newTitle.Get,
				Height:   120,
			})
		})
	}, 640, 260)
	tt.SetLocale("en")
	tt.Frame()

	hoverTip := func(target string) (ui.AccessInfo, bool) {
		r, ok := tt.Find(target)
		if !ok {
			t.Fatalf("missing DiffViewer header text %q", target)
		}
		tt.MoveTo(r.Center())
		tt.Advance(time.Second)
		return tt.AccessByRole(ui.RoleTooltip, "")
	}

	if tip, ok := hoverTip("config.go"); ok {
		t.Fatalf("untruncated DiffViewer title showed tooltip: %+v", tip)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	if tip, ok := hoverTip("base → working"); ok {
		t.Fatalf("untruncated DiffViewer version caption showed tooltip: %+v", tip)
	}

	tt.MoveTo(ui.Point{X: 2, Y: 2})
	longTitle := "internal/services/configuration/very-long-diff-viewer-filename.go"
	longOld := "release/2026-12-production-baseline"
	longNew := "feature/worktree-interactive-diff-improvements"
	longCaption := longOld + " → " + longNew
	title.Set(longTitle)
	oldTitle.Set(longOld)
	newTitle.Set(longNew)
	width.Set(220)
	tt.Frame()

	if tip, ok := hoverTip(longTitle); !ok || tip.Name != longTitle {
		t.Fatalf("truncated DiffViewer title missing tooltip: ok=%t tip=%+v", ok, tip)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	if tip, ok := hoverTip(longCaption); !ok || tip.Name != longCaption {
		t.Fatalf("truncated DiffViewer version caption missing tooltip: ok=%t tip=%+v", ok, tip)
	}
}
