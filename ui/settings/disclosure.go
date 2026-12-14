package settings

import (
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The row and tab strip own their feedback and sizing. Keep the shared
// action stationary so pressing it never scales the content or the focus ring.
func settingsAction(label prop.Text, disabled prop.Bool, content func()) ui.Element {
	el := button.Button(label, button.Options{
		Style:   button.Style{Variant: button.Quiet},
		Content: content,
	})
	mount.BindDisabled(el, disabled)
	return el.Style(
		s.Height(s.Auto),
		s.BorderWidth(0),
		s.Radius(0),
		s.FontWeight(s.Regular),
		s.Background(s.Transparent),
		s.Hover(s.Background(s.Transparent)),
		s.Pressed(s.Background(s.Transparent)),
		s.Disabled(s.Background(s.Transparent)),
	)
}

// Raw subtree theme changes reach the host and button through independent
// posts. Restore the inset after both have applied the new theme.
func bindActionRing(el ui.Element, tokens ui.Reader[*theme.Tokens], offset func(*theme.Tokens) float32) {
	cWeak := weak.Make(ui.Current())
	alive := true
	ui.OnCleanup(func() {
		alive = false
		el = ui.Element{}
	})
	apply := func() {
		if alive && el.Valid() {
			tok := tokens.Peek()
			tok.ConfigureFocusRing(el, false).FocusRingOffset(offset(tok))
		}
	}
	initialized := false
	pending := false
	readers.WatchUint64(func() uint64 {
		return paintutil.TokenStamp(tokens.Get())
	}, func(_, _ uint64) {
		apply()
		if !initialized {
			initialized = true
			return
		}
		if !pending {
			if c := cWeak.Value(); c != nil {
				pending = true
				c.Post(func() {
					pending = false
					apply()
				})
			}
		}
	})
}

func renderDisclosureRow(surface SectionSurface, nested bool, expanded *ui.Signal[bool], o DisclosureRowOptions, content func()) ui.Element {
	c := ui.Current()
	cWeak := weak.Make(c)

	openSig := expanded
	if openSig == nil {
		openSig = ui.NewSignal(false)
	}
	reduced := motion.Reduced(false)

	root := ui.Column().DimDisabled(false).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0))
	tokens := paintutil.ObserveTheme(root)
	hostDisabled := observeHostDisabled(root)
	direction := mount.WatchDirection(c, root)

	progress := bindDisclosureMotion(c, root, openSig, hostDisabled, reduced)
	pv, phStart, phEnd := rowPadding(surface, nested)

	var trigger, clip ui.Element
	ui.OnCleanup(func() {
		trigger = ui.Element{}
		clip = ui.Element{}
	})

	root.Children(func() {
		headerStyle := s.Background(s.Color{})
		if surface == SurfaceGrouped {
			headerStyle = s.Of(headerStyle, s.Dynamic(func() s.Attr {
				return groupedRowHover(tokens.Get(), hostDisabled.Get())
			}))
		}
		header := ui.Column().
			DimDisabled(false).
			Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0), headerStyle)
		if !nested {
			attachModifiedGutter(header, tokens, direction, surface, o.Modified)
		}

		dl := disclosureLayout{
			cWeak:        cWeak,
			tokens:       tokens,
			hostDisabled: hostDisabled,
			direction:    direction,
			surface:      surface,
			nested:       nested,
			pv:           pv,
			phStart:      phStart,
			phEnd:        phEnd,
			rowActive:    rowActivity(header, hostDisabled),
			o:            o,
		}
		dl.renderTrailing = disclosureTrailingRenderer(dl, progress)

		var leadingSize ui.Reader[ui.Size]
		header.Children(func() {
			trigger, leadingSize = renderDisclosureTrigger(dl, openSig)
			if o.Modified != nil {
				renderDisclosureOverlayReset(dl, leadingSize)
			}
		})

		clip = renderDisclosureBody(dl, openSig, progress, content)
		mount.RestoreDisclosureFocus(openSig, clip, trigger, hostDisabled)
	})

	return root
}

type disclosureLayout struct {
	cWeak          weak.Pointer[ui.Context]
	tokens         ui.Reader[*theme.Tokens]
	hostDisabled   *settingsDisabled
	direction      ui.Reader[ui.Direction]
	surface        SectionSurface
	nested         bool
	pv             float32
	phStart        float32
	phEnd          float32
	rowActive      func() bool
	renderTrailing func(hidden bool)
	o              DisclosureRowOptions
}

