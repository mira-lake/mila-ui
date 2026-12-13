package table

import (
	"slices"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tablecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// QueryBar groups caller-built query fields and distinct actions. Children wrap
// at the available width; caller owns query, filters, and request lifecycle.
func QueryBar(children func()) ui.Element {
	c := ui.Current()
	return button.ActionGroup().
		Style(s.Width(s.Fill), s.Align(s.Center)).
		Role(ui.RoleToolbar).
		Label(func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "collectionQueryToolbar", nil) }).
		Children(children)
}

// CollectionStatus describes data availability separately from retained rows.
// Unknown is not empty; Count is the number of currently available local rows.
type CollectionStatus struct {
	Count            int
	Unknown, Loading bool
	Error            string
}

// CollectionStatusValue is what CollectionNotice accepts: a static
// CollectionStatus value, or a function, signal, memo, or async value.
type CollectionStatusValue interface {
	CollectionStatus |
		func() CollectionStatus |
		*ui.Signal[CollectionStatus] |
		*ui.Memo[CollectionStatus] |
		*ui.Async[CollectionStatus]
}

// CollectionNotice renders availability without hiding or clearing caller rows.
func CollectionNotice[V CollectionStatusValue](status V) ui.Element {
	readStatus, statusDyn, initStatus := readers.ComparableSource[CollectionStatus](status)
	return mountCollectionNotice(readStatus, statusDyn, initStatus)
}

func mountCollectionNotice(readStatus func() CollectionStatus, statusDyn bool, initStatus CollectionStatus) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()

	resolveKind := func(st CollectionStatus) tablecore.NoticeKind {
		return tablecore.ResolveCollectionNotice(st.Count, st.Unknown, st.Loading, st.Error)
	}

	noticeText := func(st CollectionStatus, kind tablecore.NoticeKind) string {
		loc := i18n.ResolveLocaleIn(c)
		switch kind {
		case tablecore.NoticeError:
			return i18n.TextFor(loc, "collectionError", map[string]any{"error": st.Error})
		case tablecore.NoticeErrorRetained:
			return i18n.TextFor(loc, "collectionErrorRetained", map[string]any{"error": st.Error})
		case tablecore.NoticeLoading:
			return i18n.TextFor(loc, "collectionLoading", nil)
		case tablecore.NoticeLoadingRetained:
			return i18n.TextFor(loc, "collectionLoadingRetained", nil)
		case tablecore.NoticeUnknown:
			return i18n.TextFor(loc, "collectionUnknown", nil)
		case tablecore.NoticeEmpty:
			return i18n.TextFor(loc, "collectionEmpty", nil)
		default:
			return ""
		}
	}

	if !statusDyn {
		kind := resolveKind(initStatus)
		if kind == tablecore.NoticeNone {
			return ui.Element{}
		}
		el := ui.Text(func() string { return noticeText(initStatus, kind) }).Role(ui.RoleStatus)
		switch kind {
		case tablecore.NoticeError, tablecore.NoticeErrorRetained:
			el.Style(paintutil.DangerText(tokens))
		case tablecore.NoticeEmpty:
			el.Style(paintutil.MutedText(tokens))
		}
		return el
	}

	var out ui.Element
	ui.Show(func() bool { return resolveKind(readStatus()) != tablecore.NoticeNone }, func() {
		out = ui.Text(func() string {
			st := readStatus()
			return noticeText(st, resolveKind(st))
		}).Role(ui.RoleStatus).Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			switch resolveKind(readStatus()) {
			case tablecore.NoticeError, tablecore.NoticeErrorRetained:
				return s.TextColor(tok.Status.Danger.Text)
			case tablecore.NoticeEmpty:
				return s.TextColor(tok.Text.Muted)
			default:
				return s.Attr{}
			}
		}))
	})
	return out
}

// PageOptions describes a caller-owned page (one based). Total < 0 is unknown,
// including when Loaded is positive. HasMore is authoritative in that case.
// More shows a Load more action wired to OnNext and omits OnPrevious.
// Callbacks are local intents; the consumer adopts actual results separately.
type PageOptions struct {
	Page, PageSize, Loaded, Total int
	HasMore, More, Busy, Disabled bool
	OnPrevious, OnNext            func()
}

// PageOptionsValue is what Pagination accepts: a static PageOptions value, or a
// function, signal, memo, or async value yielding PageOptions.
type PageOptionsValue interface {
	PageOptions |
		func() PageOptions |
		*ui.Signal[PageOptions] |
		*ui.Memo[PageOptions] |
		*ui.Async[PageOptions]
}

