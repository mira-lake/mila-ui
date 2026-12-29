package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestActionButtonGalleryFormsAndNavigation(t *testing.T) {
	for _, id := range []string{"button-copy-icon", "button-copy-text", "button-expand"} {
		for _, width := range []int{390, 1440} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%v", id, width, dark), func(t *testing.T) {
					s := New()
					t.Cleanup(s.Close)
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + codeForKeyForTest(id))
					tt := newGalleryTester(t, s.View, float32(width), 844)
					label := galleryText("zh-Hans", "actionCopyLabel")
					for cycle := 0; cycle < 2; cycle++ {
						a, ok := tt.AccessByRole(ui.RoleButton, label)
						if !ok || a.Bounds.W < 28 || a.Bounds.W > 260 || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width) || a.Bounds.Y+a.Bounds.H > 844 {
							t.Fatalf("first specimen is not usable: %+v", a)
						}
						mustClick(t, tt, label)
						if tt.Clipboard() != galleryText("zh-Hans", "actionSample") {
							t.Fatal("gallery did not copy the shown sample")
						}
						s.RestoreBrowserLocation("#components/module/button")
						tt.Frame()
						tt.Advance(4 * time.Second)
						s.RestoreBrowserLocation("#components/" + codeForKeyForTest(id))
						tt.Frame()
					}
					if directory := os.Getenv("MILA_BUTTON_EVIDENCE"); directory != "" {
						a, _ := tt.AccessByRole(ui.RoleButton, label)
						tt.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
						tt.Advance(250 * time.Millisecond)
						name := fmt.Sprintf("%s-%d-dark%v.png", id, width, dark)
						f, err := os.Create(filepath.Join(directory, name))
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(f, tt.Image())
						f.Close()
						if err != nil {
							t.Fatal(err)
						}
					}
					d := buttonExampleState(&s.ButtonFamily.Examples, id)
					d.Disabled.Set(true)
					d.Reduced.Set(true)
					entry, _ := lookupCatalogKeyForTest(id)
					detail := s.actionButtonDetail(id)
					source := detail.resolveCode()
					if detail.BuildCode != nil || source != compiledExample(entry.Code) {
						t.Fatalf("%s code mismatch (dynamic=%v)", entry.Code, detail.BuildCode != nil)
					}
					if _, err := parser.ParseFile(token.NewFileSet(), "actions.go", "package example\nfunc view() {\n"+source+"\n}", 0); err != nil {
						t.Fatal(err)
					}
					tt.SetClipboard("unchanged")
					tt.Frame()
					tt.Click(label)
					if tt.Clipboard() != "unchanged" {
						t.Fatal("disabled specimen wrote clipboard")
					}
				})
			}
		}
	}
}

func TestActionButtonDirectoryAndDocumentAreIndependent(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	entry, _ := LookupCatalogCode("Button-12")
	preview := ui.NewSignal(false)
	tt := newGalleryTester(t, func() {
		ui.Show(preview, func() {
			s.browserPreview(entry)
		}, func() {
			renderActionButton(entry.key, buttonExampleState(&s.ButtonFamily.Examples, entry.key))
		})
	}, 390, 120)
	label := galleryText("zh-Hans", "actionBranchLabel")
	mustClick(t, tt, label)
	if buttonExampleState(&s.ButtonFamily.Examples, entry.key).Last.Peek() == "" || buttonExampleState(&s.ButtonFamily.Previews, entry.key).Last.Peek() != "" {
		t.Fatal("document action leaked into directory")
	}
	preview.Set(true)
	tt.Frame()
	mustClick(t, tt, label)
	if buttonExampleState(&s.ButtonFamily.Previews, entry.key).Last.Peek() == "" {
		t.Fatal("directory preview is not interactive")
	}
}

func TestActionButtonLiveCopyAfterRemount(t *testing.T) {
	for _, id := range []string{"button-copy-icon", "button-copy-text", "button-expand"} {
		t.Run(id, func(t *testing.T) {
			d := newButtonExample()
			show := ui.NewSignal(true)
			tt := newGalleryTester(t, func() {
				ui.Show(show, func() { renderActionButton(id, d) })
			}, 420, 120)
			tt.SetLocale("en")
			label := galleryText("en", "actionCopyLabel")
			mustClick(t, tt, label)
			if tt.Clipboard() != galleryText("en", "actionSample") || tt.Timers() == 0 {
				t.Fatal("copy never started feedback")
			}
			show.Set(false)
			tt.Frame()
			if tt.Timers() != 0 {
				t.Fatalf("unmounted copy retained %d timers", tt.Timers())
			}
			tt.Advance(4 * time.Second)
			show.Set(true)
			tt.Frame()
			tt.SetClipboard("unchanged")
			d.Disabled.Set(true)
			tt.Frame()
			if b, ok := tt.AccessByRole(ui.RoleButton, label); !ok || !b.Disabled {
				t.Fatal("remounted copy ignored disable")
			}
			tt.Click(label)
			if tt.Clipboard() != "unchanged" {
				t.Fatal("disabled copy still ran")
			}
			d.Disabled.Set(false)
			d.Reduced.Set(true)
			tt.Frame()
			mustClick(t, tt, label)
			tt.MoveTo(ui.Point{X: 400, Y: 110})
			tt.Advance(4 * time.Second)
			if tt.Clipboard() != galleryText("en", "actionSample") || tt.Timers() != 0 || tt.FrameRequested() {
				t.Fatal("replayed copy did not settle")
			}
		})
	}
}

func TestCopyIconButtonTooltipClearsSampleText(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark=%v", dark), func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly, s.Dark = true, dark
			s.RestoreBrowserLocation("#components/Button-10")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale("en")
			sampleText := galleryText("en", "actionSample")
			copyLabel := galleryText("en", "actionCopyLabel")
			sample, ok := tt.AccessByRole(ui.RoleText, sampleText)
			if !ok {
				t.Fatalf("missing sample text %q", sampleText)
			}
			btn, ok := tt.AccessByRole(ui.RoleButton, copyLabel)
			if !ok {
				t.Fatalf("missing copy button %q", copyLabel)
			}
			pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W - 4, Y: btn.Bounds.Y + btn.Bounds.H/2}
			tt.MoveTo(pt)
			tt.Advance(700 * time.Millisecond)
			hoverTip, ok := tt.AccessByRole(ui.RoleTooltip, "")
			if !ok {
				t.Fatal("missing hover tooltip on icon copy button")
			}
			if hoverTip.Bounds.Y < btn.Bounds.Y+btn.Bounds.H || hoverTip.Bounds.Y < sample.Bounds.Y+sample.Bounds.H {
				t.Fatalf("hover tooltip %v overlaps or sits above sample text %v / button %v", hoverTip.Bounds, sample.Bounds, btn.Bounds)
			}
			tt.ClickAt(pt)
			tt.Advance(700 * time.Millisecond)
			if tt.Clipboard() != sampleText {
				t.Fatalf("clipboard = %q, want %q", tt.Clipboard(), sampleText)
			}
			copiedTip, ok := tt.AccessByRole(ui.RoleTooltip, "")
			if !ok {
				t.Fatal("missing copied feedback tooltip")
			}
			if copiedTip.Bounds.Y < btn.Bounds.Y+btn.Bounds.H || copiedTip.Bounds.Y < sample.Bounds.Y+sample.Bounds.H {
				t.Fatalf("copied tooltip %v overlaps or sits above sample text %v / button %v", copiedTip.Bounds, sample.Bounds, btn.Bounds)
			}
		})
	}
}
