package taginput

import (
	"slices"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	suggestionPopupEdge   float32 = 4
	suggestionPopupMinGap float32 = 6
)

// suggestionBox owns the native editor buffer and frame-anchored suggestion
// popup state. Choosing a row clears the private buffer through native editing
// so undo restores the query while the host draft stays readable for validation.
type suggestionBox struct {
	input     *ui.TextInputElement
	text      *ui.Signal[string]
	open      *ui.Signal[bool]
	activeKey *ui.Signal[string]
	activeSel *ui.Selector[string]
	start     int
	quiet     *string
	onText    func(string)
	panel     ui.Element
	list      *ui.ListElement[string, string]
	draftGen  uint64
	lastPtr   ui.Point
	hasPtr    bool
}

func bindSuggestions(in *ui.TextInputElement, draft, text *ui.Signal[string]) *suggestionBox {
	activeKey := ui.NewSignal("").OwnedWrite()
	cb := &suggestionBox{
		input:     in,
		text:      text,
		open:      ui.NewSignal(false).OwnedWrite(),
		activeKey: activeKey,
		activeSel: ui.NewSelector(activeKey),
		draftGen:  1,
	}
	cb.input.Role(ui.RoleComboBox).Expanded(cb.open)
	// Use unconditional equality so same-batch host rejection restoring the
	// prior draft still reconciles the editor buffer.
	readers.WatchFunc(draft.Get, func(v, _ string) {
		cb.draftGen++
		if text.Peek() != v {
			text.Set(v)
		}
	}, nil)
	// Follow native clears and history changes too. Watch sees the result
	// of the complete action, including any host replacement in OnChange.
	ui.Watch(text.Get, func(v, _ string) {
		if draft.Peek() != v {
			draft.Set(v)
		}
		if cb.onText != nil {
			cb.onText(v)
		}
	})
	return cb
}

func (cb *suggestionBox) close() {
	cb.start = 0
	cb.activeKey.Set("")
	cb.open.Set(false)
}

func (cb *suggestionBox) setQuiet(c *ui.Context, v string) {
	cb.quiet = &v
	c.Post(func() {
		if cb.quiet == &v {
			cb.quiet = nil
		}
	})
}

func (cb *suggestionBox) clearEditorQuiet(c *ui.Context) {
	cur := cb.text.Peek()
	if cur == "" {
		return
	}
	cb.setQuiet(c, "")
	if cb.input != nil && cb.input.Valid() {
		cb.input.ReplaceText(0, utf8.RuneCountInString(cur), "")
	} else {
		cb.text.Set("")
	}
}

func (cb *suggestionBox) syncTextQuiet(c *ui.Context, want string) {
	if cb.text.Peek() == want {
		return
	}
	cb.setQuiet(c, want)
	cb.text.Set(want)
}

