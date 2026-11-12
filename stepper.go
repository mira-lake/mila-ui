package mila

import (
	"github.com/egoist/mygo/ui"
	"strconv"
)

// StepItem is one original, caller-localized step. State is a supplied fact;
// order, CurrentID and user selection never imply completion. Icon decorates
// icon-form steps; failure and running retain their distinct native symbols.
// Disabled blocks user selection, not host updates to this original ID.
type StepItem struct {
	ID, Title, Detail, Caption string
	State                      StatusState
	Icon                       *ui.SVG
	Disabled                   bool
}

// StepperStyle chooses numbered, custom-icon or small-dot markers.
type StepperStyle uint8

const (
	StepperNumbers StepperStyle = iota
	StepperIcons
	StepperDots
)

// StepperOptions describes a finite sequence, not the numeric ui.Stepper.
// CurrentID only marks a current step. OnSelect is an original-ID viewing intent,
// not a command to execute or complete work. Without it the whole flow is read-only.
// Horizontal flows use native scrolling; vertical flows wrap within their host.
type StepperOptions struct {
	Label, CurrentID                              string
	Style                                         StepperStyle
	Vertical, LabelsBelow, Disabled, ReduceMotion bool
	OnSelect                                      func(string)
}

const stepperMarkerSize float32 = 28

