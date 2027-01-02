package codeeditor_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestEndCompositionRespectsOverlayFocus(t *testing.T) {
	for _, tc := range []struct {
		name      string
		mode      string
		wantEdFoc bool
	}{
		{name: "popover-button", mode: "popover", wantEdFoc: false},
		{name: "popover-autofocus-on-leave", mode: "popover-autofocus", wantEdFoc: false},
		{name: "no-redirect-restores-editor", mode: "", wantEdFoc: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := editor.State{Buffer: editor.NewBuffer("hello")}
			open := ui.NewSignal(false)
			var anchor, overlayBtn ui.Element
			var ctx *ui.Context
			redirected := false

			tt := testkit.New(t, func() {
				ctx = ui.Current()
				ui.Column().Style(s.Size(s.Fill), s.Gap(8)).Children(func() {
					anchor = ui.Button("Anchor")
					ed := codeeditor.CodeEditor(&st, codeeditor.Options{
						Title: prop.Str("Source"),
					})
					if tc.mode != "" {
						ed.OnFocusLeave(func() {
							switch tc.mode {
							case "popover":
								if overlayBtn.Valid() {
									overlayBtn.Focus()
									redirected = overlayBtn.Focused()
								}
							case "popover-autofocus":
								open.Set(true)
								redirected = true
							}
						})
					}
					ui.PopoverBase(anchor, open, func(_ ui.Element) {
						overlayBtn = ui.Button("OverlayAction")
						if tc.mode == "popover-autofocus" {
							overlayBtn.AutoFocus()
						}
					})
				})
			}, testkit.WithSize(700, 480)).Tester
			tt.SetLocale("en")
			tt.Frame()

			if err := tt.Click("Source"); err != nil {
				t.Fatal(err)
			}
			tt.Type(" world")
			if tc.mode == "popover" {
				open.Set(true)
				tt.Frame()
				if !overlayBtn.Valid() {
					t.Fatal("popover button did not mount")
				}
			}
			tt.Compose("ni", 2)
			tt.Frame()
			if !st.Composing() {
				t.Fatal("editor did not enter composition state")
			}

			st.Buffer.Undo()
			st.Refresh()
			tt.Frame()
			tt.Frame()

			if tc.wantEdFoc {
				if !st.Focused() {
					t.Fatal("editor did not restore focus after ending composition without redirect")
				}
				return
			}
			if !redirected {
				t.Fatalf("OnFocusLeave did not redirect focus in mode %s", tc.mode)
			}
			if !overlayBtn.Valid() || !overlayBtn.Focused() || !ctx.FocusInOverlay() || st.Focused() {
				t.Fatalf("endComposition stole focus in mode %s: overlayFocused=%v inOverlay=%v editorFocused=%v",
					tc.mode, overlayBtn.Valid() && overlayBtn.Focused(), ctx.FocusInOverlay(), st.Focused())
			}
		})
	}
}
