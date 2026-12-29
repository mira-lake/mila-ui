package gallery

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestContentsGalleryArticleNavigation(t *testing.T) {
	for _, width := range []int{530, 920} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			entry, ok := LookupCatalogCode("TableOfContents-01")
			if !ok || entry.key != "table-of-contents" {
				t.Fatalf("missing real article registration: %+v", entry)
			}
			tt := newGalleryTester(t, func() {
				entry.render(nil, demoSize{ContentWidth: float32(width)})
			}, float32(width), 720)
			tt.SetLocale("en")
			directory := galleryText("en", "tocLabel")
			const first, last = "Consumer Terms", "Official Sources"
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
			contentsViewWithDemo(920, codeblock.CodeStyleAuto, nil, d, nil)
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
	assertSinglePageHeading(t, tt, "TableOfContents-01", "en", title)

	landmark, ok := tt.AccessByRole(ui.RoleNavigation, galleryText("en", "tocLabel"))
	if !ok {
		t.Fatal("missing table of contents navigation landmark")
	}
	if landmark.Bounds.H < 480 || landmark.Bounds.Y+landmark.Bounds.H > 900 {
		t.Fatalf("desktop TOC landmark bounds = %+v, want height >= 480 and inside 900px viewport", landmark.Bounds)
	}
	// Extra reclaimed height should reveal later sections on first view.
	for _, label := range []string{"Fees & Suspension", "Terms & Disputes"} {
		row, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || row.Offscreen || row.Bounds.Y+row.Bounds.H > landmark.Bounds.Y+landmark.Bounds.H {
			t.Fatalf("expected %q to be visible in expanded TOC viewport (row=%+v landmark=%+v)", label, row, landmark.Bounds)
		}
	}

	// The page can clip the top of the reader while its directory is still usable.
	page := s.documentState()
	page.Scroll.ScrollTo(0, page.Scroll.MaxY())
	tt.Frame()
	if clip := s.contentsDemo().reader.View().Shown().Y; clip <= 20 {
		t.Fatalf("test requires the page to clip the reader above its reading line, got %g", clip)
	}
	const target = "Fees & Suspension"
	row, ok := tt.AccessByRole(ui.RoleButton, target)
	if !ok || row.Offscreen {
		t.Fatalf("missing directory entry %q after scrolling the page", target)
	}
	tt.ClickAt(row.Bounds.Center())
	tt.Frame()
	heading, ok := tt.AccessByRole(ui.RoleHeading, target)
	if !ok || heading.Offscreen || heading.Bounds.Y <= page.viewport.Bounds().Y || page.Scroll.Y() != page.Scroll.MaxY() {
		t.Fatalf("jump to %q: heading=%+v, page=%+v, scroll=%g/%g", target, heading.Bounds, page.viewport.Bounds(), page.Scroll.Y(), page.Scroll.MaxY())
	}
}

