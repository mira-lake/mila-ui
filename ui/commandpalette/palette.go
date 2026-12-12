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
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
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
// results and prevents invocation. HostFiltered accepts Items as prepared results;
// otherwise every query word must occur in the item's label, detail, ID, metadata or keywords
// and the active [Scope] filters by Item.Scope.
// Scopes optionally renders a bottom category filter strip in the palette footer.
// OnScopeChange optionally runs when the user selects a different scope pill.
// OnChoose receives a stable ID once after explicit activation and dismissal.
// OnSearch optionally receives the current query on Tab, after dismissal; the host
// owns that separate search workflow. Nil OnSearch leaves normal native Tab focus.
// Copy defaults follow the window locale and may be overridden individually.
type Options struct {
	// Optional reactive sources override their corresponding static inputs.
	// Publish catalog edits, including edits in place, through ItemsFunc.
	StateFunc                             func() *State
	ItemsFunc                             func() []Item
	ScopesFunc                            func() []Scope
	LoadingFunc, HostFilteredFunc         func() bool
	ErrorFunc, TitleFunc, PlaceholderFunc func() string
	EmptyTextFunc, LoadingTextFunc        func() string
	WidthFunc, MaxHeightFunc              func() float32
	// Configure runs on the dialog panel at each opening.
	Configure                                  func(ui.Element)
	Title, Placeholder, EmptyText, LoadingText string
	Error                                      string
	Width, MaxHeight                           float32
	Loading, HostFiltered                      bool
	Scopes                                     []Scope
	OnScopeChange                              func(string)
	OnChoose                                   func(string)
	OnSearch                                   func(string)
}

