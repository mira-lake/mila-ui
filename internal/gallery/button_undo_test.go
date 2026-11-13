package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
)

func TestUndoButtonGalleryFormsAndReceipts(t *testing.T) {
	for _, id := range []string{"button-undo-icon", "button-undo-text", "button-undo-row"} {
		for _, locale := range []string{"zh-Hans", "en"} {
			for _, width := range []int{390, 1440} {
				for _, dark := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/%s/%d/%v", id, locale, width, dark), func(t *testing.T) {
						s := New()
						defer s.Close()
						s.ComponentsOnly, s.Dark = true, dark
						s.RestoreBrowserLocation("#components/" + id)
						tt := ui.NewTester(s.View, width, 844)
						tt.SetLocale(locale)
						label := galleryText(locale, "undoArchive")
						a, ok := tt.AccessByRole(ui.RoleButton, label)
						if !ok || a.Bounds.W < 36 || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width) || a.Bounds.Y+a.Bounds.H > 844 {
							t.Fatalf("first example is not usable: %+v", a)
						}
						mustClick(t, tt, label)
						mustClick(t, tt, galleryText(locale, "undoCancel"))
						d := buttonExampleState(&s.ButtonFamily.Examples, id)
						if d.Undo.Phase() != button.UndoIdle || d.UndoTicket != 0 {
							t.Fatal("undo failed")
						}
						mustClick(t, tt, label)
						tt.Move(0, 0)
						tt.Advance(1250 * time.Millisecond)
						if dir := os.Getenv("MILA_UNDO_EVIDENCE"); dir != "" {
							name := fmt.Sprintf("%s-%s-%d-dark%v.png", id, locale, width, dark)
							saveNativeEvidence(t, tt, dir, name)
						}
						tt.Advance(1250 * time.Millisecond)
						if d.Undo.Phase() != button.UndoCommitting {
							t.Fatal("full reservoir did not submit")
						}
						tt.Advance(400 * time.Millisecond)
						if d.Undo.Phase() != button.UndoSucceeded || d.Undo.Settled() {
							t.Fatal("receipt did not show success feedback")
						}
						tt.Advance(900 * time.Millisecond)
						if !d.Undo.Settled() {
							t.Fatal("success did not settle")
						}
						if id == "button-undo-row" {
							if _, exists := tt.AccessByRole(ui.RoleButton, galleryText(locale, "undoArchived")); exists {
								t.Fatal("completed row did not collapse")
							}
						}
						mustClick(t, tt, galleryText(locale, "undoReset"))
						d.UndoFail, d.UndoFast = true, true
						tt.Frame()
						tt.Advance(300 * time.Millisecond)
						mustClick(t, tt, label)
						tt.Advance(2400 * time.Millisecond)
						if d.Undo.Phase() != button.UndoFailed || d.Undo.Settled() {
							t.Fatal("simulated failure claimed success")
						}
						mustClick(t, tt, galleryText(locale, "undoFailed"))
						if d.Undo.Phase() != button.UndoPending {
							t.Fatal("failed example is not retryable")
						}
						if buttonExampleState(&s.ButtonFamily.Previews, id).Undo.Phase() != button.UndoIdle {
							t.Fatal("document state leaked into directory preview")
						}
					})
				}
			}
		}
	}
}

func TestUndoButtonUsageTracksConfiguration(t *testing.T) {
	for _, id := range []string{"button-undo-icon", "button-undo-text", "button-undo-row"} {
		d := buttonExample{}
		for _, locale := range []string{"en", "zh-Hans"} {
			for _, setting := range []bool{false, true, false} {
				d.Disabled, d.Reduced, d.UndoFast, d.UndoFail = setting, setting, setting, setting
				source := d.undoCode(id, locale)
				if !strings.Contains(source, fmt.Sprintf("Disabled: %t, ReduceMotion: %t", setting, setting)) ||
					!strings.Contains(source, fmt.Sprintf("SimulateFailure = %t", setting)) ||
					(setting && !strings.Contains(source, "2 * time.Second")) {
					t.Fatal("source ignored current settings")
				}
				if _, err := parser.ParseFile(token.NewFileSet(), "undo.go", "package example\nfunc view(c *ui.Context) {\n"+source+"\n}", 0); err != nil {
					t.Fatal(err)
				}
				if n := testing.AllocsPerRun(100, func() { d.undoCode(id, locale) }); n != 0 {
					t.Fatalf("unchanged source regenerated: %g allocations", n)
				}
			}
		}
	}
}

func TestUndoButtonStageDefersUsageUntilDetail(t *testing.T) {
	for _, id := range []string{"button-undo-icon", "button-undo-text", "button-undo-row"} {
		t.Run(id, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly, s.Browser.ModuleStageOnly = true, true
			tt := ui.NewTester(func(c *ui.Context) {
				s.undoButtonSections(id)[0].Body(c, 390)
			}, 390, 320)
			tt.SetLocale("en")
			d := buttonExampleState(&s.ButtonFamily.Examples, id)
			if d.undoSource.ready {
				t.Fatal("pure style stage materialized unused usage")
			}
			mustClick(t, tt, galleryText("en", "undoArchive"))
			tt.Advance(750 * time.Millisecond)
			if d.Undo.Phase() != button.UndoPending || d.undoSource.ready {
				t.Fatal("stage lost interaction or generated hidden usage")
			}
			d.Undo.Reset()
			s.Browser.ModuleStageOnly = false
			tt.Frame()
			if !d.undoSource.ready || !strings.Contains(d.undoSource.text, "button.UndoButton(") {
				t.Fatal("detail did not supply its matching usage")
			}
		})
	}
}
