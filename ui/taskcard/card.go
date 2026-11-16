package taskcard

import (
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// State belongs to one attempt occurrence and window. Keep separate instances
// for sender/receiver, details and other windows. Disclosure retains native body
// selection and Scroll. It never acknowledges a result or changes host facts.
type State struct {
	Expanded bool
	Scroll   ui.ScrollState
	trigger  ui.Handle
}

// Labels contains caller-localized UI copy. Zero values use English defaults.
// From and To precede the host-resolved identity. Status labels name phases;
// Waiting names the independent attention mark and never changes execution.
type Labels struct {
	From, To, Copy, Instruction, Result, Unread, Waiting                          string
	Unknown, Dispatched, Queued, Running, Returned, Failed, Interrupted, Canceled string
}

// Options configures one card. BodyHeight defaults to 224 DIPs and bounds the
// original-text viewport. Content optionally builds rich instructions in that
// viewport synchronously; it owns selection, while copy still uses Instruction.
// Slots and intent callbacks are build-scoped and must not retain c or Elements.
// MaxWidth caps the message surface, defaulting to 560 DIPs. The host supplies
// the full conversation column. Received cards use its trailing edge and at
// most 90 percent of its width. ReduceMotion disables the paint-driven running
// marker, as do system preferences.
type Options struct {
	Attempt      Attempt
	Observation  Observation
	Side         Side
	Actions      Actions
	Labels       Labels
	BodyHeight   float32
	MaxWidth     float32
	ReduceMotion bool
	Content      func()
}

// Card renders a compact dispatch with independent disclosure and operation
// regions. Key it by the stable original attempt/occurrence before construction.
// Nil state keeps details open. Updates never toggle disclosure or scroll to end.
// There are no timers, polling, percentage guesses or session-state inference.
func Card(c *ui.Context, state *State, o Options) ui.Element {
	t := c.Theme()
	l := defaults(o.Labels)
	open := state == nil || state.Expanded
	width := o.MaxWidth
	if width <= 0 || math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
		width = 560
	}
	root := ui.Column(c).Width(width).MaxWidthPercent(100).MinWidth(0).Radius(theme.RadiusPanel).
		Background(t.Surface).Border(1, t.Border.Mix(t.Surface, .7)).Gap(0).Role(ui.RoleGroup)
	if o.Side == Received {
		root.MaxWidthPercent(90).AlignSelf(ui.End)
	} else {
		root.AlignSelf(ui.Start)
	}
	return root.Children(func() {
		c.Key("summary")
		description := phaseLabel(o.Observation, l)
		if o.Observation.Detail != "" {
			description += " · " + o.Observation.Detail
		}
		if o.Observation.ObservedAt != "" {
			description += " · " + o.Observation.ObservedAt
		}
		if o.Observation.Unread {
			description += " · " + l.Unread
		}
		trigger := ui.ButtonBase(c).FillWidth().MinWidth(0).MinHeight(40).Padding(10, 12).
			Gap(9).AlignItems(ui.Center).Radius(theme.RadiusPanel).Label(o.Attempt.Title).
			Description(description).Expanded(open).Cursor(ui.CursorPointer)
		if state != nil {
			trigger.Bind(&state.trigger).OnClick(func() { state.Expanded = !state.Expanded })
		}
		if trigger.Hovered() {
			trigger.Background(t.Text.Alpha(.025))
		}
		trigger.Children(func() {
			phaseMark(c, o, description)
			ui.Text(c, o.Attempt.Title).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").FontSize(theme.FontBody).FontWeight(500).AccessHidden(true)
			if o.Observation.Unread {
				ui.Box(c).Size(5, 5).Radius(3).Background(status.SessionUnreadColor(t)).Role(ui.RoleStatus).Label(l.Unread)
			}
			arrow := icons.ChevronDown()
			if open {
				arrow = icons.ChevronUp()
			}
			ui.Icon(c, arrow).Size(12, 12).Shrink(0).TextColor(t.TextMuted).AccessHidden(true)
		})
		c.Key("attention")
		ui.Row(c).FillWidth().MinWidth(0).Gap(8).Padding(0, 12, 8).AlignItems(ui.Start).Hidden(o.Observation.Attention == "").Children(func() {
			status.SessionStatusDot(c, status.SessionStatusOptions{Tone: status.SessionWaiting, Label: l.Waiting})
			ui.Text(c, o.Observation.Attention).Grow(1).MinWidth(0).FontSize(theme.FontBody).LineHeight(1.5)
			action(c, o, ResolveAttention, o.Actions.Resolve)
		})
		c.Key("reason")
		reason := o.Observation.Detail
		if o.Observation.Phase == Unknown && o.Observation.ObservedAt != "" {
			reason += " · " + o.Observation.ObservedAt
		}
		ui.Text(c, reason).FillWidth().MinWidth(0).Padding(0, 12, 8).
			FontSize(theme.FontBody).LineHeight(1.5).TextColor(t.TextMuted).Hidden(!summaryReason(o.Observation))
		c.Key("result")
		ui.Text(c, o.Observation.Result).FillWidth().MinWidth(0).Padding(0, 12, 8).
			FontSize(theme.FontBody).SingleLine().Ellipsis("…").Label(l.Result + ": " + o.Observation.Result).Hidden(o.Observation.Result == "")
		c.Key("body")
		ui.Column(c).FillWidth().MinWidth(0).Gap(8).Padding(0, 12, 10).Hidden(!open).Children(func() {
			parts := make([]string, 0, 4)
			for _, value := range []string{o.Attempt.Model, o.Attempt.Effort, o.Attempt.DispatchedAt} {
				if value != "" {
					parts = append(parts, value)
				}
			}

			c.Key("metadata")
			ui.Text(c, strings.Join(parts, " · ")).FillWidth().MinWidth(0).FontSize(theme.FontCaption).TextColor(t.TextMuted).Hidden(len(parts) == 0)
			c.Key("step")
			ui.Text(c, o.Observation.Detail).FillWidth().MinWidth(0).FontSize(theme.FontBody).LineHeight(1.5).
				TextColor(t.TextMuted).Hidden(o.Observation.Detail == "" || summaryReason(o.Observation))
			h := o.BodyHeight
			if h <= 0 || math.IsNaN(float64(h)) || math.IsInf(float64(h), 0) {
				h = 224
			}
			c.Key("instruction-scroll")
			scroll := ui.Scroll(c).FillWidth().MinWidth(0).MaxHeight(h).Label(l.Instruction)
			if state != nil {
				scroll.TrackScroll(&state.Scroll)
			}
			scroll.Children(func() {
				c.Key("instruction")
				ui.Column(c).FillWidth().MinWidth(0).Shrink(0).FontSize(theme.FontBody).LineHeight(1.6).Children(func() {
					if o.Content != nil {
						o.Content()
					} else {
						ui.Text(c, o.Attempt.Instruction).FillWidth().MinWidth(0).PreserveSpaces().Selectable()
					}
				})
			})
		})
		c.Key("operations")
		ui.Row(c).FillWidth().MinWidth(0).Padding(0, 8, 6).Gap(4).AlignItems(ui.Center).Children(func() {
			sessionAction(c, o, l)
			c.Key("copy")
			button.CopyButton(c, l.Copy, o.Attempt.Instruction, button.CopyButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true}})
			if o.Side == Received {
				action(c, o, OpenOrigin, o.Actions.Origin)
			}
			action(c, o, OpenDetails, o.Actions.Details)
			action(c, o, Retry, o.Actions.Retry)
		})
		if open && state != nil {
			c.OnShortcut(0, ui.KeyEscape, func() { state.Expanded = false; state.trigger.Focus(c) })
		}
	})
}

