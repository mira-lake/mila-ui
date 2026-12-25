package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The presentation readers are shared by both entry points for the row's lifetime.
type actionPopup struct {
	session                             *actionSession
	label                               prop.Text
	title, detail, cancelLabel, outcome func() string
	headerIcon                          func() *ui.SVG
	maxHeight                           float32
	trailing                            TrailingIconMode
	reduced                             ui.Reader[bool]
}

func newActionPopup(session *actionSession, o ActionMenuOptions) *actionPopup {
	return &actionPopup{
		session:     session,
		label:       o.TriggerLabel,
		title:       func() string { return prop.ReadText(o.Title) },
		detail:      func() string { return prop.ReadText(o.Detail) },
		cancelLabel: func() string { return prop.ReadText(o.CancelLabel) },
		outcome:     func() string { return prop.ReadText(o.Outcome) },
		headerIcon: func() *ui.SVG {
			if o.HeaderIcon == nil {
				return nil
			}
			return o.HeaderIcon()
		},
		maxHeight: o.MaxHeight,
		trailing:  o.TrailingIconMode,
		reduced:   motion.Reduced(),
	}
}

func (p *actionPopup) estimate() ui.Reader[float32] {
	return ui.NewMemo(func() float32 {
		sum := summarizeActionList(p.session.actions())
		return menucore.ActionMenuEstimatedHeight(
			p.title() != "", p.detail() != "",
			p.session.st.ArmedID() != "", p.outcome() != "",
			sum.SectionMask, sum.ItemCount, sum.ReasonCount,
		)
	})
}

func (p *actionPopup) mountContext(m *ui.MenuParts, anchorTarget ui.Element, anchor *actionAnchor, dir ui.Reader[ui.Direction], focusFirst bool) {
	// A context menu can slide alongside the native pointer location when
	// the target leaves too little vertical space.
	pl := ui.Placement{EdgeMargin: 12}
	height := ui.Current().Size().Peek().Height
	if menucore.ShouldAttachActionMenuAfter(height, toCoreRect(anchorTarget.Bounds()), p.maxHeight, p.estimate().Peek()) {
		pl = toUIPlacement(After, dir.Peek() == ui.RightToLeft, 0, 12)
	}
	p.mount(m, anchor, dir, pl, nil, focusFirst)
}

// Only a button opening follows placement changes. Its submenus share its
// direction and input guards, but only root items participate in refocusing.
type actionOpening struct {
	popup      *actionPopup
	anchor     *actionAnchor
	dir        ui.Reader[ui.Direction]
	placement  *actionPlacement
	focusFirst bool
}

func (p *actionPopup) mount(m *ui.MenuParts, anchor *actionAnchor, dir ui.Reader[ui.Direction], pl ui.Placement, placement *actionPlacement, focusFirst bool) {
	root := &actionOpening{popup: p, anchor: anchor, dir: dir, placement: placement, focusFirst: focusFirst}
	m.Popup(func(panel ui.Element) {
		panel.FocusRing(false)
		root.panel(m, panel, p.session.actions, nil, pl.Side)
	}, pl)
}

type actionLevelLayout struct {
	summary                   menucore.ActionSummary
	prefixWidth, commandWidth float32
}

