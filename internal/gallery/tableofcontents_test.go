package gallery

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
)

func TestContentsGalleryArticleNavigation(t *testing.T) {
	for _, width := range []int{530, 920} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			entry, ok := LookupCatalogCode("TableOfContents-01")
			if !ok || entry.ID != "table-of-contents" {
				t.Fatalf("missing real article registration: %+v", entry)
			}
			tt := newGalleryTester(t, func() {
				entry.render(nil, demoSize{ContentWidth: float32(width)})
			}, float32(width), 720)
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
			// Commit the measured heading positions before sending input.
			tt.Frame()
			tt.Frame()
			landmark, ok := tt.AccessByRole(ui.RoleNavigation, directory)
			if !ok {
				t.Fatalf("missing navigation landmark %q", directory)
			}
			row := button(first)
			tt.ClickAt(ui.Point{X: row.Bounds.X + 8, Y: row.Bounds.Y + 8})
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
			tt.Scroll(ui.Point{X: x, Y: y}, 0, -10000)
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
			tt.Wheel(ui.Point{X: x, Y: y}, 0, -10000, false, 0)
			tt.Advance(time.Second)
			if heading := articleHeading(first); heading.Bounds.Y != start || button(last).Current != ui.CurrentNone {
				t.Fatalf("wheel input did not interrupt the in-flight jump: heading Y=%g, want %g", heading.Bounds.Y, start)
			}
			if galleryPending(tt) {
				t.Fatal("article and directory did not settle")
			}
		})
	}
}

func TestContentsReadingPositionsBelongToEachPresentation(t *testing.T) {
	first, second := newContentsDemo(), newContentsDemo()
	current := ui.NewSignal(first)
	tt := newGalleryTester(t, func() {
		ui.DynamicOn(current.Get, func(d *contentsDemo) {
			contentsViewWithDemo(920, codeblock.CodeStyleAuto, d)
		})
	}, 920, 720)
	tt.Advance(time.Second)
	tt.Scroll(ui.Point{X: 90, Y: 300}, 0, 360)
	tt.Advance(time.Second)
	before := first.reader.Scroll().Y()
	if before <= 0 {
		t.Fatal("article did not scroll")
	}
	current.Set(second)
	tt.Advance(time.Second)
	if second.reader.Scroll().Y() != 0 || first.reader.Scroll().Y() != before {
		t.Fatal("another article inherited or reset the current reading position")
	}
	current.Set(first)
	tt.Advance(time.Second)
	if y := first.reader.Scroll().Y(); y != before || galleryPending(tt) {
		t.Fatalf("reopened article y=%g, want %g with no pending work", y, before)
	}
	tt.Resize(530, 720)
	tt.Advance(time.Second)
	if first.reader.Scroll().Y() <= 0 || galleryPending(tt) {
		t.Fatal("switching to a narrow article lost its reading position or did not settle")
	}
}

func TestContentsCompiledExampleIsStatic(t *testing.T) {
	s := New()
	defer s.Close()
	detail := contentsSections(s)
	if detail.BuildCode != nil || detail.resolveCode() != compiledExample("TableOfContents-01") {
		t.Fatalf("TableOfContents-01 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
}

func TestTableOfContentsDetailOmitsDuplicateHeadingAndExpandsViewport(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TableOfContents-01")
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	title := galleryText("en", "tocTitle")
	if !tt.HasText(title) {
		t.Fatalf("TableOfContents-01 missing page title %q", title)
	}
	if _, dup := tt.AccessByRole(ui.RoleHeading, title); dup {
		t.Fatalf("TableOfContents-01 still renders duplicate stage heading %q", title)
	}

	landmark, ok := tt.AccessByRole(ui.RoleNavigation, galleryText("en", "tocLabel"))
	if !ok {
		t.Fatal("missing table of contents navigation landmark")
	}
	if landmark.Bounds.H < 480 || landmark.Bounds.Y+landmark.Bounds.H > 900 {
		t.Fatalf("desktop TOC landmark bounds = %+v, want height >= 480 and inside 900px viewport", landmark.Bounds)
	}
	// Extra reclaimed height should reveal later sections on first view.
	for _, label := range []string{"费用与暂停", "终止与争议"} {
		row, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || row.Offscreen || row.Bounds.Y+row.Bounds.H > landmark.Bounds.Y+landmark.Bounds.H {
			t.Fatalf("expected %q to be visible in expanded TOC viewport (row=%+v landmark=%+v)", label, row, landmark.Bounds)
		}
	}
}
