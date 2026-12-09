package taskmonitor

import (
	"fmt"
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const defaultPanelCompactMaxHeight float32 = 212

type panelLocal struct {
	lastOpenDetailH float32
}

func resolveCompactMaxHeight(h float32) float32 {
	if h <= 0 || math.IsNaN(float64(h)) || math.IsInf(float64(h), 0) {
		return defaultPanelCompactMaxHeight
	}
	return h
}

// Panel renders a three-stage collapsible background task list: collapsed
// header, compact bounded scrollable list (default 212 DIPs, roughly six rows),
// and full-height expansion that lifts the compact cap to show all tasks and
// scrolls internally only when the list exceeds the parent container's height.
// Set Flat to true for hairline sidebar stacks (such as an inspector pane) or
// leave Flat false for a framed surface card. A zero-value State starts expanded
// in compact mode; call State.SetExpanded(false) beforehand to start collapsed
// or State.SetFullHeight(true) to start expanded without the compact cap.
// Passing a nil state returns an empty element.
func Panel(c *ui.Context, state *State, opts Options) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	state.ensureExpanded()

	tok := theme.TokensOf(c)
	title := resolveTitle(c, opts)
	counts := countTasks(opts.Tasks)
	reduced := motion.Reduced(c, opts.ReduceMotion)
	divider := tok.Border.Subtle
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0).Clip().Role(ui.RoleGroup)
	if opts.Flat {
		root.Padding(6, 0).BorderWidth(0, 0, 1, 0).BorderColor(divider)
	} else {
		tok.ApplyPanel(root)
		tok.Shadow.Subtle.Apply(root)
	}

	local := ui.Local(root, "panel-local", func() panelLocal { return panelLocal{} })
	triggerHandle := handlepool.Local(c, root, "disclosure-handle")
	actionsHandle := handlepool.Local(c, root, "actions-handle")
	return root.Children(func() {
		var progress float32
		header := ui.Row(c.Key("header")).FillWidth().MinWidth(0).Shrink(0).Gap(0).AlignItems(ui.Center)
		if opts.Flat {
			header.Padding(0, 4).Gap(2)
		}
		header.Children(func() {
			parts := ui.CollapsibleBase(c.Key("disclosure"), &state.Expanded)
			trigger := parts.Trigger
			progress = parts.Progress()

			height := float32(40)
			if opts.Flat {
				height = 32
			}
			trigger.Bind(triggerHandle).Label(title).Cursor(ui.CursorPointer).
				Grow(1).MinWidth(0).MinHeight(height).Padding(8, theme.SpaceControl).
				Gap(theme.SpaceInline).AlignItems(ui.Center)
			tok.ConfigureFocusRing(trigger, false)
			if !opts.Flat {
				trigger.FocusRingOffset(-max(tok.Focus.Width, 2) - 2)
			}
			if !trigger.IsDisabled() && (trigger.Hovered() || trigger.Pressed()) {
				tok.ApplyInteractive(trigger, false, trigger.Hovered(), trigger.Pressed()).BorderWidth(0).Radius(0)
			}
			if opts.Flat {
				trigger.Padding(4, 8).Radius(tok.Radius.Control)
				if state.Expanded {
					trigger.PaddingEnd(6)
				}
			}
			if reduced {
				trigger.Transition(ui.ElementTransition{Colors: true, Duration: -1})
			} else {
				trigger.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: theme.DurationFast}})
			}
			trigger.Children(func() {
				if opts.Flat {
					renderPanelArrow(c.Key("leading-arrow"), progress, trigger, true, tok.Text)
				} else if counts.running > 0 {
					ui.Row(c.Key("leading")).Shrink(0).Center().MarginEnd(theme.SpaceInline).AccessHidden(true).Children(func() {
						spinner.Spinner(c, spinner.Options{
							Size:         spinner.XSmall,
							Color:        tok.Status.Info.Mark,
							ReduceMotion: reduced,
						}).AccessHidden(true)
					})
				} else {
					ui.Icon(c.Key("icon"), icons.Activity()).Size(theme.IconDefault, theme.IconDefault).
						Shrink(0).TextColor(tok.Text.Tertiary).MarginEnd(theme.SpaceInline).AccessHidden(true)
				}

				ui.Column(c.Key("copy")).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
					if opts.Flat {
						ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
							ui.Text(c, title).FontSize(tok.Typography.Label).FontWeight(600).MinWidth(0).SingleLine().Ellipsis("…")
							ui.Row(c.Key("summary")).MinWidth(0).MaxWidthPercent(35).Shrink(0).Gap(theme.SpaceMicro).
								FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Children(func() {
								renderPanelSummary(c, counts, reduced, true, tok)
							})
						})
					} else {
						ui.Text(c, title).FontSize(tok.Typography.Body).FontWeight(500).MinWidth(0).SingleLine().Ellipsis("…")
					}
				})

				if !opts.Flat {
					ui.Row(c.Key("summary")).MinWidth(0).MaxWidthPercent(45).Shrink(1).Gap(theme.SpaceMicro).
						FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Children(func() {
						renderPanelSummary(c, counts, reduced, false, tok)
					})
					renderPanelArrow(c.Key("arrow"), progress, trigger, false, tok.Text)
				}
			})

			actions := ui.Row(c.Key("actions")).Bind(actionsHandle).Shrink(0).Gap(theme.SpaceMicro).AlignItems(ui.Center).
				Hidden(!state.Expanded).Disabled(!state.Expanded).AccessHidden(!state.Expanded)
			if opts.Flat {
				actions.PaddingEnd(4)
			} else {
				actions.PaddingEnd(theme.SpaceInline)
			}
			actions.Children(func() {
				if !state.Expanded {
					return
				}
				icon := icons.Maximize2()
				label := i18n.Text(c, "taskMonitorFullHeightExpand", nil)
				if state.FullHeight {
					icon = icons.Minimize2()
					label = i18n.Text(c, "taskMonitorFullHeightCollapse", nil)
				}
				button.IconButton(c.Key("full-height"), label, icon, button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					ReduceMotion: opts.ReduceMotion,
				}).Size(24, 24).Tooltip(label).OnClick(func() {
					state.FullHeight = !state.FullHeight
				})
			})
		})

		if state.Expanded {
			c.OnShortcut(0, ui.KeyEscape, func() {
				state.Expanded = false
				triggerHandle.Focus(c)
			})
		}

		closed := !state.Expanded
		collapsing := closed && progress > 0
		fullyClosed := closed && progress == 0
		constrained := state.FullHeight && (state.Expanded || collapsing)
		if constrained {
			// Expand naturally to show all tasks; shrink and scroll internally only
			// when the list exceeds the parent container's remaining height.
			root.Shrink(1).MinHeight(0)
		} else {
			root.Shrink(0)
		}

		clip := ui.Column(c.Key("details")).FillWidth().MinWidth(0).Gap(0).ClipY().
			Disabled(closed).DimDisabled(false).AccessHidden(closed).
			Hidden(fullyClosed)
		if constrained {
			clip.Shrink(1).MinHeight(0)
		} else {
			clip.Shrink(0)
		}
		if closed && (clip.FocusWithin() || actionsHandle.FocusWithin(c)) {
			triggerHandle.Focus(c)
		}

		rowBackdrop := tok.Surface.Subtle
		if opts.Flat {
			rowBackdrop = tok.Surface.Canvas
		}

		var inner ui.Element
		clip.Children(func() {
			inner = ui.Column(c).FillWidth().MinWidth(0).Gap(4)
			if constrained {
				inner.Shrink(1).MinHeight(0)
			} else {
				inner.Shrink(0)
			}
			if opts.Flat {
				inner.Padding(2, theme.SpaceControl, 8)
			} else {
				inner.Padding(theme.SpaceControl).Background(tok.Surface.Subtle)
				inner.DrawOver(func(p *ui.Painter, r ui.Rect) {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, divider, 0)
				})
			}
			inner.Children(func() {
				available := func() bool { return state.Expanded }
				scroll := ui.Scroll(c.Key("list-scroll")).FillWidth().MinWidth(0).MinHeight(0).
					TrackScroll(&state.panelScroll).Scrollbars(true).Shrink(1)
				if !state.FullHeight {
					scroll.MaxHeight(resolveCompactMaxHeight(opts.CompactMaxHeight))
				} else if collapsing && local.lastOpenDetailH > 0 {
					scroll.MaxHeight(local.lastOpenDetailH)
				}
				scroll.Children(func() {
					if fullyClosed {
						return
					}
					renderTaskList(c, opts, title, tok, rowBackdrop, available)
				})
				if !fullyClosed {
					renderTaskFooter(c, opts, counts, false, tok, available)
				}
			})
		})
		if state.Expanded && progress >= 1 {
			if h := clip.LayoutBounds().H; h > 0 {
				local.lastOpenDetailH = h
			}
		}
		if progress < 1 {
			baseH := inner.LayoutBounds().H
			if state.FullHeight && local.lastOpenDetailH > 0 {
				baseH = min(baseH, local.lastOpenDetailH)
			}
			clip.Height(progress * baseH)
		}
		inner.Opacity(max(0, min(1, (progress-.2)/.8)))
	})
}

