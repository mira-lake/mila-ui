package composer

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	execModelHeaderHeight  float32 = 42
	execModelRowHeight     float32 = 32
	execModelListPadding   float32 = 6
	execModelListGap       float32 = 2
	execModelListMaxHeight float32 = 240
	execModelListNarrowMax float32 = 152
)

func renderExecutionModels(c *ui.Context, state *ExecutionState, o ExecutionOptions, scope executionScope, panel, rail ui.Element, narrow, searchExpanded bool) (escape bool) {
	placeholder := o.SearchPlaceholder
	if placeholder == "" {
		placeholder = i18n.Text(c, "composerModelSearch", nil)
	}
	selectModel := func(id string) {
		if o.Disabled || id == "" {
			return
		}
		state.highlightID = id
		if o.OnModelChange != nil {
			o.OnModelChange(id)
		}
		c.Invalidate()
	}

	submit := func() { selectModel(state.highlightID) }
	// Binding the new search input can move focus from the panel mid-build.
	panelFocused := panel.Focused()
	var step int
	if searchExpanded {
		step, escape = renderExecutionSearch(c, state, o, placeholder, submit)
		// TextInputBase applies pending committed text as its constructor returns.
		scope.Query = strings.TrimSpace(state.Query)
	}
	catalog := ui.Local(rail, "exec-catalog", func() executionCatalog { return executionCatalog{} })
	rows := projectExecutionCatalog(catalog, o.Models, scope)
	queryChanged := state.Query != state.lastQuery
	state.highlightID = highlightExecutionRow(rows, o.Models, state.highlightID, o.ModelID, queryChanged)
	if queryChanged {
		state.lastQuery = state.Query
		state.revealHighlight = state.highlightID != ""
	}

	moveHighlight := func(delta int) {
		if id, ok := stepExecutionRow(rows, o.Models, state.highlightID, delta); ok {
			state.highlightID = id
			state.revealHighlight = true
			c.Invalidate()
		}
	}

	if !searchExpanded {
		renderExecutionScopeHeader(c, state, o, scope, rows.Count(), placeholder)
	}
	// The panel can still own a key delivered just as type-to-search opens the editor.
	if panelFocused && !o.Disabled {
		panel.OnShortcut(0, ui.KeyEnter, submit)
		if panel.Shortcut(0, ui.KeyDown) {
			step = 1
		}
		if panel.Shortcut(0, ui.KeyUp) {
			step = -1
		}
	}
	if step != 0 {
		moveHighlight(step)
	}

	focusedModel := renderExecutionModelList(c, state, o, catalog, rows, scope, selectModel, narrow)
	if !searchExpanded && !o.Disabled && rail.FocusWithin() {
		stepModel := func(delta int) {
			if focusedModel != "" {
				state.highlightID = focusedModel
			}
			moveHighlight(delta)
			state.focusNextModel = state.highlightID
		}
		rail.OnShortcut(0, ui.KeyDown, func() { stepModel(1) }).
			OnShortcut(0, ui.KeyUp, func() { stepModel(-1) })
	}
	return escape
}

