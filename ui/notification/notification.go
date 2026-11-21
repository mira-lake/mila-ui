package notification

import (
	"slices"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// NotificationTone selects an optional semantic icon. The surface stays neutral.
type NotificationTone uint8

const (
	NotificationPlain NotificationTone = iota
	NotificationInfo
	NotificationSuccess
	NotificationWarning
	NotificationError
)

// NotificationOptions describes a transient window notification, not a task or
// delivery receipt. Reusing ID replaces that notice and restarts its countdown.
// Duration defaults to 4.5 seconds (8 with an Action); negative means persistent.
// Progress measures remaining display time, never business progress. Hovering
// the stack pauses time unless NoPauseOnHover; keyboard focus always pauses it.
// The native Action button calls OnAction and dismisses the notice. OnClose runs
// on dismissal, timeout or capacity eviction, but not on an in-place replacement.
type NotificationOptions struct {
	ID, Title, Description string
	Tone                   NotificationTone
	Duration               time.Duration
	ShowProgress           bool
	NoPauseOnHover         bool
	Action                 string
	OnAction, OnClose      func()
}

// NotificationState belongs to one window, alongside its single viewport.
// The zero value is ready to use. Native MyGo owns the overlay, announcements,
// identity, action/close controls and Escape. These three bounded clocks add
// optional hover-independent timeouts and paint-only countdowns to that base.
// Call all methods on the UI thread; do not copy a state after first use.
// Keep rendering NotificationViewport even when the originating page is hidden.
type NotificationState struct {
	clocks            []*notificationClock
	controls          [notificationLimit]notificationControls
	keyboardFocusedID string
	focusNext         string
}

const notificationLimit = 3

// MyGo v0.8.3 keeps each bound handle registered until the window closes.
// Reuse the bindings across notices so focus work is bounded by stack capacity.
type notificationControls struct {
	close, action ui.Handle
	inUse         bool
}

func (v *notificationControls) focused(c *ui.Context) bool {
	return v != nil && (v.close.Focused(c) || v.action.Focused(c))
}

type notificationClock struct {
	id             string
	options        NotificationOptions
	life, left     time.Duration
	at             time.Time
	paused, active bool
	controls       *notificationControls
}

// Show opens or replaces a notice. At most three are retained; opening a fourth
// dismisses the oldest. The returned ID can be used to update or close it.
// Labels and callbacks belong to the host; this method performs no host I/O.
func (s *NotificationState) Show(c *ui.Context, o NotificationOptions) string {
	life := o.Duration
	if life == 0 {
		life = 4500 * time.Millisecond
		if o.Action != "" {
			life = 8 * time.Second
		}
	}
	clock := &notificationClock{options: o, life: life, left: life, at: c.Now(), active: true}
	index := slices.IndexFunc(s.clocks, func(v *notificationClock) bool { return o.ID != "" && v.id == o.ID })
	if index >= 0 {
		old := s.clocks[index]
		old.active = false
		clock.controls, old.controls = old.controls, nil
		if clock.controls != nil && o.Action == "" {
			clock.controls.action.CancelFocus(c)
			if s.keyboardFocusedID == old.id && clock.controls.action.Focused(c) {
				s.focusNext = old.id
			}
		}
		s.clocks[index] = clock
	} else {
		s.clocks = append(s.clocks, clock)
	}
	clock.id = c.AddToast(ui.Toast{
		ID: o.ID, Title: o.Title, Description: o.Description, Timeout: -1,
		Action: o.Action, OnAction: o.OnAction, Data: clock,
		OnClose: func() {
			focused := s.keyboardFocusedID == clock.id && clock.controls.focused(c)
			if clock.controls != nil {
				clock.controls.close.CancelFocus(c)
				clock.controls.action.CancelFocus(c)
				clock.controls.inUse = false
				clock.controls = nil
			}
			clock.active = false
			if i := slices.Index(s.clocks, clock); i >= 0 {
				s.clocks = slices.Delete(s.clocks, i, i+1)
				if s.keyboardFocusedID == clock.id {
					s.keyboardFocusedID = ""
				}
				if focused || s.focusNext == clock.id {
					s.focusNext = ""
					if len(s.clocks) > 0 {
						s.focusNext = s.clocks[min(i, len(s.clocks)-1)].id
					}
				}
			}
			if o.OnClose != nil {
				o.OnClose()
			}
		},
	})
	if len(s.clocks) > notificationLimit {
		c.CloseToast(s.clocks[0].id)
	}
	if clock.active && clock.controls == nil {
		for i := range s.controls {
			if !s.controls[i].inUse {
				clock.controls = &s.controls[i]
				clock.controls.inUse = true
				break
			}
		}
	}
	return clock.id
}

// Close dismisses this state's notice by ID; empty ID dismisses its whole stack.
// Closing a notice does not cancel or acknowledge the underlying operation.
func (s *NotificationState) Close(c *ui.Context, id string) {
	// Callbacks may open notices, so close only the original snapshot.
	for _, clock := range slices.Clone(s.clocks) {
		if clock.active && (id == "" || clock.id == id) {
			c.CloseToast(clock.id)
		}
	}
}

func (s *NotificationState) hasFocus(c *ui.Context) bool {
	if s == nil {
		return false
	}
	if s.focusNext != "" {
		return true
	}
	for _, clock := range s.clocks {
		if clock.controls.focused(c) {
			return true
		}
	}
	return false
}

func (s *NotificationState) tick(c *ui.Context, toasts []ui.Toast, hover, extraFocus bool) bool {
	if s == nil {
		return extraFocus
	}
	// Native toasts share the three visible slots. A handoff to a card
	// outside that window must not keep the visible stack paused.
	if s.focusNext != "" && !slices.ContainsFunc(toasts, func(toast ui.Toast) bool { return toast.ID == s.focusNext }) {
		s.focusNext = ""
	}
	focused := extraFocus || s.hasFocus(c)
	if !focused && s.focusNext == "" {
		s.keyboardFocusedID = ""
	}
	var expired []*notificationClock
	for _, clock := range s.clocks {
		if clock.life < 0 {
			continue
		}
		now := c.Now()
		if !clock.paused {
			clock.left -= max(time.Duration(0), now.Sub(clock.at))
		}
		clock.at = now
		clock.paused = focused || hover && !clock.options.NoPauseOnHover
		if clock.left <= 0 {
			expired = append(expired, clock)
		} else if !clock.paused {
			c.After(clock.left)
		}
	}
	for _, clock := range expired {
		if clock.active {
			c.CloseToast(clock.id)
		}
	}
	return focused
}

// NotificationViewport styles the window's one native toast viewport using the
// default expanded top-end column. Call once in the window's root view, outside
// conditional pages. It does not steal focus or block the rest of the window.
func NotificationViewport(c *ui.Context, s *NotificationState) ui.Element {
	return NotificationViewportWithOptions(c, s, NotificationViewportOptions{})
}

func notificationSymbol(status *theme.StatusTokens, tone NotificationTone) (*ui.SVG, theme.Tone) {
	switch tone {
	case NotificationInfo:
		return icons.Info(), status.Info
	case NotificationSuccess:
		return icons.CircleCheck(), status.Success
	case NotificationWarning:
		return icons.TriangleAlert(), status.Warning
	case NotificationError:
		return icons.CircleX(), status.Danger
	default:
		return nil, status.Neutral
	}
}

type notificationCardFace struct {
	depth       int
	tucked      bool
	collapsible bool
	compact     bool
}

func notificationCard(c *ui.Context, s *NotificationState, toast ui.Toast, clock *notificationClock, tok *theme.Tokens, face notificationCardFace) ui.Element {
	parts := ui.ToastBase(c, toast)
	tone := NotificationPlain
	if clock != nil {
		tone = clock.options.Tone
	}
	icon, colors := notificationSymbol(&tok.Status, tone)
	hasProgress := !face.tucked && clock != nil && clock.active && clock.life > 0 && clock.options.ShowProgress

	padBottom := float32(14)
	if hasProgress {
		padBottom = 16
	}
	root := parts.Root.Column().FillWidth().MinWidth(0).
		Shrink(0).Padding(14, 16, padBottom, 16).Gap(0).Clip()
	styleNotificationSurface(root, *tok, face)

	root.Children(func() {
		row := ui.Row(c).FillWidth().MinWidth(0).Shrink(0).Gap(12).AlignItems(ui.Start).
			IgnoreInput(face.tucked).AccessHidden(face.tucked)
		if face.compact {
			row.Column().Gap(6)
		}
		if face.collapsible {
			fade := float32(0)
			duration := 150 * time.Millisecond
			if face.tucked {
				fade = 1
				duration = 70 * time.Millisecond
			}
			row.AnimatePose(ui.Pose{Fade: fade}, ui.Animation{Duration: duration})
		}
		row.Children(func() {
			const closeSize, closeGap = 24, 8
			titleMinH := float32(closeSize)
			closeTop := float32(0)
			if icon != nil {
				c.Key("icon")
				renderNotificationIcon(c, icon, colors)
				titleMinH = 26
				closeTop = 1
			} else if face.compact {
				c.Key("compact-header")
				ui.Box(c).Height(closeSize).Shrink(0).AccessHidden(true)
			}
			c.Key("content")
			content := ui.Column(c).Grow(1).MinWidth(0).Gap(3)
			if face.compact {
				content.FillWidth()
			}
			content.Children(func() {
				// Reserve the close button's column for the title only. The
				// button stays after the action in native keyboard order.
				heading := ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center)
				if !face.compact {
					heading.MinHeight(titleMinH).MarginEnd(closeSize + closeGap)
				}
				heading.Children(func() {
					ui.Text(c, toast.Title).MinWidth(0).FontSize(theme.FontBody).FontWeight(600).LineHeight(1.35).TextColor(tok.Text.Primary)
				})
				if toast.Description != "" {
					ui.Text(c, toast.Description).FillWidth().MinWidth(0).FontSize(13).LineHeight(1.5).TextColor(tok.Text.Secondary)
				}
				if toast.Action != "" {
					c.Key("action")
					b := button.StyleButton(c, parts.ActionButton(), button.ButtonStyle{Size: button.Small}).AlignSelf(ui.Start).Margin(6, 0, 0, 0).
						MaxWidthPercent(100).MinWidth(0).Height(28).Padding(0, 11).Radius(7).FontSize(13).FontWeight(500).Label(toast.Action)
					tok.ConfigureFocusRing(b, false)
					if utf8.RuneCountInString(toast.Action) > 20 {
						b.Tooltip(toast.Action)
					}
					if clock != nil && clock.controls != nil {
						b.Bind(&clock.controls.action)
						if s != nil && b.FocusVisible() {
							s.keyboardFocusedID = clock.id
						}
					}
					b.Children(func() { ui.Text(c, toast.Action).SingleLine().MinWidth(0).Shrink(1).Ellipsis("\u2026") })
				}
			})
			c.Key("close")
			b := button.StyleButton(c, parts.CloseButton(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true}).
				Size(closeSize, closeSize).Radius(6).Absolute().Top(closeTop).End(0).Label(i18n.Text(c, "notificationClose", nil))
			tok.ConfigureFocusRing(b, false)
			if !b.IsDisabled() && !b.Hovered() && !b.Pressed() && !b.Focused() {
				b.TextColor(tok.Text.Muted)
			}
			if clock != nil && clock.controls != nil {
				b.Bind(&clock.controls.close)
				if s != nil && b.FocusVisible() {
					s.keyboardFocusedID = clock.id
				}
			}
			button.RenderContent(c, b, "", button.ButtonOptions{Icon: icons.X(), Style: button.ButtonStyle{IconOnly: true, Size: button.Small}})
		})
		if hasProgress {
			c.Key("countdown")
			bar := ui.Box(c).Absolute().Left(0).Right(0).Bottom(0).Height(2.5).IgnoreInput(true).AccessHidden(true)
			notificationCountdown(c, bar, clock, tok.Border.Hairline, colors.Mark)
		}
	})
	if s != nil && clock != nil && clock.controls != nil && s.focusNext == clock.id && !face.tucked {
		s.focusNext = ""
		if toast.Action != "" {
			clock.controls.action.Focus(c)
		} else {
			clock.controls.close.Focus(c)
		}
	}
	return root
}