// Pagination presents explicit previous/next or load-more intentions. It never
// infers network page size from the viewport or mutates selection, query, or
// scroll state.
func Pagination[V PageOptionsValue](o V) ui.Element {
	readOpts, optsDyn, initOpts := readers.Source[PageOptions](o)
	return mountPagination(readOpts, optsDyn, initOpts)
}

func mountPagination(readOpts func() PageOptions, optsDyn bool, initOpts PageOptions) ui.Element {
	c := ui.Current()

	root := button.ActionGroup().Style(
		s.Width(s.Fill),
		s.Justify(s.SpaceBetween),
		s.Align(s.Center),
	)
	if optsDyn {
		root.Busy(func() bool { return readOpts().Busy })
		root.Disabled(func() bool { return readOpts().Disabled })
	} else {
		root.Busy(initOpts.Busy)
		if initOpts.Disabled {
			root.Disabled(true)
		}
	}

	probe := paintutil.NewHostProbe(true, func() bool { return readOpts().Disabled }, nil)
	probe.Attach(root)
	tokens := probe.Tokens()

	planFor := func(opts PageOptions, inheritedDis bool) tablecore.PaginationPlan {
		return tablecore.ResolvePagination(tablecore.PaginationInput{
			Page:              opts.Page,
			Total:             opts.Total,
			HasMore:           opts.HasMore,
			More:              opts.More,
			Busy:              opts.Busy,
			Disabled:          opts.Disabled,
			InheritedDisabled: inheritedDis,
			HasPreviousCB:     opts.OnPrevious != nil,
			HasNextCB:         opts.OnNext != nil,
		})
	}

	planMemo := readers.Memo(func() tablecore.PaginationPlan {
		return planFor(readOpts(), probe.Get())
	})

	root.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
			ui.Text(func() string {
				opts := readOpts()
				plan := planMemo.Get()
				statusKey := "paginationStatusTotal"
				if plan.TotalUnknown {
					statusKey = "paginationStatusUnknown"
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), statusKey, map[string]any{
					"page":     opts.Page,
					"pageSize": opts.PageSize,
					"loaded":   opts.Loaded,
					"total":    opts.Total,
				})
			}).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontFeatures("tnum"), s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
			}))

			busyMemo := ui.NewMemo(func() bool { return readOpts().Busy })
			ui.Show(busyMemo, func() {
				ui.Text(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "paginationLoading", nil)
				}).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.FontWeight(s.Medium), s.TextColor(tok.Text.Secondary))
				})).Role(ui.RoleStatus)
			})
		})

		button.ActionGroup().Style(s.NoShrink(true)).Children(func() {
			ui.Show(func() bool { return planMemo.Get().ShowPrevious }, func() {
				prev := button.Button(
					func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "paginationPrevious", nil) },
					button.Options{
						Style: button.Style{
							BusyFunc:     func() bool { return readOpts().Busy },
							DisabledFunc: func() bool { return planMemo.Get().PreviousDisabled },
						},
					},
				)
				prevBlocked := mount.GuardSelfRelease(prev, probe)
				prev.OnClick(func() {
					if prevBlocked() {
						return
					}
					opts := readers.UntrackValue(readOpts)
					plan := planFor(opts, probe.Peek())
					if plan.CanPrevious && opts.OnPrevious != nil {
						opts.OnPrevious()
					}
				})
			})

			next := button.LoadingButton(
				func() string {
					key := "paginationNext"
					if planMemo.Get().NextIsLoadMore {
						key = "paginationLoadMore"
					}
					return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
				},
				button.Options{
					Style: button.Style{
						BusyFunc:     func() bool { return readOpts().Busy },
						DisabledFunc: func() bool { return planMemo.Get().NextDisabled },
					},
				},
			)
			nextBlocked := mount.GuardSelfRelease(next, probe)
			next.OnClick(func() {
				if nextBlocked() {
					return
				}
				opts := readers.UntrackValue(readOpts)
				plan := planFor(opts, probe.Peek())
				if plan.CanNext && opts.OnNext != nil {
					opts.OnNext()
				}
			})
		})
	})

	return root
}

