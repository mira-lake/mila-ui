package taginput

import (
	"slices"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The combobox edits a private buffer. Choosing a row clears that buffer
// before its click handler runs. The host query must survive until the
// handler has checked the directory and committed the selected value.
type suggestionBox struct {
	*ui.ComboboxParts
	text *ui.Signal[string]
}

func newSuggestionBox(draft *ui.Signal[string]) *suggestionBox {
	text := ui.NewSignal(draft.Peek())
	ui.Watch(draft.Get, func(v, _ string) { text.Set(v) })
	// Follow native clears and history changes too. Watch sees the result
	// of the complete action, including any host replacement in OnChange.
	ui.Watch(text.Get, func(v, _ string) {
		if draft.Peek() != v {
			draft.Set(v)
		}
	})
	return &suggestionBox{ComboboxParts: ui.ComboboxBase(text), text: text}
}

type suggestionRow struct {
	value  string
	label  string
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
		if _, exists := seen[key]; exists || !strings.Contains(key, foldedQuery) {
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
	fieldBounds ui.Reader[ui.Rect],
	tokens ui.Reader[*theme.Tokens],
	edits *tagEdits,
	directory func() []string,
	editableMemo, ownUnavailMemo ui.Reader[bool],
	composingNow func() bool,
) {
	winSize := c.Size()

	var popupGuard func() bool
	// Mount anchor availability watcher only while the popup is open so
	// restoring a disabled ancestor never inherits a stale probe reading.
	ui.Show(cb.Open, func() {
		g := overlay.WatchAnchorWith(field, overlay.WatchAnchorOptions{
			Disabled: ownUnavailMemo,
			Discard: func() {
				cb.Close()
			},
		})
		popupGuard = g
		ui.OnCleanup(func() {
			popupGuard = nil
		})
	})

	// Close the popup immediately whenever completion turns off, the field
	// becomes disabled/read-only/hidden, or an IME composition starts.
	ui.Watch(func() bool {
		return cb.Open() && (!edits.completion.Get() || !editableMemo.Get() || cb.Input.Composing())
	}, func(close, _ bool) {
		if close {
			cb.Close()
		}
	})

	type suggestions struct {
		keys  []string
		byKey map[string]suggestionRow
	}
	rowsMemo := ui.NewMemoFunc(func() *suggestions {
		if !edits.completion.Get() {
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
			add(suggestionRow{value: v, label: v})
		}
		if create {
			add(suggestionRow{value: query, create: true, label: i18n.TextFor(i18n.ResolveLocaleIn(c), "tagInputCreate", map[string]any{"label": query})})
		}
		return rows
	}, nil)

	cb.Popup(func(panel ui.Element) {
		panel.Role(ui.RoleListBox).
			MaterialFunc(func() ui.Material { return tokens.Get().FloatingMaterial() }).
			Style(
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					ws := winSize.Get()
					fb := fieldBounds.Get()
					// Native anchoring keeps a four-DIP edge gutter; bound explicit width
					// too, since a horizontally oversized host field can exceed the window.
					panelWidth := min(fb.W, max(float32(0), ws.Width-8))
					return s.Of(
						tok.FloatingStyle(),
						s.MinWidth(0),
						s.Width(panelWidth),
						s.Padding(4),
					)
				}),
			)

		ui.Column().Style(
			s.Width(s.Percent(100)),
			s.Overflow(s.Scroll),
			s.MaxHeight(func() s.Length {
				h := winSize.Get().Height
				return s.Px(min(float32(280), max(float32(64), h-40)))
			}),
		).Children(func() {
			ui.For[string, string](func() []string { return rowsMemo.Get().keys }, func(k string) string { return k }, func(key string) {
				row := rowsMemo.Peek().byKey[key]
				label := func() string { return rowsMemo.Get().byKey[key].label }
				// A selection leaves an empty editor. Only the row carries
				// the action identity, never the editable text.
				item := cb.Item("").
					Role(ui.RoleOption).
					Label(label).
					Style(
						s.Width(s.Percent(100)),
						s.MinWidth(0),
						s.Padding(7, 11),
						paintutil.ControlRadius(tokens),
						s.BorderWidth(1),
						s.BorderColor(s.Transparent),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							return s.Checked(s.Of(
								s.Background(tok.Selection.Surface),
								s.TextColor(tok.Selection.Text),
								s.BorderColor(tok.Selection.Border),
							))
						}),
					)
				item.OnClick(func() {
					// A rejected choice or a host restoring the same query need
					// not change the draft signal. Reconcile the buffer either way.
					defer func() { cb.text.Set(edits.draft.Peek()) }()
					if !edits.canEdit() || composingNow() || (popupGuard != nil && !popupGuard()) {
						cb.Close()
						return
					}
					if row.valid(directory(), edits.values.Peek(), edits.draft.Peek()) {
						edits.commit(row.value, true)
					}
				})
				item.Children(func() {
					ui.Text(label).
						Style(
							paintutil.BodySize(tokens),
							s.MinWidth(0),
							s.LineHeight(1.5),
						).
						AccessHidden(true)
				})
			})
			cb.Empty(func() {
				ui.Text(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectEmpty", nil)
				}).Style(
					paintutil.BodySize(tokens),
					s.Padding(8, 12),
					paintutil.MutedText(tokens),
				)
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4})
}
