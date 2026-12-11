package status

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TaskMarkerSize is the shared task mark diameter in device-independent pixels.
const TaskMarkerSize float32 = 16

// TaskMarkerOptions supplies a decorative task phase. Text optionally numbers
// waiting/unknown steps; Icon optionally decorates waiting/completed steps.
// Running and failure always retain their distinct symbols. The host owns State.
// Reactive *Func overrides take precedence over their static counterparts.
type TaskMarkerOptions struct {
	State            State
	StateFunc        func() State
	Text             string
	TextFunc         func() string
	Icon             *ui.SVG
	IconFunc         func() *ui.SVG
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

// TaskMarker builds the shared 16-DIP monochrome task marker: a waiting ring,
// arc-glow spinner or filled completion check. Failure uses the theme's danger
// cross; unknown uses a neutral minus. It is decorative; its owning row supplies
// accessible task/state text. Reduced motion slows the shared spinner and skips
// the completion transition.
func TaskMarker(o TaskMarkerOptions) ui.Element {
	c := ui.Current()
	readState, stateDyn, initState := optState(o.State, o.StateFunc)
	readText, textDyn, initText := optString(o.Text, o.TextFunc)
	readIcon, iconDyn, initIcon := optSVG(o.Icon, o.IconFunc)
	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)

	curState := func() State {
		if stateDyn {
			return readState()
		}
		return initState
	}
	curText := func() string {
		if textDyn {
			return readText()
		}
		return initText
	}
	curIcon := func() *ui.SVG {
		if iconDyn {
			return readIcon()
		}
		return initIcon
	}

	marker := ui.Box().Style(
		s.Width(TaskMarkerSize),
		s.Height(TaskMarkerSize),
		s.NoShrink(true),
		s.Radius(theme.RadiusPill),
		s.Align(s.Center),
		s.Justify(s.Center),
	).AccessHidden(true)

	probe := attachHostProbe(marker, false, nil, nil)
	tokens := probe.Tokens()
	inView := marker.InView(ui.InViewOptions{})

	var (
		prevState   = initState
		revealStart time.Time
		checkCanvas ui.Element
	)

	ui.Watch(func() bool {
		r := reduced.Get()
		h := c.WindowHidden().Get()
		a := c.WindowActive().Get()
		iv := inView.Get()
		return r || h || !a || !iv
	}, func(skip, _ bool) {
		if skip {
			revealStart = time.Time{}
		}
	})

	if stateDyn {
		initialized := false
		ui.Watch(readState, func(next, _ State) {
			if !initialized {
				initialized = true
				prevState = next
				return
			}
			if next == StatusDone && prevState != StatusDone {
				skip := reduced.Peek() ||
					c.WindowHidden().Peek() ||
					!c.WindowActive().Peek() ||
					!inView.Peek() ||
					probe.Peek()
				if skip {
					revealStart = time.Time{}
				} else {
					revealStart = c.Now()
				}
			} else if next != StatusDone {
				revealStart = time.Time{}
			}
			prevState = next
			if checkCanvas.Valid() {
				checkCanvas.Repaint()
			}
		})
	}

	marker.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		switch curState() {
		case StatusDone:
			return s.Of(s.Background(tok.Text.Primary), s.BorderWidth(0), s.BorderColor(s.Transparent))
		case StatusRunning:
			return s.Of(s.Background(s.Transparent), s.BorderWidth(0), s.BorderColor(s.Transparent))
		case StatusFailed:
			return s.Of(s.Background(tok.Status.Danger.Surface), s.BorderWidth(0), s.BorderColor(s.Transparent))
		default:
			return s.Of(s.Background(s.Transparent), s.BorderWidth(1.25), s.BorderColor(tok.Border.Control))
		}
	}))

	type markerKind uint8
	const (
		markerDoneCheck markerKind = iota
		markerDoneIcon
		markerRunning
		markerRunningStatic
		markerFailed
		markerIdleIcon
		markerIdleText
		markerIdleMinus
		markerIdleEmpty
	)

	kindMemo := ui.NewMemo(func() markerKind {
		st := curState()
		switch st {
		case StatusDone:
			if curIcon() != nil {
				return markerDoneIcon
			}
			return markerDoneCheck
		case StatusRunning:
			if reduced.Get() {
				return markerRunningStatic
			}
			return markerRunning
		case StatusFailed:
			return markerFailed
		default:
			if curIcon() != nil && st == StatusPending {
				return markerIdleIcon
			}
			if curText() != "" {
				return markerIdleText
			}
			if st != StatusPending {
				return markerIdleMinus
			}
			return markerIdleEmpty
		}
	})

	marker.Children(func() {
		ui.DynamicOn(kindMemo.Get, func(kind markerKind) {
			switch kind {
			case markerDoneIcon:
				if iconDyn {
					ui.DynamicOn(curIcon, func(svg *ui.SVG) {
						if svg != nil {
							ui.Icon(svg).Style(s.Size(12, 12), s.Dynamic(func() s.Attr {
								return s.TextColor(tokens.Get().Surface.Overlay)
							}))
						}
					})
				} else if initIcon != nil {
					ui.Icon(initIcon).Style(s.Size(12, 12), s.Dynamic(func() s.Attr {
						return s.TextColor(tokens.Get().Surface.Overlay)
					}))
				}
			case markerDoneCheck:
				checkCanvas = ui.Box().Style(fullCanvasStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)
				paintutil.RepaintOnWindowState(checkCanvas)
				initEff := false
				ui.Effect(func() {
					_ = tokens.Get()
					_ = reduced.Get()
					if initEff && checkCanvas.Valid() {
						checkCanvas.Repaint()
					}
					initEff = true
				})
				checkCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
					tok := resolvePaintTokens(tokens.Peek(), p.Theme())
					paper := tok.Surface.Overlay
					progress := float32(1)
					if !revealStart.IsZero() {
						if p.Disabled() || reduced.Peek() || p.ReduceMotion() || !paintutil.PaintActive(c, r, p.Visible()) {
							revealStart = time.Time{}
						} else {
							elapsed := p.Now().Sub(revealStart)
							if elapsed <= 0 {
								progress = 0
								p.AnimationFrame()
							} else if elapsed >= theme.DurationNormal {
								progress = 1
								revealStart = time.Time{}
							} else {
								progress = ui.EaseOut(float32(elapsed) / float32(theme.DurationNormal))
								p.AnimationFrame()
							}
						}
					}
					// Trace the two-segment check stroke.
					points := [3][2]float32{{r.X + 4, r.Y + 8}, {r.X + 7, r.Y + 11}, {r.X + 12, r.Y + 5}}
					if progress < .36 {
						points[1] = [2]float32{points[0][0] + 3*progress/.36, points[0][1] + 3*progress/.36}
						p.StrokePolyline(points[:2], 1.6, paper)
					} else {
						part := (progress - .36) / .64
						points[2] = [2]float32{points[1][0] + 5*part, points[1][1] - 6*part}
						p.StrokePolyline(points[:], 1.6, paper)
					}
				})
			case markerRunning:
				spinner.Spinner(spinner.Options{
					Size:             spinner.Small,
					ColorFunc:        func() s.Color { return tokens.Get().Text.Primary },
					ReduceMotion:     o.ReduceMotion,
					ReduceMotionFunc: o.ReduceMotionFunc,
				}).AccessHidden(true)
			case markerRunningStatic:
				ui.Icon(StatusRunning.Glyph()).Style(s.Size(12, 12), s.Dynamic(func() s.Attr {
					return s.TextColor(tokens.Get().Text.Primary)
				})).AccessHidden(true)
			case markerFailed:
				ui.Icon(icons.X()).Style(s.Size(12, 12), s.Dynamic(func() s.Attr {
					return s.TextColor(tokens.Get().Status.Danger.Mark)
				}))
			case markerIdleIcon:
				if iconDyn {
					ui.DynamicOn(curIcon, func(svg *ui.SVG) {
						if svg != nil {
							ui.Icon(svg).Style(s.Size(12, 12), s.Dynamic(func() s.Attr {
								return s.TextColor(tokens.Get().Text.Muted)
							}))
						}
					})
				} else if initIcon != nil {
					ui.Icon(initIcon).Style(s.Size(12, 12), s.Dynamic(func() s.Attr {
						return s.TextColor(tokens.Get().Text.Muted)
					}))
				}
			case markerIdleText:
				txtStyle := s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Caption),
						s.FontWeight(s.Medium),
						s.FontFeatures("tnum"),
						s.TextColor(tok.Text.Muted),
					)
				})
				if textDyn {
					ui.Text(curText).Style(txtStyle)
				} else {
					ui.Text(initText).Style(txtStyle)
				}
			case markerIdleMinus:
				ui.Icon(icons.Minus()).Style(s.Size(10, 10), s.Dynamic(func() s.Attr {
					return s.TextColor(tokens.Get().Text.Muted)
				}))
			case markerIdleEmpty:
				// Hollow ring only.
			}
		})
	})

	return marker
}
