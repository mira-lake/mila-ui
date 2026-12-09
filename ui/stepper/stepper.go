package stepper

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// StepItem is one original, caller-localized step. State is a supplied fact;
// order, CurrentID and user selection never imply completion. Icon decorates
// icon-form steps; failure and running retain their distinct native symbols.
// Disabled blocks user selection, not host updates to this original ID.
type StepItem struct {
	ID, Title, Detail, Caption string
	State                      status.State
	Icon                       *ui.SVG
	Disabled                   bool
}

// Style chooses numbered, custom-icon or small-dot markers.
type Style uint8

const (
	StepperNumbers Style = iota
	StepperIcons
	StepperDots
)

// Options describes a finite sequence, not the numeric ui.Stepper.
// CurrentID only marks a current step. OnSelect is an original-ID viewing intent,
// not a command to execute or complete work. Without it the whole flow is read-only.
// Horizontal flows use native scrolling; vertical flows wrap within their host.
type Options struct {
	Label, CurrentID                              string
	Style                                         Style
	Vertical, LabelsBelow, Disabled, ReduceMotion bool
	OnSelect                                      func(string)
}

const stepperMarkerSize float32 = 28

// Stepper displays explicit step states with shared status symbols and native
// layout, scrolling and optional buttons. Give the group a stable Context key.
// Keep domain updates and any stale-result/authorization checks with the host.
// Returned elements and all children expire after this build.
func Stepper(c *ui.Context, items []StepItem, o Options) ui.Element {
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "stepperLabel", nil)
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Role(ui.RoleList).Label(label).Disabled(o.Disabled)
	root.Children(func() {
		if len(items) == 0 {
			ui.Text(c, i18n.Text(c, "stepperEmpty", nil)).TextColor(theme.TokensOf(c).Text.Muted)
			return
		}
		if o.Vertical {
			buildSteps(c, root, items, o)
		} else {
			ui.ScrollHorizontal(c).FillWidth().MinWidth(0).Children(func() { buildSteps(c, root, items, o) })
		}
	})
	return root
}

type stepperWidthState struct {
	committedW float32
}

func buildSteps(c *ui.Context, root ui.Element, items []StepItem, o Options) {
	var group ui.Element
	if o.Vertical {
		group = ui.Column(c).FillWidth().MinWidth(0)
	} else {
		group = ui.Row(c).MinWidthPercent(100).AlignItems(ui.Start)
		if o.LabelsBelow || o.Style == StepperDots {
			group.WidthPercent(100).MinWidth(float32(len(items)) * 180)
		} else {
			var minTotal float32
			for i, item := range items {
				if i < len(items)-1 || item.Detail != "" || item.Caption != "" {
					minTotal += 148
				} else {
					minTotal += 100
				}
			}
			ws := ui.Local(root, "stepper-host-width", func() stepperWidthState { return stepperWidthState{} })
			if b := root.Bounds(); b.W > 0 && b.H > 0 {
				ws.committedW = b.W
			}
			appliedW := ws.committedW
			if appliedW > 0 {
				group.Width(max(appliedW, minTotal))
			} else {
				group.WidthPercent(100).MinWidth(minTotal)
			}
			if !c.WindowHidden() {
				services := c.Services()
				root.DrawOver(func(_ *ui.Painter, r ui.Rect) {
					if r.W <= 0 || r.H <= 0 {
						return
					}
					if math.Abs(float64(r.W-ws.committedW)) <= 0.5 {
						return
					}
					ws.committedW = r.W
					if appliedW <= 0 || math.Abs(float64(max(r.W, minTotal)-max(appliedW, minTotal))) > 0.5 {
						services.Invalidate()
					}
				})
			}
		}
	}
	group.Children(func() {
		for i, item := range items {
			c.Key(item.ID)
			title := item.Title
			if title == "" {
				title = i18n.Text(c, "stepperNumber", map[string]any{"number": i + 1})
			}
			stateName := item.State.Text(c)
			row := ui.Column(c).MinWidth(0).Role(ui.RoleListItem).Label(i18n.Text(c, "indicatorAccessible", map[string]any{"label": title, "state": stateName})).Description(item.Detail)
			if o.OnSelect == nil && item.ID == o.CurrentID {
				row.Current(ui.CurrentStep)
			}
			if o.Vertical {
				row.FillWidth()
			} else {
				if o.LabelsBelow || o.Style == StepperDots {
					row.WidthPercent(100 / float32(len(items))).Shrink(0)
				} else if i < len(items)-1 {
					row.Basis(0).MinWidth(148).Grow(1)
				} else if item.Detail != "" || item.Caption != "" {
					row.Basis(0).MinWidth(148).Grow(1)
				} else {
					row.Shrink(0).MaxWidth(240)
				}
			}
			row.Children(func() {
				if o.Vertical {
					verticalStep(c, item, title, stateName, i, len(items), o)
					return
				}
				if o.LabelsBelow || o.Style == StepperDots {
					belowStep(c, item, title, stateName, i, items, o)
					return
				}
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(theme.SpaceControl).Children(func() {
					stepHeader(c, item, title, stateName, i, o)
					if i < len(items)-1 {
						ui.Box(c).Grow(1).MinWidth(theme.SpaceSection).Height(1).Background(stepConnectorColor(c, item.State)).AccessHidden(true)
					}
				})
				stepDetail(c, item, stateName, stepperMarkerSize+theme.SpaceControl, ui.Start, o)
			})
		}
	})
}