func wireSuggestionPopup(
	c *ui.Context,
	cb *suggestionBox,
	root, field ui.Element,
	tokens ui.Reader[*theme.Tokens],
	edits *tagEdits,
	directory func() []string,
	source ui.Reader[[]string],
	editableMemo, ownUnavailMemo ui.Reader[bool],
	composingNow func() bool, escape *mount.EscapePress,
) {
	selected := selectedIdentities(edits.values)
	keys := suggestionKeys(source, edits.draft, selected)
	dirReader := mount.WatchDirection(c, field)

	var popupGuard func() bool

	// Close the popup immediately whenever completion turns off, the field
	// becomes disabled/read-only/hidden, or an IME composition starts.
	ui.Watch(func() bool {
		return cb.open.Get() && (!edits.completion.Get() || !editableMemo.Get() || cb.input.Composing())
	}, func(close, _ bool) {
		if close {
			cb.close()
		}
	})

	syncHighlight := func(rows []string) {
		if !cb.open.Peek() || len(rows) == 0 {
			cb.activeKey.Set("")
			return
		}
		switch {
		case cb.start > 0:
			cb.activeKey.Set(rows[0])
		case cb.start < 0:
			cb.activeKey.Set(rows[len(rows)-1])
		default:
			if key := cb.activeKey.Peek(); key != "" && !slices.Contains(rows, key) {
				cb.activeKey.Set("")
			}
		}
		cb.start = 0
	}
	ui.Watch(func() bool {
		return selected.Get()[fold(strings.TrimSpace(edits.draft.Get()))]
	}, func(duplicate, _ bool) {
		if duplicate && cb.open.Peek() {
			cb.start = 0
			cb.activeKey.Set("")
		}
	})
	ui.Effect(func() {
		if cb.open.Get() && edits.completion.Get() {
			rows := keys.Get()
			if len(rows) == 0 && edits.duplicate.Get() != "" {
				cb.close()
				return
			}
			syncHighlight(rows)
		}
	})
	chooseRow := func(key string) {
		guardOK := popupGuard == nil || popupGuard()
		cb.close()
		if !edits.canEdit() || composingNow() || !guardOK {
			return
		}
		if !validSuggestion(key, directory(), edits.values.Peek(), edits.draft.Peek()) {
			return
		}
		// Record an undoable clear on the native editor before committing, then
		// reconcile with whatever draft the host callback left behind.
		cb.clearEditorQuiet(c)
		defer func() { cb.syncTextQuiet(c, edits.draft.Peek()) }()
		value, _ := suggestionValue(key)
		edits.commit(value, true)
	}

	cb.onText = func(v string) {
		if q := cb.quiet; q != nil {
			cb.quiet = nil
			if *q == v {
				return
			}
		}
		if !cb.input.Valid() || !ui.Untrack(cb.input.Focused) || !editableMemo.Peek() || !edits.completion.Peek() || composingNow() {
			return
		}
		query := strings.TrimSpace(v)
		if query != "" && !cb.open.Peek() {
			cb.open.Set(true)
		}
		// A duplicate still needs Enter for feedback, even when a longer
		// match was highlighted for the preceding prefix.
		if query == "" || selected.Peek()[fold(query)] {
			cb.start = 0
			cb.activeKey.Set("")
			return
		}
		cb.start = 1
		syncHighlight(keys.Peek())
	}

	openFromClick := func() {
		if !cb.open.Peek() && editableMemo.Peek() && edits.completion.Peek() && !composingNow() {
			cb.start = 0
			cb.activeKey.Set("")
			cb.open.Set(true)
		}
	}
	cb.input.OnClick(openFromClick)
	field.OnClick(func() {
		cb.input.Focus()
		openFromClick()
	})

	cb.input.OnFocus(func(on bool) {
		if !on {
			cb.close()
		}
	})

	cb.input.OnTextKey(func(k ui.TextKey) bool {
		if k.Mods != 0 || composingNow() {
			return false
		}
		if !edits.completion.Peek() || !editableMemo.Peek() {
			return false
		}
		switch k.Key {
		case ui.KeyDown, ui.KeyUp, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown:
			if !cb.open.Peek() {
				if k.Key != ui.KeyDown && k.Key != ui.KeyUp {
					return false
				}
				cb.start = 1
				if k.Key == ui.KeyUp {
					cb.start = -1
				}
				cb.open.Set(true)
				syncHighlight(keys.Peek())
				return true
			}
			rows := keys.Peek()
			if len(rows) == 0 {
				return false
			}
			cb.start = 0
			at := slices.Index(rows, cb.activeKey.Peek())
			last := len(rows) - 1
			step := 1
			if (k.Key == ui.KeyPageUp || k.Key == ui.KeyPageDown) && cb.list != nil {
				first, end := cb.list.Visible()
				step = max(1, end-first-1)
			}
			switch k.Key {
			case ui.KeyHome:
				at = 0
			case ui.KeyEnd:
				at = last
			case ui.KeyUp, ui.KeyPageUp:
				if at < 0 {
					at = last
				} else {
					at = max(0, at-step)
				}
			default:
				if at < 0 {
					at = 0
				} else {
					at = min(last, at+step)
				}
			}
			cb.activeKey.Set(rows[at])
			if cb.list != nil {
				cb.list.ScrollTo(at, 0)
			}
			return true
		case ui.KeyEnter:
			if cb.open.Peek() {
				if key := cb.activeKey.Peek(); key != "" && slices.Contains(keys.Peek(), key) {
					chooseRow(key)
					return true
				}
			}
		case ui.KeyEscape:
			if cb.open.Peek() {
				escape.Take()
				cb.close()
				return true
			}
		}
		return false
	})

	ui.Effect(func() {
		if cb.activeKey.Get() == "" && cb.input.Valid() {
			cb.input.ActiveDescendant(ui.Element{})
		}
	})

	ui.Show(cb.open, func() {
		// Mount anchor availability watcher only while the popup is open so
		// restoring a disabled ancestor never inherits a stale probe reading.
		g := overlay.WatchAnchorWith(field, overlay.WatchAnchorOptions{
			Disabled: ownUnavailMemo,
			Discard: func() {
				cb.close()
			},
		})
		popupGuard = g
		ui.OnCleanup(func() {
			popupGuard = nil
		})

		// Leave the duplicate status visible while the other matches stay open.
		ui.Dynamic(func() {
			anchor := field
			if edits.duplicate.Get() != "" {
				anchor = root
			}
			ui.AttachTo(anchor, ui.Placement{
				Side:       ui.SideBottom,
				Align:      s.Start,
				Offset:     suggestionPopupMinGap,
				EdgeMargin: suggestionPopupEdge,
				MatchWidth: true,
			}, func(panel ui.Element) {
				cb.panel = panel
				if cb.input.Valid() {
					cb.input.Controls(panel)
				}
				ui.OnCleanup(func() {
					if cb.panel == panel {
						cb.panel = ui.Element{}
						cb.hasPtr = false
						if cb.input.Valid() {
							cb.input.ActiveDescendant(ui.Element{})
						}
					}
				})

				panel.Role(ui.RoleListBox).KeepFocus()
				panel.OnHover(func(in bool) {
					if !in && cb.panel == panel {
						cb.hasPtr = false
					}
				})
				mount.MirrorDirection(panel, dirReader)
				paintutil.FloatingSurface(panel, tokens).
					Style(
						s.MinWidth(0),
						s.Padding(4),
					)

				panel.OnPressOutside(func() {
					if cb.open.Peek() {
						cb.close()
					}
				})
				panel.OverlayShortcut(0, ui.KeyEscape, func() {
					if cb.open.Peek() && !composingNow() {
						escape.Take()
						cb.close()
					}
				})

				ui.Show(func() bool { return len(keys.Get()) != 0 }, func() {
					cb.mountList(c, keys, tokens, editableMemo, chooseRow)
				})
				ui.Show(func() bool { return len(keys.Get()) == 0 }, func() {
					msg := ui.NewMemo(i18n.Live(c, "selectEmpty"))
					ui.Text(msg.Get).Style(
						paintutil.BodySize(tokens),
						s.Padding(8, 12),
						paintutil.MutedText(tokens),
					)
					if message := msg.Peek(); message != "" {
						c.Announce(message)
					}
				})
			})
		})
	})
}

