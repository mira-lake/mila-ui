package messagenav

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	waveFollow  = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: .08, Precision: .04}}
	waveRest    = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0, Precision: .04}}
	thickFollow = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: .05, Precision: .01}}
	thickRest   = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0, Precision: .01}}
	alphaFollow = ui.Animation{Spring: ui.SpringOptions{Duration: 180 * time.Millisecond, Bounce: 0, Precision: .005}}
	alphaRest   = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0, Precision: .005}}
	pressAnim   = ui.Animation{Duration: 60 * time.Millisecond, Ease: ui.EaseOut}
	inkAnim     = ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut, Oklab: true}
	previewAnim = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: .04, Precision: .1}}
)

const (
	previewOpenDelay  = 70 * time.Millisecond
	previewWarmWindow = 350 * time.Millisecond
	previewExitTime   = 100 * time.Millisecond
	waveSigma2        = 2.2
)

func railDimensions(c *ui.Context) (width, pitch, inset float32) {
	if c.Preferences().Pointer == ui.PointerCoarse {
		return 44, 44, 14
	}
	return 36, 12, 8
}

// Rail renders a windowed column of quiet turn ticks and longer chapter marks.
// Hover extends nearby ticks right from a fixed left edge without moving their
// hit areas. Native list keys inspect and navigate; Enter repeats a jump.
// Previews contain supplied text.
func Rail(c *ui.Context, s *State, entries []Entry, o Options) ui.Element {
	return rail(c, s, entries, o, false, nil)
}

