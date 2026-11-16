package gallery

import (
	"fmt"
	"maps"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCatalogFilterGeometryMatchesDirectProjection(t *testing.T) {
	for _, width := range []int{390, 1024} {
		for _, emptyBetween := range []bool{false, true} {
			t.Run(fmt.Sprintf("width=%d/empty=%t", width, emptyBetween), func(t *testing.T) {
				visited, direct := New(), New()
				defer visited.Close()
				defer direct.Close()
				visited.ComponentsOnly, direct.ComponentsOnly = true, true
				visited.RestoreBrowserLocation("#components?q=Badge-")
				direct.RestoreBrowserLocation("#components?q=Badge-06")
				entry, ok := LookupCatalogID("badge-navigation")
				if !ok {
					t.Fatal("badge-navigation fixture missing")
				}
				var visitedBounds, directBounds ui.Rect
				probe := func(s *State, bounds *ui.Rect) func(*ui.Context) {
					return func(c *ui.Context) {
						s.View(c)
						if handles := s.Browser.CatalogCardHandles[entry.Index]; handles != nil {
							*bounds = handles.card.Bounds(c)
						}
					}
				}
				opts := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}
				a := ui.NewTesterWith(probe(visited, &visitedBounds), width, 600, opts)
				b := ui.NewTesterWith(probe(direct, &directBounds), width, 600, opts)
				// Commit heights throughout the old projection, and leave its
				// last rows pending at the filter boundary. Row zero now
				// contains Badge-06's own purpose instead of Badge-01's.
				for y := float32(0); y <= visited.Browser.CatalogScroll.MaxY; y += 240 {
					visited.Browser.CatalogScroll.Y = y
					a.Frame()
				}
				visited.Browser.CatalogScroll.Y = visited.Browser.CatalogScroll.MaxY
				a.Frame()
				a.Frame()
				if len(visited.Browser.CatalogRowHeights) < 2 || len(visited.Browser.CatalogMountedRows) == 0 {
					t.Fatal("old projection did not produce measured and pending rows")
				}
				if emptyBetween {
					visited.RestoreBrowserLocation("#components?q=no-such-component")
					a.Frame()
					if len(visited.Browser.CatalogRowHeights) != 0 || len(visited.Browser.CatalogMountedRows) != 0 {
						t.Fatalf("zero results retained old geometry: heights=%v mounted=%v", visited.Browser.CatalogRowHeights, visited.Browser.CatalogMountedRows)
					}
				}
				visited.RestoreBrowserLocation("#components?q=Badge-06")
				visited.Browser.CatalogScroll.Y = 0
				for range 4 {
					a.Frame()
					b.Frame()
				}
				if !maps.Equal(visited.Browser.CatalogRowHeights, direct.Browser.CatalogRowHeights) {
					t.Errorf("filter history changed current row measurements: visited=%v direct=%v", visited.Browser.CatalogRowHeights, direct.Browser.CatalogRowHeights)
				}
				if visited.Browser.CatalogScroll.MaxY != direct.Browser.CatalogScroll.MaxY {
					t.Errorf("filter history changed scroll extent: visited=%v direct=%v", visited.Browser.CatalogScroll.MaxY, direct.Browser.CatalogScroll.MaxY)
				}
				if visitedBounds != directBounds || visitedBounds.W <= 0 || visitedBounds.H <= 0 || visitedBounds.Y < 0 || visitedBounds.Y >= 600 {
					t.Errorf("filter history displaced the actual card: visited=%v direct=%v", visitedBounds, directBounds)
				}
				if visited.Browser.LastFrameHiddenPreviews != 0 {
					t.Errorf("geometry measurement retained %d untouched previews", visited.Browser.LastFrameHiddenPreviews)
				}
			})
		}
	}
}

