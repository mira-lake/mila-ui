package sidebar

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	disclosureButtonSize        float32 = 24
	disclosureButtonMarginRight float32 = -4
	disclosureButtonMarginLeft  float32 = -2
)

// SidebarNode is caller-owned data for one destination, collapsible tree branch
// or top-level section partition. IDs must be nonempty and unique across the
// sidebar.
//
// A nil Children slice defines a destination leaf, or a command with OnActivate.
// A non-nil Children
// slice (including an empty slice) defines a branch or section header.
//
// Disclosure state belongs to the caller:
//   - If Fixed is true, a branch stays open and cannot be collapsed.
//   - Otherwise, if Open is non-nil, disclosure reads and mutates *Open (useful
//     when projecting filtered views over separate saved disclosure flags).
//   - Otherwise, disclosure reads and mutates Expanded on the retained slice.
//
// Setting Section on a top-level branch renders an elevated chapter header with
// a brand marker bar and group breathing room; nested branches and leaves share
// the exact same single row and progressive-indent pipeline. Badge and Status
// are host-supplied facts, never inferred counts or task outcomes.
type SidebarNode struct {
	ID, Label, Badge, Status string
	Icon                     *ui.SVG
	// IconColor overrides icon ink when nontransparent; danger retains priority.
	// The zero value follows the row's normal theme and selection colors.
	IconColor                s.Color
	IconBadge, TrailingBadge *badge.Item
	Section, Fixed           bool
	// Heading renders only a non-interactive partition label. It skips child
	// rows, icons, badges, status, activation, and trailing slots. If rows
	// precede it, Heading adds a 1-DIP divider. It reduces the next top-level
	// section's top margin from 12 to 2 DIP.
	Heading bool
	// Selectable allows a branch node to also act as a navigable destination
	// via OnSelect. Its chevron and tree arrow keys control disclosure.
	Selectable       bool
	Disabled, Danger bool
	Expanded         bool
	Open             *bool
	Children         []SidebarNode
	// OnActivate turns a leaf into a row-local command instead of a destination.
	// Commands never change selection or activate merely from keyboard focus.
	OnActivate func()
}

// Options separates destinations, disclosure and object actions.
//
// SelectedID highlights the active destination; OnSelect requests navigation
// to its original ID. By default, moving keyboard focus across tree items
// does not navigate, and Enter, Space or pointer click activates a leaf. Setting
// SelectOnFocus also selects enabled leaves when keyboard focus moves within the
// tree (as in catalog or settings sidebars).
//
// Accordion closes sibling collapsible branches when a user opens a branch. It
// does not rewrite host-supplied initial open states or collapse nested branches.
//
// Header and Footer build fixed regions outside the bounded middle scroller.
// Scroll optionally tracks the middle scroller's position. Slots mount once per source.
// Trailing receives the original node ID and the retained row element.
type Options struct {
	// SourceID distinguishes independent navigation sources that reuse row IDs.
	SourceID string
	// TreeGuides draws rectilinear parent/child paths with 40-DIP indentation.
	// It changes presentation only; selection never forces a branch open.
	TreeGuides bool
	// GuideRowHeight sets the height of connected navigation rows and scales
	// the space between groups. Values below 32 keep the default 32 DIP.
	GuideRowHeight float32
	// GuideGroupGap overrides the space before each following top-level row
	// with TreeGuides. A positive finite value is in DIP. Other values use
	// the row-height default. Expanded groups keep their trailing space.
	GuideGroupGap float32
	// AnimateChanges enables finite native row and disclosure transitions.
	// Exiting content is inert; ReduceMotion or system preferences make changes immediate.
	AnimateChanges bool
	// ReduceMotion disables animated row, guide, and disclosure transitions,
	// converging with the system ReduceMotion preference.
	ReduceMotion bool
	// NeutralSelection uses normal foreground ink for the selected title and
	// icon, retaining selected weight, native semantics and focus treatment.
	NeutralSelection bool
	// SeparateBranchDisclosure sends each selectable branch activation to
	// OnSelect, including the current branch. Only its chevron and tree
	// arrow keys change disclosure.
	SeparateBranchDisclosure bool
	// HideDisclosure omits the chevron while preserving the configured
	// row activation and native tree keyboard navigation. The trailing slot
	// remains available.
	HideDisclosure      bool
	Label, SelectedID   string
	Disabled, Accordion bool
	SelectOnFocus       bool
	// RevealSelected scrolls only the sidebar's own scroller to keep the
	// selected destination row comfortably visible when SelectedID changes,
	// when RevealEpoch advances, or when the sidebar mounts with an off-screen
	// selection. Rows already inside the viewport stay still, ancestor scroll
	// containers are never moved, and manual scrolling immediately takes
	// precedence.
	RevealSelected bool
	// RevealEpoch lets a host request a fresh reveal for the current SelectedID
	// (for example when a route transition keeps the same SelectedID) without
	// disturbing manual scrolling on ordinary redraws.
	RevealEpoch uint64
	// ContentPadding insets the scrollable tree (top, right, bottom, left) inside
	// the full-bleed scroll pane so the right-edge scrollbar never overlaps rows.
	// Leave zero for the default inset. TreeGuides keeps at least 10 DIP at
	// the leading edge for group markers.
	ContentPadding [4]float32
	Scroll         *ui.ScrollState
	OnSelect       func(string)
	// OnToggle reports user-initiated branch disclosure changes from clicks,
	// disclosure chevrons, or tree arrow keys.
	OnToggle       func(id string, open bool)
	Header, Footer func()
	Trailing       func(string, ui.Element)
}

