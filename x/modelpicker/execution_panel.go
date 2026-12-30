package modelpicker

import (
	"math"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	execPopoverWideWidth         float32 = 520
	execPopoverWithProviderWidth float32 = 564
	execPopoverLeftWidth         float32 = 212
	execPopoverModelListWidth    float32 = 208
)

// Panel renders the unified Session Execution control panel directly
// inline inside an elevated card surface. Use this when embedding the provider
// rail, model list, pluggable level slot, Fast toggle, and permission selector
// inside a settings pane, drawer, or standalone preview stage without a trigger
// popover. Pass width <= 0 to use the default desktop width (564 DIP with a
// provider rail, 520 DIP without). A nil state panics. To switch owners, wrap
// Panel in ui.DynamicOn keyed by the active *State.
func Panel(state *State, o Options, width float32) ui.Element {
	if state == nil {
		panic("modelpicker: Panel requires a non-nil *State")
	}
	return mountExecution(state, o, false, width)
}

func panelSurfaceStyle(tok *theme.Tokens) s.Attr { return tok.PanelStyle() }

func executionCard(eb *execBinding, width float32) {
	panelW := width
	if !(panelW > 0) || math.IsInf(float64(panelW), 0) {
		panelW = execPopoverWideWidth
		if eb.hasProviders {
			panelW = execPopoverWithProviderWidth
		}
	}
	// When its host limits the height, the card scrolls to controls below the
	// model viewport. Native ancestor Disabled propagates from mountExecution.
	card := ui.ScrollView().Style(s.Width(panelW), s.MaxWidth(s.Percent(100)), s.Overflow(s.Scroll))
	card.Style(s.Dynamic(func() s.Attr { return panelSurfaceStyle(eb.gate.Tokens.Get()) }))
	card.Children(func() {
		narrow := ui.NewMemo(func() bool {
			w := card.Size().Get().Width
			if w <= 0 {
				// The host survives catalog changes. Use its measured constraint
				// so the new rail keeps keyboard focus on its first layout.
				w = panelW
				if hostW := eb.gate.Host.Size().Peek().Width; hostW > 0 {
					w = min(w, hostW)
				}
			}
			return w < execPopoverWideWidth
		})
		renderPanelContent(eb, narrow.Get, nil)
	})
}