type stepTitleMeasurement struct {
	label, font string
	size        float32
	weight      int
	width       float32
}

func applyStepTitleTooltip(c *ui.Context, host, text ui.Element, title, font string, fontSize float32, fontWeight int) {
	avail := text.LayoutBounds().W
	if avail <= 0 {
		return
	}
	measured := ui.Local(host, "step-title-measurement", func() stepTitleMeasurement { return stepTitleMeasurement{} })
	if measured.label != title || measured.font != font || measured.size != fontSize || measured.weight != fontWeight {
		w, _ := c.MeasureText(0, ui.Span{Text: title, Font: font, Size: fontSize, Weight: fontWeight})
		*measured = stepTitleMeasurement{label: title, font: font, size: fontSize, weight: fontWeight, width: w}
	}
	if measured.width > avail+0.5 {
		host.Tooltip(title)
	}
}

func stepHeader(c *ui.Context, item StepItem, title, stateName string, index int, o Options) {
	tok := theme.TokensOf(c)
	fontSize := tok.Typography.Body
	fontWeight := stepTitleWeight(item.State)
	if o.OnSelect == nil {
		ui.Row(c).AlignItems(ui.Center).Gap(theme.SpaceControl).MinHeight(button.Medium.Height()).MinWidth(0).MaxWidth(240).Children(func() {
			stepMarker(c, item, index, o)
			ui.Text(c, title).FontSize(fontSize).FontWeight(fontWeight).MaxWidth(150).MinWidth(0).TextColor(stepTextColor(c, item, o)).AccessHidden(true)
		})
		return
	}
	var text ui.Element
	header := button.Button(c, title, button.Options{
		Style: button.Style{Variant: button.Quiet, Disabled: item.Disabled, ReduceMotion: o.ReduceMotion},
		Content: func() {
			stepMarker(c, item, index, o)
			text = ui.Text(c, title).FontSize(fontSize).FontWeight(fontWeight).MaxWidth(150).MinWidth(0).TextColor(stepTextColor(c, item, o)).SingleLine().Ellipsis("…").AccessHidden(true)
		},
	}).BorderWidth(0).Padding(0, 4).Gap(theme.SpaceControl).MaxWidth(240)
	stepAction(c, header, item.ID, title, stateName, o)
	applyStepTitleTooltip(c, header, text, title, tok.Typography.UIFont, fontSize, fontWeight)
}
func stepMarker(c *ui.Context, item StepItem, index int, o Options) {
	ui.Box(c).Size(stepperMarkerSize, stepperMarkerSize).Shrink(0).Center().AccessHidden(true).Children(func() {
		if o.Style == StepperDots && item.State != status.StatusRunning {
			tok := theme.TokensOf(c)
			dot := ui.Box(c).Size(10, 10).Radius(theme.RadiusPill)
			switch item.State {
			case status.StatusDone:
				dot.Background(tok.Status.Success.Mark)
			case status.StatusFailed:
				dot.Background(tok.Status.Danger.Mark)
			default:
				dot.Border(1.25, tok.Border.Control)
			}
			return
		}
		marker := status.TaskMarkerOptions{State: item.State, ReduceMotion: o.ReduceMotion}
		if o.Style == StepperIcons {
			marker.Icon = item.Icon
		} else if item.State == status.StatusPending || item.State == status.StatusUnknown {
			marker.Text = strconv.Itoa(index + 1)
		}
		status.TaskMarker(c, marker)
	})
}
func stepTextColor(c *ui.Context, item StepItem, o Options) ui.Color {
	tok := theme.TokensOf(c)
	if item.State == status.StatusFailed {
		return tok.Status.Danger.Text
	}
	if item.State == status.StatusRunning || item.ID == o.CurrentID {
		return tok.Text.Primary
	}
	return tok.Text.Secondary
}