func sidebarNodeOpen(n *SidebarNode) *bool {
	if n.Open != nil {
		return n.Open
	}
	return &n.Expanded
}

func (n *SidebarNode) isDestination() bool {
	if n.Heading {
		return false
	}
	if n.Children != nil {
		return n.Selectable
	}
	return n.OnActivate == nil
}

// Sidebar mounts a bounded navigation tree. Use SidebarFunc when the host
// replaces nodes or changes options while the tree is mounted.
func Sidebar(nodes []SidebarNode, o Options) ui.Element {
	return SidebarFunc(func() ([]SidebarNode, Options) { return nodes, o })
}

type navSnapshot struct {
	nodes []SidebarNode
	o     Options
}

type navItem struct {
	siblings                                            []SidebarNode
	index, depth, parent                                int
	indent, top, bottom                                 float32
	leafIcon, disabled, selected, active, open, section bool
	guide                                               int
}

func (i navItem) node() *SidebarNode { return &i.siblings[i.index] }

type navProjection struct {
	o        Options
	ids      []string
	items    map[string]navItem
	guides   []guideRow
	children []int
}

func projectNavigation(src navSnapshot) *navProjection {
	o := src.o
	p := &navProjection{o: o, items: make(map[string]navItem)}
	seen := map[string]bool{}
	// Traverse closed branches for the selected path, without mounting them.
	var walk func([]SidebarNode, int, int, float32, bool, bool, int) bool
	walk = func(nodes []SidebarNode, depth, parent int, indent float32, disabled, visible bool, parentGuide int) bool {
		if depth >= 256 {
			return false
		}
		leafIcon := !o.TreeGuides && sidebarHasLeafIcon(nodes)
		afterHeading, found := false, false
		for i := range nodes {
			n := &nodes[i]
			if seen[n.ID] {
				continue
			}
			seen[n.ID] = true
			branch := n.Children != nil && !n.Heading
			item := navItem{siblings: nodes, index: i, depth: depth, parent: parent, indent: indent, leafIcon: leafIcon, disabled: disabled || n.Disabled, selected: n.ID == o.SelectedID && n.isDestination(), open: branch && (n.Fixed || *sidebarNodeOpen(n)), section: branch && n.Section && depth == 0, guide: -1}
			above := len(p.ids) > 0
			pos := len(p.ids)
			if visible {
				p.ids = append(p.ids, n.ID)
				switch {
				case n.Heading:
					item.top = 4
					if above {
						item.top = 12
					}
					item.bottom = 2
				case depth == 0 && above && o.TreeGuides:
					if gap := o.GuideGroupGap; gap > 0 && gap <= math.MaxFloat32 {
						item.top = gap
					} else {
						item.top = connectedTopGroupMargin(max(guideRowBaseHeight, o.GuideRowHeight))
					}
				case item.section && above:
					item.top = 12
					if afterHeading {
						item.top = 2
					}
					item.bottom = 2
				case branch && n.Section && above && !o.TreeGuides:
					item.top = 8
				}
				if depth > 0 && o.TreeGuides && i == 0 {
					item.top += 6
				}
				afterHeading = n.Heading
				if o.TreeGuides && !n.Heading {
					item.guide = len(p.guides)
					g := guideRow{id: n.ID, depth: depth, trunkInset: guideTrunkTextInset, group: branch && depth == 0}
					if n.Icon != nil {
						g.trunkInset = guideTrunkIconInset
						if item.section {
							g.trunkInset += sectionMarkWidth + connectedRowGap
						}
					}
					g.childStart = len(p.children)
					g.childEnd = g.childStart
					if item.open {
						p.children = append(p.children, make([]int, len(n.Children))...)
					}
					p.guides = append(p.guides, g)
				}
			}
			if branch && (item.open && visible || o.SelectedID != "") {
				nextIndent := indent + connectedIndent
				if !o.TreeGuides {
					nextIndent = plainSidebarChildIndent(n, indent, item.section)
				}
				item.active = walk(n.Children, depth+1, pos, nextIndent, item.disabled, visible && item.open, item.guide)
				if visible && item.open && o.TreeGuides && len(p.ids) > pos+1 {
					last := p.ids[len(p.ids)-1]
					tail := p.items[last]
					tail.bottom += 6
					p.items[last] = tail
				}
			}
			found = found || item.selected || item.active
			if visible {
				p.items[n.ID] = item
				if item.guide >= 0 {
					g := &p.guides[item.guide]
					g.current = item.selected || item.active
					if parentGuide >= 0 && (branch || n.OnActivate == nil) {
						par := &p.guides[parentGuide]
						p.children[par.childEnd] = item.guide
						par.childEnd++
						if g.current {
							par.target = guideTarget{n.ID, float32(par.childEnd - par.childStart)}
						}
					}
				}
			}
		}
		return found
	}
	walk(src.nodes, 0, -1, 0, o.Disabled, true, -1)
	return p
}

