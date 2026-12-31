package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
	measure                             menuMeasure
	session                             *actionSession
	label                               prop.Text
	title, detail, cancelLabel, outcome func() string
	headerIcon                          func() *ui.SVG
	maxHeight                           float32
	trailing                            TrailingIconMode
	reduced                             ui.Reader[bool]
}

func newActionPopup(session *actionSession, o ActionMenuOptions) *actionPopup {
	c := ui.Current()
	localized := func(label prop.Text, key string) prop.Text {
		return func() string {
			if s := prop.ReadText(label); s != "" {
				return s
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
		}
	}
	p := &actionPopup{
		measure:     menuMeasure{ctx: c},
		session:     session,
		label:       localized(o.TriggerLabel, "menuMoreActions"),
		title:       func() string { return prop.ReadText(o.Title) },
		detail:      func() string { return prop.ReadText(o.Detail) },
		cancelLabel: localized(o.CancelLabel, "menuCancel"),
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
	return p
}

// Measure wrapping against the live theme of the invoking anchor. Button
// and context target can belong to different themed subtrees.
func (p *actionPopup) estimate(tokens ui.Reader[*theme.Tokens]) ui.Reader[float32] {
	viewport := ui.Current().Size()
	return ui.NewMemo(func() float32 {
		list := p.session.openActions()
		sum := summarizeActionList(list)
		height := menucore.ActionMenuEstimatedHeight(
			p.title() != "", p.detail() != "",
			p.session.observe().ArmedID() != "", p.outcome() != "",
			sum.SectionMask, sum.ItemCount, sum.ReasonCount,
		)
		if sum.ReasonCount == 0 {
			return height
		}
		return height + p.reasonWrapHeight(tokens.Get(), viewport.Get().Width, list, sum)
	})
}

func (p *actionPopup) mountContext(m *ui.MenuParts, anchorTarget ui.Element, anchor *actionAnchor, dir ui.Reader[ui.Direction], tokens ui.Reader[*theme.Tokens], focusFirst bool) {
	watchActionPlacement(anchorTarget, ui.Current().Size(), dir, p.maxHeight, p.estimate(tokens), func(pl ui.Placement, placement *actionPlacement) {
		pl.Offset = 0
		p.mount(m, anchor, dir, pl, placement, focusFirst)
	})
}

type actionOpening struct {
	press      entryPress
	rootPanel  ui.Element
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
		placement.panel = panel
		root.rootPanel = panel
		root.press.drag = anchor.drag
		root.panel(m, panel, nil, p.session.openActions, nil, pl.Side)
	}, pl)
}

type actionLevelLayout struct {
	summary                   menucore.ActionSummary
	prefixWidth, commandWidth float32
}

func (size *actionLevelLayout) width(viewportWidth float32, root bool) float32 {
	floor := menucore.CommandMinPanelWidth(size.prefixWidth, size.summary.LeadingSlot)
	return menucore.PanelWidthWithFloor(viewportWidth, max(float32(280), size.commandWidth), floor, !root || size.summary.HasNested)
}

// The base estimate includes one line per reason. Count extra lines at
// the width left after the leading slot and trailing controls.
func (p *actionPopup) reasonWrapHeight(tok *theme.Tokens, viewportWidth float32, list []ActionItem, sum menucore.ActionSummary) float32 {
	size := actionLevelLayout{summary: sum}
	size.prefixWidth, size.commandWidth = objectMenuCommandLayout(&p.measure, tok, list, sum.LeadingSlot, p.trailing)
	width := size.width(viewportWidth, true)
	caption := s.Of(s.Font(tok.Typography.UIFont), s.FontSize(tok.Typography.Caption), s.FontWeight(s.Regular), s.LineHeight(1.5))
	var extra float32
	for i := range list {
		a := &list[i]
		if a.Reason == "" || !menucore.ValidActionSection(a.Section) {
			continue
		}
		var hint float32
		if a.Shortcut != nil {
			hint = measureTextIn(&p.measure, a.Shortcut.Hint, tok.Typography.UIFont, tok.Typography.Caption, s.Regular, "")
		}
		occupied := menucore.CommandRowWidth(menucore.RowWidthInput{
			LeadingSlot:       sum.LeadingSlot,
			HasChildren:       len(a.Children) > 0,
			HasShortcut:       hint > 0,
			MeasuredShortcutW: hint,
			HasTrailingIcon:   a.TrailingIcon != nil,
			TrailingMode:      toCoreTrailingMode(p.trailing),
		})
		layout := p.measure.ctx.ShapeText(a.Reason, caption, max(1, width-occupied))
		if lines := len(layout.Lines); lines > 1 {
			extra += layout.Height * float32(lines-1) / float32(lines)
		}
	}
	return extra
}

