package commandpalette

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Item is an action, object or destination supplied by the host. IDs must be
// nonempty and unique. Contiguous Group values share a heading. Scope
// optionally tags the item for bottom category filtering when [Options.Scopes]
// is configured (empty Scope matches only an empty-ID "All" scope). Shortcut is
// decorative keycap text; it does not register or execute a keyboard command.
// Detail is optional secondary text, also searched. Disabled items stay readable
// but cannot be selected or invoked. IconColor optionally conveys supplied status.
type Item struct {
	ID, Label, Group, Scope, Detail, Keywords, Meta string
	Icon                                            *ui.SVG
	IconColor                                       *ui.Color
	Shortcut                                        []string
	Disabled                                        bool
}

// Options configures one standard palette. Width defaults to 640 DIP; MaxHeight
// defaults to 600 DIP, both constrained to the viewport. Loading or Error replaces
// results and prevents invocation. HostFiltered accepts Items as prepared results;
// otherwise every query word must occur in the item's label, detail, ID, metadata or keywords
// and the active [Scope] filters by Item.Scope.
// Scopes optionally renders a bottom category filter strip in the palette footer.
// OnScopeChange optionally runs when the user selects a different scope pill.
// OnChoose receives a stable ID once after explicit activation and dismissal.
// OnSearch optionally receives the current query on Tab, after dismissal; the host
// owns that separate search workflow. Nil OnSearch leaves normal native Tab focus.
// Copy defaults follow the window locale and may be overridden individually.
type Options struct {
	Title, Placeholder, EmptyText, LoadingText string
	Error                                      string
	Width, MaxHeight                           float32
	Loading, HostFiltered                      bool
	Scopes                                     []Scope
	OnScopeChange                              func(string)
	OnChoose                                   func(string)
	OnSearch                                   func(string)
}

