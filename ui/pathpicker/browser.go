package pathpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Browser renders the complete interactive directory and file browser surface
// inline inside the current layout. Retain state on the window model and key
// before calling. Use [PathPickerDialog] to present the same browser inside a
// native modal dialog.
func Browser(c *ui.Context, state *State, o Options) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	return renderBrowserSurface(c, state, o, false, false, nil)
}

func renderBrowserSurface(
	c *ui.Context,
	state *State,
	o Options,
	inDialog bool,
	autoFocusOmnibar bool,
	onDismiss func(),
) ui.Element {
	tok := resolveTokens(c, o.Appearance)
	highContrast := tok.HighContrast || c.Preferences().HighContrast
	reduced := motion.Reduced(c, o.ReduceMotion)

	winW, _ := c.Size()
	width := o.Width
	if width > 0 {
		width = finitePositive(width, defaultDialogWidth)
	}
	effectiveW := winW
	if width > 0 && (effectiveW <= 0 || width < effectiveW) {
		effectiveW = width
	}
	narrow := effectiveW > 0 && effectiveW < narrowBreakpoint

	height := finitePositive(o.Height, defaultBrowserHeight)

	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0)
	root.Disabled(o.Disabled || c.WindowHidden() || clipped(root)).DimDisabled(false)
	if inDialog {
		root.Grow(1).MinHeight(0)
	} else {
		root.Height(height).Clip()
		if width > 0 {
			root.MaxWidth(width)
		}
		mount.Bind(c, root, "browser-owner", state, (*State).dismissTransient)
		if state.creatingOpen || state.createPending || state.helpOpen || state.dialogOpen {
			overlay.WatchAnchor(c, root, nil, state.dismissTransient)
		}
		tok.ApplyPanel(root)
		if highContrast && tok.Mode != theme.AppearanceBlack {
			root.BorderColor(tok.Border.Base)
		}
	}

	o.Disabled = root.IsDisabled()
	sess := prepareSession(state, o, false)
	root.Children(func() {
		// 1. Header zone: Title + optional read-only ContextSubtitle + Omnibar + Breadcrumb ribbon.
		c.Key("browser-header")
		headerBg := neutralFace(tok, tok.Surface.Subtle)
		if inDialog && tok.Mode != theme.AppearanceBlack {
			headerBg = tok.Surface.Overlay
		}
		ui.Column(c).FillWidth().MinWidth(0).Shrink(0).
			Padding(12, 14, 8, 14).Gap(8).
			Background(headerBg).
			BorderWidth(0, 0, 1, 0).BorderColor(dividerColor(tok, highContrast)).
			Children(func() {
				hasTitleRow := renderBrowserTitleRow(c, state, o, tok, inDialog, reduced, onDismiss)
				renderOmnibar(c, state, o, tok, &sess, autoFocusOmnibar, reduced)
				renderBreadcrumbAndTools(c, state, o, tok, &sess, reduced, !hasTitleRow)
			})

		// 2. Narrow places strip when viewport cannot accommodate a side rail.
		if narrow && hasPlaces(o) {
			renderPlacesStrip(c, state, o, tok, &sess, highContrast)
		}

		// 3. Main split body: quiet Places Rail (desktop) + breathable Entry List.
		c.Key("browser-body")
		ui.Row(c).FillWidth().Grow(1).MinWidth(0).MinHeight(0).AlignItems(ui.Stretch).Gap(0).Children(func() {
			if !narrow && hasPlaces(o) {
				renderPlacesRail(c, state, o, tok, &sess, highContrast)
			}
			renderDirectoryViewport(c, state, o, tok, &sess, reduced, false, 0, nil)
		})

		// 4. Footer commit bar (always present in Dialog; shown by default in Browser unless HideFooter).
		if inDialog || !o.HideFooter {
			renderFooterBar(c, state, o, tok, &sess, inDialog, reduced, highContrast, onDismiss)
		}
	})

	return root
}

func renderBrowserTitleRow(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	inDialog bool,
	reduced bool,
	onDismiss func(),
) bool {
	title := o.Title
	if title == "" && inDialog {
		if o.Mode == ModeFile {
			title = i18n.Text(c, "pathPickerTitleFile", nil)
		} else {
			title = i18n.Text(c, "pathPickerTitleDir", nil)
		}
	}
	if title == "" && o.ContextSubtitle == "" && !inDialog {
		return false
	}
	c.Key("title-row")
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
		if title != "" {
			ui.Text(c, title).FontSize(tok.Typography.Subheading).FontWeight(600).
				TextColor(tok.Text.Primary).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
		}
		if o.ContextSubtitle != "" {
			c.Key("context-subtitle")
			ui.Row(c).Shrink(1).MinWidth(0).MinHeight(22).Padding(0, 8).AlignItems(ui.Center).
				Radius(theme.RadiusPill).
				Background(neutralFace(tok, tok.Surface.Base)).
				Border(theme.BorderWidthBase, tok.Border.Subtle).
				Children(func() {
					ui.Text(c, o.ContextSubtitle).FontSize(tok.Typography.Micro).FontWeight(500).
						TextColor(tok.Text.Secondary).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
				})
		}
		ui.Spacer(c).MinWidth(4)
		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(4).Children(func() {
			renderPathPickerHelpTip(c, state, o, reduced, 26, helptip.TriggerClick, helptip.PlacementBelowEnd)
			if inDialog && onDismiss != nil {
				c.Key("dialog-close")
				closeButton := button.IconButton(c, i18n.Text(c, "dialogClose", nil), icons.X(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					ReduceMotion: reduced,
				}).Size(26, 26)
				onVisibleClick(closeButton, onDismiss)
			}
		})
	})
	return true
}