func rail(c *ui.Context, s *State, entries []Entry, o Options, suppressPreview bool, dismiss func()) ui.Element {
	s.inspect(entries, o.ActiveID)
	height := o.Height
	if height <= 0 {
		height = 320
	}
	railWidth, pitch, inset := railDimensions(c)
	height = min(height, max(pitch, float32(len(entries))*pitch))
	t := c.Theme()
	chapterInk := theme.EmphasisColor(c, ui.Color{})
	prefs := c.Preferences()
	reduced := o.ReducedMotion || prefs.ReduceMotion
	hidden := c.WindowHidden()
	if hidden {
		s.resetPreview()
	}
	canHover := prefs.AnyHover() && !hidden
	quiet := *t
	quiet.Accent, quiet.InactiveAccent = ui.Transparent, ui.Transparent
	quiet.Background = ui.Transparent
	quiet.SurfaceHover, quiet.SurfacePressed = ui.Transparent, ui.Transparent
	root := ui.Themed(c, &quiet).Column().Background(ui.Transparent).Width(railWidth).Height(height).Role(ui.RoleNavigation).Label(o.Label)
	var hoveredEntry, kbEntry Entry
	var hoveredAnchor, kbAnchor ui.Element
	var over, keyboardActive bool
	root.Children(func() {
		list := ui.List(c.Key("ticks"), &s.list, len(entries)).Background(ui.Transparent).Fill().MinHeight(0).ItemKey(func(i int) any { return entries[i].ID }).Label(o.Label)
		choose := func() {
			if s.cursor >= 0 && s.cursor < len(entries) {
				s.inspected = entries[s.cursor].ID
				if o.OnNavigate != nil {
					o.OnNavigate(s.inspected)
				}
			}
		}
		list.OnChange(func() { s.preview = true; choose() }).OnSubmit(choose).OnShortcut(0, ui.KeyEscape, func() {
			s.preview = false
			if hoveredEntry.ID != "" {
				s.dismissedHover = hoveredEntry.ID
			} else if s.hoveredID != "" {
				s.dismissedHover = s.hoveredID
			}
			if dismiss != nil {
				dismiss()
			}
		})
		if canHover {
			_, _, over = list.PointerPosition()
		}
		if !over {
			s.dismissedHover = ""
		}
		list.Rows(func(row ui.ListRow) {
			keyboard := s.preview && row.ListFocused()
			if keyboard {
				keyboardActive = true
			}
			entry := entries[row.Index]
			b := ui.ButtonBase(row.Context.Key(entry.ID)).FillWidth().Height(pitch).TabStop(false).KeepFocus().Label(entry.Label).Description(entry.Meta + " · " + entry.Detail)
			current := entry.ID == o.ActiveID
			pending := entry.ID == o.PendingID && o.PendingID != ""
			if current {
				b.Current(ui.CurrentLocation)
			}
			b.Busy(pending)
			b.OnClick(func() {
				s.preview = false
				s.dismissedHover = entry.ID
				s.cursor = row.Index
				choose()
				s.list.Focus(c)
			})
			var y float32
			if over {
				var hovered bool
				_, y, hovered = b.PointerPosition()
				if hovered {
					hoveredEntry, hoveredAnchor = entry, b
					if entry.ID != s.dismissedHover {
						s.dismissedHover = ""
					}
				}
			}
			if keyboard && row.Selected() {
				kbEntry = entry
				kbAnchor = b
			}

			distance := math.Abs(float64((y - pitch/2) / pitch))
			activeWave := over
			if keyboard {
				distance = math.Abs(float64(row.Index - s.cursor))
				activeWave = true
			}
			influence := float32(0)
			if activeWave && !reduced {
				influence = float32(math.Exp(-distance * distance / waveSigma2))
			}

			baseInk := t.Text
			restAlpha, peakAlpha := float32(.24), float32(.92)
			baseW, peakW := float32(9), float32(26)
			baseH, peakH := float32(2), float32(2.8)
			if entry.Kind == Chapter {
				baseInk = chapterInk
				restAlpha, peakAlpha = .62, 1
				baseW, peakW = 13, 27
				baseH, peakH = 2, 3
			}
			if current {
				baseW, peakW = 16, 27
				baseH, peakH = 2.4, 3
				if entry.Kind == Chapter {
					baseInk = chapterInk
					baseW = 17
					baseH = 2.5
					restAlpha, peakAlpha = 1, 1
				} else {
					baseInk = t.Text
					restAlpha, peakAlpha = .90, 1
				}
			}
			if pending {
				baseInk = chapterInk
				baseW, peakW = 17, 27
				baseH, peakH = 2.5, 3
				restAlpha, peakAlpha = .95, 1
			}

			targetW := baseW + (peakW-baseW)*influence
			targetH := baseH + (peakH-baseH)*influence*influence
			glow := float32(math.Pow(float64(influence), 1.35))
			if reduced && activeWave && distance < .55 {
				glow = 1
			}
			targetAlpha := restAlpha + (peakAlpha-restAlpha)*glow

			var w, h float32
			var ink ui.Color
			if reduced {
				w = b.Jump("wave-w", baseW)
				h = b.Jump("wave-h", baseH)
				alpha := b.Jump("wave-a", targetAlpha)
				ink = baseInk.Alpha(alpha)
			} else {
				wAnim, hAnim, aAnim := waveRest, thickRest, alphaRest
				if activeWave {
					wAnim, hAnim, aAnim = waveFollow, thickFollow, alphaFollow
				}
				if b.Pressed() {
					targetW *= .92
					wAnim = pressAnim
				}
				w = b.AnimateTo("wave-w", targetW, wAnim)
				h = b.AnimateTo("wave-h", targetH, hAnim)
				alpha := b.AnimateTo("wave-a", targetAlpha, aAnim)
				hue := b.AnimateColor("wave-hue", baseInk, inkAnim)
				ink = hue.Alpha(max(float32(0), min(float32(1), alpha)))
			}

			b.Draw(func(p *ui.Painter, r ui.Rect) {
				maxW := min(float32(28), max(baseW, r.W-inset-1))
				drawW := min(maxW, max(float32(4), w))
				p.Fill(ui.Rect{X: r.X + inset, Y: r.Y + (r.H-h)/2, W: drawW, H: h}, ink, h/2)
			})
		})
	})
	if hidden {
		return root
	}
	if s.hoveredID != hoveredEntry.ID {
		s.hoverSince = time.Time{}
	}
	s.hoveredID = hoveredEntry.ID
	now := c.Now()
	key := railPreviewKey(root.ID())
	if suppressPreview {
		if s.previewShowing {
			s.previewShowing = false
			s.lastPreviewAt = now
		}
		if !s.lastPreviewAt.IsZero() && now.Sub(s.lastPreviewAt) <= previewExitTime {
			// Retire any native exit copy immediately when the directory opens.
			ui.Overlay(c, func() {
				ui.Column(c.Key(key)).Absolute().Hidden(true).Transition(ui.ElementTransition{})
			})
		}
		s.hoverSince = time.Time{}
		return root
	}
	var previewAnchor ui.Element
	var previewEntry Entry
	switch {
	case keyboardActive && kbAnchor.Valid():
		previewAnchor, previewEntry = kbAnchor, kbEntry
	case !keyboardActive && hoveredAnchor.Valid() && hoveredEntry.ID != s.dismissedHover:
		warm := s.previewShowing || (!s.lastPreviewAt.IsZero() && now.Sub(s.lastPreviewAt) <= previewWarmWindow)
		if s.hoverSince.IsZero() {
			s.hoverSince = now
		}
		if wait := previewOpenDelay - now.Sub(s.hoverSince); !warm && wait > 0 {
			c.After(wait)
		} else {
			previewAnchor, previewEntry = hoveredAnchor, hoveredEntry
		}
	}
	if previewAnchor.Valid() {
		s.previewShowing = true
		s.lastPreviewAt = now
		if railPreview(c, key, previewAnchor, previewEntry, o.ActiveID, reduced) {
			s.preview = false
			s.dismissedHover = hoveredEntry.ID
		}
	} else if s.previewShowing {
		s.previewShowing = false
		s.lastPreviewAt = now
	}
	return root
}

