package commandpalette

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

// Item is an action, object or destination supplied by the host. IDs must be
// nonempty and unique. Contiguous Group values share a heading. Scope
// optionally tags the item for bottom category filtering when [Options.Scopes]
// is configured (empty Scope matches only an empty-ID "All" scope). Shortcut is
// decorative keycap text; it does not register or execute a keyboard command.
// Detail is optional secondary text, also searched. Disabled items stay readable
// but cannot be selected or invoked. IconColor optionally conveys supplied status.
type Item struct {
	ID, Label, Group, Scope, Detail, Keywords, Meta string
	Icon                                            *ui.SVG
	IconColor                                       *s.Color
	Shortcut                                        []string
	Disabled                                        bool
}

// Options configures one standard palette. Width defaults to 640 DIP; MaxHeight
// defaults to 600 DIP, both constrained to the viewport. Loading or Error replaces
// results and prevents invocation. HostFiltered accepts items as prepared results;
// otherwise every query word must occur in the item's label, detail, ID, metadata or keywords
// and the active [Scope] filters by Item.Scope.
// Scopes optionally renders a bottom category filter strip in the palette footer.
// OnScopeChange optionally runs when the user selects a different scope pill.
// OnChoose receives a stable ID once after explicit activation and dismissal.
// OnSearch optionally receives the current query on Tab, after dismissal; the host
// owns that separate search workflow. Nil OnSearch leaves normal native Tab focus.
// Copy defaults follow the window locale and may be overridden individually.
type Options struct {
	// Configure runs on the dialog panel at each opening.
	Configure     func(ui.Element)
	Title         prop.Text
	Placeholder   prop.Text
	EmptyText     prop.Text
	LoadingText   prop.Text
	Error         prop.Text
	Width         float32
	MaxHeight     float32
	Loading       prop.Bool
	HostFiltered  prop.Bool
	Scopes        func() []Scope
	OnScopeChange func(string)
	OnChoose      func(string)
	OnSearch      func(string)
}

// Palette mounts a modal command search. It returns a passive owner in the
// calling tree. Use Configure to customize the panel. A nil state mounts
// nothing. Up and Down wrap, Enter chooses the highlighted result, and Escape
// returns focus without choosing.
func Palette[V ui.ListValue[Item]](state *State, items V, o Options) ui.Element {
	return mountPalette(state, readers.SplitList[Item](items).Getter(), o)
}

func mountPalette(state *State, readItems func() []Item, o Options) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	state.init()
	c := ui.Current()
	var (
		owner    ui.Element
		disProbe ui.Element
		effDis   ui.Reader[bool]
	)
	ui.OnCleanup(func() {
		owner = ui.Element{}
		disProbe = ui.Element{}
	})
	owner = overlay.MountModalHost(c, state.Open, func(back, panel ui.Element, modalLive func() bool) {
		live := func() bool {
			if !modalLive() {
				return false
			}
			ui.Flush()
			if disProbe.Valid() && paintutil.DisabledNow(owner, disProbe) {
				state.Open.Set(false)
				return false
			}
			return true
		}
		buildDialog(state, readItems, o, back, panel, live)
	})
	if owner.Valid() {
		disProbe = paintutil.DisabledProbe(owner)
		effDis = paintutil.EffectiveDisabled(owner)
		readers.WatchBool(func() bool {
			return state.Open.Get() && effDis.Get()
		}, func(blocked, _ bool) {
			if blocked && (!disProbe.Valid() || paintutil.DisabledNow(owner, disProbe)) {
				state.Open.Set(false)
			}
		})
	}
	return owner
}