func (o *actionOpening) panel(m *ui.MenuParts, panel ui.Element, actions func() []ActionItem, prefix []menucore.ActionStep, side ui.Side) {
	panel.Direction(o.dir.Peek())
	readers.WatchInt(func() int { return int(o.dir.Get()) }, func(raw, _ int) {
		if panel.Valid() {
			panel.Direction(ui.Direction(raw))
		}
	})
	tokens := paintutil.ObserveTheme(panel)
	panel.MaterialFunc(func() ui.Material { return tokens.Get().FloatingMaterial() })

	p := o.popup
	root := len(prefix) == 0
	c := ui.Current()
	viewport := c.Size()
	clampDX := attachSideClamp(c, panel, 12)
	layout := ui.NewMemoFunc(func() *actionLevelLayout {
		list := actions()
		sum := summarizeActionList(list)
		pw, cw := objectMenuCommandLayout(c, tokens.Get(), list, sum.LeadingSlot, p.trailing)
		return &actionLevelLayout{summary: sum, prefixWidth: pw, commandWidth: cw}
	}, func(a, b *actionLevelLayout) bool {
		return *a == *b
	})
	panel.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		sz := viewport.Get()
		size := layout.Get()
		floor := menucore.CommandMinPanelWidth(size.prefixWidth, size.summary.LeadingSlot)
		w := menucore.PanelWidthWithFloor(sz.Width, max(float32(280), size.commandWidth), floor, !root || size.summary.HasNested)
		h := menucore.ActionMenuMaxHeight(sz.Height, p.maxHeight)
		clampedW, minW, maxH := menucore.ClampPopupBounds(sz.Width, sz.Height, w, h)
		pad := s.Padding(6)
		if root && (p.title() != "" || p.detail() != "") {
			pad = s.Padding(0, 6, 6, 6)
		}
		attrs := []s.Attr{tok.FloatingStyle(), pad, s.Overflow(s.Scroll), s.MaxHeight(maxH)}
		if clampedW > 0 {
			attrs = append(attrs, s.Width(clampedW), s.MinWidth(minW), s.MaxWidth(clampedW))
		}
		dx := clampDX.Get()
		// A context root is anchored to a point, not the bounds of the row.
		if dx == 0 && clampedW > 0 && m.Trigger.Valid() {
			if !root {
				subSide := ui.SideRight
				if o.dir.Get() == ui.RightToLeft {
					subSide = ui.SideLeft
				}
				dx = overlay.SideClampShift(sz.Width, 12, 4, clampedW, m.Trigger.Bounds(), subSide)
			} else if o.placement != nil && (side == ui.SideRight || side == ui.SideLeft) {
				dx = overlay.SideClampShift(sz.Width, 12, 4, clampedW, m.Trigger.Bounds(), side)
			}
		}
		if dx != 0 {
			attrs = append(attrs, s.X(dx))
		}
		return s.Of(attrs...)
	}))

	if root {
		bindPropLabel(panel, p.label)
		menuHeader(tokens, p.title, p.detail, p.headerIcon)
	}
	holdHub := &menuHoldPanelHub{}
	panel.OnKey(func(ev ui.KeyEvent) bool { return holdHub.onKey(ev) })
	panel.OnPressOutside(func() { holdHub.onPressOutside() })
	mount.ObserveInput(panel, func(ev ui.InputEvent) { holdHub.onObserve(ev) })
	var firstFocus *initialMenuFocus
	if root && o.focusFirst {
		firstFocus = startMenuFocus(panel)
	}
	o.rows(m, panel, holdHub, tokens, actions, layout, prefix, firstFocus)
	if root {
		o.footer(m, tokens, layout)
	}
}

func (o *actionOpening) footer(m *ui.MenuParts, tokens ui.Reader[*theme.Tokens], layout ui.Reader[*actionLevelLayout]) {
	p := o.popup
	ui.Show(func() bool {
		return p.session.st.ArmedID() != ""
	}, func() {
		item := m.Item().KeepOpen()
		if o.placement != nil {
			o.placement.track(item, rowSlot{action: true, section: -1})
		}
		pressed := trackItemPressed(item)
		snap := ui.NewMemoFunc(func() *entryRenderSnap {
			return &entryRenderSnap{
				entry:        Entry{Label: p.cancelLabel()},
				leadingSlot:  layout.Get().summary.LeadingSlot,
				trailingMode: p.trailing,
			}
		}, nil)
		menuEntryContent(ui.Current(), item, snap, tokens, o.dir, pressed, nil, p.reduced, nil)
		item.OnClick(func() {
			if st := o.actionState(); st != nil {
				st.core.CancelArmed()
				st.bump()
			}
		})
	})

	ui.Show(func() bool { return p.outcome() != "" }, func() {
		ui.Text(p.outcome).Role(ui.RoleStatus).Style(s.Padding(8, 10))
	})
}

func summarizeActionList(actions []ActionItem) menucore.ActionSummary {
	return menucore.SummarizeActions(len(actions), func(i int) (int, bool, bool, bool) {
		a := &actions[i]
		return a.Section, len(a.Children) > 0, a.Icon != nil, a.Reason != ""
	})
}

func objectMenuCommandLayout(c *ui.Context, tok *theme.Tokens, actions []ActionItem, leadingSlot bool, trailingMode TrailingIconMode) (prefixWidth, panelWidth float32) {
	for i := range actions {
		a := &actions[i]
		if !menucore.ValidActionSection(a.Section) {
			continue
		}
		if a.Command != "" {
			prefixWidth = max(prefixWidth, menuCommandWidth(c, tok, a.Command))
		}
	}
	if prefixWidth == 0 {
		return
	}
	var childMarker [1]MenuGroup
	for i := range actions {
		a := &actions[i]
		if !menucore.ValidActionSection(a.Section) {
			continue
		}
		e := Entry{Label: a.Label, Prefix: a.Command, Shortcut: a.Shortcut, TrailingIcon: a.TrailingIcon}
		if len(a.Children) > 0 {
			e.Children = childMarker[:]
		}
		panelWidth = max(panelWidth, menuCommandRowWidth(c, tok, e, prefixWidth, leadingSlot, trailingMode))
		if a.ConfirmLabel != "" {
			e.Label = a.ConfirmLabel
			panelWidth = max(panelWidth, menuCommandRowWidth(c, tok, e, prefixWidth, leadingSlot, trailingMode))
		}
	}
	return
}
