package composer

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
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

type modelList struct {
	models          []ExecutionModel
	providers       []ExecutionProvider
	selected, focus string
	scope           executionScope
	canStar         bool
}

func sameExecutionProviders(a, b []ExecutionProvider) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func sameExecutionModels(a, b []ExecutionModel) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		x, y := &a[i], &b[i]
		if x.ID != y.ID || x.Label != y.Label || x.Meta != y.Meta || x.Provider != y.Provider || x.ProviderID != y.ProviderID || x.Favorite != y.Favorite || x.Disabled != y.Disabled || x.Icon != y.Icon {
			return false
		}
	}
	return true
}

func cloneExecutionModels(src []ExecutionModel) []ExecutionModel {
	if len(src) == 0 {
		return nil
	}
	cp := make([]ExecutionModel, len(src))
	copy(cp, src)
	return cp
}

func cloneExecutionProviders(src []ExecutionProvider) []ExecutionProvider {
	if len(src) == 0 {
		return nil
	}
	cp := make([]ExecutionProvider, len(src))
	copy(cp, src)
	return cp
}

func sameModelList(a, b *modelList) bool {
	return a.scope == b.scope &&
		a.selected == b.selected &&
		a.canStar == b.canStar &&
		a.focus == b.focus &&
		sameExecutionProviders(a.providers, b.providers) &&
		sameExecutionModels(a.models, b.models)
}

func renderExecutionModels(eb *execBinding, panel, rail ui.Element, narrow func() bool, searchExpanded func() bool) {
	state := eb.state
	placeholder := func() string { return eb.searchPlaceholder() }
	catalog := new(executionCatalog)
	selectModel := func(id string) {
		if !eb.guard() || id == "" {
			return
		}
		models := readers.UntrackValue(func() []ExecutionModel { return eb.models() })
		model, ok := findExecutionModel(models, id)
		if !ok || model.Disabled {
			return
		}
		state.highlightID = id
		eb.fireModel(id)
	}
	peekCatalog := func() ([]ExecutionModel, []ExecutionProvider, string, string) {
		var models []ExecutionModel
		var provs []ExecutionProvider
		var provID, modelID string
		readers.Untrack(func() {
			models = eb.models()
			provs = eb.providers()
			provID = eb.providerID()
			modelID = eb.modelID()
		})
		return models, provs, provID, modelID
	}
	submit := func() {
		if !eb.guard() {
			return
		}
		models, provs, provID, modelID := peekCatalog()
		rows := projectExecutionCatalog(catalog, models, state.executionScope(provs, models, provID, modelID, eb.o.OnToggleFavorite != nil))
		id := highlightExecutionRow(rows, models, state.highlightID, modelID, state.Query != state.lastQuery)
		selectModel(id)
	}
	buttons := map[string]ui.Element{}
	step := func(delta int) {
		if !eb.guard() {
			return
		}
		models, provs, provID, modelID := peekCatalog()
		rows := projectExecutionCatalog(catalog, models, state.executionScope(provs, models, provID, modelID, eb.o.OnToggleFavorite != nil))
		if state.Query != state.lastQuery {
			state.highlightID = highlightExecutionRow(rows, models, state.highlightID, modelID, true)
			state.lastQuery = state.Query
		}
		if id, ok := stepExecutionRow(rows, models, state.highlightID, delta); ok {
			state.highlightID = id
			if rail.FocusWithin() && !searchExpanded() {
				if btn := buttons[id]; btn.Valid() {
					btn.Focus(ui.FocusOptions{FocusVisible: true})
					btn.ScrollIntoView(ui.ScrollIntoViewOptions{})
				}
				return
			}
			state.revealHighlight = true
			state.Refresh()
		}
	}
	panel.OnShortcut(0, ui.KeyEnter, func() {
		if panel.Focused() {
			submit()
		}
	})
	panel.OnShortcut(0, ui.KeyDown, func() {
		if panel.Focused() {
			step(1)
		}
	}).OnShortcut(0, ui.KeyUp, func() {
		if panel.Focused() {
			step(-1)
		}
	})
	rail.OnShortcut(0, ui.KeyDown, func() { step(1) }).OnShortcut(0, ui.KeyUp, func() { step(-1) })
	ui.Show(searchExpanded, func() { renderExecutionSearch(eb, placeholder, submit, step) }, func() {
		ui.Dynamic(func() {
			state.changes.Get()
			models := eb.models()
			provs := eb.providers()
			scope := state.executionScope(provs, models, eb.providerID(), eb.modelID(), eb.o.OnToggleFavorite != nil)
			rows := projectExecutionCatalog(catalog, models, scope)
			renderExecutionScopeHeader(eb, provs, scope, rows.Count(), placeholder())
		})
	})
	list := ui.NewMemoFunc(func() *modelList {
		state.changes.Get()
		models := eb.models()
		provs := eb.providers()
		modelID := eb.modelID()
		scope := state.executionScope(provs, models, eb.providerID(), modelID, eb.o.OnToggleFavorite != nil)
		return &modelList{cloneExecutionModels(models), cloneExecutionProviders(provs), modelID, state.highlightID, scope, eb.o.OnToggleFavorite != nil}
	}, sameModelList)
	ui.Dynamic(func() {
		v := list.Get()
		clear(buttons)
		scope := v.scope
		rows := projectExecutionCatalog(catalog, v.models, scope)
		queryChanged := state.Query != state.lastQuery
		state.highlightID = highlightExecutionRow(rows, v.models, state.highlightID, v.selected, queryChanged)
		if queryChanged {
			state.lastQuery = state.Query
			state.revealHighlight = state.highlightID != ""
		}
		renderExecutionModelList(eb, v.models, v.providers, v.selected, catalog, rows, scope, selectModel, narrow, buttons)
	})
}

