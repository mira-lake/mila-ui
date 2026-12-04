package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"

	// View renders the gallery component browser or standalone shell.
	"github.com/mira-lake/mila-ui/ui/notification"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const showcaseToolbarHeight float32 = 64

func registerGalleryModShortcut(c *ui.Context, extra ui.Modifiers, key ui.Key, fn func()) {
	c.OnWindowShortcut(ui.Cmd|extra, key, fn)
	if ui.Ctrl != ui.Cmd {
		c.OnWindowShortcut(ui.Ctrl|extra, key, fn)
	}
}

func (s *State) View(c *ui.Context) {
	s.locale = c.Locale()
	if s.closed {
		return
	}
	if s.zoom <= 0 {
		s.zoom = 1
	}
	if s.zoomPending {
		c.SetZoom(s.zoom)
		s.zoomPending = false
	} else if z := c.Zoom(); z != s.zoom {
		s.zoom = z
	}
	if s.Mode != "" && s.Mode != "catalog" && s.Mode != "module" && s.Mode != "showcase" {
		s.Mode = "catalog"
	}
	s.advanceWorkingSimulation(c)
	s.advanceComposerTurnClocks(c)
	s.advanceLineSimulation(c)
	s.CodeEditors.advanceSaves(c)
	if s.Appearance.Theme.Dark != s.Dark {
		mode := theme.AppearanceLight
		if s.Dark {
			mode = theme.AppearanceDark
		}
		s.selectAppearance(mode)
	}
	theme.Adopt(c, s.Appearance)
	motion.Adopt(c, s.motionPolicy)
	registerGalleryModShortcut(c, 0, ui.KeyEqual, func() { s.stepZoom(1) })
	registerGalleryModShortcut(c, ui.Shift, ui.KeyEqual, func() { s.stepZoom(1) })
	registerGalleryModShortcut(c, 0, ui.KeyMinus, func() { s.stepZoom(-1) })
	registerGalleryModShortcut(c, 0, ui.Key0, func() { s.setZoom(1) })
	tok := theme.TokensOf(c)
	w, h := c.Size()
	toolbarHeight := showcaseToolbarHeight
	if s.ComponentsOnly {
		toolbarHeight = browserToolbarHeight
	}
	if s.Mode == "showcase" {
		if s.Browser.DetailBuilt {
			s.pauseDetailPlayback(catalogEntry(s.Page), c.Now())
			s.Browser.DetailBuilt = false
			s.Browser.detailRetained = false
		}
		if s.Browser.lastRenderedModule != "" {
			for _, entry := range browserModuleEntries(s.Browser.lastRenderedModule) {
				s.pauseModulePlayback(entry, c.Now())
			}
			s.Browser.lastRenderedModule = ""
		}
		s.Browser.CatalogBuilt = false
		s.Browser.paletteMounted = false
		s.NoticeFamily.Stack.DismissAll(c)
		s.renderWorkbenchShowcase(c)
		return
	}
	// Build the toast layer before the shell's interactive popups.
	notification.NotificationViewportWithOptions(c, &s.NoticeFamily.Stack, s.NoticeFamily.viewportOptions(toolbarHeight, w, h))
	if s.ComponentsOnly {
		s.browserView(c)
		return
	}
	ui.Column(c).Fill().Background(tok.Surface.Canvas).Children(func() {
		ui.Row(c).Height(showcaseToolbarHeight).FillWidth().Padding(theme.SpaceControl).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
			action(c, "showcase-home", "mila / ui", button.Style{Variant: button.Quiet}, func() { s.Recorders.stopMicrophones(); s.Mode = "catalog" })
			if s.PreviewVersion != "" {
				ui.Text(c, s.PreviewVersion).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Tertiary)
			}
			s.appearanceSegments(c, w)
		})
		remaining := max(float32(0), h-showcaseToolbarHeight)
		c.Key("showcase-catalog")
		ui.Scroll(c).Hidden(s.Mode != "catalog").FillWidth().Height(remaining).Padding(theme.SpaceSection).Gap(theme.SpaceSection).Children(func() { s.catalogView(c, w) })
		c.Key("showcase-components")
		ui.Column(c).Hidden(s.Mode != "").FillWidth().Height(remaining).MinHeight(0).Children(func() { s.componentView(c) })
	})
}

func (s *State) catalogView(c *ui.Context, width float32) {
	tok := theme.TokensOf(c)
	locale := c.Locale()
	ui.Text(c, galleryText(locale, "shellShowcaseTagline")).FontSize(theme.TokensOf(c).Typography.Title).FontWeight(600)
	text(c, galleryText(locale, "shellShowcaseCount", map[string]any{"count": PageCount()}), theme.TokensOf(c).Typography.Section, tok.Text.Secondary)
	text(c, galleryText(locale, "shellShowcaseSubtitle"), theme.TokensOf(c).Typography.Body, tok.Text.Tertiary)
	c.Key("catalog-search")
	input.StyleInput(c, ui.TextInput(c, &s.Query)).Label(galleryText(locale, "shellSearchLabel")).Placeholder(galleryText(locale, "shellShowcaseSearchPlaceholder")).FillWidth()
	s.fallbackCategorySelect(c)
	matches := searchCatalogView(s.Query, s.Category)
	text(c, galleryText(locale, "shellShowcaseMatchCount", map[string]any{"matches": len(matches), "total": PageCount()}), theme.TokensOf(c).Typography.Caption, tok.Text.Tertiary)
	if len(matches) == 0 {
		ui.Text(c, galleryText(locale, "shellShowcaseNoMatches"))
		return
	}
	for _, category := range catalogCategories {
		var entries []CatalogEntry
		for _, e := range matches {
			if e.Category == category {
				entries = append(entries, e)
			}
		}
		if len(entries) == 0 {
			continue
		}
		c.Key(category)
		ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
			ui.Text(c, catalogCategoryLabel(locale, category)).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
			row := ui.Row(c).FillWidth().Wrap().Gap(theme.SpaceControl).AlignItems(ui.Stretch)
			row.Children(func() {
				for _, e := range entries {
					c.Key(e.Index)
					cardWidth := float32(280)
					if width < 720 {
						cardWidth = max(0, width-2*theme.SpaceSection)
					}
					surface.InfoCard(c).Width(cardWidth).Padding(theme.SpaceControl).Gap(theme.SpaceInline).Children(func() {
						action(c, fmt.Sprintf("catalog-%d", e.Index), catalogLabel(e, e.Name), button.Style{Variant: button.Quiet}, func() { s.Recorders.stopMicrophones(); s.Page = e.Index; s.Mode = "" })
						text(c, e.Purpose, theme.TokensOf(c).Typography.Caption, tok.Text.Secondary)
						text(c, fmt.Sprintf("-page %d · %s", e.Index, e.Topic), theme.TokensOf(c).Typography.Caption, tok.Text.Tertiary)
					})
				}
			})
		})
	}
}
