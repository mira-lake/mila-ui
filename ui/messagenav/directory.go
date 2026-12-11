package messagenav

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var rowHoverAnim = ui.Animation{Duration: 110 * time.Millisecond, Ease: ui.EaseOut}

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

type directoryFrame struct {
	s          *State
	source     entryView
	full       entryCatalog
	display    directoryDisplay
	query      string
	numbered   bool
	chapters   bool
	onNavigate func(string)
	onDismiss  func()
}

func (f *directoryFrame) chooseCursor() {
	if f.s == nil {
		return
	}
	if navID, ok := f.s.core.ChooseCursor(&f.display, &f.full, f.query, f.numbered, f.chapters, f.source.excludeReverted); ok && f.onNavigate != nil {
		f.onNavigate(navID)
	}
}

func (f *directoryFrame) clickEntryID(c *ui.Context, id string) {
	if f.s == nil {
		return
	}
	if navID, ok := f.s.core.SelectMatchingByID(&f.full, id, f.query, f.numbered, f.chapters, f.source.excludeReverted); ok {
		f.s.list.Focus(c)
		if f.onNavigate != nil {
			f.onNavigate(navID)
		}
	}
}

func (f *directoryFrame) searchEnter(c *ui.Context) {
	if f.s == nil {
		return
	}
	navID, cursor, ok := f.s.core.SearchEnter(&f.display, &f.full, f.query, f.numbered, f.chapters, f.source.excludeReverted)
	if !ok {
		return
	}
	f.s.list.ScrollIntoView(cursor)
	f.s.list.Focus(c)
	if f.onNavigate != nil {
		f.onNavigate(navID)
	}
}

