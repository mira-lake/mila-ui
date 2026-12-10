package composer

import (
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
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
// provider rail, 520 DIP without). Panics if state is nil.
func ExecutionPanel(c *ui.Context, state *ExecutionState, o ExecutionOptions, width float32) ui.Element {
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
	tok := theme.TokensOf(c)
	// Keep the caller's key on the card. When its host limits the height,
	// the card scrolls to controls below the model viewport.
	card := ui.Scroll(c).Width(panelW).MaxWidthPercent(100).Clip().Disabled(o.Disabled)
	state.keyGen = ownerGeneration(card, state)
	o.Disabled = card.IsDisabled()
	tok.ApplyPanel(card)
	effectiveW := card.LayoutBounds().W
	if effectiveW <= 0 {
		effectiveW = panelW
	}
	narrow := effectiveW < execPopoverWideWidth
	card.Children(func() {
		content := renderExecutionPanelContent(c, state, o, narrow, false)
		// A host can constrain the card without resizing the window. Check the
		// committed border box after layout, including on the first paint.
		services := c.Services()
		content.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
			if !card.Valid() {
				return
			}
			if w := card.LayoutBounds().W; w > 0 && (w < execPopoverWideWidth) != narrow {
				services.Invalidate()
			}
		})
	})
	return card
}

func renderExecutionPanelContent(c *ui.Context, state *ExecutionState, o ExecutionOptions, narrow, inPopover bool) ui.Element {
	tok := theme.TokensOf(c)
	scope := state.executionScope(o)
	c.Key(state.key("panel"))
	var container ui.Element
	if narrow || len(o.Models) == 0 {
		container = ui.Column(c).FillWidth().MinWidth(0)
	} else {
		container = ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Stretch)
	}
	selectProvider := func(id string) {
		if o.Disabled || id == "" {
			return
		}
		state.ActiveProvider = id
		state.searchOpen = false
		state.Query = ""
		state.lastQuery = ""
		if o.OnProviderChange != nil {
			o.OnProviderChange(id)
		}
		c.Invalidate()
	}

	searchExpanded := len(o.Models) > 0 && (state.searchOpen || scope.Query != "")

	attachTypeToSearch := func(el ui.Element) {
		if searchExpanded || o.Disabled || len(o.Models) == 0 {
			return
		}
		// Type-to-search: typing any printable character (or '/') while the
		// navigation target, provider rail, or model rail has focus expands the
		// inline search header without stealing text sent to custom RenderLevel editors.
		el.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind != ui.InputText {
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
			state.searchInput.Focus(c)
			c.Invalidate()
		})
	}

	container.Bind(&state.panelRoot).Focusable().TabStop(false).FocusRing(false)
	if inPopover && !o.Disabled && !searchExpanded {
		container.AutoFocus()
	}
	if container.Focused() || (inPopover && !state.wasOpen) {
		attachTypeToSearch(container)
	}

	if len(o.Models) == 0 {
		state.highlightID = ""
		state.revealHighlight = false
		state.lastQuery = state.Query
	}
	searchEscape := false
	container.Children(func() {
		if len(o.Models) > 0 {
			// Column 1: Optional vertical Provider Icon Rail (horizontal bar in narrow mode).
			if len(o.Providers) > 0 {
				renderExecutionProviderRail(c, state, o, scope, narrow, selectProvider, attachTypeToSearch)
				c.Key("exec-provider-divider")
				if narrow {
					divider.Divider(c, divider.Options{Decorative: true})
				} else {
					divider.Divider(c, divider.Options{Orientation: ui.Vertical, Decorative: true})
				}
			}

			// Column 2: Unified Header (Scope + Expandable Inline Search) & Single-Line Model List.
			c.Key("exec-model-rail")
			railBg := tok.Surface.Subtle
			listW := execPopoverLeftWidth
			if len(o.Providers) > 0 {
				listW = execPopoverModelListWidth
			}
			rail := ui.Column(c).MinWidth(0).Background(neutralFace(tok, railBg))
			if narrow {
				rail.FillWidth()
			} else {
				rail.Width(listW).Shrink(0)
			}
			attachTypeToSearch(rail)
			rail.Children(func() {
				searchEscape = renderExecutionModels(c, state, o, scope, container, rail, narrow, searchExpanded)
			})

			c.Key("exec-pane-divider")
			if narrow {
				divider.Divider(c, divider.Options{Decorative: true})
			} else {
				divider.Divider(c, divider.Options{Orientation: ui.Vertical, Decorative: true})
			}
		}

		// Column 3: Right Control Stage (Model Hero + Pluggable Level Slot + Adaptive Permissions).
		c.Key("exec-control-stage")
		stage := ui.Column(c).MinWidth(0).Padding(15, 16).Gap(12)
		if narrow || len(o.Models) == 0 {
			stage.FillWidth()
		} else {
			stage.Grow(1)
		}
		stage.Children(func() {
			renderExecutionControlStage(c, o, narrow)
		})
	})

	// The editor claims its own Escape during composition. An ordinary Escape
	// from the editor or any other descendant collapses search before the popup.
	if !o.Disabled && (container.Shortcut(0, ui.KeyEscape) || searchEscape) {
		if searchExpanded {
			state.collapseSearch(c)
		} else if inPopover {
			state.Open = false
			state.trigger.Focus(c)
			c.Invalidate()
		}
	}
	return container
}

func renderExecutionControlStage(c *ui.Context, o ExecutionOptions, narrow bool) {
	tok := theme.TokensOf(c)
	activeModel, hasModel := findExecutionModel(o.Models, o.ModelID)
	if hasModel {
		renderExecutionModelSettings(c, activeModel, o, tok)
	}
	if len(o.Permissions) > 0 {
		if hasModel {
			c.Key("exec-perm-divider")
			divider.Divider(c, divider.Options{Decorative: true})
		}
		renderExecutionPermissions(c, o, narrow)
	}
}
