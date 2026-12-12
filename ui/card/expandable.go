package card

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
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
// Width and ignore ExpandedWidth. Reactive *Func overrides take precedence over
// their static counterparts and never fall back to static values when returning
// nil.
type ExpandableCardOptions struct {
	// ExpandedFunc optionally supplies the disclosure signal reactively when
	// non-nil, overriding the expanded argument passed to ExpandableCard.
	// Returning nil keeps the panel open without a disclosure.
	ExpandedFunc func() *ui.Signal[bool]

	Title           string
	TitleFunc       func() string
	Description     string
	DescriptionFunc func() string
	Icon            *ui.SVG
	IconFunc        func() *ui.SVG

	Leading      func()
	LeadingFunc  func() func()
	Summary      func()
	SummaryFunc  func() func()
	Actions      func()
	ActionsFunc  func() func()
	Overview     func()
	OverviewFunc func() func()
	Footer       func()
	FooterFunc   func() func()
	// ContentFunc optionally supplies the details slot builder reactively when
	// non-nil, overriding the content argument passed to ExpandableCard.
	ContentFunc func() func()

	Width             float32
	WidthFunc         func() float32
	ExpandedWidth     float32
	ExpandedWidthFunc func() float32

	Flat     bool
	FlatFunc func() bool
	// OverviewStyle applies to a non-nil Overview in a framed card. Flat sections
	// retain their existing presentation. The zero value is OverviewInline.
	OverviewStyle     OverviewStyle
	OverviewStyleFunc func() OverviewStyle
	// LeadingDisclosure places the disclosure before the title in flat sections.
	LeadingDisclosure     bool
	LeadingDisclosureFunc func() bool
	// RevealActions keeps the header actions' layout slots but reveals them only
	// on header hover or focus within. Leave false while an action is active.
	RevealActions     bool
	RevealActionsFunc func() bool
	// Disabled makes the card and its interactive slots unavailable.
	Disabled     bool
	DisabledFunc func() bool
	// ReduceMotion disables disclosure and width expansion transitions in addition to system settings.
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

var (
	expandableWidthTrans = &ui.Transition{Width: true, Animation: ui.Animation{Duration: theme.DurationNormal}}
	expandableColorTrans = motion.ColorTransition(theme.DurationFast)
)

// ExpandableCard composes a native disclosure, retained details and the shared
// information-panel appearance. Keep expanded with the original object/window;
// nil keeps the panel open without a disclosure. Folded children retain native
// state but cannot receive input or accessibility focus. Escape closes from
// inside the card and returns focus to its header.
func ExpandableCard(expanded *ui.Signal[bool], o ExpandableCardOptions, content func()) ui.Element {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	var (
		expandedVersioned ui.Reader[mount.Owner[*ui.Signal[bool]]]
		expandedReader    ui.Reader[*ui.Signal[bool]]
	)
	if o.ExpandedFunc != nil {
		expandedVersioned = mount.TrackOwner(o.ExpandedFunc)
		expandedReader = ui.NewMemo(func() *ui.Signal[bool] { return expandedVersioned.Get().Value })
	} else {
		expandedVersioned = mount.StaticOwner(expanded)
		expandedReader = ui.NewSignal(expanded)
	}

	readTitle, _ := readers.Option(o.Title, o.TitleFunc)
	readDesc, _ := readers.Option(o.Description, o.DescriptionFunc)
	readIcon, _ := readers.Option(o.Icon, o.IconFunc)
	readLeading, leadingDyn := readers.SlotSource(o.Leading, o.LeadingFunc)
	readSummary, summaryDyn := readers.SlotSource(o.Summary, o.SummaryFunc)
	readActions, actionsDyn := readers.SlotSource(o.Actions, o.ActionsFunc)
	readOverview, overviewDyn := readers.SlotSource(o.Overview, o.OverviewFunc)
	readFooter, footerDyn := readers.SlotSource(o.Footer, o.FooterFunc)
	readContent, contentDyn := readers.SlotSource(content, o.ContentFunc)
	readWidth, _ := readers.Option(o.Width, o.WidthFunc)
	readExpandedWidth, _ := readers.Option(o.ExpandedWidth, o.ExpandedWidthFunc)
	readFlat, flatDyn := readers.Option(o.Flat, o.FlatFunc)
	readOverviewStyle, _ := readers.Option(o.OverviewStyle, o.OverviewStyleFunc)
	readLeadingDisc, leadingDiscDyn := readers.Option(o.LeadingDisclosure, o.LeadingDisclosureFunc)
	readRevealActions, _ := readers.Option(o.RevealActions, o.RevealActionsFunc)
	readOwnDisabled, disOptDyn := readers.Option(o.Disabled, o.DisabledFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	planMemo := ui.NewMemo(func() cardcore.ExpandablePlan {
		exp := expandedReader.Get()
		isExp := exp != nil && exp.Get()
		return cardcore.PlanExpandable(cardcore.ExpandableInput{
			Flat:              readFlat(),
			HasExpanded:       exp != nil,
			Expanded:          isExp,
			HasContent:        readContent().Build != nil,
			HasDescription:    readDesc() != "",
			LeadingDisclosure: readLeadingDisc(),
			Width:             readWidth(),
			ExpandedWidth:     readExpandedWidth(),
		})
	})

	hasContentMemo := ui.NewMemo(func() bool { return readContent().Build != nil })
	closedMemo := ui.NewMemo(func() bool { return planMemo.Get().Closed })
	disclosableMemo := ui.NewMemo(func() bool { return planMemo.Get().Disclosable })

	// Returned root never binds internal Disabled so caller-chained .Disabled(true)
	// stays strictly independent from internal DisabledFunc updates.
	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(0),
		s.Overflow(s.Clip),
	).Role(ui.RoleGroup)
	if disOptDyn {
		root.AccessDisabled(readOwnDisabled)
	} else if o.Disabled {
		root.AccessDisabled(true)
	}

	probe := paintutil.NewHostProbe(false, nil, nil)
	probe.AttachLeaf(root)
	tokens := probe.Tokens()
	dirReader := mount.WatchDirection(c, root)
	inView := root.InView(ui.InViewOptions{})

	ownDisReader := ui.NewMemo(readOwnDisabled)
	syncDisabled := func() bool {
		return ui.Untrack(readOwnDisabled) || probe.IsDisabledSync()
	}
	syncUnavailable := func() bool {
		return syncDisabled() || winHidden.Peek()
	}

	root.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		plan := planMemo.Get()
		flat := readFlat()
		hasOv := readOverview().Build != nil
		ovStyle := readOverviewStyle()
		red := reduced.Get()

		var widthAttr s.Attr
		if plan.ApplyWidth {
			widthAttr = s.Of(s.Width(s.Px(plan.TargetWidth)), s.MaxWidth(s.Percent(100)))
		} else {
			widthAttr = s.Of(s.Width(s.Fill), s.MaxWidth(s.Auto))
		}
		var transAttr s.Attr
		if plan.AnimateWidth && !red {
			transAttr = ui.Animate(expandableWidthTrans)
		}
		if flat {
			return s.Of(
				widthAttr,
				transAttr,
				s.Padding(6, 0),
				s.Background(s.Transparent),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(tok.Border.Subtle),
				s.Radius(0),
				s.Shadow(s.BoxShadow{}),
			)
		}
		bgAttr := s.Attr{}
		// In Moon Light, elevate the framed card header to Surface.Raised
		// so the header, recessed OverviewStrip (Surface.Inset), and
		// collapsible details (Surface.Subtle) preserve three-tier hierarchy.
		if tok.Mode == theme.AppearanceLight && hasOv && ovStyle == OverviewStrip {
			bgAttr = s.Background(tok.Surface.Raised)
		}
		return s.Of(
			widthAttr,
			transAttr,
			s.Padding(0),
			tok.PanelStyle(),
			bgAttr,
			tok.Shadow.Subtle.Attr(),
		)
	}))

	initProgress := float32(1)
	if ui.Untrack(closedMemo.Get) {
		initProgress = 0
	}
	progressAnim := ui.NewAnimated(initProgress, motion.DisclosureReveal())
	ui.OnCleanup(progressAnim.Stop)

	expDisWatch := newSyncDisableWatcher(
		&alive,
		func() bool { return !ui.Untrack(progressAnim.Settled) },
		syncDisabled,
		func() { paintutil.Snap(progressAnim, progressAnim.Target()) },
	)

	type progressInput struct {
		target  float32
		instant bool
	}
	progInit := false
	readers.WatchSnapshot(func() progressInput {
		target := float32(1)
		if closedMemo.Get() {
			target = 0
		}
		instant := reduced.Get() || ownDisReader.Get() || winHidden.Get() || !winActive.Get() || !inView.Get()
		return progressInput{target: target, instant: instant}
	}, func(in, _ progressInput) {
		if !alive {
			return
		}
		if !progInit || in.instant || syncDisabled() {
			progInit = true
			paintutil.Snap(progressAnim, in.target)
			return
		}
		if progressAnim.Target() != in.target || (ui.Untrack(progressAnim.Settled) && progressAnim.Peek() != in.target) {
			progressAnim.Set(in.target)
			expDisWatch.Start()
		}
	})

	var trigger ui.Element
	canEverDisclose := (expanded != nil || o.ExpandedFunc != nil) && (content != nil || o.ContentFunc != nil)

	root.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEscape {
			return false
		}
		if syncUnavailable() {
			return false
		}
		exp := ui.Untrack(expandedReader.Get)
		if exp == nil || !ui.Untrack(disclosableMemo.Get) || !exp.Peek() {
			return false
		}
		exp.Set(false)
		if trigger.Valid() {
			trigger.Focus()
		}
		return true
	})

	root.Children(func() {
		frame := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0))
		if disOptDyn {
			frame.Disabled(readOwnDisabled)
		} else if o.Disabled {
			frame.Disabled(true)
		}
		frame.Children(func() {
			headerHover := overlay.NewHoverHub()
			header := ui.Box().Style(
				s.Columns(s.Repeat(1, s.Fr(1))),
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					if readFlat() {
						// The native focus ring extends four DIPs beyond the trigger.
						return s.Padding(0, 4)
					}
					return s.Padding(0)
				}),
			).OnHover(headerHover.Dispatch)

			triggerHovered := ui.NewSignal(false).OwnedWrite()
			triggerPressed := ui.NewSignal(false).OwnedWrite()

			header.Children(func() {
				if canEverDisclose {
					trigger = ui.Row().Focusable().Style(
						s.ColumnStart(1),
						s.RowStart(1),
						s.Width(s.Fill),
						s.NoShrink(true),
					).Role(ui.RoleDisclosure).
						Expanded(func() bool {
							exp := expandedReader.Get()
							return exp != nil && exp.Get()
						}).
						Label(readTitle).
						IgnoreInput(func() bool { return !disclosableMemo.Get() }).
						AccessHidden(func() bool { return !disclosableMemo.Get() })

					trigger.OnHover(func(in bool) {
						if !alive {
							return
						}
						if triggerHovered.Peek() != in {
							triggerHovered.Set(in)
						}
						if !in && triggerPressed.Peek() {
							triggerPressed.Set(false)
						}
					})
					trigger.OnFocus(func(in bool) {
						if !in && alive && triggerPressed.Peek() {
							triggerPressed.Set(false)
						}
					})
					ui.Watch(func() bool {
						dis := ownDisReader.Get()
						hid := winHidden.Get()
						return dis || hid
					}, func(unavail, _ bool) {
						if alive && unavail && triggerPressed.Peek() {
							triggerPressed.Set(false)
						}
					})

					ui.Effect(func() {
						tok := tokens.Get()
						flat := readFlat()
						tok.ConfigureFocusRing(trigger, false)
						if !flat {
							// Keep the native ring inside the clipped card frame.
							trigger.FocusRingOffset(-max(tok.Focus.Width, 2) - 2)
						}
					})

					mount.BindOwnerClick(trigger, &alive, expandedVersioned,
						func(sig *ui.Signal[bool]) bool { return sig != nil && ui.Untrack(disclosableMemo.Get) },
						func(sig *ui.Signal[bool]) {
							sig.Set(!sig.Peek())
						},
						mount.ClickOptions{Unavailable: syncUnavailable,
							Pressed: func(on bool) {
								if alive && triggerPressed.Peek() != on {
									triggerPressed.Set(on)
								}
							}},
					)
				} else {
					trigger = ui.Row().Style(
						s.ColumnStart(1),
						s.RowStart(1),
						s.Width(s.Fill),
					)
				}

				trigger.Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					plan := planMemo.Get()
					flat := readFlat()
					dis := ownDisReader.Get()
					red := reduced.Get()
					pressed := triggerPressed.Get()

					attrs := []s.Attr{s.MinHeight(plan.HeaderMinHeight)}
					if flat {
						attrs = append(attrs, s.Radius(tok.Radius.Control))
					} else {
						attrs = append(attrs, s.Radius(0))
					}
					if plan.Disclosable && !dis {
						bg := s.Transparent
						if pressed {
							bg = tok.Surface.Pressed
						}
						attrs = append(attrs,
							s.Cursor(s.CursorPointer),
							s.Background(bg),
							s.Hover(s.Background(tok.Surface.Hover)),
						)
					} else {
						attrs = append(attrs,
							s.Cursor(s.CursorDefault),
							s.Background(s.Transparent),
						)
					}
					if !red {
						attrs = append(attrs, ui.Animate(expandableColorTrans))
					}
					return s.Of(attrs...)
				}))

				face := ui.Row().Style(
					s.ColumnStart(1),
					s.RowStart(1),
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Gap(theme.SpaceInline),
					s.Align(s.Center),
					s.Dynamic(func() s.Attr {
						if readFlat() {
							return s.Padding(4, 8)
						}
						return s.Padding(8, theme.SpaceControl)
					}),
				).HitTest(filterStripHitTest)

				face.Children(func() {
					if o.Flat || flatDyn || o.LeadingDisclosure || leadingDiscDyn {
						if flatDyn || leadingDiscDyn {
							ui.Show(func() bool { return planMemo.Get().LeadingArrow }, func() {
								expandableCardArrow(disclosableMemo, progressAnim, trigger, triggerHovered, readFlat, readLeadingDisc, flatDyn, leadingDiscDyn, dirReader, tokens)
							})
						} else if o.Flat && o.LeadingDisclosure {
							expandableCardArrow(disclosableMemo, progressAnim, trigger, triggerHovered, readFlat, readLeadingDisc, false, false, dirReader, tokens)
						}
					}

					if o.Leading != nil || o.LeadingFunc != nil {
						leadingWrap := ui.Row().Style(
							s.NoShrink(true),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Dynamic(func() s.Attr {
								if !readFlat() {
									return s.MarginEnd(theme.SpaceInline)
								}
								return s.MarginEnd(0)
							}),
						).IgnoreInput(true).AccessHidden(true).Hidden(func() bool { return readLeading().Build == nil })
						leadingWrap.Children(func() {
							mountVersionedSlot(readLeading, leadingDyn)
						})
					}

					ui.Icon(readIcon).Style(
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							if readFlat() {
								return s.Of(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.TextColor(tok.Text.Muted), s.MarginEnd(0))
							}
							return s.Of(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.TextColor(tok.Text.Tertiary), s.MarginEnd(theme.SpaceInline))
						}),
					).IgnoreInput(true).AccessHidden(true).Hidden(func() bool {
						return readLeading().Build != nil || readIcon() == nil
					})

					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceMicro)).IgnoreInput(true).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Center)).Children(func() {
							ui.Text(readTitle).Style(
								s.MinWidth(0),
								s.SingleLine(true),
								s.Dynamic(func() s.Attr {
									tok := tokens.Get()
									if readFlat() {
										return s.Of(s.FontSize(tok.Typography.Label), s.FontWeight(s.Semibold))
									}
									return s.Of(s.FontSize(tok.Typography.Body), s.FontWeight(s.Medium))
								}),
							)
							if o.Summary != nil || o.SummaryFunc != nil {
								if flatDyn {
									ui.Show(readFlat, func() {
										expandableCardSummary(readSummary, summaryDyn, readFlat, tokens)
									})
								} else if o.Flat {
									expandableCardSummary(readSummary, summaryDyn, readFlat, tokens)
								}
							}
						})
						ui.Text(readDesc).Style(
							s.MinWidth(0),
							s.SingleLine(true),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
							}),
						).Hidden(func() bool { return readDesc() == "" })
					})

					if o.Summary != nil || o.SummaryFunc != nil {
						if flatDyn {
							ui.Show(func() bool { return !readFlat() }, func() {
								expandableCardSummary(readSummary, summaryDyn, readFlat, tokens)
							})
						} else if !o.Flat {
							expandableCardSummary(readSummary, summaryDyn, readFlat, tokens)
						}
					}

					actionsRow := ui.Row().Style(
						s.NoShrink(true),
						s.Gap(theme.SpaceMicro),
					).HitTest(filterStripHitTest).Hidden(func() bool { return readActions().Build == nil })
					actionsRow.Children(func() {
						mountVersionedSlot(readActions, actionsDyn)
					})
					if o.RevealActionsFunc == nil {
						if o.RevealActions {
							overlay.ApplyActionReveal(header, actionsRow, overlay.ActionRevealOptions{
								HoverHub:           headerHover,
								DisabledReader:     ownDisReader,
								ReduceMotionReader: reduced,
							})
						}
					} else {
						applyDynamicActionReveal(c, &alive, header, actionsRow, headerHover, readRevealActions, ownDisReader, syncDisabled, reduced)
					}

					if flatDyn || leadingDiscDyn {
						ui.Show(func() bool { return planMemo.Get().TrailingArrow }, func() {
							expandableCardArrow(disclosableMemo, progressAnim, trigger, triggerHovered, readFlat, readLeadingDisc, flatDyn, leadingDiscDyn, dirReader, tokens)
						})
					} else if !o.Flat || !o.LeadingDisclosure {
						expandableCardArrow(disclosableMemo, progressAnim, trigger, triggerHovered, readFlat, readLeadingDisc, false, false, dirReader, tokens)
					}
				})
			})

			overview := ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					if readFlat() {
						return s.Of(s.Padding(2, theme.SpaceControl, 6), s.Gap(8), s.Background(s.Transparent))
					}
					if readOverviewStyle() == OverviewStrip {
						return s.Of(s.Padding(8, theme.SpaceControl), s.Gap(theme.SpaceInline), s.Background(tok.Surface.Inset))
					}
					return s.Of(s.Padding(0, theme.SpaceControl, theme.SpaceControl), s.Gap(theme.SpaceInline), s.Background(s.Transparent))
				}),
			).Hidden(func() bool { return readOverview().Build == nil })
			applyTopHairline(overview, tokens, func() bool {
				return !readFlat() && readOverviewStyle() == OverviewStrip
			})
			ui.Watch(tokens.Get, func(_, _ *theme.Tokens) {
				if alive && overview.Valid() {
					overview.Repaint()
				}
			})
			overview.Children(func() {
				mountVersionedSlot(readOverview, overviewDyn)
			})

			// Details stay mounted while folded so child native state is preserved,
			// while Disabled + AccessHidden prevent focus and input.
			clip := ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.NoShrink(true),
				s.Gap(0),
				s.Overflow(s.ClipY),
			).DimDisabled(false).AccessHidden(closedMemo.Get).Hidden(func() bool {
				return !hasContentMemo.Get() || (closedMemo.Get() && progressAnim.Get() == 0)
			})

			// Recover keyboard focus to the disclosure trigger if the caller folds
			// the card while focus is still inside its details.
			var hadFocusInClip bool
			ui.Watch(func() [2]bool {
				return [2]bool{closedMemo.Get(), clip.FocusWithin()}
			}, func(next, prev [2]bool) {
				closed, inClip := next[0], next[1]
				wasClosed := prev[0]
				if !closed {
					hadFocusInClip = inClip
					return
				}
				if !wasClosed && (inClip || hadFocusInClip) {
					hadFocusInClip = false
					if alive && trigger.Valid() && !syncUnavailable() && ui.Untrack(disclosableMemo.Get) {
						trigger.Focus()
					}
				}
			})
			clip.Disabled(closedMemo.Get)

			var inner ui.Element
			clip.Children(func() {
				inner = ui.Column().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						if readFlat() {
							return s.Of(s.Padding(2, theme.SpaceControl, 8), s.Gap(8), s.Background(s.Transparent))
						}
						return s.Of(s.Padding(theme.SpaceControl), s.Gap(theme.SpaceInline), s.Background(tok.Surface.Subtle))
					}),
					ui.LiveOpacity(func() float32 {
						return cardcore.ResolveExpandableDetail(hasContentMemo.Get(), closedMemo.Get(), progressAnim.Get(), 0).InnerOpacity
					}),
				)
				applyTopHairline(inner, tokens, func() bool { return !readFlat() })
				ui.Watch(tokens.Get, func(_, _ *theme.Tokens) {
					if alive && inner.Valid() {
						inner.Repaint()
					}
				})
				inner.Children(func() {
					mountVersionedSlot(readContent, contentDyn)
				})
			})
			innerSize := inner.Size()
			clip.Style(s.Height(func() s.Length {
				p := progressAnim.Get()
				if p >= 1 {
					return s.Auto
				}
				h := innerSize.Get().Height
				frame := cardcore.ResolveExpandableDetail(hasContentMemo.Get(), closedMemo.Get(), p, h)
				if !frame.ApplyClipHeight {
					return s.Auto
				}
				return s.Px(frame.ClipHeight)
			}))

			footer := ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					if readFlat() {
						return s.Of(s.Padding(4, theme.SpaceControl, 6), s.Gap(8))
					}
					return s.Of(s.Padding(0, theme.SpaceControl, theme.SpaceControl), s.Gap(theme.SpaceInline))
				}),
			).Hidden(func() bool { return readFooter().Build == nil })
			footer.Children(func() {
				mountVersionedSlot(readFooter, footerDyn)
			})
		})
	})
	return root
}

