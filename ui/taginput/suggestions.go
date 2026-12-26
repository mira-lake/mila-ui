package taginput

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	suggestionPopupEdge      float32 = 4
	suggestionPopupMinGap    float32 = 6
	suggestionPopupRingClear float32 = 2
	suggestionPopupHaloWidth float32 = 2
)

func suggestionPopupGap(tok *theme.Tokens) float32 {
	if tok == nil {
		return suggestionPopupMinGap
	}
	ringOutset := max(float32(0), tok.Focus.Offset+tok.Focus.Width-theme.BorderWidthBase)
	if _, halo := tok.PaintedFocusColors(false); halo.A > 0 {
		ringOutset += suggestionPopupHaloWidth
	}
	return max(suggestionPopupMinGap, ringOutset+suggestionPopupRingClear)
}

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
	rowEls    map[string]ui.Element
	scrollKey string
	scrollRow ui.Element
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
	cb.scrollKey = ""
	cb.scrollRow = ui.Element{}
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

func (cb *suggestionBox) setActive(key string) {
	cb.scrollKey = ""
	cb.scrollRow = ui.Element{}
	cb.activeKey.Set(key)
	if key != "" {
		if row, ok := cb.rowEls[key]; ok && row.Valid() {
			row.ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
	}
}

type suggestionRow struct {
	value  string
	create bool
}

func (r suggestionRow) key() string {
	if r.create {
		return "create:" + r.value
	}
	return "candidate:" + r.value
}

// fold returns a representative of each rune's EqualFold class. Using the
// same fold for substrings and identity keeps the first directory spelling.
func fold(value string) string {
	return strings.Map(func(r rune) rune {
		if r > unicode.MaxASCII {
			first := r
			for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
				first = min(first, next)
			}
			r = first
		}
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, value)
}

// suggestionValues projects the current host directory without mutating it.
// Exact matches come first, and suppress the separate creation action.
func suggestionValues(directory, selected []string, query string) (matches []string, create bool) {
	foldedQuery := fold(query)
	q := searchmatch.Compile(query, searchmatch.ModeSubstring)
	seen := make(map[string]struct{}, len(selected))
	for _, value := range selected {
		seen[fold(strings.TrimSpace(value))] = struct{}{}
	}
	if _, exists := seen[foldedQuery]; query != "" && exists {
		return nil, false
	}
	var exact string
	for _, raw := range directory {
		value := strings.TrimSpace(raw)
		if value == "" {
			continue
		}
		key := fold(value)
		if _, exists := seen[key]; exists || (!q.Empty() && !q.MatchAll(value)) {
			continue
		}
		seen[key] = struct{}{}
		if key == foldedQuery {
			exact = value
		} else {
			matches = append(matches, value)
		}
	}
	if exact != "" {
		matches = slices.Insert(matches, 0, exact)
	}
	return matches, query != "" && exact == ""
}

// A press cannot switch between choosing and creating when the directory changes.
func (r suggestionRow) valid(directory, selected []string, draft string) bool {
	if directory == nil {
		return false
	}
	query := strings.TrimSpace(draft)
	matches, create := suggestionValues(directory, selected, query)
	if r.create {
		return create && r.value == query
	}
	return slices.Contains(matches, r.value)
}

func wireSuggestionPopup(
	c *ui.Context,
	cb *suggestionBox,
	field ui.Element,
	tokens ui.Reader[*theme.Tokens],
	edits *tagEdits,
	directory func() []string,
	editableMemo, ownUnavailMemo ui.Reader[bool],
	composingNow func() bool,
) {
	winSize := c.Size()
	dirReader := mount.WatchDirection(c, field)
	gapMemo := ui.NewMemo(func() float32 {
		return suggestionPopupGap(tokens.Get())
	})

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

	type suggestions struct {
		keys  []string
		byKey map[string]suggestionRow
	}
	rowsMemo := ui.NewMemoFunc(func() *suggestions {
		if !cb.open.Get() || !edits.completion.Get() {
			return &suggestions{}
		}
		query := strings.TrimSpace(edits.draft.Get())
		matches, create := suggestionValues(directory(), edits.values.Get(), query)
		rows := &suggestions{make([]string, 0, len(matches)+1), make(map[string]suggestionRow, len(matches)+1)}
		add := func(row suggestionRow) {
			key := row.key()
			rows.keys = append(rows.keys, key)
			rows.byKey[key] = row
		}
		for _, v := range matches {
			add(suggestionRow{value: v})
		}
		if create {
			add(suggestionRow{value: query, create: true})
		}
		return rows
	}, func(a, b *suggestions) bool { return slices.Equal(a.keys, b.keys) })

	syncHighlight := func(rows *suggestions) {
		if !cb.open.Peek() || rows == nil || len(rows.keys) == 0 {
			cb.activeKey.Set("")
			return
		}
		switch {
		case cb.start > 0:
			cb.setActive(rows.keys[0])
		case cb.start < 0:
			cb.setActive(rows.keys[len(rows.keys)-1])
		default:
			if cur := cb.activeKey.Peek(); cur != "" {
				if _, ok := rows.byKey[cur]; !ok {
					cb.activeKey.Set("")
				}
			}
		}
	}

	readers.WatchFunc(rowsMemo.Get, func(rows, prev *suggestions) {
		if !cb.open.Peek() {
			return
		}
		syncHighlight(rows)
		if prev == nil || rows == nil || cb.rowEls == nil {
			return
		}
		key := cb.activeKey.Peek()
		if key == "" {
			return
		}
		prevIdx := slices.Index(prev.keys, key)
		nextIdx := slices.Index(rows.keys, key)
		if prevIdx >= 0 && nextIdx >= 0 && nextIdx != prevIdx {
			if row, ok := cb.rowEls[key]; ok && row.Valid() {
				cb.scrollKey = key
				cb.scrollRow = row
			}
		}
	}, nil)

	chooseRow := func(row suggestionRow) {
		guardOK := popupGuard == nil || popupGuard()
		cb.close()
		if !edits.canEdit() || composingNow() || !guardOK {
			return
		}
		if !row.valid(directory(), edits.values.Peek(), edits.draft.Peek()) {
			return
		}
		// Record an undoable clear on the native editor before committing, then
		// reconcile with whatever draft the host callback left behind.
		cb.clearEditorQuiet(c)
		defer func() { cb.syncTextQuiet(c, edits.draft.Peek()) }()
		edits.commit(row.value, true)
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
		if strings.TrimSpace(v) == "" {
			cb.start = 0
			cb.scrollKey = ""
			cb.scrollRow = ui.Element{}
			cb.activeKey.Set("")
			return
		}
		cb.start = 1
		if !cb.open.Peek() {
			cb.open.Set(true)
		}
		syncHighlight(rowsMemo.Peek())
	}

	cb.input.OnClick(func() {
		if !cb.open.Peek() && editableMemo.Peek() && edits.completion.Peek() && !composingNow() {
			cb.start = 0
			cb.activeKey.Set("")
			cb.open.Set(true)
		}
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
		case ui.KeyDown, ui.KeyUp:
			dir := 1
			if k.Key == ui.KeyUp {
				dir = -1
			}
			if !cb.open.Peek() {
				cb.start = dir
				cb.open.Set(true)
				syncHighlight(rowsMemo.Peek())
				return true
			}
			cb.start = 0
			keys := rowsMemo.Peek().keys
			if len(keys) == 0 {
				cb.activeKey.Set("")
				return true
			}
			at := slices.Index(keys, cb.activeKey.Peek())
			switch {
			case at < 0 && dir > 0:
				at = 0
			case at < 0:
				at = len(keys) - 1
			default:
				at = min(max(at+dir, 0), len(keys)-1)
			}
			cb.setActive(keys[at])
			return true
		case ui.KeyEnter:
			if !cb.open.Peek() {
				return false
			}
			rows := rowsMemo.Peek()
			key := cb.activeKey.Peek()
			if key == "" && cb.start != 0 && len(rows.keys) > 0 {
				if cb.start > 0 {
					key = rows.keys[0]
				} else {
					key = rows.keys[len(rows.keys)-1]
				}
			}
			if row, ok := rows.byKey[key]; ok {
				chooseRow(row)
				return true
			}
		case ui.KeyEscape:
			if cb.open.Peek() {
				cb.close()
				return true
			}
		}
		return false
	})

	ui.Effect(func() {
		key := cb.activeKey.Get()
		open := cb.open.Get()
		if !cb.input.Valid() {
			return
		}
		if open && key != "" && cb.rowEls != nil {
			if row, ok := cb.rowEls[key]; ok && row.Valid() {
				cb.input.ActiveDescendant(row)
				return
			}
		}
		cb.input.ActiveDescendant(ui.Element{})
	})

	ui.Show(cb.open, func() {
		ui.AfterFrame(func() {
			key := cb.scrollKey
			if key == "" {
				return
			}
			expected := cb.scrollRow
			cb.scrollKey = ""
			cb.scrollRow = ui.Element{}
			if !cb.open.Peek() || cb.activeKey.Peek() != key || cb.rowEls == nil {
				return
			}
			if row, ok := cb.rowEls[key]; ok && row.Valid() && row == expected {
				row.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		})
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

		ui.DynamicOn(gapMemo.Get, func(gap float32) {
			ui.AttachTo(field, ui.Placement{
				Side:       ui.SideBottom,
				Align:      s.Start,
				Offset:     gap,
				EdgeMargin: suggestionPopupEdge,
				MatchWidth: true,
			}, func(panel ui.Element) {
				cb.panel = panel
				cb.rowEls = make(map[string]ui.Element)
				if cb.input.Valid() {
					cb.input.Controls(panel)
				}
				ui.OnCleanup(func() {
					if cb.panel == panel {
						cb.panel = ui.Element{}
						cb.rowEls = nil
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
						cb.close()
					}
				})

				ui.Column().Style(
					s.Width(s.Percent(100)),
					s.MinWidth(0),
					s.MinHeight(0),
					s.Shrink(1),
					s.Overflow(s.Scroll),
					s.MaxHeight(func() s.Length {
						h := winSize.Get().Height
						return s.Px(min(float32(280), max(float32(64), h-40)))
					}),
				).Children(func() {
					ui.For[string, string](func() []string { return rowsMemo.Get().keys }, func(k string) string { return k }, func(key string) {
						row := rowsMemo.Peek().byKey[key]
						item := ui.Row().
							Role(ui.RoleOption).
							KeepFocus().
							Checked(func() bool { return cb.activeSel.Is(key) }).
							Style(
								theme.Style(func(tok *theme.Tokens) s.Attr { return tok.Recipes.TreeRow }),
								s.Width(s.Percent(100)),
								s.MinWidth(0),
								s.Padding(7, 11),
							)
						var createLabel func() string
						if row.create {
							createLabel = func() string {
								return i18n.TextFor(i18n.ResolveLocaleIn(c), "tagInputCreate", map[string]any{"label": row.value})
							}
							item.Label(createLabel)
						} else {
							item.Label(row.value)
						}
						cb.rowEls[key] = item
						if cb.open.Peek() && cb.activeKey.Peek() == key && cb.input.Valid() {
							cb.input.ActiveDescendant(item)
							item.ScrollIntoView(ui.ScrollIntoViewOptions{})
						}
						ui.OnCleanup(func() {
							if cb.rowEls != nil && cb.rowEls[key] == item {
								delete(cb.rowEls, key)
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
							cb.scrollKey = ""
							cb.scrollRow = ui.Element{}
							cb.activeKey.Set(key)
						})
						var pressDraftGen, pressSeq uint64
						item.OnPress(func(down bool) {
							if down {
								pressSeq++
								pressDraftGen = cb.draftGen
								return
							}
							seq := pressSeq
							c.Post(func() {
								if pressSeq == seq {
									pressDraftGen = 0
								}
							})
						})
						item.OnClick(func() {
							gen := pressDraftGen
							pressDraftGen = 0
							if gen != 0 && gen != cb.draftGen {
								return
							}
							chooseRow(row)
						})
						item.Children(func() {
							var textEl ui.Element
							if createLabel != nil {
								textEl = ui.Text(createLabel)
							} else {
								textEl = ui.Text(row.value)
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
					ui.Show(func() bool { return len(rowsMemo.Get().keys) == 0 }, func() {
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
	})
}