type navView struct {
	source   *ui.Memo[*navSnapshot]
	model    *ui.Memo[*navProjection]
	changed  *ui.Signal[struct{}]
	rows     map[string]*navRow
	disabled func() bool
	reduced  ui.Reader[bool]
	tokens   ui.Reader[*theme.Tokens]
	tree     ui.Element
}

type navRow struct {
	el                   ui.Element
	trunk, elbow, marker *ui.Animated
}

type paneKey struct {
	source string
	scroll *ui.ScrollState
}

// SidebarFunc follows signals read by source. Keep node IDs unique within
// SourceID. Publish edits to retained slices through a signal read by source.
// Header, Footer and Trailing are mount callbacks and may bind their own data.
func SidebarFunc(source func() ([]SidebarNode, Options)) ui.Element {
	src := ui.NewMemo(func() *navSnapshot { nodes, o := source(); return &navSnapshot{nodes, o} })
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip))
	root.Children(func() {
		mount.Keyed(func() paneKey { o := src.Get().o; return paneKey{o.SourceID, o.Scroll} }, func(key paneKey) {
			changed := ui.NewSignal(struct{}{}).OwnedWrite()
			v := &navView{source: src, changed: changed, rows: make(map[string]*navRow)}
			v.model = ui.NewMemo(func() *navProjection { changed.Get(); return projectNavigation(*src.Get()) })
			v.reduced = motion.Reduced(func() bool { return src.Get().o.ReduceMotion })
			inner := ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0)).Disabled(func() bool { return src.Get().o.Disabled })
			probe := paintutil.NewHostProbe(false, nil, nil)
			probe.Attach(inner)
			v.disabled, v.tokens = probe.IsDisabledSync, probe.Tokens()
			inner.Children(func() {
				ui.Show(func() bool { return src.Get().o.Header != nil }, func() { paneSlot(src.Peek().o.Header) })
				scroll := key.scroll
				if scroll == nil {
					scroll = ui.NewScrollState()
				}
				c := ui.Current()
				scroller := ui.ScrollView().Role(ui.RoleTree).Label(func() string { return src.Get().o.Label }).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Dynamic(func() s.Attr {
					o := src.Get().o
					pad := o.ContentPadding
					if pad == ([4]float32{}) {
						pad = [4]float32{theme.SpaceControl, theme.SpaceControl, theme.SpaceControl, theme.SpaceControl}
						if o.TreeGuides {
							pad = [4]float32{20, 16, 20, 16}
						}
					}
					if o.TreeGuides {
						lead := 3
						if c.Direction() == ui.RightToLeft {
							lead = 1
						}
						pad[lead] = max(guideLeadingPadding, pad[lead])
					}
					return s.Padding(pad[0], pad[1], pad[2], pad[3])
				})).ScrollbarInsets(s.Pad(4, 0, 4, 0)).TrackScroll(scroll)
				scroller.Children(func() {
					v.tree = ui.Column().FocusGroup(ui.Vertical).Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Gap(func() float32 {
						if src.Get().o.TreeGuides {
							return 0
						}
						return 2
					}))
					v.tree.Children(func() {
						ui.For(func() []string { return v.model.Get().ids }, func(id string) string { return id }, func(id string) {
							type shape struct{ heading, disclosure bool }
							mount.Keyed(func() shape {
								it, ok := v.model.Get().items[id]
								if !ok {
									return shape{}
								}
								n := it.node()
								return shape{n.Heading, n.Children != nil && !n.Fixed}
							}, func(shape) {
								if _, ok := v.model.Peek().items[id]; ok {
									v.mount(id)
								}
							})
						})
					})
					v.drawGuides()
					v.bindReveal(scroller, scroll)
				})
				ui.Show(func() bool { return src.Get().o.Footer != nil }, func() { paneSlot(src.Peek().o.Footer) })
			})
		})
	})
	return root
}

