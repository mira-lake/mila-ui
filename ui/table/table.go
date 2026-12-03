package table

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/tablecolumns"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures native table presentation. The host owns rows,
// ordering, selection, stable keys and the lifetime of its ListState.
// ReduceMotion disables row position animation. ValueBarCell uses its own option.
// EmptyMessage overrides the localized message shown for zero rows.
type Options struct {
	// HeaderCell overrides state.HeaderCell for this build of a non-nil state.
	// Table restores the previous handler on return, including nested calls and panic.
	// A nil handler preserves the state's handler. A nil state uses native headers.
	HeaderCell   func(ui.Element, int)
	Label        string
	ReduceMotion bool
	EmptyMessage string
	// SubtleSelection uses a quiet semantic row fill across appearances so
	// inline tags and checkboxes remain legible, plus an OLED outline in the
	// enhanced SDK.
	SubtleSelection bool
	// HideSortColumnSurface omits the sorted column's vertical background tint
	// in the enhanced SDK so inline cell visuals (such as ValueBarCell bars)
	// sit directly on the table canvas while keeping the native sort indicator.
	// The official SDK has no sorted-column surface tint and is unaffected.
	HideSortColumnSurface bool
}

type subtleTableScope struct {
	subtleTheme ui.Theme
	subtleApp   theme.Appearance
	fallbackApp theme.Appearance
}

type tableResizeGripState struct {
	pressed bool
}

// Table styles a native virtualized MyGo table and enables shared row motion
// where the explicit enhanced SDK is available. Sort/SortBy report the desired
// order; the host supplies rows in that order. All native column resizing,
// horizontal scrolling, selection and keyboard behavior remain available.
// Table applies SubtleSelection and shows EmptyMessage for zero rows.
// Set a bounded Height or Grow on the returned table in its host layout.
func Table(c *ui.Context, state *ui.ListState, columns []ui.TableColumn, count int, cell func(row, col int), o Options) ui.Element {
	motion.SetRowMotion(state, motion.Reduced(c, o.ReduceMotion))
	tok := theme.TokensOf(c)
	sortedSurface := tok.Surface.Base
	if o.HideSortColumnSurface {
		sortedSurface = ui.Transparent
	}
	motion.SetTableSurfaces(state, tok.Surface.Canvas, sortedSurface)
	subtleEnhanced := ApplySelectionStyle(state, tok, o.SubtleSelection)
	subtleOfficial := o.SubtleSelection && !subtleEnhanced && (state == nil || !state.CellSelect)

	origTheme := c.Theme()
	origApp := theme.AppearanceOf(c)
	sanitized := tablecolumns.Sanitize(state, columns)

	var scope *subtleTableScope
	var shell ui.Element
	if subtleOfficial && origTheme != nil {
		// Retain stable Theme/Appearance pointers in ui.Local so theme.WithAppearance
		// reuses one appearance slot across frames instead of growing overflow.
		shell = ui.Box(c).FillWidth().MinWidth(0)
		scope = ui.Local(shell, "mila-table-subtle-scope", func() subtleTableScope { return subtleTableScope{} })
		if origApp == nil {
			scope.fallbackApp = theme.Appearance{
				Options: theme.AppearanceOptions{
					Mode:         tok.Mode,
					LightPreset:  tok.Preset,
					DarkPreset:   tok.Preset,
					HighContrast: tok.HighContrast,
				},
				Theme: origTheme,
			}
			origApp = &scope.fallbackApp
		}
		scope.subtleTheme = *origTheme
		selFill := theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
		scope.subtleTheme.Accent = selFill
		scope.subtleTheme.InactiveAccent = selFill
		scope.subtleTheme.AccentText = tok.Selection.Text
		scope.subtleApp = *origApp
		scope.subtleApp.Theme = &scope.subtleTheme
	}

	if state != nil {
		previous := state.HeaderCell
		activeHeader := o.HeaderCell
		if activeHeader == nil {
			activeHeader = previous
		}
		lastCol := lastDisplayedTableColumn(state, sanitized)
		grip := float32(8)
		gripAccent := tok.Action.Primary
		if origTheme != nil {
			grip = origTheme.Space(2)
			gripAccent = origTheme.Accent
		}
		preserveAccent := subtleOfficial && scope != nil
		state.HeaderCell = func(el ui.Element, col int) {
			if activeHeader != nil {
				if preserveAccent {
					theme.WithAppearance(c, origApp, nil).Background(ui.Transparent).Row().AlignItems(ui.Center).Children(func() {
						activeHeader(el, col)
					})
				} else {
					activeHeader(el, col)
				}
			}
			if tableColumnHasResizeGrip(state, sanitized, col) {
				styleHeaderResizeGrip(c, el, tok, grip, gripAccent, col == lastCol, preserveAccent, tableHeaderHoverable(state, sanitized, col))
			}
		}
		defer func() { state.HeaderCell = previous }()
	}

	wrappedCell := cell
	if cell != nil {
		baseCell := cell
		if state != nil {
			baseCell = func(row, col int) {
				withActiveTableEntranceClock(c, c.Resolve(state.Handle), func() {
					cell(row, col)
				})
			}
		}
		if subtleOfficial && origApp != nil {
			wrappedCell = func(row, col int) {
				cellHost := theme.WithAppearance(c, origApp, nil).Background(ui.Transparent).Row().Grow(1).MinWidth(0).AlignItems(ui.Center)
				if col >= 0 && col < len(sanitized) {
					switch sanitized[col].Align {
					case ui.Center:
						cellHost.Justify(ui.Center)
					case ui.End:
						cellHost.Justify(ui.End)
					}
				}
				cellHost.Children(func() {
					baseCell(row, col)
				})
			}
		} else {
			wrappedCell = baseCell
		}
	}

	var tbl ui.Element
	if subtleOfficial && scope != nil {
		shell.Children(func() {
			theme.WithAppearance(c, &scope.subtleApp, nil).Background(ui.Transparent).FillWidth().MinWidth(0).Children(func() {
				tbl = ui.Table(c, state, sanitized, max(count, 0), wrappedCell)
			})
		})
	} else {
		tbl = ui.Table(c, state, sanitized, max(count, 0), wrappedCell)
	}
	table := ApplyStyle(c, tbl, o.Label)
	if count <= 0 {
		EmptyState(c, table, o.EmptyMessage)
	}
	return table
}