func stepConnectorColor(c *ui.Context, state status.State) ui.Color {
	tok := theme.TokensOf(c)
	switch state {
	case status.StatusDone:
		return tok.Status.Success.Border
	case status.StatusRunning:
		return tok.Status.Info.Border
	default:
		return tok.Border.Hairline
	}
}

func stepDetail(c *ui.Context, item StepItem, stateName string, indent float32, align ui.Align, o Options) {
	if item.Detail == "" && item.Caption == "" && o.Style != StepperDots {
		return
	}
	tok := theme.TokensOf(c)
	ui.Column(c).FillWidth().MinWidth(0).PaddingStart(indent).Gap(theme.SpaceMicro).AlignItems(align).Children(func() {
		if item.Caption != "" {
			ui.Text(c, item.Caption).FillWidth().MinWidth(0).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).TextAlign(align)
		}
		if o.Style == StepperDots {
			ui.Text(c, stateName).FillWidth().MinWidth(0).FontSize(tok.Typography.Caption).TextColor(stepTextColor(c, item, o)).TextAlign(align)
		}
		if item.Detail != "" {
			ui.Text(c, item.Detail).FillWidth().MinWidth(0).FontSize(tok.Typography.Caption).LineHeight(1.6).TextColor(stepTextColor(c, item, o)).TextAlign(align)
		}
	})
}
func verticalStep(c *ui.Context, item StepItem, title, stateName string, index, total int, o Options) {
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Stretch).Gap(theme.SpaceControl).Children(func() {
		ui.Column(c).Width(stepperMarkerSize).Shrink(0).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Height(button.Medium.Height()).Center().Children(func() { stepMarker(c, item, index, o) })
			if index < total-1 {
				ui.Box(c).Width(1).Grow(1).MinHeight(theme.SpaceSection).Margin(0, 0, theme.SpaceMicro, 0).Background(stepConnectorColor(c, item.State)).AccessHidden(true)
			}
		})
		ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Padding(0, 0, theme.SpaceSection, 0).Children(func() {
			if o.OnSelect == nil {
				ui.Column(c).FillWidth().MinHeight(button.Medium.Height()).Justify(ui.Center).Children(func() {
					ui.Text(c, title).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(stepTitleWeight(item.State)).TextColor(stepTextColor(c, item, o))
				})
			} else {
				b := button.Button(c, title, button.Options{Style: button.Style{Variant: button.Quiet, Disabled: item.Disabled, ReduceMotion: o.ReduceMotion}}).Padding(0, 6)
				stepAction(c, b, item.ID, title, stateName, o)
			}
			stepDetail(c, item, stateName, 0, ui.Start, o)
		})
	})
}
func belowStep(c *ui.Context, item StepItem, title, stateName string, index int, items []StepItem, o Options) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
		before := ui.Transparent
		if index > 0 {
			before = stepConnectorColor(c, items[index-1].State)
		}
		ui.Box(c).Grow(1).Height(1).Background(before).AccessHidden(true)
		if o.OnSelect == nil {
			stepMarker(c, item, index, o)
		} else {
			b := button.Button(c, title, button.Options{
				Style:   button.Style{Variant: button.Quiet, Disabled: item.Disabled, ReduceMotion: o.ReduceMotion},
				Content: func() { stepMarker(c, item, index, o) },
			}).Padding(4)
			stepAction(c, b, item.ID, title, stateName, o)
		}
		after := ui.Transparent
		if index < len(items)-1 {
			after = stepConnectorColor(c, item.State)
		}
		ui.Box(c).Grow(1).Height(1).Background(after).AccessHidden(true)
	})
	ui.Column(c).FillWidth().MinWidth(0).Padding(theme.SpaceMicro, theme.SpaceInline).AlignItems(ui.Center).Children(func() {
		ui.Text(c, title).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(stepTitleWeight(item.State)).TextColor(stepTextColor(c, item, o)).MaxWidth(160)
		stepDetail(c, item, stateName, 0, ui.Center, o)
	})
}
func stepAction(c *ui.Context, b ui.Element, id, title, stateName string, o Options) ui.Element {
	if !o.Vertical {
		// Native focus reveal aligns the button box to the scroll viewport.
		// Paint the ring inside that box so it survives the viewport clip.
		width := theme.TokensOf(c).Focus.Width
		if width <= 0 {
			width = theme.BorderWidthStrong
		}
		b.FocusRingOffset(-width)
	}
	if id == o.CurrentID {
		b.Current(ui.CurrentStep)
	}
	return b.Label(title).Description(stateName).OnClick(func() { o.OnSelect(id) })
}

func stepTitleWeight(state status.State) int {
	if state == status.StatusRunning {
		return 500
	}
	return 400
}