// Palette builds a native modal with an initially focused search editor, grouped
// scrolling results and fixed keyboard hints. Key before calling, even when
// closed. It owns no application commands, permissions or background work.
// Up/Down wrap and skip unavailable items; Enter confirms; Escape/backdrop dismiss
// without invoking. Native DialogBase traps focus and returns it to the opener.
// Appearance and locale changes preserve the editor and current query. Passing
// a nil state dismisses any prior mounted state and returns an empty element.
func Palette(c *ui.Context, s *State, items []Item, o Options) ui.Element {
	owner := ui.Box(c).Absolute().Size(1, 1).PassThrough().AccessHidden(true)
	mount.Bind(c, owner, "palette-owner", s, (*State).dismiss)
	if s == nil {
		return ui.Element{}
	}
	if !s.Open || c.WindowHidden() || owner.IsDisabled() || (s.wasOpen && !owner.InView()) {
		s.dismiss()
		return ui.Element{}
	}
	text := func(value, key string) string {
		if value != "" {
			return value
		}
		return i18n.Text(c, key, nil)
	}
	// Deferred actions read the projection built after the editor applies input.
	var results projection
	choose := func(id string) {
		if !s.Open || o.Loading || o.Error != "" || o.OnChoose == nil || results.selectableRow(items, id) < 0 {
			return
		}
		s.dismiss()
		o.OnChoose(id)
	}
	w, h := c.Size()
	width, height := o.Width, o.MaxHeight
	if !(width > 0) {
		width = 640
	}
	if !(height > 0) {
		height = 600
	}
	scopes, activeScope := resolveScopes(o.Scopes, s.Scope)
	fixedHeight := len(scopes) > 0
	const edgeMargin float32 = 12
	topInset := min(float32(120), max(edgeMargin, float32(math.Round(float64(h)*0.14))))
	panelW := min(width, max(0, w-2*edgeMargin))
	panelMaxH := min(height, max(0, h-topInset-edgeMargin))
	title := text(o.Title, "paletteTitle")
	tok := theme.TokensOf(c)
	panel := ui.DialogBase(c.Key(s.dialogKey()), &s.Open, func(back, panel ui.Element) {
		// Anchor the panel at a stable viewport-only top inset so filtering
		// resizes only the results below without moving the query input.
		back.Size(w, h).Column().Justify(ui.Start).AlignItems(ui.Center).
			Padding(topInset, edgeMargin, edgeMargin, edgeMargin).
			Background(tok.Surface.Scrim)
		tok.ApplyFloating(panel).Column().MinWidth(0).
			Width(panelW).MaxHeight(panelMaxH).
			Label(title)
		if fixedHeight {
			panel.Height(panelMaxH)
		}
		if tok.HighContrast || c.Preferences().HighContrast {
			panel.BorderColor(tok.Border.Base)
		}
	})
	if !s.Open {
		s.dismiss()
		return panel
	}
	if !s.wasOpen {
		// Observe the attachment's first committed visibility, including a
		// palette opened programmatically inside an already hidden route.
		c.Invalidate()
	}
	// Build descendants after DialogBase saves its return-focus target.
	return panel.Children(func() {
		var editor ui.Element
		overlay.SearchRow(c, 52, 12).Shrink(0).Padding(0, 16).
			BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Base).Children(func() {
			ui.Icon(c, icons.Command()).Size(18, 18).TextColor(tok.Text.Muted).AccessHidden(true)
			c.Key("query")
			editor = input.Input(c, &s.Query, input.Options{
				Appearance: input.Borderless, Label: title, Placeholder: text(o.Placeholder, "palettePlaceholder"),
			}).Height(40).AutoFocus().
				Role(ui.RoleComboBox).AutoComplete(ui.AutoCompleteList).Expanded(true).Busy(o.Loading).
				OnSubmit(func() { choose(s.active) })
			keycap(c, "Esc")
		})
		scopeChanged := s.wasOpen && s.scope != activeScope
		if scopeChanged {
			s.list = ui.ListState{}
			s.shown = ""
		}

		// The native editor applies edits before the results are projected, preserving CJK input.
		if o.Loading || o.Error != "" {
			s.filter = filterCache{}
		} else {
			results = s.project(items, o.HostFiltered, activeScope)
		}
		selectedRow := s.reconcile(items, results, !s.wasOpen || s.query != s.Query || scopeChanged)
		s.query, s.scope, s.wasOpen = s.Query, activeScope, true
		keys := overlay.TrackPreedit(editor)
		editor.OnTextKey(func(k ui.TextKey) bool {
			return (k.Key == ui.KeyEnter || k.Key == ui.KeyTab) && keys.Composing(k)
		})
		if keys.Shortcut(editor, 0, ui.KeyEscape) {
			editor.SetChanged().OnChange(s.dismiss)
		}
		bind := func(key ui.Key, action func()) {
			if keys.Shortcut(editor, 0, key) {
				editor.SetChanged().OnChange(action)
			}
			// The panel also handles navigation when focus is in the results.
			panel.OnShortcut(0, key, action)
		}
		bind(ui.KeyDown, func() { s.move(items, results, 1) })
		bind(ui.KeyUp, func() { s.move(items, results, -1) })
		if o.OnSearch != nil {
			bind(ui.KeyTab, func() {
				if s.Open {
					s.dismiss()
					o.OnSearch(s.Query)
				}
			})
		}
		c.Key("results")
		rows := results.rows
		if len(rows) == 0 {
			// ListState retains the row builders from its last layout.
			s.list = ui.ListState{}
			s.shown = ""
			message := text(o.EmptyText, "paletteEmpty")
			if o.Loading {
				message = text(o.LoadingText, "paletteLoading")
			}
			if o.Error != "" {
				message = o.Error
			}
			if fixedHeight {
				ui.Column(c).FillWidth().Grow(1).MinHeight(0).Padding(16).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					ui.Text(c, message).Role(ui.RoleStatus).TextColor(tok.Text.Muted).FontSize(tok.Typography.Body).LineHeight(1.5)
				})
			} else {
				bodyHeight := min(float32(160), max(0, panelMaxH-94))
				ui.Scroll(c).Height(bodyHeight).MinHeight(0).Shrink(1).Padding(16).Children(func() {
					ui.Column(c).FillWidth().MinWidth(0).MinHeight(max(0, bodyHeight-32)).Justify(ui.Center).Children(func() {
						ui.Text(c, message).Role(ui.RoleStatus).TextColor(tok.Text.Muted).FontSize(tok.Typography.Body).LineHeight(1.5)
					})
				})
			}
		} else {
			if s.shown != s.active {
				if selectedRow >= 0 {
					s.list.ScrollIntoView(selectedRow)
				}
				s.shown = s.active
			}
			list := ui.List(c, &s.list, len(rows)).Role(ui.RoleListBox).Label(title).
				MinHeight(0).Padding(6).ItemKey(func(i int) any {
				if rows[i].heading != "" {
					return "heading:" + strconv.Itoa(i) + ":" + rows[i].heading
				}
				return items[rows[i].index].ID
			})
			hasIcons := results.hasIcons
			if !hasIcons {
				for _, r := range rows {
					if r.heading == "" && items[r.index].Icon != nil {
						hasIcons = true
						break
					}
				}
			}
			var heightCache *paletteRowHeightCache
			var appliedListMaxH float32
			if fixedHeight {
				list.Grow(1)
			} else {
				availListH := max(0, panelMaxH-96)
				heightCache = ui.Local(list, "palette-row-heights", func() paletteRowHeightCache { return paletteRowHeightCache{} })
				heightCache.sync(panelW, s.Query, len(rows), hasIcons, tok.Typography.Body, tok.Typography.Caption)
				appliedListMaxH = paletteListMaxHeight(c, &tok, items, rows, panelW, hasIcons, heightCache.heights, availListH)
				list.Shrink(1).MaxHeight(appliedListMaxH)
			}
			editor.Controls(list)
			highlightQuery := s.filter.compiled
			if o.HostFiltered && s.Query != "" {
				highlightQuery = searchmatch.Compile(s.Query, searchmatch.ModeTokens)
			}
			style := resolvePaletteListStyle(tok)
			list.Rows(func(r ui.ListRow) {
				entry := rows[r.Index]
				if entry.heading != "" {
					hdr := ui.Text(c, entry.heading).Height(30).Padding(8, 10, 4, 10).FontSize(style.typography.Caption).FontWeight(500).
						TextColor(style.mutedInk)
					if heightCache != nil {
						heightCache.record(r.Index, hdr.LayoutBounds().H)
					}
					return
				}
				renderPaletteOptionRow(c, editor, items[entry.index], s.active, r.Index, heightCache, style, highlightQuery, hasIcons, choose)
			})
			if heightCache != nil && !c.WindowHidden() {
				availListH := max(0, panelMaxH-96)
				nextH := paletteListMaxHeight(c, &tok, items, rows, panelW, hasIcons, heightCache.heights, availListH)
				if nextH-appliedListMaxH > 0.5 || appliedListMaxH-nextH > 0.5 {
					c.Services().Invalidate()
				}
			}
		}
		renderPaletteFooter(c, s, tok, scopes, activeScope, o)
	})
}