type railPreviewKey uint64

func railPreview(c *ui.Context, key railPreviewKey, anchor ui.Element, entry Entry, activeID string, reduced bool) (dismissed bool) {
	const edge, gap = 12, 8
	ui.Overlay(c, func() {
		tip := ui.Column(c.Key(key)).Absolute().IgnoreInput(true).Role(ui.RoleTooltip)
		w, h := c.Size()
		bounds := anchor.Bounds()
		width := min(288, max(80, w-80))
		side := max(bounds.X, w-bounds.X-bounds.W) - edge - gap
		if side >= 80 || width <= side {
			tip.AttachTo(anchor, ui.AnchorEnd, ui.AnchorStart).MarginStart(gap)
			width = min(width, side)
		} else {
			tip.AttachTo(anchor, ui.AnchorStart, ui.AnchorStart)
			width = min(width, max(1, w-2*edge))
		}
		tip.AttachEdgeMargin(edge).AttachedOrigin().Width(width).MaxHeight(max(1, h-2*edge)).
			Padding(10, 13).Gap(5).Clip()
		styleFloatingCard(c, tip, true)
		transition := ui.ElementTransition{
			Position:     true,
			Animation:    &previewAnim,
			ExitDuration: previewExitTime,
			ExitEase:     ui.EaseIn,
			Enter:        &ui.Motion{Opacity: 0, X: -6, Scale: .965, Flip: true},
			Exit:         &ui.Motion{Opacity: 0, X: -4, Scale: .985, Flip: true},
		}
		if reduced {
			transition = ui.ElementTransition{Duration: -1, ExitDuration: -1}
		} else if height := tip.LayoutBounds().H; height > 0 {
			// Anchored layout restores the final attachment after native position
			// transitions. Move the card in the paint pose, around that attachment.
			y := max(edge, min(bounds.Y+(bounds.H-height)/2, h-height-edge))
			tip.Top(-y).AnimatePose(ui.Pose{Y: y}, previewAnim)
		}
		tip.Transition(transition)
		t := c.Theme()
		tip.Children(func() {
			if entry.Meta != "" {
				ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
					metaColor := t.TextMuted
					metaWeight := 400
					if entry.Kind == Chapter {
						metaColor = theme.EmphasisColor(c, ui.Color{})
						ui.Box(c).Size(5, 5).Radius(1.5).Background(metaColor).Shrink(0)
						metaWeight = 500
					} else if entry.ID == activeID {
						ui.Box(c).Size(4, 4).Radius(2).Background(t.Text.Alpha(.72)).Shrink(0)
					}
					ui.Text(c, entry.Meta).FontSize(11).FontWeight(metaWeight).TextColor(metaColor).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
				})
			}
			ui.Text(c, entry.Label).FontSize(13).FontWeight(600).LineHeight(1.38).TextColor(t.Text).FillWidth().MinWidth(0).MaxLines(3).Ellipsis("…")
			if entry.Detail != "" {
				ui.Text(c, entry.Detail).FontSize(12).LineHeight(1.5).TextColor(t.TextMuted).FillWidth().MinWidth(0).MaxLines(6).Ellipsis("…")
			}
		})
		dismissed = tip.OverlayShortcut(0, ui.KeyEscape)
	})
	return dismissed
}

func styleFloatingCard(c *ui.Context, panel ui.Element, compact bool) ui.Element {
	t := c.Theme()
	radius := theme.RadiusPanel
	if compact {
		radius = 10
	}
	surface.StyleFloating(c, panel, nil).NoShadow().Radius(radius)
	if theme.ModeOf(t) == theme.AppearanceBlack {
		return panel.Border(1, theme.FloatingBorderColor(t))
	}
	if t.Dark {
		edge := t.Border.Mix(ui.RGB(255, 255, 255), .08)
		panel.Border(1, edge).InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, .05))
		if compact {
			return panel.Shadow(0, 3, 8, -1, ui.RGBA(0, 0, 0, .34))
		}
		return panel.Shadow(0, 14, 32, -4, ui.RGBA(0, 0, 0, .42))
	}
	panel.Border(1, theme.FloatingBorderColor(t))
	if compact {
		return panel.Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, .05)).Shadow(0, 3, 7, -1, ui.RGBA(0, 0, 0, .08))
	}
	return panel.Shadow(0, 2, 6, 0, ui.RGBA(0, 0, 0, .04)).Shadow(0, 14, 32, -4, ui.RGBA(0, 0, 0, .10))
}
