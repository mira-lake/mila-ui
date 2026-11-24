package messagenav

import (
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var rowHoverAnim = ui.Animation{Duration: 110 * time.Millisecond, Ease: ui.EaseOut}

type directoryProjection struct {
	input, matches     []Entry
	query              string
	numbered, chapters bool
	maxRound           int
}

func (p *directoryProjection) apply(entries []Entry, query string, numbered, chapters bool) ([]Entry, int) {
	if query == "" && !chapters {
		*p = directoryProjection{}
		maxRound := 0
		if numbered {
			for _, e := range entries {
				maxRound = max(maxRound, e.Round)
			}
		}
		return entries, maxRound
	}
	if p.query == query && p.numbered == numbered && p.chapters == chapters && slices.Equal(p.input, entries) {
		return p.matches, p.maxRound
	}

	p.input = resizeEntries(p.input, len(entries))
	copy(p.input, entries)
	p.query, p.numbered, p.chapters = query, numbered, chapters
	if cap(p.matches)/2 > len(entries) {
		p.matches = nil
	}
	matches := p.matches[:0]
	p.maxRound = 0
	round, numeric := queryRound(query)
	for _, e := range entries {
		if chapters && e.Kind != Chapter {
			continue
		}
		if numbered && numeric {
			if e.Round != round {
				continue
			}
		} else if query != "" && !strings.Contains(strings.ToLower(e.Label+"\n"+e.Detail+"\n"+e.Meta), query) {
			continue
		}
		matches = append(matches, e)
		p.maxRound = max(p.maxRound, e.Round)
	}
	if len(matches) < len(p.matches) {
		clear(p.matches[len(matches):])
	}
	p.matches = matches
	return matches, p.maxRound
}

// DirectoryOptions configures the textual navigator. Search filters only the
// supplied entries, literally and case-insensitively, including Detail and Meta.
// Incomplete labels that scope explicitly; no server search is implied.
// ChaptersOnly changes presentation without changing the original anchor IDs.
type DirectoryOptions struct {
	Options
	Search, ChaptersOnly, Incomplete bool
	// Numbered displays source prompts with original turn numbers and supports
	// exact numeric queries (optionally prefixed by #).
	Numbered bool
	// Summary replaces the local result count with a host-supplied index summary.
	Summary string
	// OnDismiss replaces result-to-query Escape behavior in an anchored panel.
	OnDismiss func()
}

// Directory renders a virtual, bounded turn/chapter index with optional local
// search. Typing never navigates. Click or native arrows navigate; Enter repeats
// the inspected anchor. Escape returns focus from results to the query editor.
func Directory(c *ui.Context, s *State, entries []Entry, o DirectoryOptions) ui.Element {
	height := o.Height
	if height <= 0 {
		height = 320
	}
	t := c.Theme()
	tok := theme.TokensFor(t)
	chapterInk := tok.Action.InlineText
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	root := ui.Column(c).FillWidth().MinWidth(0).Height(height).Role(ui.RoleNavigation).Label(o.Label)
	root.Children(func() {
		var editor ui.Element
		if o.Search {
			editor = input.Input(c.Key("query"), &s.Query, input.Options{Label: i18n.Text(c, "messageNavSearch", nil), Placeholder: i18n.Text(c, "messageNavPlaceholder", nil), Icon: icons.Search()}).Bind(&s.input)
		}
		query := ""
		if o.Search {
			query = strings.ToLower(strings.TrimSpace(s.Query))
		}
		visible, maxRound := s.directory.apply(entries, query, o.Numbered, o.ChaptersOnly)
		var numberWidth float32
		if o.Numbered {
			numberWidth = turnNumberWidth(c, root, maxRound)
		}
		if o.Summary != "" {
			ui.Row(c).FillWidth().Height(28).Shrink(0).Padding(6, 2, 4, 2).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, o.Summary).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Role(ui.RoleStatus)
				if query != "" {
					ui.Box(c).Padding(1, 6).Radius(4).Background(tok.Surface.Subtle).Shrink(0).Children(func() {
						ui.Text(c, i18n.Text(c, "messageNavMatches", map[string]any{"count": len(visible)})).FontSize(theme.FontMicro).FontFeatures("tnum").TextColor(tok.Text.Secondary).SingleLine().Role(ui.RoleStatus)
					})
				}
			})
		} else if o.Search || o.Incomplete {
			key := "messageNavCount"
			if o.Incomplete {
				key = "messageNavPartial"
			}
			ui.Text(c, i18n.Text(c, key, map[string]any{"count": len(visible)})).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).Height(28).Padding(6, 2, 4, 2).Role(ui.RoleStatus)
		}
		if len(visible) == 0 {
			key := "messageNavEmpty"
			if query != "" {
				key = "messageNavNoMatches"
			}
			ui.Column(c).FillWidth().Padding(16, 4).Gap(8).Children(func() {
				ui.Text(c, i18n.Text(c, key, nil)).FontSize(theme.FontLabel).TextColor(tok.Text.Muted).Role(ui.RoleStatus)
				if query != "" {
					button.Button(c.Key("clear-search"), i18n.Text(c, "messageNavClearSearch", nil), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: o.ReduceMotion}}).AlignSelf(ui.Start).OnClick(func() {
						s.Query = ""
						s.input.Focus(c)
					})
				}
			})
		}
		s.inspect(visible, o.ActiveID)
		choose := func() {
			if s.cursor >= 0 && s.cursor < len(visible) {
				s.inspected = visible[s.cursor].ID
				if o.OnNavigate != nil {
					o.OnNavigate(s.inspected)
				}
			}
		}
		if o.Search {
			enter := func() {
				if len(visible) == 0 {
					return
				}
				if query != "" || s.cursor < 0 {
					s.cursor = 0
				}
				s.list.ScrollIntoView(s.cursor)
				s.list.Focus(c)
				choose()
			}
			editor.OnShortcut(0, ui.KeyDown, enter).OnSubmit(enter)
			if o.OnDismiss != nil {
				editor.OnShortcut(0, ui.KeyEscape, o.OnDismiss)
			}
		}
		// Keep the native list's row chrome transparent so each button owns one
		// clean rounded surface without stacking a square highlight beneath it.
		quiet := *t
		quiet.Accent, quiet.InactiveAccent = ui.Transparent, ui.Transparent
		quiet.AccentText = tok.Text.Primary
		quiet.SurfaceHover, quiet.SurfacePressed = ui.Transparent, ui.Transparent
		ui.Themed(c.Key("results"), &quiet).Background(ui.Transparent).FillWidth().MinWidth(0).Grow(1).MinHeight(0).Children(func() {
			list := ui.List(c.Key("entries"), &s.list, len(visible)).Background(ui.Transparent).Fill().MinHeight(0).Label(o.Label).ItemKey(func(i int) any { return visible[i].ID })
			if o.Numbered {
				s.list.Visible() // Rebuild the edge mask when filtering changes the viewport.
				sourceEdges(c, list, &s.viewport, tok.Border.Control)
			}
			list.OnChange(choose).OnSubmit(choose)
			if o.Search {
				list.OnShortcut(0, ui.KeyEscape, func() {
					if o.OnDismiss != nil {
						o.OnDismiss()
					} else {
						s.input.Focus(c)
					}
				})
			}
			list.Rows(func(row ui.ListRow) {
				e := visible[row.Index]
				current := e.ID == o.ActiveID
				description := e.Meta + " · " + e.Detail
				if e.Reverted {
					description += " · " + i18n.Text(c, "messageNavReverted", nil)
				}
				b := ui.ButtonBase(row.Context.Key(e.ID)).FillWidth().MinWidth(0).Radius(theme.RadiusControl).TabStop(false).KeepFocus().Label(e.Label).Description(description)
				if o.Numbered {
					minHeight := float32(38)
					if c.Preferences().Pointer == ui.PointerCoarse {
						minHeight = 44
					}
					b.MinHeight(minHeight).Padding(8, 10, 8, 9)
				} else {
					b.Height(76).Padding(8, 10)
				}
				hovered := b.Hovered()
				pressed := b.Pressed()
				selected := row.Selected() && row.ListFocused()

				rowBg, rowBorder := ui.Transparent, ui.Transparent
				switch {
				case current || selected:
					rowBg, rowBorder = tok.Selection.Surface, tok.Selection.Border
					if pressed {
						rowBg = tok.Selection.SurfacePressed
					} else if hovered {
						rowBg = tok.Selection.SurfaceHover
					}
				case pressed:
					rowBg = tok.Action.GhostPressed
				case hovered:
					rowBg = tok.Action.GhostHover
				}
				if tok.Mode == theme.AppearanceBlack && !(current || selected) {
					rowBg = tok.Surface.Base
					switch {
					case pressed:
						rowBorder = tok.Action.GhostBorderPressed
					case hovered:
						rowBorder = tok.Action.GhostBorderHover
					}
				}
				if !reduced {
					rowBg = b.AnimateColor("row-bg", rowBg, rowHoverAnim)
				}
				b.Background(rowBg)
				if rowBorder.A > 0 {
					b.Border(1, rowBorder)
				}
				if current {
					b.Current(ui.CurrentLocation)
					marker := tok.Selection.Mark
					rtl := c.Direction() == ui.RightToLeft
					b.DrawOver(func(p *ui.Painter, r ui.Rect) {
						h := min(float32(16), max(float32(12), r.H-20))
						x := r.X + 3
						if rtl {
							x = r.X + r.W - 3 - 2.5
						}
						p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-h)/2, W: 2.5, H: h}, marker, 1.25)
					})
				}
				b.Busy(e.ID == o.PendingID && o.PendingID != "").OnClick(func() {
					s.cursor = row.Index
					s.list.Focus(c)
					choose()
				})
				b.Children(func() {
					if o.Numbered {
						sourceRow(row.Context, e, query, current, numberWidth, chapterInk, &tok)
						return
					}
					ui.Column(row.Context).FillWidth().MinWidth(0).Gap(4).Children(func() {
						ui.Row(row.Context).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
							if e.Kind == Chapter {
								ui.Box(row.Context).Size(5, 5).Radius(1.5).Background(chapterInk).Shrink(0)
							}
							highlight(row.Context, e.Meta, query, &tok).FontSize(theme.FontMicro).TextColor(tok.Text.Muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
						})
						highlight(row.Context, excerpt(e.Label, query), query, &tok).FontSize(theme.FontLabel).FontWeight(500).FillWidth().MinWidth(0).SingleLine().Ellipsis("…")
						highlight(row.Context, excerpt(e.Detail, query), query, &tok).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).FillWidth().MinWidth(0).SingleLine().Ellipsis("…")
					})
				})
			})
		})
	})
	return root
}

