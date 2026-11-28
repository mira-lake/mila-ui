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
// Table applies SubtleSelection and shows EmptyMessage for zero rows.
// Set a bounded Height or Grow on the returned table in its host layout.
func Table(c *ui.Context, state *ui.ListState, columns []ui.TableColumn, count int, cell func(row, col int), o Options) ui.Element {
	if state != nil && o.HeaderCell != nil {
		previous := state.HeaderCell
		state.HeaderCell = o.HeaderCell
		defer func() { state.HeaderCell = previous }()
	}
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
	table := ApplyStyle(c, ui.Table(c, state, tablecolumns.Sanitize(state, columns), max(count, 0), wrappedCell), o.Label)
	if count <= 0 {
		EmptyState(c, table, o.EmptyMessage)
	}
	return table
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
