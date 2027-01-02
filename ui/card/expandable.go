package card

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// OverviewStyle selects the presentation of an always-visible card overview.
type OverviewStyle uint8

const (
	// OverviewInline keeps the overview on the header's surface.
	OverviewInline OverviewStyle = iota
	// OverviewStrip gives the overview its own inset, surface and top divider.
	// Its controls remain independent of the header disclosure.
	OverviewStrip
)

// ExpandableCardOptions describes a reusable information panel. Title and
// Description are caller-localized. Leading optionally replaces Icon with a
// noninteractive custom leading indicator. Summary is short, noninteractive
// metadata; Actions builds independent header controls. Overview stays visible
// when the details fold, for readouts that must remain available. Footer stays
// visible below details for an operation status. Width and ExpandedWidth are
// optional width caps; zero fills the host. Omit ExpandedWidth to keep a stable
// column. No slot performs library-owned I/O. Flat selects a compact,
// transparent section with only a bottom divider, for continuous stacks. Its
// summary follows the title; its arrow defaults to the end. Flat sections use
// Width and ignore ExpandedWidth. Disable the card using native Element.Disabled
// on the returned element or an ancestor container, and configure reduced motion
// via theme.WithReducedMotion or motion.Adopt.
type ExpandableCardOptions struct {
	// Title sets the primary single-line heading text.
	Title prop.Text
	// Description sets optional secondary supporting text beneath Title.
	Description prop.Text
	// Icon optionally renders a leading glyph when Leading is nil.
	Icon *ui.SVG

	// Leading optionally replaces Icon with a noninteractive leading slot.
	Leading func()
	// Summary optionally renders short, noninteractive header metadata.
	Summary func()
	// Actions optionally renders independent interactive header controls.
	Actions func()
	// Overview optionally renders always-visible summary content below the header.
	Overview func()
	// Footer optionally renders always-visible status content below details.
	Footer func()

	// Width sets an optional width cap in DIP; non-positive fills the host.
	Width float32
	// ExpandedWidth sets an optional expanded width cap in DIP for framed cards.
	ExpandedWidth float32

	// Flat selects a compact, frameless section with a bottom divider.
	Flat bool
	// OverviewStyle applies to a non-nil Overview in a framed card. Flat sections
	// retain their existing presentation. The zero value is OverviewInline.
	OverviewStyle OverviewStyle
	// LeadingDisclosure places the disclosure before the title in flat sections.
	LeadingDisclosure bool
	// RevealActions keeps the header actions' layout slots but reveals them only
	// on header hover or focus within. Leave false while an action is active.
	RevealActions bool
}

var expandableColorTrans = motion.ColorTransition(theme.DurationFast)