func renderPaletteOptionRow(
	c *ui.Context,
	editor ui.Element,
	item Item,
	activeID string,
	rowIndex int,
	heightCache *paletteRowHeightCache,
	style paletteListStyle,
	highlightQuery searchmatch.Query,
	hasIcons bool,
	choose func(string),
) {
	selected := activeID == item.ID
	c.Key(item.ID)
	// The option row couples full-width activation with list semantics.
	row := ui.ButtonBase(c).Role(ui.RoleOption).Label(item.Label).Description(item.Detail).
		AccessSelected(selected).TabStop(false).KeepFocus().Disabled(item.Disabled).
		FillWidth().MinHeight(40).Padding(8, 10).Gap(12).AlignItems(ui.Center).Radius(style.radius).Border(1, ui.Transparent).
		OnClick(func() { choose(item.ID) })
	if heightCache != nil {
		heightCache.record(rowIndex, row.LayoutBounds().H)
	}
	var fill ui.Color
	pressed, hovered := row.Pressed(), row.Hovered()
	if selected {
		fill = style.selection.Surface
		switch {
		case pressed:
			fill = style.selection.SurfacePressed
		case hovered:
			fill = style.selection.SurfaceHover
		}
		row.Background(fill).Border(1, style.selection.Border).TextColor(style.selection.Text)
		if style.strokeElevation {
			mark := style.selection.Mark
			rtl := c.Direction() == ui.RightToLeft
			row.Draw(func(p *ui.Painter, r ui.Rect) {
				x := r.X + 4
				if rtl {
					x = r.X + r.W - 6
				}
				p.Fill(ui.Rect{X: x, Y: r.Y + 7, W: 2, H: max(float32(4), r.H-14)}, mark, 0)
			})
		}
	} else if pressed {
		fill = style.press
		row.Background(fill)
	} else if hovered {
		fill = style.hover
		if style.flatSurface {
			fill = style.canvas
		}
		if style.strokeElevation {
			row.BorderColor(style.hoverEdge)
		}
		row.Background(fill)
	}
	active := selected || pressed || hovered
	muted := style.mutedInk
	if active {
		muted = paintutil.FitInk(style.mutedInk, theme.Composite(fill, style.host), theme.ContrastNormalText, style.selection.Text)
	}
	if item.Disabled {
		row.TextColor(style.disabledInk)
	}
	if selected {
		editor.ActiveDescendant(row)
	}
	row.Children(func() {
		if hasIcons {
			color := muted
			if item.IconColor != nil {
				color = *item.IconColor
			}
			ui.Box(c).Size(16, 20).Shrink(0).Center().AccessHidden(true).Children(func() {
				if item.Icon != nil {
					ui.Icon(c, item.Icon).Size(16, 16).TextColor(color)
				}
			})
		}
		rowQuery := highlightQuery
		if item.Disabled {
			rowQuery = searchmatch.Query{}
		}
		labelInk := style.primaryInk
		if selected {
			labelInk = style.selection.Text
		}
		if item.Disabled {
			labelInk = style.disabledInk
		}
		matchStyle := searchmatch.HighlightDefault
		if selected || style.flatSurface {
			matchStyle = searchmatch.HighlightWeightOnly
		}
		matchInk := style.primaryInk
		if selected {
			matchInk = style.selection.Text
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			searchmatch.TextWithQuery(c, item.Label, rowQuery, searchmatch.Options{
				Mode:        searchmatch.ModeTokens,
				Size:        style.typography.Body,
				Weight:      400,
				MatchWeight: 600,
				Color:       labelInk,
				MatchColor:  matchInk,
				Style:       matchStyle,
			})
			if item.Detail != "" {
				searchmatch.TextWithQuery(c, item.Detail, rowQuery, searchmatch.Options{
					Mode:        searchmatch.ModeTokens,
					Size:        style.typography.Caption,
					Weight:      400,
					MatchWeight: 600,
					Color:       muted,
					MatchColor:  matchInk,
					Style:       matchStyle,
					Wrap:        true,
					LineHeight:  1.4,
				})
			}
		})
		if item.Meta != "" {
			searchmatch.TextWithQuery(c, item.Meta, rowQuery, searchmatch.Options{
				Mode:        searchmatch.ModeTokens,
				Size:        style.typography.Caption,
				Weight:      400,
				MatchWeight: 600,
				Color:       muted,
				MatchColor:  matchInk,
				Style:       matchStyle,
			}).MaxWidth(120).Shrink(1)
		}
		if len(item.Shortcut) > 0 {
			ui.Row(c).Shrink(0).Gap(4).AlignItems(ui.Center).AccessHidden(true).Children(func() {
				for _, k := range item.Shortcut {
					shortcut.Kbd(c, k, shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: !active}).AccessHidden(true)
				}
			})
		}
	})
}