func paneSlot(build func()) {
	if build != nil {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true)).Children(build)
	}
}

func (v *navView) toggle(item navItem, open bool) {
	o := v.source.Peek().o
	setSidebarOpen(item.siblings, item.index, open, o.Accordion, o.OnToggle)
	v.changed.Notify()
}

func (v *navView) activate(id string, disclosure bool) {
	p := v.model.Peek()
	it, ok := p.items[id]
	if !ok || it.disabled || v.disabled() {
		return
	}
	n := it.node()
	branch := n.Children != nil
	collapsible := branch && !n.Fixed
	switch {
	case !branch && n.OnActivate != nil:
		n.OnActivate()
		return
	case disclosure:
		if collapsible {
			v.toggle(it, !it.open)
		}
		return
	case branch && n.Selectable && p.o.SeparateBranchDisclosure:
	case collapsible && (!n.Selectable || it.selected):
		v.toggle(it, !it.open)
		return
	case branch && !n.Selectable || it.selected:
		return
	case collapsible && !it.open:
		v.toggle(it, true)
	}
	if p.o.OnSelect != nil && v.source.Peek().o.SourceID == p.o.SourceID {
		p.o.OnSelect(id)
	}
}

func (v *navView) navigate(id string, k ui.KeyEvent) bool {
	if k.Mods != 0 || v.disabled() {
		return false
	}
	p := v.model.Peek()
	it, ok := p.items[id]
	if !ok || it.disabled {
		return false
	}
	pos := 0
	for pos < len(p.ids) && p.ids[pos] != id {
		pos++
	}
	step := 1
	back, forth := ui.KeyLeft, ui.KeyRight
	if ui.Current().Direction() == ui.RightToLeft {
		back, forth = forth, back
	}
	switch k.Key {
	case ui.KeyHome:
		pos = 0
	case ui.KeyEnd:
		pos = len(p.ids) - 1
		step = -1
	case ui.KeyDown:
		pos++
	case ui.KeyUp:
		pos--
		step = -1
	case back:
		if it.open && !it.node().Fixed {
			v.toggle(it, false)
			return true
		}
		pos = it.parent
	case forth:
		if it.node().Children == nil {
			return true
		}
		if !it.open {
			v.toggle(it, true)
			return true
		}
		pos++
	default:
		return false
	}
	for ; pos >= 0 && pos < len(p.ids); pos += step {
		key := p.ids[pos]
		next := p.items[key]
		if k.Key == forth && next.depth <= it.depth {
			return true
		}
		if next.disabled || next.node().Heading {
			continue
		}
		if row := v.rows[key]; row != nil {
			row.el.Focus()
			if key != id && p.o.SelectOnFocus && next.node().Children == nil && next.node().isDestination() && !next.selected && p.o.OnSelect != nil && row.el.Focused() {
				p.o.OnSelect(key)
			}
		}
		break
	}
	return true
}

