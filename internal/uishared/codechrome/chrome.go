package codechrome

import (
	"reflect"
	"sync"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PanelParts observes the mounted native find and go-to-line panels for a
// ViewWithPanels instance without maintaining a duplicate open/closed model.
type PanelParts struct {
	findSig    *ui.Signal[*editor.FindBar]
	lineSig    *ui.Signal[*editor.GoToLineBar]
	findOpen   *ui.Memo[bool]
	replacing  *ui.Memo[bool]
	goLineOpen *ui.Memo[bool]
	activeBar  ui.Element
	alive      bool
}

// FindOpen returns a reactive reader reporting whether the native find panel is open.
func (p *PanelParts) FindOpen() ui.Reader[bool] {
	if p == nil || p.findOpen == nil {
		return staticBoolReader(false)
	}
	return p.findOpen
}

// FindBar returns a reactive reader of the active native find bar handle, or nil when closed.
func (p *PanelParts) FindBar() ui.Reader[*editor.FindBar] {
	if p == nil || p.findSig == nil {
		return nilFindBarReader{}
	}
	return p.findSig
}

// Replacing returns a reactive reader reporting whether the native find panel
// is currently showing replacement controls.
func (p *PanelParts) Replacing() ui.Reader[bool] {
	if p == nil || p.replacing == nil {
		return staticBoolReader(false)
	}
	return p.replacing
}

// GoToLineOpen returns a reactive reader reporting whether the native go-to-line
// panel is open.
func (p *PanelParts) GoToLineOpen() ui.Reader[bool] {
	if p == nil || p.goLineOpen == nil {
		return staticBoolReader(false)
	}
	return p.goLineOpen
}

// PanelBounds returns the laid-out bounds of the active native find or
// go-to-line panel when mounted.
func (p *PanelParts) PanelBounds() ui.Rect {
	if p == nil || !p.alive || !p.activeBar.Valid() {
		return ui.Rect{}
	}
	r := p.activeBar.Bounds()
	if r.H > 0 {
		return r
	}
	return ui.Rect{}
}

type staticBoolReader bool

// Get returns the constant boolean value.
func (r staticBoolReader) Get() bool { return bool(r) }

// Peek returns the constant boolean value without tracking dependencies.
func (r staticBoolReader) Peek() bool { return bool(r) }

type nilFindBarReader struct{}

func (nilFindBarReader) Get() *editor.FindBar  { return nil }
func (nilFindBarReader) Peek() *editor.FindBar { return nil }

type panelDispatcher struct {
	origFind func(ui.Element, *editor.FindBar)
	origLine func(ui.Element, *editor.GoToLineBar)
	findFn   func(ui.Element, *editor.FindBar)
	lineFn   func(ui.Element, *editor.GoToLineBar)
	active   *PanelParts
}

var (
	panelDispatchMu  sync.Mutex
	panelDispatchers = map[*editor.State]*panelDispatcher{}
)

func isNilFuncValue(v reflect.Value) bool {
	return !v.IsValid() || (v.Kind() == reflect.Func && v.IsNil())
}

// SameFunc reports whether two callback values refer to the same function or
// closure instance (including both being nil). It distinguishes separate
// closures created from the same literal so wrapper mounts detect host hook
// replacements accurately.
func SameFunc(a, b any) bool {
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	aNil, bNil := isNilFuncValue(va), isNilFuncValue(vb)
	if aNil || bNil {
		return aNil && bNil
	}
	return va == vb
}

// ViewWithPanels mounts editor.View while observing the editor's native find
// and go-to-line panels reactively for the lifetime of the view. Repeated mounts
// of the same State share a single bounded dispatcher so renderer closures do
// not stack, old PanelParts are released, and host-installed renderers remain
// intact on unmount.
func ViewWithPanels(st *editor.State) (ui.Element, *PanelParts) {
	if st == nil {
		return ui.Element{}, &PanelParts{}
	}
	p := &PanelParts{
		findSig: ui.NewSignal[*editor.FindBar](nil).OwnedWrite(),
		lineSig: ui.NewSignal[*editor.GoToLineBar](nil).OwnedWrite(),
		alive:   true,
	}
	p.findOpen = ui.NewMemo(func() bool { return p.findSig.Get() != nil })
	p.replacing = ui.NewMemo(func() bool {
		f := p.findSig.Get()
		return f != nil && f.Replacing().Get()
	})
	p.goLineOpen = ui.NewMemo(func() bool { return p.lineSig.Get() != nil })

	panelDispatchMu.Lock()
	d := panelDispatchers[st]
	sameFind := d != nil && SameFunc(st.RenderFindBar, d.findFn)
	sameLine := d != nil && SameFunc(st.RenderGoToLine, d.lineFn)
	if !sameFind || !sameLine {
		// Start a new generation on first mount or when the host replaced
		// either hook so a wrapper delegating to the prior callback forwards
		// through the retired dispatcher's immutable delegate without recursing.
		origFind, origLine := st.RenderFindBar, st.RenderGoToLine
		if d != nil {
			if sameFind {
				origFind = d.origFind
			}
			if sameLine {
				origLine = d.origLine
			}
			d.active = nil
		}
		next := &panelDispatcher{origFind: origFind, origLine: origLine}
		next.findFn = func(bar ui.Element, f *editor.FindBar) {
			panelDispatchMu.Lock()
			cur := next.active
			panelDispatchMu.Unlock()
			if cur != nil && cur.alive {
				cur.findSig.Set(f)
				cur.activeBar = bar
				ui.OnCleanup(func() {
					if cur.findSig.Peek() == f {
						cur.findSig.Set(nil)
					}
					if cur.activeBar == bar {
						cur.activeBar = ui.Element{}
					}
				})
			}
			if next.origFind != nil {
				next.origFind(bar, f)
			} else {
				editor.DefaultFindBar(bar, f)
			}
		}
		next.lineFn = func(bar ui.Element, g *editor.GoToLineBar) {
			panelDispatchMu.Lock()
			cur := next.active
			panelDispatchMu.Unlock()
			if cur != nil && cur.alive {
				cur.lineSig.Set(g)
				cur.activeBar = bar
				ui.OnCleanup(func() {
					if cur.lineSig.Peek() == g {
						cur.lineSig.Set(nil)
					}
					if cur.activeBar == bar {
						cur.activeBar = ui.Element{}
					}
				})
			}
			if next.origLine != nil {
				next.origLine(bar, g)
			} else {
				editor.DefaultGoToLine(bar, g)
			}
		}
		d = next
		st.RenderFindBar = d.findFn
		st.RenderGoToLine = d.lineFn
		panelDispatchers[st] = d
	}
	d.active = p
	panelDispatchMu.Unlock()

	ui.OnCleanup(func() {
		p.alive = false
		p.activeBar = ui.Element{}
		p.findSig.Set(nil)
		p.lineSig.Set(nil)

		panelDispatchMu.Lock()
		if cur, ok := panelDispatchers[st]; ok && cur == d && cur.active == p {
			cur.active = nil
			if SameFunc(st.RenderFindBar, cur.findFn) {
				st.RenderFindBar = cur.origFind
			}
			if SameFunc(st.RenderGoToLine, cur.lineFn) {
				st.RenderGoToLine = cur.origLine
			}
			delete(panelDispatchers, st)
		}
		panelDispatchMu.Unlock()
	})

	var el ui.Element
	readers.Untrack(func() {
		el = editor.View(st)
	})
	return el, p
}

// Bind synchronizes toolbar buttons with the active native find, replace, and
// go-to-line panels.
func (p *PanelParts) Bind(st *editor.State, find, replace, line ui.Element) {
	if p == nil || !p.alive || st == nil {
		return
	}
	bindTool := func(btn ui.Element, active ui.Reader[bool], onClick func()) {
		if !btn.Valid() {
			return
		}
		btn.Checked(active.Get).Expanded(active.Get)
		StyleActiveToolWhen(btn, active.Get, .1)
		btn.OnClick(func() {
			if p.alive {
				onClick()
			}
		})
	}
	bindTool(find, p.FindOpen(), func() {
		if f := p.findSig.Peek(); f != nil {
			f.Close()
			return
		}
		if l := p.lineSig.Peek(); l != nil {
			l.Close()
		}
		st.Run(editor.Find)
	})
	bindTool(replace, p.Replacing(), func() {
		if f := p.findSig.Peek(); f != nil && f.Replacing().Peek() {
			f.Close()
			return
		}
		if l := p.lineSig.Peek(); l != nil {
			l.Close()
		}
		st.Run(editor.FindReplace)
	})
	bindTool(line, p.GoToLineOpen(), func() {
		if l := p.lineSig.Peek(); l != nil {
			l.Close()
			return
		}
		if f := p.findSig.Peek(); f != nil {
			f.Close()
		}
		st.Run(editor.GoToLine)
	})
}

// OverlayFindBar builds the shared find controls anchored to the host's
// top-end corner, clear of the vertical scrollbar gutter and capped to the
// smaller of hostWidth (when positive) and the window width.
func OverlayFindBar(bar ui.Element, f *editor.FindBar, hostWidth ui.Reader[float32]) {
	PanelRenderer{}.OverlayFindBar(bar, f, hostWidth)
}

// OverlayFindBar renders the anchored find panel with document-bound actions.
func (p PanelRenderer) OverlayFindBar(bar ui.Element, f *editor.FindBar, hostWidth ui.Reader[float32]) {
	p.EditorFindBar(bar, f, hostWidth, nil)
}

// EditorFindBar also notifies the editor of explicit match navigation,
// including a step back to the only match.
func (p PanelRenderer) EditorFindBar(bar ui.Element, f *editor.FindBar, hostWidth ui.Reader[float32], step func()) (*ui.TextInputElement, ui.Element) {
	c := ui.Current()
	winSize := c.Size()
	var widthReader ui.Reader[float32]
	if !readers.IsNil(hostWidth) {
		widthReader = hostWidth
	}
	panel := findSurface(ui.Column()).Style(s.Width(s.Fill))
	tokens := paintutil.ObserveTheme(panel)
	panel.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		return tok.Shadow.Card.Attr()
	}))

	if bar.Valid() {
		// The native bar survives closing and reopening its contents. Apply
		// constants from this panel's watch so the bar keeps one style layer.
		bar.Style(s.Position(s.Absolute), s.Attach(s.AnchorTopEnd, s.AnchorTopEnd), s.Margin(0))
		type anchor struct{ top, end, width float32 }
		readers.WatchFunc(func() anchor {
			tok := tokens.Get()
			var t *ui.Theme
			if tok != nil {
				t = tok.Native
			}
			topInset := float32(4)
			rightInset := float32(14)
			if t != nil {
				topInset = t.Space(1)
				if t.ScrollbarStyle.TrackWidth > 0 {
					rightInset = max(rightInset, t.ScrollbarStyle.TrackWidth+4)
				}
			}
			winW := winSize.Get().Width
			hw := winW
			if widthReader != nil {
				if w := widthReader.Get(); w > 0 {
					if hw <= 0 || w < hw {
						hw = w
					}
				}
			}
			const leftSafe = float32(6)
			const maxPanelW = float32(360)
			panelW := min(maxPanelW, max(float32(0), hw-2-rightInset-leftSafe))
			return anchor{topInset, rightInset, panelW}
		}, func(a, _ anchor) {
			bar.Style(s.Top(a.top), s.InsetEnd(a.end), s.Width(a.width), s.MaxWidth(a.width))
		}, func(a, b anchor) bool { return a == b })
	}
	return p.buildFindBar(panel, f, findLayout{}, step, func(b ui.Element, run func()) { p.action(b, run) }), panel
}