func renderPaletteFooter(c *ui.Context, s *State, tok theme.Tokens, scopes []Scope, activeScope string, o Options) {
	renderFooterHints := func() {
		ui.Row(c).Shrink(0).Gap(6).Wrap().AlignItems(ui.Center).Children(func() {
			ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).PaddingEnd(8).Children(func() {
				keycap(c, "↑")
				keycap(c, "↓")
				ui.Text(c, i18n.Text(c, "paletteNavigate", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			})
			ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).PaddingEnd(8).Children(func() {
				keycap(c, "↵")
				ui.Text(c, i18n.Text(c, "paletteSelect", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			})
			if o.OnSearch != nil {
				ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).Children(func() {
					keycap(c, "Tab")
					ui.Text(c, i18n.Text(c, "paletteSearch", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
				})
			}
		})
	}
	if len(scopes) > 0 {
		ui.Row(c).Shrink(0).MinHeight(44).Padding(8, 12).Gap(8).Wrap().
			AlignItems(ui.Center).Justify(ui.SpaceBetween).
			BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Base).Children(func() {
			renderScopeBar(c, s, scopes, activeScope, o.OnScopeChange)
			renderFooterHints()
		})
		return
	}
	ui.Row(c).Shrink(0).MinHeight(40).Padding(8, 14).Gap(6).Wrap().AlignItems(ui.Center).
		BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Base).Children(func() {
		renderFooterHints()
	})
}

func keycap(c *ui.Context, label string) {
	shortcut.Kbd(c, label, shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: true}).AccessHidden(true)
}

type paletteRowHeightCache struct {
	panelW   float32
	query    string
	rowCount int
	hasIcons bool
	bodySize float32
	capSize  float32
	heights  []float32
}

func (hc *paletteRowHeightCache) sync(panelW float32, query string, rowCount int, hasIcons bool, bodySize, capSize float32) {
	if hc.panelW == panelW && hc.query == query && hc.rowCount == rowCount &&
		hc.hasIcons == hasIcons && hc.bodySize == bodySize && hc.capSize == capSize && len(hc.heights) == rowCount {
		return
	}
	hc.panelW = panelW
	hc.query = query
	hc.rowCount = rowCount
	hc.hasIcons = hasIcons
	hc.bodySize = bodySize
	hc.capSize = capSize
	if cap(hc.heights) < rowCount {
		hc.heights = make([]float32, rowCount)
	} else {
		hc.heights = hc.heights[:rowCount]
		clear(hc.heights)
	}
}

func (hc *paletteRowHeightCache) record(index int, h float32) {
	if index >= 0 && index < len(hc.heights) && h > 0 {
		hc.heights[index] = h
	}
}

