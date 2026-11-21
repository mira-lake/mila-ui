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
	reduced := o.ReducedMotion || c.Preferences().ReduceMotion
	quiet := *t
	quiet.Accent, quiet.InactiveAccent = ui.Transparent, ui.Transparent
	quiet.Background = ui.Transparent
	quiet.SurfaceHover, quiet.SurfacePressed = ui.Transparent, ui.Transparent
	root := ui.Themed(c, &quiet).Column().Background(ui.Transparent).Width(railWidth).Height(height).Role(ui.RoleNavigation).Label(o.Label)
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
		hoveredID := ""
		var hoveredEntry, kbEntry Entry
		var hoveredAnchor, kbAnchor ui.Element
		keyboardActive := false
		list.OnChange(func() { s.preview = true; choose() }).OnSubmit(choose).OnShortcut(0, ui.KeyEscape, func() {
			s.preview = false
			if hoveredID != "" {
				s.dismissedHover = hoveredID
			} else if s.hoveredID != "" {
				s.dismissedHover = s.hoveredID
			}
			if dismiss != nil {
				dismiss()
			}
		})
		_, _, over := list.PointerPosition()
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
			_, y, hovered := b.PointerPosition()
			if hovered {
				hoveredID = entry.ID
				hoveredEntry = entry
				hoveredAnchor = b
				if entry.ID != s.dismissedHover {
					s.dismissedHover = ""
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
		s.hoveredID = hoveredID

		now := c.Now()
		var previewAnchor ui.Element
		var previewEntry Entry
		showPreview := false
		if !suppressPreview {
			switch {
			case keyboardActive && kbAnchor.Valid():
				previewAnchor, previewEntry, showPreview = kbAnchor, kbEntry, true
			case !keyboardActive && over && hoveredID != "" && hoveredID != s.dismissedHover && hoveredAnchor.Valid():
				warm := s.previewShowing || (!s.lastPreviewAt.IsZero() && now.Sub(s.lastPreviewAt) <= previewWarmWindow)
				if warm {
					previewAnchor, previewEntry, showPreview = hoveredAnchor, hoveredEntry, true
				} else {
					if s.hoverSince.IsZero() {
						s.hoverSince = now
					}
					if wait := previewOpenDelay - now.Sub(s.hoverSince); wait > 0 {
						c.After(wait)
					} else {
						previewAnchor, previewEntry, showPreview = hoveredAnchor, hoveredEntry, true
					}
				}
			}
		}
		if !over || hoveredID == "" {
			s.hoverSince = time.Time{}
		}
		if showPreview {
			s.previewShowing = true
			s.lastPreviewAt = now
			ui.Overlay(c.Key("rail-preview"), func() {
				tip := ui.Column(c.Key("rail-preview-card")).Absolute().IgnoreInput(true).Role(ui.RoleTooltip)
				w, _ := c.Size()
				tip.AttachTo(previewAnchor, ui.AnchorEnd, ui.AnchorStart).MarginStart(8).AttachEdgeMargin(12).AttachedOrigin().
					Width(min(288, max(80, w-80))).Padding(10, 13).Gap(5).Clip()
				styleFloatingCard(c, tip, true)
				transition := ui.ElementTransition{
					Position:     true,
					Animation:    &previewAnim,
					ExitDuration: 100 * time.Millisecond,
					ExitEase:     ui.EaseIn,
					Enter:        &ui.Motion{Opacity: 0, X: -6, Scale: .965, Flip: true},
					Exit:         &ui.Motion{Opacity: 0, X: -4, Scale: .985, Flip: true},
				}
				if reduced {
					transition = ui.ElementTransition{Duration: -1, ExitDuration: -1}
				}
				tip.Transition(transition)
				tip.Children(func() {
					if previewEntry.Meta != "" {
						ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
							metaColor := t.TextMuted
							metaWeight := 400
							if previewEntry.Kind == Chapter {
								ui.Box(c).Size(5, 5).Radius(1.5).Background(chapterInk).Shrink(0)
								metaColor = chapterInk
								metaWeight = 500
							} else if previewEntry.ID == o.ActiveID {
								ui.Box(c).Size(4, 4).Radius(2).Background(t.Text.Alpha(.72)).Shrink(0)
							}
							ui.Text(c, previewEntry.Meta).FontSize(11).FontWeight(metaWeight).TextColor(metaColor).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
						})
					}
					ui.Text(c, previewEntry.Label).FontSize(13).FontWeight(600).LineHeight(1.38).TextColor(t.Text).FillWidth().MinWidth(0).MaxLines(3).Ellipsis("…")
					if previewEntry.Detail != "" {
						ui.Text(c, previewEntry.Detail).FontSize(12).LineHeight(1.5).TextColor(t.TextMuted).FillWidth().MinWidth(0).MaxLines(6).Ellipsis("…")
					}
				})
				if tip.OverlayShortcut(0, ui.KeyEscape) {
					s.preview = false
					s.dismissedHover = previewEntry.ID
					if dismiss != nil {
						dismiss()
					}
				}
			})
		} else if s.previewShowing {
			s.previewShowing = false
			s.lastPreviewAt = now
		}
	})
	return root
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