func execSearchInputStyle(tok *theme.Tokens) style.Attr {
	return style.Of(style.FontSize(tok.Typography.Label), style.SelectionColor(tok.Selection.TextSurface))
}

func renderExecutionSearch(eb *execBinding, placeholder func() string, submit func(), step func(int)) {
	state := eb.state
	tokens := theme.TokensOf()

	searchRow := overlay.SearchRow(execModelHeaderHeight, 6).Style(style.Width(style.Fill)).Style(style.Padding(0, 8, 0, 10))
	overlay.ApplySearchRowFocus(searchRow, 0)
	searchRow.Children(func() {
		ui.Icon(icons.Search()).Style(style.Width(14), style.Height(14), paintutil.MutedText(tokens), style.NoShrink(true)).AccessHidden(true)

		c := eb.ctx
		clearLabel := func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "selectClear", nil) }
		collapseSearch := func() { state.collapseSearch() }
		value := ui.NewSignal(state.Query)
		ui.Watch(value.Get, func(v, _ string) {
			if v != state.Query {
				state.Query = v
				state.Refresh()
			}
		})
		ui.Watch(state.changes.Get, func(_, _ uint64) { value.Set(state.Query) })
		inp := input.SearchInput(value, input.SearchOptions{
			Placeholder: placeholder,
			ClearLabel:  clearLabel,
			HideIcon:    true,
			Size:        button.Compact,
			Appearance:  input.Borderless,
			ReadOnly:    eb.gate.disabled.Get,
			OnClear:     collapseSearch,
		})
		inp.OnChange(func() { state.Query = value.Peek(); state.Refresh() })
		inp.Ref(&state.searchInput).Style(style.Height(28), theme.Style(execSearchInputStyle))
		hub := overlay.NewInputHub()
		searchRow.ObserveInput(func(ev ui.InputEvent) { hub.Dispatch(ev) })
		keys := overlay.TrackPreedit(inp, hub)
		if eb.o.OnSearchInput != nil {
			eb.o.OnSearchInput(inp)
		}
		inp.OnTextKey(func(k ui.TextKey) bool {
			return k.Key == ui.KeyEnter && keys.Composing(k)
		}).OnSubmit(func() {
			if inp.Valid() && eb.guard() {
				eb.scheduleSubmit(submit)
			}
		}).AutoFocus()
		keys.OnShortcut(inp.Element, 0, ui.KeyDown, func() { step(1) })
		keys.OnShortcut(inp.Element, 0, ui.KeyUp, func() { step(-1) })
		keys.OnShortcut(inp.Element, 0, ui.KeyEscape, func() {
			if eb.guard() {
				collapseSearch()
			}
		})
		ui.Show(func() bool { return value.Get() == "" && !eb.disabled() }, func() {
			clearBtn := button.IconButton(ui.Untrack(clearLabel), icons.X(), button.Style{
				Size:    button.Mini,
				Variant: button.Quiet,
			}).Label(clearLabel).TabStop(false).KeepFocus()
			mount.BindGuardedClick(clearBtn, func() bool { return eb.guard() }, collapseSearch)
		})
	})
}