func tableColumnID(col *ui.TableColumn) string {
	if col.ID != "" {
		return col.ID
	}
	return col.Title
}

func lastDisplayedTableColumn(state *ui.ListState, columns []ui.TableColumn) int {
	lastCol := len(columns) - 1
	if state != nil && len(state.Columns.Order) > 0 {
		seen := make(map[int]bool, len(columns))
		last := -1
		for _, id := range state.Columns.Order {
			for i := range columns {
				if !seen[i] && tableColumnID(&columns[i]) == id {
					seen[i] = true
					last = i
					break
				}
			}
		}
		for i := range columns {
			if !seen[i] {
				last = i
			}
		}
		if last >= 0 {
			lastCol = last
		}
	}
	return lastCol
}

func tableColumnHasResizeGrip(state *ui.ListState, columns []ui.TableColumn, col int) bool {
	if col < 0 || col >= len(columns) || columns[col].Fixed {
		return false
	}
	c := &columns[col]
	if c.Width > 0 {
		return true
	}
	if state != nil && state.Columns.Widths != nil {
		if w, ok := state.Columns.Widths[tableColumnID(c)]; ok && w > 0 {
			return true
		}
	}
	// Match MyGo's native tableHeader: the last displayed flex column has no resize grip.
	return col != lastDisplayedTableColumn(state, columns)
}

func tableHeaderHoverable(state *ui.ListState, columns []ui.TableColumn, col int) bool {
	if state == nil || col < 0 || col >= len(columns) {
		return false
	}
	c := &columns[col]
	sorts := (state.Sort != nil || state.SortBy != nil) && c.Sortable
	choosesAll := c.RowHeader && state.CellSelect
	return sorts || choosesAll
}

