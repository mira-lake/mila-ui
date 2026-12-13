package composer

import (
	"math"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

// ExecutionPanel renders the unified Session Execution control panel directly
// inline inside an elevated card surface. Use this when embedding the provider
// rail, model list, pluggable level slot, Fast toggle, and permission selector
// inside a settings pane, drawer, or standalone preview stage without a trigger
// popover. Pass width <= 0 to use the default desktop width (564 DIP with a
// provider rail, 520 DIP without).
// StateFunc takes precedence over state. A nil effective state panics.
func ExecutionPanel(state *ExecutionState, o ExecutionOptions, width float32) ui.Element {
	if state == nil && o.StateFunc == nil {
		panic("composer: ExecutionPanel requires a non-nil *ExecutionState")
	}
	return mountExecution(state, o, false, width)
}

func executionCard(state *ExecutionState, o ExecutionOptions, width float32) ui.Element {
	if state == nil {
		panic("composer: ExecutionPanel requires a non-nil *ExecutionState")
	}
	panelW := width
	if !(panelW > 0) || math.IsInf(float64(panelW), 0) {
		panelW = execPopoverWideWidth
		if len(o.Providers) > 0 {
			panelW = execPopoverWithProviderWidth
		}
	}
	// Keep the caller's key on the card. When its host limits the height,
	// the card scrolls to controls below the model viewport.
	card := ui.ScrollView().Style(s.Width(panelW), s.MaxWidth(s.Percent(100)), s.Overflow(s.Scroll)).Disabled(o.Disabled)
	card.Style(theme.Style((*theme.Tokens).PanelStyle))
	card.Children(func() {
		narrow := ui.NewMemo(func() bool {
			w := card.Size().Get().Width
			if w <= 0 {
				w = panelW
			}
			return w < execPopoverWideWidth
		})
		renderExecutionPanelContent(state, o, narrow.Get, false)
	})
	return card
}

func peekExecution(read func() ExecutionOptions) (o ExecutionOptions) {
	readers.Untrack(func() { o = read() })
	return o
}

func renderExecutionPanelContent(state *ExecutionState, o ExecutionOptions, narrow func() bool, inPopover bool) ui.Element {
	c := ui.Current()
	// Reflow the columns in place so the editor and its selection survive a resize.
	container := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Dynamic(func() s.Attr {
		if len(o.Models) == 0 || narrow() {
			return s.Direction(s.Vertical)
		}
		return s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch))
	}))
	separate := func() {
		ui.DynamicOn(narrow, func(compact bool) {
			orientation := ui.Vertical
			if compact {
				orientation = ui.Horizontal
			}
			divider.Divider(divider.Options{Orientation: orientation, Decorative: true})
		})
	}
	selectProvider := func(id string) {
		if o.Disabled || id == "" {
			return
		}
		state.ActiveProvider = id
		state.searchOpen = false
		state.Query = ""
		state.lastQuery = ""
		o := o.OptionsFunc()
		if o.OnProviderChange != nil {
			o.OnProviderChange(id)
		}
		state.Refresh()
	}

	searchExpanded := func() bool {
		state.changes.Get()
		return len(o.Models) > 0 && (state.searchOpen || strings.TrimSpace(state.Query) != "")
	}

	attachTypeToSearch := func(el ui.Element) {
		if o.Disabled || len(o.Models) == 0 {
			return
		}
		// Type-to-search: typing any printable character (or '/') while the
		// navigation target, provider rail, or model rail has focus expands the
		// inline search header without stealing text sent to custom RenderLevel editors.
		el.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind != ui.InputText || searchExpanded() || c.FocusTakesText() || el == container && !el.Focused() {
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
	if inPopover && !o.Disabled && !ui.Untrack(searchExpanded) {
		container.AutoFocus()
	}
	if len(o.Models) > 0 {
		attachTypeToSearch(container)
	}

	if len(o.Models) == 0 {
		state.highlightID = ""
		state.revealHighlight = false
		state.lastQuery = state.Query
	}

	container.Children(func() {
		if len(o.Models) > 0 {
			// Column 1: Optional vertical Provider Icon Rail (horizontal bar in narrow mode).
			if len(o.Providers) > 0 {
				// While typing a search or changing model settings the provider
				// rail keeps its gesture, scroll and focus ownership.
				type providerRail struct {
					scope     executionScope
					providers []ExecutionProvider
				}
				var previous *providerRail
				rail := ui.NewMemo(func() *providerRail {
					state.changes.Get()
					live := o.OptionsFunc()
					scope := state.executionScope(live)
					scope.Query = ""
					if previous == nil || scope != previous.scope || !slices.Equal(previous.providers, live.Providers) {
						previous = &providerRail{scope: scope, providers: slices.Clone(live.Providers)}
					}
					return previous
				})
				ui.Dynamic(func() {
					r := rail.Get()
					live := peekExecution(o.OptionsFunc)
					live.Providers = r.providers
					renderExecutionProviderRail(state, live, r.scope, narrow(), selectProvider, attachTypeToSearch)
				})
				separate()
			}

			// Column 2: Unified Header (Scope + Expandable Inline Search) & Single-Line Model List.

			listW := execPopoverLeftWidth
			if len(o.Providers) > 0 {
				listW = execPopoverModelListWidth
			}
			rail := ui.Column().Style(s.MinWidth(0), s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.RestingSurface(tok.Surface.Subtle) })))
			rail.Style(s.Dynamic(func() s.Attr {
				if narrow() {
					return s.Width(s.Fill)
				}
				return s.Of(s.Width(listW), s.Shrink(0))
			}))
			attachTypeToSearch(rail)
			rail.Children(func() {
				renderExecutionModels(state, o, container, rail, narrow, searchExpanded)
			})

			separate()
		}

		// Column 3: Right Control Stage (Model Hero + Pluggable Level Slot + Adaptive Permissions).
		stage := ui.Column().Key("exec-control-stage").Style(s.MinWidth(0), s.Padding(15, 16), s.Gap(12))
		stage.Style(s.Dynamic(func() s.Attr {
			if len(o.Models) == 0 || narrow() {
				return s.Width(s.Fill)
			}
			return s.Grow(1)
		}))
		stage.Children(func() {
			renderExecutionControlStage(o, narrow)
		})
	})

	container.OnShortcut(0, ui.KeyEscape, func() {
		if o.Disabled {
			return
		}
		if searchExpanded() {
			state.collapseSearch()
		} else if inPopover {
			state.Close()
		}
	})
	return container
}

func renderExecutionControlStage(o ExecutionOptions, narrow func() bool) {
	if len(o.Models) > 0 {
		ui.Show(func() bool {
			live := o.OptionsFunc()
			_, ok := findExecutionModel(live.Models, live.ModelID)
			return ok
		}, func() {
			renderExecutionModelSettings(o.OptionsFunc)
			if len(o.Permissions) > 0 {
				divider.Divider(divider.Options{Decorative: true})
			}
		})
	}
	if len(o.Permissions) > 0 {
		ui.Dynamic(func() {
			live := o.OptionsFunc()
			renderExecutionPermissions(live, len(live.Permissions) <= 3 && !narrow())
		})
	}
}
