package messagenav

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	waveFollow  = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: .08, Precision: .04}}
	waveRest    = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0, Precision: .04}}
	thickFollow = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: .05, Precision: .01}}
	thickRest   = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0, Precision: .01}}
	alphaFollow = ui.Animation{Spring: ui.SpringOptions{Duration: 180 * time.Millisecond, Bounce: 0, Precision: .005}}
	alphaRest   = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0, Precision: .005}}
	pressAnim   = ui.Animation{Duration: theme.DurationPress, Ease: ui.EaseOut}
	inkAnim     = ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut, Oklab: true}
	previewAnim = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: 0, Precision: .1}}
)

const (
	previewOpenDelay  = 70 * time.Millisecond
	previewCloseDelay = overlay.HoverPreviewCloseDelay
	previewWarmWindow = overlay.HoverWarmWindow
	previewExitTime   = overlay.ExitDuration
	waveSigma2        = 2.2
)

func railDimensions(c *ui.Context) (width, pitch, inset float32) {
	if c.Preferences().Pointer == ui.PointerCoarse {
		return 44, 44, 14
	}
	return 36, 12, 8
}

func quietTickColor(tok *theme.Tokens) ui.Color {
	if tok.HighContrast {
		return tok.Border.Control
	}
	switch tok.Mode {
	case theme.AppearanceBlack:
		return tok.Border.Subtle.Mix(tok.Border.Control, .50)
	default:
		return tok.Border.Control
	}
}

// Rail renders a windowed column of quiet turn ticks and longer chapter marks.
// Ticks anchor to the outer (start) edge and taper around the active reading
// position at rest; hover extends nearby ticks inward toward the content without moving their hit
// areas. Native list keys inspect and navigate; Enter repeats a jump.
// Previews contain supplied text. Passing a nil state returns an empty element.
func Rail(c *ui.Context, s *State, entries []Entry, o Options) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	return rail(c, s, entries, o, false, nil)
}