func summaryReason(o Observation) bool {
	return o.Detail != "" && (o.Phase == Unknown || o.Phase == Failed || o.Phase == Interrupted || o.Phase == Canceled)
}

func phaseMark(c *ui.Context, o Options, label string) {
	if o.Observation.Phase == Running || o.Observation.Phase == Unknown || o.Observation.Phase > Canceled {
		tone := status.SessionUnknown
		if o.Observation.Phase == Running {
			tone = status.SessionRunning
		}
		ui.Box(c).Size(16, 16).Shrink(0).Center().Children(func() {
			status.SessionStatusDot(c, status.SessionStatusOptions{Tone: tone, Label: label, ReduceMotion: o.ReduceMotion})
		})
		return
	}
	icon := icons.Send()
	switch o.Observation.Phase {
	case Queued:
		icon = icons.Clock()
	case Returned:
		icon = icons.CircleCheck()
	case Failed:
		icon = icons.CircleAlert()
	case Interrupted:
		icon = icons.Pause()
	case Canceled:
		icon = icons.CircleSlash()
	}
	ink := c.Theme().TextMuted
	if o.Observation.Phase == Failed {
		ink = c.Theme().Danger
	}
	ui.Icon(c, icon).Size(16, 16).Shrink(0).TextColor(ink).Role(ui.RoleStatus).Label(label).Tooltip(label)
}

