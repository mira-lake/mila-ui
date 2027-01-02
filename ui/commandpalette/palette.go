package commandpalette

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
	// ID uniquely identifies this command item and is passed to Options.OnChoose.
	ID string
	// Label is the primary visible title of the item.
	Label string
	// Group optionally assigns a section heading shared by contiguous items with the same value.
	Group string
	// Scope optionally tags the item for bottom category filtering against Options.Scopes.
	Scope string
	// Detail optionally renders searchable secondary copy beneath Label.
	Detail string
	// Keywords supplies extra searchable terms matched during local filtering.
	Keywords string
	// Meta optionally renders quiet trailing metadata such as a document or issue code.
	Meta string
	// Icon optionally renders a leading SVG glyph beside Label.
	Icon *ui.SVG
	// IconColor optionally tints Icon to convey host-supplied semantic status.
	IconColor *s.Color
	// Shortcut displays decorative keycap hints at the trailing edge without registering real hotkeys.
	Shortcut []string
	// Disabled keeps the item readable while excluding it from selection and invocation.
	Disabled bool
}

// Options configures one standard palette. Width defaults to 640 DIP; MaxHeight
// defaults to 600 DIP, both constrained to the viewport. Loading or Error replaces
// results and prevents invocation. HostFiltered accepts items as prepared results;
// otherwise every query word must occur in the item's label, detail, ID, metadata or keywords
// and the active [Scope] filters by Item.Scope. A single query of at least
// three Han characters also matches labels with one gap of one or two Han
// characters. These follow literal matches in host order.
// Scopes optionally renders a bottom category filter strip in the palette footer.
// OnScopeChange optionally runs when the user selects a different scope pill.
// OnChoose receives a stable ID once after explicit activation and dismissal.
// OnSearch optionally receives the current query on Tab from the search input,
// after dismissal; the host owns that separate search workflow. Nil OnSearch
// leaves normal native Tab focus.
// Copy defaults follow the window locale and may be overridden individually.
type Options struct {
	// Configure runs on the dialog panel at each opening.
	Configure func(ui.Element)
	// Title sets the accessible dialog title; empty uses a localized default.
	Title prop.Text
	// Placeholder sets the empty-query placeholder copy in the search input; empty uses a localized default.
	Placeholder prop.Text
	// EmptyText overrides the localized copy shown when no items match the current query or scope.
	EmptyText prop.Text
	// LoadingText overrides the localized copy shown while Loading is true.
	LoadingText prop.Text
	// Error replaces results with an error state when non-empty and prevents item invocation.
	Error prop.Text
	// Width sets the dialog width in DIP when positive; zero defaults to 640 DIP clamped to viewport.
	Width float32
	// MaxHeight caps the dialog height in DIP when positive; zero defaults to 600 DIP clamped to viewport.
	MaxHeight float32
	// Loading replaces results with a loading state and prevents item invocation.
	Loading prop.Bool
	// HostFiltered accepts items as already filtered by the host instead of applying local query and scope matching.
	HostFiltered prop.Bool
	// Scopes optionally supplies bottom category filter pills; nil or empty omits the scope strip.
	Scopes func() []Scope
	// OnScopeChange runs when the user selects a different bottom scope pill.
	OnScopeChange func(string)
	// OnChoose receives the confirmed Item.ID once after dismissal; nil leaves confirmation inert.
	OnChoose func(string)
	// OnSearch receives the current query on Tab from the search input after dismissal; nil preserves normal native Tab focus.
	OnSearch func(string)
}

// Palette mounts a modal command search. It returns a passive owner in the
// calling tree. Use Configure to customize the panel. A nil state mounts
// nothing. Up and Down wrap, Enter chooses the highlighted result, and Escape
// returns focus without choosing. When a background refresh replaces or moves
// the highlighted result offscreen, the first Up, Down, or Enter scrolls it
// into view without advancing or invoking; once seen (even after manually
// scrolling away), Enter chooses it directly.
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
	scopes := readers.Memo(func() *scopeSnapshot {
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

	results := readers.Memo(func() *projection {
		if loading() || failure() != "" {
			return &projection{}
		}
		return project(readItems(), p.Query.Get(), scope.Get(), prop.ReadBool(o.HostFiltered))
	})
	// While an asynchronous source is pending or failed there is no live projection to navigate.
	currentResults := func() *projection {
		var cur *projection
		readers.Untrack(func() {
			_ = ui.IsPending(func() { cur = results.Get() })
		})
		if cur != nil {
			return cur
		}
		return &projection{}
	}
	active := ui.NewSignal("").OwnedWrite()
	dialog := paletteDialog{rtl: mount.WatchRTL(c, panel), results: results, active: active, editor: editor.Element, tok: tok}
	reconcile := func(cur, prev *projection) {
		id := active.Peek()
		if prev == nil || cur.scope != prev.scope || cur.query != prev.query {
			dialog.unseen = false
			active.Set(cur.next("", 1))
		} else if !cur.selectable(id) {
			dialog.unseen = len(prev.rows) != 0
			active.Set(cur.next("", 1))
		}
	}
	readers.WatchSnapshot(results.Get, reconcile)
	readers.WatchString(active.Get, func(id, _ string) {
		if id == "" {
			editor.ActiveDescendant(ui.Element{})
		}
	})
	dismiss := func(notify func(string), value string) {
		p.Open.Set(false)
		notify(value)
		if p.Open.Peek() {
			reconcile(currentResults(), nil)
		}
	}
	choose := func(id string) {
		if live() && o.OnChoose != nil && currentResults().selectable(id) {
			dialog.generation++
			active.Set("")
			dismiss(o.OnChoose, id)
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
			cur := currentResults()
			if len(cur.rows) == 0 {
				return true
			}
			if dialog.revealIfUnseen() {
				return true
			}
			delta := 1
			if key == ui.KeyUp {
				delta = -1
			}
			dialog.unseen = false
			active.Set(cur.next(active.Peek(), delta))
		case ui.KeyEnter:
			if !editor.Focused() {
				return false
			}
			if dialog.revealIfUnseen() {
				return true
			}
			choose(active.Peek())
		case ui.KeyTab:
			if o.OnSearch == nil || !editor.Focused() {
				return false
			}
			query := p.Query.Peek()
			dialog.generation++
			dismiss(o.OnSearch, query)
		default:
			return false
		}
		return true
	}
	editor.OnKey(func(k ui.KeyEvent) bool {
		return k.Repeat && k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeyTab && o.OnSearch != nil)
	})
	editor.OnTextKey(func(k ui.TextKey) bool { return handle(k.Key, k.Mods) })
	panel.OnKey(func(k ui.KeyEvent) bool {
		if mount.RepeatEscape(k) {
			return true
		}
		return handle(k.Key, k.Mods)
	})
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