// DockedFindBar renders the shared find controls as a full-width strip docked
// above a read-only code viewport, wrapping between one and two rows via flex
// layout without remounting the query field.
func (p PanelRenderer) DockedFindBar(f *editor.FindBar, topBorder bool) ui.Element {
	if f == nil {
		return ui.Element{}
	}
	panel := findStrip(topBorder, nil).Role(ui.RoleGroup).Label(i18n.Live(ui.Current(), "codeBlockFind"))
	p.buildFindBar(panel, f, findLayout{reader: true}, nil, nil)
	return panel
}

// DiffFindBar keeps the native bar's keyboard and replacement bindings
// in a strip spanning both sides of a comparison.
func DiffFindBar(f *editor.FindBar, split bool, docked func() bool, refocus bool, bindReplace func(ui.Element, func()), replaceAll, closeFind, relayout func()) ui.Element {
	panel := findStrip(false, docked)
	field := PanelRenderer{}.buildFindBar(panel, f, findLayout{split: split, docked: docked, relayout: relayout, replaceAll: replaceAll, closeFind: closeFind}, nil, bindReplace)
	if refocus {
		field.AutoFocus(ui.FocusOptions{PreventScroll: true})
	}
	return panel
}

func findStrip(topBorder bool, docked func() bool) ui.Element {
	panel := ui.Column().
		Style(s.Width(s.Fill), s.MinWidth(0), s.Shrink(0), s.Cursor(s.CursorDefault)).
		OnPointer(func(ui.PointerEvent) {})
	tokens := paintutil.ObserveTheme(panel)
	panel.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		if docked != nil && !docked() {
			return findSurfaceStyle(tok)
		}
		surface := tok.Surface.Raised
		if tok.Native != nil {
			surface = tok.Native.Surface
		}
		var topBW float32
		if topBorder {
			topBW = theme.BorderWidthBase
		}
		return s.Of(
			s.Background(surface),
			s.BorderWidth(topBW, 0, theme.BorderWidthBase, 0),
			s.BorderColor(tok.Border.Hairline),
			s.Padding(theme.SpaceMicro, theme.SpaceTight),
		)
	}))
	return panel
}