func (s *ExecutionState) collapseSearch() {
	s.Query = ""
	s.searchOpen = false
	s.Refresh()
	panel := s.panelRoot
	ui.Current().Post(func() {
		if panel.Valid() {
			panel.Focus()
		}
	})
}

func renderExecutionScopeHeader(eb *execBinding, providers []ExecutionProvider, scope executionScope, count int, placeholder string) {
	state := eb.state
	tokens := theme.TokensOf()

	title := i18n.Text("composerModelLabel", nil)
	if len(providers) > 0 {
		title = i18n.Text("composerExecAllProviders", nil)
		if scope.ProviderID == ExecutionProviderFavorites {
			title = i18n.Text("composerExecFavorites", nil)
		} else if p, ok := findExecutionProvider(providers, scope.ProviderID); ok {
			title = p.Label
		}
	}

	ui.Row().
		Key("exec-scope-header").
		Style(style.Width(style.Fill), style.Height(execModelHeaderHeight), style.Padding(0, 8, 0, 10), style.Gap(6), style.Align(style.Center), style.Justify(style.SpaceBetween)).
		Children(func() {
			ui.Row().Style(style.MinWidth(0), style.Grow(1), style.Align(style.Center), style.Gap(5)).Children(func() {
				ui.Text(title).Style(style.MinWidth(0), paintutil.SecondaryCaption(tokens), style.FontWeight(600), style.SingleLine(true), style.Ellipsis("…"))
				if count > 0 {
					ui.Textf("%d", count).Style(microStyle(tokens), style.FontWeight(500), style.FontFeatures("tnum"), style.SingleLine(true), style.NoShrink(true))
				}
			})
			if !eb.disabled() {
				btn := button.IconButton(placeholder, icons.Search(), button.Style{
					Size:    button.Compact,
					Variant: button.Quiet,
				})
				mount.BindGuardedClick(btn, func() bool { return eb.guard() }, func() {
					state.searchOpen = true
					state.Refresh()
				})
			}
		})
}

// The viewport reserves space from the full catalog so filtering only changes
// its contents. Side-by-side rails reserve whole rows and can use extra height
// supplied by the control stage, up to the existing scroll limit.
func executionModelViewport(modelCount int, narrow func() bool) ui.Element {
	stride := execModelRowHeight + execModelListGap
	inset := 2*execModelListPadding - execModelListGap
	catalogHeight := inset + float32(modelCount)*stride
	list := ui.ScrollView().Key("exec-model-scroll").Style(style.Width(style.Fill), style.MinHeight(0), style.Overflow(style.Scroll), style.Padding(execModelListPadding), style.Gap(execModelListGap))
	fullRows := int((execModelListMaxHeight - inset) / stride)
	return list.Style(style.Dynamic(func() style.Attr {
		if narrow() {
			return style.Height(min(catalogHeight, execModelListNarrowMax))
		}
		return style.Of(style.Height(min(catalogHeight, inset+float32(fullRows)*stride)),
			style.Grow(1), style.MaxHeight(min(catalogHeight, execModelListMaxHeight)))
	}))
}

