package taginput

import (
	"slices"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	candidatePrefix = "candidate:"
	createPrefix    = "create:"
)

type suggestionRow struct {
	choice string
	label  string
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

// suggestionChoice rechecks the action against current host values. A row
// pressed before a directory change cannot change from choosing to creating.
func suggestionChoice(choice string, directory, selected []string, draft string) (string, bool) {
	query := strings.TrimSpace(draft)
	matches, create := suggestionValues(directory, selected, query)
	if value, ok := strings.CutPrefix(choice, candidatePrefix); ok {
		return value, slices.Contains(matches, value)
	}
	return query, create && choice == createPrefix+query
}

func wireSuggestionPopup(
	c *ui.Context,
	cb *ui.ComboboxParts,
	field ui.Element,
	fieldBounds ui.Reader[ui.Rect],
	tokens ui.Reader[*theme.Tokens],
	values *ui.Signal[[]string],
	draft *ui.Signal[string],
	o Options,
	completionMemo ui.Reader[bool],
	editableMemo ui.Reader[bool],
	ownUnavailMemo ui.Reader[bool],
	composingNow func() bool,
	canChooseNow func() bool,
	restoreDraft func(choice string),
	origDraft func(choice string) string,
	commit func(draft string, allowNew bool),
	focusEditor func(),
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
	ui.Watch(func() [4]bool {
		return [4]bool{
			cb.Open(),
			completionMemo.Get(),
			editableMemo.Get(),
			cb.Input.Composing(),
		}
	}, func(next, _ [4]bool) {
		if next[0] && (!next[1] || !next[2] || next[3]) {
			cb.Close()
		}
	})

	rowsMemo := ui.NewMemoFunc(func() []suggestionRow {
		if !completionMemo.Get() {
			return nil
		}
		query := strings.TrimSpace(draft.Get())
		matches, create := suggestionValues(o.suggestions(), values.Get(), query)
		rows := make([]suggestionRow, 0, len(matches)+1)
		for _, v := range matches {
			rows = append(rows, suggestionRow{choice: candidatePrefix + v, label: v})
		}
		if create {
			rows = append(rows, suggestionRow{
				choice: createPrefix + query,
				label:  i18n.TextFor(i18n.ResolveLocaleIn(c), "tagInputCreate", map[string]any{"label": query}),
			})
		}
		return rows
	}, func(a, b []suggestionRow) bool {
		return slices.Equal(a, b)
	})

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
			ui.For(rowsMemo, func(r suggestionRow) string { return r.choice }, func(row suggestionRow) {
				choice := row.choice
				label := row.label
				item := cb.Item(choice).
					Role(ui.RoleOption).
					Label(label).
					Style(
						s.Width(s.Percent(100)),
						s.MinWidth(0),
						s.Padding(7, 11),
						s.Radius(func() float32 { return tokens.Get().Radius.Control }),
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
					// cb.choose already wrote choice into draft before OnClick ran.
					// Revalidate against live host directory, values, and availability.
					if !canChooseNow() || composingNow() || (popupGuard != nil && !popupGuard()) {
						restoreDraft(choice)
						cb.Close()
						return
					}
					d := origDraft(choice)
					val, valid := suggestionChoice(choice, o.suggestions(), values.Peek(), d)
					if !valid {
						restoreDraft(choice)
						return
					}
					cb.Close()
					commit(val, true)
					focusEditor()
				})
				item.Children(func() {
					ui.Text(label).
						Style(
							s.FontSize(func() float32 { return tokens.Get().Typography.Body }),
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
					s.FontSize(func() float32 { return tokens.Get().Typography.Body }),
					s.Padding(8, 12),
					s.TextColor(func() s.Color { return tokens.Get().Text.Muted }),
				)
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4})
}
