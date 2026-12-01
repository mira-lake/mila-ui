package notificationcenter

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderRow(c *ui.Context, s *State, r *rowState, item Item, o Options, l Labels, tok *theme.Tokens) bool {
	moving := false
	tone := itemTone(&tok.Status, item.Tone)

	if r.root == (ui.Handle{}) {
		r.root = s.rowPool.Take()
	}
	root := ui.Column(c).Bind(&r.root).Role(ui.RoleGroup).Label(item.Title).
		FillWidth().MinWidth(0).Padding(10, 12).Gap(0).Radius(tok.Radius.Card).
		Border(1, ui.Transparent)

	transition := ui.ElementTransition{
		Position:     true,
		Duration:     theme.DurationNormal,
		Enter:        &ui.Motion{Y: 4, Opacity: 0},
		Exit:         &ui.Motion{Opacity: 0},
		ExitDuration: 100 * time.Millisecond,
	}
	if motion.Reduced(c, o.ReduceMotion) || s.detailChanging {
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
			tok.ApplyPanel(root)
		case showActions:
			root.Background(tok.Surface.Hover).BorderColor(tok.Border.Hairline)
		}

		var b ui.Element
		c.Key("header")
		ui.Row(c).FillWidth().MinWidth(0).Children(func() {
			c.Key("disclosure")
			b = button.StyleFace(c, ui.ButtonBase(c), button.Style{Variant: button.Quiet, ReduceMotion: o.ReduceMotion}).
				FillWidth().MinWidth(0).MinHeight(38).Padding(0).Gap(12).AlignItems(ui.Center).
				Label(item.Title).Background(ui.Transparent).BorderWidth(0).Expanded(r.expanded)
			if item.Read {
				b.Description(l.MarkUnread)
			} else {
				b.Description(l.Unread)
			}
			id, expand := item.ID, !r.expanded
			b.OnClick(func() {
				if !s.Open || s.visibleItem(id) == nil {
					return
				}
				row := s.rows[id]
				if row.expanded == expand {
					return
				}
				row.expanded = expand
				s.detailChanging = true
				s.revealID = ""
				s.revealFinal = false
				if expand {
					s.revealID = id
				}
			})
			b.Children(func() {
				renderItemWell(c, tok, tone, item)
				ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
					ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
						weight := 400
						titleColor := tok.Text.Secondary
						if !item.Read {
							weight = 600
							titleColor = tok.Text.Primary
						}
						title := ui.Text(c, item.Title).MinWidth(0).Shrink(1).FontSize(tok.Typography.Label).FontWeight(weight).TextColor(titleColor)
						if !r.expanded {
							title.SingleLine()
						}
						if !item.Read {
							ui.Box(c).Size(6, 6).Radius(theme.RadiusPill).Shrink(0).Background(tok.Selection.Mark).AccessHidden(true)
						}
					})
					if item.Preview != "" {
						previewColor := tok.Text.Muted
						if !item.Read {
							previewColor = tok.Text.Secondary
						}
						ui.Text(c, item.Preview).SingleLine().MinWidth(0).FontSize(tok.Typography.Caption).TextColor(previewColor)
					}
				})
				if r.expanded {
					// Keep wrapped multi-line titles clear of the floating action pill.
					ui.Box(c).Size(84, 24).Shrink(0).AccessHidden(true)
				}
				if item.Time != "" {
					ui.Text(c, item.Time).Width(48).Shrink(0).SingleLine().FontSize(tok.Typography.Micro).TextAlign(ui.End).TextColor(tok.Text.Muted)
				}
			})

			// Sibling quick-action pill, never nested inside the disclosure button.
			c.Key("actions")
			endOffset := float32(4)
			if item.Time != "" {
				endOffset = 56
			}
			toolbar := ui.Row(c).Absolute().End(endOffset).TopPercent(50).TranslatePercent(0, -50).
				Gap(2).Padding(2).Radius(tok.Radius.Control).AlignItems(ui.Center).
				DimDisabled(false)
			visible := overlay.ApplyActionReveal(c, root, toolbar, overlay.ActionRevealOptions{IgnoreInputWhenHidden: true, ReduceMotion: true})
			toolbar.Disabled(!visible).AccessHidden(!visible)
			if visible {
				toolbar.Background(tok.Surface.Raised).Border(1, tok.Border.Subtle)
				tok.Shadow.Card.Apply(toolbar)
			}
			toolbar.Children(func() {
				renderRowActions(c, s, toolbar, b, item, o, l, tok)
			})
		})

		target := float32(0)
		if r.expanded {
			target = 1
		}
		var progress float32
		if motion.Reduced(c, o.ReduceMotion) {
			progress = b.Jump("detail-open", target)
		} else {
			progress = b.AnimateTo("detail-open", target, ui.Animation{Duration: theme.DurationNormal})
		}
		moving = progress != target
		if item.Detail != "" && (r.expanded || progress > 0) {
			c.Key("details")
			clip := ui.Column(c).FillWidth().MinWidth(0).ClipY().Shrink(0).
				Disabled(!r.expanded).DimDisabled(false).AccessHidden(!r.expanded)
			var inner ui.Element
			clip.Children(func() {
				inner = ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Padding(8, 0, 2, 0).PaddingStart(44).PaddingEnd(4).Children(func() {
					ui.Column(c).FillWidth().MinWidth(0).Padding(1, 0).PaddingStart(10).
						BorderStartWidth(2).BorderColor(tone.Border).Children(func() {
						ui.Text(c, item.Detail).FontSize(tok.Typography.Caption).LineHeight(1.6).TextColor(tok.Text.Secondary).Selectable()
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

func renderItemWell(c *ui.Context, tok *theme.Tokens, tone theme.Tone, item Item) {
	glyph := item.Icon
	if glyph == nil {
		glyph = icons.Bell()
	}
	well := ui.Box(c).Size(32, 32).Shrink(0).Center().AccessHidden(true)
	if item.Read {
		// Read rows keep the status glyph but use a quieter well.
		well.Background(tok.Surface.Inset).Border(1, tok.Border.Hairline).Radius(tok.Radius.Control)
	} else {
		theme.TokensOf(c).ApplyToneSurface(well, tone, false).Radius(tok.Radius.Control)
	}
	well.Children(func() {
		ui.Icon(c, glyph).Size(16, 16).TextColor(tone.Mark)
	})
}

func renderRowActions(c *ui.Context, s *State, toolbar, disclosure ui.Element, item Item, o Options, l Labels, tok *theme.Tokens) {
	id, wantRead := item.ID, !item.Read
	key, label := "mark-read", l.MarkRead
	if item.Read {
		key, label = "mark-unread", l.MarkUnread
	}
	read := rowIcon(c, tok, key, label, readIcon(item.Read), o.OnIntent == nil, o.ReduceMotion).OnClick(func() {
		if current := s.visibleItem(id); current != nil && current.Read != wantRead {
			o.OnIntent(Intent{IDs: []string{id}, Read: wantRead})
		}
	})
	dismiss := rowIcon(c, tok, "dismiss", l.Dismiss, icons.X(), o.OnIntent == nil, o.ReduceMotion).OnClick(func() {
		if s.visibleItem(id) != nil {
			o.OnIntent(Intent{IDs: []string{id}, Remove: true})
		}
	})
	label = item.Action
	if label == "" {
		label = l.View
	}
	view := rowIcon(c, tok, "view", label, icons.ArrowUpRight(), o.OnAction == nil || item.Action == "", o.ReduceMotion).OnClick(func() {
		if current := s.visibleItem(id); current != nil && current.Action != "" {
			o.OnAction(id)
		}
	})

	if !toolbar.FocusWithin() {
		return
	}
	// The two read directions have separate click targets but share a tab stop.
	// Keep focus there when the old button is replaced during a press or refresh.
	target := read
	switch {
	case dismiss.Focused():
		target = dismiss
	case view.Focused():
		target = view
	}
	if target.IsDisabled() {
		disclosure.Focus()
	} else if !target.Focused() {
		target.Focus(ui.FocusOptions{PreventScroll: true})
	}
}

func rowIcon(c *ui.Context, tok *theme.Tokens, key, label string, glyph *ui.SVG, disabled, reduced bool) ui.Element {
	c.Key(key)
	b := button.IconButton(c, label, glyph, button.Style{
		Variant:      button.Quiet,
		Size:         button.Small,
		Disabled:     disabled,
		ReduceMotion: reduced,
	}).Size(24, 24).Radius(tok.Radius.Control).Padding(0)
	if !b.IsDisabled() && !b.Hovered() && !b.Focused() {
		b.TextColor(tok.Text.Muted)
	}
	return b
}

func itemTone(status *theme.StatusTokens, tone Tone) theme.Tone {
	switch tone {
	case Success:
		return status.Success
	case Warning:
		return status.Warning
	case Danger:
		return status.Danger
	default:
		return status.Neutral
	}
}

func readIcon(read bool) *ui.SVG {
	if read {
		return icons.Mail()
	}
	return icons.Check()
}
