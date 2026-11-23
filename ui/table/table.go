package table

import (
	"maps"
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures native table presentation. The host owns rows,
// ordering, selection, stable keys and the lifetime of its ListState.
type Options struct {
	Label        string
	ReduceMotion bool
	EmptyMessage string
	// SubtleSelection uses a quiet row fill and an OLED outline in the enhanced SDK.
	SubtleSelection bool
	// HideSortColumnSurface omits the sorted column's vertical background tint
	// in the enhanced SDK so inline cell visuals (such as ValueBarCell bars)
	// sit directly on the table canvas while keeping the native sort indicator.
	// The official SDK has no sorted-column surface tint and is unaffected.
	HideSortColumnSurface bool
}

// Table styles a native virtualized MyGo table and enables shared row motion
// where the explicit enhanced SDK is available. Sort/SortBy report the desired
// order; the host supplies rows in that order. All native column resizing,
// horizontal scrolling, selection and keyboard behavior remain available.
// Set a bounded Height or Grow on the returned table in its host layout.
func Table(c *ui.Context, state *ui.ListState, columns []ui.TableColumn, count int, cell func(row, col int), o Options) ui.Element {
	motion.SetRowMotion(state, o.ReduceMotion || c.Preferences().ReduceMotion)
	tok := theme.TokensFor(c.Theme())
	sortedSurface := tok.Surface.Base
	if o.HideSortColumnSurface {
		sortedSurface = ui.Transparent
	}
	motion.SetTableSurfaces(state, tok.Surface.Canvas, sortedSurface)
	ApplySelectionStyle(state, tok, o.SubtleSelection)
	wrappedCell := cell
	if cell != nil && state != nil {
		wrappedCell = func(row, col int) {
			withActiveTableEntranceClock(c, c.Resolve(state.Handle), func() {
				cell(row, col)
			})
		}
	}
	table := ApplyStyle(c, ui.Table(c, state, usableTableColumns(state, columns), max(count, 0), wrappedCell), o.Label)
	if count <= 0 {
		EmptyState(c, table, o.EmptyMessage)
	}
	return table
}

// ApplySelectionStyle configures the shared Table and TreeTable row appearance
// before building either collection. Subtle selection uses an OLED outline in
// the enhanced SDK. The official SDK keeps native selection colors.
// It reports whether subtle selection is in use.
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

func usableTableColumns(state *ui.ListState, columns []ui.TableColumn) []ui.TableColumn {
	var clean []ui.TableColumn
	var widths map[string]float32
	for i, column := range columns {
		if !finiteWidth(column.Width) || !finiteWidth(column.MinWidth) || !finiteWidth(column.MaxWidth) {
			if clean == nil {
				clean = slices.Clone(columns)
			}
			clean[i].Width = finiteWidthOrDefault(column.Width)
			clean[i].MinWidth = finiteWidthOrDefault(column.MinWidth)
			clean[i].MaxWidth = finiteWidthOrDefault(column.MaxWidth)
		}
		if state == nil || column.Fixed {
			continue
		}
		id := column.ID
		if id == "" {
			id = column.Title
		}
		if !finiteWidth(state.Columns.Widths[id]) {
			if widths == nil {
				widths = maps.Clone(state.Columns.Widths)
			}
			delete(widths, id)
		}
	}
	if widths != nil {
		state.Columns.Widths = widths
	}
	if clean != nil {
		return clean
	}
	return columns
}

func finiteWidth(width float32) bool {
	return width >= -math.MaxFloat32 && width <= math.MaxFloat32
}

func finiteWidthOrDefault(width float32) float32 {
	if finiteWidth(width) {
		return width
	}
	return 0
}

// EmptyState adds a centered status overlay inside this build's table.
// An empty message uses the localized default. The caller checks for empty rows.
func EmptyState(c *ui.Context, table ui.Element, message string) {
	if message == "" {
		message = i18n.Text(c, "tableEmpty", nil)
	}
	table.Children(func() {
		c.Key("mila-table-empty")
		ui.Column(c).Absolute().Top(c.Theme().Space(8)).Left(0).Right(0).Bottom(0).
			Padding(theme.SpaceControl).Center().Children(func() {
			ui.Text(c, message).FontSize(theme.FontBody).TextColor(theme.TokensFor(c.Theme()).Text.Muted).Role(ui.RoleStatus)
		})
	})
}

// ApplyStyle applies shared table width, typography, surface, border and label
// to this build's table without changing its rows, selection or ordering.
func ApplyStyle(c *ui.Context, table ui.Element, label string) ui.Element {
	tok := theme.TokensFor(c.Theme())
	styled := table.
		FillWidth().MinWidth(0).FontSize(theme.FontBody).
		Background(tok.Surface.Canvas).Border(1, tok.Border.Base).FocusRingColor(tok.Focus.Ring).
		Radius(c.Theme().Radius).Label(label)
	if tok.Mode == theme.AppearanceBlack {
		r := c.Theme().Radius
		brState := theme.CornerBracketRest
		if table.FocusVisible() {
			brState = theme.CornerBracketFocus
		}
		spec := tok.OLEDCornerSpec(true, brState)
		ringColor := tok.Focus.Ring
		ringWidth := float32(2)
		if tok.HighContrast {
			ringWidth = 3
		}
		styled.Background(tok.Surface.Canvas).
			Border(theme.BorderWidthBase, spec.MidBorder).
			Radius(r).
			NoShadow().
			DrawOver(func(p *ui.Painter, box ui.Rect) {
				theme.PaintCornerBrackets(p, box, r, spec)
				if table.FocusVisible() {
					// Preserve native keyboard focus visibility: MyGo ui.Table sets
					// flagOwnRing and relies on DrawOver to paint its focus ring.
					p.Stroke(box, ringColor, r, ringWidth)
				}
			})
	}
	return styled
}
