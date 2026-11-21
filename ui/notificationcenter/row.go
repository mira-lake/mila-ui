package notificationcenter

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderRow(c *ui.Context, s *State, r *rowState, item Item, o Options, l Labels) bool {
	moving := false
	dark := c.Theme().Dark
	palette := theme.Colors(dark)

	if r.root == (ui.Handle{}) {
		r.root = s.rowPool.Take()
	}
	root := ui.Column(c).Bind(&r.root).Role(ui.RoleGroup).Label(item.Title).
		FillWidth().MinWidth(0).Padding(10, 12).Gap(0).Radius(10).
		Border(1, ui.Transparent)

	transition := ui.ElementTransition{
		Position:     true,
		Duration:     180 * time.Millisecond,
		Enter:        &ui.Motion{Y: 4, Opacity: 0},
		Exit:         &ui.Motion{Opacity: 0},
		ExitDuration: 100 * time.Millisecond,
	}
	if o.ReduceMotion || c.Preferences().ReduceMotion || s.detailChanging {
		// Keep the transition registered while detail layout moves. Removing it
		// would make the previous transition snapshot appear to leave the tree.
		transition.Duration = -1
		transition.ExitDuration = -1
		transition.Enter = nil
		transition.Exit = nil
	}
	root.Transition(transition)

	root.Children(func() {
		showActions := root.Hovered() || r.root.FocusWithin(c)
		switch {
		case r.expanded:
			fillAlpha := float32(.045)
			if dark {
				fillAlpha = .055
			}
			root.Background(c.Theme().Text.Alpha(fillAlpha)).BorderColor(c.Theme().Border.Alpha(.55))
		case showActions:
			root.Background(c.Theme().Text.Alpha(.03)).BorderColor(c.Theme().Border.Alpha(.35))
		}

		var b ui.Element
		c.Key("header")
		ui.Row(c).FillWidth().MinWidth(0).Children(func() {
			c.Key("disclosure")
			b = button.StyleFace(c, ui.ButtonBase(c), button.ButtonStyle{Variant: button.Quiet, ReduceMotion: o.ReduceMotion}).
				FillWidth().MinWidth(0).MinHeight(38).Padding(0).Gap(12).AlignItems(ui.Center).
				Label(item.Title).Background(ui.Transparent).BorderWidth(0).Expanded(r.expanded)
			if item.Read {
				b.Description(l.MarkUnread)
			} else {
				b.Description(l.Unread)
			}
			b.OnClick(func() {
				r.expanded = !r.expanded
				s.detailChanging = true
				s.revealID = ""
				s.revealFinal = false
				if r.expanded {
					s.revealID = item.ID
				}
			})
			b.Children(func() {
				renderItemWell(c, palette, item)
				ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
					ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
						weight := 400
						titleColor := palette.Secondary
						if !item.Read {
							weight = 600
							titleColor = c.Theme().Text
						}
						title := ui.Text(c, item.Title).MinWidth(0).Shrink(1).FontSize(13).FontWeight(weight).TextColor(titleColor)
						if !r.expanded {
							title.SingleLine()
						}
						if !item.Read {
							ui.Box(c).Size(6, 6).Radius(3).Shrink(0).Background(c.Theme().Accent).AccessHidden(true)
						}
					})
					if item.Preview != "" {
						previewColor := c.Theme().TextMuted
						if !item.Read {
							previewColor = palette.Secondary
						}
						ui.Text(c, item.Preview).SingleLine().MinWidth(0).FontSize(12).TextColor(previewColor)
					}
				})
				if r.expanded {
					// Keep wrapped multi-line titles clear of the floating action pill.
					ui.Box(c).Size(84, 24).Shrink(0).AccessHidden(true)
				}
				if item.Time != "" {
					ui.Text(c, item.Time).Width(48).Shrink(0).SingleLine().FontSize(11).TextAlign(ui.End).TextColor(c.Theme().TextMuted)
				}
			})

			// Sibling quick-action pill, never nested inside the disclosure button.
			c.Key("actions")
			rightOffset := float32(4)
			if item.Time != "" {
				rightOffset = 56
			}
			toolbar := ui.Row(c).Absolute().Right(rightOffset).TopPercent(50).TranslatePercent(0, -50).
				Gap(2).Padding(2).Radius(7).AlignItems(ui.Center).
				Disabled(!showActions).DimDisabled(false).AccessHidden(!showActions)
			if showActions {
				pillBg := c.Theme().Background
				shadowAlpha := float32(.08)
				if dark {
					pillBg = c.Theme().Surface
					shadowAlpha = .28
				}
				toolbar.Background(pillBg).Border(1, c.Theme().Border.Alpha(.75)).
					Shadow(0, 2, 6, 0, ui.RGBA(0, 0, 0, shadowAlpha))
			} else {
				toolbar.Opacity(0)
			}
			toolbar.Children(func() {
				label := l.MarkRead
				if item.Read {
					label = l.MarkUnread
				}
				readLostFocus := rowIcon(c, "read", label, readIcon(item.Read), o.OnIntent == nil, o.ReduceMotion, func() {
					o.OnIntent(Intent{IDs: []string{item.ID}, Read: !item.Read})
				})
				dismissLostFocus := rowIcon(c, "dismiss", l.Dismiss, icons.X(), o.OnIntent == nil, o.ReduceMotion, func() {
					o.OnIntent(Intent{IDs: []string{item.ID}, Remove: true})
				})
				label = item.Action
				if label == "" {
					label = l.View
				}
				viewLostFocus := rowIcon(c, "view", label, icons.ArrowUpRight(), o.OnAction == nil || item.Action == "", o.ReduceMotion, func() {
					o.OnAction(item.ID)
				})
				if readLostFocus || dismissLostFocus || viewLostFocus {
					b.Focus()
				}
			})
		})

		target := float32(0)
		if r.expanded {
			target = 1
		}
		var progress float32
		if o.ReduceMotion || c.Preferences().ReduceMotion {
			progress = b.Jump("detail-open", target)
		} else {
			progress = b.AnimateTo("detail-open", target, ui.Animation{Duration: 180 * time.Millisecond})
		}
		moving = progress != target
		if item.Detail != "" && (r.expanded || progress > 0) {
			c.Key("details")
			clip := ui.Column(c).FillWidth().MinWidth(0).ClipY().Shrink(0).
				Disabled(!r.expanded).DimDisabled(false).AccessHidden(!r.expanded)
			var inner ui.Element
			clip.Children(func() {
				railColor := itemInk(c, palette, item.Tone, false).Alpha(.35)
				inner = ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Padding(8, 4, 2, 44).Children(func() {
					ui.Column(c).FillWidth().MinWidth(0).Padding(1, 0, 1, 10).
						BorderWidth(0, 0, 0, 2).BorderColor(railColor).Children(func() {
						ui.Text(c, item.Detail).FontSize(12).LineHeight(1.6).TextColor(palette.Secondary).Selectable()
					})
				})
			})
			if progress < 1 {
				clip.Height(progress * inner.Bounds().H)
			}
			inner.Opacity(max(0, min(1, progress*1.5)))
		}
	})
	if s.revealID == item.ID && r.expanded {
		revealExpanded(c, s, r, moving)
	}
	return moving
}