func bindDisclosureMotion(
	c *ui.Context,
	root ui.Element,
	openSig *ui.Signal[bool],
	hostDisabled *settingsDisabled,
	reduced ui.Reader[bool],
) *ui.Animated {
	rootInView := root.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	canAnim := func() bool {
		dis := hostDisabled.Get()
		red := reduced.Get()
		hid := winHidden.Get()
		act := winActive.Get()
		vis := rootInView.Get()
		return !dis && !red && !hid && act && vis
	}

	initTarget := float32(0)
	if openSig.Peek() {
		initTarget = 1
	}
	progress := ui.NewAnimated(initTarget, motion.DisclosureReveal())

	// Drive open/close progress, checking synchronous disabled state so
	// same-frame enable + open animates smoothly while guarded states snap.
	openInit := false
	ui.Watch(openSig.Get, func(open, _ bool) {
		target := float32(0)
		if open {
			target = 1
		}
		if !openInit {
			openInit = true
			paintutil.Snap(progress, target)
			return
		}
		animNow := !hostDisabled.Peek() && !reduced.Peek() && !winHidden.Peek() && winActive.Peek() && rootInView.Peek()
		if animNow {
			progress.Set(target)
		} else {
			paintutil.Snap(progress, target)
		}
	})

	// Stop in-flight motion immediately whenever any guard engages.
	ui.Watch(canAnim, func(ok, _ bool) {
		if !ok && !ui.Untrack(progress.Settled) {
			target := float32(0)
			if openSig.Peek() {
				target = 1
			}
			paintutil.Snap(progress, target)
		}
	})

	return progress
}

func disclosureTrailingRenderer(dl disclosureLayout, progress *ui.Animated) func(hidden bool) {
	var hasSummary *ui.Memo[bool]
	if dl.o.Summary != nil {
		hasSummary = ui.NewMemo(func() bool { return dl.o.Summary() != "" })
	}
	return func(hidden bool) {
		right := ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center))
		if hidden {
			right.AccessHidden(true).PassThrough(true).IgnoreInput(true).Style(s.Opacity(0))
		}
		right.Children(func() {
			if hasSummary != nil {
				ui.Show(hasSummary, func() {
					sum := ui.Text(dl.o.Summary).Style(
						s.MaxWidth(96),
						s.MinWidth(0),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.FontWeight(500),
						s.FontFeatures("tnum"),
						paintutil.CaptionSize(dl.tokens),
						s.TextColor(func() s.Color {
							tok := dl.tokens.Get()
							if dl.hostDisabled.Get() {
								return tok.Disabled.Text
							}
							if prop.ReadBool(dl.o.Modified) {
								return tok.Selection.Text
							}
							return tok.Text.Tertiary
						}),
					)
					if !hidden {
						mount.BindTooltip(sum, dl.o.Summary)
					} else {
						sum.PassThrough(true).IgnoreInput(true)
					}
				})
			}

			chevronIcon := func() *ui.SVG {
				if dl.direction.Get() == ui.RightToLeft {
					return icons.ChevronLeft()
				}
				return icons.ChevronRight()
			}
			ic := ui.Icon(chevronIcon).AccessHidden(true).Style(
				s.Width(14),
				s.Height(14),
				s.NoShrink(true),
				s.Rotate(func() float32 {
					p := progress.Get()
					if dl.direction.Get() == ui.RightToLeft {
						return -90 * p
					}
					return 90 * p
				}),
				s.TextColor(func() s.Color {
					tok := dl.tokens.Get()
					if dl.hostDisabled.Get() {
						return tok.Disabled.Icon
					}
					if dl.rowActive() {
						return tok.Text.Secondary
					}
					return tok.Text.Muted
				}),
			)
			if hidden {
				ic.PassThrough(true).IgnoreInput(true)
			}
		})
	}
}

