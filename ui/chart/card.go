package chart

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ChartCardScope delivers live per-frame interaction state computed by
// ChartCard—such as the currently hovered or keyboard-focused series row—to
// the chart body on the same build pass without an extra invalidation frame.
type ChartCardScope struct {
	// HighlightedSeriesID is the original ID of the active series row under the
	// pointer or visible keyboard focus, or empty when no series is emphasized.
	HighlightedSeriesID string
}

// ChartCardSeries describes one series summary row displayed below the chart
// inside a ChartCard. Its zero value represents an active row using the theme's
// automatic chart series palette. Supply unique nonempty IDs for interactive
// rows (OnSeriesToggle != nil) so focus, press and hover identity remain stable
// across reorders and updates.
type ChartCardSeries struct {
	ID    string
	Label string
	Value string
	Color ui.Color
	// Inactive marks the series as muted/hidden (hollow indicator and struck
	// label). Zero value (false) is active.
	Inactive bool
}

// ChartCardOptions configures a framed, theme-aware chart card with an
// optional header, rolling headline metric, interactive series breakdown list,
// and optional collapsible details drawer. All labels and formatted metrics
// remain caller-owned.
type ChartCardOptions struct {
	Title        string
	Subtitle     string
	Metric       string
	MetricValue  float64
	MetricUnit   string
	Width        float32
	Disabled     bool
	ReduceMotion bool

	// Controls builds optional header controls such as a range switcher.
	Controls func()

	// Series renders an optional breakdown list beneath the chart body. When
	// OnSeriesToggle is non-nil, each row acts as a native toggle button that
	// reports the requested active/visible state (true = active, false = inactive).
	Series         []ChartCardSeries
	OnSeriesToggle func(seriesID string, visible bool)

	// Details builds an optional bottom disclosure section. When
	// DetailsExpanded is non-nil, a disclosure trigger toggles *DetailsExpanded;
	// when nil, Details renders always open without a trigger. DetailsLabel
	// defaults to localized "Details" when empty.
	DetailsLabel    string
	DetailsExpanded *bool
	Details         func()
}

// ChartCard composes a resting card frame around a chart body with an optional
// header, rolling numeric metric, interactive series breakdown list, and
// collapsible details drawer. The card does not clip its root so floating
// chart readouts remain unobstructed on compact heights.
func ChartCard(c *ui.Context, o ChartCardOptions, body func(ChartCardScope)) ui.Element {
	tok := theme.TokensFor(c.Theme())
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion

	root := ui.Column(c).FillWidth().MinWidth(0).
		Gap(theme.SpaceGroup).Padding(theme.SpacePanel).
		Disabled(o.Disabled).Role(ui.RoleGroup)
	if o.Title != "" {
		root.Label(o.Title)
	}
	tok.ApplyPanel(root)
	if tok.Mode == theme.AppearanceLight {
		root.Background(tok.Surface.Raised)
	}
	tok.Shadow.Subtle.Apply(root)
	if o.Width > 0 && !math.IsNaN(float64(o.Width)) && !math.IsInf(float64(o.Width), 0) {
		root.Width(o.Width).MaxWidthPercent(100)
	}

	detailsHandle := handlepool.Local(c, root, "chart-card-details")
	root.Children(func() {
		disabled := o.Disabled || root.IsDisabled()
		interactive := !c.WindowHidden() && !disabled && root.InView()

		if o.Title != "" || o.Subtitle != "" || o.Controls != nil {
			c.Key("header")
			ui.Row(c).FillWidth().MinWidth(0).Wrap().
				Justify(ui.SpaceBetween).AlignItems(ui.Start).
				GapX(theme.SpaceControl).GapY(theme.SpaceTight).
				Children(func() {
					if o.Title != "" || o.Subtitle != "" {
						ui.Column(c).MinWidth(0).Shrink(1).Gap(theme.SpaceMicro).Children(func() {
							if o.Title != "" {
								theme.TypeSubheading.Apply(ui.Text(c, o.Title)).
									TextColor(tok.Text.Primary).MinWidth(0)
							}
							if o.Subtitle != "" {
								theme.TypeCaption.Apply(ui.Text(c, o.Subtitle)).
									TextColor(tok.Text.Muted).MinWidth(0)
							}
						})
					}
					if o.Controls != nil {
						c.Key("controls")
						ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(o.Controls)
					}
				})
		}

		if o.Metric != "" {
			c.Key("metric")
			ui.Row(c).FillWidth().MinWidth(0).Wrap().
				AlignItems(ui.Baseline).GapX(theme.SpaceTight).GapY(theme.SpaceMicro).
				Children(func() {
					c.Key("metric-value")
					metricEl := motion.NumericText(c, o.Metric, o.MetricValue, motion.NumericOptions{
						Tempo:        motion.NumericMetric,
						ReduceMotion: reduced,
					})
					theme.TypeTitle.Apply(metricEl).TextColor(tok.Text.Primary)
					if o.MetricUnit != "" {
						theme.TypeLabel.Apply(ui.Text(c, o.MetricUnit)).TextColor(tok.Text.Tertiary)
					}
				})
		}

		// Reserve the chart body slot in visual/focus order above the series
		// list, then populate the series list first so same-frame hover/focus
		// flows straight into body without an extra invalidation pass.
		c.Key("body")
		bodySlot := ui.Column(c).FillWidth().MinWidth(0)

		highlighted := ""
		if len(o.Series) > 0 {
			c.Key("series")
			seriesSlot := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro)
			highlighted = renderChartCardSeries(c, seriesSlot, o.Series, o.OnSeriesToggle, interactive, disabled, reduced, tok)
		}

		if body != nil {
			bodySlot.Children(func() {
				body(ChartCardScope{HighlightedSeriesID: highlighted})
			})
		}

		if o.Details != nil {
			c.Key("details")
			renderChartCardDetails(c, detailsHandle, o, disabled, reduced, tok)
		}
	})
	return root
}