func findStepKey(key ui.Key, mods ui.Modifiers) bool {
	if ui.Cmd == ui.Super {
		return key == ui.KeyG && mods&^ui.Shift == ui.Cmd
	}
	return key == ui.KeyF3 && mods&^ui.Shift == 0
}

func handleFindStepKey(k ui.KeyEvent, f *editor.FindBar) bool {
	if !findStepKey(k.Key, k.Mods) {
		return false
	}
	if k.Mods&ui.Shift != 0 {
		f.Previous()
	} else {
		f.Next()
	}
	return true
}

func (p PanelRenderer) findOptionToggle(c *ui.Context, tokens ui.Reader[*theme.Tokens], labelKey, mark string, on *ui.Signal[bool]) {
	labelFn := i18n.Live(c, labelKey)
	b := buttonpkg.StyleButton(ui.ToggleBase(on), quietIconStyle).
		KeepFocus().Label(labelFn).Tooltip(labelFn)
	StyleActiveToolWhen(b, on, .12)
	p.action(b, func() {
		on.Set(!on.Peek())
		b.SetChanged()
	})
	b.Style(s.Shrink(0), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Text(mark).Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(s.FontSize(tok.Typography.Micro), s.FontWeight(s.Medium))
		}))
	})
}

type findLayout struct {
	split      bool
	closeFind  func()
	replaceAll func()
	reader     bool
	docked     func() bool
	relayout   func()
}