func renderExecutionSearch(c *ui.Context, state *ExecutionState, o ExecutionOptions, placeholder string, submit func()) (step int, escape bool) {
	tok := theme.TokensOf(c)
	c.Key("exec-search-row")
	searchRow := overlay.SearchRow(c, execModelHeaderHeight, 6).FillWidth().Padding(0, 8, 0, 10)
	overlay.ApplySearchRowFocus(tok, searchRow, tok.Radius.Control)
	searchRow.Children(func() {
		ui.Icon(c, icons.Search()).Size(14, 14).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
		c.Key("exec-search-input")
		clearLabel := i18n.Text(c, "selectClear", nil)
		collapseSearch := func() { state.collapseSearch(c) }
		inp := input.SearchInput(c, &state.Query, input.SearchOptions{
			Placeholder:  placeholder,
			ClearLabel:   clearLabel,
			HideIcon:     true,
			Size:         button.Compact,
			Appearance:   input.Borderless,
			Disabled:     o.Disabled,
			ReduceMotion: o.ReduceMotion,
			OnClear:      collapseSearch,
		}).Bind(&state.searchInput).Height(28).FontSize(tok.Typography.Label).SelectionColor(tok.Selection.TextSurface)
		keys := overlay.TrackPreedit(inp)
		if o.Disabled {
			return
		}
		inp.OnTextKey(func(k ui.TextKey) bool {
			return k.Key == ui.KeyEnter && keys.Composing(k)
		}).OnSubmit(submit).AutoFocus()
		if keys.Shortcut(inp, 0, ui.KeyDown) {
			step = 1
		}
		if keys.Shortcut(inp, 0, ui.KeyUp) {
			step = -1
		}
		escape = keys.Shortcut(inp, 0, ui.KeyEscape)

		// The expanded empty search still needs a pointer target to collapse it.
		if state.Query == "" {
			button.IconButton(c.Key("exec-search-collapse"), clearLabel, icons.X(), button.Style{
				Size:         button.Mini,
				Variant:      button.Quiet,
				ReduceMotion: o.ReduceMotion,
			}).TabStop(false).KeepFocus().OnClick(collapseSearch)
		}
	})
	return step, escape
}

func (s *ExecutionState) collapseSearch(c *ui.Context) {
	s.Query = ""
	s.searchOpen = false
	s.panelRoot.Focus(c)
	c.Invalidate()
}

func renderExecutionScopeHeader(c *ui.Context, state *ExecutionState, o ExecutionOptions, scope executionScope, count int, placeholder string) {
	tok := theme.TokensOf(c)

	title := i18n.Text(c, "composerModelLabel", nil)
	if len(o.Providers) > 0 {
		title = i18n.Text(c, "composerExecAllProviders", nil)
		if scope.ProviderID == ExecutionProviderFavorites {
			title = i18n.Text(c, "composerExecFavorites", nil)
		} else if p, ok := findExecutionProvider(o.Providers, scope.ProviderID); ok {
			title = p.Label
		}
	}

	c.Key("exec-scope-header")
	ui.Row(c).FillWidth().Height(execModelHeaderHeight).Padding(0, 8, 0, 10).Gap(6).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		ui.Row(c).MinWidth(0).Grow(1).AlignItems(ui.Center).Gap(5).Children(func() {
			ui.Text(c, title).MinWidth(0).FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Secondary).SingleLine().Ellipsis("…")
			if count > 0 {
				ui.Text(c, fmt.Sprintf("%d", count)).FontSize(tok.Typography.Micro).FontWeight(500).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine().Shrink(0)
			}
		})
		if !o.Disabled {
			c.Key("exec-search-trigger")
			btn := button.IconButton(c, placeholder, icons.Search(), button.Style{
				Size:         button.Compact,
				Variant:      button.Quiet,
				ReduceMotion: o.ReduceMotion,
			})
			btn.OnClick(func() {
				state.searchOpen = true
				state.searchInput.Focus(c)
				c.Invalidate()
			})
		}
	})
}

// The viewport reserves space from the full catalog so filtering only changes
// its contents. Side-by-side rails reserve whole rows and can use extra height
// supplied by the control stage, up to the existing scroll limit.
func executionModelViewport(c *ui.Context, modelCount int, narrow bool) ui.Element {
	stride := execModelRowHeight + execModelListGap
	inset := 2*execModelListPadding - execModelListGap
	catalogHeight := inset + float32(modelCount)*stride
	list := ui.Scroll(c.Key("exec-model-scroll")).FillWidth().MinHeight(0).
		Padding(execModelListPadding).Gap(execModelListGap)
	if narrow {
		return list.Height(min(catalogHeight, execModelListNarrowMax))
	}
	fullRows := int((execModelListMaxHeight - inset) / stride)
	return list.Height(min(catalogHeight, inset+float32(fullRows)*stride)).
		Grow(1).MaxHeight(min(catalogHeight, execModelListMaxHeight))
}

