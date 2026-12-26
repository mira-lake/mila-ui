package contextmeter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Keep the live reading independent of the click-to-open inspection state.
func (pv *capacityPopoverView) mountPreview(trigger ui.Element, label func() string) {
	amounts := func() string {
		v := pv.readSnap()
		used, window := toCoreAmount(v.Used), toCoreAmount(v.Window)
		if !metercore.AmountValid(used) && !metercore.AmountValid(window) {
			return ""
		}
		return capacityAmounts(used, window)
	}
	compacting := func() bool { return pv.readComp().Phase == ContextCompactionRunning }
	status := i18n.Live(pv.c, "capacityCompactingTooltip")
	hovercard.HoverCard(trigger, hovercard.Options{
		Placement: hovercard.TopEnd,
		Width:     216,
		Disabled:  pv.popoverOpenSig.Get,
		Label: func() string {
			if compacting() {
				return status()
			}
			if text := amounts(); text != "" {
				return label() + " · " + text
			}
			return label()
		},
	}, func() {
		mount.KeyedBool(compacting, func(busy bool) {
			if busy {
				ui.Text(status).Style(paintutil.Caption(pv.tokens))
				return
			}
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Baseline), s.Gap(theme.SpaceControl)).Children(func() {
					ui.Text(func() string {
						r := pv.ratioMemo.Get()
						return contextPercentText(pv.c, *pv.readSnap(), r.ratio, r.known)
					}).Style(paintutil.PrimaryText(pv.tokens), s.FontSize(func() float32 { return pv.tokens.Get().Typography.Subheading }),
						s.FontWeight(s.Semibold), s.FontFeatures("tnum"), s.SingleLine(true), s.MaxWidth(s.Percent(45)), s.Ellipsis("…"))
					ui.Text(amounts).Style(paintutil.CaptionSize(pv.tokens), paintutil.SecondaryText(pv.tokens),
						s.FontFeatures("tnum"), s.Grow(1), s.MinWidth(0), s.TextAlign(s.End), s.SingleLine(true), s.Ellipsis("…"))
				})
				meter.CapacityBar(func() float64 { return pv.readSnap().Used.Amount }, func() float64 { return pv.readSnap().Window.Amount }, meter.CapacityBarOptions{
					Size:    meter.CapacityBarCompact,
					Unknown: func() bool { return !pv.ratioMemo.Get().known },
					Color:   func() s.Color { return pv.tokens.Get().Text.Secondary },
				}).IgnoreInput(true).AccessHidden(true)
			})
		})
	})
}
