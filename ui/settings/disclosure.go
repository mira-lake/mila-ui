package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The row and tab strip own their feedback and sizing. Keep the shared
// action stationary so pressing it never scales the content or the focus ring.
func settingsAction(label func() string, disabled func() bool, content func()) ui.Element {
	return button.Button(label, button.Options{
		Style:   button.Style{Variant: button.Quiet, DisabledFunc: disabled, ReduceMotion: true},
		Content: content,
	}).Style(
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
// Keep the palette memoized at the call sites so theme changes settle
// before focus-ring subscribers refresh.
func bindActionRing(el ui.Element, probe *paintutil.HostProbe, tokens ui.Reader[*theme.Tokens], offset func(*theme.Tokens) float32) {
	apply := func() {
		if el.Valid() {
			tok := tokens.Peek()
			tok.ConfigureFocusRing(el, false).FocusRingOffset(offset(tok))
		}
	}
	c := ui.Current()
	previous := probe.Tokens().Override.Peek()
	pending := false
	ui.Watch(tokens.Get, func(_, _ *theme.Tokens) {
		apply()
		current := probe.Tokens().Override.Peek()
		if current == previous {
			return
		}
		previous = current
		if !pending {
			pending = true
			c.Post(func() {
				pending = false
				apply()
			})
		}
	})
}

func renderDisclosureRow(readSurface func() SectionSurface, nested bool, expanded *ui.Signal[bool], o DisclosureRowOptions, content func()) ui.Element {
	c := ui.Current()
	readTitle := readers.Value(o.Title, o.TitleFunc)
	readDesc := readers.Value(o.Description, o.DescriptionFunc)
	readSummary := readers.Value(o.Summary, o.SummaryFunc)
	readModified := readers.Value(o.Modified, o.ModifiedFunc)
	readResetLabel := readers.Value(o.ResetLabel, o.ResetLabelFunc)
	readOwnDis := readers.Value(o.Disabled, o.DisabledFunc)
	readReduce := readers.Value(o.ReduceMotion, o.ReduceMotionFunc)

	ownDisabled := ui.NewMemo(readOwnDis)
	reduced := combineReduce(readReduce)

	localOpen := ui.NewSignal(false)
	activeExpandedMemo := ui.NewMemo(func() *ui.Signal[bool] {
		if o.ExpandedFunc != nil {
			if sig := o.ExpandedFunc(); sig != nil {
				return sig
			}
			return localOpen
		}
		if expanded != nil {
			return expanded
		}
		return localOpen
	})
	isOpenMemo := ui.NewMemo(func() bool {
		return activeExpandedMemo.Get().Get()
	})

	root := ui.Column().DimDisabled(false).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0))
	probe := paintutil.ObserveHost(root)
	tokens := ui.NewMemo(probe.Tokens().Get)
	dirMemo := ui.NewMemo(func() ui.Direction { return mount.Direction(c, root) })
	hostDisabled := ui.NewMemo(func() bool {
		return ownDisabled.Get() || probe.Get()
	})
	root.AccessDisabled(hostDisabled)

	rootInView := root.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	canAnimMemo := ui.NewMemo(func() bool {
		return !hostDisabled.Get() && !reduced.Get() && !winHidden.Get() && winActive.Get() && rootInView.Get()
	})

	initTarget := float32(0)
	if ui.Untrack(isOpenMemo.Get) {
		initTarget = 1
	}
	progress := ui.NewAnimated(initTarget, motion.DisclosureReveal())

	// Drive open/close progress, checking live SyncDisabled so same-frame
	// enable + open animates smoothly while guarded states snap cleanly.
	openInit := false
	ui.Watch(isOpenMemo.Get, func(open, _ bool) {
		target := float32(0)
		if open {
			target = 1
		}
		if !openInit {
			openInit = true
			progress.Jump(target)
			progress.Stop()
			return
		}
		disNow := ownDisabled.Peek() || probe.IsDisabledSync()
		animNow := !disNow && !reduced.Peek() && !winHidden.Peek() && winActive.Peek() && rootInView.Peek()
		if animNow {
			progress.Set(target)
		} else {
			progress.Jump(target)
			progress.Stop()
		}
	})

	// Stop in-flight motion immediately whenever any guard engages.
	ui.Watch(canAnimMemo.Get, func(ok, _ bool) {
		if !ok && !ui.Untrack(progress.Settled) {
			target := float32(0)
			if isOpenMemo.Peek() {
				target = 1
			}
			progress.Jump(target)
			progress.Stop()
		}
	})

	hasSummaryMemo := ui.NewMemo(func() bool { return readSummary() != "" })
	hasDescMemo := ui.NewMemo(func() bool { return readDesc() != "" })
	hasModMemo := ui.NewMemo(readModified)

	root.Children(func() {
		header := ui.Column().
			Disabled(ownDisabled).
			DimDisabled(false).
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(0),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					surf := readSurface()
					if surf == SurfaceGrouped && !tok.Traits.FlatRestingSurfaces {
						return s.Of(
							s.Background(s.Color{}),
							s.Hover(s.Background(tok.Surface.Hover)),
							s.Disabled(s.Background(s.Color{})),
						)
					}
					return s.Background(s.Color{})
				}),
			)
		if !nested {
			attachModifiedGutter(header, tokens, dirMemo, readSurface, readModified, ownDisabled)
		}

		headerHovered := ui.NewSignal(false)
		header.OnHover(func(in bool) { headerHovered.Set(in) })
		rowActiveMemo := ui.NewMemo(func() bool {
			return !hostDisabled.Get() && (headerHovered.Get() || header.FocusWithin())
		})

		renderTrailingMeta := func(hidden bool) {
			right := ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center))
			if hidden {
				right.AccessHidden(true).PassThrough(true).IgnoreInput(true).Style(s.Opacity(0))
			}
			right.Children(func() {
				ui.Show(hasSummaryMemo, func() {
					sum := ui.Text(readSummary).Style(
						s.MaxWidth(96),
						s.MinWidth(0),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.FontWeight(500),
						s.FontFeatures("tnum"),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							ink := tok.Text.Tertiary
							if readModified() {
								ink = tok.Selection.Text
							}
							return s.Of(
								s.FontSize(tok.Typography.Caption),
								s.TextColor(ink),
								s.Disabled(s.TextColor(tok.Disabled.Text)),
							)
						}),
					)
					if !hidden {
						sum.Tooltip(readSummary)
					} else {
						sum.PassThrough(true).IgnoreInput(true)
					}
				})

				chevronIconMemo := ui.NewMemo(func() *ui.SVG {
					if dirMemo.Get() == ui.RightToLeft {
						return icons.ChevronLeft()
					}
					return icons.ChevronRight()
				})
				ic := ui.Icon(chevronIconMemo).AccessHidden(true).Style(
					s.Width(14),
					s.Height(14),
					s.NoShrink(true),
					s.Rotate(func() float32 {
						p := progress.Get()
						if dirMemo.Get() == ui.RightToLeft {
							return -90 * p
						}
						return 90 * p
					}),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						ink := tok.Text.Muted
						if rowActiveMemo.Get() {
							ink = tok.Text.Secondary
						}
						return s.Of(
							s.TextColor(ink),
							s.Disabled(s.TextColor(tok.Disabled.Icon)),
						)
					}),
				)
				if hidden {
					ic.PassThrough(true).IgnoreInput(true)
				}
			})
		}

		var trigger ui.Element
		var leadingSize ui.Reader[ui.Size]

		header.Children(func() {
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
						if o.Leading != nil {
							leading := ui.Row().
								AccessHidden(true).
								Disabled(ownDisabled).
								Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
								Children(o.Leading)
							leadingSize = leading.Size()
						}
						renderTitleLine(c, probe, tokens, readTitle, func() string { return "" }, func() Tone { return ToneNeutral }, readModified, readResetLabel, o.OnReset, nil, ownDisabled, hostDisabled, reduced, rowActiveMemo, true, nested)
					})
					renderTrailingMeta(false)
				})

				ui.Show(hasDescMemo, func() {
					ui.Text(readDesc).Style(
						s.Width(s.Fill),
						s.LineHeight(1.45),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							return s.Of(
								s.FontSize(tok.Typography.Caption),
								s.TextColor(tok.Text.Tertiary),
								s.Disabled(s.TextColor(tok.Disabled.Text)),
							)
						}),
					)
				})
			}

			// Primary flow child: trigger owns full-row sizing, click/hover/focus ring,
			// and comes FIRST in keyboard Tab order.
			trigger = settingsAction(readTitle, ownDisabled.Get, renderTrigger).
				Role(ui.RoleDisclosure).
				Expanded(isOpenMemo).
				Style(
					s.Direction(s.Vertical),
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Align(s.Stretch),
					s.Gap(4),
					s.Cursor(s.CursorPointer),
					s.Disabled(s.Cursor(s.CursorDefault)),
					s.Dynamic(func() s.Attr {
						pv, phStart, phEnd := rowPadding(readSurface(), nested)
						return s.Of(s.PaddingY(pv), s.PaddingStart(phStart), s.PaddingEnd(phEnd))
					}),
				)

			bindActionRing(trigger, probe, tokens, func(tok *theme.Tokens) float32 {
				return -max(tok.Focus.Width, theme.BorderWidthStrong) - 2
			})

			// On OLED black, paint a subtle leading hover bar when hovered & unmodified.
			triggerHovered := ui.NewSignal(false)
			trigger.OnHover(func(in bool) { triggerHovered.Set(in) })
			ui.Watch(triggerHovered.Get, func(_, _ bool) {
				if trigger.Valid() {
					trigger.Repaint()
				}
			})
			trigger.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if p.Disabled() || ownDisabled.Peek() || ui.Untrack(readModified) {
					return
				}
				if !trigger.Valid() || !triggerHovered.Peek() {
					return
				}
				tok := paintTokens(p, tokens)
				if !tok.Traits.StrokeElevation {
					return
				}
				surf := ui.Untrack(readSurface)
				pv, _, _ := rowPadding(surf, nested)
				rtl := dirMemo.Peek() == ui.RightToLeft
				insetY := min(pv, r.H*0.24)
				h := max(float32(0), r.H-insetY*2)
				if h <= 0 {
					return
				}
				x := r.X + 1.5
				if rtl {
					x = r.X + r.W - 3
				}
				if surf == SurfaceFlat {
					if rtl {
						x = r.X + r.W - 1.5
					} else {
						x = r.X
					}
				}
				p.Fill(ui.Rect{X: x, Y: r.Y + insetY, W: 1.5, H: h}, resolveColor(p, tok.Border.Control), 0.75)
			})

			triggerGuard := mount.GuardPress(trigger, probe, mount.OwnerGeneration(activeExpandedMemo.Get), hostDisabled.Peek)
			trigger.OnClick(func() {
				if !triggerGuard.AllowClick() {
					return
				}
				sig := activeExpandedMemo.Peek()
				sig.Set(!sig.Peek())
			})

			// Sibling overlay (mounted only when Modified): places the interactive
			// inline reset button at the exact title-adjacent coordinate without
			// nesting interactive controls inside trigger, keeping trigger 1st and
			// reset 2nd in keyboard Tab order.
			ui.Show(hasModMemo, func() {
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
						s.Dynamic(func() s.Attr {
							pv, phStart, phEnd := rowPadding(readSurface(), nested)
							return s.Of(
								s.PaddingY(pv),
								s.PaddingStart(phStart),
								s.PaddingEnd(phEnd),
								s.MinHeight(20+pv*2),
							)
						}),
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
						if o.Leading != nil && leadingSize != nil {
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
						renderOverlayResetLine(c, probe, tokens, readTitle, readResetLabel, o.OnReset, ownDisabled, hostDisabled, reduced, rowActiveMemo, nested)
					})
					renderTrailingMeta(true)
				})
			})
		})

		// Keep the hidden subtree mounted so editors retain native undo and selection.
		bodyDisabledMemo := ui.NewMemo(func() bool {
			return !isOpenMemo.Get() || ownDisabled.Get()
		})
		bodyDimDisabledMemo := ui.NewMemo(func() bool {
			return isOpenMemo.Get() && ownDisabled.Get()
		})
		bodyAccessHiddenMemo := ui.NewMemo(func() bool {
			return !isOpenMemo.Get()
		})
		bodyHiddenMemo := ui.NewMemo(func() bool {
			return content == nil || (!isOpenMemo.Get() && progress.Get() == 0)
		})

		var inner ui.Element
		var innerSize ui.Reader[ui.Size]

		clip := ui.Column().
			Disabled(bodyDisabledMemo).
			DimDisabled(ui.Untrack(bodyDimDisabledMemo.Get)).
			AccessHidden(bodyAccessHiddenMemo).
			Hidden(bodyHiddenMemo).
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

		// Return focus to trigger when closing while focus sits inside body.
		ui.Watch(bodyDimDisabledMemo.Get, func(dim, _ bool) {
			if clip.Valid() {
				clip.DimDisabled(dim)
			}
		})
		ui.Watch(isOpenMemo.Get, func(open, prev bool) {
			if prev && !open && !ownDisabled.Peek() && !probe.IsDisabledSync() && clip.Valid() && ui.Untrack(clip.FocusWithin) && trigger.Valid() {
				trigger.Focus()
			}
		})

		clip.Children(func() {
			inner = ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.NoShrink(true),
				s.Gap(10),
				s.Opacity(func() float32 {
					p := progress.Get()
					return max(0, min(1, (p-.18)/.82))
				}),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					surf := readSurface()
					_, phStart, phEnd := rowPadding(surf, nested)
					attrs := []s.Attr{
						s.PaddingTop(8),
						s.PaddingBottom(10),
						s.PaddingStart(phStart + 14),
						s.PaddingEnd(phEnd),
					}
					if surf == SurfaceGrouped {
						attrs = append(attrs, s.Background(tok.Surface.Inset))
					} else {
						attrs = append(attrs, s.Background(s.Color{}))
					}
					return s.Of(attrs...)
				}),
			)
			innerSize = inner.Size()

			inner.DrawOver(func(p *ui.Painter, r ui.Rect) {
				tok := paintTokens(p, tokens)
				surf := ui.Untrack(readSurface)
				_, phStart, _ := rowPadding(surf, nested)
				rtl := dirMemo.Peek() == ui.RightToLeft
				railInk := resolveColor(p, tok.Border.Subtle)
				if surf == SurfaceGrouped {
					// Full-bleed top seam aligns cleanly with the recessed band edges.
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, resolveColor(p, tok.Border.Hairline), 0)
					railH := max(float32(0), r.H-24)
					if railH > 0 {
						railX := r.X + phStart
						if rtl {
							railX = r.X + r.W - phStart - 2
						}
						p.Fill(ui.Rect{X: railX, Y: r.Y + 12, W: 2, H: railH}, railInk, 1)
					}
				} else {
					railH := max(float32(0), r.H-20)
					if railH > 0 {
						railX := r.X + phStart
						if rtl {
							railX = r.X + r.W - phStart - 2
						}
						p.Fill(ui.Rect{X: railX, Y: r.Y + 8, W: 2, H: railH}, railInk, 1)
					}
				}
			})

			if content != nil {
				inner.Children(content)
			}
		})
	})

	return root
}