func queryRound(query string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimPrefix(query, "#"))
	return n, err == nil && n > 0
}

func sourceEdges(c *ui.Context, list ui.Element, viewport *ui.ScrollState, opaque ui.Color) {
	list.TrackScroll(viewport)
	height := viewport.Bounds(c).H
	if height <= 0 || viewport.MaxY <= 0 {
		return
	}
	// MyGo gradient masks use the alpha channel only.
	top, bottom := opaque, opaque
	if viewport.Y > 0 {
		top = ui.Transparent
	}
	if viewport.Y < viewport.MaxY {
		bottom = ui.Transparent
	}
	edge := min(float32(.5), 40/height)
	list.MaskLinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{Color: top, At: 0}, {Color: opaque, At: edge},
		{Color: opaque, At: 1 - edge}, {Color: bottom, At: 1},
	}})
}

type turnNumberMeasure struct {
	digits int
	width  float32
}

func turnNumberWidth(c *ui.Context, root ui.Element, maxRound int) float32 {
	if maxRound < 100 {
		return 16
	}
	digits := len(strconv.Itoa(maxRound))
	m := ui.Local(root, "turn-number-measure", func() turnNumberMeasure { return turnNumberMeasure{} })
	if m.digits != digits {
		m.digits = digits
		sample := ui.Span{Text: strings.Repeat("8", digits), Font: "monospace", Size: theme.FontMicro}
		regular, _ := c.MeasureText(0, sample)
		sample.Weight = 600
		bold, _ := c.MeasureText(0, sample)
		m.width = max(16, regular, bold) + 1
	}
	return m.width
}