func rail(c *ui.Context, s *State, entries []Entry, o Options, suppressPreview bool, dismiss func()) ui.Element {
	height := o.Height
	if height <= 0 {
		height = 320
	}
	railWidth, pitch, inset := railDimensions(c)
	height = min(height, max(pitch, float32(len(entries))*pitch))
	t := c.Theme()
	tok := theme.TokensOf(c)
	chapterInk := tok.Action.InlineText
	quietInk := quietTickColor(&tok)
	neighborInk := quietInk.Mix(tok.Text.Primary, .36)
	farNeighborInk := quietInk.Mix(tok.Text.Primary, .16)
	prefs := c.Preferences()
	reduced := motion.Reduced(c, o.ReduceMotion)
	rtl := c.Direction() == ui.RightToLeft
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
	mount.Bind(c, root, "rail-mount", s, (*State).retireRail)
	activeIndex := s.inspect(entries, o.ActiveID)
	disabled := root.IsDisabled()
	if disabled {
		canHover = false
		s.resetPreview()
	}
	var hoveredEntry, kbEntry, graceEntry Entry
	var hoveredAnchor, kbAnchor, graceAnchor ui.Element
	var over, keyboardActive bool
	root.Children(func() {
		list := ui.List(c.Key("ticks"), &s.list, len(entries)).Background(ui.Transparent).Fill().MinHeight(0).ItemKey(func(i int) any { return entries[i].ID }).Label(o.Label)
		if !list.Focused() {
			s.pointerFocus = false
			s.keyboardFocus = false
		}
		tok.ConfigureFocusRing(list, false)
		list.FocusRing(list.FocusVisible() && !s.pointerFocus)
		if list.Focused() && !list.FocusVisible() && !s.pointerFocus && s.keyboardFocus {
			tok.ApplyFocusRing(list, false)
		}
		services := c.Services()
		restoreKeyboardFocus := func() {
			if s.pointerFocus || !s.keyboardFocus {
				s.pointerFocus = false
				s.keyboardFocus = true
				services.Invalidate()
			}
		}
		list.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputKeyDown {
				switch ev.Key {
				case ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown, ui.KeyEnter, ui.KeySpace:
					restoreKeyboardFocus()
				}
			}
		})
		choose := func() {
			if s.cursor >= 0 && s.cursor < len(entries) {
				s.inspected = entries[s.cursor].ID
				if o.OnNavigate != nil {
					o.OnNavigate(s.inspected)
				}
			}
		}
		list.OnChange(func() { restoreKeyboardFocus(); s.preview = true; choose() }).
			OnSubmit(func() { restoreKeyboardFocus(); choose() }).
			OnShortcut(0, ui.KeyEscape, func() {
				s.preview = false
				if hoveredEntry.ID != "" {
					s.dismissedHover = hoveredEntry.ID
				} else if s.previewEntry.ID != "" {
					s.dismissedHover = s.previewEntry.ID
				} else if s.hoveredID != "" {
					s.dismissedHover = s.hoveredID
				}
				s.previewEntry = Entry{}
				s.leaveGrace.Reset()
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
		primary, chapterPeak, pendingInk := tok.Text.Primary, tok.Action.InlineHover, tok.Selection.Mark
		list.Rows(func(row ui.ListRow) {
			c := row.Context
			ui.Themed(c, t).Background(ui.Transparent).FillWidth().MinWidth(0).Children(func() {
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
					s.previewEntry = Entry{}
					s.leaveGrace.Reset()
					s.cursor = row.Index
					s.pointerFocus = true
					s.keyboardFocus = false
					choose()
					s.list.Focus(c)
					services.Invalidate()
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
				if s.previewShowing && s.previewEntry.ID != "" && entry.ID == s.previewEntry.ID {
					graceEntry = entry
					graceAnchor = b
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

				restDist := -1
				if activeIndex >= 0 {
					restDist = row.Index - activeIndex
					if restDist < 0 {
						restDist = -restDist
					}
				}
				if current {
					restDist = 0
				}

				restInk, peakInk := quietInk, primary
				baseW, peakW := float32(4), float32(25)
				baseH, peakH := float32(1), float32(2.4)
				switch restDist {
				case 0:
					restInk = primary
					baseW, peakW = 16, 26
					baseH, peakH = 1.5, 2.6
				case 1:
					restInk = neighborInk
					baseW = 11
				case 2:
					restInk = farNeighborInk
					baseW = 7
				}
				if entry.Kind == Chapter {
					peakInk = chapterPeak
					peakW, peakH = 26, 2.6
					switch restDist {
					case 0:
						restInk = chapterInk
						baseW, baseH = 17, 1.6
					case 1:
						restInk = quietInk.Mix(chapterInk, .88)
						baseW, baseH = 13, 1.25
					case 2:
						restInk = quietInk.Mix(chapterInk, .78)
						baseW, baseH = 10, 1.25
					default:
						restInk = quietInk.Mix(chapterInk, .72)
						baseW, baseH = 8, 1.25
					}
				}
				if pending {
					restInk, peakInk = pendingInk, chapterPeak
					baseW, peakW = 17, 26
					baseH, peakH = 1.6, 2.6
				}
				targetW := baseW + (peakW-baseW)*influence
				targetH := baseH + (peakH-baseH)*influence*influence
				glow := float32(math.Pow(float64(influence), 1.35))
				if reduced && activeWave && distance < .55 {
					glow = 1
				}

				var w, h float32
				var ink ui.Color
				if reduced {
					w = b.Jump("wave-w", baseW)
					h = b.Jump("wave-h", baseH)
					mix := b.Jump("wave-a", glow)
					ink = restInk.Mix(peakInk, mix)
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
					mix := b.AnimateTo("wave-a", glow, aAnim)
					base := b.AnimateColor("wave-hue", restInk, inkAnim)
					ink = base.Mix(peakInk, min(1, max(0, mix)))
				}

				b.Draw(func(p *ui.Painter, r ui.Rect) {
					maxW := min(float32(28), max(baseW, r.W-inset-1))
					drawW := min(maxW, max(float32(4), w))
					x := r.X + inset
					if rtl {
						x = r.X + r.W - inset - drawW
					}
					// Snap 1 DIP resting hairlines onto an integer DIP row so thickness stays
					// uniform under fractional DPI and half-DIP parent offsets.
					y := r.Y + (r.H-h)/2
					if h <= 1.05 {
						y = float32(math.Floor(float64(r.Y + r.H/2)))
					}
					p.Fill(ui.Rect{X: x, Y: y, W: drawW, H: h}, ink, h/2)
				})
			})
		})
	})
	if hidden || disabled {
		return root
	}
	if s.hoveredID != hoveredEntry.ID {
		s.hoverSince = time.Time{}
	}
	s.hoveredID = hoveredEntry.ID
	now := c.Now()
	if suppressPreview {
		if s.previewShowing {
			s.previewShowing = false
			s.lastPreviewAt = now
		}
		s.hoverSince = time.Time{}
		s.previewEntry = Entry{}
		s.leaveGrace.Reset()
		return root
	}
	var previewAnchor ui.Element
	var previewEntry Entry
	switch {
	case keyboardActive && kbAnchor.Valid():
		s.leaveGrace.Reset()
		s.previewEntry = Entry{}
		previewAnchor, previewEntry = kbAnchor, kbEntry
	case !keyboardActive && hoveredAnchor.Valid() && hoveredEntry.ID != s.dismissedHover:
		s.leaveGrace.Reset()
		warm := s.previewShowing || (!s.lastPreviewAt.IsZero() && now.Sub(s.lastPreviewAt) <= previewWarmWindow)
		if s.hoverSince.IsZero() {
			s.hoverSince = now
		}
		if wait := overlay.HoverDelay(c, previewOpenDelay, overlay.HoverPreviewFloor) - now.Sub(s.hoverSince); !warm && wait > 0 {
			c.After(wait)
		} else {
			previewAnchor, previewEntry = hoveredAnchor, hoveredEntry
			s.previewEntry = hoveredEntry
		}
	case !keyboardActive && s.previewShowing && s.previewEntry.ID != "" && s.previewEntry.ID != s.dismissedHover && graceAnchor.Valid():
		if s.leaveGrace.Hold(c, now, previewCloseDelay) {
			previewAnchor, previewEntry = graceAnchor, graceEntry
			s.previewEntry = graceEntry
		} else {
			s.previewEntry = Entry{}
		}
	default:
		s.leaveGrace.Reset()
		s.previewEntry = Entry{}
	}
	if previewAnchor.Valid() {
		s.previewShowing = true
		s.lastPreviewAt = now
	} else if s.previewShowing {
		s.previewShowing = false
		s.lastPreviewAt = now
	}
	motionFlag := "anim"
	if reduced {
		motionFlag = "reduced"
	}
	layerKey := "messagenav-preview-" + strconv.FormatUint(root.ID(), 10) + "-" + strconv.FormatUint(s.previewKeyToken(), 10) + "-" + motionFlag
	layer := overlay.Owner(c, layerKey)
	layer.AttachTo(root, ui.AnchorStart, ui.AnchorStart).AttachEdgeMargin(0)
	layer.Children(func() {
		if previewAnchor.Valid() && railPreview(c, previewAnchor, previewEntry, o.ActiveID, reduced) {
			s.preview = false
			s.dismissedHover = previewEntry.ID
			s.previewEntry = Entry{}
			s.leaveGrace.Reset()
		}
	})
	return root
}

func railPreview(c *ui.Context, anchor ui.Element, entry Entry, activeID string, reduced bool) bool {
	const edge, gap = 12, 8
	tip := ui.Column(c.Key("preview")).Absolute().IgnoreInput(true).Role(ui.RoleTooltip)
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
	tok := theme.TokensOf(c)
	styleFloatingCard(tip, &tok, true)
	transition := ui.ElementTransition{
		Position:     true,
		Height:       true,
		Animation:    &previewAnim,
		ExitDuration: previewExitTime,
		ExitEase:     ui.EaseIn,
		Enter:        &ui.Motion{Opacity: 0, X: -6, Scale: .965, Flip: true},
		Exit:         &ui.Motion{Opacity: 0, X: -4, Scale: .985, Flip: true},
	}
	if reduced {
		transition = ui.ElementTransition{Duration: -1, ExitDuration: -1}
	}
	tip.Transition(transition)
	tip.Children(func() {
		if entry.Meta != "" {
			ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
				metaColor := tok.Text.Muted
				metaWeight := 400
				if entry.Kind == Chapter {
					metaColor = tok.Action.InlineText
					ui.Box(c).Size(5, 5).Radius(tok.Radius.Micro).Background(metaColor).Shrink(0)
					metaWeight = 500
				} else if entry.ID == activeID {
					ui.Box(c).Size(4, 4).Radius(theme.RadiusPill).Background(tok.Selection.Mark).Shrink(0)
				}
				ui.Text(c, entry.Meta).FontSize(tok.Typography.Micro).FontWeight(metaWeight).TextColor(metaColor).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
			})
		}
		ui.Text(c, entry.Label).FontSize(tok.Typography.Label).FontWeight(600).LineHeight(1.38).TextColor(tok.Text.Primary).FillWidth().MinWidth(0).MaxLines(3).Ellipsis("…")
		if entry.Detail != "" {
			ui.Text(c, entry.Detail).FontSize(tok.Typography.Caption).LineHeight(1.5).TextColor(tok.Text.Muted).FillWidth().MinWidth(0).MaxLines(6).Ellipsis("…")
		}
	})
	return tip.OverlayShortcut(0, ui.KeyEscape)
}

func styleFloatingCard(panel ui.Element, tok *theme.Tokens, compact bool) {
	tok.ApplyFloating(panel)
	if compact && tok.Mode != theme.AppearanceBlack {
		tok.Shadow.Card.Apply(panel)
	}
	if tok.HighContrast && tok.Mode != theme.AppearanceBlack {
		panel.BorderColor(tok.Border.Control)
	}
}