// PageNavOptions configures bounded 1-based page-number navigation.
// Page and PageCount are caller-owned facts; PageCount <= 0 renders an empty
// navigation landmark without inventing a page. Displayed Page clamps into
// 1..PageCount without mutating caller state or firing OnPageChange during
// render. OnPageChange reports explicit user navigation intents (1..PageCount)
// only when the target page differs from the clamped current page and
// OnPageChange is non-nil.
type PageNavOptions struct {
	Label                        string
	Page, PageCount              int
	Disabled, Busy, ReduceMotion bool
	OnPageChange                 func(page int)
}

// PageNavOptionsValue is what PageNav accepts: a static PageNavOptions value,
// or a function, signal, memo, or async value yielding PageNavOptions.
type PageNavOptionsValue interface {
	PageNavOptions |
		func() PageNavOptions |
		*ui.Signal[PageNavOptions] |
		*ui.Memo[PageNavOptions] |
		*ui.Async[PageNavOptions]
}

var (
	pageNavMarkSpring = ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0.06, Precision: 0.05}
	pageNavBeltSpring = ui.SpringOptions{Duration: 340 * time.Millisecond, Bounce: 0.04, Precision: 0.05}
)

// PageNav renders compact 1-based page navigation with previous/next arrows,
// a centered five-page sliding window, and a spring-animated current-page mark.
// For collections whose total count is unknown, use Pagination with Total < 0
// or More instead of inventing a synthetic PageCount.
func PageNav[V PageNavOptionsValue](o V) ui.Element {
	readOpts, optsDyn, initOpts := readers.Source[PageNavOptions](o)
	return mountPageNav(readOpts, optsDyn, initOpts)
}

