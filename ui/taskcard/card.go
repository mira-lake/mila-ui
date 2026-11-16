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
// Waiting is used only when attention is present and execution is not running.
type Labels struct {
	From, To, Copy, Instruction, Result, Unread, Waiting                          string
	Unknown, Dispatched, Queued, Running, Returned, Failed, Interrupted, Canceled string
}

// Options configures one card. BodyHeight defaults to 224 DIPs and bounds the
// original-text viewport. Content optionally builds rich instructions in that
// viewport synchronously; it owns selection, while copy still uses Instruction.
// Slots and intent callbacks are build-scoped and must not retain c or Elements.
// ReduceMotion disables the paint-driven running marker, as do system preferences.
type Options struct {
	Attempt      Attempt
	Observation  Observation
	Side         Side
	Actions      Actions
	Labels       Labels
	BodyHeight   float32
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
	root := ui.Column(c).FillWidth().MinWidth(0).Radius(theme.RadiusPanel).
		Background(t.Surface).Border(1, t.Border.Mix(t.Surface, .65)).Gap(0).Role(ui.RoleGroup)
	if o.Side == Received {
		root.MaxWidthPercent(90).AlignSelf(ui.End)
	} else {
		root.AlignSelf(ui.Start)
	}
	return root.Children(func() {
		c.Key("summary")
		description := phaseLabel(o.Observation, l)
		if o.Observation.Unread {
			description += " · " + l.Unread
		}
		trigger := ui.ButtonBase(c).FillWidth().MinWidth(0).MinHeight(38).Padding(9, 12).
			Gap(8).AlignItems(ui.Center).Radius(theme.RadiusPanel).Label(o.Attempt.Title).Description(description).Expanded(open).Cursor(ui.CursorPointer)
		if state != nil {
			trigger.Bind(&state.trigger).OnClick(func() { state.Expanded = !state.Expanded })
		}
		if trigger.Hovered() {
			trigger.Background(t.SurfaceHover.Alpha(.5))
		}
		trigger.Children(func() {
			status.SessionStatusDot(c, status.SessionStatusOptions{Tone: tone(o.Observation), Label: phaseLabel(o.Observation, l), ReduceMotion: o.ReduceMotion})
			ui.Text(c, o.Attempt.Title).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").FontSize(theme.FontBody).FontWeight(500).AccessHidden(true)
			if o.Observation.Unread {
				ui.Box(c).Size(4, 4).Radius(2).Background(status.SessionUnreadColor(t)).Role(ui.RoleStatus).Label(l.Unread)
			}
			ui.Text(c, phaseLabel(o.Observation, l)).FontSize(theme.FontCaption).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
			arrow := icons.ChevronDown()
			if open {
				arrow = icons.ChevronUp()
			}
			ui.Icon(c, arrow).Size(12, 12).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
		})
		c.Key("facts")
		ui.Column(c).FillWidth().MinWidth(0).Padding(0, 12, 8).Gap(5).Children(func() {
			relation := l.To + " " + o.Attempt.Target
			if o.Side == Received {
				relation = l.From + " " + o.Attempt.Source
			}
			ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, relation).MinWidth(0).FontSize(theme.FontCaption).TextColor(t.TextMuted)
				action(c, o, OpenSession, o.Actions.Session)
				if o.Side == Received {
					action(c, o, OpenOrigin, o.Actions.Origin)
				}
			})
			if o.Observation.Detail != "" {
				ui.Text(c, o.Observation.Detail).FillWidth().MinWidth(0).SingleLine().Ellipsis("…").FontSize(theme.FontCaption).TextColor(t.TextMuted)
			}
			if o.Observation.Attention != "" {
				ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
					status.SessionStatusDot(c, status.SessionStatusOptions{Tone: status.SessionWaiting, Label: l.Waiting})
					ui.Text(c, o.Observation.Attention).MinWidth(0).FontSize(theme.FontCaption).TextColor(t.Text)
					action(c, o, ResolveAttention, o.Actions.Resolve)
				})
			}
			c.Key("result")
			ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Hidden(o.Observation.Result == "").Children(func() {
				ui.Text(c, o.Observation.Result).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").FontSize(theme.FontBody).Label(l.Result + ": " + o.Observation.Result)
			})
		})
		c.Key("body")
		ui.Column(c).FillWidth().MinWidth(0).Gap(8).Padding(4, 12, 12).Hidden(!open).Children(func() {
			parts := make([]string, 0, 3)
			for _, value := range []string{o.Attempt.Model, o.Attempt.Effort, o.Attempt.DispatchedAt} {
				if value != "" {
					parts = append(parts, value)
				}
			}
			meta := strings.Join(parts, " · ")
			ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, l.Instruction).FontSize(theme.FontCaption).FontWeight(500).TextColor(t.TextMuted)
				if meta != "" {
					ui.Text(c, meta).MinWidth(0).FontSize(theme.FontCaption).TextColor(t.TextMuted)
				}
				if o.Observation.ObservedAt != "" && o.Observation.ObservedAt != o.Attempt.DispatchedAt {
					ui.Text(c, o.Observation.ObservedAt).FontSize(theme.FontCaption).TextColor(t.TextMuted)
				}
			})
			h := o.BodyHeight
			if h <= 0 || math.IsNaN(float64(h)) || math.IsInf(float64(h), 0) {
				h = 224
			}
			c.Key("instruction-scroll")
			scroll := ui.Scroll(c).FillWidth().MinWidth(0).MaxHeight(h)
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
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Padding(0, 8, 6).Gap(4).AlignItems(ui.Center).Children(func() {
			c.Key("copy")
			button.CopyButton(c, l.Copy, o.Attempt.Instruction, button.CopyButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true}})
			action(c, o, OpenDetails, o.Actions.Details)
			action(c, o, Retry, o.Actions.Retry)
		})
		if open && state != nil {
			c.OnShortcut(0, ui.KeyEscape, func() { state.Expanded = false; state.trigger.Focus(c) })
		}
	})
}

func action(c *ui.Context, o Options, kind IntentKind, label string) {
	c.Key(kind)
	if label == "" || o.Actions.OnIntent == nil {
		return
	}
	button.Button(c, label, button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small}}).OnClick(func() { o.Actions.OnIntent(Intent{TaskID: o.Attempt.TaskID, AttemptID: o.Attempt.ID, Kind: kind}) })
}

func tone(o Observation) status.SessionTone {
	switch o.Phase {
	case Running:
		return status.SessionRunning
	case Failed:
		return status.SessionError
	case Dispatched, Queued:
		if o.Attention != "" {
			return status.SessionWaiting
		}
		return status.SessionOffline
	case Unknown:
		return status.SessionUnknown
	default:
		return status.SessionIdle
	}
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