func sessionAction(c *ui.Context, o Options, l Labels) {
	c.Key("session")
	if o.Actions.Session == "" || o.Actions.OnIntent == nil {
		ui.Box(c).Grow(1)
		return
	}
	name, relation, icon := o.Attempt.Target, l.To, icons.ArrowUpRight()
	if o.Side == Received {
		name, relation, icon = o.Attempt.Source, l.From, icons.ArrowUpLeft()
	}
	b := button.StyleButton(c, ui.ButtonBase(c), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).
		Grow(1).Shrink(1).MinWidth(0).Justify(ui.Start).AlignItems(ui.Center).Label(o.Actions.Session).Description(relation + " " + name).Tooltip(relation + " " + name)
	b.Children(func() {
		ui.Icon(c, icon).Size(14, 14).Shrink(0).TextColor(c.Theme().TextMuted).AccessHidden(true)
		ui.Text(c, name).MinWidth(0).SingleLine().Ellipsis("…").FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).AccessHidden(true)
	})
	b.OnClick(func() {
		o.Actions.OnIntent(Intent{TaskID: o.Attempt.TaskID, AttemptID: o.Attempt.ID, Kind: OpenSession})
	})
}

func action(c *ui.Context, o Options, kind IntentKind, label string) {
	c.Key(kind)
	if label == "" || o.Actions.OnIntent == nil {
		return
	}
	icon := icons.ArrowUpRight()
	switch kind {
	case OpenOrigin:
		icon = icons.CornerUpLeft()
	case OpenDetails:
		icon = icons.PanelRightOpen()
	case Retry:
		icon = icons.RotateCcw()
	}
	button.IconButton(c, label, icon, button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).
		OnClick(func() { o.Actions.OnIntent(Intent{TaskID: o.Attempt.TaskID, AttemptID: o.Attempt.ID, Kind: kind}) })
}

func phaseLabel(o Observation, l Labels) string {
	switch o.Phase {
	case Dispatched:
		return l.Dispatched
	case Queued:
		return l.Queued
	case Running:
		return l.Running
	case Returned:
		return l.Returned
	case Failed:
		return l.Failed
	case Interrupted:
		return l.Interrupted
	case Canceled:
		return l.Canceled
	default:
		return l.Unknown
	}
}

func defaults(l Labels) Labels {
	pairs := []struct {
		p *string
		v string
	}{{&l.From, "From"}, {&l.To, "To"}, {&l.Copy, "Copy instructions"}, {&l.Instruction, "Original instructions"}, {&l.Result, "Result"}, {&l.Unread, "Unread result"}, {&l.Waiting, "Needs attention"}, {&l.Unknown, "Status unconfirmed"}, {&l.Dispatched, "Dispatched"}, {&l.Queued, "Queued"}, {&l.Running, "Running"}, {&l.Returned, "Returned"}, {&l.Failed, "Failed"}, {&l.Interrupted, "Interrupted"}, {&l.Canceled, "Canceled"}}
	for _, p := range pairs {
		if *p.p == "" {
			*p.p = p.v
		}
	}
	return l
}
