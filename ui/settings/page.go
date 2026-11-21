package settings

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const defaultPageMaxWidth float32 = 780

// PageOptions configures the top-level settings reading column.
// MaxWidth defaults to 780 DIPs when zero; pass a negative value to fill the
// parent width without a reading-width cap.
type PageOptions struct {
	MaxWidth float32
	Gap      float32
}

// Page constrains settings content to a comfortable reading column while
// remaining fluid in narrow containers.
func Page(c *ui.Context, o PageOptions, body func()) ui.Element {
	gap := o.Gap
	if gap <= 0 {
		gap = 24
	}
	col := ui.Column(c).FillWidth().MinWidth(0).Gap(gap)
	if o.MaxWidth == 0 {
		col.MaxWidth(defaultPageMaxWidth)
	} else if o.MaxWidth > 0 {
		col.MaxWidth(o.MaxWidth)
	}
	return col.Children(func() {
		if body != nil {
			body()
		}
	})
}

// PageHeaderOptions configures a settings page title bar.
// Context displays concise static active-entity metadata beside the title (for
// example the active account or profile). ContextSlot mounts an interactive
// control (such as an account or environment switcher) beside the title.
// Actions places page-level controls on the trailing edge.
type PageHeaderOptions struct {
	Title       string
	Context     string
	ContextSlot func()
	Description string
	Actions     func()
	Divider     bool
}

// PageHeader renders the page title, optional inline context summary,
// description, and trailing actions.
func PageHeader(c *ui.Context, o PageHeaderOptions) ui.Element {
	t := c.Theme()
	p := theme.PaletteFor(t)
	black := theme.ModeOf(t) == theme.AppearanceBlack
	col := ui.Column(c).FillWidth().MinWidth(0).Gap(6)
	if o.Divider {
		divEdge := t.Border.Alpha(.46)
		if black {
			divEdge = t.Border.Alpha(.38)
		}
		col.Padding(0, 0, 16).BorderWidth(0, 0, 1, 0).BorderColor(divEdge)
	}
	return col.Children(func() {
		// MinHeight(28) keeps the header height identical whether a compact
		// trailing action (such as Reset all) is mounted or hidden.
		ui.Row(c.Key("top")).FillWidth().MinWidth(0).MinHeight(28).Wrap().Gap(10).
			AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Row(c.Key("identity")).Grow(1).MinWidth(0).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
				if o.Title != "" {
					ui.Text(c, o.Title).FontSize(20).FontWeight(600).LineHeight(theme.LineHeightHeading).
						TextColor(t.Text)
				}
				if o.Context != "" {
					ctxBg := t.Surface.Alpha(.88)
					ctxEdge := t.Border.Alpha(.54)
					if black {
						ctxBg = t.Background
						ctxEdge = t.Border.Alpha(.38)
					} else if t.Dark {
						ctxBg = t.Surface
						ctxEdge = t.Border.Alpha(.54)
					}
					ui.Row(c.Key("context")).Shrink(0).Padding(2, 8).Radius(999).AlignItems(ui.Center).
						Background(ctxBg).Border(1, ctxEdge).Children(func() {
						ui.Text(c, o.Context).FontSize(11.5).FontWeight(500).
							TextColor(p.Secondary).LineHeight(1.3).SingleLine()
					})
				}
				if o.ContextSlot != nil {
					ui.Row(c.Key("context-slot")).Shrink(0).Gap(6).AlignItems(ui.Center).Children(o.ContextSlot)
				}
			})
			if o.Actions != nil {
				ui.Row(c.Key("actions")).Shrink(0).Gap(8).AlignItems(ui.Center).Children(o.Actions)
			}
		})
		if o.Description != "" {
			ui.Text(c.Key("desc"), o.Description).FontSize(13).TextColor(t.TextMuted).LineHeight(1.5)
		}
	})
}