// ExpandableCard composes a native disclosure, retained details and the shared
// information-panel appearance. Keep expanded with the original object/window;
// nil keeps the panel open without a disclosure. Folded children retain native
// state but cannot receive input or accessibility focus. Escape closes from
// inside the card and returns focus to its header.
func ExpandableCard(expanded *ui.Signal[bool], o ExpandableCardOptions, content func()) ui.Element {
	c := ui.Current()
	alive := true

	hasContent := content != nil
	reduced := motion.Reduced()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	planMemo := ui.NewMemoFunc(func() *cardcore.ExpandablePlan {
		isExp := expanded != nil && expanded.Get()
		value := cardcore.PlanExpandable(cardcore.ExpandableInput{
			Flat:              o.Flat,
			HasExpanded:       expanded != nil,
			Expanded:          isExp,
			HasContent:        hasContent,
			LeadingDisclosure: o.LeadingDisclosure,
			Width:             o.Width,
			ExpandedWidth:     o.ExpandedWidth,
		})
		return &value
	}, func(a, b *cardcore.ExpandablePlan) bool { return *a == *b })

	initial := planMemo.Peek()
	disclosable := initial.Disclosable
	closedMemo := ui.NewMemo(func() bool { return planMemo.Get().Closed })

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(0),
		s.Overflow(s.Clip),
	).Role(ui.RoleGroup)
	tokens := paintutil.ObserveTheme(root)
	hostDisabled, syncDisabled := mount.ObserveHostDisabled(root)
	dirReader := mount.WatchDirection(c, root)
	inView := root.InView(ui.InViewOptions{})
	syncUnavailable := func() bool {
		return syncDisabled() || winHidden.Peek()
	}

	// Give the parent the current width so it can align the card and its
	// siblings together, including when the host itself changes size.
	var widthAnim *ui.Animated
	switch {
	case expanded != nil && initial.AnimateWidth:
		widthAnim = ui.NewAnimated(initial.TargetWidth, ui.Animation{Duration: theme.DurationNormal})
		ui.OnCleanup(widthAnim.Stop)
		root.Style(s.Width(widthAnim.Get), s.MaxWidth(s.Percent(100)))
	case expanded != nil && !o.Flat && !kernelbase.PosFinite32(o.Width) && kernelbase.PosFinite32(o.ExpandedWidth):
		// A filling width has no numeric endpoint to interpolate.
		root.Style(s.Dynamic(func() s.Attr {
			plan := planMemo.Get()
			if plan.ApplyWidth {
				return s.Of(s.Width(s.Px(plan.TargetWidth)), s.MaxWidth(s.Percent(100)))
			}
			return s.Of(s.Width(s.Fill), s.MaxWidth(s.Auto))
		}))
	case initial.ApplyWidth:
		root.Style(s.Width(s.Px(initial.TargetWidth)), s.MaxWidth(s.Percent(100)))
	}

	if o.Flat {
		root.Style(
			s.Padding(6, 0),
			s.Background(s.Transparent),
			s.BorderWidth(0, 0, 1, 0),
			paintutil.BorderSubtle(tokens),
			s.Radius(0),
			s.Shadow(s.BoxShadow{}),
		)
	} else {
		root.Style(s.Padding(0), paintutil.Panel(tokens))
		if o.Overview != nil && o.OverviewStyle == OverviewStrip {
			// In Light appearance, elevate the framed card header to Surface.Raised
			// so the header, recessed OverviewStrip (Surface.Inset), and
			// collapsible details (Surface.Subtle) preserve three-tier hierarchy.
			root.Style(s.Background(func() s.Color {
				return tokens.Get().Surface.Card
			}))
		}
		root.Style(s.Shadow(func() []s.BoxShadow {
			return []s.BoxShadow{tokens.Get().Shadow.Subtle.BoxShadow()}
		}))
	}

	var progressAnim *ui.Animated
	if disclosable {
		progressAnim = ui.NewAnimated(initial.ReducedProgress, motion.DisclosureReveal())
		ui.OnCleanup(progressAnim.Stop)
	}

	if progressAnim != nil || widthAnim != nil {
		type target struct {
			width, progress float32
			instant         bool
		}
		readers.WatchAny(func() any {
			plan := planMemo.Get()
			instant := reduced.Get() || hostDisabled.Get() || winHidden.Get() || !winActive.Get() || !inView.Get()
			return target{plan.TargetWidth, plan.ReducedProgress, instant}
		}, func(nextRaw, prevRaw any) {
			if !alive {
				return
			}
			next := nextRaw.(target)
			instant := prevRaw == nil || next.instant || syncDisabled()
			if progressAnim != nil {
				moveExpandable(progressAnim, next.progress, instant)
			}
			if widthAnim != nil {
				moveExpandable(widthAnim, next.width, instant)
			}
		})
	}

	var (
		trigger          ui.Element
		clip             ui.Element
		parkAnchor       ui.Element
		escapeWantReturn bool
	)
	ui.OnCleanup(func() {
		alive = false
		escapeWantReturn = false
		root = ui.Element{}
		trigger = ui.Element{}
		clip = ui.Element{}
		parkAnchor = ui.Element{}
	})

	if disclosable {
		var escape mount.EscapePress
		root.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || ev.Key != ui.KeyEscape {
				return false
			}
			if syncUnavailable() || !expanded.Peek() {
				return false
			}
			if ev.Repeat {
				return true
			}
			escapeWantReturn = true
			c.Post(func() { escapeWantReturn = false })
			escape.Take()
			expanded.Set(false)
			return true
		})
		escape.Bind(root)
	}

	root.Children(func() {
		headerHover := overlay.NewHoverHub()
		headerPad := s.Padding(0)
		if o.Flat {
			// The native focus ring extends four DIPs beyond the trigger.
			headerPad = s.Padding(0, 4)
		}
		header := ui.Box().Style(
			s.Columns(s.Repeat(1, s.Fr(1))),
			s.Width(s.Fill),
			s.MinWidth(0),
			headerPad,
		).OnHover(func(in bool) { headerHover.Dispatch(in) })

		triggerHovered := ui.NewSignal(false).OwnedWrite()

		header.Children(func() {
			if disclosable {
				trigger = ui.Row().Focusable().Style(
					s.ColumnStart(1),
					s.RowStart(1),
					s.Width(s.Fill),
					s.NoShrink(true),
				).Role(ui.RoleDisclosure).Expanded(expanded.Get)
				trigger.OnKey(mount.RepeatActivation)
				mount.BindLabel(trigger, o.Title)

				trigger.OnHover(func(in bool) {
					if alive && triggerHovered.Peek() != in {
						triggerHovered.Set(in)
					}
				})

				ui.Effect(func() {
					tok := tokens.Get()
					if !trigger.Valid() {
						return
					}
					tok.ConfigureFocusRing(trigger, false)
					if !o.Flat {
						// Keep the native ring inside the clipped card frame.
						trigger.FocusRingOffset(-max(tok.Focus.Width, 2) - 2)
					}
				})

				mount.BindGuardedClick(trigger, func() bool {
					return !syncUnavailable()
				}, func() {
					expanded.Set(!expanded.Peek())
				})

				trigger.Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					red := reduced.Get()

					attrs := []s.Attr{
						s.Cursor(s.CursorPointer),
						s.Background(s.Transparent),
						s.Hover(s.Background(tok.Surface.Hover)),
						s.Pressed(s.Background(tok.Surface.Pressed)),
						s.Disabled(s.Cursor(s.CursorDefault), s.Background(s.Transparent)),
					}
					if o.Flat {
						attrs = append(attrs, s.Radius(tok.Radius.Control))
					} else {
						attrs = append(attrs, s.Radius(0))
					}
					if !red {
						attrs = append(attrs, ui.Animate(expandableColorTrans))
					}
					return s.Of(attrs...)
				}))
			} else {
				trigger = ui.Row().Style(
					s.ColumnStart(1),
					s.RowStart(1),
					s.Width(s.Fill),
					s.Cursor(s.CursorDefault),
					s.Background(s.Transparent),
				)
				if o.Flat {
					trigger.Style(paintutil.ControlRadius(tokens))
				}
			}

			// A pending description must not suspend disclosure or its motion.
			trigger.Style(s.MinHeight(initial.HeaderMinHeight))
			if o.Description != nil {
				trigger.Style(s.MinHeight(func() float32 {
					return cardcore.PlanExpandable(cardcore.ExpandableInput{
						Flat: o.Flat, HasDescription: o.Description() != "",
					}).HeaderMinHeight
				}))
			}

			facePad := s.Padding(8, theme.SpaceControl)
			if o.Flat {
				facePad = s.Padding(4, 8)
			}
			face := ui.Row().Style(
				s.ColumnStart(1),
				s.RowStart(1),
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(theme.SpaceInline),
				s.Align(s.Center),
				facePad,
			).HitTest(paintutil.NoHit)

			face.Children(func() {
				if disclosable && initial.LeadingArrow {
					expandableCardArrow(progressAnim, trigger, triggerHovered, o.Flat, true, dirReader, tokens)
				}

				if o.Leading != nil {
					leadingMargin := s.MarginEnd(theme.SpaceInline)
					if o.Flat {
						leadingMargin = s.MarginEnd(0)
					}
					ui.Row().Style(
						s.NoShrink(true),
						s.Align(s.Center),
						s.Justify(s.Center),
						leadingMargin,
					).IgnoreInput(true).AccessHidden(true).Children(o.Leading)
				} else if o.Icon != nil {
					iconStyle := s.Of(
						s.Width(theme.IconDefault),
						s.Height(theme.IconDefault),
						paintutil.TertiaryText(tokens),
						s.MarginEnd(theme.SpaceInline),
					)
					if o.Flat {
						iconStyle = s.Of(
							s.Width(theme.IconSmall),
							s.Height(theme.IconSmall),
							paintutil.MutedText(tokens),
						)
					}
					ui.Icon(o.Icon).Style(s.NoShrink(true), iconStyle).IgnoreInput(true).AccessHidden(true)
				}

				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceMicro)).IgnoreInput(true).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Center)).Children(func() {
						titleStyle := s.Of(paintutil.BodySize(tokens), s.FontWeight(s.Medium))
						if o.Flat {
							titleStyle = s.Of(paintutil.LabelSize(tokens), s.FontWeight(s.Semibold))
						}
						mount.Text(o.Title, s.MinWidth(0), s.SingleLine(true), titleStyle)
						if o.Flat && o.Summary != nil {
							expandableCardSummary(o.Summary, true, tokens)
						}
					})
					if o.Description != nil {
						desc := o.Description
						ui.Text(desc).Style(
							s.MinWidth(0),
							s.SingleLine(true),
							paintutil.Caption(tokens),
						).Hidden(true).Hidden(func() bool { return desc() == "" })
					}
				})

				if !o.Flat && o.Summary != nil {
					expandableCardSummary(o.Summary, false, tokens)
				}

				if o.Actions != nil {
					actionsRow := ui.Row().Style(
						s.NoShrink(true),
						s.Gap(theme.SpaceMicro),
					).HitTest(paintutil.NoHit)
					actionsRow.Children(o.Actions)
					if o.RevealActions {
						overlay.ApplyActionReveal(header, actionsRow, overlay.ActionRevealOptions{
							HoverHub:           headerHover,
							ReduceMotionReader: reduced,
						})
					}
				}

				if disclosable && initial.TrailingArrow {
					expandableCardArrow(progressAnim, trigger, triggerHovered, o.Flat, false, dirReader, tokens)
				}
			})
		})

		if o.Overview != nil {
			var ovStyle s.Attr
			switch {
			case o.Flat:
				ovStyle = s.Of(s.Padding(2, theme.SpaceControl, 6), s.Gap(8), s.Background(s.Transparent))
			case o.OverviewStyle == OverviewStrip:
				ovStyle = s.Of(s.Padding(8, theme.SpaceControl), s.Gap(theme.SpaceInline), paintutil.SurfaceInset(tokens))
			default:
				ovStyle = s.Of(s.Padding(0, theme.SpaceControl, theme.SpaceControl), s.Gap(theme.SpaceInline), s.Background(s.Transparent))
			}
			overview := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), ovStyle)
			if !o.Flat && o.OverviewStyle == OverviewStrip {
				applyTopHairline(overview, tokens)
				bindTokenRepaint(overview, &alive, tokens)
			}
			overview.Children(o.Overview)
		}

		if hasContent {
			if disclosable {
				parkAnchor = mount.FocusAnchor(ui.Box().Style(s.Position(s.Absolute), s.Size(0)).AccessHidden(true))
				mount.IgnoreInheritedRepeat(parkAnchor)
			}
			// Details stay mounted while folded so child native state is preserved,
			// while Disabled + AccessHidden prevent focus and input.
			clip = ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.NoShrink(true),
				s.Gap(0),
				s.Overflow(s.ClipY),
			).DimDisabled(false)

			var clipFocusedWithoutLeave bool
			clearPark := func() {
				if parkAnchor.Valid() && ui.Untrack(parkAnchor.Focused) {
					mount.Blur(parkAnchor)
				}
			}
			finishFoldFocus := func() {
				if !alive || !closedMemo.Peek() {
					clearPark()
					return
				}
				fromEscape := escapeWantReturn
				escapeWantReturn = false
				parked := parkAnchor.Valid() && ui.Untrack(parkAnchor.Focused)
				if !trigger.Valid() || syncUnavailable() || !winActive.Peek() || winHidden.Peek() {
					if parked {
						mount.Blur(parkAnchor)
					}
					return
				}
				if parked {
					trigger.Focus(ui.FocusOptions{PreventScroll: true})
					return
				}
				if root.Valid() && ui.Untrack(root.FocusWithin) &&
					(fromEscape || (clip.Valid() && ui.Untrack(clip.FocusWithin))) {
					trigger.Focus(ui.FocusOptions{PreventScroll: true})
				}
			}

			if disclosable {
				clip.OnFocusLeave(func() {
					clipFocusedWithoutLeave = false
				})
				withinMounted := false
				ui.WatchFunc(clip.FocusWithin, func(within, prev bool) {
					if !withinMounted {
						withinMounted = true
						clipFocusedWithoutLeave = within
						return
					}
					if !alive {
						return
					}
					if within {
						clipFocusedWithoutLeave = true
						return
					}
					had := clipFocusedWithoutLeave
					clipFocusedWithoutLeave = false
					if !prev || !had || expanded.Peek() {
						return
					}
					if !syncUnavailable() && winActive.Peek() && !winHidden.Peek() &&
						!c.FocusInOverlay() && !ui.Untrack(c.Root().FocusWithin) && parkAnchor.Valid() {
						parkAnchor.Focus(ui.FocusOptions{PreventScroll: true})
					}
				}, nil)
			}

			var inner ui.Element
			clip.Children(func() {
				innerStyle := s.Of(s.Padding(theme.SpaceControl), s.Gap(theme.SpaceInline), paintutil.SurfaceSubtle(tokens))
				if o.Flat {
					innerStyle = s.Of(s.Padding(2, theme.SpaceControl, 8), s.Gap(8), s.Background(s.Transparent))
				}
				inner = ui.Column().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.NoShrink(true),
					innerStyle,
				)
				if disclosable {
					inner.Style(ui.LiveOpacity(func() float32 {
						return cardcore.ResolveExpandableDetail(true, closedMemo.Get(), progressAnim.Get(), 0).InnerOpacity
					}))
				}
				if !o.Flat {
					applyTopHairline(inner, tokens)
					bindTokenRepaint(inner, &alive, tokens)
				}
				inner.Children(content)
				if disclosable {
					openAfterMounted := false
					ui.Watch(expanded.Get, func(next, prev bool) {
						if !openAfterMounted {
							openAfterMounted = true
							return
						}
						if !alive {
							return
						}
						if next {
							clearPark()
							return
						}
						if prev && clipFocusedWithoutLeave && clip.Valid() && !ui.Untrack(clip.FocusWithin) &&
							!syncUnavailable() && winActive.Peek() && !winHidden.Peek() &&
							!c.FocusInOverlay() && !ui.Untrack(c.Root().FocusWithin) && parkAnchor.Valid() {
							clipFocusedWithoutLeave = false
							parkAnchor.Focus(ui.FocusOptions{PreventScroll: true})
						}
					})
					// Run fold disabling and focus return in a child reactive owner
					// so content Watches observe live focus before fold settlement
					// while user content preserves outer Dynamic signal tracking.
					ui.Show(func() bool { return true }, func() {
						preCloseMounted := false
						ui.Watch(planMemo.Get, func(plan, prev *cardcore.ExpandablePlan) {
							if !preCloseMounted {
								preCloseMounted = true
								return
							}
							if !alive || plan == nil {
								return
							}
							if !plan.Closed {
								clearPark()
								return
							}
							if (prev == nil || !prev.Closed) && clip.Valid() && ui.Untrack(clip.FocusWithin) &&
								!syncUnavailable() && winActive.Peek() && !winHidden.Peek() && parkAnchor.Valid() {
								parkAnchor.Focus(ui.FocusOptions{PreventScroll: true})
							}
						})
						clip.AccessHidden(closedMemo.Get).Hidden(func() bool {
							return cardcore.ResolveExpandableDetail(true, closedMemo.Get(), progressAnim.Get(), 0).HideDetails
						}).Disabled(closedMemo.Get)
						closedAfter := ui.NewMemo(closedMemo.Get)
						closedMounted := false
						ui.Watch(closedAfter.Get, func(closed, prevClosed bool) {
							if !closedMounted {
								closedMounted = true
								return
							}
							if !alive || !closed || prevClosed {
								clearPark()
								return
							}
							finishFoldFocus()
						})
					})
				}
			})
			if disclosable {
				innerSize := inner.Size()
				clip.Style(s.Height(func() s.Length {
					p := progressAnim.Get()
					if p >= 1 {
						return s.Auto
					}
					h := innerSize.Get().Height
					frame := cardcore.ResolveExpandableDetail(true, closedMemo.Get(), p, h)
					if !frame.ApplyClipHeight {
						return s.Auto
					}
					return s.Px(frame.ClipHeight)
				}))
			}
		}

		if o.Footer != nil {
			footerStyle := s.Of(s.Padding(0, theme.SpaceControl, theme.SpaceControl), s.Gap(theme.SpaceInline))
			if o.Flat {
				footerStyle = s.Of(s.Padding(4, theme.SpaceControl, 6), s.Gap(8))
			}
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), footerStyle).Children(o.Footer)
		}
	})
	return root
}

