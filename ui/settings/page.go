package settings

import (
	"time"

	"github.com/egoist/mygo/ui"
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
// Context displays concise active-entity metadata beside the title (for example
// the active account or profile). Actions places page-level controls on the
// trailing edge.
type PageHeaderOptions struct {
	Title       string
	Context     string
	Description string
	Actions     func()
	Divider     bool
}

// PageHeader renders the page title, optional inline context summary,
// description, and trailing actions.
func PageHeader(c *ui.Context, o PageHeaderOptions) ui.Element {
	t := c.Theme()
	col := ui.Column(c).FillWidth().MinWidth(0).Gap(6)
	if o.Divider {
		col.Padding(0, 0, 16).BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(.45))
	}
	return col.Children(func() {
		// MinHeight(28) keeps the header height identical whether a compact
		// trailing action (such as Reset all) is mounted or hidden.
		ui.Row(c.Key("top")).FillWidth().MinWidth(0).MinHeight(28).Wrap().Gap(10).
			AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Row(c.Key("identity")).Grow(1).MinWidth(0).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
				if o.Title != "" {
					ui.Text(c, o.Title).FontSize(18).FontWeight(600).TextColor(t.Text)
				}
				if o.Context != "" {
					ui.Text(c.Key("context"), o.Context).FontSize(theme.FontCaption).
						TextColor(t.TextMuted).LineHeight(1.35)
				}
			})
			if o.Actions != nil {
				ui.Row(c.Key("actions")).Shrink(0).Gap(8).AlignItems(ui.Center).Children(o.Actions)
			}
		})
		if o.Description != "" {
			ui.Text(c.Key("desc"), o.Description).FontSize(13).TextColor(t.TextMuted).LineHeight(1.45)
		}
	})
}

// PinnedStageOptions configures a live-preview stage paired with a scrollable
// settings body. When ViewportHeight > 0 or FillHeight is true, pinning keeps
// the preview fixed above an internal scroll region while unpinning releases
// the preview into the top of the scrolling flow so the full viewport is freed.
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
	scroll ui.ScrollState
}

