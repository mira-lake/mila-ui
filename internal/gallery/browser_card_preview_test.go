package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestCatalogCardPreviewBindings(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly, s.Mode = true, "catalog"
	var entry CatalogEntry
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(s.Appearance.Theme)
		if entry.LivePreview {
			ui.Column(c.Key(entry.ID)).Fill().Background(browserPreviewSurface(c.Theme(), browserCatalogSurface)).
				Clip().Padding(catalogPreviewInset).Center().Children(func() { s.browserPreview(c, entry) })
		}
	}, 302, 184, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	for _, e := range Catalog() {
		if catalogCardRenderers[e.ID] == nil {
			t.Errorf("%s (%s) is missing a directory preview", e.Code, e.ID)
			continue
		}
		if !e.LivePreview {
			continue
		}
		entry = e
		tt.SetSize(302, int(catalogPreviewHeight(e)))
		tt.Frame()
		im := tt.Image()
		bg := im.RGBAAt(0, 0)
		// Sample the initial card surface, before any interaction can
		// legitimately clear an editor or finish a reversible action.
		uniform := true
		for y := 0; uniform && y < im.Bounds().Dy(); y++ {
			for x := 0; x < im.Bounds().Dx(); x++ {
				if im.RGBAAt(x, y) != bg {
					uniform = false
					break
				}
			}
		}
		if uniform {
			t.Errorf("%s (%s) mounted an empty live card", e.Code, e.ID)
		}
	}

	// A new live form cannot inherit another form's card by module, page
	// index, or having a valid full-size example.
	for _, code := range []string{"Tabs-01", "Button-01", "Input-01", "DesignFoundation-01"} {
		e, ok := LookupCatalogCode(code)
		if !ok {
			t.Fatal(code)
		}
		e.ID = "unbound-form"
		if selectCatalogPreview(e) != nil {
			t.Errorf("unknown %s form inherited a preview", code)
		}
	}
}

func TestCatalogCardSelectionSurvivesFilteringAndDetail(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?q=Filter-01")
	tt := ui.NewTesterWith(s.View, 1280, 880, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	click := func(role ui.Role, label string) {
		t.Helper()
		node, ok := tt.AccessByRole(role, label)
		if !ok {
			t.Fatalf("%s: missing %q", s.BrowserLocation(), label)
		}
		tt.ClickAt(node.Bounds.X+node.Bounds.W/2, node.Bounds.Y+node.Bounds.H/2)
		tt.Advance(time.Second)
	}
	route := func(path string) { s.RestoreBrowserLocation(path); tt.Frame() }
	click(ui.RoleButton, "Add filter")
	click(ui.RoleMenuItem, "Project")
	click(ui.RoleMenuItemRadio, "Atlas · Research workspace")
	conditions := s.Filters.Previews[0].Conditions
	if len(conditions) != 3 || conditions[2].Field != "project" {
		t.Fatalf("directory filter left conditions %+v", conditions)
	}

	click(ui.RoleButton, "Open example")
	if s.BrowserLocation() != "#components/Filter-01?q=Filter-01" || len(s.Filters.Forms[0].Conditions) != 2 {
		t.Fatalf("detail at %q inherited directory conditions: %+v", s.BrowserLocation(), s.Filters.Forms[0].Conditions)
	}

	route("#components?q=Pagination-01")
	click(ui.RoleButton, "Page 5")
	if s.Paginations.Previews[0].Page != 5 || !tt.HasText("Showing items 41–50 of 60") {
		t.Fatal("directory pager did not advance its readout")
	}
	click(ui.RoleButton, "Open example")
	if s.BrowserLocation() != "#components/Pagination-01?q=Pagination-01" || s.Paginations.Forms[0].Page != 2 {
		t.Fatal("detail pager inherited the card's page")
	}
	click(ui.RoleButton, "Page 3")

	route("#components?q=Filter-02")
	if len(s.Filters.Previews[1].Conditions) != 2 || s.Browser.LastFrameHiddenPreviews != 0 {
		t.Fatal("switching forms leaked conditions or retained the excluded cards' trees")
	}
	route("#components?q=Filter-01")
	if !tt.HasText("Atlas · Research workspace") {
		t.Fatal("returning to the directory filter lost its selected condition")
	}
	// A fourth condition wraps below the card's initial viewport. The
	// preview scrolls independently so its actions remain reachable.
	click(ui.RoleButton, "Add filter")
	click(ui.RoleMenuItem, "Model / program")
	click(ui.RoleMenuItemRadio, "Nova")
	chip, ok := tt.AccessByRole(ui.RoleButton, "Remove Project: Atlas · Research workspace")
	if !ok {
		t.Fatal("missing project chip before scrolling the card")
	}
	tt.Scroll(chip.Bounds.X+5, chip.Bounds.Y+5, 0, 160)
	tt.Advance(time.Second)
	mustClick(t, tt, "Clear all")
	if len(s.Filters.Previews[0].Conditions) != 0 {
		t.Fatal("could not clear wrapped conditions inside the card")
	}
	route("#components?q=Pagination-01")
	if s.Paginations.Previews[0].Page != 5 || !tt.HasText("Showing items 41–50 of 60") {
		t.Fatal("returning to the directory pager lost its page")
	}
}

func TestMessageRailCardSelectionFollowsLocale(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components?q=MessageNavigation-02")
	tt := ui.NewTesterWith(s.View, 1280, 880, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	chapter := galleryText("en", "messageNavChapter1")
	mustClick(t, tt, chapter)
	tt.Advance(time.Second)
	if s.cardExamples.chapter != "chapter-1" || !tt.HasText(chapter) {
		t.Fatalf("directory chapter selection = %q", s.cardExamples.chapter)
	}

	tt.SetLocale("zh-Hans")
	tt.Frame()
	localized := galleryText("zh-Hans", "messageNavChapter1")
	if !tt.HasText(localized) || tt.HasText(chapter) {
		t.Fatal("selected chapter did not update to the current language")
	}

	s.RestoreBrowserLocation("#components?q=MessageNavigation-01")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, localized); ok {
		t.Fatal("turn-only rail includes a chapter")
	}
	turn := galleryText("zh-Hans", "messageNavPrompt2")
	mustClick(t, tt, turn)
	tt.Advance(time.Second)
	if s.cardExamples.turn != "turn-2" || !tt.HasText(turn) {
		t.Fatalf("directory turn selection = %q", s.cardExamples.turn)
	}

	s.RestoreBrowserLocation("#components?q=MessageNavigation-02")
	tt.Frame()
	if !tt.HasText(localized) {
		t.Fatal("returning to the chapter card lost its selection")
	}
}
