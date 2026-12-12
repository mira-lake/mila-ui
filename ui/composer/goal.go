package composer

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// GoalStatus reports the host-owned lifecycle state of a long-running /goal
// task. GoalInactive is the zero value and hides the trigger completely so
// starting a goal remains driven by the standard /goal command.
type GoalStatus uint8

const (
	// GoalInactive means no goal is currently active; GoalPopover renders nothing.
	GoalInactive GoalStatus = iota
	// GoalActive means the host is actively pursuing the goal.
	GoalActive
	// GoalPaused means automatic goal continuation is paused and can be resumed.
	GoalPaused
	// GoalCompleted means the host marked the goal as achieved.
	GoalCompleted
	// GoalStopped means the goal ended before completion or was canceled.
	GoalStopped
)

// GoalState retains presentation state for one mounted GoalPopover instance.
// Retain one GoalState per window/session.
type GoalState struct {
	open    *ui.Signal[bool]
	Open    bool
	trigger ui.Element
}

// Close dismisses the goal control popover.
func (s *GoalState) Close() {
	if s == nil {
		return
	}
	s.Open = false
	if s.open != nil {
		s.open.Set(false)
	}
}

// GoalOptions configures GoalPopover. All status, metrics, and execution
// transitions stay host-owned; GoalPopover only presents the active goal and
// emits pause, resume, cancel, or clear intents. BudgetRatio is a fraction in [0, 1].
type GoalOptions struct {
	// OptionsFunc supplies the current host settings. StateFunc selects the active owner.
	OptionsFunc      func() GoalOptions
	StateFunc        func() *GoalState
	Status           GoalStatus
	ShowWhenInactive bool
	Title            string
	Summary          string
	Elapsed          string
	Rounds           string
	Usage            string
	BudgetRatio      float64
	ReduceMotion     bool
	OnPause          func()
	OnResume         func()
	OnCancel         func()
	OnClear          func()
}

// GoalPopover renders a calm, non-spinning status pill and upward control
// popover for an active, paused, completed, or stopped /goal run. When state is
// nil or o.Status is GoalInactive with ShowWhenInactive false, GoalPopover
// collapses Open and hides the trigger.
func GoalPopover(state *GoalState, o GoalOptions) ui.Element {
	host := ui.Column().Style(style.MinWidth(0))
	gate := observeAvailability(host)
	owner := func() *GoalState {
		if o.StateFunc != nil {
			return o.StateFunc()
		}
		return state
	}
	host.Children(func() {
		mount := func(st *GoalState) {
			if st == nil {
				return
			}
			st.open = popupFlag(&st.Open)
			open := st.open
			ui.OnCleanup(func() {
				if st.open == open {
					st.open = nil
					st.Close()
					st.trigger = ui.Element{}
				}
			})
			cfg := ui.NewMemo(func() *GoalOptions {
				v := o
				if o.OptionsFunc != nil {
					v = o.OptionsFunc()
				}
				return &v
			})
			ui.Watch(func() bool {
				return gate.unavailable() || cfg.Get().Status == GoalInactive
			}, func(off, _ bool) {
				if off {
					st.Close()
				}
			})
			c := ui.Current()
			type layout struct {
				status                                      GoalStatus
				show, reduced, pause, resume, cancel, clear bool
				width                                       float32
				locale                                      string
			}
			mount.Keyed(func() layout {
				v := cfg.Get()
				return layout{v.Status, v.ShowWhenInactive, v.ReduceMotion, v.OnPause != nil, v.OnResume != nil, v.OnCancel != nil, v.OnClear != nil, c.Size().Get().Width, c.Locale()}
			}, func(key layout) {
				if key.status == GoalInactive && !key.show {
					return
				}
				renderGoal(st, cfg, key.width, func() bool {
					return st.open == open && owner() == st && cfg.Peek().Status == key.status && !gate.blocked()
				})
			})
		}
		if o.StateFunc == nil {
			mount(state)
		} else {
			ui.DynamicOn(owner, mount)
		}
	})
	return host
}

// Refresh publishes a direct change to Open.
func (s *GoalState) Refresh() {
	if s != nil && s.open != nil {
		s.open.Set(s.Open)
	}
}