func TestTableOfContentsReadingLineFollowsPage(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/TableOfContents-01")
	page := s.documentState()
	*page.collapsed("go-code") = false
	tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Advance(time.Second)
	d := s.contentsDemo()
	scroll := d.reader.Scroll()
	top := page.viewport.LayoutBounds().Y
	start := d.reader.View().LayoutBounds().Y - top
	movePage := func(y float32) {
		t.Helper()
		page.Scroll.ScrollTo(0, y)
		tt.Frame()
		tt.Advance(time.Second)
		if page.Scroll.Y() != y {
			t.Fatalf("page reached %g of %g, want %g", page.Scroll.Y(), page.Scroll.MaxY(), y)
		}
	}
	current := func(label string) ui.AccessInfo {
		t.Helper()
		row, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || row.Current != ui.CurrentLocation {
			t.Errorf("expected %q at reader Y=%g, page Y=%g", label, scroll.Y(), page.Scroll.Y())
		}
		return row
	}

	// Cross a heading with page scroll alone, then remount at that same clip.
	positions := make(map[string]float32)
	for _, h := range d.reader.Headings() {
		positions[h.Label] = h.Position
	}
	clip := positions["Acceptable Use"] - positions["Eligibility"] - 15
	scroll.ScrollTo(0, positions["Eligibility"]+10)
	tt.Frame()
	tt.Advance(time.Second)
	current("Eligibility")
	movePage(start + clip)
	current("Acceptable Use")
	s.selectAppearance(theme.AppearanceLight)
	tt.Advance(time.Second)
	current("Acceptable Use")
	tt.Resize(640, 900)
	tt.Advance(time.Second)
	if y := d.reader.View().LayoutBounds().Y + scroll.Y(); y <= page.viewport.LayoutBounds().Y {
		t.Fatalf("expected the compact reader below the directory, got Y=%g", y)
	}
	tt.Resize(1440, 900)
	tt.Advance(time.Second)
	current("Acceptable Use")
	movePage(0)
	tt.ClickAt(current("Eligibility").Bounds.Center())
	tt.Advance(time.Second)
	movePage(start + clip)
	current("Accounts & Access")
	movePage(0)
	current("Eligibility")
	scroll.ScrollTo(0, 0)
	tt.Advance(time.Second)
	movePage(start + positions["Eligibility"])
	current("Eligibility")
	movePage(0)

	// At the end of the article the page can hide every text block while
	// still showing a clickable row. The last case has less than a line left.
	for _, tc := range []struct {
		label string
		clip  float32
	}{{"Regional Notice", 313}, {"Official Sources", contentsDesktopReaderHeight - 36}} {
		scroll.ScrollTo(0, scroll.MaxY())
		tt.Advance(time.Second)
		last, _ := tt.AccessByRole(ui.RoleHeading, "Official Sources")
		movePage(start + tc.clip)
		row, ok := tt.AccessByRole(ui.RoleButton, tc.label)
		if v := d.reader.View(); v.Shown().H != 0 || !ok || row.Offscreen || row.Bounds.Center().Y < top {
			t.Fatalf("need only trailing space and a clickable row, got article=%+v row=%+v", v.Shown(), row.Bounds)
		}
		tt.ClickAt(row.Bounds.Center())
		tt.Advance(time.Second)
		h, ok := tt.AccessByRole(ui.RoleHeading, tc.label)
		if !ok || h.Offscreen || h.Bounds.Y < top+19 || h.Bounds.Y > top+21 || last.Bounds.H <= 0 || h.Bounds.H < last.Bounds.H-1 {
			t.Errorf("jump after clipping %g: heading=%+v, full height=%g, visible top=%g", tc.clip, h.Bounds, last.Bounds.H, top)
		}
		movePage(0)
	}
	if galleryPending(tt) {
		t.Fatal("page and directory did not settle")
	}
}

func TestTableOfContentsHomeWhilePageUpdatesReadingLine(t *testing.T) {
	for _, tc := range []struct {
		target, current string
		reduced         bool
	}{{"Regional Notice", "Confidentiality", false}, {"Official Sources", "Stated Rationale", true}} {
		t.Run(tc.target, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/TableOfContents-01")
			page := s.documentState()
			*page.collapsed("go-code") = false
			tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: tc.reduced}})
			tt.SetLocale("en")
			tt.Advance(time.Second)
			reader := &s.contentsDemo().reader
			top := page.viewport.LayoutBounds().Y
			page.Scroll.ScrollTo(0, reader.View().LayoutBounds().Y-top+313)
			tt.Advance(time.Second)
			reader.Scroll().ScrollTo(0, reader.Scroll().MaxY())
			tt.Advance(time.Second)
			row, ok := tt.AccessByRole(ui.RoleButton, tc.target)
			if !ok || row.Offscreen {
				t.Fatalf("missing visible directory entry %q", tc.target)
			}
			tt.ClickAt(row.Bounds.Center())
			tt.Advance(time.Second)
			if row, ok := tt.AccessByRole(ui.RoleButton, tc.target); !ok || !row.Focused || row.Current != ui.CurrentLocation {
				t.Fatalf("jump did not select %q: %+v", tc.target, row)
			}

			// Showing the focused row moves the page and changes the reading line.
			tt.Key(0, ui.KeyHome)
			tt.Advance(time.Second)
			first, ok := tt.AccessByRole(ui.RoleButton, "Consumer Terms")
			if !ok || !first.Focused || first.Offscreen || first.Bounds.Y < top {
				t.Errorf("Home left first row at %v, focused=%v offscreen=%v, page top=%g", first.Bounds, first.Focused, first.Offscreen, top)
			}
			if row, ok := tt.AccessByRole(ui.RoleButton, tc.current); !ok || row.Current != ui.CurrentLocation {
				t.Errorf("reading marker did not follow the page: %+v", row)
			}
			reader.Scroll().ScrollTo(0, reader.Scroll().MaxY())
			tt.Advance(2 * time.Second)
			if last, ok := tt.AccessByRole(ui.RoleButton, "Official Sources"); !ok || last.Current != ui.CurrentLocation || last.Offscreen || galleryPending(tt) {
				t.Errorf("directory did not follow subsequent article scroll: %+v, pending=%v", last, galleryPending(tt))
			}
		})
	}
}