func mountPageNav(readOpts func() PageNavOptions, optsDyn bool, initOpts PageNavOptions) ui.Element {
	c := ui.Current()

	root := ui.Row().
		Style(s.NoShrink(true), s.Align(s.Center), s.Gap(tablecore.PageNavSlotGap)).
		Role(ui.RoleNavigation).
		Label(func() string {
			opts := readOpts()
			if opts.Label != "" {
				return opts.Label
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "paginationLabel", nil)
		}).
		DimDisabled(false)

	if optsDyn {
		root.Disabled(func() bool { return readOpts().Disabled })
		root.Busy(func() bool { return readOpts().Busy })
		root.Style(s.Opacity(func() float32 {
			opts := readOpts()
			if opts.Busy && !opts.Disabled {
				return 0.72
			}
			return 1
		}))
	} else {
		if initOpts.Disabled {
			root.Disabled(true)
		}
		root.Busy(initOpts.Busy)
		if initOpts.Busy && !initOpts.Disabled {
			root.Style(s.Opacity(0.72))
		}
	}

	probe := paintutil.NewHostProbe(true, func() bool { return readOpts().Disabled }, nil)
	probe.Attach(root)
	tokens := probe.Tokens()
	rtlReader := mount.WatchRTL(c, root)
	inView := root.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()
	reduced := motion.Reduced(func() bool { return readOpts().ReduceMotion })

	planFor := func(opts PageNavOptions, inheritedDis bool) tablecore.PageNavPlan {
		return tablecore.ResolvePageNav(tablecore.PageNavInput{
			Page:        opts.Page,
			PageCount:   opts.PageCount,
			Disabled:    opts.Disabled || inheritedDis,
			Busy:        opts.Busy,
			HasOnChange: opts.OnPageChange != nil,
		})
	}

	planMemo := readers.Memo(func() tablecore.PageNavPlan {
		return planFor(readOpts(), probe.Get())
	})

	initPlan := planMemo.Peek()
	markAnim := ui.NewAnimated(initPlan.MarkTargetX, ui.Animation{Spring: pageNavMarkSpring})
	beltAnim := ui.NewAnimated(0, ui.Animation{Spring: pageNavBeltSpring})
	markPosX := ui.NewAnimated(0, ui.Animation{Duration: time.Nanosecond, NonMotion: true})
	updateMarkPosX := func(markX float32, rtl bool) {
		if rtl {
			markPosX.Jump(-markX)
		} else {
			markPosX.Jump(markX)
		}
	}
	updateMarkPosX(initPlan.MarkTargetX, rtlReader.Peek())

	var seenInView bool
	var prevPageCount = initPlan.PageCount
	var prevWindowStart = initPlan.WindowStart
	var prevStill = true

	snapMotion := func(plan tablecore.PageNavPlan, rtl bool) {
		beltAnim.Stop()
		beltAnim.Jump(0)
		markAnim.Stop()
		markAnim.Jump(plan.MarkTargetX)
		updateMarkPosX(plan.MarkTargetX, rtl)
		prevPageCount = plan.PageCount
		prevWindowStart = plan.WindowStart
	}

	type motionSnap struct {
		plan      tablecore.PageNavPlan
		reduced   bool
		winHidden bool
		inView    bool
		disabled  bool
		rtl       bool
	}

	firstMotion := true
	readers.WatchSnapshot(func() motionSnap {
		plan := planMemo.Get()
		return motionSnap{
			plan:      plan,
			reduced:   reduced.Get(),
			winHidden: winHidden.Get(),
			inView:    inView.Get(),
			disabled:  readOpts().Disabled || probe.Get(),
			rtl:       rtlReader.Get(),
		}
	}, func(next, _ motionSnap) {
		if next.plan.Empty {
			seenInView = false
			prevStill = true
			snapMotion(next.plan, next.rtl)
			return
		}
		if next.inView {
			seenInView = true
		}
		still := next.reduced || next.winHidden || next.disabled || (seenInView && !next.inView)
		if firstMotion {
			firstMotion = false
			prevStill = still
			snapMotion(next.plan, next.rtl)
			return
		}
		if still || prevStill || next.plan.PageCount != prevPageCount {
			prevStill = still
			snapMotion(next.plan, next.rtl)
			return
		}
		prevStill = false

		if next.plan.WindowStart != prevWindowStart {
			step := tablecore.PlanPageNavBeltStep(prevWindowStart, next.plan.WindowStart, next.plan.MaxStart)
			prevWindowStart = next.plan.WindowStart
			switch step.Op {
			case tablecore.PageNavBeltFarJump:
				beltAnim.Stop()
				beltAnim.Jump(step.Offset)
				beltAnim.Set(0)
			case tablecore.PageNavBeltRebase:
				vel := beltAnim.Velocity()
				rebased := tablecore.RebasePageNavBelt(beltAnim.Peek(), step)
				beltAnim.Stop()
				beltAnim.Jump(rebased)
				sp := pageNavBeltSpring
				sp.Velocity = vel
				beltAnim.Animate(0, ui.Animation{Spring: sp})
			}
		}
		markAnim.Set(next.plan.MarkTargetX)
		updateMarkPosX(markAnim.Peek(), next.rtl)
	})

	// Mirror logical markAnim + RTL into physical markPosX for pure-paint LivePose.
	ui.Watch(func() float32 {
		v := markAnim.Get()
		if rtlReader.Get() {
			return -v
		}
		return v
	}, func(v, _ float32) {
		markPosX.Jump(v)
	})

	// Precompute slot layouts reactively from (plan, beltX, disabled).
	type layoutSnap struct {
		transitN    int
		windowN     int
		transit     [tablecore.PageNavMaxTransit]tablecore.PageNavTransitSlot
		window      [tablecore.PageNavMaxWindow]tablecore.PageNavWindowSlot
		transitKeys [tablecore.PageNavMaxTransit]int
	}
	layoutMemo := ui.NewMemoFunc(func() *layoutSnap {
		plan := planMemo.Get()
		out := &layoutSnap{}
		if !plan.Empty {
			dis := readOpts().Disabled || probe.Get()
			out.transitN, out.windowN = tablecore.LayoutPageNavSlots(plan, beltAnim.Get(), dis, &out.transit, &out.window)
			for i := range out.transitN {
				out.transitKeys[i] = out.transit[i].Page
			}
		}
		return out
	}, func(a, b *layoutSnap) bool { return *a == *b })

	windowPages := readers.MemoFunc(func() []int {
		plan := planMemo.Get()
		if plan.Empty || plan.Visible <= 0 {
			return nil
		}
		pages := make([]int, plan.Visible)
		for i := range plan.Visible {
			pages[i] = plan.WindowStart + i
		}
		return pages
	}, slices.Equal)

	transitPages := readers.MemoFunc(func() []int {
		l := layoutMemo.Get()
		return l.transitKeys[:l.transitN]
	}, slices.Equal)

	dispatchAction := func(kind tablecore.PageNavActionKind, target int) {
		opts := readers.UntrackValue(readOpts)
		plan := planFor(opts, probe.Peek())
		if next, ok := tablecore.ResolvePageNavAction(plan, kind, target); ok && opts.OnPageChange != nil {
			opts.OnPageChange(next)
		}
	}

	root.Children(func() {
		ui.Show(func() bool { return !planMemo.Get().Empty }, func() {
			// Previous arrow button.
			prevBtn := pageNavArrowButton(
				func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "paginationPrevious", nil) },
				func() *ui.SVG {
					if rtlReader.Get() {
						return icons.ChevronRight()
					}
					return icons.ChevronLeft()
				},
				func() bool { return planMemo.Get().PrevDisabled },
				func() bool { return planMemo.Get().PrevDim },
				func() bool { return reduced.Get() || winHidden.Get() || readOpts().Disabled || probe.Get() },
				probe,
				func() { dispatchAction(tablecore.PageNavPrevious, 0) },
			)
			_ = prevBtn

			// Sliding five-page viewport.
			ui.Box().Style(
				s.NoShrink(true),
				s.Width(func() float32 { return planMemo.Get().ViewportW }),
				s.Height(tablecore.PageNavSlotSize),
				s.ZIndex(0),
			).Children(func() {
				// Active page sliding pill mark (pure paint via LivePose).
				ui.Box().Style(
					s.Position(s.Absolute),
					s.InsetStart(0),
					s.Top(0),
					s.Width(tablecore.PageNavSlotSize),
					s.Height(tablecore.PageNavSlotSize),
					s.Radius(theme.RadiusPill),
					s.ZIndex(-1),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						dis := readOpts().Disabled || probe.Get()
						bg, border := tok.Surface.Raised, tok.Border.Control
						if dis {
							bg, border = tok.Disabled.Surface, tok.Disabled.Border
						}
						base := s.Of(s.Background(bg), s.BorderWidth(1), s.BorderColor(border))
						if !dis {
							return s.Of(base, tok.Shadow.Subtle.Attr())
						}
						return s.Of(base, s.Shadow(s.BoxShadow{}))
					}),
					ui.LivePose(ui.AnimatedPose{X: markPosX}),
				).AccessHidden(true).HitTest(pageNavNoHitTest)

				// Clipped belt holding outgoing transit numerals and interactive window buttons.
				ui.Box().Style(
					s.Position(s.Absolute),
					s.InsetStart(-tablecore.PageNavClipPadX),
					s.Top(-tablecore.PageNavClipPadY),
					s.Width(func() float32 { return planMemo.Get().ClipW }),
					s.Height(func() float32 { return planMemo.Get().ClipH }),
					s.Overflow(s.Clip),
				).HitTest(pageNavNoHitTest).Children(func() {
					ui.For(transitPages.Get, func(p int) int { return p }, func(page int) {
						slotMemo := readers.Memo(func() tablecore.PageNavTransitSlot {
							l := layoutMemo.Get()
							for i := range l.transitN {
								if l.transit[i].Page == page {
									return l.transit[i]
								}
							}
							return tablecore.PageNavTransitSlot{Page: page}
						})
						posX := ui.NewAnimated(0, ui.Animation{Duration: time.Nanosecond, NonMotion: true})
						opAnim := ui.NewAnimated(1, ui.Animation{Duration: time.Nanosecond, NonMotion: true})
						syncTransit := func(slot tablecore.PageNavTransitSlot, rtl bool) {
							if rtl {
								posX.Jump(-slot.StartX)
							} else {
								posX.Jump(slot.StartX)
							}
							opAnim.Jump(slot.Alpha)
						}
						syncTransit(slotMemo.Peek(), rtlReader.Peek())
						type transitPose struct {
							slot tablecore.PageNavTransitSlot
							rtl  bool
						}
						readers.WatchSnapshot(func() transitPose {
							return transitPose{slot: slotMemo.Get(), rtl: rtlReader.Get()}
						}, func(next, _ transitPose) {
							syncTransit(next.slot, next.rtl)
						})

						ui.Box().Style(
							s.Position(s.Absolute),
							s.InsetStart(0),
							s.Top(tablecore.PageNavClipPadY),
							s.Width(tablecore.PageNavSlotSize),
							s.Height(tablecore.PageNavSlotSize),
							s.Align(s.Center),
							s.Justify(s.Center),
							ui.LivePose(ui.AnimatedPose{X: posX}),
							ui.LiveOpacity(opAnim),
						).AccessHidden(true).HitTest(pageNavNoHitTest).Children(func() {
							ui.Text(strconv.Itoa(page)).Style(s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								slot := slotMemo.Get()
								return s.Of(
									s.SingleLine(true),
									s.FontSize(pageNavFontSize(slot.FontTier, tok.Typography)),
									s.FontWeight(s.Regular),
									s.FontFeatures("tnum"),
									s.TextColor(tok.Text.Muted),
								)
							})).AccessHidden(true)
						})
					})

					ui.For(windowPages.Get, func(p int) int { return p }, func(page int) {
						slotMemo := readers.Memo(func() tablecore.PageNavWindowSlot {
							l := layoutMemo.Get()
							for i := range l.windowN {
								if l.window[i].Page == page {
									return l.window[i]
								}
							}
							return tablecore.PageNavWindowSlot{Page: page}
						})
						posX := ui.NewAnimated(0, ui.Animation{Duration: time.Nanosecond, NonMotion: true})
						opAnim := ui.NewAnimated(1, ui.Animation{Duration: time.Nanosecond, NonMotion: true})
						syncSlot := func(slot tablecore.PageNavWindowSlot, rtl bool) {
							if rtl {
								posX.Jump(-slot.StartX)
							} else {
								posX.Jump(slot.StartX)
							}
							if slot.HasOpacity {
								opAnim.Jump(slot.Alpha)
							} else {
								opAnim.Jump(1)
							}
						}
						syncSlot(slotMemo.Peek(), rtlReader.Peek())
						type slotPose struct {
							slot tablecore.PageNavWindowSlot
							rtl  bool
						}
						readers.WatchSnapshot(func() slotPose {
							return slotPose{slot: slotMemo.Get(), rtl: rtlReader.Get()}
						}, func(next, _ slotPose) {
							syncSlot(next.slot, next.rtl)
						})

						btn := button.Button(strconv.Itoa(page), button.Options{
							Style: button.Style{
								Size:             button.Small,
								Variant:          button.Quiet,
								Pill:             true,
								SelectedFunc:     func() bool { return slotMemo.Get().Active },
								DisabledFunc:     func() bool { return !planMemo.Get().Interactive },
								ReduceMotionFunc: func() bool { return reduced.Get() || winHidden.Get() || readOpts().Disabled || probe.Get() },
							},
						})
						btn.Style(
							s.Position(s.Absolute),
							s.InsetStart(0),
							s.Top(tablecore.PageNavClipPadY),
							s.Width(tablecore.PageNavSlotSize),
							s.Height(tablecore.PageNavSlotSize),
							s.Padding(0),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.FontFeatures("tnum"),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								slot := slotMemo.Get()
								dis := readOpts().Disabled || probe.Get()
								interactive := planMemo.Get().Interactive
								base := s.FontSize(pageNavFontSize(slot.FontTier, tok.Typography))
								if slot.Active {
									ink := tok.Text.Primary
									if dis {
										ink = tok.Disabled.Text
									}
									return s.Of(
										base,
										s.Background(s.Transparent),
										s.BorderColor(s.Transparent),
										s.TextColor(ink),
										s.FontWeight(s.Semibold),
									)
								}
								if interactive && !dis && !slot.IgnoreInput {
									return s.Of(
										base,
										s.FontWeight(s.Regular),
										s.Cursor(s.CursorPointer),
										s.TextColor(tok.Text.Muted),
										s.Hover(s.TextColor(tok.Text.Primary)),
										s.Pressed(s.TextColor(tok.Text.Primary)),
									)
								}
								return s.Of(base, s.FontWeight(s.Regular))
							}),
							ui.LivePose(ui.AnimatedPose{X: posX}),
							ui.LiveOpacity(opAnim),
						)
						btn.FocusRingOffset(-2)
						btn.Label(func() string {
							return i18n.TextFor(i18n.ResolveLocaleIn(c), "paginationPage", map[string]any{"page": page})
						})
						btn.IgnoreInput(func() bool { return slotMemo.Get().IgnoreInput })
						btn.AccessHidden(func() bool { return slotMemo.Get().AccessHidden })
						ui.Watch(func() bool { return slotMemo.Get().Active }, func(active, _ bool) {
							if !btn.Valid() {
								return
							}
							if active {
								btn.Current(ui.CurrentPage)
							} else {
								btn.Current(ui.CurrentNone)
							}
						})

						blocked := mount.GuardSelfRelease(btn, probe)
						btn.OnClick(func() {
							if blocked() {
								return
							}
							slot := slotMemo.Peek()
							if slot.Active || slot.IgnoreInput {
								return
							}
							dispatchAction(tablecore.PageNavJump, page)
						})
					})
				})
			})

			// Next arrow button.
			nextBtn := pageNavArrowButton(
				func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "paginationNext", nil) },
				func() *ui.SVG {
					if rtlReader.Get() {
						return icons.ChevronLeft()
					}
					return icons.ChevronRight()
				},
				func() bool { return planMemo.Get().NextDisabled },
				func() bool { return planMemo.Get().NextDim },
				func() bool { return reduced.Get() || winHidden.Get() || readOpts().Disabled || probe.Get() },
				probe,
				func() { dispatchAction(tablecore.PageNavNext, 0) },
			)
			_ = nextBtn
		})
	})

	return root
}