func (v *navView) mount(id string) {
	initial := v.model.Peek().items[id]
	item := func() navItem {
		it, ok := v.model.Get().items[id]
		if !ok {
			return navItem{siblings: []SidebarNode{{ID: id}}, disabled: true, guide: -1}
		}
		return it
	}
	opts := func() Options { return v.source.Get().o }
	margins := s.Dynamic(func() s.Attr { it := item(); return s.Margin(it.top, 0, it.bottom, 0) })
	if initial.node().Heading {
		// Keep partition labels as direct text rows. A nested container
		// would defer layout of offscreen labels until accessibility reads them.
		withDivider := func() bool { return item().top == 12 }
		ui.Show(withDivider, func() {
			divider.Divider(divider.Options{Hairline: true, Decorative: true}).Style(s.Dynamic(func() s.Attr {
				gap := float32(8)
				if !opts().TreeGuides {
					gap -= 2 // the list already spaces adjacent rows
				}
				return s.Margin(item().top, 12, gap, 12)
			}))
		})
		ui.Text(func() string { return item().node().Label }).Style(
			s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Dynamic(func() s.Attr {
				it := item()
				if withDivider() {
					return s.Margin(0, 0, it.bottom, 0)
				}
				return s.Margin(it.top, 0, it.bottom, 0)
			}),
			paintutil.CaptionSize(v.tokens), s.FontWeight(600),
			paintutil.TertiaryText(v.tokens), s.Padding(2, 12), s.SingleLine(true), s.Ellipsis("…"))
		return
	}
	// Animate the sibling that moves in the list. The disclosure row stays
	// at the same position inside its tree even when the group moves.
	layout := s.Of(margins, rowMotion(func() bool { return opts().AnimateChanges && !v.reduced.Get() }))
	if initial.node().Children != nil && !initial.node().Fixed {
		// Let the native disclosure own the expandable accessibility action.
		// Its descendants remain siblings in the keyed projection, so changing
		// disclosure policy never detaches a focused destination.
		open := ui.NewSet[string]()
		ui.Watch(func() bool { return item().open }, func(on, _ bool) { open.Set(id, on) })
		ui.Watch(func() bool { return open.Has(id) }, func(on, _ bool) {
			it, ok := v.model.Peek().items[id]
			if !ok || it.open == on {
				return
			}
			if it.disabled || v.disabled() {
				open.Set(id, it.open)
				return
			}
			v.toggle(it, on)
		})
		tree := ui.TreeBase([]string{id}, func(key string) string { return key }, func(string) []string { return []string{} }, func(_ string, r ui.TreeRow) {
			row := r.Element().Focusable().FocusRing(false).DimDisabled(false).Style(s.Direction(s.Horizontal))
			v.mountRow(id, row, item, opts, s.Attr{})
		})
		tree.Expanded(open)
		tree.Element.Role(ui.RoleGroup).TabStop(false).Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), layout, s.Height(func() float32 {
			if o := opts(); o.TreeGuides {
				return max(guideRowBaseHeight, o.GuideRowHeight)
			}
			return 34
		}))
		return
	}
	row := ui.ButtonBase().Role(ui.RoleTreeItem).Key(id).FocusRing(false).DimDisabled(false)
	v.mountRow(id, row, item, opts, layout)
}