func renderPanelContent(eb *execBinding, narrow func() bool, pickerEscape *mount.EscapePress) ui.Element {
	c := eb.ctx
	state := eb.state
	hasModels := eb.hasModels
	hasProviders := eb.hasProviders
	hasStage := hasModels || eb.hasPerms
	columns := func() bool { return (hasModels || hasProviders) && !narrow() }
	// Reflow the columns in place so the editor and its selection survive a resize.
	container := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Dynamic(func() s.Attr {
		if !columns() {
			return s.Direction(s.Vertical)
		}
		return s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch))
	}))
	separate := func() {
		ui.DynamicOn(narrow, func(compact bool) {
			if compact && !hasStage {
				return
			}
			orientation := ui.Vertical
			if compact {
				orientation = ui.Horizontal
			}
			divider.Divider(divider.Options{Orientation: orientation, Decorative: true})
		})
	}
	selectProvider := func(id string) {
		if !eb.guard() || id == "" {
			return
		}
		state.ActiveProvider = id
		state.clearSearch()
		eb.fireProvider(id)
		state.Refresh()
	}

	var searchEscape mount.EscapePress
	searchExpanded := func() bool {
		state.changes.Get()
		return hasModels && (state.searchOpen || strings.TrimSpace(state.Query) != "")
	}

	attachTypeToSearch := func(el ui.Element) {
		if !hasModels {
			return
		}
		// Type-to-search: typing any printable character (or '/') while the
		// navigation target, provider rail, or model rail has focus expands the
		// inline search header without stealing text sent to custom RenderLevel editors.
		mount.ObserveInput(el, func(ev ui.InputEvent) {
			if ev.Kind != ui.InputText || !eb.guard() || searchExpanded() || c.FocusTakesText() || el == container && !el.Focused() {
				return
			}
			txt := ev.Text
			if txt == "" || strings.TrimSpace(txt) == "" {
				return
			}
			state.searchOpen = true
			if txt != "/" {
				state.Query += txt
			}
			state.Refresh()
		})
	}

	container.Ref(&state.panelRoot).Focusable().TabStop(false).FocusRing(false)
	if pickerEscape != nil && !eb.disabledNow() && !ui.Untrack(searchExpanded) {
		container.AutoFocus()
	}
	if hasModels {
		attachTypeToSearch(container)
	}

	if !hasModels {
		state.highlightID = ""
		state.revealHighlight = false
		state.lastQuery = state.Query
	}

	container.Children(func() {
		// Keep the rail available while the active provider has no models.
		if hasProviders {
			// While typing a search or changing model settings the provider
			// rail keeps its gesture, scroll and focus ownership.
			type providerRail struct {
				scope     executionScope
				providers []Provider
			}
			var previous *providerRail
			rail := ui.NewMemo(func() *providerRail {
				state.changes.Get()
				provs := eb.providers()
				models := eb.models.Get()
				scope := state.executionScope(provs, models, eb.providerID(), eb.modelID(), eb.o.OnToggleFavorite != nil)
				scope.Query = ""
				if previous == nil || scope != previous.scope || !slices.Equal(previous.providers, provs) {
					previous = &providerRail{scope: scope, providers: slices.Clone(provs)}
				}
				return previous
			})
			ui.Dynamic(func() {
				r := rail.Get()
				renderExecutionProviderRail(eb, r.providers, r.scope, narrow(), selectProvider, attachTypeToSearch)
			})
			separate()
		}

		if hasModels {
			// Column 2: Unified Header (Scope + Expandable Inline Search) & Single-Line Model List.
			listW := execPopoverLeftWidth
			if hasProviders {
				listW = execPopoverModelListWidth
			}
			rail := ui.Column().Style(s.MinWidth(0), s.Background(func() s.Color {
				tok := eb.gate.Tokens.Get()
				return tok.RestingSurface(tok.Surface.Subtle)
			}))
			rail.Style(s.Dynamic(func() s.Attr {
				if narrow() {
					return s.Width(s.Fill)
				}
				return s.Of(s.Width(listW), s.Shrink(0))
			}))
			attachTypeToSearch(rail)
			rail.Children(func() {
				renderExecutionModels(eb, container, rail, narrow, searchExpanded, &searchEscape)
			})

			separate()
		}

		if !hasStage {
			return
		}
		// Column 3: Right Control Stage (Model Hero + Pluggable Level Slot + Adaptive Permissions).
		stage := ui.Column().Key("exec-control-stage").Style(s.MinWidth(0), s.Padding(15, 16), s.Gap(12))
		stage.Style(s.Dynamic(func() s.Attr {
			if !columns() {
				return s.Width(s.Fill)
			}
			return s.Grow(1)
		}))
		stage.Children(func() {
			renderExecutionControlStage(eb, narrow)
		})
	})

	container.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyEscape || !eb.guard() {
			return false
		}
		if searchExpanded() {
			searchEscape.Take()
			state.collapseSearch()
		} else if pickerEscape != nil {
			pickerEscape.Take()
			state.Dismiss()
		} else {
			return false
		}
		return true
	})
	searchEscape.Bind(container)
	return container
}

func renderExecutionControlStage(eb *execBinding, narrow func() bool) {
	if eb.hasModels {
		ui.Show(func() bool {
			_, ok := findExecutionModel(eb.models.Get(), eb.modelID())
			return ok
		}, func() {
			renderExecutionModelSettings(eb)
			if eb.hasPerms {
				divider.Divider(divider.Options{Decorative: true})
			}
		})
	}
	if eb.hasPerms {
		type permLayout struct {
			perms       []Permission
			useSegments bool
			disabled    bool
		}
		permMemo := readers.MemoFunc(func() *permLayout {
			perms := eb.permissions()
			return &permLayout{
				perms:       slices.Clone(perms),
				useSegments: len(perms) <= 3 && !narrow(),
				disabled:    eb.disabled(),
			}
		}, func(a, b *permLayout) bool {
			return a.useSegments == b.useSegments && a.disabled == b.disabled && slices.Equal(a.perms, b.perms)
		})
		mount.Keyed(permMemo.Get, func(pl *permLayout) {
			renderExecutionPermissions(eb, pl.perms, pl.useSegments, pl.disabled)
		})
	}
}