func sourceRow(c *ui.Context, e Entry, query string, current bool, numberWidth float32, chapterInk ui.Color, tok *theme.Tokens) {
	ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Start).Children(func() {
		number := "—"
		if e.Round > 0 {
			number = strconv.Itoa(e.Round)
		}
		numColor := tok.Text.Muted
		numWeight := 400
		if current {
			numColor = tok.Text.Secondary
			numWeight = 600
			if e.Kind == Chapter {
				numColor = chapterInk
			}
		}
		ui.Text(c, number).Font("monospace").FontSize(theme.FontMicro).FontWeight(numWeight).TextColor(numColor).TextAlign(ui.End).Width(numberWidth).Padding(3, 0, 0, 0).SingleLine().Shrink(0)
		ink := tok.Text.Primary
		weight := 400
		if current {
			weight = 500
		}
		if e.Kind == Chapter {
			ui.Box(c).Size(5, 5).Radius(1.5).Background(chapterInk).Margin(6.5, 0, 0, 0).Shrink(0)
			ink = chapterInk
			if current {
				weight = 600
			}
		}
		if e.Reverted {
			ink = tok.Text.Muted
			weight = 400
		}
		source := e.Label
		if query != "" && !strings.Contains(strings.ToLower(e.Label), query) && strings.Contains(strings.ToLower(e.Detail), query) {
			source = e.Detail
		}
		highlight(c, excerpt(source, query), query, tok).FontSize(theme.FontLabel).FontWeight(weight).TextColor(ink).LineHeight(1.46).Grow(1).MinWidth(0).MaxLines(2).Ellipsis("…")
		if e.Reverted {
			ui.Box(c).Padding(1, 5).Margin(2, 0, 0, 0).Radius(4).Background(tok.Surface.Subtle).Shrink(0).Children(func() {
				ui.Text(c, i18n.Text(c, "messageNavReverted", nil)).FontSize(theme.FontMicro).TextColor(tok.Text.Muted).SingleLine()
			})
		}
	})
}