func renderExecutionModelList(
	c *ui.Context,
	state *ExecutionState,
	o ExecutionOptions,
	catalog *executionCatalog,
	rows executionRows,
	scope executionScope,
	selectModel func(string),
	narrow bool,
) string {
	var focusedModel string
	focusModel := state.focusNextModel
	state.focusNextModel = ""
	tok := theme.TokensOf(c)
	toggleFavorite := o.OnToggleFavorite
	canStar := toggleFavorite != nil && !o.Disabled

	divider.Divider(c, divider.Options{Decorative: true})
	executionModelViewport(c, len(o.Models), narrow).
		Role(ui.RoleListBox).Label(i18n.Text(c, "composerModelLabel", nil)).Children(func() {
		if rows.Count() == 0 {
			c.Key("exec-model-empty")
			ui.Row(c).FillWidth().Height(execModelRowHeight).Padding(0, 16).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(c, i18n.Text(c, "composerExecModelEmpty", nil)).
					FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
			})
			return
		}
		if scope.CrossProvider() {
			syncExecutionProviders(catalog, o.Providers)
		}
		for pos := range rows.Count() {
			model := &o.Models[rows.ModelIndex(pos)]
			id := model.ID
			selected := id == o.ModelID
			highlighted := id == state.highlightID && !selected
			disabled := o.Disabled || model.Disabled

			c.Key("model-" + keyPart(id))
			rowWrap := ui.Row(c).FillWidth().MinWidth(0).Height(execModelRowHeight).Radius(tok.Radius.Control).AlignItems(ui.Center)
			if state.revealHighlight && id == state.highlightID {
				rowWrap.ScrollIntoView()
				state.revealHighlight = false
			}
			var fill ui.Color
			switch {
			case !disabled && rowWrap.Pressed():
				fill = tok.Surface.Pressed
			case selected:
				fill = tok.Selection.Surface
			case highlighted || !disabled && rowWrap.Hovered():
				fill = tok.Surface.Hover
			}
			rowWrap.Background(fill)
			oledControl(tok, rowWrap, false, id == state.highlightID || rowWrap.FocusWithin())
			bg := executionModelBackdrop(tok, fill)
			metaInk := paintutil.FitInk(tok.Text.Muted, bg, theme.ContrastNormalText, tok.Selection.Text)
			iconInk := paintutil.FitInk(tok.Text.Secondary, bg, theme.ContrastNonText, tok.Selection.Text)
			showFavDot := model.Favorite && !scope.Favorites() && !disabled
			ambiguous := rows.Ambiguous(pos)
			sourceBadge := ""
			if scope.CrossProvider() {
				sourceBadge = executionModelSourceBadge(catalog, model, o.Providers, ambiguous)
			}
			meta := formatExecutionCompactMeta(model.Meta)
			if sourceBadge != "" {
				if meta == "" {
					meta = sourceBadge
				} else {
					meta = sourceBadge + " · " + meta
				}
			}

			rowWrap.Children(func() {
				c.Key("select")
				// The model row groups metadata alongside the independent favorite action.
				row := ui.ButtonBase(c).
					Grow(1).MinWidth(0).FillHeight().
					Gap(7).
					Radius(tok.Radius.Control).
					Background(ui.Transparent).
					AlignItems(ui.Center).
					Justify(ui.Start).
					Disabled(disabled).
					Role(ui.RoleOption).
					AccessSelected(selected).
					Label(model.Label)
				if rowWrap.FocusWithin() {
					focusedModel = id
				}
				if focusModel == id && focusModel != "" && !disabled {
					row.Focus()
				}
				if meta != "" {
					row.Description(meta)
				}

				// Show star toggle on hover or keyboard focus (either on the row or
				// while Tab-focused on the star button itself, which uses KeepFocus
				// so pointer clicks never focus it).
				starFocused := rowWrap.FocusWithin() && !row.Focused()
				showStar := canStar && !disabled && (rowWrap.Hovered() || row.FocusVisible() || starFocused)
				displayMeta := meta
				if showStar {
					if ambiguous && sourceBadge != "" {
						displayMeta = sourceBadge
					} else {
						displayMeta = ""
					}
				}
				if showStar {
					row.Padding(0, 2, 0, 8)
				} else {
					row.Padding(0, 8, 0, 8)
				}

				if disabled {
					row.Opacity(0.55)
				} else {
					row.Cursor(ui.CursorPointer)
					row.OnClick(func() { selectModel(id) })
				}

				row.Children(func() {
					if model.Icon != nil {
						c.Key("icon")
						icColor := iconInk
						if disabled {
							icColor = tok.Text.Muted
						} else if selected {
							icColor = tok.Text.Primary
						}
						ui.Icon(c, model.Icon).Size(14, 14).TextColor(icColor).Shrink(0).AccessHidden(true)
					}
					weight := 500
					if selected {
						weight = 600
					}
					txtColor := tok.Text.Primary
					if disabled {
						txtColor = tok.Text.Muted
					}
					// The name keeps its natural width up to a floor before the
					// trailing meta gives way, so filtering never squeezes names.
					nameW, _ := c.MeasureText(0, ui.Span{Text: model.Label, Size: tok.Typography.Label, Weight: weight})
					if showFavDot {
						nameW += 9.5
					}
					ui.Row(c).Grow(1).MinWidth(min(nameW, execModelNameFloor)).AlignItems(ui.Center).Gap(5).Children(func() {
						ui.Text(c, model.Label).MinWidth(0).FontSize(tok.Typography.Label).FontWeight(weight).TextColor(txtColor).SingleLine().Ellipsis("…").AccessHidden(true)
						if showFavDot {
							ui.Box(c).Size(4.5, 4.5).Radius(theme.RadiusPill).Background(tok.Accent.Amber.Mark).Shrink(0).AccessHidden(true)
						}
					})
					if displayMeta != "" {
						ui.Text(c, displayMeta).FontSize(tok.Typography.Micro).FontWeight(500).TextColor(metaInk).SingleLine().
							MinWidth(0).Shrink(1).Ellipsis("…").AccessHidden(true)
					}
					if selected && !showStar {
						c.Key("current")
						ui.Icon(c, icons.Check()).Size(12, 12).TextColor(tok.Selection.Mark).Shrink(0).AccessHidden(true)
					}
				})

				// Hover/keyboard-focus favorite star toggle aligned flush with the right spec margin.
				if showStar {
					c.Key("fav")
					favLabel := i18n.Text(c, "composerExecPinFavorite", map[string]any{"label": model.Label})
					if model.Favorite {
						favLabel = i18n.Text(c, "composerExecUnpinFavorite", map[string]any{"label": model.Label})
					}
					starIcon := icons.Star()
					if model.Favorite {
						starIcon = icons.StarFilled()
					}
					starBtn := button.IconButton(c, favLabel, starIcon, button.Style{
						Size:         button.Mini,
						Variant:      button.Quiet,
						Selected:     model.Favorite,
						ReduceMotion: o.ReduceMotion,
					}).MarginEnd(3).KeepFocus()
					if model.Favorite {
						starBtn.TextColor(tok.Accent.Amber.Mark)
					}
					starBtn.OnClick(func() {
						toggleFavorite(id)
						c.Invalidate()
					})
				}
			})
		}
	})
	return focusedModel
}

// execModelNameFloor is the width a model name keeps before trailing meta
// yields.
const execModelNameFloor float32 = 112

func formatExecutionCompactMeta(meta string) string {
	return composercore.FormatExecutionCompactMeta(meta)
}

func executionModelBackdrop(tok theme.Tokens, fill ui.Color) ui.Color {
	if tok.Traits.FlatRestingSurfaces {
		// oledControl paints a black face and uses the border for state.
		return tok.Surface.Canvas
	}
	host := theme.Composite(tok.Surface.Subtle, tok.Surface.Canvas)
	return theme.Composite(fill, host)
}
