package taskcard

import (
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// State belongs to one attempt occurrence and window. Keep separate instances
// for sender/receiver, details and other windows. Disclosure retains native body
// selection and Scroll. It never acknowledges unread updates or changes host facts.
type State struct {
	Expanded bool
	Scroll   ui.ScrollState
	trigger  ui.Handle
	signal   dispatchSignal
}

// Labels contains caller-localized UI copy. Empty fields use the current locale.
// From and To precede the host-resolved identity. Status labels name phases;
// Waiting names the independent attention mark and never changes execution.
type Labels struct {
	From, To, Copy, Instruction, Unread, Waiting                                  string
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
	// ToolName opts a sent occurrence into the shared tool row. NameWidth aligns adjacent tool rows.
	// IconColor optionally tints the leading icon on resting tool rows.
	// Style selects resting framing for sent tool rows (ToolCallQuiet default).
	ToolName  string
	NameWidth float32
	IconColor ui.Color
	Style     card.ToolCallStyle
}

// Card renders a compact dispatch with independent disclosure and operation
// regions. Key it by the stable original attempt/occurrence before construction.
// Nil state keeps details open without a disclosure control. Updates never
// toggle disclosure or scroll to end.
// There are no timers, polling, percentage guesses or session-state inference.
func Card(c *ui.Context, state *State, o Options) ui.Element {
	if o.Side == Sent && o.ToolName != "" {
		return sentCall(c, state, o)
	}
	tok := theme.TokensOf(c)
	l := defaults(c, o.Labels)
	open := state == nil || state.Expanded
	width := o.MaxWidth
	if width <= 0 || math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
		width = 560
	}
	root := ui.Column(c).Width(width).MaxWidthPercent(100).MinWidth(0).Gap(0).Role(ui.RoleGroup)
	tok.ApplyPanel(root)
	failed := o.Observation.Phase == Failed
	attention := o.Observation.Attention
	switch {
	case o.Side == Sent && failed:
		fill := theme.Composite(tok.Status.Danger.Surface, tok.Surface.Base)
		if tok.Mode == theme.AppearanceBlack {
			fill = tok.Surface.Canvas
		}
		root.Background(fill).Border(theme.BorderWidthBase, tok.Status.Danger.Border)
	case attention:
		fill := theme.Composite(tok.Status.Warning.Surface, tok.Surface.Base)
		if tok.Mode == theme.AppearanceBlack {
			fill = tok.Surface.Canvas
		}
		root.Background(fill).Border(theme.BorderWidthBase, tok.Status.Warning.Border)
	}
	if o.Side == Received {
		root.MaxWidthPercent(90).AlignSelf(ui.End)
	} else {
		root.AlignSelf(ui.Start)
	}
	return root.Children(func() {
		c.Key("summary")
		description := phaseLabel(o.Observation, l)
		if o.Observation.Attention {
			description += " · " + l.Waiting
		}

		if o.Observation.Unread {
			description += " · " + l.Unread
		}
		var trigger ui.Element
		if state == nil {
			trigger = ui.Row(c).Role(ui.RoleGroup)
		} else {
			// The heading is a full-width disclosure surface above the task body.
			trigger = ui.ButtonBase(c).Expanded(open).Cursor(ui.CursorPointer)
		}
		trigger.FillWidth().MinWidth(0).MinHeight(40).Padding(10, 12).
			Gap(9).AlignItems(ui.Center).Radius(theme.NestedRadius(tok.Radius.Card, theme.BorderWidthBase)).
			Label(o.Attempt.Title).Description(description)
		if state != nil {
			tok.ConfigureFocusRing(trigger, false).Bind(&state.trigger).OnClick(func() { state.Expanded = !state.Expanded })
		}
		trigger.Children(func() {
			c.Key("status-marks")
			ui.Row(c).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
				c.Key("execution")
				phaseMark(c, o, description, tok)
				if o.Side == Received && failed {
					renderFailedChip(c.Key("failed-label"), l.Failed, tok)
				}
				if o.Observation.Attention {
					renderAttentionChip(c.Key("attention"), l.Waiting, tok)
				}
			})
			c.Key("title")
			ui.Text(c, o.Attempt.Title).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").FontSize(tok.Typography.Body).FontWeight(500).AccessHidden(true)
			if o.Observation.Unread {
				c.Key("unread")
				ui.Box(c).Size(12, 14).Shrink(0).Center().Role(ui.RoleStatus).Label(l.Unread).Tooltip(l.Unread).Children(func() {
					ui.Box(c).Size(5, 5).Radius(theme.RadiusPill).Background(status.SessionUnreadColor(c.Theme())).AccessHidden(true)
				})
			}
			arrow := icons.ChevronDown()
			if open {
				arrow = icons.ChevronUp()
			}
			c.Key("chevron")
			chevron := ui.Icon(c, arrow).Size(12, 12).Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true).Hidden(state == nil)
			if state != nil && (trigger.Hovered() || trigger.FocusVisible() || trigger.Pressed()) {
				chevron.TextColor(tok.Text.Primary)
			}
		})
		c.Key("body")
		ui.Column(c).FillWidth().MinWidth(0).Gap(8).Padding(0, 12, 10).Hidden(!open).Children(func() {
			dispatchBody(c, state, o, l, tok.Text.Muted)
		})
		c.Key("operations")
		ui.Row(c).FillWidth().MinWidth(0).Padding(0, 8, 6).Gap(4).AlignItems(ui.Center).Children(func() {
			sessionAction(c, o, l, tok.Text.Muted)
			c.Key("copy")
			button.CopyButton(c, l.Copy, o.Attempt.Instruction, button.CopyButtonOptions{Style: button.Style{ReduceMotion: o.ReduceMotion, Variant: button.Quiet, Size: button.Small, IconOnly: true}})
			if o.Side == Received {
				action(c, o, OpenOrigin, o.Actions.Origin)
			}
			action(c, o, OpenDetails, o.Actions.Details)
		})
		if open && state != nil {
			c.OnShortcut(0, ui.KeyEscape, func() { state.Expanded = false; state.trigger.Focus(c) })
		}
	})
}