// Directory renders a virtual, bounded turn/chapter index with optional local
// search. Typing never navigates. Click or native arrows navigate; Enter repeats
// the inspected anchor. Escape returns focus from results to the query editor.
// Passing a nil state returns an empty element.
func Directory(c *ui.Context, s *State, entries []Entry, o DirectoryOptions) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	height := messagenavcore.DefaultHeight(o.Height)
	t := c.Theme()
	tok := theme.TokensOf(c)
	chapterInk := tok.Action.InlineText
	reduced := motion.Reduced(c, o.ReduceMotion)
	root := ui.Column(c).FillWidth().MinWidth(0).Height(height).Role(ui.RoleNavigation).Label(o.Label)
	view := entryView{entries: entries}
	if s.sourceView != nil {
		view = *s.sourceView
	}
	frame := &directoryFrame{
		s:          s,
		source:     view,
		full:       entryCatalog(view.entries),
		numbered:   o.Numbered,
		chapters:   o.ChaptersOnly,
		onNavigate: o.OnNavigate,
		onDismiss:  o.OnDismiss,
	}
	mount.Bind(c, root, "directory-mount", s, func(s *State) {
		s.core.ResetDirectory()
		// The native list retains its row builder and labels after unmount.
		*frame = directoryFrame{}
		s.list.Key, s.list.Label = nil, nil
	})
	s.core.BeginDirectoryMount(o.Numbered)
	root.Children(func() {
		var editor ui.Element
		if o.Search {
			editor = input.Input(c.Key("query"), &s.Query, input.Options{Label: i18n.Text(c, "messageNavSearch", nil), Placeholder: i18n.Text(c, "messageNavPlaceholder", nil), Icon: icons.Search()}).Bind(&s.input)
		}
		query, queryChanged := s.core.SyncQuery(o.Search, s.Query)
		frame.query = query
		filtered, maxRound := s.core.Directory.Apply(&frame.source, query, o.Numbered, o.ChaptersOnly)
		frame.display = directoryDisplay{
			projection: &s.core.Directory,
			source:     &frame.source,
			filtered:   filtered,
		}
		visibleCount := frame.display.EntryCount()
		var numberWidth float32
		if o.Numbered {
			numberWidth = turnNumberWidth(c, maxRound)
		}
		if o.Summary != "" {
			ui.Row(c).FillWidth().Height(28).Shrink(0).Padding(6, 2, 4, 2).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, o.Summary).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Role(ui.RoleStatus)
				if query != "" {
					tag.Tag(c, i18n.Text(c, "messageNavMatches", map[string]any{"count": visibleCount}), tag.Options{
						Size:       tag.TagMicro,
						Borderless: true,
					}).FontFeatures("tnum").Role(ui.RoleStatus)
				}
			})
		} else if o.Search || o.Incomplete {
			key := "messageNavCount"
			if o.Incomplete {
				key = "messageNavPartial"
			}
			ui.Text(c, i18n.Text(c, key, map[string]any{"count": visibleCount})).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Height(28).Padding(6, 2, 4, 2).Role(ui.RoleStatus)
		}
		if visibleCount == 0 {
			key := "messageNavEmpty"
			if query != "" {
				key = "messageNavNoMatches"
			}
			ui.Column(c).FillWidth().Padding(16, 4).Gap(8).Children(func() {
				ui.Text(c, i18n.Text(c, key, nil)).FontSize(tok.Typography.Label).TextColor(tok.Text.Muted).Role(ui.RoleStatus)
				if query != "" {
					button.Button(c.Key("clear-search"), i18n.Text(c, "messageNavClearSearch", nil), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: o.ReduceMotion}}).AlignSelf(ui.Start).OnClick(func() {
						s.Query = ""
						s.input.Focus(c)
					})
				}
			})
		}
		s.inspect(&frame.display, o.ActiveID)
		if queryChanged && query != "" && visibleCount > 0 {
			s.list.ScrollIntoView(0)
		}
		searchFocused := o.Search && editor.Valid() && editor.Focused()
		if o.Search {
			enter := func() { frame.searchEnter(c) }
			keys := overlay.TrackPreedit(editor)
			editor.OnTextKey(func(k ui.TextKey) bool { return k.Key == ui.KeyEnter && keys.Composing(k) }).OnSubmit(enter)
			if keys.Shortcut(editor, 0, ui.KeyDown) {
				editor.SetChanged().OnChange(enter)
			}
			if o.OnDismiss != nil && keys.Shortcut(editor, 0, ui.KeyEscape) {
				editor.SetChanged().OnChange(func() {
					if frame.onDismiss != nil {
						frame.onDismiss()
					}
				})
			}
		}
		// Keep the native list's row chrome transparent so each button owns one
		// clean rounded surface without stacking a square highlight beneath it.
		quiet := *t
		quiet.Accent, quiet.InactiveAccent = ui.Transparent, ui.Transparent
		quiet.AccentText = tok.Text.Primary
		quiet.SurfaceHover, quiet.SurfacePressed = ui.Transparent, ui.Transparent
		ui.Themed(c.Key("results"), &quiet).Background(ui.Transparent).FillWidth().MinWidth(0).Grow(1).MinHeight(0).Children(func() {
			list := ui.List(c.Key("entries"), &s.list, visibleCount).Background(ui.Transparent).Fill().MinHeight(0).Label(o.Label).ItemKey(func(i int) any { return frame.display.entryAt(i).ID })
			if o.Numbered {
				s.list.Visible() // Rebuild the edge mask when filtering changes the viewport.
				sourceEdges(c, list, &s.viewport, tok.Border.Control)
			}
			list.OnChange(frame.chooseCursor).OnSubmit(frame.chooseCursor)
			if o.Search {
				list.OnShortcut(0, ui.KeyEscape, func() {
					if frame.onDismiss != nil {
						frame.onDismiss()
					} else {
						s.input.Focus(c)
					}
				})
			}
			list.Rows(func(row ui.ListRow) {
				c := row.Context
				ui.Themed(c, t).Background(ui.Transparent).FillWidth().MinWidth(0).Children(func() {
					rowTok := tok
					e := frame.display.entryAt(row.Index)
					entryID := e.ID
					current := o.ActiveID != "" && entryID == o.ActiveID
					revertedText := ""
					if e.Reverted {
						revertedText = i18n.Text(c, "messageNavReverted", nil)
					}
					description := messagenavcore.RowDescription(e.Meta, e.Detail, revertedText, e.Reverted)
					b := ui.ButtonBase(row.Context.Key(entryID)).FillWidth().MinWidth(0).Radius(rowTok.Radius.Control).TabStop(false).KeepFocus().Label(e.Label).Description(description)
					if o.Numbered {
						b.MinHeight(messagenavcore.DirectoryMinRowHeight(c.Preferences().Pointer == ui.PointerCoarse)).Padding(8, 10, 8, 9)
					} else {
						b.Height(76).Padding(8, 10)
					}
					hovered := b.Hovered()
					pressed := b.Pressed()
					previewTarget := query != "" && row.Index == 0 && searchFocused
					selected := (row.Selected() && row.ListFocused()) || previewTarget
					if selected {
						b.AccessSelected(true)
					}

					rowBg, rowBorder := ui.Transparent, ui.Transparent
					switch {
					case current || selected:
						rowBg, rowBorder = rowTok.Selection.Surface, rowTok.Selection.Border
						if pressed {
							rowBg = rowTok.Selection.SurfacePressed
						} else if hovered {
							rowBg = rowTok.Selection.SurfaceHover
						}
					case pressed:
						rowBg = rowTok.Action.GhostPressed
					case hovered:
						rowBg = rowTok.Action.GhostHover
					}
					if rowTok.Traits.StrokeElevation && !(current || selected) {
						rowBg = rowTok.Surface.Base
						switch {
						case pressed:
							rowBorder = rowTok.Action.GhostBorderPressed
						case hovered:
							rowBorder = rowTok.Action.GhostBorderHover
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
						marker := rowTok.Selection.Mark
						rtl := c.Direction() == ui.RightToLeft
						b.DrawOver(func(p *ui.Painter, r ui.Rect) {
							x, y, w, h := messagenavcore.ActiveMarkerRect(r.X, r.Y, r.W, r.H, rtl)
							p.Fill(ui.Rect{X: x, Y: y, W: w, H: h}, marker, 1.25)
						})
					}
					b.Busy(entryID == o.PendingID && o.PendingID != "").OnClick(func() {
						frame.clickEntryID(c, entryID)
					})
					b.Children(func() {
						if o.Numbered {
							sourceRow(row.Context, &s.core.TextScratch, e, query, current, numberWidth, chapterInk, &rowTok)
							return
						}
						ui.Column(row.Context).FillWidth().MinWidth(0).Gap(4).Children(func() {
							ui.Row(row.Context).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
								if e.Kind == Chapter {
									ui.Box(row.Context).Size(5, 5).Radius(rowTok.Radius.Micro).Background(chapterInk).Shrink(0)
								}
								highlightText(row.Context, &s.core.TextScratch, e.Meta, query, &rowTok, false).FontSize(rowTok.Typography.Micro).TextColor(rowTok.Text.Muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
							})
							highlightText(row.Context, &s.core.TextScratch, e.Label, query, &rowTok, true).FontSize(rowTok.Typography.Label).FontWeight(500).FillWidth().MinWidth(0).SingleLine().Ellipsis("…")
							highlightText(row.Context, &s.core.TextScratch, e.Detail, query, &rowTok, true).FontSize(rowTok.Typography.Caption).TextColor(rowTok.Text.Muted).FillWidth().MinWidth(0).SingleLine().Ellipsis("…")
						})
					})
				})
			})
		})
	})
	return root
}