// PinnedStageOptions configures a live-preview stage paired with a scrollable
// settings body. When ViewportHeight > 0 or FillHeight is true, pinning keeps
// the preview fixed above an internal scroll region while unpinning releases
// the preview into the top of the scrolling flow so the full viewport is freed.
// When neither ViewportHeight nor FillHeight is set, PinnedStage renders in
// unbounded flow and hides the pin toggle.
//
// Pass a dedicated caller-owned ScrollState per page identity when the host
// needs to restore scroll position across page transitions; leaving Scroll nil
// allocates a per-mount ScrollState automatically.
type PinnedStageOptions struct {
	Title          string
	Status         string
	HeaderExtra    func()
	Scroll         *ui.ScrollState
	ViewportHeight float32
	FillHeight     bool
	Gap            float32
	PinLabel       string
	UnpinLabel     string
	OnPinChange    func(pinned bool)
}

type pinnedStageLocal struct {
	scroll     ui.ScrollState
	refocusPin bool
}

// PinnedStage pairs a compact live preview with a settings body and a built-in
// pin/unpin toggle. Pass a caller-owned pinned *bool (defaulting to true keeps
// the preview fixed at the top until the user clicks to release it). If a tall
// preview would leave less than a usable body viewport while bounded, it falls
// back to scrolling flow automatically so settings controls stay reachable.
// The caller's pin preference applies again when enough space is available.
func PinnedStage(c *ui.Context, pinned *bool, o PinnedStageOptions, preview func(), body func()) ui.Element {
	t := c.Theme()
	isPinned := true
	if pinned != nil {
		isPinned = *pinned
	}
	gap := o.Gap
	if gap <= 0 {
		gap = 22
	}

	bounded := o.ViewportHeight > 0 || o.FillHeight
	canToggle := pinned != nil && bounded
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0)
	if o.FillHeight {
		root.FillHeight().MinHeight(0)
	} else if o.ViewportHeight > 0 {
		root.Height(o.ViewportHeight).MinHeight(0)
	}

	local := ui.Local(root, "settings-pinned-stage", func() pinnedStageLocal { return pinnedStageLocal{} })
	stageHandle := handlepool.Local(c, root, "stage-handle")
	pinHandle := handlepool.Local(c, root, "pin-handle")
	scrollState := o.Scroll
	if scrollState == nil {
		scrollState = &local.scroll
	}

	// Guard narrow/short bounded viewports: if the measured preview card leaves
	// less than 180 DIP (or consumes >58% of the stage height), fall back to
	// scrolling flow so controls below remain comfortably readable.
	cardH := stageHandle.Bounds(c).H
	effectivePinned := bounded && isPinned
	if effectivePinned {
		availH := root.LayoutBounds().H
		observeStageHeight(c, root, availH)
		if availH <= 0 {
			availH = o.ViewportHeight
		}
		if availH > 0 && cardH > 0 && (availH-cardH-14 < 180 || cardH > availH*0.58) {
			effectivePinned = false
		}
	}
	pinHadFocus := pinHandle.Focused(c)

	renderStageCard := func(elevated bool) {
		black := theme.ModeOf(t) == theme.AppearanceBlack
		p := theme.PaletteFor(t)
		var surface, edge ui.Color
		switch {
		case black:
			surface = t.Background
			edge = t.Border.Alpha(.64)
			if elevated {
				edge = t.Border.Alpha(.92)
			}
		case t.Dark:
			surface = t.Background.Mix(t.Surface, .82)
			edge = t.Border.Alpha(.60)
			if elevated {
				edge = t.Border.Alpha(.78)
			}
		default:
			surface = t.Surface.Mix(t.Background, .38)
			edge = t.Border.Alpha(.62)
			if elevated {
				edge = t.Border.Alpha(.78)
			}
		}
		card := ui.Column(c.Key("stage-card")).Bind(stageHandle).FillWidth().MinWidth(0).Shrink(0).
			Padding(12, 16, 14).Gap(10).Radius(theme.RadiusPanel).Background(surface).Border(1, edge)
		if bounded && isPinned {
			observeStageHeight(c, card, cardH)
		}
		if !black && t.Dark {
			card.DrawOver(func(pt *ui.Painter, r ui.Rect) {
				if r.W > theme.RadiusPanel*2 {
					pt.Fill(ui.Rect{X: r.X + theme.RadiusPanel, Y: r.Y + 1, W: r.W - theme.RadiusPanel*2, H: 1}, ui.RGBA(255, 255, 255, .045), 0)
				}
			})
		}
		if elevated && !black {
			if t.Dark {
				card.Shadow(0, 6, 18, -2, ui.RGBA(0, 0, 0, .42))
			} else {
				card.Shadow(0, 4, 12, -2, ui.RGBA(24, 22, 18, .08)).
					Shadow(0, 1, 3, 0, ui.RGBA(24, 22, 18, .04))
			}
		}
		card.Children(func() {
			if o.Title != "" || o.Status != "" || o.HeaderExtra != nil || canToggle {
				ui.Row(c.Key("stage-head")).FillWidth().MinWidth(0).Wrap().Gap(8).
					AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					ui.Row(c.Key("stage-meta")).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
						if o.Title != "" {
							ui.Text(c, o.Title).FontSize(12).FontWeight(600).TextColor(p.Secondary).
								Shrink(0).SingleLine()
						}
						if o.Title != "" && o.Status != "" {
							ui.Text(c, "·").FontSize(12).TextColor(t.TextMuted.Alpha(.55)).
								Shrink(0).SingleLine().AccessHidden(true)
						}
						if o.Status != "" {
							ui.Text(c.Key("status"), o.Status).FontSize(11.5).FontWeight(500).FontFeatures("tnum").
								TextColor(t.TextMuted).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(o.Status)
						}
					})
					ui.Row(c.Key("stage-actions")).Shrink(0).Gap(6).AlignItems(ui.Center).Children(func() {
						if o.HeaderExtra != nil {
							o.HeaderExtra()
						}
						if canToggle {
							renderPinToggle(c.Key("pin-toggle"), pinHandle, isPinned, effectivePinned, o.PinLabel, o.UnpinLabel, func() {
								next := !*pinned
								*pinned = next
								// Anchor released previews to the top of the flow so the
								// toggle stays in view and never leaves focus off-screen.
								if !next {
									scrollState.Y = 0
								}
								local.refocusPin = true
								if o.OnPinChange != nil {
									o.OnPinChange(next)
								}
							})
						}
					})
				})
			}
			if preview != nil {
				preview()
			}
		})
	}

	el := root.Children(func() {
		if !bounded {
			ui.Column(c.Key("flow")).FillWidth().MinWidth(0).Gap(gap).Children(func() {
				renderStageCard(false)
				if body != nil {
					body()
				}
			})
			return
		}

		if effectivePinned {
			elevated := scrollState.Y > 2
			// Match body-scroll's 2-DIP horizontal inset so the pinned stage card
			// and settings cards below share laser-aligned outer edges and never
			// step inward on pin/unpin. The 8-DIP bottom cushion keeps scrolled
			// rows cleanly clear of the stage card's rounded bottom edge (8 + 8 = 16
			// DIP resting gap).
			ui.Column(c.Key("pinned-slot")).FillWidth().MinWidth(0).Shrink(0).Padding(0, 2, 8).ZIndex(1).Children(func() {
				renderStageCard(elevated)
			})
			bodyScroll := ui.Scroll(c.Key("body-scroll")).FillWidth().Grow(1).MinHeight(0).Padding(8, 2, 16).Gap(gap).
				TrackScroll(scrollState)
			if elevated {
				fadeBg := t.Background
				bodyScroll.DrawOver(func(pt *ui.Painter, r ui.Rect) {
					fadeH := min(float32(22), r.H*0.28)
					if fadeH > 0 && r.W > 0 {
						pt.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: fadeH}, ui.LinearGradient{
							From:  fadeBg,
							To:    fadeBg.Alpha(0),
							Angle: 180,
							Start: 0.22,
						}, 0)
					}
				})
			}
			bodyScroll.Children(func() {
				if body != nil {
					body()
				}
			})
			return
		}

		// Released (or auto-flow when preview is tall): preview moves cleanly into
		// the top of the scrollable body with identical horizontal bounds.
		ui.Scroll(c.Key("body-scroll")).FillWidth().Grow(1).MinHeight(0).Padding(2, 2, 16).Gap(gap).
			TrackScroll(scrollState).Children(func() {
			renderStageCard(false)
			if body != nil {
				body()
			}
		})
	})
	if canToggle {
		btn := c.Resolve(*pinHandle)
		if local.refocusPin || (pinHadFocus && !btn.Focused()) {
			pinHandle.Focus(c)
			btn.ScrollIntoView()
		}
	}
	local.refocusPin = false
	return el
}