func renderItemWell(c *ui.Context, palette theme.Palette, item Item) {
	glyph := item.Icon
	if glyph == nil {
		glyph = icons.Bell()
	}
	ink := itemInk(c, palette, item.Tone, item.Read)
	well := ui.Box(c).Size(32, 32).Radius(8).Shrink(0).Center().AccessHidden(true)
	switch item.Tone {
	case Success, Warning, Danger:
		alpha := float32(.12)
		borderAlpha := float32(.22)
		if item.Read {
			alpha = .07
			borderAlpha = .14
		}
		base := itemInk(c, palette, item.Tone, false)
		well.Background(base.Alpha(alpha)).Border(1, base.Alpha(borderAlpha))
	default:
		if item.Read {
			well.Background(c.Theme().Text.Alpha(.03)).Border(1, c.Theme().Border.Alpha(.3))
		} else {
			well.Background(c.Theme().Surface).Border(1, c.Theme().Border.Alpha(.55))
		}
	}
	well.Children(func() {
		ui.Icon(c, glyph).Size(16, 16).TextColor(ink)
	})
}

// rowIcon reports whether an action that owned focus is now disabled.
func rowIcon(c *ui.Context, key, label string, glyph *ui.SVG, disabled, reduced bool, fn func()) bool {
	c.Key(key)
	b := button.IconButton(c, label, glyph, button.ButtonStyle{
		Variant:      button.Quiet,
		Size:         button.Small,
		Disabled:     disabled,
		ReduceMotion: reduced,
	}).Size(24, 24).Radius(5).Padding(0).OnClick(fn)
	focused := b.Focused()
	if !b.Hovered() && !focused {
		b.TextColor(c.Theme().TextMuted)
	}
	return disabled && focused
}

func itemInk(c *ui.Context, palette theme.Palette, tone Tone, read bool) ui.Color {
	var color ui.Color
	switch tone {
	case Success:
		color = c.Theme().Success
	case Warning:
		color = c.Theme().Warning
	case Danger:
		color = c.Theme().Danger
	default:
		if read {
			return c.Theme().TextMuted
		}
		return palette.Secondary
	}
	if read {
		return color.Alpha(.78)
	}
	return color
}

func readIcon(read bool) *ui.SVG {
	if read {
		return icons.Mail()
	}
	return icons.Check()
}
