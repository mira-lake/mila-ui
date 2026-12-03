package markdown

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type tableInlineStyle struct {
	weight    int
	italic    bool
	strike    bool
	code      bool
	underline bool
	color     ui.Color
	size      float32
	font      string
}

type tablePiece struct {
	linkDest  string
	linkTitle string
	spans     []ui.Span
}

// renderFittedTable renders a Markdown table constrained to availW when its
// natural column widths would otherwise exceed the reading width and clip the
// trailing column or border. Tables that fit naturally return false so the
// native Markdown renderer handles them unchanged.
func (s *State) renderFittedTable(c *ui.Context, d *parser.Document, i int, availW float32) bool {
	if s.theme == nil || !(availW > 0) {
		return false
	}
	b := d.Block(i)
	cols := len(b.Align)
	if cols == 0 {
		return false
	}
	th := s.theme
	fontSize := th.FontSize
	if !(fontSize > 0) {
		fontSize = c.Theme().FontSize
	}
	if !(fontSize > 0) {
		fontSize = 14
	}
	padX := th.TableCellPadding[0] * fontSize
	if !(padX > 0) {
		padX = 0.6 * fontSize
	}
	padY := th.TableCellPadding[1] * fontSize
	if !(padY > 0) {
		padY = 0.4 * fontSize
	}
	strongWeight := th.StrongWeight
	if strongWeight == 0 {
		strongWeight = 600
	}
	tableBorder := th.TableBorder
	if tableBorder == (ui.Color{}) {
		tableBorder = c.Theme().Border
	}
	tableHeader := th.TableHeader
	if tableHeader == (ui.Color{}) {
		tableHeader = theme.TokensOf(c).Surface.Subtle
	}
	linkColor := th.Link
	if linkColor == (ui.Color{}) {
		linkColor = c.Theme().Accent
	}
	textColor := th.Text
	if textColor == (ui.Color{}) {
		textColor = c.Theme().Text
	}
	codeSize := th.CodeSize * fontSize
	if !(codeSize > 0) {
		codeSize = 0.875 * fontSize
	}
	codeColor := th.Code
	if codeColor == (ui.Color{}) {
		codeColor = textColor
	}

	nat := make([]float32, cols)
	for r := i + 1; r < b.Next; r = d.Block(r).Next {
		row := d.Block(r)
		k := 0
		for cell := r + 1; cell < row.Next; cell = d.Block(cell).Next {
			if k >= cols {
				break
			}
			plain := parser.PlainText(d.Inlines(cell))
			w := 0
			if row.Header {
				w = strongWeight
			}
			tw, _ := c.MeasureText(0, ui.Span{Text: plain, Font: th.Font, Size: fontSize, Weight: w})
			nat[k] = max(nat[k], tw+2*padX+2)
			k++
		}
	}
	sumNat := float32(2)
	for _, w := range nat {
		sumNat += w
	}
	if sumNat <= availW {
		return false
	}

	widths := fitTableColumns(nat, availW-2)
	grid := ui.Column(c.Key(b.Start)).FillWidth().MaxWidth(availW).Border(1, tableBorder).Radius(fontSize * 0.3).Clip().Role(ui.RoleTable)
	grid.Children(func() {
		n := 0
		for r := i + 1; r < b.Next; r = d.Block(r).Next {
			row := d.Block(r)
			rowEl := ui.Row(c.Key(r)).FillWidth().MinWidth(0).Role(ui.RoleRow).AlignItems(ui.Stretch)
			if row.Header {
				rowEl.Background(tableHeader)
			} else if n%2 == 1 && th.TableStripe.A > 0 {
				rowEl.Background(th.TableStripe)
			}
			if n > 0 {
				rowEl.BorderWidth(1, 0, 0, 0).BorderColor(tableBorder)
			}
			header := row.Header
			rowEl.Children(func() {
				k := 0
				for cell := r + 1; cell < row.Next; cell = d.Block(cell).Next {
					if k >= cols {
						break
					}
					role := ui.RoleCell
					base := tableInlineStyle{
						color: textColor,
						size:  fontSize,
						font:  th.Font,
					}
					if header {
						role = ui.RoleColumnHeader
						base.weight = strongWeight
					}
					box := ui.Column(c.Key(cell)).Width(widths[k]).MinWidth(0).Padding(padY, padX).Role(role)
					if k > 0 {
						box.BorderWidth(0, 0, 0, 1).BorderColor(tableBorder)
					}
					align := ui.Start
					switch b.Align[k] {
					case parser.AlignCenter:
						align = ui.Center
					case parser.AlignRight:
						align = ui.End
					}
					inlines := d.Inlines(cell)
					box.Children(func() {
						s.renderTableCellInlines(c, inlines, base, align, strongWeight, linkColor, codeColor, th.CodeFont, codeSize, th.CodeBackground)
					})
					k++
				}
			})
			n++
		}
	})
	return true
}