func renderPanelArrow(c *ui.Context, progress float32, trigger ui.Element, flat bool, text theme.TextTokens) {
	arrow, rotation := icons.ChevronRight(), 90*progress
	if flat && c.Direction() == ui.RightToLeft {
		arrow, rotation = icons.ChevronLeft(), -90*progress
	}
	draw := func() {
		chevron := ui.Icon(c, arrow).Size(theme.IconSmall, theme.IconSmall).Shrink(0).
			TextColor(text.Tertiary).Rotate(rotation).AccessHidden(true)
		if flat {
			chevron.Size(12, 12).TextColor(text.Muted)
			if trigger.Hovered() || trigger.FocusVisible() {
				chevron.TextColor(text.Secondary)
			}
		}
	}
	if flat {
		ui.Box(c).Size(14, 14).Shrink(0).Center().AccessHidden(true).Children(draw)
	} else {
		draw()
	}
}

func renderPanelSummary(c *ui.Context, counts taskCounts, reduced, showSpinner bool, tok theme.Tokens) {
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(5).Children(func() {
		switch {
		case counts.running > 0:
			if showSpinner {
				spinner.Spinner(c, spinner.Options{
					Size:         spinner.XSmall,
					Color:        tok.Status.Info.Mark,
					ReduceMotion: reduced,
				}).AccessHidden(true)
			}
			label := fmt.Sprint(counts.running)
			if counts.running < counts.total {
				label = fmt.Sprintf("%d/%d", counts.running, counts.total)
			}
			ui.Text(c, label).FontSize(tok.Typography.Caption).FontWeight(500).
				FontFeatures("tnum").TextColor(tok.Text.Primary).SingleLine()
		case counts.failed > 0:
			statusDot(c, tok.Status.Danger.Mark)
			ui.Text(c, fmt.Sprint(counts.total)).FontSize(tok.Typography.Caption).
				FontFeatures("tnum").TextColor(tok.Status.Danger.Text).SingleLine()
		case counts.waiting > 0:
			statusDot(c, tok.Status.Warning.Mark)
			ui.Text(c, fmt.Sprint(counts.total)).FontSize(tok.Typography.Caption).
				FontFeatures("tnum").TextColor(tok.Status.Warning.Text).SingleLine()
		default:
			ui.Text(c, fmt.Sprint(counts.total)).FontSize(tok.Typography.Caption).
				FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
		}
	})
}