// PinnedStage pairs a compact live preview with a settings body and a built-in
// pin/unpin toggle. Pass a caller-owned pinned *bool (defaulting to true keeps
// the preview fixed at the top until the user clicks to release it).
func PinnedStage(c *ui.Context, pinned *bool, o PinnedStageOptions, preview func(), body func()) ui.Element {
	t := c.Theme()
	isPinned := true
	canToggle := pinned != nil
	if pinned != nil {
		isPinned = *pinned
	}
	gap := o.Gap
	if gap <= 0 {
		gap = 22
	}

	bounded := o.ViewportHeight > 0 || o.FillHeight
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0)
	if o.FillHeight {
		root.FillHeight().MinHeight(0)
	} else if o.ViewportHeight > 0 {
		root.Height(o.ViewportHeight).MinHeight(0)
	}

	local := ui.Local(root, "settings-pinned-stage", func() pinnedStageLocal { return pinnedStageLocal{} })
	scrollState := o.Scroll
	if scrollState == nil {
		scrollState = &local.scroll
	}

	renderStageCard := func(elevated bool) {
		surface := t.Surface.Alpha(.44)
		edge := t.Border.Alpha(.56)
		if t.Dark {
			surface = t.Surface.Alpha(.68)
			edge = t.Border.Alpha(.54)
		}
		card := ui.Column(c.Key("stage-card")).FillWidth().MinWidth(0).Shrink(0).
			Padding(12, 16, 14).Gap(10).Radius(10).Background(surface).Border(1, edge)
		if elevated {
			shade := float32(.08)
			if t.Dark {
				shade = .28
			}
			card.Shadow(0, 4, 12, 0, ui.RGBA(0, 0, 0, shade))
		}
		card.Children(func() {
			if o.Title != "" || o.Status != "" || o.HeaderExtra != nil || canToggle {
				ui.Row(c.Key("stage-head")).FillWidth().MinWidth(0).Wrap().Gap(8).
					AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					ui.Row(c.Key("stage-meta")).Grow(1).MinWidth(120).Gap(8).AlignItems(ui.Center).Children(func() {
						if o.Title != "" {
							ui.Text(c, o.Title).FontSize(11.5).FontWeight(600).TextColor(t.TextMuted)
						}
						if o.Status != "" {
							ui.Text(c.Key("status"), o.Status).FontSize(11.5).FontFeatures("tnum").
								TextColor(t.TextMuted.Alpha(.84))
						}
					})
					ui.Row(c.Key("stage-actions")).Shrink(0).Gap(6).AlignItems(ui.Center).Children(func() {
						if o.HeaderExtra != nil {
							o.HeaderExtra()
						}
						if canToggle {
							renderPinToggle(c.Key("pin-toggle"), isPinned, o.PinLabel, o.UnpinLabel, func() {
								next := !*pinned
								*pinned = next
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

	return root.Children(func() {
		if !bounded {
			ui.Column(c.Key("flow")).FillWidth().MinWidth(0).Gap(gap).Children(func() {
				renderStageCard(false)
				if body != nil {
					body()
				}
			})
			return
		}

		if isPinned {
			elevated := scrollState.Y > 2
			ui.Column(c.Key("pinned-slot")).FillWidth().MinWidth(0).Shrink(0).Padding(0, 0, 14).Children(func() {
				renderStageCard(elevated)
			})
			ui.Scroll(c.Key("body-scroll")).FillWidth().Grow(1).MinHeight(0).Padding(2, 2, 14).Gap(gap).
				TrackScroll(scrollState).Children(func() {
				if body != nil {
					body()
				}
			})
			return
		}

		// Released: preview moves cleanly into the top of the scrollable body.
		ui.Scroll(c.Key("body-scroll")).FillWidth().Grow(1).MinHeight(0).Padding(2, 2, 14).Gap(gap).
			TrackScroll(scrollState).Children(func() {
			renderStageCard(false)
			if body != nil {
				body()
			}
		})
	})
}

func renderPinToggle(c *ui.Context, pinned bool, pinLabel, unpinLabel string, onToggle func()) {
	t := c.Theme()
	tip := pinLabel
	shortLabel := i18nui.Text(c, "settingsPinShort", nil)
	if pinned {
		shortLabel = i18nui.Text(c, "settingsPinnedShort", nil)
		tip = unpinLabel
		if tip == "" {
			tip = i18nui.Text(c, "settingsUnpin", nil)
		}
	} else if tip == "" {
		tip = i18nui.Text(c, "settingsPin", nil)
	}

	btn := ui.ButtonBase(c).Height(22).Padding(0, 7).Gap(4).Radius(6).
		Shrink(0).AlignItems(ui.Center).
		Label(tip).Tooltip(tip).Selected(pinned).Cursor(ui.CursorPointer)
	accent := modifiedAccent(t)
	ink := t.TextMuted
	if pinned {
		btn.Background(accent.Alpha(.12))
		ink = accent
		if btn.Pressed() {
			btn.Background(accent.Alpha(.24))
		} else if btn.Hovered() || btn.Focused() {
			btn.Background(accent.Alpha(.18))
		}
	} else {
		if btn.Pressed() {
			btn.Background(t.SurfacePressed)
			ink = t.Text
		} else if btn.Hovered() || btn.Focused() {
			btn.Background(t.SurfaceHover)
			ink = t.Text
		}
	}
	btn.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: 110 * time.Millisecond}})
	icon := icons.Pin()
	if !pinned {
		icon = icons.PinOff()
	}
	btn.OnClick(onToggle).Children(func() {
		ui.Icon(c, icon).Size(12, 12).Shrink(0).TextColor(ink).AccessHidden(true)
		ui.Text(c, shortLabel).FontSize(11.5).FontWeight(500).TextColor(ink).SingleLine().AccessHidden(true)
	})
}
