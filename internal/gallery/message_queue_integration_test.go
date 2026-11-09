package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestMessageAndChapterReadingBoundsInGallery(t *testing.T) {
	for _, page := range []int{51, 52} {
		for _, width := range []int{1280, 390} {
			t.Run(fmt.Sprintf("%d/%d", page, width), func(t *testing.T) {
				s := New()
				s.Page = page
				var bounds ui.Rect
				tt := ui.NewTester(func(c *ui.Context) {
					s.View(c)
					if page == 51 {
						bounds = s.MessageHistory.State.Scroll.Bounds(c)
					} else {
						bounds = s.Chapters.State.Scroll.Bounds(c)
					}
				}, width, 844)
				tt.Frame()
				if bounds.H < 100 || bounds.Y < 80 || bounds.Y+bounds.H > 824 {
					t.Fatalf("reader outside real gallery: %+v", bounds)
				}
				if page == 51 {
					tt.Key(ui.Alt, ui.KeyEnd)
					if s.MessageHistory.Pending.Kind != mila.HistoryLatest || !s.MessageHistory.State.Loading {
						t.Fatal("window command did not request latest")
					}
				}
			})
		}
	}
}