// fitTableColumns allocates budget DIPs across columns, keeping narrow columns
// at their natural width and shrinking wide columns proportionally so the sum
// never exceeds budget.
func fitTableColumns(nat []float32, budget float32) []float32 {
	n := len(nat)
	out := make([]float32, n)
	if n == 0 || !(budget > 0) {
		return out
	}
	fixed := make([]bool, n)
	rem := budget
	remCols := n
	for remCols > 0 {
		share := rem / float32(remCols)
		changed := false
		for k := range nat {
			if !fixed[k] && nat[k] <= share {
				fixed[k] = true
				out[k] = float32(math.Floor(float64(nat[k])))
				rem -= out[k]
				remCols--
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	if remCols > 0 {
		var remNat float32
		for k := range nat {
			if !fixed[k] {
				remNat += nat[k]
			}
		}
		minCol := min(float32(48), rem/float32(remCols))
		var allocated float32
		widest := -1
		for k := range nat {
			if fixed[k] {
				continue
			}
			w := rem / float32(remCols)
			if remNat > 0 {
				w = rem * (nat[k] / remNat)
			}
			w = float32(math.Floor(float64(max(minCol, w))))
			out[k] = w
			allocated += w
			if widest < 0 || nat[k] > nat[widest] {
				widest = k
			}
		}
		if widest >= 0 && allocated > rem {
			out[widest] = max(1, out[widest]-(allocated-rem))
		} else if widest >= 0 && rem-allocated >= 1 {
			out[widest] += float32(math.Floor(float64(rem - allocated)))
		}
	}
	return out
}

func (s *State) renderTableCellInlines(
	c *ui.Context,
	inlines []parser.Inline,
	base tableInlineStyle,
	align ui.Align,
	strongWeight int,
	linkColor, codeColor ui.Color,
	codeFont string,
	codeSize float32,
	codeBg ui.Color,
) {
	var pieces []tablePiece
	addSpan := func(linkDest, linkTitle string, span ui.Span) {
		if len(pieces) == 0 || pieces[len(pieces)-1].linkDest != linkDest || pieces[len(pieces)-1].linkTitle != linkTitle {
			pieces = append(pieces, tablePiece{linkDest: linkDest, linkTitle: linkTitle})
		}
		pieces[len(pieces)-1].spans = append(pieces[len(pieces)-1].spans, span)
	}
	var walk func(from, to int, st tableInlineStyle, linkDest, linkTitle string)
	walk = func(from, to int, st tableInlineStyle, linkDest, linkTitle string) {
		for idx := from; idx < to; {
			in := inlines[idx]
			next := max(in.Next, idx+1)
			switch in.Kind {
			case parser.Text, parser.Mention, parser.Reference, parser.FootnoteRef, parser.Math:
				if in.Text != "" {
					addSpan(linkDest, linkTitle, makeTableSpan(in.Text, st, codeBg))
				}
			case parser.SoftBreak:
				addSpan(linkDest, linkTitle, makeTableSpan(" ", st, codeBg))
			case parser.LineBreak:
				addSpan(linkDest, linkTitle, makeTableSpan("\n", st, codeBg))
			case parser.Code:
				cs := st
				cs.code = true
				cs.color = codeColor
				if cs.color == (ui.Color{}) {
					cs.color = st.color
				}
				if codeFont != "" {
					cs.font = codeFont
				}
				cs.size = codeSize
				addSpan(linkDest, linkTitle, makeTableSpan(in.Text, cs, codeBg))
			case parser.Strong:
				ns := st
				ns.weight = strongWeight
				walk(idx+1, min(next, to), ns, linkDest, linkTitle)
			case parser.Emphasis:
				ns := st
				ns.italic = true
				walk(idx+1, min(next, to), ns, linkDest, linkTitle)
			case parser.Strikethrough:
				ns := st
				ns.strike = true
				walk(idx+1, min(next, to), ns, linkDest, linkTitle)
			case parser.Link:
				ns := st
				ns.color = linkColor
				ns.underline = true
				walk(idx+1, min(next, to), ns, in.Dest, in.Title)
			case parser.Image:
				walk(idx+1, min(next, to), st, linkDest, linkTitle)
			}
			idx = next
		}
	}
	walk(0, len(inlines), base, "", "")
	if len(pieces) == 0 {
		return
	}
	rt := ui.RichText(c).FillWidth().MinWidth(0).TextAlign(align).FontSize(base.size).LineHeight(s.theme.LineHeight)
	if base.font != "" {
		rt.Font(base.font)
	}
	rt.Children(func() {
		for idx, pc := range pieces {
			if pc.linkDest != "" {
				dest := pc.linkDest
				el := ui.RichText(c.Key(idx), pc.spans...).Role(ui.RoleLink).Cursor(ui.CursorPointer)
				if pc.linkTitle != "" {
					el.Tooltip(pc.linkTitle)
				}
				el.OnClick(func() {
					if s.Native.OnLink != nil {
						s.Native.OnLink(dest)
					} else if ui.SafeToOpen(dest) {
						c.Services().OpenURL(dest)
					}
				})
			} else {
				ui.RichText(c.Key(idx), pc.spans...)
			}
		}
	})
}

func makeTableSpan(text string, st tableInlineStyle, codeBg ui.Color) ui.Span {
	sp := ui.Span{
		Text:          text,
		Font:          st.font,
		Size:          st.size,
		Weight:        st.weight,
		Italic:        st.italic,
		Underline:     st.underline,
		Strikethrough: st.strike,
		Color:         st.color,
	}
	if st.code && codeBg.A > 0 {
		sp.Background = codeBg
	}
	return sp
}
