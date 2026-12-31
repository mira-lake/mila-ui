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
	radios           map[string]ui.Element
	groupEl          ui.Element
	disabledSentinel ui.Element
	avail            ui.Reader[bool]
	Tokens           ui.Reader[*theme.Tokens]
	gap              float32

	hoverContrast, pressContrast cardContrast
}

func (g *CardGroup) disabled() bool {
	return g.Disabled || g.DisabledFunc != nil && g.DisabledFunc()
}

func (g *CardGroup) isDisabledSync() bool {
	if g.disabledSentinel.Valid() {
		return paintutil.DisabledNow(g.groupEl, g.disabledSentinel)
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

func (c *Card) unavailable() bool {
	o := c.Read()
	return c.group.disabled() || o.Disabled || o.DisabledReason != "" || !c.group.Radio && !readers.Writable(o.Checked)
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
	if g.Choose != nil {
		g.radios = make(map[string]ui.Element)
	}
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
		index := ui.NewMemoFunc(func() *cardIndex { return indexOpts(readLive(), true) }, nil)
		if g.Choose != nil {
			ui.Watch(index.Get, func(idx, _ *cardIndex) {
				if group.FocusWithin() && !g.isDisabledSync() {
					HandoffDisabledRadio(idx.ids, g.radios, func(id string) bool {
						o := idx.byID[id]
						return o.Disabled || o.DisabledReason != ""
					})
				}
			})
		}
		g.bindKeys(group, index.Peek)
		g.mountLive(index, build)
	})
}

type cardIndex struct {
	keys  []string
	ids   []string
	byID  map[string]CardOption
	byKey map[string]string
}

func (g *CardGroup) mountLive(index *ui.Memo[*cardIndex], build func(*Card)) {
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
			if ui.Untrack(g.radios[id].Focused) {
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
			el := g.radios[id]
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
			if curEl, ok := g.radios[id]; !ok || curEl != el || !el.Valid() || !ui.Untrack(el.Focused) {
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
	if g.radios != nil {
		g.radios[c.ID] = el
		ui.OnCleanup(func() {
			if g.radios[c.ID] == el {
				delete(g.radios, c.ID)
			}
		})
	}
	if c.live {
		el.Label(func() string { return c.Read().Label }).Description(func() string { return c.Read().description() })
	} else {
		o := c.Read()
		el.Label(o.Label).Description(o.description())
	}
	if c.live || g.DisabledFunc != nil {
		unavail := func() bool { return c.unavailable() }
		el.Disabled(unavail)
		if !g.Radio {
			el.IgnoreInput(unavail)
		}
	} else if c.unavailable() {
		el.Disabled(true)
		if !g.Radio {
			el.IgnoreInput(true)
		}
	}

	attrs := []s.Attr{
		s.Direction(s.Vertical), s.Align(s.Stretch), s.Justify(s.Start), s.Gap(g.gap),
		s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.BorderWidth(1), s.NoShrink(false), s.Shrink(1),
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
		ui.Box().Style(paintutil.OverlayStyle, s.Invisible(true), s.Disabled(s.Invisible(false))).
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

// HandoffDisabledRadio moves focus before disabled bindings clear it.
// Focus inherits the input modality and leaves the selection untouched.
func HandoffDisabledRadio(ids []string, radios map[string]ui.Element, disabled func(string) bool) {
	for i, id := range ids {
		if !disabled(id) || !radios[id].Focused() {
			continue
		}
		for d := 1; d < len(ids); d++ {
			for _, j := range [2]int{i + d, i - d} {
				if j >= 0 && j < len(ids) && !disabled(ids[j]) && radios[ids[j]].Valid() {
					peer := radios[ids[j]]
					peer.Focus()
					if peer.Focused() || !radios[id].Focused() {
						return
					}
				}
			}
		}
		return
	}
}
