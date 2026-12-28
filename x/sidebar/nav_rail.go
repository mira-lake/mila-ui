package sidebar

import (
	"reflect"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const navRailDefaultWidth float32 = 44

// NavRailItem describes one primary icon destination rendered inside a [NavRail].
// Callers provide stable non-empty IDs and click callbacks.
type NavRailItem struct {
	// ID uniquely identifies the destination and matches NavRailOptions.ActiveID when selected.
	ID string
	// Label is the accessible name for the rail button and default tooltip when Tooltip is empty.
	Label string
	// Tooltip optionally overrides Label for the hover tooltip text.
	Tooltip string
	// Icon supplies the SVG glyph rendered inside the rail button.
	Icon *ui.SVG
	// Disabled prevents activation and renders the destination in its disabled visual state.
	Disabled bool
	// OnClick is invoked when the user activates this rail destination.
	OnClick func()
}

// NavRailOptions configures [NavRail], a fixed-width vertical icon navigation
// rail aligned with desktop sidebar header and footer chrome. Chain
// Element.Label and Element.Disabled directly on the returned rail element.
type NavRailOptions struct {
	// ActiveID identifies the currently selected primary destination in items.
	ActiveID prop.Text
	// Width sets the rail width in DIPs. Values <= 0 default to 44 DIP.
	Width float32
	// HeaderHeight sets the height of the optional TopHeader slot in DIPs.
	// Values <= 0 default to 36 DIP.
	HeaderHeight float32
	// FooterHeight sets the height of the optional Footer band in DIPs.
	// Values <= 0 default to 36 DIP. Pure custom Footer content uses a fixed
	// FooterHeight band; when FooterItems are supplied, FooterHeight acts as a
	// minimum height so multiple stacked footer icons never clip.
	FooterHeight float32
	// Background optionally paints the rail surface background. Zero alpha
	// leaves the rail transparent so the enclosing pane fill shows through.
	Background s.Color
	// TopHeader optionally renders content centered inside a fixed HeaderHeight
	// top band with a theme-aware bottom seam border (for example a sidebar
	// toggle in web chrome).
	TopHeader func()
	// Middle optionally renders a flexible Grow(1) middle region between the
	// primary destination items and Lower/Footer (for example a quota rail).
	// When nil, an empty flexible spacer keeps Lower and Footer bottom-aligned.
	Middle func()
	// LowerItems optionally declares bottom-aligned utility icon destinations
	// directly above the bottom footer divider, styled identically to primary
	// items with ActiveID selection and rail-level Disabled propagation.
	LowerItems func() []NavRailItem
	// Lower optionally renders custom utility actions directly above the bottom
	// footer divider (rendered after LowerItems when both are supplied).
	Lower func()
	// FooterItems optionally declares bottom utility icon destinations centered
	// inside the divider-separated FooterHeight band.
	FooterItems func() []NavRailItem
	// Footer optionally renders custom bottom utility actions centered inside
	// the FooterHeight band (rendered after FooterItems when both are supplied).
	Footer func()
}

// NavRail renders a vertical icon navigation rail with optional top header,
// primary destination icon buttons, flexible middle slot, lower utility slot,
// and divider-separated bottom footer band.
func NavRail[V ui.ListValue[NavRailItem]](items V, o NavRailOptions) ui.Element {
	list := readers.SplitList[NavRailItem](items)
	return mountNavRail(list.Getter(), o)
}

func mountNavRail(readItems func() []NavRailItem, o NavRailOptions) ui.Element {
	width := uimath.FinitePositiveOr(o.Width, navRailDefaultWidth)
	headerH := uimath.FinitePositiveOr(o.HeaderHeight, sidebarChromeDefaultHeight)
	footerH := uimath.FinitePositiveOr(o.FooterHeight, sidebarChromeDefaultHeight)

	rail := ui.Column().Style(
		s.Width(width),
		s.Height(s.Fill),
		s.MinWidth(0),
		s.MinHeight(0),
		s.NoShrink(true),
		s.Align(s.Center),
	).Role(ui.RoleNavigation).Label(localized("navRailLabel"))
	if o.Background.IsSet() {
		rail.Style(s.Background(o.Background))
	}

	tok := paintutil.ObserveTheme(rail)
	_, disSync := mount.ObserveHostDisabled(rail)
	seam := func() s.Color { return sidebarSeamColor(*tok.Get()) }

	items := navRailItems(readItems)
	lower := navRailItems(o.LowerItems)
	footer := navRailItems(o.FooterItems)

	rail.Children(func() {
		if o.TopHeader != nil {
			ui.Box().Style(
				s.Width(s.Fill),
				s.Height(headerH),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.BorderColor(seam),
				s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
			).Children(o.TopHeader)
		}

		ui.Show(func() bool { return items != nil && len(items.Get().keys) > 0 }, func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.NoShrink(true),
				s.Padding(theme.SpaceMicro, 0, theme.SpaceMicro, 0),
				s.Gap(theme.SpaceMicro),
				s.Align(s.Center),
			).Children(func() {
				mountNavRailItems(items, o.ActiveID, disSync)
			})
		})

		mid := ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		if o.Middle != nil {
			mid.Children(o.Middle)
		}

		ui.Show(func() bool {
			return (lower != nil && len(lower.Get().keys) > 0) || o.Lower != nil
		}, func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.NoShrink(true),
				s.Padding(0, 0, theme.SpaceTight, 0),
				s.Gap(theme.SpaceMicro),
				s.Align(s.Center),
			).Children(func() {
				if lower != nil {
					mountNavRailItems(lower, o.ActiveID, disSync)
				}
				if o.Lower != nil {
					o.Lower()
				}
			})
		})

		ui.Show(func() bool {
			return (footer != nil && len(footer.Get().keys) > 0) || o.Footer != nil
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
				railDivider(tok, true)
				hasFooterItems := func() bool { return footer != nil && len(footer.Get().keys) > 0 }
				ui.Box().Style(s.Width(s.Fill), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
					if hasFooterItems() {
						return s.Of(s.Direction(s.Vertical), s.MinHeight(footerH), s.Gap(theme.SpaceMicro))
					}
					return s.Height(footerH)
				})).Children(func() {
					if footer != nil {
						mountNavRailItems(footer, o.ActiveID, disSync)
					}
					if o.Footer != nil {
						o.Footer()
					}
				})
			})
		})
	})

	return rail
}