type paletteListStyle struct {
	selection       theme.SelectionTokens
	typography      theme.TypographyTokens
	radius          float32
	primaryInk      ui.Color
	mutedInk        ui.Color
	disabledInk     ui.Color
	canvas          ui.Color
	hover           ui.Color
	press           ui.Color
	hoverEdge       ui.Color
	host            ui.Color
	flatSurface     bool
	strokeElevation bool
}

func resolvePaletteListStyle(tok theme.Tokens) paletteListStyle {
	return paletteListStyle{
		selection:       tok.Selection,
		typography:      tok.Typography,
		radius:          tok.Radius.Control,
		primaryInk:      tok.Text.Primary,
		mutedInk:        tok.Text.Muted,
		disabledInk:     tok.Disabled.Text,
		canvas:          tok.Surface.Canvas,
		hover:           tok.Surface.Hover,
		press:           tok.Surface.Pressed,
		hoverEdge:       tok.Border.Subtle,
		host:            theme.Composite(tok.Surface.Overlay, theme.ContrastPole(tok.Surface.Canvas)),
		flatSurface:     tok.Traits.FlatRestingSurfaces,
		strokeElevation: tok.Traits.StrokeElevation,
	}
}

func paletteEstimateRowHeight(c *ui.Context, tok *theme.Tokens, item Item, panelW float32, hasIcons bool, singleCapH float32) float32 {
	if item.Detail == "" {
		return 40
	}
	// Panel border (2) + list padding (12) + row padding (20) + row border (2) = 36.
	textW := panelW - 36
	if hasIcons {
		textW -= 16 + 12
	}
	font := tok.Typography.UIFont
	if item.Meta != "" {
		mw, _ := c.MeasureText(0, ui.Span{Text: item.Meta, Font: font, Size: tok.Typography.Caption, Weight: 400})
		textW -= min(float32(120), mw) + 12
	}
	if len(item.Shortcut) > 0 {
		var keysW float32
		for i, k := range item.Shortcut {
			if i > 0 {
				keysW += 4
			}
			kw, _ := c.MeasureText(0, ui.Span{Text: k, Font: tok.Typography.MonoFont, Size: tok.Typography.Micro, Weight: 500})
			keysW += max(float32(20), kw+10)
		}
		textW -= keysW + 12
	}
	textW = max(float32(60), textW)
	_, labelH := c.MeasureText(textW, ui.Span{Text: item.Label, Font: font, Size: tok.Typography.Body, Weight: 400})
	_, detailH := c.MeasureText(textW, ui.Span{Text: item.Detail, Font: font, Size: tok.Typography.Caption, Weight: 400})
	lines := float32(1)
	if singleCapH > 0 && detailH > singleCapH*1.2 {
		lines = float32(int((detailH + singleCapH*0.5) / singleCapH))
		if lines < 1 {
			lines = 1
		}
	}
	lineStep := max(singleCapH, tok.Typography.Caption*1.4)
	// Row vertical padding (16) + border (2) + label + column gap (3) + wrapped detail.
	est := 18 + max(float32(18), labelH) + 3 + lines*lineStep
	return max(float32(40), est)
}

// paletteListMaxHeight trims overflowing list budgets cleanly onto a whole row
// boundary so the bottom visible option (including multi-line wrapped details)
// is never sliced in half at rest.
func paletteListMaxHeight(c *ui.Context, tok *theme.Tokens, items []Item, rows []row, panelW float32, hasIcons bool, measured []float32, avail float32) float32 {
	const listPad float32 = 12 // Padding(6) top + bottom
	inner := avail - listPad
	if inner <= 0 || len(rows) == 0 {
		return avail
	}
	var singleCapH float32
	singleCapMeasured := false
	var sum, snapped float32
	for i, r := range rows {
		var rh float32
		if i < len(measured) && measured[i] > 0 {
			rh = measured[i]
		} else if r.heading != "" {
			rh = 30
		} else {
			item := items[r.index]
			if item.Detail != "" && !singleCapMeasured {
				_, singleCapH = c.MeasureText(0, ui.Span{Text: "Ag", Font: tok.Typography.UIFont, Size: tok.Typography.Caption, Weight: 400})
				singleCapMeasured = true
			}
			rh = paletteEstimateRowHeight(c, tok, item, panelW, hasIcons, singleCapH)
		}
		if sum+rh > inner+0.5 {
			if snapped > 0 {
				return snapped + listPad
			}
			return avail
		}
		sum += rh
		if r.heading == "" {
			snapped = sum
		}
	}
	return avail
}