func renderDisclosureTrigger(dl disclosureLayout, openSig *ui.Signal[bool]) (ui.Element, ui.Reader[ui.Size]) {
	var leadingSize ui.Reader[ui.Size]

	renderTrigger := func() {
		// Top line: [Leading + Title (+ invisible reset spacer if Modified)] ... [Summary + Chevron].
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.MinHeight(20),
			s.Gap(10),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
		).Children(func() {
			ui.Row().Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Gap(10),
				s.Align(s.Center),
			).Children(func() {
				if dl.o.Leading != nil {
					leading := ui.Row().
						AccessHidden(true).
						Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
						Children(dl.o.Leading)
					leadingSize = leading.Size()
				}
				renderTitleLine(titleLineConfig{
					cWeak:            dl.cWeak,
					tokens:           dl.tokens,
					hostDisabled:     dl.hostDisabled,
					title:            dl.o.Title,
					modified:         dl.o.Modified,
					resetLabel:       dl.o.ResetLabel,
					onReset:          dl.o.OnReset,
					rowActive:        dl.rowActive,
					reserveResetOnly: true,
					nested:           dl.nested,
				})
			})
			dl.renderTrailing(false)
		})

		mount.OptionalText(dl.o.Description,
			s.Width(s.Fill),
			s.LineHeight(1.45),
			paintutil.CaptionSize(dl.tokens),
			s.TextColor(func() s.Color {
				tok := dl.tokens.Get()
				if dl.hostDisabled.Get() {
					return tok.Disabled.Text
				}
				return tok.Text.Tertiary
			}),
		)
	}

	// Primary flow child: trigger owns full-row sizing, click/hover/focus ring,
	// and comes FIRST in keyboard Tab order.
	trigger := settingsAction(dl.o.Title, nil, renderTrigger).
		Role(ui.RoleDisclosure).
		Expanded(openSig).
		Style(
			s.Direction(s.Vertical),
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Align(s.Stretch),
			s.Gap(4),
			s.Cursor(s.CursorPointer),
			s.Disabled(s.Cursor(s.CursorDefault)),
			s.PaddingY(dl.pv),
			s.PaddingStart(dl.phStart),
			s.PaddingEnd(dl.phEnd),
		)

	bindActionRing(trigger, dl.tokens, func(tok *theme.Tokens) float32 {
		return -max(tok.Focus.Width, theme.BorderWidthStrong) - 2
	})

	// On stroke-elevation themes, paint a subtle leading hover bar when hovered & unmodified.
	triggerHovered := ui.NewSignal(false).OwnedWrite()
	trigger.OnHover(triggerHovered.Set)
	var isHovered, isMod bool
	readers.WatchInt(func() int {
		v := 0
		if triggerHovered.Get() {
			v |= 1
		}
		if prop.ReadBool(dl.o.Modified) {
			v |= 2
		}
		return v
	}, func(next, _ int) {
		isHovered = next&1 != 0
		isMod = next&2 != 0
		if trigger.Valid() {
			trigger.Repaint()
		}
	})
	trigger.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || p.Disabled() || isMod || !isHovered {
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), dl.tokens.Peek())
		if !tok.Traits.StrokeElevation {
			return
		}
		rtl := dl.direction.Peek() == ui.RightToLeft
		insetY := min(dl.pv, r.H*0.24)
		h := max(float32(0), r.H-insetY*2)
		if h <= 0 {
			return
		}
		x := r.X + 1.5
		if rtl {
			x = r.X + r.W - 3
		}
		if dl.surface == SurfaceFlat {
			if rtl {
				x = r.X + r.W - 1.5
			} else {
				x = r.X
			}
		}
		p.Fill(ui.Rect{X: x, Y: r.Y + insetY, W: 1.5, H: h}, paintutil.Color(p.Theme(), tok.Border.Control), 0.75)
	})

	blocked := mount.GuardSelfRelease(trigger, nil)
	trigger.OnClick(func() {
		if blocked() {
			return
		}
		openSig.Set(!openSig.Peek())
	})
	ui.OnCleanup(func() {
		trigger = ui.Element{}
	})

	return trigger, leadingSize
}

