package modelpicker

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/composerface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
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
	execModelRowGap        float32 = 7
	execModelEndIconSize   float32 = 12
)

type modelList struct {
	models    []Model
	providers []Provider
	selected  string
	scope     executionScope
	canStar   bool
}

func sameExecutionModels(a, b []Model) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		x, y := &a[i], &b[i]
		if x.ID != y.ID || x.Label != y.Label || x.ShortLabel != y.ShortLabel || x.Meta != y.Meta || x.Provider != y.Provider || x.ProviderID != y.ProviderID || x.Favorite != y.Favorite || x.Disabled != y.Disabled || x.Icon != y.Icon {
			return false
		}
	}
	return true
}

func sameModelList(a, b *modelList) bool {
	return a.scope == b.scope &&
		a.selected == b.selected &&
		a.canStar == b.canStar &&
		slices.Equal(a.providers, b.providers) &&
		sameExecutionModels(a.models, b.models)
}

func renderExecutionModels(eb *execBinding, panel, rail ui.Element, narrow func() bool, searchExpanded func() bool, searchEscape *mount.EscapePress) {
	state := eb.state
	placeholder := func() string { return eb.searchPlaceholder() }
	catalog := new(executionCatalog)
	modelEnabled := func(id string) bool {
		if !eb.guard() || id == "" {
			return false
		}
		model, ok := eb.modelForAction(id)
		return ok && !model.Disabled
	}
	selectModel := func(id string) {
		if !modelEnabled(id) {
			return
		}
		state.highlightID = id
		eb.fireModel(id)
	}
	peekScope := func(models []Model) (executionScope, string) {
		var provs []Provider
		var provID, modelID string
		readers.Untrack(func() {
			provs = eb.providers()
			provID = eb.providerID()
			modelID = eb.modelID()
		})
		return state.executionScope(provs, models, provID, modelID, eb.o.OnToggleFavorite != nil), modelID
	}
	submit := func() {
		if !eb.guard() {
			return
		}
		// Revalidate the queued submission even if the host has not notified yet.
		models := readers.UntrackValue(func() []Model { return eb.readModels() })
		scope, modelID := peekScope(models)
		rows := projectExecutionCatalog(catalog, models, scope)
		id := highlightExecutionRow(rows, models, state.highlightID, modelID, state.Query != state.lastQuery)
		selectModel(id)
	}
	buttons := map[string]ui.Element{}
	keyboard := ui.NewSignal(false).OwnedWrite()
	rail.OnPointerMove(func(_, _ float32) { keyboard.Set(false) })
	var highlight *ui.Signal[string]
	var focusStarID string
	step := func(delta int) {
		if !eb.guard() {
			return
		}
		models := eb.models.Peek()
		scope, modelID := peekScope(models)
		rows := projectExecutionCatalog(catalog, models, scope)
		if state.Query != state.lastQuery {
			state.highlightID = highlightExecutionRow(rows, models, state.highlightID, modelID, true)
			state.lastQuery = state.Query
		}
		if id, ok := stepExecutionRow(rows, models, state.highlightID, delta); ok {
			keyboard.Set(true)
			state.highlightID = id
			highlight.Set(id)
			if btn := buttons[id]; btn.Valid() {
				if rail.FocusWithin() && !eb.ctx.FocusTakesText() {
					btn.Focus(ui.FocusOptions{FocusVisible: true, PreventScroll: true})
				}
				// An embedded panel can itself be clipped by the page.
				btn.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: eb.picker})
			} else {
				state.revealHighlight = true
			}
		}
	}
	panel.OnKey(func(k ui.KeyEvent) bool {
		// Leave Enter to focused controls, including the header buttons.
		if k.Mods != 0 || k.Key != ui.KeyEnter || !panel.Focused() {
			return false
		}
		if !k.Repeat {
			submit()
		}
		return true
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
	ui.Show(searchExpanded, func() { renderExecutionSearch(eb, placeholder, submit, step, searchEscape) }, func() {
		ui.Dynamic(func() {
			state.changes.Get()
			models := eb.models.Get()
			provs := eb.providers()
			scope := state.executionScope(provs, models, eb.providerID(), eb.modelID(), eb.o.OnToggleFavorite != nil)
			rows := projectExecutionCatalog(catalog, models, scope)
			renderExecutionScopeHeader(eb, provs, scope, rows.Count(), placeholder())
		})
	})
	list := readers.MemoFunc(func() *modelList {
		state.changes.Get()
		models := eb.models.Get()
		provs := eb.providers()
		modelID := eb.modelID()
		scope := state.executionScope(provs, models, eb.providerID(), modelID, eb.o.OnToggleFavorite != nil)
		return &modelList{slices.Clone(models), slices.Clone(provs), modelID, scope, eb.o.OnToggleFavorite != nil}
	}, sameModelList)
	var scroll *ui.ScrollState
	var previous executionScope
	opening := eb.picker
	ui.Dynamic(func() {
		v := list.Get()
		clear(buttons)
		scope := v.scope
		// Search spans providers, so selecting a result can change the
		// provider without changing the list under the pointer.
		if scroll == nil || scope.Query != previous.Query || scope.Query == "" && scope.ProviderID != previous.ProviderID {
			scroll = ui.NewScrollState()
		}
		previous = scope
		rows := projectExecutionCatalog(catalog, v.models, scope)
		queryChanged := state.Query != state.lastQuery
		state.highlightID = highlightExecutionRow(rows, v.models, state.highlightID, v.selected, queryChanged)
		if queryChanged {
			state.lastQuery = state.Query
			state.revealHighlight = state.highlightID != ""
		} else if opening && v.selected != "" && state.highlightID == v.selected {
			state.revealHighlight = true
		}
		opening = false
		highlight = ui.NewSignal(state.highlightID).OwnedWrite()
		candidate := ui.NewMemo(func() string {
			if rail.FocusWithin() || panel.Focused() {
				return highlight.Get()
			}
			return ""
		})
		renderExecutionModelList(eb, panel, scroll, highlight, candidate.Get, keyboard.Get, v, catalog, rows, modelEnabled, selectModel, narrow, buttons, &focusStarID)
	})
}

func execSearchInputStyle(tok *theme.Tokens) style.Attr {
	return style.Of(style.FontSize(tok.Typography.Label), style.SelectionColor(tok.Selection.TextSurface))
}

func renderExecutionSearch(eb *execBinding, placeholder func() string, submit func(), step func(int), searchEscape *mount.EscapePress) {
	state := eb.state
	tokens := eb.gate.Tokens

	searchRow := overlay.SearchRow(execModelHeaderHeight, 6).Style(style.Width(style.Fill)).Style(style.Padding(0, 8, 0, 10))
	overlay.ApplySearchRowFocus(searchRow, 0)
	searchRow.Children(func() {
		ui.Icon(icons.Search()).Style(style.Width(14), style.Height(14), paintutil.MutedText(tokens), style.NoShrink(true)).AccessHidden(true)

		c := eb.ctx
		clearLabel := func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "inputSearchClear", nil) }
		collapseSearch := func() { state.collapseSearch() }
		value := ui.NewSignal(state.Query)
		readers.WatchString(value.Get, func(v, _ string) {
			state.SetQuery(v)
		})
		readers.WatchUint64(state.changes.Get, func(_, _ uint64) { value.Set(state.Query) })
		inp := input.SearchInput(value, input.SearchOptions{
			DisableEscapeClear: true,
			Placeholder:        placeholder,
			HideIcon:           true,
			Size:               button.Compact,
			Appearance:         input.Borderless,
			ReadOnly:           eb.gate.Disabled.Get,
			OnClear:            collapseSearch,
		})
		inp.OnChange(func() { state.SetQuery(value.Peek()) })
		inp.Style(style.Height(28), style.Dynamic(func() style.Attr { return execSearchInputStyle(tokens.Get()) }))
		hub := overlay.NewInputHub()
		mount.ObserveInput(searchRow, func(ev ui.InputEvent) { hub.Dispatch(ev) })
		keys := overlay.TrackPreedit(inp, hub)
		if eb.o.OnSearchInput != nil {
			eb.o.OnSearchInput(inp)
		}
		inp.OnKey(mount.RepeatEnter)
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
				searchEscape.Take()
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

// Keep lastQuery so the list can restore the selection when filtering ends.
func (s *State) clearSearch() {
	s.submitGen++
	s.Query = ""
	s.searchOpen = false
}

func (s *State) collapseSearch() {
	s.clearSearch()
	s.Refresh()
	panel := s.panelRoot
	c := ui.Current()
	c.Post(func() {
		if panel.Valid() && !c.FocusInOverlay() && !c.Root().FocusWithin() {
			panel.Focus(ui.FocusOptions{PreventScroll: true})
		}
	})
}

func renderExecutionScopeHeader(eb *execBinding, providers []Provider, scope executionScope, count int, placeholder string) {
	state := eb.state
	tokens := eb.gate.Tokens

	title := i18n.Text("composerModelLabel", nil)
	if len(providers) > 0 {
		title = i18n.Text("composerExecAllProviders", nil)
		if scope.ProviderID == ProviderFavorites {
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
					ui.Textf("%d", count).Style(composerface.MicroStyle(tokens), style.FontWeight(500), style.FontFeatures("tnum"), style.SingleLine(true), style.NoShrink(true))
				}
			})
			if !eb.disabled() {
				action := button.Style{Size: button.Compact, Variant: button.Quiet}
				if open := eb.o.OnOpenModelSettings; open != nil {
					settings := button.IconButton(i18n.Text("composerOpenModelSettings", nil), icons.Settings(), action).Key("exec-model-settings")
					mount.BindGuardedClick(settings, func() bool { return eb.guard() }, func() {
						if eb.picker {
							state.Dismiss()
						}
						open()
					})
				}
				btn := button.IconButton(placeholder, icons.Search(), action)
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
func executionModelViewport(modelCount int, searching bool, narrow func() bool) ui.Element {
	stride := execModelRowHeight + execModelListGap
	inset := 2*execModelListPadding - execModelListGap
	catalogHeight := inset + float32(modelCount)*stride
	list := ui.ScrollView().Key("exec-model-scroll").Style(style.Width(style.Fill), style.MinHeight(0), style.Overflow(style.Scroll), style.Padding(execModelListPadding), style.Gap(execModelListGap))
	// A single search hit can wrap without needing its own scroll bar.
	if modelCount == 1 && searching {
		return list.Style(style.MinHeight(catalogHeight))
	}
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
	panel ui.Element,
	scroll *ui.ScrollState,
	highlight *ui.Signal[string],
	candidate func() string,
	keyboard func() bool,
	v *modelList,
	catalog *executionCatalog,
	rows executionRows,
	modelEnabled func(string) bool,
	selectModel func(string),
	narrow func() bool,
	buttons map[string]ui.Element,
	focusStarID *string,
) {
	state := eb.state
	models, providers, scope := v.models, v.providers, v.scope
	tokens := eb.gate.Tokens
	amber := func() style.Color { return tokens.Get().Accent.Amber.Mark }
	hostDisabled := eb.disabled()
	canStar := eb.o.OnToggleFavorite != nil && !hostDisabled

	divider.Divider(divider.Options{Decorative: true})
	executionModelViewport(len(models), scope.Query != "", narrow).TrackScroll(scroll).
		Role(ui.RoleListBox).Label(i18n.Live(eb.ctx, "composerModelLabel")).Children(func() {
		pendingStarFocus := *focusStarID
		*focusStarID = ""
		if rows.Count() == 0 {
			ui.Row().Key("exec-model-empty").Style(style.Width(style.Fill), style.Height(execModelRowHeight), style.Padding(0, 16), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				ui.Text(i18n.Live(eb.ctx, "composerExecModelEmpty")).
					Style(paintutil.MutedCaption(tokens), style.SingleLine(true))
			})
			return
		}
		if scope.CrossProvider() {
			syncExecutionProviders(catalog, providers)
		}
		for pos := range rows.Count() {
			model := &models[rows.ModelIndex(pos)]
			id := model.ID
			selected := id != "" && id == v.selected
			disabled := hostDisabled || id == "" || model.Disabled

			rowWrap := ui.Row().Key("model-"+keyutil.KeyPart(id)).Style(style.Width(style.Fill), style.MinWidth(0), paintutil.ControlRadius(tokens), style.Align(style.Center))
			if state.revealHighlight && id != "" && id == state.highlightID {
				rowWrap.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: eb.picker})
				state.revealHighlight = false
			}
			rowFill := func(tok *theme.Tokens, hovered, pressed bool) style.Color {
				switch {
				case selected:
					if !disabled {
						if pressed {
							return tok.Selection.SurfacePressed
						}
						if hovered {
							return tok.Selection.SurfaceHover
						}
					}
					return tok.Selection.Surface
				case disabled:
					return tok.RestingSurface(style.Color{})
				case pressed:
					return tok.RestingSurface(tok.Surface.Pressed)
				case hovered || candidate() == id:
					return tok.RestingSurface(tok.Surface.Hover)
				default:
					return tok.RestingSurface(style.Color{})
				}
			}
			hot := ui.NewSignal(false)
			rowWrap.OnHover(hot.Set)
			rowWrap.Style(style.Dynamic(func() style.Attr {
				tok := tokens.Get()
				base := style.Background(rowFill(tok, false, false))
				if disabled {
					return base
				}
				return style.Of(
					base,
					style.Hover(style.Background(rowFill(tok, true, false))),
					style.Pressed(style.Background(rowFill(tok, true, true))),
				)
			}))
			if !disabled || selected {
				rowWrap.Style(style.Dynamic(func() style.Attr {
					return tokens.Get().CompactControlStyle(false, selected || candidate() == id)
				}))
			}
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
			weight := 500
			if selected {
				weight = 600
			}
			targetEnabled := func() func() bool { return func() bool { return modelEnabled(id) } }

			allowWrap := scope.Query != "" && meta != ""
			rowSize := style.Height(style.Fill)
			if allowWrap {
				rowSize = style.Of(style.MinHeight(execModelRowHeight), style.Padding(theme.SpaceMicro, 0))
			} else {
				rowWrap.Style(style.Height(execModelRowHeight))
			}
			rowWrap.Children(func() {
				// The model row groups metadata alongside the independent favorite action.
				row := ui.ButtonBase().
					Style(style.Grow(1), style.MinWidth(0), rowSize, style.Gap(execModelRowGap), paintutil.ControlRadius(tokens), style.Background(style.Transparent), style.Align(style.Center), style.Justify(style.Start)).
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
				var restoreStar *ui.Signal[bool]
				if pendingStarFocus != "" && pendingStarFocus == id && canStar && !disabled {
					restoreStar = ui.NewSignal(true)
				}
				showStar := func() bool {
					return canStar && !disabled && (hot.Get() || restoreStar != nil && restoreStar.Get() || row.FocusVisible() || rowWrap.FocusWithin() && !row.Focused())
				}
				buttons[id] = row
				row.OnFocus(func(v bool) {
					if v {
						highlight.Set(id)
						state.highlightID = id
					}
				})
				row.OnKey(func(k ui.KeyEvent) bool {
					if mount.RepeatActivation(k) {
						return true
					}
					if k.Mods == 0 && k.Key == ui.KeyEnter && !disabled {
						selectModel(id)
						return true
					}
					return false
				})
				// End-slot geometry aligns the 12 DIP check (7 + 12 + 7 = 26 DIP, center 13 DIP)
				// with the 20 DIP button.Mini star (3 + 20 + 3 = 26 DIP, center 13 DIP).
				row.Style(style.PaddingStart(8), style.Dynamic(func() style.Attr {
					if showStar() {
						return style.PaddingEnd(3)
					}
					return style.PaddingEnd(7)
				}))
				if disabled {
					row.Style(ui.LiveOpacity(0.55))
				} else {
					row.Style(style.Cursor(style.CursorPointer))
					rowBlocked := mount.GuardTargetRelease(row, targetEnabled)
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
							bg := executionModelBackdrop(*tok, rowFill(tok, hot.Get(), false))
							return paintutil.FitInk(tok.Text.Secondary, bg, theme.ContrastNonText, tok.Selection.Text)
						}
						ui.Icon(model.Icon).Style(style.Width(14), style.Height(14), style.TextColor(icColor), style.NoShrink(true)).AccessHidden(true)
					}
					nameStyle := modelLabelStyle(tokens, disabled)
					renderName := func(minW style.Length) {
						// A growing flex item has a zero basis. Use its intrinsic name
						// width when deciding whether the metadata fits on this line.
						var grow float32 = 1
						if allowWrap {
							grow = 0
						}
						ui.Row().Style(style.Grow(grow), style.MinWidth(minW), style.Align(style.Center), style.Gap(5)).Children(func() {
							// Keep the measured text mounted while keyboard navigation
							// removes it from hover hit testing.
							name := ui.Text(model.Label).
								Style(style.MinWidth(0), style.Shrink(1), nameStyle, style.FontWeight(style.Weight(weight)), style.SingleLine(true), style.Ellipsis("…")).
								AccessHidden(true).IgnoreInput(func() bool { return hot.Get() && keyboard() })
							cut := name.Truncated()
							name.Tooltip(func() string {
								if !cut.Get() {
									return ""
								}
								return modelNameHint(model, providers)
							})
							if showFavDot {
								ui.Box().Style(style.Width(4.5), style.Height(4.5), style.Radius(theme.RadiusPill), style.Background(amber), style.NoShrink(true)).AccessHidden(true)
							}
						})
					}
					if meta == "" {
						renderName(0)
					} else {
						// Share the inner flex span proportionally so inherited typography
						// and narrow first frames keep both the model name and metadata readable.
						nameFloor := style.Percent(48)
						if ambiguous {
							nameFloor = style.Percent(38)
						}
						line := ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.GapX(execModelRowGap))
						if allowWrap {
							// Let layout move the metadata as a unit, before truncating the name.
							nameFloor = 0
							line.Style(style.Wrap(true), style.Justify(style.SpaceBetween))
						}
						line.Children(func() {
							renderName(nameFloor)
							metaColor := func() style.Color {
								tok := tokens.Get()
								bg := executionModelBackdrop(*tok, rowFill(tok, hot.Get(), false))
								return paintutil.FitInk(tok.Text.Muted, bg, theme.ContrastNormalText, tok.Selection.Text)
							}
							ui.Text(meta).
								Style(paintutil.MicroSize(tokens), style.TextColor(metaColor), style.FontWeight(500), style.MinWidth(0), style.Shrink(1), style.SingleLine(true), style.Ellipsis("…")).
								AccessHidden(true)
						})
					}
					// Reserve the shared end slot at rest so checkmarks and favorite stars
					// occupy the same column without shifting trailing metadata.
					ui.Show(func() bool { return !showStar() }, func() {
						if selected {
							ui.Icon(icons.Check()).Style(style.Width(execModelEndIconSize), style.Height(execModelEndIconSize), style.TextColor(func() style.Color { return tokens.Get().Selection.Mark }), style.NoShrink(true)).AccessHidden(true)
						} else {
							ui.Box().Style(style.Width(execModelEndIconSize), style.Height(execModelEndIconSize), style.NoShrink(true)).AccessHidden(true)
						}
					})
				})
				// Hover/keyboard-focus favorite star toggle occupying the shared end slot.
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
					}).Style(style.MarginEnd(3), style.NoShrink(true)).KeepFocus()
					// Only the hover anchor can ignore input. Keep the button
					// available for clicks, Tab focus and the focused tooltip.
					starBtn.Tooltip(func() string {
						if starBtn.FocusVisible() {
							return favLabel
						}
						return ""
					})
					starBtn.Children(func() {
						ui.Box().Style(style.Position(style.Absolute), style.Insets(0)).
							AccessHidden(true).IgnoreInput(keyboard).Tooltip(favLabel)
					})
					if model.Favorite {
						starBtn.Style(style.TextColor(amber))
					}
					if restoreStar != nil && restoreStar.Peek() {
						eb.ctx.Post(func() {
							if !*eb.alive {
								return
							}
							defer restoreStar.Set(false)
							if !modelEnabled(id) || !starBtn.Valid() {
								return
							}
							// Only fill a focus vacancy left by list rebuild; never steal focus the host moved elsewhere.
							if !eb.ctx.Root().FocusWithin() && !panel.FocusWithin() && !eb.ctx.FocusInOverlay() && !eb.ctx.FocusTakesText() {
								starBtn.Focus(ui.FocusOptions{FocusVisible: true, PreventScroll: true})
								if ui.Untrack(starBtn.Focused) && rowWrap.Valid() {
									rowWrap.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
								}
							}
						})
					}
					starBtn.OnFocus(func(v bool) {
						if !v && *focusStarID == id {
							*focusStarID = ""
						}
					})
					toggle := func() {
						if !modelEnabled(id) {
							return
						}
						wasFocused := readers.UntrackValue(starBtn.Focused)
						if wasFocused {
							*focusStarID = id
						}
						eb.fireFavorite(id)
						if wasFocused && starBtn.Valid() && !readers.UntrackValue(starBtn.Focused) {
							*focusStarID = ""
						}
						state.Refresh()
					}
					starBlocked := mount.GuardTargetRelease(starBtn, targetEnabled)
					starBtn.OnClick(func() {
						if !starBlocked() {
							toggle()
						}
					}).OnKey(func(k ui.KeyEvent) bool {
						if mount.RepeatActivation(k) {
							return true
						}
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

func modelNameHint(model *Model, providers []Provider) string {
	source := strings.TrimSpace(model.Provider)
	if p, ok := findExecutionProvider(providers, model.ProviderID); ok {
		if label := strings.TrimSpace(p.Label); label != "" {
			source = label
		}
		if badge := strings.TrimSpace(p.Badge); badge != "" && badge != source {
			if source != "" {
				source += " · "
			}
			source += badge
		}
	}
	if source == "" {
		source = strings.TrimSpace(model.ProviderID)
	}
	if source == "" {
		return model.Label
	}
	return model.Label + " · " + source
}

func formatExecutionCompactMeta(meta string) string {
	return composercore.FormatExecutionCompactMeta(meta)
}

func executionModelBackdrop(tok theme.Tokens, fill style.Color) style.Color {
	host := theme.Composite(tok.Surface.Subtle, tok.Surface.Canvas)
	return tok.RestingSurface(theme.Composite(fill, host))
}