func excerpt(text, query string) string {
	if query == "" {
		return text
	}
	folded := strings.ToLower(text)
	at := strings.Index(folded, query)
	if at < 0 {
		return text
	}
	start := max(0, utf8.RuneCountInString(folded[:at])-8)
	if start == 0 {
		return text
	}
	return "…" + string([]rune(text)[start:])
}

// Rune offsets avoid slicing UTF-8 using offsets into a lowercased byte string,
// whose encoding length can differ from the original (for example İ and K).
func highlight(c *ui.Context, text, query string, tok *theme.Tokens) ui.Element {
	runes := []rune(text)
	folded := append([]rune(nil), runes...)
	for i, r := range folded {
		folded[i] = unicode.ToLower(r)
	}
	needle := []rune(query)
	spans := []ui.Span{}
	start := 0
	for i := 0; len(needle) > 0 && i+len(needle) <= len(runes); {
		match := true
		for j, r := range needle {
			if folded[i+j] != r {
				match = false
				break
			}
		}
		if !match {
			i++
			continue
		}
		if start < i {
			spans = append(spans, ui.Span{Text: string(runes[start:i])})
		}
		spans = append(spans, ui.Span{Text: string(runes[i : i+len(needle)]), Background: tok.Selection.TextSurface, Color: tok.Text.Primary, Weight: 600})
		i += len(needle)
		start = i
	}
	spans = append(spans, ui.Span{Text: string(runes[start:])})
	return ui.RichText(c, spans...)
}
