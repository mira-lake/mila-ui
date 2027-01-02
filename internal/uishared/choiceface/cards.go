package choiceface

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CardOption is the content of one choice. Only checkboxes have a per-card binding.
type CardOption struct {
	ID, Label, Description, Meta string
	Icon                         *ui.SVG
	Checked                      ui.Reader[bool]
	Disabled                     bool
	DisabledReason               string
}

func (o CardOption) description() string {
	var b strings.Builder
	for _, part := range [3]string{o.Description, o.Meta, o.DisabledReason} {
		if part == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteString("; ")
		}
		b.WriteString(part)
	}
	return b.String()
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// CardGroup holds the layout and availability shared by the native inputs.
type CardGroup struct {
	Label                     string
	LabelFunc                 func() string
	Disabled                  bool
	DisabledFunc              func() bool
	Radio, Compact            bool
	Grid, List                bool
	MinWidth, DescriptionSize float32

	// Choose commits a keyboard selection in a writable radio group.
	Choose           func(id string, el ui.Element)
	cards            map[string]ui.Element
	mountedEnabled   map[string]bool
	groupEl          ui.Element
	disabledSentinel ui.Element
	avail            ui.Reader[bool]
	Tokens           ui.Reader[*theme.Tokens]
	gap              float32

	liveCtx   *ui.Context
	liveAlive *bool
	prevSnap  *cardOrderSnap
	curIdx    func() *cardIndex
	pending   *cardFocusHandoff

	hoverContrast, pressContrast cardContrast
}

func (g *CardGroup) disabled() bool {
	return g.Disabled || g.DisabledFunc != nil && g.DisabledFunc()
}

func (g *CardGroup) isDisabledSync() bool {
	if g.disabledSentinel.Valid() {
		return paintutil.DisabledSync(g.groupEl, g.disabledSentinel)
	}
	return g.avail != nil && g.avail.Peek()
}

// Card follows a single ID for the lifetime of its native control.
type Card struct {
	ID       string
	Read     func() CardOption
	Disabled ui.Reader[bool]
	group    *CardGroup
	live     bool
}

// Input binds the card's availability reader to the native choice control.
func (c *Card) Input(native func(blocked ui.Reader[bool]) ui.Element) ui.Element {
	return native(readers.Pair[bool]{
		Read: func() bool { return c.unavailable() },
		Sample: func() bool {
			return ui.Untrack(func() bool { return c.unavailable() }) || c.group.isDisabledSync()
		},
	})
}

func (g *CardGroup) optionUnavailable(o CardOption) bool {
	return o.Disabled || o.DisabledReason != "" || (!g.Radio && !readers.Writable(o.Checked))
}

func (c *Card) unavailable() bool {
	o := c.Read()
	return c.group.disabled() || c.group.optionUnavailable(o)
}

func (g *CardGroup) attach(group ui.Element) {
	g.gap = theme.SpaceControl
	if g.Compact {
		g.gap = theme.SpaceTight
	}
	g.MinWidth = uimath.FinitePositiveOr(g.MinWidth, 160)
	if g.LabelFunc != nil {
		group.Label(g.LabelFunc)
	} else if g.Label != "" {
		group.Label(g.Label)
	}
	if g.Disabled {
		group.Disabled(true)
	} else if g.DisabledFunc != nil {
		group.Disabled(g.DisabledFunc)
	}
	group.DimDisabled(false).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(g.gap), s.Align(s.Stretch))
	if g.Grid {
		group.Style(s.Direction(s.Horizontal), s.Wrap(true))
	}

	g.groupEl = group
	g.disabledSentinel = paintutil.DisabledProbe(group)
	g.avail = paintutil.EffectiveDisabled(group)
	g.Tokens = paintutil.ObserveTheme(group)
}

// MountCards keeps the native input through content changes and reorders.
// A different writable checkbox owns a different native gesture and focus.
func MountCards[T any](group ui.Element, g *CardGroup, list readers.List[T], option func(T) CardOption, build func(*Card)) {
	var readLive func() []CardOption
	var staticOpts []CardOption
	if list.Live != nil {
		readLive = func() []CardOption {
			items := list.Live()
			out := make([]CardOption, len(items))
			for i, item := range items {
				out[i] = option(item)
			}
			return out
		}
	} else {
		staticOpts = make([]CardOption, len(list.Static))
		for i, item := range list.Static {
			staticOpts[i] = option(item)
		}
	}
	g.mountCards(group, staticOpts, readLive, build)
}