func moveExpandable(anim *ui.Animated, target float32, instant bool) {
	if instant {
		paintutil.Snap(anim, target)
	} else if anim.Target() != target || (ui.Untrack(anim.Settled) && anim.Peek() != target) {
		anim.Set(target)
	}
}

func expandableCardArrow(
	progress *ui.Animated,
	trigger ui.Element,
	triggerHovered ui.Reader[bool],
	flat, leading bool,
	dirReader ui.Reader[ui.Direction],
	tokens ui.Reader[*theme.Tokens],
) {
	ui.OnCleanup(func() { trigger = ui.Element{} })
	draw := func() {
		iconFn := func() *ui.SVG {
			useLeft, _ := cardcore.ExpandableChevron(flat, dirReader.Get() == ui.RightToLeft, 0)
			if useLeft {
				return icons.ChevronLeft()
			}
			return icons.ChevronRight()
		}
		var lookAttr s.Attr
		if flat {
			lookAttr = s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				ink := tok.Text.Muted
				if triggerHovered.Get() || (trigger.Valid() && trigger.FocusVisible()) {
					ink = tok.Text.Secondary
				}
				return s.Of(s.Width(12), s.Height(12), s.TextColor(ink))
			})
		} else {
			lookAttr = s.Of(s.Width(theme.IconSmall), s.Height(theme.IconSmall), paintutil.TertiaryText(tokens))
		}
		ui.Icon(iconFn).Style(
			s.NoShrink(true),
			lookAttr,
			ui.LivePose(func() s.Transform {
				_, rot := cardcore.ExpandableChevron(flat, dirReader.Get() == ui.RightToLeft, progress.Get())
				return s.Transform{Rotate: rot}
			}),
		).IgnoreInput(true).AccessHidden(true)
	}

	if leading {
		// Match the compact list's 14-DIP marker slot, not the glyph's bounds.
		ui.Box().Style(
			s.Width(14),
			s.Height(14),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
		).IgnoreInput(true).AccessHidden(true).Children(draw)
		return
	}
	draw()
}

func expandableCardSummary(summary func(), flat bool, tokens ui.Reader[*theme.Tokens]) {
	var sizeAttr s.Attr
	if flat {
		sizeAttr = s.Of(s.MaxWidth(s.Percent(35)), s.NoShrink(true))
	} else {
		sizeAttr = s.Of(s.MaxWidth(s.Percent(45)), s.Shrink(1))
	}
	ui.Row().Style(
		s.MinWidth(0),
		s.Gap(theme.SpaceMicro),
		paintutil.MutedCaption(tokens),
		sizeAttr,
	).IgnoreInput(true).Children(summary)
}