func pageNavArrowButton(
	label func() string,
	icon func() *ui.SVG,
	disabled func() bool,
	dim func() bool,
	reduced func() bool,
	probe *paintutil.HostProbe,
	onClick func(),
) ui.Element {
	btn := button.Button(label, button.Options{
		IconFunc: icon,
		Style: button.Style{
			Size:             button.Small,
			Variant:          button.Quiet,
			IconOnly:         true,
			Pill:             true,
			DisabledFunc:     disabled,
			ReduceMotionFunc: reduced,
		},
	})
	btn.FocusRingOffset(-2)
	btn.Style(
		s.Width(tablecore.PageNavSlotSize),
		s.Height(tablecore.PageNavSlotSize),
		s.ZIndex(2),
		s.Dynamic(func() s.Attr {
			var attrs []s.Attr
			if dim() {
				attrs = append(attrs, s.Opacity(0.6))
			} else {
				attrs = append(attrs, s.Opacity(1))
			}
			if !disabled() {
				attrs = append(attrs, s.Cursor(s.CursorPointer))
			}
			return s.Of(attrs...)
		}),
	)
	blocked := mount.GuardSelfRelease(btn, probe)
	btn.OnClick(func() {
		if blocked() || ui.Untrack(disabled) {
			return
		}
		onClick()
	})
	return btn
}

