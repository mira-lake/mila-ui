package settings

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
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
// BackLabel and OnBack add a leading breadcrumb back button and "/" separator
// before Title for drill-down sub-pages.
// Context displays concise static active-entity metadata beside the title (for
// example the active account or profile). ContextSlot mounts an interactive
// control (such as an account or environment switcher) beside the title.
// Actions places page-level controls on the trailing edge.
type PageHeaderOptions struct {
	BackLabel    string
	OnBack       func()
	Title        string
	Context      string
	ContextSlot  func()
	Description  string
	Actions      func()
	Divider      bool
	ReduceMotion bool
}

// PageHeader renders the page title, optional drill-down back button, inline
// context summary, description, and trailing actions.
func PageHeader(c *ui.Context, o PageHeaderOptions) ui.Element {
	tok := theme.TokensOf(c)
	col := ui.Column(c).FillWidth().MinWidth(0).Gap(6)
	if o.Divider {
		col.Padding(0, 0, 16).BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline)
	}
	return col.Children(func() {
		// MinHeight(28) keeps the header height identical whether a compact
		// trailing action (such as Reset all) is mounted or hidden.
		ui.Row(c.Key("top")).FillWidth().MinWidth(0).MinHeight(28).Wrap().Gap(10).
			AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Row(c.Key("identity")).Grow(1).MinWidth(0).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
				if o.BackLabel != "" || o.OnBack != nil {
					backText := o.BackLabel
					if backText == "" {
						backText = i18nui.Text(c, "floatingPanelBack", nil)
					}
					backIcon := icons.ChevronLeft()
					if c.Direction() == ui.RightToLeft {
						backIcon = icons.ChevronRight()
					}
					c.Key("back")
					backBtn := button.Button(c, backText, button.Options{
						Icon: backIcon,
						Style: button.Style{
							Variant:      button.Quiet,
							Size:         button.Small,
							ReduceMotion: o.ReduceMotion,
						},
					})
					if o.OnBack != nil {
						backBtn.OnClick(o.OnBack)
					}
					if o.Title != "" {
						ui.Text(c, "/").FontSize(tok.Typography.Label).TextColor(tok.Text.Muted).
							Shrink(0).AccessHidden(true)
					}
				}
				if o.Title != "" {
					tok.Typography.Apply(ui.Text(c, o.Title), theme.TextHeading).
						TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").MinWidth(0)
				}
				if o.Context != "" {
					tag.Tag(c.Key("context"), o.Context, tag.Options{
						Size: tag.TagMicro,
						Pill: true,
					}).Shrink(1).MinWidth(0).MaxWidthPercent(100).Tooltip(o.Context)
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
			ui.Text(c.Key("desc"), o.Description).FontSize(tok.Typography.Label).TextColor(tok.Text.Tertiary).LineHeight(1.5)
		}
	})
}

