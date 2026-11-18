package gallery

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestContentsGalleryArticleNavigation(t *testing.T) {
	for _, width := range []int{530, 920} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			entry, ok := LookupCatalogCode("TableOfContents-01")
			if !ok || entry.ID != "table-of-contents" {
				t.Fatalf("missing real article registration: %+v", entry)
			}
			tt := ui.NewTester(func(c *ui.Context) {
				entry.render(nil, c, demoSize{ContentWidth: float32(width)})
			}, width, 720)
			tt.SetLocale("en")
			directory := galleryText("en", "tocLabel")
			const first, last = "消费者服务条款", "回到官方原文"
			button := func(label string) ui.AccessInfo {
				t.Helper()
				row, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok {
					t.Fatalf("missing article link %q", label)
				}
				return row
			}
			articleHeading := func(label string) ui.AccessInfo {
				t.Helper()
				heading, ok := tt.AccessByRole(ui.RoleHeading, label)
				if !ok {
					t.Fatalf("missing native article heading %q", label)
				}
				return heading
			}
			// The official SDK reads the preceding committed layout during View.
			if !markdown.HeadingTrackingAvailable() {
				tt.Frame()
			}
			landmark, ok := tt.AccessByRole(ui.RoleNavigation, directory)
			if !ok {
				t.Fatalf("missing navigation landmark %q", directory)
			}
			row := button(first)
			tt.ClickAt(row.Bounds.X+8, row.Bounds.Y+8)
			tt.Key(0, ui.KeyEnd)
			tt.Key(0, ui.KeyEnter)
			tt.Advance(time.Second)
			if row := button(last); !row.Focused || row.Current != ui.CurrentLocation || row.Offscreen ||
				row.Bounds.Y+row.Bounds.H > landmark.Bounds.Y+landmark.Bounds.H {
				t.Fatalf("keyboard jump did not focus and reveal the current link: %+v", row)
			}
			if heading := articleHeading(last); heading.Offscreen {
				t.Fatalf("keyboard jump left the article at its previous position: %+v", heading)
			}
			// Scroll inside the article, outside the directory, in either layout.
			x, y := float32(90), float32(300)
			if width < 620 {
				y += landmark.Bounds.Y + landmark.Bounds.H
			}
			tt.Scroll(x, y, 0, -10000)
			tt.Advance(time.Second)
			if row := button(last); !row.Focused || row.Current != ui.CurrentNone {
				t.Fatalf("manual article input did not release the jump while retaining focus: %+v", row)
			}
			start := articleHeading(first).Bounds.Y
			tt.Key(0, ui.KeyEnter)
			tt.Advance(65 * time.Millisecond)
			if heading := articleHeading(first); heading.Bounds.Y >= start || button(last).Current != ui.CurrentNone {
				t.Fatalf("article did not start a gradual jump: %g -> %g", start, heading.Bounds.Y)
			}
			tt.Wheel(x, y, 0, -10000)
			tt.Advance(time.Second)
			if heading := articleHeading(first); heading.Bounds.Y != start || button(last).Current != ui.CurrentNone {
				t.Fatalf("wheel input did not interrupt the in-flight jump: heading Y=%g, want %g", heading.Bounds.Y, start)
			}
			if tt.FramePending() {
				t.Fatal("article and directory did not settle")
			}
		})
	}
}