// The pin decision uses committed geometry. Schedule a rebuild only if layout
// produced a different height, including after the initial measurement.
func observeStageHeight(c *ui.Context, el ui.Element, height float32) {
	services := c.Services()
	el.Draw(func(_ *ui.Painter, r ui.Rect) {
		if r.H != height {
			services.Invalidate()
		}
	})
}

func renderPinToggle(c *ui.Context, handle *ui.Handle, wantsPin, pinned bool, pinLabel, unpinLabel string, onToggle func()) {
	t := c.Theme()
	black := theme.ModeOf(t) == theme.AppearanceBlack
	tip := pinLabel
	shortLabel := i18nui.Text(c, "settingsPinShort", nil)
	if pinned {
		shortLabel = i18nui.Text(c, "settingsPinnedShort", nil)
		tip = unpinLabel
		if tip == "" {
			tip = i18nui.Text(c, "settingsUnpin", nil)
		}
	} else if wantsPin {
		shortLabel = i18nui.Text(c, "settingsPinInFlow", nil)
		tip = i18nui.Text(c, "settingsCancelAutoPin", nil)
	} else if tip == "" {
		tip = i18nui.Text(c, "settingsPin", nil)
	}

	btn := ui.ButtonBase(c).Bind(handle).Height(22).Padding(0, 7).Gap(4).Radius(6).
		Shrink(0).AlignItems(ui.Center).
		Label(tip).Tooltip(tip).Selected(pinned).Cursor(ui.CursorPointer)
	accent := modifiedAccent(t)
	bg, edge, ink := ui.Transparent, t.Border.Alpha(.48), t.TextMuted
	switch {
	case black:
		bg = t.Background
		if pinned {
			edge = t.Focus
			ink = t.Text
		} else if btn.Pressed() || btn.Focused() {
			edge = t.Focus
			ink = t.Text
		} else if btn.Hovered() {
			edge = t.Border.Alpha(.88)
			ink = t.Text
		} else {
			edge = t.Border.Alpha(.48)
		}
	case pinned:
		bg = accent.Alpha(.12)
		edge = accent.Alpha(.28)
		ink = accent
		if btn.Pressed() {
			bg = accent.Alpha(.24)
			edge = accent.Alpha(.42)
		} else if btn.Hovered() || btn.Focused() {
			bg = accent.Alpha(.18)
			edge = accent.Alpha(.36)
		}
	case wantsPin:
		bg = t.Surface.Alpha(.65)
		edge = t.Border.Alpha(.58)
		if btn.Pressed() {
			bg = t.SurfacePressed
			ink = t.Text
		} else if btn.Hovered() || btn.Focused() {
			bg = t.SurfaceHover
			ink = t.Text
		}
	default:
		if btn.Pressed() {
			bg = t.SurfacePressed
			edge = t.Border.Alpha(.70)
			ink = t.Text
		} else if btn.Hovered() || btn.Focused() {
			bg = t.SurfaceHover
			edge = t.Border.Alpha(.65)
			ink = t.Text
		}
	}
	btn.Background(bg).Border(1, edge)
	icon := icons.Pin()
	if !pinned {
		icon = icons.PinOff()
	}
	btn.OnClick(onToggle).Children(func() {
		ui.Icon(c, icon).Size(12, 12).Shrink(0).TextColor(ink).AccessHidden(true)
		ui.Text(c, shortLabel).FontSize(11.5).FontWeight(500).TextColor(ink).SingleLine().AccessHidden(true)
	})
}