func TestCatalogTitleOverflowCacheUsesCurrentLayout(t *testing.T) {
	s := New()
	defer s.Close()
	theme := ui.LightTheme()
	width := float32(320.25)
	const title = "Width-sensitive component title iii WWW"
	var overflow, want bool
	measureSecond := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme)
		measured, _ := c.MeasureText(0, ui.Span{Text: title, Font: theme.Font, Size: 14, Weight: 600})
		want = measured > width-32
		overflow = s.catalogTitleOverflows(c, 96, title, width)
		if measureSecond {
			s.catalogTitleOverflows(c, 97, title, width)
		}
	}, 600, 200)
	for _, layout := range []struct {
		width        float32
		locale, font string
	}{
		{300.25, "zh-Hans", ""},
		{300.75, "zh-Hans", ""},
		{320.25, "en", ""},
		{320.25, "en", "monospace"},
		{320.25, "en", "serif"},
		{600.25, "zh-Hans", ""},
	} {
		// Visit a second title through native measurement, then change
		// layout and visit only the first. The second must leave the cache.
		measureSecond = true
		tt.Frame()
		if len(s.Browser.CatalogTitleOverflow) != 2 {
			t.Fatal("second title was not measured in the current layout")
		}
		measureSecond = false
		width, theme.Font = layout.width, layout.font
		tt.SetLocale(layout.locale)
		tt.Frame()
		if overflow != want {
			t.Errorf("overflow at %+v = %v, want current native measurement %v", layout, overflow, want)
		}
		if len(s.Browser.CatalogTitleOverflow) != 1 {
			t.Errorf("layout %+v retained %d historical title entries, want 1", layout, len(s.Browser.CatalogTitleOverflow))
		}
	}
}

func TestCatalogTitleOverflowRechecksFractionalBoundary(t *testing.T) {
	s := New()
	defer s.Close()
	const title = "Component title"
	width := float32(0)
	var overflow bool
	tt := ui.NewTester(func(c *ui.Context) {
		if width == 0 {
			measured, _ := c.MeasureText(0, ui.Span{Text: title, Font: c.Theme().Font, Size: 14, Weight: 600})
			width = measured + 32 - .01
		}
		overflow = s.catalogTitleOverflows(c, 96, title, width)
	}, 600, 200)
	if !overflow {
		t.Fatal("title just beyond its available width has no overflow")
	}
	width += .02
	tt.Frame()
	if overflow {
		t.Fatal("title still overflows after its exact fractional width fits")
	}
}

func TestCatalogToolbarAndCardActionsFitResponsiveWidths(t *testing.T) {
	for _, width := range []int{320, 390, 1280, 2000} {
		for _, locale := range []string{"zh-Hans", "en"} {
			t.Run(fmt.Sprintf("%d/%s", width, locale), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components?q=Button-01")
				tt := ui.NewTester(s.View, width, 900)
				tt.SetLocale(locale)
				for range 3 {
					tt.Frame()
				}
				title, ok := tt.Find(galleryText(locale, "shellComponents"))
				if !ok || title.H > 48 {
					t.Fatalf("catalog title compressed into multiple lines: %v", title)
				}
				shot(t, tt, fmt.Sprintf("catalog-toolbar-%d-%s", width, locale))
				for _, label := range []string{galleryText(locale, "shellCategory"), galleryText(locale, "shellOpen")} {
					r, ok := tt.Find(label)
					if !ok || r.X < 0 || r.X+r.W > float32(width)+.1 || r.Y < 0 || r.Y+r.H > 900 {
						t.Fatalf("catalog action %q clipped: %v", label, r)
					}
				}
				mustClick(t, tt, galleryText(locale, "shellOpen"))
				if s.BrowserLocation() != "#components/Button-01?q=Button-01" {
					t.Fatalf("open action lost its route/filter: %s", s.BrowserLocation())
				}
			})
		}
	}
}

func TestCatalogCanonicalNameWrapsWithinCard(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?q=Pagination-02")
	e, _ := LookupCatalogCode("Pagination-02")
	var card ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		s.View(c)
		if h := s.Browser.CatalogCardHandles[e.Index]; h != nil {
			card = h.card.Bounds(c)
		}
	}, 320, 900)
	for range 3 {
		tt.Frame()
	}
	r, ok := tt.Find(e.EnglishName)
	shot(t, tt, "catalog-canonical-name")
	if !ok || r.X+r.W > card.X+card.W-16 || r.H < 24 {
		t.Fatalf("canonical English name did not wrap within the narrow card: %v", r)
	}
}