// Stepper displays explicit step states with shared status symbols and native
// layout, scrolling and optional buttons. Give the group a stable Context key.
// Keep domain updates and any stale-result/authorization checks with the host.
// Returned elements and all children expire after this build.
func Stepper(c *ui.Context, items []StepItem, o StepperOptions) ui.Element {
	label := o.Label
	if label == "" {
		label = componentText(c, "stepperLabel", nil)
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Role(ui.RoleList).Label(label).Disabled(o.Disabled)
	root.Children(func() {
		if len(items) == 0 {
			ui.Text(c, componentText(c, "stepperEmpty", nil)).TextColor(c.Theme().TextMuted)
			return
		}
		if o.Vertical {
			buildSteps(c, items, o)
		} else {
			ui.ScrollHorizontal(c).FillWidth().MinWidth(0).Children(func() { buildSteps(c, items, o) })
		}
	})
	return root
}
func buildSteps(c *ui.Context, items []StepItem, o StepperOptions) {
	var group ui.Element
	if o.Vertical {
		group = ui.Column(c).FillWidth().MinWidth(0)
	} else {
		group = ui.Row(c).MinWidthPercent(100).AlignItems(ui.Start)
		if o.LabelsBelow || o.Style == StepperDots {
			group.WidthPercent(100).MinWidth(float32(len(items)) * 180)
		}
	}
	group.Children(func() {
		for i, item := range items {
			c.Key(item.ID)
			title := item.Title
			if title == "" {
				title = componentText(c, "stepperNumber", map[string]any{"number": i + 1})
			}
			stateKey, _, _ := statusPresentation(c, item.State)
			stateName := componentText(c, stateKey, nil)
			row := ui.Column(c).MinWidth(0).Role(ui.RoleListItem).Label(componentText(c, "indicatorAccessible", map[string]any{"label": title, "state": stateName})).Description(item.Detail)
			if o.OnSelect == nil && item.ID == o.CurrentID {
				row.Current(ui.CurrentStep)
			}
			if o.Vertical {
				row.FillWidth()
			} else {
				if o.LabelsBelow || o.Style == StepperDots {
					row.WidthPercent(100 / float32(len(items))).Shrink(0)
				} else {
					row.MinWidth(180).Grow(1)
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
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(SpaceControl).Children(func() {
					stepHeader(c, item, title, stateName, i, o)
					if i < len(items)-1 {
						ui.Box(c).Grow(1).MinWidth(SpaceSection).Height(1).Background(stepConnectorColor(c, item.State)).AccessHidden(true)
					}
				})
				stepDetail(c, item, stateName, stepperMarkerSize+SpaceControl, o)
			})
		}
	})
}
func stepHeader(c *ui.Context, item StepItem, title, stateName string, index int, o StepperOptions) ui.Element {
	var header ui.Element
	if o.OnSelect == nil {
		header = ui.Row(c).AlignItems(ui.Center).Gap(SpaceControl).MinHeight(Medium.Height()).MinWidth(0)
	} else {
		header = StyleButton(c, ui.ButtonBase(c), ButtonStyle{Variant: Quiet, Disabled: item.Disabled, ReduceMotion: o.ReduceMotion}).BorderWidth(0).Padding(4, 0).Gap(SpaceControl)
		header.Label(title).Description(stateName).Tooltip(title).OnClick(func() { o.OnSelect(item.ID) })
		if item.ID == o.CurrentID {
			header.Current(ui.CurrentStep)
		}
	}
	header.MaxWidth(240).Children(func() {
		stepMarker(c, item, index, o)
		ui.Text(c, title).FontSize(FontBody).FontWeight(500).MaxWidth(150).MinWidth(0).TextColor(stepTextColor(c, item, o)).AccessHidden(true)
	})
	return header
}
func stepMarker(c *ui.Context, item StepItem, index int, o StepperOptions) {
	_, glyph, color := statusPresentation(c, item.State)
	if item.State == StatusDone || item.ID == o.CurrentID {
		color = emphasisColor(c, ui.Transparent)
	}
	if item.State == StatusFailed {
		color = c.Theme().Danger
	}
	if o.Style == StepperDots {
		ui.Box(c).Size(stepperMarkerSize, stepperMarkerSize).Center().AccessHidden(true).Children(func() {
			dot := ui.Box(c).Size(10, 10).Radius(5).Background(color)
			if item.State == StatusPending || item.State == StatusUnknown {
				dot.Background(ui.Transparent).Border(2, color)
			}
		})
		return
	}
	text := ""
	if o.Style == StepperIcons && item.Icon != nil && item.State != StatusFailed && item.State != StatusRunning {
		glyph = item.Icon
	} else if item.State == StatusPending || item.State == StatusUnknown {
		text = strconv.Itoa(index + 1)
	}
	marker := ui.Box(c).Size(stepperMarkerSize, stepperMarkerSize).Shrink(0).Center().AccessHidden(true)
	if o.Style != StepperIcons {
		marker.Radius(stepperMarkerSize/2).Background(color.Alpha(.12)).Border(1, color.Alpha(.4))
	}
	statusSymbol(c, marker, item.State, glyph, text, color, IconDefault, o.ReduceMotion || c.Preferences().ReduceMotion)
}
func stepTextColor(c *ui.Context, item StepItem, o StepperOptions) ui.Color {
	if item.State == StatusFailed {
		return c.Theme().Danger
	}
	if item.State == StatusDone || item.ID == o.CurrentID {
		return c.Theme().Text
	}
	return c.Theme().TextMuted
}
func stepConnectorColor(c *ui.Context, state StatusState) ui.Color {
	if state == StatusDone {
		return emphasisColor(c, ui.Transparent)
	}
	return c.Theme().Border
}
func stepDetail(c *ui.Context, item StepItem, stateName string, indent float32, o StepperOptions) {
	if item.Detail == "" && item.Caption == "" && o.Style != StepperDots {
		return
	}
	ui.Column(c).FillWidth().MinWidth(0).PaddingStart(indent).Gap(SpaceMicro).Children(func() {
		if item.Caption != "" {
			ui.Text(c, item.Caption).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
		}
		if o.Style == StepperDots {
			ui.Text(c, stateName).FontSize(FontCaption).TextColor(stepTextColor(c, item, o))
		}
		if item.Detail != "" {
			ui.Text(c, item.Detail).FontSize(FontCaption).LineHeight(1.6).TextColor(stepTextColor(c, item, o))
		}
	})
}
func verticalStep(c *ui.Context, item StepItem, title, stateName string, index, total int, o StepperOptions) {
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Stretch).Gap(SpaceControl).Children(func() {
		ui.Column(c).Width(stepperMarkerSize).Shrink(0).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Height(Medium.Height()).Center().Children(func() { stepMarker(c, item, index, o) })
			if index < total-1 {
				ui.Box(c).Width(1).Grow(1).MinHeight(SpaceSection).Margin(0, 0, SpaceMicro, 0).Background(stepConnectorColor(c, item.State)).AccessHidden(true)
			}
		})
		ui.Column(c).Grow(1).MinWidth(0).Gap(SpaceMicro).Padding(0, 0, SpaceSection, 0).Children(func() {
			if o.OnSelect == nil {
				ui.Column(c).FillWidth().MinHeight(Medium.Height()).Justify(ui.Center).Children(func() {
					ui.Text(c, title).FontSize(FontBody).FontWeight(500).TextColor(stepTextColor(c, item, o))
				})
			} else {
				b := Button(c, title, ButtonOptions{Style: ButtonStyle{Variant: Quiet, Disabled: item.Disabled, ReduceMotion: o.ReduceMotion}}).Padding(4, 0).Label(title).Description(stateName).OnClick(func() { o.OnSelect(item.ID) })
				if item.ID == o.CurrentID {
					b.Current(ui.CurrentStep)
				}
			}
			stepDetail(c, item, stateName, 0, o)
		})
	})
}
func belowStep(c *ui.Context, item StepItem, title, stateName string, index int, items []StepItem, o StepperOptions) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(SpaceInline).Children(func() {
		before := ui.Transparent
		if index > 0 {
			before = stepConnectorColor(c, items[index-1].State)
		}
		ui.Box(c).Grow(1).Height(1).Background(before).AccessHidden(true)
		if o.OnSelect == nil {
			stepMarker(c, item, index, o)
		} else {
			StyleButton(c, ui.ButtonBase(c), ButtonStyle{Variant: Quiet, Disabled: item.Disabled, ReduceMotion: o.ReduceMotion}).Padding(4).Label(title).Description(stateName).Current(currentStep(item.ID == o.CurrentID)).Children(func() { stepMarker(c, item, index, o) }).OnClick(func() { o.OnSelect(item.ID) })
		}
		after := ui.Transparent
		if index < len(items)-1 {
			after = stepConnectorColor(c, item.State)
		}
		ui.Box(c).Grow(1).Height(1).Background(after).AccessHidden(true)
	})
	ui.Column(c).FillWidth().MinWidth(0).Padding(SpaceMicro, SpaceInline).AlignItems(ui.Center).Children(func() {
		ui.Text(c, title).FontSize(FontBody).FontWeight(500).TextColor(stepTextColor(c, item, o)).MaxWidth(160)
		stepDetail(c, item, stateName, 0, o)
	})
}
func currentStep(current bool) ui.Current {
	if current {
		return ui.CurrentStep
	}
	return ui.CurrentNone
}