// PinnedStageOptions configures a live-preview stage paired with a scrollable
// settings body. When preview is non-nil and ViewportHeight > 0 or FillHeight
// is true, pinning keeps the preview fixed above an internal scroll region
// while unpinning releases the preview into the top of the scrolling flow so
// the full viewport is freed. When preview is nil or neither ViewportHeight nor
// FillHeight is set, PinnedStage renders in unbounded flow without an internal
// scroll container and hides the pin toggle.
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
	tok := theme.TokensOf(c)
	isPinned := true
	if pinned != nil {
		isPinned = *pinned
	}
	gap := o.Gap
	if gap <= 0 {
		gap = 22
	}

	host, inCard := activeCardPanelHost(c)
	bounded := preview != nil && (o.ViewportHeight > 0 || o.FillHeight)
	canToggle := pinned != nil && bounded
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0)
	if bounded {
		if o.FillHeight {
			if inCard {
				// Inside SubNavStyleCard, fit content tightly up to the card's
				// remaining height instead of stretching short panels to the floor.
				root.Shrink(1).MinHeight(0).MaxHeightPercent(100)
			} else {
				root.FillHeight().MinHeight(0)
			}
		} else if o.ViewportHeight > 0 {
			root.Height(o.ViewportHeight).MinHeight(0)
		}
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
	// scrolling flow so controls below remain comfortably readable. Inside a
	// fit-height card, only evaluate this fallback when the panel actually
	// overflows (scrollState.MaxY > 0.5) so short unclamped content never feeds
	// its own branch height back into the pin threshold.
	cardH := stageHandle.Bounds(c).H
	effectivePinned := bounded && isPinned
	if effectivePinned {
		availH := root.LayoutBounds().H
		observeStageHeight(c, root, availH)
		if availH <= 0 {
			availH = o.ViewportHeight
		}
		if (!inCard || scrollState.MaxY > 0.5) && availH > 0 && cardH > 0 && (availH-cardH-14 < 180 || cardH > availH*0.58) {
			effectivePinned = false
		}
	}
	pinHadFocus := pinHandle.Focused(c)

	renderStageCard := func(elevated bool) {
		card := ui.Column(c.Key("stage-card")).Bind(stageHandle).FillWidth().MinWidth(0).Shrink(0).
			Padding(12, 16, 14).Gap(10)
		tok.ApplyPanel(card)
		if bounded && isPinned {
			observeStageHeight(c, card, cardH)
		}
		if elevated {
			if !tok.Traits.StrokeElevation {
				card.Background(tok.Surface.Raised).BorderColor(tok.Border.Base)
			}
			if !tok.Traits.SuppressShadows {
				tok.Shadow.Floating.Apply(card)
			}
		}
		card.Children(func() {
			if o.Title != "" || o.Status != "" || o.HeaderExtra != nil || canToggle {
				ui.Row(c.Key("stage-head")).FillWidth().MinWidth(0).Wrap().Gap(8).
					AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					meta := ui.Row(c.Key("stage-meta")).Grow(1).MinWidth(0).MaxWidthPercent(100).Gap(6).AlignItems(ui.Center)
					if o.Title != "" || o.Status != "" {
						// Leave enough room for a short title and status before
						// wrapping the actions onto their own line.
						meta.Basis(96)
					}
					meta.Children(func() {
						if o.Title != "" {
							ui.Text(c, o.Title).FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Secondary).
								Shrink(1).MinWidth(0).MaxWidthPercent(100).SingleLine().Ellipsis("…").Tooltip(o.Title)
						}
						if o.Title != "" && o.Status != "" {
							ui.Text(c, "·").FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).
								Shrink(0).SingleLine().AccessHidden(true)
						}
						if o.Status != "" {
							ui.Text(c.Key("status"), o.Status).FontSize(tok.Typography.Caption - 0.5).FontWeight(500).FontFeatures("tnum").
								TextColor(tok.Text.Tertiary).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(o.Status)
						}
					})
					ui.Row(c.Key("stage-actions")).Shrink(0).MinWidth(0).MaxWidthPercent(100).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
						if o.HeaderExtra != nil {
							o.HeaderExtra()
						}
						if canToggle {
							renderPinToggle(c.Key("pin-toggle"), &tok, pinHandle, isPinned, effectivePinned, o.PinLabel, o.UnpinLabel, func() {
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

		insetH := float32(2)
		bottomPad := float32(16)
		fadeBg := tok.Surface.Canvas
		if inCard {
			insetH = host.insetH
			bottomPad = host.insetH
			fadeBg = host.sheetBg
		}
		fitInCard := inCard && o.FillHeight

		if effectivePinned {
			elevated := scrollState.Y > 2
			// Match body-content's horizontal inset so the pinned stage card and
			// settings cards below share laser-aligned outer edges and never step
			// inward on pin/unpin, while keeping the vertical scrollbar flush on
			// the outer scroll edge clear of trailing row controls. The 8-DIP
			// bottom cushion keeps scrolled rows cleanly clear of the stage card's
			// rounded bottom edge (8 + 8 = 16 DIP resting gap).
			ui.Column(c.Key("pinned-slot")).FillWidth().MinWidth(0).Shrink(0).Padding(0, insetH, 8).ZIndex(1).Children(func() {
				renderStageCard(elevated)
			})
			bodyScroll := ui.Scroll(c.Key("body-scroll")).FillWidth().MinWidth(0).MinHeight(0).
				TrackScroll(scrollState)
			if fitInCard {
				bodyScroll.Shrink(1)
			} else {
				bodyScroll.Grow(1)
			}
			if elevated {
				bodyScroll.DrawOver(func(pt *ui.Painter, r ui.Rect) {
					fadeH := min(float32(22), r.H*0.28)
					if fadeH > 0 && r.W > 0 {
						pt.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: fadeH}, ui.LinearGradient{
							From:  fadeBg,
							To:    paintutil.TransparentOf(fadeBg),
							Angle: 180,
							Start: 0.22,
						}, 0)
					}
				})
			}
			bodyScroll.Children(func() {
				ui.Column(c.Key("body-content")).FillWidth().MinWidth(0).Padding(8, insetH, bottomPad, insetH).Gap(gap).Children(func() {
					if body != nil {
						body()
					}
				})
			})
			return
		}

		// Released (or auto-flow when preview is tall): preview moves cleanly into
		// the top of the scrollable body with identical horizontal bounds.
		flowScroll := ui.Scroll(c.Key("body-scroll")).FillWidth().MinWidth(0).MinHeight(0).
			TrackScroll(scrollState)
		if fitInCard {
			flowScroll.Shrink(1)
		} else {
			flowScroll.Grow(1)
		}
		flowTopPad := float32(2)
		if fitInCard {
			// Ensure flow overhead (flowTopPad + gap) is never smaller than pinned
			// overhead (8 + 8 = 16) so an overflowing pinned stage cannot become
			// non-overflowing in flow mode and oscillate back.
			flowTopPad = max(flowTopPad, 16-gap)
		}
		flowScroll.Children(func() {
			ui.Column(c.Key("body-content")).FillWidth().MinWidth(0).Padding(flowTopPad, insetH, bottomPad, insetH).Gap(gap).Children(func() {
				renderStageCard(false)
				if body != nil {
					body()
				}
			})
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
		if math.Abs(float64(r.H-height)) > 0.5 {
			services.Invalidate()
		}
	})
}

func renderPinToggle(c *ui.Context, tok *theme.Tokens, handle *ui.Handle, wantsPin, pinned bool, pinLabel, unpinLabel string, onToggle func()) {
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

	icon := icons.PinOff()
	if pinned {
		icon = icons.Pin()
	}
	btn := button.Button(c, shortLabel, button.Options{
		Style: button.Style{Size: button.Mini, Variant: button.Quiet, Selected: pinned},
		Icon:  icon,
	}).Bind(handle).Height(22).Padding(0, 7).Gap(4).Radius(tok.Radius.Control).
		FontSize(tok.Typography.Caption - 0.5).Label(tip).Tooltip(tip)
	if btn.IsDisabled() {
		return
	}
	btn.Cursor(ui.CursorPointer)
	bg, edge, ink := ui.Transparent, tok.Border.Control, tok.Text.Secondary
	if pinned {
		bg, edge, ink = tok.Selection.Surface, tok.Selection.Border, tok.Selection.Text
		if btn.Pressed() {
			bg = tok.Selection.SurfacePressed
		} else if btn.Hovered() {
			bg = tok.Selection.SurfaceHover
		}
	} else {
		switch {
		case btn.Pressed():
			bg, edge, ink = tok.Action.SecondaryPressed, tok.Action.SecondaryBorderPressed, tok.Action.OnSecondary
		case btn.Hovered():
			bg, edge, ink = tok.Action.SecondaryHover, tok.Action.SecondaryBorderHover, tok.Action.OnSecondary
		case wantsPin:
			bg = tok.Action.Secondary
		}
	}
	btn.Background(bg).BorderColor(edge).TextColor(ink).OnClick(onToggle)
}