func pageNavFontSize(tier tablecore.PageNavFontTier, typography theme.TypographyTokens) float32 {
	switch tier {
	case tablecore.PageNavFontMicro:
		return typography.Micro
	case tablecore.PageNavFontCaption:
		return typography.Caption
	default:
		return typography.Body
	}
}

func pageNavNoHitTest(float32, float32, ui.Rect) bool { return false }

// StyleTreeRow styles a native TreeBase row element without replacing its focus
// or keyboard engine. Call before Children; supply native Depth and a static or
// reactive selected BoolValue (such as TreeRow.Selected).
func StyleTreeRow[B ui.BoolValue](row ui.Element, depth int, selected B) ui.Element {
	if !row.Valid() {
		return row
	}
	readSel, selDyn, initSel := readers.MemoBool(selected)
	return mountStyleTreeRow(row, depth, readSel, selDyn, initSel)
}

func mountStyleTreeRow(row ui.Element, depth int, readSel func() bool, selDyn, initSel bool) ui.Element {
	tokens := paintutil.ObserveTheme(row)

	if selDyn {
		row.Selected(readSel)
	} else {
		row.Selected(initSel)
	}
	indent := float32(8) + 16*float32(max(depth, 0))
	row.Style(
		s.Width(s.Fill),
		s.MinHeight(32),
		s.Gap(theme.SpaceInline),
		s.Padding(6, 8),
		s.PaddingStart(indent),
		s.BorderWidth(1),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			sel := readSel()
			base := s.Radius(tok.Radius.Control)
			if sel {
				return s.Of(
					base,
					s.Background(tok.Selection.Surface),
					s.BorderColor(tok.Selection.Border),
					s.TextColor(tok.Selection.Text),
					s.Hover(s.Background(tok.Selection.SurfaceHover)),
					s.Pressed(s.Background(tok.Selection.SurfacePressed)),
					s.Focused(s.BorderColor(tok.Focus.Ring)),
				)
			}
			return s.Of(
				base,
				s.Background(s.Transparent),
				s.BorderColor(s.Transparent),
				s.Hover(s.Background(tok.Surface.Hover)),
				s.Pressed(s.Background(tok.Surface.Pressed)),
				s.Focused(s.BorderColor(tok.Focus.Ring)),
			)
		}),
	)
	return row
}