func (cb *suggestionBox) mountList(c *ui.Context, keys *ui.Memo[[]string], tokens ui.Reader[*theme.Tokens], editableMemo ui.Reader[bool], chooseRow func(string)) {
	var selectedRow paintutil.SelectedRow
	winSize := c.Size()
	list := ui.List(keys.Get, func(k string) string { return k }, func(key string, r ui.ListRow) {
		r.Element().Role(ui.RoleNone)
		value, create := suggestionValue(key)
		selected := func() bool { return cb.activeSel.Is(key) }
		item := ui.Row().Role(ui.RoleOption).KeepFocus().
			Checked(selected).
			Style(
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					if selected() {
						return selectedRow.Style(tok)
					}
					return tok.Recipes.TreeRow
				}),
				s.Width(s.Percent(100)), s.MinWidth(0), s.Padding(7, 11),
			)
		ui.Effect(func() { item.PositionInSet(r.Index()+1, len(keys.Get())) })
		var createLabel func() string
		if create {
			createLabel = func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "tagInputCreate", map[string]any{"label": value})
			}
			item.Label(createLabel)
		} else {
			item.Label(value)
		}
		ui.Effect(func() {
			if selected() && cb.input.Valid() {
				cb.input.ActiveDescendant(item)
			}
		})
		item.OnPointerMove(func(x, y float32) {
			if !editableMemo.Peek() {
				return
			}
			wx, wy := item.LocalToWindow(x, y)
			if cb.hasPtr && !overlay.PointerMoved(wx, wy, cb.lastPtr.X, cb.lastPtr.Y, 0.001) {
				return
			}
			cb.lastPtr, cb.hasPtr = ui.Point{X: wx, Y: wy}, true
			cb.start = 0
			cb.activeKey.Set(key)
		})

		// GuardTargetRelease installs OnPointer, so a horizontal touch drag
		// stays with the row instead of being cancelled by the scroller.
		const dragSlop = 8
		var origin ui.Point
		var dragged bool
		item.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				origin, dragged = ev.Window, false
			case ui.PointerMove, ui.PointerRelease:
				if overlay.PointerMoved(ev.Window.X, ev.Window.Y, origin.X, origin.Y, dragSlop) {
					dragged = true
				}
			}
		})
		blocked := mount.GuardTargetRelease(item, func() func() bool {
			gen := cb.draftGen
			return func() bool { return !dragged && gen == cb.draftGen && item.Valid() && cb.open.Peek() }
		})
		item.OnClick(func() {
			if !blocked() {
				chooseRow(key)
			}
		})
		item.Children(func() {
			var textEl ui.Element
			if createLabel != nil {
				textEl = ui.Text(createLabel)
			} else {
				textEl = ui.Text(value)
			}
			textEl.
				Style(
					paintutil.BodySize(tokens),
					s.MinWidth(0),
					s.LineHeight(1.5),
				).
				AccessHidden(true)
		})
	})

	list.Element.OnKey(func(ui.KeyEvent) bool { return false })
	list.Role(ui.RoleNone).RowStyle(s.Radius(0)).EstimatedRowHeight(37).KeepOffset(true).KeepFocus().Style(
		s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Shrink(1),
		s.MaxHeight(func() s.Length {
			h := winSize.Get().Height
			return s.Px(min(float32(280), max(float32(64), h-40)))
		}))
	cb.list = list
	ui.OnCleanup(func() {
		if cb.list == list {
			cb.list = nil
		}
	})
	var kept [1]int
	keep := func() []int {
		if kept[0] < 0 {
			return nil
		}
		return kept[:]
	}
	var viewport ui.Rect
	// Applying a new item set resets pending list scrolls. Reveal
	// the retained selection once the new ordering has been laid out.
	reveal := false
	ui.Effect(func() {
		_ = keys.Get()
		reveal = true
	})
	ui.Effect(func() {
		rows := keys.Get()
		key := cb.activeKey.Get()
		at := -1
		if key != "" {
			at = slices.Index(rows, key)
		}
		kept[0] = at
		list.Keep(keep)
	})
	ui.AfterFrame(func() {
		if bounds := list.LayoutBounds(); reveal || bounds != viewport {
			reveal = false
			viewport = bounds
			if kept[0] >= 0 {
				list.ScrollTo(kept[0], 0)
			}
		}
	})
}