// Palette mounts a modal command search. It returns a passive owner in the
// calling tree. Use Configure to customize the panel. A nil state with no
// StateFunc mounts nothing. Up and Down wrap, Enter chooses the highlighted
// result, and Escape returns focus without choosing.
func Palette(state *State, items []Item, o Options) ui.Element {
	if state == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	owner := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Size(1)).PassThrough(true).AccessHidden(true)
	var probe ui.Element
	owner.Children(func() {
		probe = ui.Box().Style(s.Position(s.Absolute), s.Size(1), s.Disabled(s.Width(2), s.Skew(45, 45))).PassThrough(true).IgnoreInput(true).AccessHidden(true)
	})
	mount := func(p *State) {
		if p == nil {
			return
		}
		p.init()
		ui.OnCleanup(func() { p.Open.Set(false) })
		shown := owner.InView(ui.InViewOptions{})
		hidden := ui.Current().WindowHidden()
		size := probe.Size()
		ui.DialogBase(p.Open, func(back, panel ui.Element) {
			// The disabled probe changes size for committed frames and becomes
			// singular for input arriving before the next layout.
			laidOut := panel.Size()
			ui.Watch(func() bool {
				return hidden.Get() || size.Get().Width > 1 || (!shown.Get() && laidOut.Get().Width > 0)
			}, func(retire, _ bool) {
				if retire {
					p.Open.Set(false)
				}
			})
			live := func() bool {
				if !panel.Valid() || !p.Open.Peek() || o.StateFunc != nil && ui.Untrack(o.StateFunc) != p {
					return false
				}
				if _, _, ok := probe.WindowToLocal(0, 0); !ok || hidden.Peek() || !shown.Peek() {
					p.Open.Set(false)
					return false
				}
				return true
			}
			back.ObserveInput(func(ui.InputEvent) { live() })
			buildDialog(p, items, o, back, panel, live)
		})
	}
	if o.StateFunc != nil {
		ui.DynamicOn(o.StateFunc, mount)
	} else {
		mount(state)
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

func buildDialog(p *State, items []Item, o Options, back, panel ui.Element, live func() bool) {
	c := ui.Current()
	tok := theme.TokensOf()
	scopes := ui.NewMemoFunc(func() []Scope {
		return resolveScopes(readers.Resolve(o.Scopes, o.ScopesFunc))
	}, nil)
	scope := ui.NewMemo(func() string {
		selected := p.Scope.Get()
		first := ""
		found := false
		for _, sc := range scopes.Get() {
			if !sc.Disabled {
				if sc.ID == selected {
					return selected
				}
				if !found {
					first, found = sc.ID, true
				}
			}
		}
		return first
	})
	geo := ui.NewMemo(func() geometry {
		size := c.Size().Get()
		w, h := readers.Resolve(o.Width, o.WidthFunc), readers.Resolve(o.MaxHeight, o.MaxHeightFunc)
		if !(w > 0) {
			w = 640
		}
		if !(h > 0) {
			h = 600
		}
		top := min(float32(120), max(12, float32(math.Round(float64(size.Height)*.14))))
		return geometry{top, min(w, max(0, size.Width-24)), min(h, max(0, size.Height-top-12)), len(scopes.Get()) > 0}
	})
	title := func() string { return message(c, readers.Resolve(o.Title, o.TitleFunc), "paletteTitle") }
	back.Style(s.Direction(s.Vertical), s.Justify(s.Start), s.Align(s.Center), s.Dynamic(func() s.Attr {
		return s.Of(s.Padding(geo.Get().top, 12, 12, 12), s.Background(tok.Get().Surface.Scrim))
	}))
	panel.Label(title).MaterialFunc(func() ui.Material { return tok.Get().FloatingMaterial() }).Style(s.Dynamic(func() s.Attr {
		t, g := tok.Get(), geo.Get()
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
	loading := func() bool { return readers.Resolve(o.Loading, o.LoadingFunc) }
	failure := func() string { return readers.Resolve(o.Error, o.ErrorFunc) }
	var editor *ui.TextInputElement
	overlay.SearchRow(52, 12).Style(s.NoShrink(true), s.Padding(0, 16), s.BorderWidth(0, 0, 1, 0), s.BorderColor(func() s.Color { return tok.Get().Border.Base })).Children(func() {
		ui.Icon(icons.Command()).Style(s.Size(18), paintutil.MutedText(tok)).AccessHidden(true)
		editor = input.Input(p.Query, input.Options{
			Appearance: input.Borderless, LabelFunc: title,
			PlaceholderFunc: func() string {
				return message(c, readers.Resolve(o.Placeholder, o.PlaceholderFunc), "palettePlaceholder")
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
		return project(readers.Resolve(items, o.ItemsFunc), p.Query.Get(), scope.Get(), readers.Resolve(o.HostFiltered, o.HostFilteredFunc))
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
	dialog := paletteDialog{results: results, active: active, editor: editor.Element}
	choose := func(id string) {
		if live() && o.OnChoose != nil && results.Peek().selectable(id) {
			dialog.held = ui.Element{}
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
			dialog.held = ui.Element{}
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
		dialog.renderResults(geo, title, choose)
	}, func() {
		ui.ScrollView().Style(s.MinHeight(0), s.Padding(16), s.Dynamic(func() s.Attr {
			g := geo.Get()
			if g.fixed {
				return s.Grow(1)
			}
			return s.Height(min(160, max(0, g.h-94)))
		})).Children(func() {
			ui.Column().Style(s.MinWidth(0), s.Justify(s.Center), s.MinHeight(func() float32 {
				g := geo.Get()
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
						return message(c, readers.Resolve(o.LoadingText, o.LoadingTextFunc), "paletteLoading")
					}
					return message(c, readers.Resolve(o.EmptyText, o.EmptyTextFunc), "paletteEmpty")
				}).Role(ui.RoleStatus).Style(s.LineHeight(1.5), theme.Style(func(t *theme.Tokens) s.Attr { return s.Of(s.TextColor(t.Text.Muted), s.FontSize(t.Typography.Body)) }))
			})
		})
	})
	dialog.renderFooter(p, scopes, scope, o, live)
}

func keycap(label string) {
	shortcut.Kbd(label, shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: true}).AccessHidden(true)
}