func (v *navView) mountRow(id string, row ui.Element, item func() navItem, opts func() Options, layout s.Attr) {
	r := &navRow{el: row}
	v.rows[id] = r
	ui.OnCleanup(func() {
		if v.rows[id] == r {
			delete(v.rows, id)
		}
	})
	row.Checked(func() bool { return item().selected }).Disabled(func() bool { return item().disabled })
	ui.Watch(func() int { return item().depth + 1 }, func(level, _ int) { row.Level(level) })
	hover, press := ui.NewSignal(false).OwnedWrite(), ui.NewSignal(false).OwnedWrite()
	row.OnHover(hover.Set).OnPress(press.Set)
	row.OnKey(func(k ui.KeyEvent) bool { return v.navigate(id, k) })
	guardClick(row, func() { v.activate(id, false) })
	row.Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Start), layout, s.Dynamic(func() s.Attr {
		it, o, t := item(), opts(), v.tokens.Get()
		h, pad, start, gap := float32(34), float32(12), 12+it.indent, float32(navrow.Gap)
		if o.TreeGuides {
			h = max(guideRowBaseHeight, o.GuideRowHeight)
			pad = 16
			start = it.indent
			gap = connectedRowGap
		}
		if it.node().OnActivate != nil && it.node().Children == nil {
			h = 32
		}
		return s.Of(s.Height(h), s.Padding(0, pad), s.PaddingStart(start), s.Gap(gap), s.Radius(t.Radius.Control), s.Background(s.Transparent))
	}))
	v.paintRow(r, item, hover, press)
	row.Children(func() {
		ui.Dynamic(func() {
			it, o, t := item(), opts(), *v.tokens.Get()
			n := it.node()
			renderSidebarRowLeading(n, it.depth, it.section, n.Children != nil, it.open, it.selected, it.active, hover.Get(), it.disabled, t.Traits.StrokeElevation, it.leafIcon, o, t, navrow.Fill(t, it.selected, hover.Get(), press.Get()))
		})
		typography := func() (float32, int, s.Color) {
			it, o, t := item(), opts(), *v.tokens.Get()
			n := it.node()
			return resolveSidebarRowTypography(n, it.depth, it.section, n.Children != nil, n.OnActivate != nil, it.selected, it.active, hover.Get(), it.disabled, t.Traits.StrokeElevation, o, t)
		}
		title := ui.Text(func() string { return item().node().Label }).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.Dynamic(func() s.Attr {
			size, weight, col := typography()
			return s.Of(s.FontSize(size), s.FontWeight(s.Weight(weight)), s.TextColor(col))
		}))
		size := title.Size()
		row.Tooltip(func() string {
			label := item().node().Label
			fs, fw, _ := typography()
			if size.Get().Width < ui.ShapeText(label, s.Of(s.Font(v.tokens.Get().Typography.UIFont), s.FontSize(fs), s.FontWeight(s.Weight(fw))), 0).Width {
				return label
			}
			return ""
		})
		ui.Dynamic(func() {
			it, t := item(), v.tokens.Get()
			renderNavigationBadges(it.node(), t, it.selected, it.disabled, t.Traits.StrokeElevation)
		})
		// A trailing slot can supply a richer accessible name. Bind the
		// default again when that slot leaves the retained row.
		ui.Show(func() bool { return opts().Trailing != nil }, func() {
			row.Label(func() string {
				n := item().node()
				if label := sidebarRowAccessibleLabel(n); label != "" {
					return label
				}
				return n.Label
			})
			v.source.Peek().o.Trailing(id, row)
		}, func() {
			row.Label(func() string { return sidebarRowAccessibleLabel(item().node()) })
		})
		ui.Show(func() bool { n := item().node(); return n.Children != nil && !n.Fixed && !opts().HideDisclosure }, func() {
			icon := func() {
				chevron(func() bool { return item().open }, v.reduced, theme.IconSmall, func() s.Color {
					it, t := item(), v.tokens.Get()
					if it.disabled {
						return t.Disabled.Icon
					}
					if it.section || hover.Get() || row.FocusVisible() {
						return t.Text.Secondary
					}
					return t.Text.Muted
				})
			}
			ui.Show(func() bool { return item().node().Selectable }, func() {
				b := ui.Box().Style(s.Width(disclosureButtonSize), s.Height(disclosureButtonSize), s.Margin(0, disclosureButtonMarginRight, 0, disclosureButtonMarginLeft), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true)
				guardClick(b, func() { v.activate(id, true) })
				b.Children(icon)
			}, icon)
		})
	})
	v.animateGuides(r, item)
}