type navRailSnap struct {
	keys  []string
	byKey map[string]NavRailItem
}

func navRailItems(readItems func() []NavRailItem) ui.Reader[*navRailSnap] {
	if readItems == nil {
		return nil
	}
	return readers.MemoFunc(func() *navRailSnap {
		items := readItems()
		keys := make([]string, len(items))
		byKey := make(map[string]NavRailItem, len(items))
		seen := make(keyutil.Occurrences, len(items))
		for i := range items {
			it := items[i]
			var k string
			if it.ID == "" {
				k = "item-anon-" + strconv.Itoa(i)
			} else {
				occ := seen.Next(it.ID)
				k = "item-id-" + strconv.Itoa(occ.Index) + ":" + occ.ID
			}
			keys[i] = k
			byKey[k] = it
		}
		return &navRailSnap{keys: keys, byKey: byKey}
	}, nil)
}

func mountNavRailItems(snapMemo ui.Reader[*navRailSnap], activeID prop.Text, railDisSync func() bool) {
	mount.ForStrings(func() []string { return snapMemo.Get().keys }, func(key string) {
		readItem := func() NavRailItem { return snapMemo.Get().byKey[key] }
		selected := func() bool {
			id := readItem().ID
			if id == "" {
				return false
			}
			return prop.ReadText(activeID) == id
		}
		btn := button.Button(func() string { return readItem().Label }, button.Options{
			Icon: func() *ui.SVG { return readItem().Icon },
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Small,
				IconOnly: true,
				Selected: selected,
			},
		}).Disabled(func() bool { return readItem().Disabled }).Tooltip(func() string {
			it := readItem()
			if it.Tooltip != "" {
				return it.Tooltip
			}
			return it.Label
		}).Key(key)
		type target struct {
			present  bool
			id       string
			disabled bool
			onClick  reflect.Value
		}
		readTarget := func(snap *navRailSnap) target {
			it, ok := snap.byKey[key]
			if !ok {
				return target{}
			}
			return target{
				present:  true,
				id:       it.ID,
				disabled: it.Disabled,
				onClick:  reflect.ValueOf(it.OnClick),
			}
		}
		var generation uint64
		var current, previous target
		readers.Watch(func() bool {
			current = readTarget(snapMemo.Get())
			return current == previous
		}, func() {
			previous = current
			generation++
		})
		blocked := mount.GuardTargetRelease(btn, func() func() bool {
			pressed, start := readTarget(snapMemo.Peek()), generation
			return func() bool {
				return pressed.present && !pressed.disabled && !railDisSync() && generation == start && readTarget(snapMemo.Peek()) == pressed
			}
		})
		btn.OnClick(func() {
			if blocked() || railDisSync() {
				return
			}
			it, ok := snapMemo.Peek().byKey[key]
			if ok && !it.Disabled && it.OnClick != nil {
				it.OnClick()
			}
		})
	})
}
