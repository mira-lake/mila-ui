package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestHoldButtonGalleryFormsAndHostReset(t *testing.T) {
	for i, id := range holdButtonIDs {
		for _, width := range []int{390, 1440} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%v", id, width, dark), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + id)
					tt := ui.NewTester(s.View, width, 844)
					kind := []string{"Archive", "Delete", "Duration"}[i]
					label := holdCopy("zh-Hans", kind+"Label")
					a, ok := tt.AccessByRole(ui.RoleButton, label)
					if !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width) || a.Bounds.Y+a.Bounds.H > 844 {
						t.Fatalf("first specimen is not usable: %+v", a)
					}
					// Use the specimen bounds; the navigation leaf has the same label.
					tt.Press(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
					tt.Release(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
					d := buttonExampleState(&s.ButtonFamily.Examples, id)
					if d.Confirmed {
						t.Fatal("click confirmed gallery action")
					}
					r := a.Bounds
					tt.Press(r.X+r.W/2, r.Y+r.H/2)
					tt.Advance(2 * time.Second)
					if !d.Confirmed || !tt.HasText(holdCopy("zh-Hans", kind+"Confirmed")) {
						t.Fatal("hold did not confirm")
					}
					tt.Release(r.X+r.W/2, r.Y+r.H/2)
					mustClick(t, tt, holdCopy("zh-Hans", "Reset"))
					if d.Confirmed {
						t.Fatal("demo reset failed")
					}
					if buttonExampleState(&s.ButtonFamily.Previews, id).Confirmed {
						t.Fatal("document state leaked into card")
					}
					for _, longer := range []bool{false, true} {
						d.HoldLong = longer
						d.Disabled, d.Reduced = true, true
						source := d.holdCode(id, "zh-Hans")
						if !strings.Contains(source, "Disabled: true, ReduceMotion: true") {
							t.Fatal("usage ignores demo settings")
						}
						if i == 2 && longer && !strings.Contains(source, "1500 * time.Millisecond") {
							t.Fatal("usage has stale duration")
						}
						if _, err := parser.ParseFile(token.NewFileSet(), "hold.go", "package example\nfunc view(c *ui.Context) {\n"+source+"\n}", 0); err != nil {
							t.Fatal(err)
						}
					}
				})
			}
		}
	}
}