func (g *CardGroup) mountCards(group ui.Element, staticOpts []CardOption, readLive func() []CardOption, build func(*Card)) {
	g.attach(group)
	g.cards = make(map[string]ui.Element)
	g.mountedEnabled = make(map[string]bool)
	// Only consecutive snapshots can share a mounted checkbox. Retaining
	// earlier owners here would keep their entire signal graphs alive.
	var ownerIDs map[*ui.Signal[bool]]int
	nextOwner := 0
	indexOpts := func(opts []CardOption, live bool) *cardIndex {
		idx := &cardIndex{
			ids:  make([]string, 0, len(opts)),
			byID: make(map[string]CardOption, len(opts)),
		}
		if live {
			idx.keys = make([]string, 0, len(opts))
			idx.byKey = make(map[string]string, len(opts))
			idx.keyByID = make(map[string]string, len(opts))
		}
		var nextIDs map[*ui.Signal[bool]]int
		for _, o := range opts {
			if _, exists := idx.byID[o.ID]; exists {
				continue
			}
			idx.ids = append(idx.ids, o.ID)
			idx.byID[o.ID] = o
			if !live {
				continue
			}
			k := keyutil.HashKey("choice-card-", o.ID)
			if owner, _ := o.Checked.(*ui.Signal[bool]); owner != nil {
				if nextIDs == nil {
					nextIDs = make(map[*ui.Signal[bool]]int, len(opts))
				}
				id := ownerIDs[owner]
				if id == 0 {
					id = nextIDs[owner]
				}
				if id == 0 {
					nextOwner++
					id = nextOwner
				}
				nextIDs[owner] = id
				k += "#" + strconv.Itoa(id)
			}
			idx.keys = append(idx.keys, k)
			idx.byKey[k] = o.ID
			idx.keyByID[o.ID] = k
		}
		if live {
			ownerIDs = nextIDs
		}
		return idx
	}
	group.Children(func() {
		if readLive == nil {
			idx := indexOpts(staticOpts, false)
			g.bindKeys(group, func() *cardIndex { return idx })
			for _, id := range idx.ids {
				opt := idx.byID[id]
				g.mount(id, func() CardOption { return opt }, false, build)
			}
			return
		}
		g.liveCtx = ui.Current()
		g.liveAlive = mount.Alive()
		index := ui.NewMemoFunc(func() *cardIndex { return indexOpts(readLive(), true) }, nil)
		g.curIdx = index.Peek
		ui.Watch(index.Get, func(idx, prev *cardIndex) {
			if prev == nil {
				return
			}
			prevSnap := g.snapshotIndex(prev)
			g.prevSnap = prevSnap
			g.captureRemovalHandoff(prevSnap, prev, idx)
		})
		g.bindKeys(group, index.Peek)
		g.mountLive(index, build, func() {
			g.finishAfterFor()
		})
	})
}

type cardMetaSnap struct {
	key         string
	unavailable bool
}

type cardOrderSnap struct {
	ids  []string
	byID map[string]cardMetaSnap
}

func (g *CardGroup) snapshotIndex(idx *cardIndex) *cardOrderSnap {
	if idx == nil {
		return nil
	}
	ids := make([]string, len(idx.ids))
	copy(ids, idx.ids)
	byID := make(map[string]cardMetaSnap, len(idx.ids))
	for _, id := range idx.ids {
		byID[id] = cardMetaSnap{
			key:         idx.keyByID[id],
			unavailable: g.optionUnavailable(idx.byID[id]),
		}
	}
	return &cardOrderSnap{ids: ids, byID: byID}
}

type cardFocusHandoff struct {
	order         []string
	oldEl         ui.Element
	waitForEnable string
}

func (g *CardGroup) canHandoff() bool {
	if g.liveAlive == nil || !*g.liveAlive || g.liveCtx == nil || !g.groupEl.Valid() {
		return false
	}
	if g.isDisabledSync() || ui.Untrack(g.disabled) {
		return false
	}
	return g.liveCtx.WindowActive().Peek() && !g.liveCtx.WindowHidden().Peek()
}

func (g *CardGroup) targetEnabling(prev *cardOrderSnap, cur *cardIndex, id string) bool {
	if prev == nil || cur == nil {
		return false
	}
	prevMeta, existed := prev.byID[id]
	if !existed || !prevMeta.unavailable {
		return false
	}
	return prevMeta.key == cur.keyByID[id] && !g.mountedEnabled[id]
}