func sidebarRowAccessibleLabel(n *SidebarNode) string {
	iconSummary := ""
	if n.IconBadge != nil {
		iconSummary = badge.AccessibleSummary(*n.IconBadge)
	}
	trailSummary := ""
	if n.TrailingBadge != nil {
		trailSummary = badge.AccessibleSummary(*n.TrailingBadge)
	}
	if iconSummary == "" && trailSummary == "" && n.Badge == "" && n.Status == "" {
		return ""
	}
	label := n.Label
	if iconSummary != "" && iconSummary != n.Badge {
		label += " · " + iconSummary
	}
	if trailSummary != "" && trailSummary != iconSummary && trailSummary != n.Badge {
		label += " · " + trailSummary
	}
	if n.Badge != "" {
		label += " · " + n.Badge
	}
	if n.Status != "" {
		label += " · " + n.Status
	}
	return label
}

func renderSidebarRowLeading(
	n *SidebarNode,
	depth int,
	topSection, branch, expanded, selected, activeBranch, hovered, rowDisabled, black, siblingHasLeafIcon bool,
	o Options,
	tok theme.Tokens,
	rowFill s.Color,
) {

	if topSection {
		activeSection := !n.Fixed && expanded && (selected || activeBranch || o.SelectedID == "")
		barColor := tok.Text.Muted
		if activeSection {
			barColor = tok.Brand.Primary
		}
		height := float32(14)
		barRadius := float32(1.5)
		if black && selected && !o.TreeGuides {
			barColor, height, barRadius = tok.Selection.Mark, 18, 0
		}
		if rowDisabled {
			barColor = tok.Disabled.Icon
		}
		ui.Box().Style(s.Width(sectionMarkWidth), s.Height(height), s.Radius(barRadius), s.NoShrink(true), s.Background(barColor)).AccessHidden(true)
	}

	if n.Icon != nil {
		iconColor := tok.Text.Muted
		switch {
		case n.Danger:
			iconColor = tok.Action.DangerText
		case selected:
			iconColor = tok.Selection.Mark
			if o.NeutralSelection {
				iconColor = tok.Text.Primary
			}
		case topSection || activeBranch || hovered:
			iconColor = tok.Text.Primary
		case branch || depth == 0:
			iconColor = tok.Text.Secondary
		}
		if n.IconColor.IsSet() && !n.Danger {
			iconColor = n.IconColor
		}
		if rowDisabled {
			iconColor = tok.Disabled.Icon
		}
		if n.IconBadge != nil {
			bo := *n.IconBadge
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			if !bo.CutoutColor.IsSet() && !bo.NoCutout {
				bo.CutoutColor = theme.Composite(rowFill, tok.Surface.Canvas)
			}

			badge.BadgeBox(bo.Count, sidebarBadgeOptions(bo), func() {
				ui.Icon(n.Icon).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.NoShrink(true), s.TextColor(iconColor)).AccessHidden(true)
			}).Disabled(rowDisabled)
		} else {
			ui.Icon(n.Icon).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.NoShrink(true), s.TextColor(iconColor)).AccessHidden(true)
		}
	} else if !branch && (o.TreeGuides || siblingHasLeafIcon) {
		ui.Box().Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.NoShrink(true)).AccessHidden(true)
	}
}

