package choiceface

import (
	"slices"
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
	details := []string{o.Description, o.Meta, o.DisabledReason}
	return strings.Join(slices.DeleteFunc(details, func(s string) bool { return s == "" }), "; ")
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
	Choose func(id string, el ui.Element)
	radios map[string]ui.Element
	host   *paintutil.HostProbe
	Tokens ui.Reader[*theme.Tokens]
	gap    float32
}

func (g *CardGroup) disabled() bool {
	return g.Disabled || g.DisabledFunc != nil && g.DisabledFunc()
}

// Card follows a single ID for the lifetime of its native control.
type Card struct {
	ID       string
	Read     func() CardOption
	Disabled ui.Reader[bool]
	group    *CardGroup
	live     bool
}

// Input guards both native choices against a canceled gesture or a
// disabled ancestor, including changes between paints.
func (c *Card) Input(native func(blocked ui.Reader[bool]) ui.Element) ui.Element {
	var guard *mount.PressGuard
	el := native(readers.Pair[bool]{
		Read:   c.unavailable,
		Sample: func() bool { return !guard.AllowClick() },
	})
	guard = mount.GuardPress(el, c.group.host, nil, func() bool { return ui.Untrack(c.unavailable) })
	return el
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

	g.host = paintutil.NewHostProbe(true, g.disabled, nil)
	g.host.Attach(group)
	g.Tokens = ui.NewMemo(g.host.Tokens().Get)
}

// MountCards keeps the native input through content changes and reorders.
// A different writable checkbox owns a different native gesture and focus.
func MountCards[T any](group ui.Element, g *CardGroup, list readers.List[T], option func(T) CardOption, build func(*Card)) {
	g.attach(group)
	if g.Choose != nil {
		g.radios = make(map[string]ui.Element)
	}
	group.Children(func() {
		if list.Live == nil {
			idx := indexCards(list.Static, option)
			g.bindKeys(group, readers.Fixed(idx))
			for _, key := range idx.keys {
				g.mount(key.id, readers.Fixed(idx.byID[key.id]), false, build)
			}
			return
		}
		index := ui.NewMemoFunc(func() cardIndex { return indexCards(list.Live(), option) }, nil)
		g.bindKeys(group, index.Peek)
		g.mountLive(index, build)
	})
}

func indexCards[T any](items []T, option func(T) CardOption) cardIndex {
	idx := cardIndex{make([]cardKey, 0, len(items)), make(map[string]CardOption, len(items))}
	for _, item := range items {
		o := option(item)
		if _, exists := idx.byID[o.ID]; exists {
			continue
		}
		owner, _ := o.Checked.(*ui.Signal[bool])
		idx.keys = append(idx.keys, cardKey{o.ID, owner})
		idx.byID[o.ID] = o
	}
	return idx
}

type cardKey struct {
	id    string
	owner *ui.Signal[bool]
}

func (k cardKey) String() string { return keyutil.HashKey("choice-card-", k.id) }

type cardIndex struct {
	keys []cardKey
	byID map[string]CardOption
}

func (g *CardGroup) mountLive(index *ui.Memo[cardIndex], build func(*Card)) {
	keys := ui.NewMemoFunc(func() []cardKey { return index.Get().keys }, slices.Equal)
	ui.For(keys, func(k cardKey) cardKey { return k }, func(k cardKey) {
		id := k.id
		// Reordering must not invalidate every content and input binding.
		current := ui.NewMemoFunc(func() CardOption { return index.Get().byID[id] }, sameCard)
		g.mount(id, current.Get, true, build)
	})
}

// The native radio group records its members only at construction. Walk
// the same snapshot as the live rows without sampling the list a second time.
func (g *CardGroup) bindKeys(group ui.Element, read func() cardIndex) {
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
		ui.Flush()
		if g.host.IsDisabledSync() || ui.Untrack(g.disabled) {
			return false
		}
		if (k.Key == ui.KeyLeft || k.Key == ui.KeyRight) && mount.Direction(ctx, group) == ui.RightToLeft {
			step = -step
		}
		idx := read()
		n := len(idx.keys)
		at := slices.IndexFunc(idx.keys, func(key cardKey) bool {
			return ui.Untrack(g.radios[key.id].Focused)
		})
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
			id := idx.keys[at].id
			o := idx.byID[id]
			el := g.radios[id]
			if o.Disabled || o.DisabledReason != "" || !el.Valid() {
				continue
			}
			el.Focus()
			if ui.Untrack(el.Focused) {
				g.Choose(id, el)
			}
			return true
		}
		return false
	})
}

func sameCard(a, b CardOption) bool {
	return a.ID == b.ID && a.Label == b.Label && a.Description == b.Description && a.Meta == b.Meta &&
		a.Icon == b.Icon && a.Disabled == b.Disabled && a.DisabledReason == b.DisabledReason &&
		readers.Same(a.Checked, b.Checked)
}

func (g *CardGroup) mount(id string, read func() CardOption, live bool, build func(*Card)) {
	c := &Card{ID: id, Read: read, live: live, group: g}
	c.Disabled = ui.NewMemo(func() bool { return c.unavailable() || g.host.Get() })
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
		el.Disabled(c.unavailable)
		if !g.Radio {
			el.IgnoreInput(c.unavailable)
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
	attrs = append(attrs, s.Dynamic(func() s.Attr { return cardStyle(g.Tokens.Get(), progress(), g.Radio) }))
	el.DimDisabled(false).Style(attrs...)

	ctx := ui.Current()
	ui.Effect(func() {
		tok := g.Tokens.Get()
		_ = ctx.Theme()
		if el.Valid() {
			tok.ConfigureFocusRing(el, false)
		}
	})
}