func (g *CardGroup) captureRemovalHandoff(prevSnap *cardOrderSnap, prev, idx *cardIndex) {
	g.pending = nil
	if prevSnap == nil || idx == nil || !g.canHandoff() || !ui.Untrack(g.groupEl.FocusWithin) {
		return
	}
	var focusedID string
	var focusedEl ui.Element
	focusedIdx := -1
	for i, id := range prev.ids {
		el := g.cards[id]
		if el.Valid() && ui.Untrack(el.Focused) {
			focusedID = id
			focusedIdx = i
			focusedEl = el
			break
		}
	}
	if focusedIdx < 0 {
		return
	}
	curOpt, exists := idx.byID[focusedID]
	if exists && prevSnap.byID[focusedID].key == idx.keyByID[focusedID] {
		// In-place disable is confirmed at depth D+1 right before native
		// Disabled clears focus, after depth-D host watches and ui.For.
		return
	}
	order := NearestEnabledOrder(prevSnap.ids, idx.ids, focusedIdx, focusedID, exists && !g.optionUnavailable(curOpt), func(id string) bool {
		o, ok := idx.byID[id]
		return ok && !g.optionUnavailable(o)
	})
	if len(order) == 0 {
		return
	}
	req := &cardFocusHandoff{order: order, oldEl: focusedEl}
	if g.targetEnabling(prevSnap, idx, order[0]) {
		req.waitForEnable = order[0]
	}
	g.pending = req
}

func (g *CardGroup) finishAfterFor() {
	if g.pending == nil || g.pending.waitForEnable != "" {
		return
	}
	req := g.pending
	g.pending = nil
	if !g.canHandoff() {
		return
	}
	stillOnOld := req.oldEl.Valid() && ui.Untrack(req.oldEl.Focused)
	if !stillOnOld && (g.liveCtx.FocusInOverlay() || ui.Untrack(g.liveCtx.Root().FocusWithin)) {
		return
	}
	g.focusOrder(req, stillOnOld)
}

func (g *CardGroup) onCardDisabling(id string, el ui.Element) {
	g.mountedEnabled[id] = false
	if !el.Valid() || !ui.Untrack(el.Focused) || !g.canHandoff() || g.curIdx == nil {
		return
	}
	cur := g.curIdx()
	if cur == nil {
		return
	}
	prevSnap := g.prevSnap
	oldIDs := cur.ids
	if prevSnap != nil {
		oldIDs = prevSnap.ids
	}
	oldIdx := -1
	for i, pid := range oldIDs {
		if pid == id {
			oldIdx = i
			break
		}
	}
	if oldIdx < 0 {
		for i, cid := range cur.ids {
			if cid == id {
				oldIdx = i
				break
			}
		}
	}
	order := NearestEnabledOrder(oldIDs, cur.ids, oldIdx, id, false, func(cid string) bool {
		o, ok := cur.byID[cid]
		return ok && !g.optionUnavailable(o)
	})
	if len(order) == 0 {
		return
	}
	req := &cardFocusHandoff{order: order, oldEl: el}
	if g.targetEnabling(prevSnap, cur, order[0]) {
		req.waitForEnable = order[0]
		g.pending = req
		return
	}
	g.focusOrder(req, true)
}

func (g *CardGroup) onCardEnabled(id string) {
	g.mountedEnabled[id] = true
	if g.pending == nil || g.pending.waitForEnable != id {
		return
	}
	req := g.pending
	g.pending = nil
	if !g.canHandoff() {
		return
	}
	stillOnOld := req.oldEl.Valid() && ui.Untrack(req.oldEl.Focused)
	if !stillOnOld && (g.liveCtx.FocusInOverlay() || ui.Untrack(g.liveCtx.Root().FocusWithin)) {
		return
	}
	g.focusOrder(req, stillOnOld)
}

func (g *CardGroup) focusOrder(req *cardFocusHandoff, stillOnOld bool) bool {
	for _, id := range req.order {
		peer := g.cards[id]
		if !peer.Valid() || peer == req.oldEl {
			continue
		}
		peer.Focus(ui.FocusOptions{PreventScroll: true})
		if ui.Untrack(peer.Focused) || (stillOnOld && !ui.Untrack(req.oldEl.Focused)) {
			return true
		}
	}
	return false
}

type cardIndex struct {
	keys    []string
	ids     []string
	byID    map[string]CardOption
	byKey   map[string]string
	keyByID map[string]string
}

