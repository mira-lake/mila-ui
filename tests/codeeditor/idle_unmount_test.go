package codeeditor_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCodeEditorZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	ref := filetree.FileRef{
		Server:  "local",
		Session: "s1",
		Root:    "/workspace",
		Source:  "disk",
		Window:  "w1",
		Path:    "/workspace/main.go",
	}
	doc := codeeditor.NewFileDocument(ref)
	t.Cleanup(doc.Close)
	doc.ApplyRead(doc.BeginRead(), codeeditor.FileSnapshot{
		Ref:      ref,
		Version:  "v1",
		Text:     "package main\n\nfunc main() {\n\tprintln(\"hello\")\n}\n",
		Kind:     "go",
		State:    codeeditor.FileComplete,
		Writable: true,
		Encoding: "UTF-8",
	})

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			ui.Show(mounted, func() {
				codeeditor.CodeEditor(&doc.Editor, codeeditor.Options{
					Title:     prop.Str("main.go"),
					Revision:  doc.Revision,
					Controls:  true,
					Copy:      true,
					Style:     codeblock.CodeStyleMila,
					ColorMode: codeblock.CodeColorAuto,
				}).Key("codeeditor-idle")
			})
		})
	}, testkit.WithSize(640, 480))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Trigger a buffer update + copy confirmation timer, advance past confirmation expiry, and verify zero idle repaints.
	doc.Editor.Buffer.Set("package main\n\nfunc main() {\n\tprintln(\"updated\")\n}\n")
	doc.Refresh()
	h.Frame()
	h.MustClick("Copy edited text")
	h.Advance(3 * time.Second)
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Focus the editor and open the find panel, verify its input owns focus, then unmount while focused.
	a := h.MustAccessByRole(ui.RoleTextField, "main.go")
	h.ClickAt(ui.Point{X: a.Bounds.X + 40, Y: a.Bounds.Y + 12})
	h.Key(ui.Ctrl, ui.KeyF)
	h.SettleFrames(4)
	if !h.Focused("Find text") {
		t.Fatal("Find text input did not receive focus after Ctrl+F")
	}
	h.UnmountFocusedInput(mounted)
	testkit.AssertCleanUnmount(t, h, mounted)
	doc.Close()
}