func message(c *ui.Context, value, key string) string {
	if value != "" {
		return value
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
}

type geometry struct {
	top, w, h float32
	fixed     bool
}

func buildDialog(p *State, readItems func() []Item, o Options, back, panel ui.Element, live func() bool) {
	c := ui.Current()
	tok := paintutil.ObserveTheme(panel)
	scopes := ui.NewMemo(func() *scopeSnapshot {
		if o.Scopes == nil {
			return resolveScopes(nil)
		}
		return resolveScopes(o.Scopes())
	})
	scope := ui.NewMemo(func() string {
		selected, all := p.Scope.Get(), scopes.Get()
		if sc, ok := all.byID[selected]; ok && !sc.Disabled {
			return selected
		}
		return all.firstEnabled
	})
	widthOpt := o.Width
	if !(widthOpt > 0) {
		widthOpt = 640
	}
	maxHeightOpt := o.MaxHeight
	if !(maxHeightOpt > 0) {
		maxHeightOpt = 600
	}
	readGeo := func() geometry {
		size := c.Size().Get()
		top := min(float32(120), max(12, float32(math.Round(float64(size.Height)*.14))))
		return geometry{
			top:   top,
			w:     min(widthOpt, max(0, size.Width-24)),
			h:     min(maxHeightOpt, max(0, size.Height-top-12)),
			fixed: len(scopes.Get().ids) > 0,
		}
	}
	title := func() string { return message(c, prop.ReadText(o.Title), "paletteTitle") }
	back.Style(
		s.Direction(s.Vertical),
		s.Justify(s.Start),
		s.Align(s.Center),
		s.Padding(0, 12, 12, 12),
		s.PaddingTop(func() float32 { return readGeo().top }),
		s.Background(func() s.Color { return tok.Get().Surface.Scrim }),
	)
	panel.Label(title).MaterialFunc(func() ui.Material { return tok.Get().FloatingMaterial() }).Style(s.Dynamic(func() s.Attr {
		t, g := tok.Get(), readGeo()
		a := s.Of(t.FloatingStyle(), s.Direction(s.Vertical), s.MinWidth(0), s.Width(g.w), s.MaxHeight(g.h))
		if g.fixed {
			a = s.Of(a, s.Height(g.h))
		}
		if t.HighContrast || c.Preferences().HighContrast {
			a = s.Of(a, s.BorderColor(t.Border.Base))
		}
		return a
	}))
	if o.Configure != nil {
		o.Configure(panel)
	}
	loading := func() bool { return prop.ReadBool(o.Loading) }
	failure := func() string { return prop.ReadText(o.Error) }
	var editor *ui.TextInputElement
	overlay.SearchRow(52, 12).Style(
		s.NoShrink(true),
		s.Padding(0, 16),
		s.BorderWidth(0, 0, 1, 0),
		paintutil.BorderBase(tok),
	).Children(func() {
		ui.Icon(icons.Command()).Style(s.Size(18), paintutil.MutedText(tok)).AccessHidden(true)
		editor = input.Input(p.Query, input.Options{
			Appearance: input.Borderless, Label: title,
			Placeholder: func() string {
				return message(c, prop.ReadText(o.Placeholder), "palettePlaceholder")
			},
		})
		editor.AutoComplete(ui.AutoCompleteList)
		editor.Element.Style(s.Height(40)).AutoFocus().Role(ui.RoleComboBox).Expanded(true).Busy(loading)
		keycap("Esc")
	})

	results := ui.NewMemo(func() *projection {
		if loading() || failure() != "" {
			return &projection{}
		}
		return project(readItems(), p.Query.Get(), scope.Get(), prop.ReadBool(o.HostFiltered))
	})
	active := ui.NewSignal("").OwnedWrite()
	reconcile := func(cur, prev *projection) {
		id := active.Peek()
		if prev == nil || cur.scope != prev.scope || cur.query != prev.query || !cur.selectable(id) {
			active.Set(cur.next("", 1))
		}
	}
	ui.Watch(results.Get, reconcile)
	ui.Watch(active.Get, func(id, _ string) {
		if id == "" {
			editor.ActiveDescendant(ui.Element{})
		}
	})
	dialog := paletteDialog{results: results, active: active, editor: editor.Element, tok: tok}
	choose := func(id string) {
		if live() && o.OnChoose != nil && results.Peek().selectable(id) {
			dialog.generation++
			active.Set("")
			p.Open.Set(false)
			o.OnChoose(id)
			if p.Open.Peek() {
				reconcile(results.Peek(), nil)
			}
		}
	}
	handle := func(key ui.Key, mods ui.Modifiers) bool {
		if !live() {
			return true
		}
		if editor.Composing() {
			return true
		}
		if mods != 0 {
			return false
		}
		switch key {
		case ui.KeyDown, ui.KeyUp:
			delta := 1
			if key == ui.KeyUp {
				delta = -1
			}
			active.Set(results.Peek().next(active.Peek(), delta))
		case ui.KeyEnter:
			if !editor.Focused() {
				return false
			}
			choose(active.Peek())
		case ui.KeyTab:
			if o.OnSearch == nil {
				return false
			}
			query := p.Query.Peek()
			dialog.generation++
			p.Open.Set(false)
			o.OnSearch(query)
			if p.Open.Peek() {
				reconcile(results.Peek(), nil)
			}
		default:
			return false
		}
		return true
	}
	editor.OnTextKey(func(k ui.TextKey) bool { return handle(k.Key, k.Mods) })
	panel.OnKey(func(k ui.KeyEvent) bool { return handle(k.Key, k.Mods) })
	ui.Show(func() bool { return len(results.Get().rows) > 0 }, func() {
		dialog.renderResults(readGeo, title, choose)
	}, func() {
		ui.ScrollView().Style(s.MinHeight(0), s.Padding(16), s.Dynamic(func() s.Attr {
			g := readGeo()
			if g.fixed {
				return s.Grow(1)
			}
			return s.Height(min(160, max(0, g.h-94)))
		})).Children(func() {
			ui.Column().Style(s.MinWidth(0), s.Justify(s.Center), s.MinHeight(func() float32 {
				g := readGeo()
				if g.fixed {
					return max(0, g.h-128)
				}
				return min(128, max(0, g.h-126))
			})).Children(func() {
				ui.Text(func() string {
					if err := failure(); err != "" {
						return err
					}
					if loading() {
						return message(c, prop.ReadText(o.LoadingText), "paletteLoading")
					}
					return message(c, prop.ReadText(o.EmptyText), "paletteEmpty")
				}).Role(ui.RoleStatus).Style(s.LineHeight(1.5), paintutil.MutedBody(tok))
			})
		})
	})
	dialog.renderFooter(p, scopes, scope, o, live)
}

func keycap(label string) {
	shortcut.Kbd(label, shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: prop.True}).AccessHidden(true)
}