func (g *CardGroup) mountLive(index *ui.Memo[*cardIndex], build func(*Card), onAfterFor func()) {
	var curKeys []string
	var keyVer uint64
	keys := ui.NewMemo(func() uint64 {
		next := index.Get().keys
		if !sameStrings(curKeys, next) {
			curKeys = next
			keyVer++
		}
		return keyVer
	})
	ui.For[string, string](func() []string {
		keys.Get()
		return curKeys
	}, func(k string) string { return k }, func(k string) {
		id := index.Peek().byKey[k]
		// Reordering must not invalidate every content and input binding.
		current := ui.NewMemoFunc(func() CardOption {
			return index.Get().byID[id]
		}, sameCard)
		g.mount(id, current.Get, true, build)
	})
	if onAfterFor != nil {
		ui.Watch(keys.Get, func(_, _ uint64) {
			onAfterFor()
		})
	}
}

func (g *CardGroup) flushDisabled() bool {
	ui.Flush()
	return g.isDisabledSync() || ui.Untrack(func() bool { return g.disabled() })
}

// The native radio group records its members only at construction. Walk
// the same snapshot as the live rows without sampling the list a second time.
func (g *CardGroup) bindKeys(group ui.Element, read func() *cardIndex) {
	if g.Choose == nil {
		return
	}
	ctx := ui.Current()
	group.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		var step int
		switch k.Key {
		case ui.KeyRight, ui.KeyDown, ui.KeyHome:
			step = 1
		case ui.KeyLeft, ui.KeyUp, ui.KeyEnd:
			step = -1
		default:
			return false
		}
		if g.flushDisabled() {
			return false
		}
		if (k.Key == ui.KeyLeft || k.Key == ui.KeyRight) && mount.PeekDirection(ctx, group) == ui.RightToLeft {
			step = -step
		}
		idx := read()
		if idx == nil {
			return false
		}
		n := len(idx.ids)
		at := -1
		for i, id := range idx.ids {
			if ui.Untrack(g.cards[id].Focused) {
				at = i
				break
			}
		}
		if at < 0 {
			return false
		}
		switch k.Key {
		case ui.KeyHome:
			at = -1
		case ui.KeyEnd:
			at = n
		}
		for range n {
			at = (at + step + n) % n
			id := idx.ids[at]
			o := idx.byID[id]
			el := g.cards[id]
			if o.Disabled || o.DisabledReason != "" || !el.Valid() {
				continue
			}
			el.Focus(ui.FocusOptions{FocusVisible: true})
			if g.flushDisabled() {
				return true
			}
			curIdx := read()
			if curIdx == nil {
				return true
			}
			curOpt, exists := curIdx.byID[id]
			if !exists || curOpt.Disabled || curOpt.DisabledReason != "" {
				return true
			}
			if curEl, ok := g.cards[id]; !ok || curEl != el || !el.Valid() || !ui.Untrack(el.Focused) {
				return true
			}
			g.Choose(id, el)
			return true
		}
		return false
	})
}

// MotionDisabled also samples inherited changes before the next paint
// publishes the group's disabled state.
func (c *Card) MotionDisabled() bool {
	return c.Disabled.Get() || c.group.isDisabledSync()
}

func sameCard(a, b CardOption) bool {
	return a.ID == b.ID && a.Label == b.Label && a.Description == b.Description && a.Meta == b.Meta &&
		a.Icon == b.Icon && a.Disabled == b.Disabled && a.DisabledReason == b.DisabledReason &&
		readers.Same(a.Checked, b.Checked)
}

func (g *CardGroup) mount(id string, read func() CardOption, live bool, build func(*Card)) {
	c := &Card{ID: id, Read: read, live: live, group: g}
	c.Disabled = ui.NewMemo(func() bool { return c.unavailable() || (g.avail != nil && g.avail.Get()) })
	build(c)
}