func sourceEdges(c *ui.Context, list ui.Element, viewport *ui.ScrollState, opaque ui.Color) {
	list.TrackScroll(viewport)
	topFade, bottomFade, edge, active := messagenavcore.ScrollEdgeStops(viewport.Y, viewport.MaxY, viewport.Bounds(c).H)
	if !active {
		return
	}
	// MyGo gradient masks use the alpha channel only.
	top, bottom := opaque, opaque
	if topFade {
		top = ui.Transparent
	}
	if bottomFade {
		bottom = ui.Transparent
	}
	list.MaskLinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{Color: top, At: 0}, {Color: opaque, At: edge},
		{Color: opaque, At: 1 - edge}, {Color: bottom, At: 1},
	}})
}

func turnNumberWidth(c *ui.Context, maxRound int) float32 {
	digits := messagenavcore.TurnNumberDigits(maxRound)
	if digits == 0 {
		return 16
	}
	tok := theme.TokensOf(c)
	sample := ui.Span{Text: strings.Repeat("8", digits), Font: tok.Typography.MonoFont, Size: tok.Typography.Micro}
	regular, _ := c.MeasureText(0, sample)
	sample.Weight = 600
	bold, _ := c.MeasureText(0, sample)
	return max(16, regular, bold) + 1
}

