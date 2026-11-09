package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestManagedRepresentativeLayouts(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{1280, 390} {
			for _, kind := range []string{"agent", "Role", "Skill", "MCP"} {
				t.Run(fmt.Sprint(kind, width, dark), func(t *testing.T) {
					height := 900
					if width == 390 {
						height = 844
					}
					var view func(*ui.Context)
					if kind == "agent" {
						d := NewManagedAgentDemo()
						view = d.View
					} else {
						d := NewManagedResourceDemo()
						d.List.Kind = mila.ManagedKind(kind)
						view = d.View
					}
					mode := mila.AppearanceLight
					if dark {
						mode = mila.AppearanceDark
					}
					a := mila.NewAppearance(mila.AppearanceOptions{Mode: mode})
					tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(a.Theme); ui.Column(c).Fill().Children(func() { view(c) }) }, width, height)
					tt.Frame()
					if dir := os.Getenv("G11_SHOTS"); dir != "" {
						f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s-%d-%v.png", kind, width, dark)))
						if err != nil {
							t.Fatal(err)
						}
						defer f.Close()
						if err = png.Encode(f, tt.Image()); err != nil {
							t.Fatal(err)
						}
					}
				})
			}
		}
	}
}
func TestManagedPublicEditorNativeUndoAndHidden(t *testing.T) {
	s := NewManagedResourceDemo().Editors[0]
	show := true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(false))
		ui.Column(c).Fill().Children(func() {
			ui.Column(c).Hidden(!show).Children(func() { mila.ManagedResourceEditor(c, s, mila.ManagedResourceEditorOptions{}) })
		})
	}, 1280, 900)
	tt.Click("名称")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("新的合成稿")
	if s.Draft.Name != "新的合成稿" {
		t.Fatalf("native input %q", s.Draft.Name)
	}
	show = false
	tt.Frame()
	show = true
	tt.Frame()
	tt.Click("名称")
	tt.Key(ui.Ctrl, ui.KeyZ)
	if s.Draft.Name == "新的合成稿" {
		t.Fatal("undo lost after temporary hiding")
	}
}

func TestManagedExtractionUsesDestinationGuard(t *testing.T) {
	d := NewManagedResourceDemo()
	s := &d.Extract
	s.Open = true
	target := &d.Editors[1].Operation
	// Use the actual extraction consumer; a target's pending save must disable
	// replacement while unrelated read/extract remains a distinct source intent.
	r, _ := target.Begin("save")
	var got []mila.ManagedExtractionChange
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(false))
		mila.ManagedExtraction(c, s, mila.ManagedExtractionOptions{Destination: target, ReplaceID: target.Ref.ID, Change: func(x mila.ManagedExtractionChange) { got = append(got, x) }})
	}, 1280, 900)
	_ = tt.Click("替换指定资源")
	if len(got) != 0 {
		t.Fatal("replacement bypassed target busy guard")
	}
	target.Receive(r, mila.SaveFailed, 0, "failed")
	tt.Frame()
	if err := tt.Click("替换指定资源"); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Request.Ref != target.Ref || !target.Busy() {
		t.Fatal("replacement not bound to original destination")
	}
}

func TestManagedNativeSaveKeepsNewerDraft(t *testing.T) {
	s := NewManagedResourceDemo().Editors[0]
	var sent []mila.ManagedResourceChange
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(mila.Theme(false))
		ui.Column(c).Fill().Children(func() {
			mila.ManagedResourceEditor(c, s, mila.ManagedResourceEditorOptions{Change: func(x mila.ManagedResourceChange) { sent = append(sent, x) }})
		})
	}, 1280, 1200)
	if err := tt.Click("名称"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("sent draft")
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 1 || sent[0].Draft.Name != "sent draft" {
		t.Fatal("save not captured from native draft")
	}
	if err := tt.Click("名称"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("newer draft")
	s.Receive(sent[0].Request, mila.Confirmed, 5, "synthetic readback")
	tt.Frame()
	if s.Draft.Name != "newer draft" || s.Operation.State != mila.Unsaved || len(sent) != 1 {
		t.Fatal("late native receipt cleared/resubmitted draft")
	}
}