func styleNotificationSurface(root ui.Element, tok theme.Tokens, face notificationCardFace) {
	if face.tucked {
		surface, border := tok.Surface.Base, tok.Border.Subtle
		if face.depth > 1 {
			surface, border = tok.Surface.Inset, tok.Border.Hairline
		}
		surface.A = tok.Surface.Overlay.A
		tok.Surface.Overlay, tok.Border.Floating = surface, border
		tok.Shadow.Floating = tok.Shadow.Card
	}
	if tok.HighContrast {
		tok.Border.Floating = tok.Border.Strong
	}
	tok.ApplyFloating(root)
}

func renderNotificationIcon(c *ui.Context, icon *ui.SVG, tone theme.Tone) {
	well := ui.Box(c).Size(26, 26).Shrink(0).Center().AccessHidden(true)
	theme.ApplyToneSurface(well, tone, false).Radius(7).Children(func() {
		ui.Icon(c, icon).Size(15, 15).TextColor(tone.Mark)
	})
}

func notificationCountdown(c *ui.Context, bar ui.Element, clock *notificationClock, trackColor, fillColor ui.Color) {
	left, life, at, paused := clock.left, clock.life, c.Now(), clock.paused
	interval := time.Second / 30
	if c.Preferences().ReduceMotion {
		interval = time.Second
	}
	rtl := c.Direction() == ui.RightToLeft
	bar.DrawOver(func(p *ui.Painter, r ui.Rect) {
		remaining := left
		if !paused {
			remaining -= max(time.Duration(0), p.Now().Sub(at))
			if clock.active && remaining > 0 {
				p.After(min(interval, remaining))
			}
		}
		track := ui.Rect{X: r.X, Y: r.Y, W: max(0, r.W), H: r.H}
		p.Fill(track, trackColor, 0)
		fill := track
		fill.W *= max(0, min(1, float32(remaining)/float32(life)))
		if rtl {
			fill.X += track.W - fill.W
		}
		p.Fill(fill, fillColor, 0)
	})
}