func sourceRow(c *ui.Context, scratch *messagenavcore.TextScratch, e Entry, query string, current bool, numberWidth float32, chapterInk ui.Color, tok *theme.Tokens) {
	ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Start).Children(func() {
		number := messagenavcore.TurnNumberText(e.Round)
		numColor := tok.Text.Muted
		numWeight := 400
		if current {
			numColor = tok.Text.Secondary
			numWeight = 600
			if e.Kind == Chapter {
				numColor = chapterInk
			}
		}
		ui.Text(c, number).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).FontWeight(numWeight).TextColor(numColor).TextAlign(ui.End).Width(numberWidth).Padding(3, 0, 0, 0).SingleLine().Shrink(0)
		ink := tok.Text.Primary
		weight := 400
		if current {
			weight = 500
		}
		if e.Kind == Chapter {
			ui.Box(c).Size(5, 5).Radius(tok.Radius.Micro).Background(chapterInk).Margin(6.5, 0, 0, 0).Shrink(0)
			ink = chapterInk
			if current {
				weight = 600
			}
		}
		if e.Reverted {
			ink = tok.Text.Muted
			weight = 400
		}
		source := messagenavcore.SourceText(e.Label, e.Detail, query)
		highlightText(c, scratch, source, query, tok, true).FontSize(tok.Typography.Label).FontWeight(weight).TextColor(ink).LineHeight(1.46).Grow(1).MinWidth(0).MaxLines(2).Ellipsis("…")
		if e.Reverted {
			ui.Box(c).Padding(1, 5).Margin(2, 0, 0, 0).Radius(tok.Radius.Control).Background(tok.Surface.Subtle).Shrink(0).Children(func() {
				ui.Text(c, i18n.Text(c, "messageNavReverted", nil)).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).SingleLine()
			})
		}
	})
}

func highlightText(c *ui.Context, scratch *messagenavcore.TextScratch, text, query string, tok *theme.Tokens, excerpt bool) ui.Element {
	var display string
	var hlSpans []messagenavcore.HighlightSpan
	if excerpt {
		display, hlSpans = messagenavcore.ExcerptHighlightSpans(text, query, scratch)
	} else {
		display = text
		hlSpans = messagenavcore.HighlightSpans(text, query, scratch)
	}
	if len(hlSpans) == 0 {
		return ui.RichText(c, ui.Span{})
	}
	if len(hlSpans) == 1 && !hlSpans[0].Matched {
		return ui.RichText(c, ui.Span{Text: display})
	}
	spans := make([]ui.Span, len(hlSpans))
	for i, sp := range hlSpans {
		if sp.Matched {
			spans[i] = ui.Span{Text: display[sp.Start:sp.End], Background: tok.Selection.TextSurface, Color: tok.Text.Primary, Weight: 600}
		} else {
			spans[i] = ui.Span{Text: display[sp.Start:sp.End]}
		}
	}
	return ui.RichText(c, spans...)
}
