package planreview

import (
	"fmt"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"

	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// HighlightText matches case-insensitively and skips overlapping matches.
// Keep the selected occurrence, including when its quote is repeated.
func occurrence(text string, start, end int) (string, int, bool) {
	runes := []rune(text)
	if start < 0 || start >= end || end > len(runes) {
		return "", 0, false
	}
	term := string(runes[start:end])
	lower := strings.ToLower(term)
	prefix := strings.ToLower(string(runes[:start]))
	source := strings.ToLower(text)
	i := 0
	for offset := 0; offset <= len(prefix); {
		k := strings.Index(source[offset:], lower)
		if k < 0 {
			break
		}
		offset += k
		if offset == len(prefix) {
			if i == 0 && !strings.Contains(source[offset+len(lower):], lower) {
				return term, -1, true
			}
			return term, i, true
		}
		i++
		offset += len(lower)
	}
	return "", 0, false
}

// Plain text is a hint for highlighting and keyboard quotes, never a
// validator for renderer-dependent selection offsets.
func blockText(src string) (string, bool) {
	doc := parser.Parse(src)
	var texts []string
	for i := 1; i < doc.Len(); i++ {
		switch doc.Block(i).Kind {
		case parser.Paragraph, parser.Heading, parser.TableCell:
			texts = append(texts, parser.PlainText(doc.Inlines(i)))
		case parser.CodeBlock, parser.HTMLBlock, parser.MathBlock:
			texts = append(texts, strings.TrimSuffix(doc.Lines(i), "\n"))
		}
	}
	return strings.Join(texts, "\n\n"), doc.Len() == 2 && (doc.Block(1).Kind == parser.Paragraph || doc.Block(1).Kind == parser.Heading)
}

func (n *note) highlightParts(src string, a, z int) ([]ui.SelectedText, string) {
	if src != n.source {
		return []ui.SelectedText{{Text: src, Start: a, End: z}}, src
	}
	if n.reader.Valid() && len(n.parts) > 0 && n.parts[0].Element.Valid() {
		return n.parts, ""
	}
	text, single := blockText(src)
	if single {
		if term, _, ok := occurrence(text, a, z); ok && term == n.item.Quote {
			return []ui.SelectedText{{Text: text, Start: a, End: z}}, text
		}
	}
	if len(n.parts) > 0 {
		return n.parts, text
	}
	return []ui.SelectedText{{Text: n.item.Quote, End: utf8.RuneCountInString(n.item.Quote)}}, text
}

func (r *review) highlights(reader ui.Element, b *block) {
	tokens := theme.TokensOf()
	bind := func(n *note) {
		ui.DynamicOn(b.text.Get, func(src string) {
			a, z, valid := n.position(src)
			if !valid {
				return
			}
			ui.DynamicOn(func() s.Color { tok := tokens.Get(); return tok.InlineWash(tok.Accent.Blue) }, func(wash s.Color) {
				parts, plain := n.highlightParts(src, a, z)
				for _, part := range parts {
					target := reader
					if n.reader == reader && part.Element.Valid() {
						target = part.Element
					}
					term, index, ok := occurrence(part.Text, part.Start, part.End)
					if !ok {
						continue
					}
					h := &ui.TextHighlight{Terms: func() []string {
						if src != b.text.Get() {
							return nil
						}
						return []string{term}
					}, Color: wash}
					if target == reader && strings.Count(strings.ToLower(plain), strings.ToLower(term)) != strings.Count(strings.ToLower(part.Text), strings.ToLower(term)) {
						// A remounted compound block has no stable native cell identities.
						continue
					}
					if index >= 0 {
						h.Color = s.Transparent
						h.CurrentColor = wash
						h.Current = func() int { return index }
						// Marking a specific match also asks the reader to reveal it.
						// Rebuilding saved marks must not move the reading position.
						if r.active.Peek() == nil {
							y := ui.Untrack(r.scroll.Y)
							overlay.AfterLayout(ui.Current(), func() {
								if reader.Valid() && r.active.Peek() == nil && r.scroll.Y() != y {
									r.scroll.ScrollTo(0, y)
								}
							})
						}
					}
					target.HighlightText(h)
				}
			})
		})
	}
	ui.DynamicOn(func() *note {
		if d := r.active.Get(); d != nil && d.block == b {
			return d.selection
		}
		return nil
	}, func(n *note) {
		if n != nil {
			bind(n)
		}
	})
	ui.For(func() []*note {
		var notes []*note
		for _, n := range r.comments() {
			if n.block == b {
				notes = append(notes, n)
			}
		}
		return notes
	}, func(n *note) int { return n.id }, bind)
	ui.OnCleanup(func() {
		for _, n := range r.notes.Peek() {
			if n.block == b {
				n.detach()
			}
		}
		if d := r.active.Peek(); d != nil && d.block == b && d.selection != nil {
			d.selection.detach()
		}
	})
}

func (n *note) detach() {
	n.reader = ui.Element{}
	for i := range n.parts {
		n.parts[i].Element = ui.Element{}
	}
}

func (r *review) markers(c *ui.Context, b *block, editing func() *draft) {
	ui.Dynamic(func() {
		if d := editing(); d != nil && d.selection == nil {
			return
		}
		notes := r.comments()
		found := false
		for _, n := range notes {
			if n.block == b {
				found = true
				break
			}
		}
		if !found {
			return
		}
		ui.Row().Style(s.Gap(theme.SpaceHairline), s.Width(s.Fill), s.Wrap(true), s.Justify(s.End)).Children(func() {
			for i, n := range notes {
				if n.block != b {
					continue
				}
				tip := n.text.Get
				marker := button.Button(fmt.Sprintf("#%d", i+1), button.Options{Style: button.Style{Size: button.Mini, Variant: button.Quiet}}).Tooltip(tip).OnClick(func() {
					if r.expanded != nil && !r.expanded.Peek() {
						r.expanded.Set(true)
						overlay.AfterLayout(c, func() {
							if n.locate != nil {
								n.locate()
							}
						})
					} else if n.locate != nil {
						n.locate()
					}
				})
				n.marker = marker
				ui.OnCleanup(func() {
					if n.marker == marker {
						n.marker = ui.Element{}
					}
				})
				ui.Show(marker.FocusVisible, func() {
					ui.AttachTo(marker, ui.Placement{Side: ui.SideTop, Align: s.Center, Offset: theme.SpaceMicro}, func(box ui.Element) {
						surface.StylePopover(box).Role(ui.RoleTooltip).IgnoreInput(true).PassThrough(true).Style(s.Padding(theme.SpaceInline), s.Width(s.Auto), s.MaxWidth(280)).Children(func() { ui.Text(tip).Style(theme.TextRoleStyle(theme.TextLabel)) })
					})
				})

			}
		})
	})
}

func (r *review) detachedNotes(b *block, l language) {
	ui.Dynamic(func() {
		for i, n := range r.comments() {
			if n.block != b {
				continue
			}
			ui.Show(func() bool { return n.changed() }, func() {
				ui.Text(fmt.Sprintf("#%d  %s · %s", i+1, l.t("Source changed", "原文已修改"), n.item.Quote)).Style(muted(), s.MaxLines(2))
			})
		}
	})
}
