package sidebar

import (
	"math"
	"reflect"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	disclosureButtonSize        float32 = 24
	disclosureButtonMarginRight float32 = -4
	disclosureButtonMarginLeft  float32 = -2
)

// State retains per-instance command state for one mounted [Sidebar].
// A zero State is safe to use; callers may pass nil when explicit reveal
// commands are unnecessary.
type State struct {
	revealSeq   uint64
	consumedSeq uint64
	sig         *ui.Signal[uint64]
}

func (st *State) ensureSig() *ui.Signal[uint64] {
	if st.sig == nil {
		st.sig = ui.NewSignal(st.revealSeq)
	}
	return st.sig
}

// RevealSelected scrolls the sidebar's own scroller to bring the currently
// selected destination row comfortably into view once, independent of
// Options.RevealSelected. Requests issued before mount are consumed once on
// mount; manual wheel scrolling supersedes an in-flight reveal glide.
// Safe to call on nil or outside a window.
func (st *State) RevealSelected() {
	if st == nil {
		return
	}
	st.revealSeq++
	if st.sig != nil {
		st.sig.Set(st.revealSeq)
	}
}

// SidebarNode is caller-owned data for one destination, collapsible tree branch
// or top-level section partition. IDs must be nonempty and unique across the
// sidebar.
//
// A nil Children slice defines a destination leaf, or a command with OnActivate.
// A non-nil Children slice (including an empty slice) defines a branch or
// section header.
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
	// ID uniquely identifies the node across tree updates, selection, and disclosure.
	ID string
	// Label is the primary text displayed for the row.
	Label string
	// Badge supplies optional quiet trailing count or metadata text.
	Badge string
	// Status supplies optional short status chip text rendered at the trailing edge.
	Status string
	// Icon optionally renders a leading SVG glyph for the row.
	Icon *ui.SVG
	// IconColor overrides icon ink when nontransparent; danger retains priority.
	// The zero value follows the row's normal theme and selection colors.
	IconColor s.Color
	// IconBadge optionally attaches a small decorative badge to Icon or appears after the title when Icon is nil.
	IconBadge *badge.Item
	// TrailingBadge optionally renders a small decorative badge near the trailing edge.
	TrailingBadge *badge.Item
	// Section renders a top-level branch as an elevated chapter header with a brand marker bar.
	Section bool
	// Fixed locks a branch open and non-collapsible without interactive disclosure styling.
	Fixed bool
	// Heading renders only a non-interactive partition label. It skips child
	// rows, icons, badges, status, activation, and trailing slots. If rows
	// precede it, Heading adds a 1-DIP divider. It reduces the next top-level
	// section's top margin from 12 to 2 DIP unless TreeGuides sets the group gap.
	Heading bool
	// Selectable allows a branch node to also act as a navigable destination
	// via OnSelect. Its chevron and tree arrow keys control disclosure.
	Selectable bool
	// Disabled prevents user interaction and applies disabled styling to the row.
	Disabled bool
	// Danger styles the row's label and icon with destructive danger ink.
	Danger bool
	// Expanded stores fallback disclosure state for a branch when Open is nil.
	Expanded bool
	// Open optionally points to external disclosure state read and mutated when toggling this branch.
	Open *bool
	// Children holds nested child nodes; non-nil turns the node into a branch row.
	Children []SidebarNode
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
// Scroll optionally tracks the middle scroller's position. Trailing receives
// the original node ID and the retained row element. Disable the sidebar by
// chaining Element.Disabled on the returned element or an ancestor.
type Options struct {
	// TreeGuides draws rectilinear parent/child paths with 40-DIP indentation.
	// It changes presentation only; selection never forces a branch open.
	TreeGuides bool
	// GuideRowHeight sets the height of connected navigation rows and scales
	// the space between groups. Non-finite values and values below 32 keep the default 32 DIP.
	GuideRowHeight float32
	// GuideGroupGap overrides the space before each following top-level row
	// with TreeGuides. A positive finite value is in DIP. Other values use
	// the row-height default. Expanded groups keep their trailing space.
	GuideGroupGap float32
	// AnimateChanges enables finite native row and disclosure transitions.
	// Exiting content is inert; reduced motion makes changes immediate.
	AnimateChanges bool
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
	HideDisclosure bool
	// Label sets the accessible label for the navigation landmark and tree.
	Label prop.Text
	// SelectedID highlights the active destination node matching this ID.
	SelectedID prop.Text
	// Accordion collapses sibling collapsible branches when a user opens a branch.
	Accordion bool
	// SelectOnFocus activates enabled leaf destinations automatically as keyboard focus moves across the tree.
	SelectOnFocus bool
	// RevealSelected scrolls only the sidebar's own scroller to keep the
	// selected destination row comfortably visible when SelectedID changes or
	// when the sidebar mounts with an off-screen selection. Rows already inside
	// the viewport stay still, ancestor scroll containers are never moved, and
	// manual scrolling immediately takes precedence. Use [State.RevealSelected]
	// to request an explicit reveal even when SelectedID has not changed.
	RevealSelected bool
	// ContentPadding insets the scrollable tree (top, right, bottom, left) inside
	// the full-bleed scroll pane so the right-edge scrollbar never overlaps rows.
	// Leave zero for the default inset. TreeGuides keeps at least 10 DIP at
	// the leading edge for group markers.
	ContentPadding [4]float32
	// Scroll optionally binds external scroll position tracking for the middle scroll pane.
	Scroll *ui.ScrollState
	// OnSelect is invoked with the original node ID when the user navigates to a destination.
	OnSelect func(string)
	// OnToggle reports user-initiated branch disclosure changes from clicks,
	// disclosure chevrons, or tree arrow keys.
	OnToggle func(id string, open bool)
	// Header optionally renders fixed content pinned above the scrollable tree.
	Header func()
	// Footer optionally renders fixed content pinned below the scrollable tree.
	Footer func()
	// Trailing optionally renders per-row trailing controls with the original node ID and retained row element.
	Trailing func(string, ui.Element)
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

// Sidebar mounts a bounded navigation tree. Static slices remain borrowed so
// disclosure mutations write back to SidebarNode.Expanded. Pass a reactive
// reader or closure for live node updates. A nil state uses local state scoped
// to the mounted tree lifetime.
func Sidebar[V ui.ListValue[SidebarNode]](state *State, nodes V, o Options) ui.Element {
	list := readers.SplitList[SidebarNode](nodes)
	return mountSidebar(state, list.Getter(), o)
}

type navItem struct {
	siblings                                            []SidebarNode
	index, depth, parent, pos, posInSet, setSize        int
	indent, top, bottom                                 float32
	leafIcon, disabled, selected, active, open, section bool
	divider                                             bool
	guide                                               int
}

func (i navItem) node() *SidebarNode { return &i.siblings[i.index] }

type navProjection struct {
	selectedID string
	ids        []string
	items      map[string]navItem
	guides     []guideRow
	children   []int
}

func projectNavigation(nodes []SidebarNode, selectedID string, o Options) *navProjection {
	p := &navProjection{selectedID: selectedID, items: make(map[string]navItem)}
	seen := map[string]bool{}
	// Traverse closed branches for the selected path, without mounting them.
	var walk func([]SidebarNode, int, int, float32, bool, bool, int) bool
	walk = func(nodes []SidebarNode, depth, parent int, indent float32, disabled, visible bool, parentGuide int) bool {
		if depth >= 256 {
			return false
		}
		leafIcon := visible && !o.TreeGuides && sidebarHasLeafIcon(nodes)
		afterHeading, found := false, false
		var sibIDs []string
		for i := range nodes {
			n := &nodes[i]
			if seen[n.ID] {
				continue
			}
			seen[n.ID] = true
			branch := n.Children != nil && !n.Heading
			item := navItem{
				siblings: nodes,
				index:    i,
				pos:      len(p.ids),
				depth:    depth,
				parent:   parent,
				indent:   indent,
				leafIcon: leafIcon,
				disabled: disabled || n.Disabled,
				selected: selectedID != "" && n.ID == selectedID && n.isDestination(),
				open:     branch && (n.Fixed || *sidebarNodeOpen(n)),
				section:  branch && n.Section && depth == 0,
				guide:    -1,
			}
			above := len(p.ids) > 0
			pos := len(p.ids)
			if visible {
				p.ids = append(p.ids, n.ID)
				if !n.Heading {
					sibIDs = append(sibIDs, n.ID)
					item.posInSet = len(sibIDs)
				}
				switch {
				case n.Heading:
					item.top = 4
					if above {
						item.top = 12
						item.divider = true
					}
					item.bottom = 2
				case depth == 0 && above && o.TreeGuides:
					if gap := o.GuideGroupGap; gap > 0 && gap <= math.MaxFloat32 {
						item.top = gap
					} else {
						item.top = connectedTopGroupMargin(o.GuideRowHeight)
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
			if branch && (item.open && visible || selectedID != "") {
				nextIndent := indent + connectedIndent
				if visible && item.open && !o.TreeGuides {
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
		if visible && len(sibIDs) > 0 {
			setSize := len(sibIDs)
			for _, sid := range sibIDs {
				it := p.items[sid]
				it.setSize = setSize
				p.items[sid] = it
			}
		}
		return found
	}
	walk(nodes, 0, -1, 0, false, true, -1)
	return p
}

type navView struct {
	state          *State
	o              Options
	model          ui.Reader[*navProjection]
	changed        *ui.Signal[uint64]
	expandSeq      *ui.Signal[uint64]
	expandParentID string
	rows           map[string]*navRow
	disReader      ui.Reader[bool]
	disabledSync   func() bool
	reduced        ui.Reader[bool]
	rtl            ui.Reader[bool]
	tokens         ui.Reader[*theme.Tokens]
	tree           ui.Element
}

type navRow struct {
	el                   ui.Element
	trunk, elbow, marker *ui.Animated
}

func mountSidebar(state *State, readNodes func() []SidebarNode, o Options) ui.Element {
	if state == nil {
		state = new(State)
	}
	state.ensureSig()
	if !(o.GuideRowHeight >= guideRowBaseHeight && o.GuideRowHeight <= math.MaxFloat32) {
		o.GuideRowHeight = guideRowBaseHeight
	}
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip))
	changed := ui.NewSignal[uint64](0).OwnedWrite()
	tokens := paintutil.ObserveTheme(root)
	rtl := mount.WatchRTL(ui.Current(), root)
	disReader, disSync := mount.ObserveHostDisabled(root)
	v := &navView{
		state:        state,
		o:            o,
		changed:      changed,
		expandSeq:    ui.NewSignal[uint64](0).OwnedWrite(),
		rows:         make(map[string]*navRow),
		disReader:    disReader,
		disabledSync: disSync,
		reduced:      motion.Reduced(),
		rtl:          rtl,
		tokens:       tokens,
	}
	v.model = readers.MemoFunc(func() *navProjection {
		changed.Get()
		return projectNavigation(readNodes(), prop.ReadText(o.SelectedID), o)
	}, func(a, b *navProjection) bool { return a == b })
	ui.OnCleanup(func() {
		v.tree = ui.Element{}
		clear(v.rows)
	})

	scroll := o.Scroll
	if scroll == nil {
		scroll = ui.NewScrollState()
	}
	padAttr := s.Dynamic(func() s.Attr {
		fallback := [4]float32{theme.SpaceControl, theme.SpaceControl, theme.SpaceControl, theme.SpaceControl}
		if o.TreeGuides {
			fallback = [4]float32{20, 16, 20, 16}
		}
		pad := finitePadding(o.ContentPadding, fallback)
		if o.TreeGuides {
			lead := 3
			if v.rtl.Get() {
				lead = 1
			}
			pad[lead] = max(guideLeadingPadding, pad[lead])
		}
		return s.Padding(pad[0], pad[1], pad[2], pad[3])
	})

	mountTreePane(root, scroll, o.Header, o.Footer, padAttr, func(scroller ui.Element) {
		scroller.Role(ui.RoleTree)
		if o.Label != nil {
			scroller.Label(o.Label)
		}
		gap := float32(2)
		if o.TreeGuides {
			gap = 0
		}
		scroller.Children(func() {
			v.tree = ui.Column().FocusGroup(ui.Vertical).Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.NoShrink(true),
				s.Gap(gap),
			)
			v.tree.Children(func() {
				mount.ForStrings(func() []string { return v.model.Get().ids }, func(id string) {
					lastShape := 0
					mount.KeyedInt(func() int {
						it, ok := v.model.Get().items[id]
						if !ok {
							return lastShape
						}
						n := it.node()
						switch {
						case n.Heading:
							lastShape = 1
						case n.Children != nil && !n.Fixed:
							lastShape = 2
						default:
							lastShape = 3
						}
						return lastShape
					}, func(shape int) {
						if shape == 0 {
							return
						}
						if _, ok := v.model.Peek().items[id]; ok {
							v.mount(id)
						}
					})
				})
			})
			if o.TreeGuides {
				v.drawGuides()
			}
			v.bindReveal(scroller, scroll)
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
	id := item.node().ID
	setSidebarOpen(item.siblings, item.index, open, v.o.Accordion, v.o.OnToggle)
	if open {
		v.expandParentID = id
		bumpRev(v.expandSeq)
	} else if v.expandParentID == id {
		v.expandParentID = ""
	}
	bumpRev(v.changed)
}

type navAction uint8

const (
	navNone navAction = iota
	navSelect
	navCommand
	navExpand
	navCollapse
	navSelectBranch
	navExpandAndSelect
)

func (n *SidebarNode) command() bool { return n.Children == nil && n.OnActivate != nil }

// A keyed row may survive a change from destination to command. Resolve
// the same action for press, release and immediate activation.
func (v *navView) action(p *navProjection, id string, disclosure bool) (navItem, navAction) {
	it, ok := p.items[id]
	if !ok || it.disabled {
		return it, navNone
	}
	n := it.node()
	if n.ID != id || n.Heading || n.Disabled {
		return it, navNone
	}
	if n.Children == nil {
		if disclosure {
			return it, navNone
		}
		if n.command() {
			return it, navCommand
		}
		if it.selected {
			return it, navNone
		}
		return it, navSelect
	}
	selectBranch := !disclosure && n.Selectable && (v.o.SeparateBranchDisclosure || !it.selected)
	if !selectBranch {
		if n.Fixed {
			return it, navNone
		}
		if it.open {
			return it, navCollapse
		}
		return it, navExpand
	}
	if !it.open && !v.o.SeparateBranchDisclosure {
		return it, navExpandAndSelect
	}
	return it, navSelectBranch
}

func (v *navView) bindActivation(row ui.Element, id string, disclosure bool) {
	// Keep the function value, not its code pointer: closures of the
	// same function may bind different commands.
	type target struct {
		action  navAction
		command reflect.Value
	}
	read := func(p *navProjection) target {
		it, act := v.action(p, id, disclosure)
		t := target{action: act}
		if act == navCommand {
			t.command = reflect.ValueOf(it.node().OnActivate)
		}
		return t
	}
	// A change followed by a reversal still retires the original press.
	var generation uint64
	var current, previous target
	readers.Watch(func() bool {
		current = read(v.model.Get())
		return current == previous
	}, func() {
		previous = current
		generation++
	})
	guardFn := mount.GuardChildTargetRelease
	if disclosure {
		guardFn = mount.GuardTargetRelease
	}
	blocked := guardFn(row, func() func() bool {
		pressed, start := read(v.model.Peek()), generation
		return func() bool {
			return pressed.action != navNone && generation == start && read(v.model.Peek()) == pressed
		}
	})
	row.OnClick(func() {
		if blocked() || v.disabledSync() {
			return
		}
		it, act := v.action(v.model.Peek(), id, disclosure)
		switch act {
		case navCommand:
			it.node().OnActivate()
		case navExpand, navCollapse:
			v.toggle(it, act == navExpand)
		case navSelect, navSelectBranch, navExpandAndSelect:
			if act == navExpandAndSelect {
				v.toggle(it, true)
				if _, next := v.action(v.model.Peek(), id, false); next != navSelectBranch || v.disabledSync() {
					return
				}
			}
			if v.o.OnSelect != nil {
				v.o.OnSelect(id)
			}
		}
	})
}

func (v *navView) navigate(id string, k ui.KeyEvent) bool {
	if k.Mods != 0 || v.disabledSync() {
		return false
	}
	p := v.model.Peek()
	it, ok := p.items[id]
	if !ok || it.disabled {
		return false
	}
	pos := it.pos
	step := 1
	back, forth := ui.KeyLeft, ui.KeyRight
	if v.rtl.Peek() {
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
			row.el.Focus(ui.FocusOptions{FocusVisible: true})
			if key != id && v.o.SelectOnFocus && next.node().Children == nil && next.node().isDestination() && !next.selected && v.o.OnSelect != nil && row.el.Focused() {
				v.o.OnSelect(key)
			}
		}
		break
	}
	return true
}

func sidebarHasLeafIcon(nodes []SidebarNode) bool {
	for i := range nodes {
		if n := &nodes[i]; !n.Heading && n.Children == nil && n.Icon != nil {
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
		if !child.Heading && child.Icon == nil && (child.Children != nil || !childLeafIcon) {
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
			if i == index || peer.Heading || peer.Children == nil || peer.Fixed {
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