func mountVersionedSlot(read func() readers.Slot, dynamic bool) {
	if !dynamic {
		if fn := ui.Untrack(read).Build; fn != nil {
			fn()
		}
		return
	}
	ui.DynamicOn(func() uint64 { return read().Version }, func(_ uint64) {
		if fn := ui.Untrack(read).Build; fn != nil {
			fn()
		}
	})
}

func applyDynamicActionReveal(
	c *ui.Context,
	alive *bool,
	host, actions ui.Element,
	hoverHub *overlay.HoverHub,
	readReveal func() bool,
	ownDisabled ui.Reader[bool],
	syncDisabled func() bool,
	reduced ui.Reader[bool],
) {
	winHidden := c.WindowHidden()
	actionsInView := actions.InView(ui.InViewOptions{})
	visible := ui.NewMemo(func() bool {
		if !readReveal() {
			return true
		}
		if ownDisabled.Get() {
			return false
		}
		hov := hoverHub != nil && hoverHub.Hovered().Get()
		foc := actions.FocusWithin() || (host.Valid() && host.FocusWithin())
		return hov || foc
	})

	initTarget := float32(0)
	if visible.Peek() {
		initTarget = 1
	}
	opacityAnim := ui.NewAnimated(initTarget, ui.Animation{
		Duration: overlay.ActionRevealDuration,
		Ease:     ui.EaseOut,
	})
	ui.OnCleanup(opacityAnim.Stop)
	actions.Style(ui.LiveOpacity(opacityAnim))

	revealDisWatch := newSyncDisableWatcher(
		alive,
		func() bool { return !ui.Untrack(opacityAnim.Settled) },
		syncDisabled,
		func() { paintutil.Snap(opacityAnim, opacityAnim.Target()) },
	)

	shieldHidden := ui.NewSignal(visible.Peek()).OwnedWrite()

	type revealEnv struct {
		visible bool
		snap    bool
	}
	initialized := false
	readers.WatchSnapshot(func() revealEnv {
		vis := visible.Get()
		snap := reduced.Get() || ownDisabled.Get() || winHidden.Get() || !actionsInView.Get()
		return revealEnv{visible: vis, snap: snap}
	}, func(next, _ revealEnv) {
		if !*alive {
			return
		}
		target := float32(0)
		if next.visible {
			target = 1
		}
		if !initialized {
			initialized = true
			paintutil.Snap(opacityAnim, target)
			return
		}
		if next.visible {
			c.Post(func() {
				if *alive && visible.Peek() {
					shieldHidden.Set(true)
				}
			})
		} else {
			shieldHidden.Set(false)
		}
		if next.snap || syncDisabled() {
			paintutil.Snap(opacityAnim, target)
			return
		}
		if opacityAnim.Target() != target || (ui.Untrack(opacityAnim.Settled) && opacityAnim.Peek() != target) {
			opacityAnim.Animate(target, ui.Animation{
				Duration: overlay.ActionRevealDuration,
				Ease:     ui.EaseOut,
			})
			revealDisWatch.Start()
		}
	})

	actions.Children(func() {
		ui.Box().
			Style(paintutil.OverlayStyle).
			OnPointer(func(ui.PointerEvent) {}).
			AccessHidden(true).
			Hidden(shieldHidden)
	})
}