func phaseMark(c *ui.Context, o Options, label string, tok theme.Tokens) {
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
	ink := tok.Status.Neutral.Mark
	switch o.Observation.Phase {
	case Returned:
		ink = tok.Status.Success.Mark
	case Failed:
		ink = tok.Status.Danger.Mark
	}
	ui.Icon(c, icon).Size(16, 16).Shrink(0).TextColor(ink).Role(ui.RoleStatus).Label(label).Tooltip(label)
}

func renderAttentionChip(c *ui.Context, label string, tok theme.Tokens) ui.Element {
	fill := tok.Status.Warning.Surface
	if tok.Mode == theme.AppearanceBlack {
		fill = tok.Surface.Canvas
	}
	return ui.Row(c).MinHeight(18).Padding(0, 6).Gap(4).Shrink(0).Radius(tok.Radius.Control).
		AlignItems(ui.Center).Background(fill).Border(theme.BorderWidthBase, tok.Status.Warning.Border).
		Role(ui.RoleStatus).Label(label).Tooltip(label).Children(func() {
		ui.Box(c).Size(6, 6).Shrink(0).Radius(theme.RadiusPill).Background(tok.Status.Warning.Mark).AccessHidden(true)
		ui.Text(c, label).FontSize(tok.Typography.Micro).FontWeight(500).TextColor(tok.Status.Warning.Text).
			SingleLine().AccessHidden(true)
	})
}

func renderFailedChip(c *ui.Context, label string, tok theme.Tokens) {
	fill := tok.Status.Danger.Surface
	if tok.Mode == theme.AppearanceBlack {
		fill = tok.Surface.Canvas
	}
	ui.Row(c).MinHeight(18).Padding(0, 6).Shrink(0).Radius(tok.Radius.Control).
		AlignItems(ui.Center).Background(fill).Border(theme.BorderWidthBase, tok.Status.Danger.Border).
		AccessHidden(true).Children(func() {
		ui.Text(c, label).FontSize(tok.Typography.Micro).FontWeight(500).TextColor(tok.Status.Danger.Text).
			SingleLine().AccessHidden(true)
	})
}

func sessionAction(c *ui.Context, o Options, l Labels, ink ui.Color) {
	tok := theme.TokensOf(c)
	c.Key("session")
	if o.Actions.Session == "" || o.Actions.OnIntent == nil {
		ui.Box(c).Grow(1)
		return
	}
	name, relation, icon := o.Attempt.Target, l.To, icons.ArrowUpRight()
	if o.Side == Received {
		name, relation, icon = o.Attempt.Source, l.From, icons.ArrowUpLeft()
	}
	b := button.StyleButton(c, ui.ButtonBase(c), button.Style{ReduceMotion: o.ReduceMotion, Variant: button.Quiet, Size: button.Small}).
		Grow(1).Shrink(1).MinWidth(0).Justify(ui.Start).AlignItems(ui.Center).Label(o.Actions.Session).Description(relation + " " + name).Tooltip(relation + " " + name)
	b.Children(func() {
		ui.Icon(c, icon).Size(14, 14).Shrink(0).TextColor(ink).AccessHidden(true)
		ui.Text(c, name).MinWidth(0).SingleLine().Ellipsis("…").FontSize(tok.Typography.Body).TextColor(ink).AccessHidden(true)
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
	}
	button.IconButton(c, label, icon, button.Style{ReduceMotion: o.ReduceMotion, Variant: button.Quiet, Size: button.Small}).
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

func defaults(c *ui.Context, l Labels) Labels {
	for _, field := range []struct {
		value *string
		key   string
	}{
		{&l.From, "taskCardFrom"},
		{&l.To, "taskCardTo"},
		{&l.Copy, "taskCardCopy"},
		{&l.Instruction, "taskCardInstruction"},
		{&l.Unread, "taskCardUnread"},
		{&l.Waiting, "taskCardWaiting"},
		{&l.Unknown, "taskCardUnknown"},
		{&l.Dispatched, "taskCardDispatched"},
		{&l.Queued, "taskCardQueued"},
		{&l.Running, "taskCardRunning"},
		{&l.Returned, "taskCardReturned"},
		{&l.Failed, "taskCardFailed"},
		{&l.Interrupted, "taskCardInterrupted"},
		{&l.Canceled, "taskCardCanceled"},
	} {
		if *field.value == "" {
			*field.value = i18n.Text(c, field.key, nil)
		}
	}
	return l
}

func dispatchBody(c *ui.Context, state *State, o Options, l Labels, muted ui.Color) {
	tok := theme.TokensOf(c)

	parts := make([]string, 0, 4)
	for _, value := range []string{o.Attempt.Model, o.Attempt.Effort, o.Attempt.DispatchedAt} {
		if value != "" {
			parts = append(parts, value)
		}
	}

	c.Key("metadata")
	ui.Text(c, strings.Join(parts, " · ")).FillWidth().MinWidth(0).FontSize(tok.Typography.Caption).TextColor(muted).Hidden(len(parts) == 0)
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
		ui.Column(c).FillWidth().MinWidth(0).Shrink(0).FontSize(tok.Typography.Body).LineHeight(1.6).Children(func() {
			if o.Content != nil {
				o.Content()
			} else {
				ui.Text(c, o.Attempt.Instruction).FillWidth().MinWidth(0).PreserveSpaces().Selectable()
			}
		})
	})
}