func renderDisclosureOverlayReset(dl disclosureLayout, leadingSize ui.Reader[ui.Size]) {
	// Sibling overlay (mounted only when Modified): places the interactive
	// inline reset button at the exact title-adjacent coordinate without
	// nesting interactive controls inside trigger, keeping trigger 1st and
	// reset 2nd in keyboard Tab order.
	ui.Show(dl.o.Modified, func() {
		overlay := ui.Row().
			PassThrough(true).
			Style(
				s.Position(s.Absolute),
				s.InsetStart(0),
				s.InsetEnd(0),
				s.Top(0),
				s.Gap(10),
				s.Align(s.Start),
				s.Justify(s.SpaceBetween),
				s.ZIndex(1),
				s.PaddingY(dl.pv),
				s.PaddingStart(dl.phStart),
				s.PaddingEnd(dl.phEnd),
				s.MinHeight(20+dl.pv*2),
			)
		overlay.Children(func() {
			ui.Row().
				PassThrough(true).
				Style(
					s.Grow(1),
					s.MinWidth(0),
					s.MinHeight(20),
					s.Gap(10),
					s.Align(s.Center),
				).Children(func() {
				if dl.o.Leading != nil && leadingSize != nil {
					ui.Box().
						AccessHidden(true).
						PassThrough(true).
						IgnoreInput(true).
						Style(
							s.NoShrink(true),
							s.Width(func() s.Length { return s.Px(leadingSize.Get().Width) }),
							s.Height(func() s.Length { return s.Px(leadingSize.Get().Height) }),
						)
				}
				renderOverlayResetLine(dl.cWeak, dl.tokens, dl.hostDisabled, dl.o.Title, dl.o.ResetLabel, dl.o.OnReset, dl.rowActive, dl.nested)
			})
			dl.renderTrailing(true)
		})
	})
}

func renderDisclosureBody(dl disclosureLayout, openSig *ui.Signal[bool], progress *ui.Animated, content func()) ui.Element {
	// Keep the hidden subtree mounted so editors retain native undo and selection.
	bodyDisabled := func() bool { return !openSig.Get() }
	bodyAccessHidden := func() bool { return !openSig.Get() }
	bodyHidden := func() bool {
		return content == nil || (!openSig.Get() && progress.Get() == 0)
	}

	var inner ui.Element
	var innerSize ui.Reader[ui.Size]

	clip := ui.Column().
		Disabled(bodyDisabled).
		DimDisabled(false).
		AccessHidden(bodyAccessHidden).
		Hidden(bodyHidden).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.NoShrink(true),
			s.Gap(0),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				p := progress.Get()
				if p < 1 {
					var h float32
					if innerSize != nil {
						h = p * innerSize.Get().Height
					}
					return s.Height(s.Px(h))
				}
				return s.Height(s.Auto)
			}),
		)

	bgAttr := s.Background(s.Color{})
	if dl.surface == SurfaceGrouped {
		bgAttr = paintutil.SurfaceInset(dl.tokens)
	}

	clip.Children(func() {
		inner = ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.NoShrink(true),
			s.Gap(10),
			s.PaddingTop(8),
			s.PaddingBottom(10),
			s.PaddingStart(dl.phStart+14),
			s.PaddingEnd(dl.phEnd),
			bgAttr,
			s.Opacity(func() float32 {
				p := progress.Get()
				return max(0, min(1, (p-.18)/.82))
			}),
		)
		innerSize = inner.Size()

		inner.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			tok := paintutil.PainterTokens(p.Theme(), dl.tokens.Peek())
			rtl := dl.direction.Peek() == ui.RightToLeft
			railInk := paintutil.Color(p.Theme(), tok.Border.Subtle)
			if dl.surface == SurfaceGrouped {
				// Full-bleed top seam aligns cleanly with the recessed band edges.
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, paintutil.Color(p.Theme(), tok.Border.Hairline), 0)
				railH := max(float32(0), r.H-24)
				if railH > 0 {
					railX := r.X + dl.phStart
					if rtl {
						railX = r.X + r.W - dl.phStart - 2
					}
					p.Fill(ui.Rect{X: railX, Y: r.Y + 12, W: 2, H: railH}, railInk, 1)
				}
			} else {
				railH := max(float32(0), r.H-20)
				if railH > 0 {
					railX := r.X + dl.phStart
					if rtl {
						railX = r.X + r.W - dl.phStart - 2
					}
					p.Fill(ui.Rect{X: railX, Y: r.Y + 8, W: 2, H: railH}, railInk, 1)
				}
			}
		})

		if content != nil {
			inner.Children(content)
		}
		ui.OnCleanup(func() {
			inner = ui.Element{}
		})
	})

	return clip
}