// Configure binds accessible content, geometry and focus to the native input.
func (c *Card) Configure(el ui.Element, progress func() float32) {
	g := c.group
	if g.cards != nil {
		g.cards[c.ID] = el
		if g.mountedEnabled != nil {
			g.mountedEnabled[c.ID] = !ui.Untrack(c.unavailable)
		}
		ui.OnCleanup(func() {
			if g.cards[c.ID] == el {
				delete(g.cards, c.ID)
				delete(g.mountedEnabled, c.ID)
			}
		})
	}
	mount.IgnoreInheritedRepeat(el)
	if c.live {
		el.Label(func() string { return c.Read().Label }).Description(func() string { return c.Read().description() })
		ui.Watch(c.unavailable, func(off, prevOff bool) {
			if off && !prevOff {
				g.onCardDisabling(c.ID, el)
			}
		})
	} else {
		o := c.Read()
		el.Label(o.Label).Description(o.description())
	}
	if c.live || g.DisabledFunc != nil {
		el.Disabled(c.unavailable)
	} else if c.unavailable() {
		el.Disabled(true)
	}
	if c.live {
		ui.Watch(c.unavailable, func(off, prevOff bool) {
			if !off && prevOff {
				g.onCardEnabled(c.ID)
			}
		})
	}

	attrs := []s.Attr{
		s.Direction(s.Vertical), s.Align(s.Stretch), s.Justify(s.Start), s.Gap(g.gap),
		s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.BorderWidth(theme.BorderWidthBase), s.NoShrink(false), s.Shrink(1),
	}
	if g.Compact {
		attrs = append(attrs, s.PaddingY(10), s.PaddingX(12))
	} else {
		attrs = append(attrs, s.Padding(16))
	}
	if g.List {
		attrs = append(attrs, s.Width(s.Fill))
	} else {
		attrs = append(attrs, s.Basis(g.MinWidth), s.Grow(1))
	}
	attrs = append(attrs, s.Dynamic(func() s.Attr { return g.cardStyle(g.Tokens.Get(), progress()) }))
	el.DimDisabled(false).Style(attrs...)

	// A disabled input has no press target, which would clear keyboard focus.
	// Keep the current Tab position only while this card is unavailable.
	el.Children(func() {
		ui.Box().Style(paintutil.OverlayStyle, s.Insets(-theme.BorderWidthBase), s.Invisible(true), s.Disabled(s.Invisible(false))).
			AccessHidden(true).KeepFocus()
	})

	ctx := ui.Current()
	ui.Effect(func() {
		tok := g.Tokens.Get()
		_ = ctx.Theme()
		if el.Valid() {
			tok.ConfigureFocusRing(el, false)
		}
	})
}

// NearestEnabledOrder returns candidate IDs in focus-handoff priority order
// after an option at oldIndex in oldOrder is disabled, removed, or remounted.
// When preferSameID is true and oldID is available, oldID comes first.
// Surviving neighbors from oldOrder are ordered outward from oldIndex before
// any newly added options in curOrder around the clamped oldIndex.
func NearestEnabledOrder(
	oldOrder, curOrder []string,
	oldIndex int,
	oldID string,
	preferSameID bool,
	available func(string) bool,
) []string {
	out := make([]string, 0, len(curOrder))
	seen := make(map[string]struct{}, len(curOrder))
	add := func(id string) {
		if _, dup := seen[id]; dup || !available(id) {
			return
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	if preferSameID && oldID != "" {
		add(oldID)
	}
	if oldIndex >= 0 && oldIndex < len(oldOrder) {
		for d := 1; d < len(oldOrder); d++ {
			for _, j := range [2]int{oldIndex + d, oldIndex - d} {
				if j >= 0 && j < len(oldOrder) {
					add(oldOrder[j])
				}
			}
		}
	}
	if len(curOrder) > 0 {
		pos := min(max(oldIndex, 0), len(curOrder)-1)
		add(curOrder[pos])
		for d := 1; d < len(curOrder); d++ {
			for _, j := range [2]int{pos + d, pos - d} {
				if j >= 0 && j < len(curOrder) {
					add(curOrder[j])
				}
			}
		}
	}
	return out
}

// RegisterSlotHandle stores el under id when valid and removes that exact
// handle on reactive cleanup without checking el.Valid(), because row disposal
// invalidates the handle before OnCleanup runs.
func RegisterSlotHandle(handles map[string]ui.Element, id string, el ui.Element) {
	if handles == nil || !el.Valid() {
		return
	}
	handles[id] = el
	ui.OnCleanup(func() {
		if cur, ok := handles[id]; ok && cur == el {
			delete(handles, id)
		}
	})
}

// HandoffDisabledRadio moves focus before disabled bindings clear it.
// Focus inherits the input modality and leaves the selection untouched.
func HandoffDisabledRadio(ids []string, radios map[string]ui.Element, disabled func(string) bool) {
	for i, id := range ids {
		cur := radios[id]
		if !disabled(id) || !cur.Valid() || !ui.Untrack(cur.Focused) {
			continue
		}
		for d := 1; d < len(ids); d++ {
			for _, j := range [2]int{i + d, i - d} {
				if j >= 0 && j < len(ids) && !disabled(ids[j]) && radios[ids[j]].Valid() {
					peer := radios[ids[j]]
					peer.Focus(ui.FocusOptions{PreventScroll: true})
					if ui.Untrack(peer.Focused) || !ui.Untrack(cur.Focused) {
						return
					}
				}
			}
		}
		return
	}
}