// styleHeaderResizeGrip suppresses the trailing resting separator on the last
// displayed column header while preserving interactive column resizing, and
// repaints the active resize grip with the original accent when SubtleSelection
// scopes the table to quiet selection colors.
func styleHeaderResizeGrip(c *ui.Context, el ui.Element, tok theme.Tokens, grip float32, accent ui.Color, maskTrailing, preserveAccent, hoverable bool) {
	if !maskTrailing && !preserveAccent {
		return
	}
	rtl := c.Direction() == ui.RightToLeft
	gripState := ui.Local(el, "mila-table-grip-state", func() tableResizeGripState { return tableResizeGripState{} })
	if !el.InView() || c.WindowHidden() || el.IsDisabled() {
		gripState.pressed = false
	}
	w := el.LayoutBounds().W
	inGrip := func(x float32) bool {
		if !(w > 0) {
			return false
		}
		if rtl {
			return x >= 0 && x <= grip
		}
		return x >= w-grip && x <= w
	}
	el.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 && inGrip(ev.X) {
				gripState.pressed = true
			}
		case ui.InputPointerUp:
			gripState.pressed = false
		}
	})
	px, _, over := el.PointerPosition()
	gripActive := (over && inGrip(px)) || gripState.pressed
	if gripActive {
		if preserveAccent {
			el.DrawOver(func(p *ui.Painter, r ui.Rect) {
				x := r.X + r.W - 1
				if rtl {
					x = r.X
				}
				p.Fill(ui.Rect{X: x, Y: r.Y + r.H/4, W: 1, H: r.H / 2}, accent, 0)
			})
		}
		return
	}
	if maskTrailing {
		fill := tok.Surface.Canvas
		if hoverable && el.Hovered() {
			fill = theme.Composite(tok.Surface.Hover, tok.Surface.Canvas)
		}
		el.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 2 {
				return
			}
			const maskW float32 = 1.5
			x := r.X + r.W - maskW
			if rtl {
				x = r.X
			}
			top := max(r.Y+1, r.Y+r.H/4-1)
			bottom := min(r.Y+r.H-1, r.Y+r.H*3/4+1)
			if bottom > top {
				p.Fill(ui.Rect{X: x, Y: top, W: maskW, H: bottom - top}, fill, 0)
			}
		})
	}
}

// ApplySelectionStyle configures the shared Table and TreeTable row appearance
// before building either collection. Subtle selection uses an OLED outline in
// the enhanced SDK. The official SDK keeps native selection colors.
// It reports whether subtle selection is in use. Table calls it automatically.
func ApplySelectionStyle(state *ui.ListState, tok theme.Tokens, subtle bool) bool {
	border, width := ui.Transparent, float32(0)
	if subtle && tok.Mode == theme.AppearanceBlack {
		border, width = tok.Selection.Border, 1
	}
	motion.SetTableSelectionBorder(state, border, width)
	if !subtle {
		motion.SetTableSelectionColors(state, ui.Transparent, ui.Transparent)
		return false
	}
	return motion.SetTableSelectionColors(state, tok.Selection.Surface, tok.Selection.Text)
}

// EmptyState adds a centered status overlay inside this build's table.
// An empty message uses the localized default. Table calls it for zero rows.
// When composing a native collection directly, check the row count before calling.
func EmptyState(c *ui.Context, table ui.Element, message string) {
	tok := theme.TokensOf(c)
	if message == "" {
		message = i18n.Text(c, "tableEmpty", nil)
	}
	table.Children(func() {
		c.Key("mila-table-empty")
		ui.Column(c).Absolute().Top(c.Theme().Space(8)).Left(0).Right(0).Bottom(0).
			Padding(theme.SpaceControl).Center().Children(func() {
			ui.Text(c, message).FontSize(tok.Typography.Body).TextColor(theme.TokensOf(c).Text.Muted).Role(ui.RoleStatus)
		})
	})
}

// ApplyStyle applies shared table width, typography, surface, border and label
// to this build's table without changing its rows, selection or ordering.
func ApplyStyle(c *ui.Context, table ui.Element, label string) ui.Element {
	tok := theme.TokensOf(c)
	styled := table.
		FillWidth().MinWidth(0).FontSize(tok.Typography.Body).
		Background(tok.Surface.Canvas).Border(1, tok.Border.Base).FocusRingColor(tok.Focus.Ring).
		Radius(tok.Radius.Card).Label(label)
	if tok.Mode == theme.AppearanceBlack {
		r := tok.Radius.Card
		brState := theme.CornerBracketRest
		if table.FocusVisible() {
			brState = theme.CornerBracketFocus
		}
		spec := tok.OLEDCornerSpec(true, brState)
		focused := table.FocusVisible()
		styled.Background(tok.Surface.Canvas).
			Border(theme.BorderWidthBase, spec.MidBorder).
			Radius(r).
			NoShadow().
			DrawOver(func(p *ui.Painter, box ui.Rect) {
				theme.PaintCornerBrackets(p, box, r, spec)
				if focused {
					// Preserve native outer focus ring geometry without painting over
					// the corner brackets: MyGo ui.Table sets flagOwnRing and relies on
					// DrawOver to draw its focus ring.
					tok.PaintFocusRing(p, box, r, false)
				}
			})
	}
	return styled
}