func (o *actionOpening) panel(m *ui.MenuParts, panel ui.Element, parent *kbRevealGuard, actions func() []ActionItem, prefix []menucore.ActionStep, side ui.Side) {
	panel.Direction(o.dir.Peek())
	readers.WatchInt(func() int { return int(o.dir.Get()) }, func(raw, _ int) {
		if panel.Valid() {
			panel.Direction(ui.Direction(raw))
		}
	})
	tokens := paintutil.ObserveTheme(panel)
	panel.MaterialFunc(func() ui.Material { return tokens.Get().FloatingMaterial() })

	p := o.popup
	root := parent == nil
	c := ui.Current()
	viewport := c.Size()
	var subDir ui.Reader[ui.Direction]
	if !root {
		subDir = o.dir
	}
	clampDX := attachSideClamp(c, panel, 12, m.Trigger, subDir, 4)
	layout := ui.NewMemoFunc(func() *actionLevelLayout {
		list := actions()
		sum := summarizeActionList(list)
		pw, cw := objectMenuCommandLayout(&p.measure, tokens.Get(), list, sum.LeadingSlot, p.trailing)
		return &actionLevelLayout{summary: sum, prefixWidth: pw, commandWidth: cw}
	}, func(a, b *actionLevelLayout) bool {
		return *a == *b
	})
	panel.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		sz := viewport.Get()
		size := layout.Get()
		w := size.width(sz.Width, root)
		h := menucore.ActionMenuMaxHeight(sz.Height, p.maxHeight)
		clampedW, minW, maxH := menucore.ClampPopupBounds(sz.Width, sz.Height, w, h)
		pad := s.Padding(6)
		overflow := s.Scroll
		if root {
			pad = menuPanelPadding(p.title() != "" || p.detail() != "")
			overflow = s.Clip
		}
		attrs := []s.Attr{tok.FloatingStyle(), pad, s.Overflow(overflow), s.MaxHeight(maxH)}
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
			} else if o.anchor.byKey == nil && (side == ui.SideRight || side == ui.SideLeft) {
				dx = overlay.SideClampShift(sz.Width, 12, 4, clampedW, m.Trigger.Bounds(), side)
			}
		}
		if dx != 0 {
			attrs = append(attrs, s.X(dx))
		}
		return s.Of(attrs...)
	}))

	if root {
		o.anchor.escape.Panel(panel)
		bindPropLabel(panel, p.label)
		ui.Column().Style(s.Padding(0, 6), s.NoShrink(true)).Children(func() {
			menuHeader(tokens, p.title, p.detail, p.headerIcon)
		})
	}
	holdHub := &menuHoldPanelHub{}
	panel.OnKey(func(ev ui.KeyEvent) bool { return holdHub.onKey(ev) })
	panel.OnPressOutside(func() { holdHub.onPressOutside() })
	mount.ObserveInput(panel, func(ev ui.InputEvent) { holdHub.onObserve(ev) })
	var firstFocus *initialMenuFocus
	if root && o.focusFirst {
		firstFocus = startMenuFocus(panel)
	}
	if !root {
		o.press.drag.ChildPanel(panel)
	}
	guard := attachKBRevealGuard(panel, parent, m)
	rows := func() {
		o.rows(m, panel, guard, holdHub, tokens, actions, layout, prefix, firstFocus)
		if root {
			o.footer(m, guard, tokens, layout)
		}
	}
	if root {
		// Keep the scrollbar aligned with the inset rows.
		menuRowsViewport().ScrollbarInsets(s.Pad(0, 6)).Children(rows)
	} else {
		rows()
	}
}

func (o *actionOpening) footer(m *ui.MenuParts, guard *kbRevealGuard, tokens ui.Reader[*theme.Tokens], layout ui.Reader[*actionLevelLayout]) {
	p := o.popup
	ui.Show(func() bool {
		return p.session.observe().ArmedID() != ""
	}, func() {
		item := m.Item().KeepOpen()
		guard.watchItem(item, nil)
		if o.placement != nil {
			o.placement.track(item, rowSlot{action: true, section: -1})
		}
		pressed := ui.NewSignal(false).OwnedWrite()
		snap := ui.NewMemoFunc(func() *entryRenderSnap {
			return &entryRenderSnap{
				entry:        Entry{Label: p.cancelLabel()},
				leadingSlot:  layout.Get().summary.LeadingSlot,
				trailingMode: p.trailing,
			}
		}, nil)
		menuEntryContent(ui.Current(), item, snap, tokens, o.dir, pressed, nil, p.reduced, nil)
		o.press.bind(item, pressed, nil, func() {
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

func objectMenuCommandLayout(c *menuMeasure, tok *theme.Tokens, actions []ActionItem, leadingSlot bool, trailingMode TrailingIconMode) (prefixWidth, panelWidth float32) {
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