func (l findLayout) rowStyle(floating, docked s.Attr) s.Attr {
	if l.docked == nil {
		return floating
	}
	return s.Dynamic(func() s.Attr {
		if l.docked() {
			return docked
		}
		return floating
	})
}

func (p PanelRenderer) buildFindBar(panel ui.Element, f *editor.FindBar, layout findLayout, step func(), bindReplace func(ui.Element, func())) *ui.TextInputElement {
	c := ui.Current()
	winHidden := c.WindowHidden()
	alive := true
	ui.OnCleanup(func() { alive = false })

	tokens := paintutil.ObserveTheme(panel)
	closeFind := layout.closeFind
	if closeFind == nil {
		closeFind = f.Close
	}
	bindVisiblePanelFocus(panel, closeFind)

	hub := overlay.NewInputHub()
	var queryEl *ui.TextInputElement
	var replaceEl *ui.TextInputElement
	var retireMark bool
	var queryKeys *overlay.PreeditTracker

	previous, next := f.Previous, f.Next
	if step != nil {
		previous = func() { f.Previous(); step() }
		next = func() { f.Next(); step() }
		// Leave dispatch to the native fields and bar. Buttons report only
		// accepted activations, regardless of pointer or keyboard input.
		mount.ObserveInput(panel, func(ev ui.InputEvent) {
			if ev.Kind != ui.InputKeyDown || winHidden.Peek() {
				return
			}
			if findStepKey(ev.Key, ev.Mods) || ev.Key == ui.KeyEnter && queryEl.Element.Focused() && !queryKeys.Marked() {
				step()
			}
		})
	}

	if layout.reader {
		panel.OnKey(func(k ui.KeyEvent) bool {
			if winHidden.Peek() {
				return true
			}
			if queryKeys != nil && queryKeys.Marked() && queryEl != nil && queryEl.Valid() && ui.Untrack(queryEl.Element.Focused) {
				if k.Key == ui.KeyTab || k.Key == ui.KeyEnter || k.Key == ui.KeyEscape ||
					(k.Key == ui.KeyF && k.Mods == ui.Cmd) ||
					(k.Key == ui.KeyG && k.Mods == ui.Ctrl) {
					return true
				}
			}
			if k.Key == ui.KeyF && k.Mods == ui.Cmd {
				if queryEl != nil && queryEl.Valid() {
					queryEl.Element.Focus()
					queryEl.SetTextSelection(0, utf8.RuneCountInString(f.Query().Peek()))
				}
				return true
			}
			return handleFindStepKey(k, f)
		})
	}

	closeBtn := func() {
		p.action(QuietTool(i18n.Live(c, "codeBlockCloseFind"), icons.X()).Style(s.Shrink(0)), closeFind)
	}
	renderToggles := func() {
		p.findOptionToggle(c, tokens, "codeBlockMatchCase", "Aa", f.CaseSensitive())
		p.findOptionToggle(c, tokens, "codeBlockWholeWord", "ab", f.WholeWord())
		p.findOptionToggle(c, tokens, "codeBlockRegex", ".*", f.Regexp())
		p.findOptionToggle(c, tokens, "codeBlockInSelection", "[ ]", f.InSelection())
	}
	renderStatusAndNav := func() {
		statusStyle := []s.Attr{
			s.Grow(1),
			s.MinWidth(0),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.FontFeatures("tnum"),
			panelCaption(tokens),
		}
		if layout.reader || layout.docked != nil {
			statusStyle = append(statusStyle, s.TextAlign(s.End), s.Padding(0, 4))
		}
		// Native status strings use the locale at editor mount. Keep the
		// finder as the source of counts while following the window locale.
		status := ui.NewMemo(func() string {
			raw := f.Status().Get()
			locale := i18n.ResolveLocaleIn(c)
			if f.Invalid().Get() {
				return i18n.TextFor(locale, "codeFindInvalid", nil)
			}
			if raw == "" {
				return ""
			}
			n, current := f.Matches()
			if n == 0 {
				return i18n.TextFor(locale, "codeFindNone", nil)
			}
			if current >= n {
				return i18n.TextFor(locale, "messageNavMatches", map[string]any{"count": n})
			}
			key := "codeFindCount"
			if n >= 100000 && !layout.split {
				key = "codeFindMore"
			}
			return i18n.TextFor(locale, key, map[string]any{"current": current + 1, "total": n})
		}).Get
		ui.Text(status).Role(ui.RoleStatus).Tooltip(status).Style(statusStyle...)
		p.action(QuietTool(i18n.Live(c, "codeBlockPrevious"), icons.ArrowUp()).Style(s.Shrink(0)), previous)
		p.action(QuietTool(i18n.Live(c, "codeBlockNext"), icons.ArrowDown()).Style(s.Shrink(0)), next)
		if layout.reader {
			closeBtn()
		}
	}

	panel.Children(func() {
		if layout.reader {
			hub.Wrap(func() {
				queryEl = panelField(f.Query(), "codeBlockQuery")
				queryEl.Element.Style(s.Basis(96), s.Grow(100), s.Shrink(1), s.MinWidth(0))
				queryKeys = p.bindPanelInput(queryEl, hub, f.QueryInput, closeFind)
				ui.Row().Style(
					s.Basis(294), s.Grow(1), s.Shrink(1), s.MinWidth(0),
					s.Wrap(true), s.GapY(4), s.GapX(4), s.Align(s.Center),
				).Children(func() {
					ui.Row().Style(s.Gap(2), s.Shrink(0), s.Align(s.Center)).Children(renderToggles)
					ui.Row().Style(s.Basis(80), s.Grow(1), s.Shrink(1), s.MinWidth(76), s.Gap(2), s.Align(s.Center), s.Justify(s.End)).Children(renderStatusAndNav)
				})
			}).Style(s.Direction(s.Horizontal), s.Wrap(true), s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.GapY(4), s.GapX(6))
			return
		}
		row := s.Of(s.Width(s.Fill), s.MinWidth(0))
		group := s.Of(s.Direction(s.Vertical), s.Width(s.Fill), s.MinWidth(0), s.Gap(4))
		if layout.docked != nil {
			row = layout.rowStyle(row, s.Of(s.Basis(200), s.Grow(1), s.MinWidth(0)))
			group = layout.rowStyle(group, s.Of(s.Direction(s.Horizontal), s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(4), s.Wrap(true)))
		}
		hub.Wrap(func() {
			ui.Row().Style(row, s.Gap(4), s.Align(s.Center)).Children(func() {
				queryEl = panelField(f.Query(), "codeBlockQuery")
				queryEl.Element.Style(s.Grow(1))
				queryKeys = p.bindPanelInput(queryEl, hub, f.QueryInput, closeFind)
				// State.Refresh can change permissions without publishing text,
				// selection or replacement mode.
				canReplace := ui.NewSignal(f.CanReplace())
				var replaceMode ui.Element
				ui.AfterFrame(func() {
					allowed := f.CanReplace()
					if allowed == canReplace.Peek() {
						return
					}
					if !allowed && replaceMode.Valid() && replaceMode.Focused() {
						queryEl.Element.Focus(ui.FocusOptions{PreventScroll: true})
					}
					canReplace.Set(allowed)
					if layout.relayout != nil {
						layout.relayout()
					}
				})
				ui.Show(canReplace, func() {
					replaceMode = QuietTool(i18n.Live(c, "codeEditorReplace"), icons.Replace())
					replaceMode.Checked(f.Replacing()).Expanded(f.Replacing())
					StyleActiveToolWhen(replaceMode, f.Replacing(), .12)
					p.action(replaceMode, func() {
						rep := f.Replacing()
						rep.Set(!rep.Peek())
					})
				})
				closeBtn()
			})

			ui.Row().Style(row, s.Gap(2), s.Align(s.Center)).Children(func() {
				renderToggles()
				renderStatusAndNav()
			})

			replacement := func() {
				el := panelField(f.Replacement(), "codeEditorReplacement")
				replaceEl = el
				ui.OnCleanup(func() {
					if replaceEl == el {
						replaceEl = nil
					}
				})
				el.Element.Style(layout.rowStyle(s.Width(s.Fill), s.Of(s.Basis(96), s.Grow(1), s.Shrink(1))))
				replaceKeys := p.bindPanelInput(el, hub, f.ReplacementInput, closeFind)
				replaceAll := f.ReplaceAll
				if layout.replaceAll != nil {
					replaceAll = layout.replaceAll
					replaceKeys.OnShortcut(el.Element, ui.Cmd, ui.KeyEnter, replaceAll)
				}

				if queryKeys != nil && queryEl != nil {
					queryKeys.OnShortcut(queryEl.Element, 0, ui.KeyTab, func() {
						if !winHidden.Peek() && el.Valid() {
							el.Element.Focus()
						}
					})
					replaceKeys.OnShortcut(el.Element, ui.Shift, ui.KeyTab, func() {
						if !winHidden.Peek() && queryEl.Valid() {
							queryEl.Element.Focus()
						}
					})
				}

				ui.Row().Style(s.Gap(6)).Children(func() {
					replaceButton := func(key string, action func()) {
						bindReplace(buttonpkg.Button(i18n.Live(c, key), buttonpkg.Options{
							Style: buttonpkg.Style{Variant: buttonpkg.Quiet, Size: buttonpkg.Compact},
						}).KeepFocus(), action)
					}
					replaceButton("codeEditorReplaceOne", f.Replace)
					replaceButton("codeEditorReplaceAll", replaceAll)
				})
			}
			ui.Show(func() bool {
				open := f.Replacing().Get()
				// Check before the replacement input is removed and loses its mark.
				retireMark = !open && replaceEl != nil && ui.Untrack(replaceEl.Composing)
				return open
			}, func() {
				if layout.docked != nil {
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4),
						layout.rowStyle(s.Direction(s.Vertical), s.Of(s.Wrap(true), s.Align(s.Center)))).Children(replacement)
				} else {
					replacement()
				}
			})
		}).Style(group)
	})

	// Return focus to the query field when replacement collapses while open.
	repInit := false
	ui.Watch(f.Replacing().Get, func(replacing, prev bool) {
		if !repInit {
			repInit = true
			return
		}
		if prev && !replacing {
			c.Post(func() {
				if alive && !retireMark && !winHidden.Peek() && queryEl != nil && queryEl.Valid() && !f.Replacing().Peek() {
					if panel.Valid() && (panel.FocusWithin() || (!c.Root().FocusWithin() && !c.FocusInOverlay())) {
						queryEl.Element.Focus(ui.FocusOptions{PreventScroll: true})
					}
				}
			})
		} else if !prev && replacing {
			c.Post(func() {
				if alive && !winHidden.Peek() && replaceEl != nil && replaceEl.Valid() && f.Replacing().Peek() {
					replaceEl.Element.Focus()
					replaceEl.SetTextSelection(0, utf8.RuneCountInString(f.Replacement().Peek()))
				}
			})
		}
	})
	return queryEl
}

// findSurface applies the shared compact native find panel appearance.
// Positioning, content, focus and search behavior remain with the caller.
func findSurface(bar ui.Element) ui.Element {
	if !bar.Valid() {
		return bar
	}
	tokens := paintutil.ObserveTheme(bar)
	bar.Style(s.Dynamic(func() s.Attr { return findSurfaceStyle(tokens.Get()) }))
	return bar
}

func panelCaption(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		muted := tok.Text.Muted
		if tok.Native != nil {
			muted = tok.Native.TextMuted
		}
		return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(muted))
	})
}

func findSurfaceStyle(tok *theme.Tokens) s.Attr {
	return s.Of(
		s.Direction(s.Vertical), s.MinWidth(0), s.MaxWidth(500), s.Padding(6), s.Gap(4),
		panelSurface(tok),
	)
}

func panelSurface(tok *theme.Tokens) s.Attr {
	surface, border, radius := tok.Surface.Raised, tok.Border.Base, tok.Radius.Control
	if tok.Native != nil {
		surface, border, radius = tok.Native.Surface, tok.Native.Border, max(tok.Native.Radius, 0)
	}
	return s.Of(
		s.Background(surface), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(border), s.Radius(radius),
	)
}