type chartCardSeriesKey struct {
	id         string
	occurrence int
	anonymous  int
}

func renderChartCardSeries(
	c *ui.Context,
	container ui.Element,
	items []ChartCardSeries,
	onToggle func(string, bool),
	interactive, disabled, reduced bool,
	tok theme.Tokens,
) string {
	var hoveredID, focusedID string
	seen := make(map[string]int, len(items))
	container.Children(func() {
		for i, item := range items {
			var key chartCardSeriesKey
			if item.ID == "" {
				key = chartCardSeriesKey{anonymous: i}
			} else {
				key = chartCardSeriesKey{id: item.ID, occurrence: seen[item.ID], anonymous: -1}
				seen[item.ID]++
			}

			color := item.Color
			if color == (ui.Color{}) {
				color = chartPaletteColor(tok, i)
			}
			active := !item.Inactive
			c.Key(key)

			var row ui.Element
			if onToggle != nil {
				bound := active
				row = ui.ToggleBase(c, &bound).
					Label(item.Label).
					Tooltip(i18n.Text(c, "lineLegendHelp", nil)).
					Disabled(disabled)
				tok.ConfigureFocusRing(row, false)
				if !disabled {
					row.Cursor(ui.CursorPointer)
					if row.Pressed() {
						row.Background(tok.Action.GhostPressed)
					} else if row.Hovered() || row.FocusVisible() {
						row.Background(tok.Action.GhostHover)
					}
					if tok.Mode == theme.AppearanceBlack && (row.Hovered() || row.Pressed()) {
						borderColor := tok.Action.GhostBorderHover
						if row.Pressed() {
							borderColor = tok.Action.GhostBorderPressed
						}
						row.Border(theme.BorderWidthBase, borderColor)
					}
				}
				if reduced {
					row.Transition(ui.ElementTransition{Colors: true, Duration: -1})
				} else {
					row.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: theme.DurationFast}})
				}
				seriesID := item.ID
				row.OnClick(func() {
					onToggle(seriesID, bound)
				})
			} else {
				row = ui.Row(c)
			}

			row.FillWidth().MinWidth(0).Padding(theme.SpaceMicro, theme.SpaceTight).
				Radius(theme.RadiusControl).AlignItems(ui.Center).
				Justify(ui.SpaceBetween).Gap(theme.SpaceInline)

			if interactive && active && item.ID != "" {
				if row.Hovered() && hoveredID == "" {
					hoveredID = item.ID
				} else if row.FocusVisible() && focusedID == "" {
					focusedID = item.ID
				}
			}

			row.Children(func() {
				ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
					dot := ui.Box(c).Size(8, 8).Shrink(0).Radius(4)
					if active {
						dot.Background(color)
					} else {
						dot.Border(1.5, tok.Border.Control)
					}
					lbl := theme.TypeLabel.Apply(ui.Text(c, item.Label)).SingleLine().MinWidth(0)
					if active {
						lbl.TextColor(tok.Text.Primary)
					} else {
						lbl.TextColor(tok.Text.Muted).Strikethrough()
					}
				})
				if item.Value != "" {
					val := theme.TypeLabel.Apply(ui.Text(c, item.Value)).
						FontFeatures("tnum").SingleLine().Shrink(0)
					if active {
						val.TextColor(tok.Text.Secondary)
					} else {
						val.TextColor(tok.Text.Muted)
					}
				}
			})
		}
	})
	if hoveredID != "" {
		return hoveredID
	}
	return focusedID
}