func renderGoal(state *GoalState, cfg *ui.Memo[*GoalOptions], w float32, enabled func() bool) {
	c := ui.Current()
	o := cfg.Peek()
	goalLabel := i18n.Text("composerGoalLabel", nil)
	statusText := goalStatusLabel(o.Status)
	tokens := theme.TokensOf()
	tone := func() theme.Tone { return goalStatusTone(*tokens.Get(), o.Status) }
	accentCol := func() style.Color { return tone().Text }
	title := func() string { return strings.TrimSpace(cfg.Get().Title) }
	desc := func() string {
		v := title()
		if v == "" {
			return statusText
		}
		if statusText == "" {
			return v
		}
		return statusText + " · " + v
	}
	tooltip := func() string {
		if text := desc(); text != "" {
			return goalLabel + " · " + text
		}
		return goalLabel
	}

	trigger := button.IconButton(goalLabel, icons.Goal(), button.Style{
		Variant:      button.Quiet,
		Size:         button.Compact,
		ReduceMotion: o.ReduceMotion,
	}).Ref(&state.trigger).Style(style.Size(24, 24)).Style(style.MinHeight(24)).Style(style.Padding(0)).
		Label(goalLabel).Description(desc).Tooltip(tooltip).Disabled(c.WindowHidden().Get)

	if o.Status != GoalInactive {
		trigger.HasPopup(ui.PopupDialog).Expanded(state.open)
	}

	trigger.Style(style.Dynamic(func() style.Attr {
		tok := tokens.Get()
		var face style.Attr
		ink := tok.Text.Muted
		switch o.Status {
		case GoalActive:
			face = tok.ToneInteractiveStyle(tone(), false)
			ink = accentCol()
		case GoalCompleted:
			ink = accentCol()
		case GoalPaused:
			bg, edge := tok.Surface.Subtle, tok.Border.Control
			if state.open.Get() {
				bg, edge = tok.Surface.Hover, tok.Border.Strong
			}
			face = style.Of(style.BorderWidth(1), style.BorderColor(edge), style.Background(bg),
				style.Hover(style.Background(tok.RestingSurface(tok.Surface.Hover)), style.BorderColor(tok.Border.Strong)))
		}
		return style.Of(face, oledControlStyle(tok, o.Status != GoalInactive, state.open.Get()), style.TextColor(ink))
	}))
	bindOLEDFocus(tokens, trigger)

	if o.Status == GoalInactive {
		return
	}

	trigger.OnClick(func() {
		if enabled() {
			state.open.Set(!state.open.Peek())
		}
	})
	available := overlay.WatchAnchor(trigger, state.open, state.Close)
	guard := func() bool { return enabled() && available() }
	if available == nil {
		trigger.Expanded(false)
		return
	}

	panelWidth := min(float32(344), max(float32(220), w-24))

	surface.PopoverWith(trigger, state.open, surface.PopoverOptions{Label: goalLabel, Role: ui.RoleDialog,
		Placement: surface.PlacementAboveEnd,
		Width:     panelWidth,
		MaxHeight: 380,
		NoPadding: true,
	}, func() {
		root := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(0)).
			Focusable().TabStop(false).FocusRing(false).AutoFocus()
		root.OnShortcut(0, ui.KeyEscape, func() {
			if guard() {
				state.Close()
				state.trigger.Focus()
			}
		})
		root.Children(func() {
			// Header: icon + Goal + status pill + close
			ui.Row().
				Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Padding(10, 14),
					style.Gap(8), style.Align(style.Center), style.BorderColor(func() style.Color { return tokens.Get().Border.Subtle }), style.BorderWidth(0, 0, 1, 0)).
				Children(func() {
					ui.Icon(icons.Goal()).Style(style.Width(14), style.Height(14), style.TextColor(accentCol), style.NoShrink(true)).AccessHidden(true)
					ui.Text(goalLabel).Style(style.FontSize(func() float32 { return tokens.Get().Typography.Body }), style.FontWeight(600), style.SingleLine(true), style.NoShrink(true))
					tag.Tag(statusText, tag.Options{
						Tone: tag.TagNeutral, Size: tag.TagMicro, Pill: true,
						ColorFunc: func() style.Color { return tagMark(tokens.Get(), tone()) },
					}).Style(style.Height(20), style.Padding(0, 7), style.BorderWidth(1), style.Dynamic(func() style.Attr {
						t := tone()
						return style.Of(style.Background(t.Surface), style.BorderColor(t.Border))
					}))
					ui.Spacer().Style(style.MinWidth(4))

					button.IconButton(i18n.Text("composerGoalClose", nil), icons.X(), button.Style{
						Variant:      button.Quiet,
						Size:         button.Small,
						ReduceMotion: o.ReduceMotion,
					}).Style(style.Size(24, 24)).OnClick(func() {
						if !guard() {
							return
						}
						state.Close()
						state.trigger.Focus()
					})
				})

			// Body: goal text + optional summary + optional metrics & budget bar
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(12, 14), style.Gap(10)).Children(func() {
				ui.Show(func() bool { return title() != "" }, func() {
					ui.Text(title).Style(style.FontSize(func() float32 { return tokens.Get().Typography.Body }), style.FontWeight(500), style.TextColor(func() style.Color { return tokens.Get().Text.Primary })).Selectable()
				})
				summary := func() string { return strings.TrimSpace(cfg.Get().Summary) }
				ui.Show(func() bool { return summary() != "" }, func() {
					ui.Text(summary).Style(style.Dynamic(func() style.Attr { return captionMuted(tokens.Get()) })).Selectable()
				})
				metrics := func() bool { v := cfg.Get(); return v.Elapsed != "" || v.Rounds != "" || v.Usage != "" }
				ui.Show(metrics, func() {
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(12)).Children(func() {
						renderGoalMetric(tokens, i18n.Text("composerGoalMetricElapsed", nil), func() string { return cfg.Get().Elapsed })
						renderGoalMetric(tokens, i18n.Text("composerGoalMetricRounds", nil), func() string { return cfg.Get().Rounds })
						renderGoalMetric(tokens, i18n.Text("composerGoalMetricUsage", nil), func() string { return cfg.Get().Usage })
					})
				})
				ui.Show(func() bool { return cfg.Get().BudgetRatio > 0 }, func() {
					ratio := func() float32 { return float32(math.Max(0, math.Min(1, cfg.Get().BudgetRatio))) }
					color := func() style.Color {
						tok := tokens.Get()
						if ratio() >= .85 {
							return tok.Status.Danger.Mark
						}
						if ratio() >= .65 {
							return tok.Status.Warning.Mark
						}
						return tok.Status.Info.Mark
					}
					ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
						ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
							ui.Text(i18n.Text("composerGoalBudgetLabel", nil)).Style(style.Dynamic(func() style.Attr { return captionMuted(tokens.Get()) }), style.SingleLine(true))
							ui.Text(func() string { return fmt.Sprintf("%.0f%%", ratio()*100) }).
								Style(style.Dynamic(func() style.Attr { return captionMuted(tokens.Get()) }), style.FontWeight(500), style.FontFeatures("tnum"), style.SingleLine(true))
						})
						ui.Box().Style(style.Width(style.Fill), style.Height(4), style.Dynamic(func() style.Attr {
							tok := tokens.Get()
							return style.Of(style.Radius(tok.Radius.Micro), style.Background(tok.Border.Subtle))
						})).Children(func() {
							ui.Box().Style(style.Dynamic(func() style.Attr { return style.Width(style.Percent(ratio() * 100)) }), style.Height(4), style.Dynamic(func() style.Attr { return style.Radius(tokens.Get().Radius.Micro) }), style.Background(color))
						})
					})
				})
			})

			// Footer actions: Pause/Resume + Cancel or Clear
			hasActions := (o.Status == GoalActive && (o.OnPause != nil || o.OnCancel != nil)) ||
				(o.Status == GoalPaused && (o.OnResume != nil || o.OnCancel != nil)) ||
				((o.Status == GoalCompleted || o.Status == GoalStopped) && o.OnClear != nil)
			if hasActions {
				ui.Row().
					Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(8, 14, 10, 14), style.Gap(8),
						style.Align(style.Center), style.Justify(style.End), style.BorderColor(func() style.Color { return tokens.Get().Border.Subtle }), style.BorderWidth(1, 0, 0, 0)).
					Children(func() {
						switch o.Status {
						case GoalActive:
							if o.OnPause != nil {
								button.Button(i18n.Text("composerGoalPause", nil), button.Options{
									Icon: icons.Pause(),
									Style: button.Style{
										Variant:      button.Neutral,
										Size:         button.Small,
										ReduceMotion: o.ReduceMotion,
									},
								}).OnClick(func() {
									if !guard() {
										return
									}
									if fn := cfg.Peek().OnPause; fn != nil {
										fn()
									}
								})
							}
							if o.OnCancel != nil {
								button.Button(i18n.Text("composerGoalCancel", nil), button.Options{
									Icon: icons.Square(),
									Style: button.Style{
										Variant:      button.Danger,
										Size:         button.Small,
										ReduceMotion: o.ReduceMotion,
									},
								}).OnClick(func() {
									if !guard() {
										return
									}
									state.Close()
									if fn := cfg.Peek().OnCancel; fn != nil {
										fn()
									}
								})
							}
						case GoalPaused:
							if o.OnResume != nil {
								button.Button(i18n.Text("composerGoalResume", nil), button.Options{
									Icon: icons.Play(),
									Style: button.Style{
										Variant:      button.Primary,
										Size:         button.Small,
										ReduceMotion: o.ReduceMotion,
									},
								}).OnClick(func() {
									if !guard() {
										return
									}
									if fn := cfg.Peek().OnResume; fn != nil {
										fn()
									}
								})
							}
							if o.OnCancel != nil {
								button.Button(i18n.Text("composerGoalCancel", nil), button.Options{
									Icon: icons.Square(),
									Style: button.Style{
										Variant:      button.Danger,
										Size:         button.Small,
										ReduceMotion: o.ReduceMotion,
									},
								}).OnClick(func() {
									if !guard() {
										return
									}
									state.Close()
									if fn := cfg.Peek().OnCancel; fn != nil {
										fn()
									}
								})
							}
						case GoalCompleted, GoalStopped:
							if o.OnClear != nil {
								button.Button(i18n.Text("composerGoalClear", nil), button.Options{
									Style: button.Style{
										Variant:      button.Quiet,
										Size:         button.Small,
										ReduceMotion: o.ReduceMotion,
									},
								}).OnClick(func() {
									if !guard() {
										return
									}
									state.Close()
									if fn := cfg.Peek().OnClear; fn != nil {
										fn()
									}
								})
							}
						}
					})
			}
		})
	})
}

