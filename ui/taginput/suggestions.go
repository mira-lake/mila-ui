package taginput

import (
	"fmt"
	"hash/fnv"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"

	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	candidatePrefix = "candidate:"
	createPrefix    = "create:"
)

func formatSuggestionKey(choice string) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(choice))
	prefix := "tag-sug-"
	if strings.HasPrefix(choice, createPrefix) {
		prefix = "tag-create-"
	}
	return fmt.Sprintf("%s%016x", prefix, h.Sum64())
}

func formatTagElementKey(value string, occ int) string {
	if len(value) > 0 && len(value) <= 32 && !strings.ContainsAny(value, "\x00\r\n{}") {
		clean := true
		for i := range len(value) {
			if value[i] < 0x20 || value[i] == 0x7f {
				clean = false
				break
			}
		}
		if clean {
			return "tag-" + strconv.Itoa(occ) + "-k-" + value
		}
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(value))
	return fmt.Sprintf("tag-%d-h-%016x", occ, h.Sum64())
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

func suggestionPopup(c *ui.Context, cb ui.ComboboxParts, field ui.Element, selected, directory []string, draft string) string {
	var active string
	cb.Popup(func(panel ui.Element) {
		query := strings.TrimSpace(draft)
		matches, create := suggestionValues(directory, selected, query)
		t := c.Theme()
		tok := theme.TokensOf(c)
		width, height := c.Size()
		// Native anchoring keeps a four-DIP edge gutter; bound explicit width
		// too, since a horizontally oversized host field can exceed the window.
		panelWidth := min(field.Bounds().W, max(float32(0), width-8))
		theme.TokensOf(c).ApplyFloating(panel).MinWidth(0).Width(panelWidth).
			AttachTo(field, ui.AnchorBottomStart, ui.AnchorTopStart).Margin(4, 0, 0).Padding(4).
			Role(ui.RoleListBox)
		ui.Scroll(c).FillWidth().MaxHeight(min(float32(280), max(float32(64), height-40))).Children(func() {
			row := func(choice, label string) {
				c.Key(formatSuggestionKey(choice))
				item := cb.Item(choice).Role(ui.RoleOption).Label(label).FillWidth().MinWidth(0).Padding(7, 11).Radius(t.Radius).
					Border(1, ui.Transparent)
				if item.Highlighted() {
					active = choice
					item.Background(tok.Selection.Surface).TextColor(tok.Selection.Text).BorderColor(tok.Selection.Border)
				}
				item.Children(func() { ui.Text(c, label).FontSize(tok.Typography.Body).MinWidth(0).LineHeight(1.5).AccessHidden(true) })
			}
			for _, value := range matches {
				row(candidatePrefix+value, value)
			}
			if create {
				row(createPrefix+query, i18n.Text(c, "tagInputCreate", map[string]any{"label": query}))
			}
			if len(matches) == 0 && !create {
				ui.Text(c, i18n.Text(c, "selectEmpty", nil)).FontSize(tok.Typography.Body).Padding(8, 12).TextColor(tok.Text.Muted)
			}
		})
	})
	return active
}