func renderChartCardDetails(
	c *ui.Context,
	triggerHandle *ui.Handle,
	o ChartCardOptions,
	disabled, reduced bool,
	tok theme.Tokens,
) {
	label := o.DetailsLabel
	if label == "" {
		label = i18n.Text(c, "metricsDetails", nil)
	}
	section := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight)
	section.Children(func() {
		if o.DetailsExpanded == nil {
			box := ui.Column(c).FillWidth().MinWidth(0).
				Padding(theme.SpaceTight, theme.SpaceControl).
				Radius(theme.RadiusControl).
				Background(tok.Surface.Subtle).
				Gap(theme.SpaceTight)
			if tok.Mode == theme.AppearanceBlack {
				box.Border(theme.BorderWidthBase, tok.Border.Hairline)
			}
			box.Children(o.Details)
			return
		}

		open := *o.DetailsExpanded
		c.Key("trigger")
		trigger := ui.ButtonBase(c).
			Bind(triggerHandle).
			Role(ui.RoleDisclosure).
			Expanded(open).
			Label(label).
			Disabled(disabled).
			FillWidth().MinWidth(0).
			Padding(theme.SpaceTight, theme.SpaceControl).
			Radius(theme.RadiusControl).
			Justify(ui.SpaceBetween).AlignItems(ui.Center).
			Gap(theme.SpaceInline)
		tok.ConfigureFocusRing(trigger, false)

		if tok.Mode == theme.AppearanceBlack {
			trigger.Background(tok.Surface.Base).Border(theme.BorderWidthBase, tok.Border.Subtle)
			if !disabled {
				if trigger.Pressed() {
					trigger.Border(theme.BorderWidthBase, tok.Action.GhostBorderPressed)
				} else if trigger.Hovered() || trigger.FocusVisible() {
					trigger.Border(theme.BorderWidthBase, tok.Action.GhostBorderHover)
				}
			}
		} else {
			bg := tok.Surface.Subtle
			if !disabled {
				if trigger.Pressed() {
					bg = tok.Surface.Pressed
				} else if trigger.Hovered() || trigger.FocusVisible() {
					bg = tok.Surface.Hover
				}
			}
			trigger.Background(bg)
		}
		if !disabled {
			trigger.Cursor(ui.CursorPointer)
		}
		if reduced {
			trigger.Transition(ui.ElementTransition{Colors: true, Duration: -1})
		} else {
			trigger.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: theme.DurationFast}})
		}
		expandedPtr := o.DetailsExpanded
		trigger.OnClick(func() {
			*expandedPtr = !*expandedPtr
		})

		target := float32(0)
		if open {
			target = 1
		}
		progress := target
		if !reduced {
			progress = trigger.AnimateTo("open", target, ui.Animation{
				Duration: theme.DurationNormal,
				Ease:     ui.EaseOut,
			})
		}

		trigger.Children(func() {
			theme.TypeLabel.Apply(ui.Text(c, label)).
				TextColor(tok.Text.Primary).SingleLine().MinWidth(0)
			ui.Icon(c, icons.ChevronDown()).
				Size(theme.IconSmall, theme.IconSmall).Shrink(0).
				TextColor(tok.Text.Tertiary).
				Rotate(180 * progress).
				AccessHidden(true)
		})

		// Scope Escape strictly to the details section so pressing Escape while
		// inspecting the chart above clears the chart instead of folding details.
		if open && !disabled {
			c.OnShortcut(0, ui.KeyEscape, func() {
				*expandedPtr = false
				triggerHandle.Focus(c)
			})
		}

		c.Key("panel")
		closed := !open
		clip := ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Gap(0).ClipY().
			Disabled(closed).DimDisabled(false).AccessHidden(closed).
			Hidden(closed && progress == 0)
		if closed && !disabled && clip.FocusWithin() {
			triggerHandle.Focus(c)
		}
		var inner ui.Element
		clip.Children(func() {
			inner = ui.Column(c).FillWidth().MinWidth(0).Shrink(0).
				Padding(theme.SpaceTight, theme.SpaceControl).
				Gap(theme.SpaceTight)
			inner.Children(o.Details)
		})
		if progress < 1 {
			clip.Height(progress * inner.LayoutBounds().H)
		}
		inner.Opacity(max(0, min(1, (progress-.2)/.8)))
	})
}