func renderGoalMetric(tokens ui.Reader[*theme.Tokens], label string, value func() string) {
	ui.Show(func() bool { return value() != "" }, func() {
		ui.Column().Style(style.Gap(2), style.NoShrink(true)).Children(func() {
			ui.Text(label).Style(style.Dynamic(func() style.Attr { return microMuted(tokens.Get()) }), style.SingleLine(true))
			ui.Text(value).Style(style.FontSize(func() float32 { return tokens.Get().Typography.Caption }), style.FontWeight(500), style.FontFeatures("tnum"), style.TextColor(func() style.Color { return tokens.Get().Text.Primary }), style.SingleLine(true))
		})
	})
}

func goalStatusLabel(st GoalStatus) string {
	switch st {
	case GoalActive:
		return i18n.Text("composerGoalStatusActive", nil)
	case GoalPaused:
		return i18n.Text("composerGoalStatusPaused", nil)
	case GoalCompleted:
		return i18n.Text("composerGoalStatusCompleted", nil)
	case GoalStopped:
		return i18n.Text("composerGoalStatusStopped", nil)
	default:
		return ""
	}
}

func goalStatusTone(tok theme.Tokens, st GoalStatus) theme.Tone {
	switch st {
	case GoalActive:
		return tok.Status.Info
	case GoalCompleted:
		return tok.Status.Success
	default:
		return tok.Status.Neutral
	}
}
