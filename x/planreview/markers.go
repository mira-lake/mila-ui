package planreview

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

func (r *review) highlights(reader ui.Element, b *block) {
	tokens := theme.TokensOf()
	bind := func(n *note) {
		ui.DynamicOn(b.text.Get, func(src string) {
			a, z, valid := n.position(src)
			if !valid {
				return
			}
			ui.DynamicOn(func() s.Color { tok := tokens.Get(); return tok.InlineWash(tok.Accent.Blue) }, func(wash s.Color) {
				for _, part := range n.parts {
					target := reader
					if !n.plain && n.reader == reader && part.Element.Valid() {
						target = part.Element
					}
					if n.plain {
						part.Text, part.Start, part.End = src, a, z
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
					if target == reader && !n.plain && strings.Count(strings.ToLower(src), strings.ToLower(term)) > strings.Count(strings.ToLower(part.Text), strings.ToLower(term)) {
						// A remounted compound block has no stable native cell identities.
						continue
					}
					if index >= 0 {
						h.Color = s.Transparent
						h.CurrentColor = wash
						h.Current = func() int { return index }
						// Marking a specific match also asks the reader to reveal it.
						// Rebuilding saved marks must not move the reading position.
						if r.target.Peek() == nil && r.active.Peek() == nil {
							y := ui.Untrack(r.scroll.Y)
							overlay.AfterLayout(ui.Current(), func() {
								if reader.Valid() && r.target.Peek() == nil && r.active.Peek() == nil && r.scroll.Y() != y {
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
		for _, n := range r.notes.Get() {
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
		notes := r.notes.Get()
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
			for i, n := range r.notes.Peek() {
				if n.block != b {
					continue
				}
				tip := func() string { return n.state.Notes()[0].Comment }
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
				if r.target.Peek() == n {
					overlay.AfterLayout(c, func() {
						if marker.Valid() && r.target.Peek() == n {
							focusMarker(marker)
							r.target.Set(nil)
						}
					})
				}
			}
		})
	})
}

func (r *review) detachedNotes(b *block, l language) {
	ui.Dynamic(func() {
		for i, n := range r.notes.Get() {
			if n.block != b {
				continue
			}
			ui.Show(func() bool { return n.changed() }, func() {
				ui.Text(fmt.Sprintf("#%d  %s · %s", i+1, l.t("Source changed", "原文已修改"), n.item.Quote)).Style(muted(), s.MaxLines(2))
			})
		}
	})
}