func resolveSidebarRowTypography(
	n *SidebarNode,
	depth int,
	topSection, branch, command, selected, activeBranch, hovered, rowDisabled, black bool,
	o Options,
	tok theme.Tokens,
) (fontSize float32, fontWeight int, textColor s.Color) {
	fontSize = float32(tok.Typography.Body)
	fontWeight = 400
	textColor = tok.Text.Muted
	if o.TreeGuides {
		textColor = tok.Text.Secondary
	}
	switch {
	case topSection:
		fontWeight = 600
		textColor = tok.Text.Primary
		if n.Fixed {
			textColor = tok.Text.Muted
		}
	case selected:
		fontWeight = 500
		textColor = tok.Action.InlineText
		if o.NeutralSelection || black {
			textColor = tok.Selection.Text
		}
	case branch:
		fontWeight = 500
		textColor = tok.Text.Secondary
		if n.Fixed {
			textColor = tok.Text.Muted
		} else if activeBranch || hovered {
			textColor = tok.Text.Primary
		}
	case depth == 0:
		textColor = tok.Text.Secondary
		if hovered {
			textColor = tok.Text.Primary
		}
	default:
		if hovered {
			textColor = tok.Text.Primary
		}
	}
	if o.TreeGuides && branch && depth == 0 {
		fontSize, fontWeight = tok.Typography.Subheading-1, 600
		textColor = tok.Text.Primary
	}
	if o.TreeGuides && hovered && !selected {
		textColor = tok.Text.Primary
	}
	if n.Danger {
		textColor = tok.Action.DangerText
	}
	if rowDisabled {
		textColor = tok.Disabled.Text
	}
	if command {
		fontSize = tok.Typography.Caption
	}
	return fontSize, fontWeight, textColor
}

func sidebarHasLeafIcon(nodes []SidebarNode) bool {
	for i := range nodes {
		if n := &nodes[i]; n.Children == nil && n.Icon != nil {
			return true
		}
	}
	return false
}

func plainSidebarChildIndent(n *SidebarNode, indent float32, topSection bool) float32 {
	titleStart := indent
	if topSection {
		titleStart += sectionMarkWidth + navrow.Gap
	}
	if n.Icon != nil {
		titleStart += theme.IconDefault + navrow.Gap
	}
	childLeafIcon := sidebarHasLeafIcon(n.Children)
	for i := range n.Children {
		child := &n.Children[i]
		if child.Icon == nil && (child.Children != nil || !childLeafIcon) {
			return max(indent+14, titleStart+12)
		}
	}
	return max(indent+14, titleStart)
}

func setSidebarOpen(nodes []SidebarNode, index int, open, accordion bool, onToggle func(string, bool)) {
	ptr := sidebarNodeOpen(&nodes[index])
	changed := *ptr != open
	*ptr = open
	var closedPeers []string
	if open && accordion {
		for i := range nodes {
			peer := &nodes[i]
			if i == index || peer.Children == nil || peer.Fixed {
				continue
			}
			peerOpen := sidebarNodeOpen(peer)
			if *peerOpen {
				*peerOpen = false
				if onToggle != nil {
					closedPeers = append(closedPeers, peer.ID)
				}
			}
		}
	}
	// Dispatch after every disclosure pointer settles so callbacks observe the
	// final Accordion state consistently across pointer and keyboard paths.
	if onToggle == nil {
		return
	}
	if changed {
		onToggle(nodes[index].ID, open)
	}
	for _, peerID := range closedPeers {
		onToggle(peerID, false)
	}
}
