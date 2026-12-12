package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The presentation readers are shared by both entry points for the row's lifetime.
type actionPopup struct {
	session                             *actionSession
	label                               func() string
	dynamicLabel                        bool
	title, detail, cancelLabel, outcome func() string
	headerIcon                          func() *ui.SVG
	maxHeight                           func() float32
	trailing                            func() TrailingIconMode
	reduced                             ui.Reader[bool]
}

func newActionPopup(session *actionSession, o ActionMenuOptions) *actionPopup {
	p := &actionPopup{session: session}
	p.title, _ = readers.Option(o.Title, o.TitleFunc)
	p.detail, _ = readers.Option(o.Detail, o.DetailFunc)
	p.label, p.dynamicLabel = readers.Option(o.TriggerLabel, o.TriggerLabelFunc)
	p.cancelLabel, _ = readers.Option(o.CancelLabel, o.CancelLabelFunc)
	p.outcome, _ = readers.Option(o.Outcome, o.OutcomeFunc)
	p.headerIcon, _ = readers.Option(o.HeaderIcon, o.HeaderIconFunc)
	p.maxHeight, _ = readers.Option(o.MaxHeight, o.MaxHeightFunc)
	p.trailing, _ = readers.Option(o.TrailingIconMode, o.TrailingIconModeFunc)
	p.reduced = mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)
	return p
}

func (p *actionPopup) estimate() ui.Reader[float32] {
	return ui.NewMemo(func() float32 {
		sum := summarizeActionList(p.session.actions())
		st := p.session.state()
		return menucore.ActionMenuEstimatedHeight(
			p.title() != "", p.detail() != "",
			st != nil && st.ArmedID() != "", p.outcome() != "",
			sum.SectionMask, sum.ItemCount, sum.ReasonCount,
		)
	})
}

func (p *actionPopup) mountContext(m *ui.MenuParts, anchor *actionAnchor, dir ui.Reader[ui.Direction]) {
	// A context menu can slide alongside the native pointer location when
	// the target leaves too little vertical space.
	pl := ui.Placement{EdgeMargin: 12}
	height := ui.Current().Size().Peek().Height
	if menucore.ShouldAttachActionMenuAfter(height, toCoreRect(m.Trigger.Bounds()), ui.Untrack(p.maxHeight), p.estimate().Peek()) {
		pl = toUIPlacement(MenuAfter, dir.Peek() == ui.RightToLeft, 0, 12)
	}
	p.mount(m, anchor, dir, pl, nil)
}

// Only a button opening follows placement changes. Its submenus share its
// direction and input guards, but only root items participate in refocusing.
type actionOpening struct {
	popup     *actionPopup
	anchor    *actionAnchor
	dir       ui.Reader[ui.Direction]
	placement *actionPlacement
}

func (p *actionPopup) mount(m *ui.MenuParts, anchor *actionAnchor, dir ui.Reader[ui.Direction], pl ui.Placement, placement *actionPlacement) {
	root := &actionOpening{popup: p, anchor: anchor, dir: dir, placement: placement}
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
	ui.Watch(o.dir.Get, func(next, _ ui.Direction) {
		if panel.Valid() {
			panel.Direction(next)
		}
	})
	tokens := attachHostProbe(panel, false, nil).palette
	panel.MaterialFunc(func() ui.Material { return tokens.Get().FloatingMaterial() })

	p := o.popup
	root := len(prefix) == 0
	c := ui.Current()
	viewport := c.Size()
	clampDX := attachSideClamp(c, panel, 12)
	var hasHeader ui.Reader[bool]
	if root {
		hasHeader = ui.NewMemo(func() bool { return p.title() != "" || p.detail() != "" })
	}
	layout := ui.NewMemo(func() actionLevelLayout {
		list := actions()
		sum := summarizeActionList(list)
		pw, cw := objectMenuCommandLayout(c, tokens.Get(), list, sum.LeadingSlot, p.trailing())
		return actionLevelLayout{summary: sum, prefixWidth: pw, commandWidth: cw}
	})
	panel.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		sz := viewport.Get()
		size := layout.Get()
		floor := menucore.CommandMinPanelWidth(size.prefixWidth, size.summary.LeadingSlot)
		w := menucore.PanelWidthWithFloor(sz.Width, max(float32(280), size.commandWidth), floor, !root || size.summary.HasNested)
		h := menucore.ActionMenuMaxHeight(sz.Height, p.maxHeight())
		clampedW, minW, maxH := menucore.ClampPopupBounds(sz.Width, sz.Height, w, h)
		pad := s.Padding(6)
		if root && hasHeader.Get() {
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
		bindLabelOpt(panel, p.label, p.dynamicLabel)
		menuHeader(tokens, p.title, p.detail, p.headerIcon)
	}
	level := ui.NewMemoFunc(func() actionLevelSnap {
		// A new action or callback need not change any measured width.
		size := layout.Get()
		return buildActionLevel(actions(), p.session.objectID(), prefix, size.summary, size.prefixWidth)
	}, nil)
	o.rows(m, panel, tokens, level, prefix)
	if root {
		o.footer(m, tokens, layout)
	}
}

func (o *actionOpening) footer(m *ui.MenuParts, tokens ui.Reader[*theme.Tokens], layout ui.Reader[actionLevelLayout]) {
	p := o.popup
	isArmed := ui.NewMemo(func() bool {
		st := p.session.state()
		return st != nil && st.ArmedID() != ""
	})
	ui.Show(isArmed, func() {
		item := m.Item().KeepOpen()
		if o.placement != nil {
			o.placement.track(item, actionFocus{section: -1})
		}
		pressed := trackItemPressed(item)
		snap := ui.NewMemoFunc(func() entryRenderSnap {
			return entryRenderSnap{
				entry:        Entry{Label: p.cancelLabel()},
				leadingSlot:  layout.Get().summary.LeadingSlot,
				trailingMode: p.trailing(),
			}
		}, nil)
		menuEntryContent(ui.Current(), item, snap, tokens, o.dir, pressed, p.reduced, nil)
		item.OnClick(func() {
			if st := o.actionState(); st != nil {
				st.core.CancelArmed()
				st.bump()
			}
		})
	})

	hasOutcome := ui.NewMemo(func() bool { return p.outcome() != "" })
	ui.Show(hasOutcome, func() {
		ui.Text(p.outcome).Role(ui.RoleStatus).Style(s.Padding(8, 10))
	})
}

func summarizeActionList(actions []ActionItem) menucore.ActionSummary {
	return menucore.SummarizeActions(actions, func(a *ActionItem) (int, bool, bool, bool) {
		return a.Section, len(a.Children) > 0, a.LeadingIcon != nil || a.Icon != nil, a.Reason != ""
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