func renderExecutionModelList(
	eb *execBinding,
	models []ExecutionModel,
	providers []ExecutionProvider,
	selectedModelID string,
	catalog *executionCatalog,
	rows executionRows,
	scope executionScope,
	selectModel func(string),
	narrow func() bool,
	buttons map[string]ui.Element,
) {
	state := eb.state
	tokens := theme.TokensOf()
	amber := func() style.Color { return tokens.Get().Accent.Amber.Mark }
	hostDisabled := eb.disabled()
	canStar := eb.o.OnToggleFavorite != nil && !hostDisabled

	divider.Divider(divider.Options{Decorative: true})
	executionModelViewport(len(models), narrow).
		Role(ui.RoleListBox).Label(i18n.Live(eb.ctx, "composerModelLabel")).Children(func() {
		if rows.Count() == 0 {
			ui.Row().Key("exec-model-empty").Style(style.Width(style.Fill), style.Height(execModelRowHeight), style.Padding(0, 16), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				ui.Text(i18n.Live(eb.ctx, "composerExecModelEmpty")).
					Style(captionStyle(tokens), style.SingleLine(true))
			})
			return
		}
		if scope.CrossProvider() {
			syncExecutionProviders(catalog, providers)
		}
		for pos := range rows.Count() {
			model := &models[rows.ModelIndex(pos)]
			id := model.ID
			selected := id == selectedModelID
			highlighted := id == state.highlightID && !selected
			disabled := hostDisabled || model.Disabled

			rowWrap := ui.Row().Key("model-"+keyPart(id)).Style(style.Width(style.Fill), style.MinWidth(0), style.Height(execModelRowHeight), paintutil.ControlRadius(tokens), style.Align(style.Center))
			if state.revealHighlight && id == state.highlightID {
				rowWrap.ScrollIntoView(ui.ScrollIntoViewOptions{})
				state.revealHighlight = false
			}
			fill := func(tok *theme.Tokens) style.Color {
				switch {
				case selected:
					return tok.Selection.Surface
				case highlighted:
					return tok.Surface.Hover
				}
				return style.Color{}
			}
			hot := ui.NewSignal(false)
			rowWrap.OnHover(hot.Set)
			rowWrap.Style(theme.Style(func(tok *theme.Tokens) style.Attr {
				return style.Of(style.Background(fill(tok)), style.Hover(style.Background(tok.RestingSurface(tok.Surface.Hover))),
					style.Pressed(style.Background(tok.RestingSurface(tok.Surface.Pressed))))
			}))
			bindOLEDControl(tokens, rowWrap, false, id == state.highlightID)
			showFavDot := model.Favorite && !scope.Favorites() && !disabled
			ambiguous := rows.Ambiguous(pos)
			sourceBadge := ""
			if scope.CrossProvider() {
				sourceBadge = executionModelSourceBadge(catalog, model, providers, ambiguous)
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
				// The model row groups metadata alongside the independent favorite action.
				row := ui.ButtonBase().
					Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill), style.Gap(7), paintutil.ControlRadius(tokens), style.Background(style.Transparent), style.Align(style.Center), style.Justify(style.Start)).
					Disabled(disabled).
					Role(ui.RoleOption).
					AccessSelected(selected).
					Label(model.Label)

				if meta != "" {
					row.Description(meta)
				}

				// Show star toggle on hover or keyboard focus (either on the row or
				// while Tab-focused on the star button itself, which uses KeepFocus
				// so pointer clicks never focus it).
				showStar := func() bool {
					return canStar && !disabled && (hot.Get() || row.FocusVisible() || rowWrap.FocusWithin() && !row.Focused())
				}
				buttons[id] = row
				row.OnFocus(func(v bool) {
					if v {
						state.highlightID = id
					}
				})
				row.OnKey(func(k ui.KeyEvent) bool {
					if k.Mods == 0 && k.Key == ui.KeyEnter && !disabled {
						selectModel(id)
						return true
					}
					return false
				})
				row.Style(style.Dynamic(func() style.Attr {
					if showStar() {
						return style.Padding(0, 2, 0, 8)
					}
					return style.Padding(0, 8)
				}))
				if disabled {
					row.Style(ui.LiveOpacity(0.55))
				} else {
					row.Style(style.Cursor(style.CursorPointer))
					rowBlocked := mount.GuardTargetRelease(row, func() func() bool {
						return func() bool {
							if !eb.guard() {
								return false
							}
							models := readers.UntrackValue(func() []ExecutionModel { return eb.models() })
							m, ok := findExecutionModel(models, id)
							return ok && !m.Disabled
						}
					})
					row.OnClick(func() {
						if !rowBlocked() {
							selectModel(id)
						}
					})
				}

				row.Children(func() {
					if model.Icon != nil {
						icColor := func() style.Color {
							tok := tokens.Get()
							if disabled {
								return tok.Text.Muted
							}
							if selected {
								return tok.Text.Primary
							}
							bg := executionModelBackdrop(*tok, fill(tok))
							return paintutil.FitInk(tok.Text.Secondary, bg, theme.ContrastNonText, tok.Selection.Text)
						}
						ui.Icon(model.Icon).Style(style.Width(14), style.Height(14), style.TextColor(icColor), style.NoShrink(true)).AccessHidden(true)
					}
					weight := 500
					if selected {
						weight = 600
					}
					nameStyle := modelLabelStyle(tokens, disabled)
					nameWidth := func() float32 {
						nameW := ui.ShapeRichText([]ui.Span{{Text: model.Label}}, style.Of(style.FontSize(tokens.Get().Typography.Label), style.FontWeight(style.Weight(weight))), 0).Width
						if showFavDot {
							nameW += 9.5
						}
						return min(nameW, execModelNameFloor)
					}
					ui.Row().Style(style.Grow(1), style.MinWidth(nameWidth), style.Align(style.Center), style.Gap(5)).Children(func() {
						ui.Text(model.Label).
							Style(style.MinWidth(0), nameStyle, style.FontWeight(style.Weight(weight)), style.SingleLine(true), style.Ellipsis("…")).
							AccessHidden(true)
						if showFavDot {
							ui.Box().Style(style.Width(4.5), style.Height(4.5), style.Radius(theme.RadiusPill), style.Background(amber), style.NoShrink(true)).AccessHidden(true)
						}
					})
					ui.Dynamic(func() {
						displayMeta := meta
						if showStar() {
							displayMeta = ""
							if ambiguous {
								displayMeta = sourceBadge
							}
						}
						if displayMeta != "" {
							ui.Text(displayMeta).
								Style(theme.Style(func(tok *theme.Tokens) style.Attr {
									bg := executionModelBackdrop(*tok, fill(tok))
									ink := paintutil.FitInk(tok.Text.Muted, bg, theme.ContrastNormalText, tok.Selection.Text)
									return style.Of(style.FontSize(tok.Typography.Micro), style.TextColor(ink))
								}), style.FontWeight(500), style.SingleLine(true), style.MinWidth(0), style.Shrink(1), style.Ellipsis("…")).
								AccessHidden(true)
						}
						if selected && !showStar() {
							ui.Icon(icons.Check()).Style(style.Width(12), style.Height(12), style.TextColor(func() style.Color { return tokens.Get().Selection.Mark }), style.NoShrink(true)).AccessHidden(true)
						}
					})
				})
				// Hover/keyboard-focus favorite star toggle aligned flush with the right spec margin.
				ui.Show(showStar, func() {
					favLabel := i18n.Text("composerExecPinFavorite", map[string]any{"label": model.Label})
					if model.Favorite {
						favLabel = i18n.Text("composerExecUnpinFavorite", map[string]any{"label": model.Label})
					}
					starIcon := icons.Star()
					if model.Favorite {
						starIcon = icons.StarFilled()
					}
					starBtn := button.IconButton(favLabel, starIcon, button.Style{
						Size:     button.Mini,
						Variant:  button.Quiet,
						Selected: prop.Flag(model.Favorite),
					}).Style(style.MarginEnd(3)).KeepFocus()
					if model.Favorite {
						starBtn.Style(style.TextColor(amber))
					}
					toggle := func() {
						if !eb.guard() {
							return
						}
						eb.fireFavorite(id)
						state.Refresh()
					}
					starBlocked := mount.GuardTargetRelease(starBtn, func() func() bool {
						return func() bool {
							if !eb.guard() {
								return false
							}
							models := readers.UntrackValue(func() []ExecutionModel { return eb.models() })
							m, ok := findExecutionModel(models, id)
							return ok && !m.Disabled
						}
					})
					starBtn.OnClick(func() {
						if !starBlocked() {
							toggle()
						}
					}).OnKey(func(k ui.KeyEvent) bool {
						if k.Key == ui.KeyEnter && k.Mods == 0 {
							toggle()
							return true
						}
						return false
					})
				})
			})
		}
	})
}

// execModelNameFloor is the width a model name keeps before trailing meta
// yields.
const execModelNameFloor float32 = 112

func formatExecutionCompactMeta(meta string) string {
	return composercore.FormatExecutionCompactMeta(meta)
}

func executionModelBackdrop(tok theme.Tokens, fill style.Color) style.Color {
	if tok.Traits.FlatRestingSurfaces {
		// oledControl paints a black face and uses the border for state.
		return tok.Surface.Canvas
	}
	host := theme.Composite(tok.Surface.Subtle, tok.Surface.Canvas)
	return theme.Composite(fill, host)
}