func expandableCardArrow(
	visible ui.Reader[bool],
	progress *ui.Animated,
	trigger ui.Element,
	triggerHovered ui.Reader[bool],
	readFlat func() bool,
	readLeadingDisc func() bool,
	flatDyn bool,
	leadingDiscDyn bool,
	dirReader ui.Reader[ui.Direction],
	tokens ui.Reader[*theme.Tokens],
) {
	draw := func() {
		iconFn := func() *ui.SVG {
			useLeft, _ := cardcore.ExpandableChevron(readFlat(), dirReader.Get() == ui.RightToLeft, 0)
			if useLeft {
				return icons.ChevronLeft()
			}
			return icons.ChevronRight()
		}
		ui.Icon(iconFn).Style(
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				if readFlat() {
					ink := tok.Text.Muted
					if triggerHovered.Get() || (trigger.Valid() && trigger.FocusVisible()) {
						ink = tok.Text.Secondary
					}
					return s.Of(s.Width(12), s.Height(12), s.TextColor(ink))
				}
				return s.Of(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.TextColor(tok.Text.Tertiary))
			}),
			ui.LivePose(func() s.Transform {
				_, rot := cardcore.ExpandableChevron(readFlat(), dirReader.Get() == ui.RightToLeft, progress.Get())
				return s.Transform{Rotate: rot}
			}),
		).IgnoreInput(true).Hidden(func() bool { return !visible.Get() }).AccessHidden(true)
	}

	wrap := func() {
		// Match the compact list's 14-DIP marker slot, not the glyph's bounds.
		ui.Box().Style(
			s.Width(14),
			s.Height(14),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
		).IgnoreInput(true).Hidden(func() bool { return !visible.Get() }).AccessHidden(true).Children(draw)
	}

	if flatDyn || leadingDiscDyn {
		ui.Show(func() bool { return readFlat() && readLeadingDisc() }, wrap, draw)
	} else if readFlat() && readLeadingDisc() {
		wrap()
	} else {
		draw()
	}
}

func expandableCardSummary(readSummary func() readers.Slot, summaryDyn bool, readFlat func() bool, tokens ui.Reader[*theme.Tokens]) {
	row := ui.Row().Style(
		s.MinWidth(0),
		s.Gap(theme.SpaceMicro),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			if readFlat() {
				return s.Of(
					s.FontSize(tok.Typography.Caption),
					s.TextColor(tok.Text.Muted),
					s.MaxWidth(s.Percent(35)),
					s.NoShrink(true),
				)
			}
			return s.Of(
				s.FontSize(tok.Typography.Caption),
				s.TextColor(tok.Text.Muted),
				s.MaxWidth(s.Percent(45)),
				s.Shrink(1),
			)
		}),
	).IgnoreInput(true).Hidden(func() bool { return readSummary().Build == nil })
	row.Children(func() {
		mountVersionedSlot(readSummary, summaryDyn)
	})
}
