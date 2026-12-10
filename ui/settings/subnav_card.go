package settings

import (
	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SubNavStyle chooses the visual presentation of horizontal secondary
// navigation tabs above their content panel.
type SubNavStyle uint8

const (
	// SubNavStyleDefault renders a standalone segmented pill tray above the
	// content panel.
	SubNavStyleDefault SubNavStyle = iota
	// SubNavStyleCard wraps the horizontal tab strip and content panel inside a
	// single theme card using plucked underline tabs along the header seam.
	// Under SubNavAuto it remains a horizontal card (with strip overflow
	// scrolling) so resizing never tears down panel state; explicit
	// SubNavVertical overrides it to render the vertical side rail.
	SubNavStyleCard
)

const (
	cardSubNavStripInset float32 = 8
	cardSubNavInsetH     float32 = 20
)

type cardPanelHostKey struct{}

type cardPanelHost struct {
	active  bool
	insetH  float32
	sheetBg ui.Color
}

func pushCardPanelHost(c *ui.Context, insetH float32, sheetBg ui.Color) func() {
	if c == nil || !c.Root().Valid() {
		return func() {}
	}
	h := ui.Local(c.Root(), cardPanelHostKey{}, func() cardPanelHost { return cardPanelHost{} })
	prev := *h
	*h = cardPanelHost{active: true, insetH: insetH, sheetBg: sheetBg}
	return func() { *h = prev }
}

func activeCardPanelHost(c *ui.Context) (cardPanelHost, bool) {
	if c == nil || !c.Root().Valid() {
		return cardPanelHost{}, false
	}
	h := ui.Local(c.Root(), cardPanelHostKey{}, func() cardPanelHost { return cardPanelHost{} })
	return *h, h.active
}

func renderCardSubNav(
	c *ui.Context,
	layout ui.Element,
	local *subNavLocal,
	activeID *string,
	items []SubNavItem,
	resolvedIdx int,
	o SubNavOptions,
	tok *theme.Tokens,
	disabled, bounded, wrapPanelScroll bool,
	panelScroll *ui.ScrollState,
	content func(activeID string),
) {
	tok.ApplyPanel(layout)
	sheetBg := tok.Surface.Base
	switch {
	case tok.Mode == theme.AppearanceLight:
		sheetBg = tok.Surface.Raised
		layout.Background(sheetBg)
		tok.Shadow.Subtle.Apply(layout)
	case tok.Traits.FlatRestingSurfaces:
		sheetBg = tok.Surface.Canvas
	}
	if disabled {
		layout.Border(theme.BorderWidthBase, tok.Disabled.Border)
	}
	layout.Gap(0).Clip()

	selectedID := ""
	if resolvedIdx >= 0 {
		selectedID = items[resolvedIdx].ID
	}
	if selectedID != "" && local.lastTabID != "" && local.lastTabID != selectedID && o.Scroll == nil {
		local.panelScroll.Y = 0
	}
	if selectedID != "" {
		local.lastTabID = selectedID
	}
	local.lastIndex = resolvedIdx

	modifiedTip := i18nui.Text(c, "settingsModified", nil)
	// Share one panel closure across all items: Tabs updates selectedID before
	// rendering the active panel under MountActiveOnly, avoiding O(N) closures.
	renderActivePanel := func() {
		renderCardSubNavPanel(c, selectedID, bounded, wrapPanelScroll, panelScroll, sheetBg, content)
	}
	tabItems := make([]tabs.Item, len(items))
	for i, item := range items {
		label := item.Label
		if item.Badge != "" {
			label = item.Label + " · " + item.Badge
		}
		attention := ""
		if item.Modified {
			attention = modifiedTip
		}
		tabItems[i] = tabs.Item{
			ID:        item.ID,
			Label:     label,
			Icon:      item.Icon,
			Disabled:  item.Disabled,
			Attention: attention,
			Content:   renderActivePanel,
		}
	}

	layout.Children(func() {
		c.Key("card-tabs")
		t := tabs.Tabs(c, &selectedID, tabItems, tabs.Options{
			Label:           o.Label,
			Variant:         tabs.Plucked,
			StripInset:      cardSubNavStripInset,
			MountActiveOnly: true,
			FillContent:     false,
			Disabled:        disabled,
			ReduceMotion:    o.ReduceMotion,
			OnSelect: func(next string) {
				if *activeID != next {
					*activeID = next
					if o.Scroll == nil {
						local.panelScroll.Y = 0
					}
					local.lastTabID = next
					if o.OnChange != nil {
						o.OnChange(next)
					}
				}
			},
		}).Gap(0)
		if bounded {
			t.Shrink(1).MinHeight(0)
		}
	})
}

func renderCardSubNavPanel(
	c *ui.Context,
	currentID string,
	bounded, wrapPanelScroll bool,
	panelScroll *ui.ScrollState,
	sheetBg ui.Color,
	content func(activeID string),
) {
	if wrapPanelScroll {
		// Keep padding inside the scroll viewport so the native vertical scrollbar
		// sits flush along the card's inner right border clear of row controls,
		// while the card hugs short content without stretching to the viewport floor.
		sc := ui.Scroll(c.Key("panel-body")).FillWidth().MinWidth(0).MinHeight(0).Shrink(1).
			TrackScroll(panelScroll)
		if panelScroll.Y > 2 {
			fadeBg := sheetBg
			sc.DrawOver(func(pt *ui.Painter, r ui.Rect) {
				fadeH := min(float32(18), r.H*0.24)
				if fadeH > 0 && r.W > 0 {
					pt.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: fadeH}, ui.LinearGradient{
						From:  fadeBg,
						To:    paintutil.TransparentOf(fadeBg),
						Angle: 180,
						Start: 0.18,
					}, 0)
				}
			})
		}
		sc.Children(func() {
			ui.Column(c.Key("panel-content")).FillWidth().MinWidth(0).
				Padding(14, cardSubNavInsetH, cardSubNavInsetH, cardSubNavInsetH).Gap(22).Children(func() {
				if content != nil && currentID != "" {
					content(currentID)
				}
			})
		})
		return
	}

	col := ui.Column(c.Key("panel-body")).FillWidth().MinWidth(0).Gap(22)
	if bounded {
		// Leave horizontal edges unpadded so a PanelOwnsScroll child (such as
		// PinnedStage) can keep its scrollbar flush on the card border while
		// applying symmetric cardSubNavInsetH padding inside its scroll content.
		col.Shrink(1).MinHeight(0).Padding(14, 0, 0, 0)
	} else {
		col.Padding(14, cardSubNavInsetH, cardSubNavInsetH, cardSubNavInsetH)
	}
	col.Children(func() {
		if content != nil && currentID != "" {
			if bounded {
				pop := pushCardPanelHost(c, cardSubNavInsetH, sheetBg)
				defer pop()
			}
			content(currentID)
		}
	})
}
