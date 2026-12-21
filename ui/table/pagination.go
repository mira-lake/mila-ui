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
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func readInt(fn func() int) int {
	if fn == nil {
		return 0
	}
	return fn()
}

func peekInt(fn func() int) int {
	if fn == nil {
		return 0
	}
	return ui.Untrack(fn)
}

func zeroInt() int { return 0 }

func intSource(value any) (func() int, bool, int) {
	switch v := value.(type) {
	case int:
		return func() int { return v }, false, v
	case func() int:
		if v == nil {
			return zeroInt, false, 0
		}
		return v, true, readers.UntrackValue(v)
	default:
		return zeroInt, false, 0
	}
}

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

// CollectionNoticeOptions describes data availability separately from retained
// rows. Unknown is not empty; Count reads the number of currently available
// local rows (nil reports 0).
type CollectionNoticeOptions struct {
	// Count reads the number of currently available local rows; nil reports 0.
	Count prop.Int
	// Unknown reports that collection availability is not yet known (distinct from empty).
	Unknown prop.Bool
	// Loading reports that a host load or refresh is currently in flight.
	Loading prop.Bool
	// Error reads a host failure message to display alongside or in place of rows.
	Error prop.Text
}

// CollectionNotice renders availability without hiding or clearing caller rows.
func CollectionNotice(o CollectionNoticeOptions) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()

	resolveKind := func() (tablecore.NoticeKind, string) {
		errText := prop.ReadText(o.Error)
		kind := tablecore.ResolveCollectionNotice(
			readInt(o.Count),
			prop.ReadBool(o.Unknown),
			prop.ReadBool(o.Loading),
			errText,
		)
		return kind, errText
	}

	noticeText := func(errText string, kind tablecore.NoticeKind) string {
		loc := i18n.ResolveLocaleIn(c)
		switch kind {
		case tablecore.NoticeError:
			return i18n.TextFor(loc, "collectionError", map[string]any{"error": errText})
		case tablecore.NoticeErrorRetained:
			return i18n.TextFor(loc, "collectionErrorRetained", map[string]any{"error": errText})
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

	if o.Count == nil && o.Unknown == nil && o.Loading == nil && o.Error == nil {
		return ui.Text(func() string {
			return noticeText("", tablecore.NoticeEmpty)
		}).Role(ui.RoleStatus).Style(paintutil.MutedText(tokens))
	}

	root := ui.Box().Hidden(func() bool {
		kind, _ := resolveKind()
		return kind == tablecore.NoticeNone
	})
	root.Children(func() {
		ui.Show(func() bool {
			kind, _ := resolveKind()
			return kind != tablecore.NoticeNone
		}, func() {
			ui.Text(func() string {
				kind, errText := resolveKind()
				return noticeText(errText, kind)
			}).Role(ui.RoleStatus).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				kind, _ := resolveKind()
				switch kind {
				case tablecore.NoticeError, tablecore.NoticeErrorRetained:
					return s.TextColor(tok.Status.Danger.Text)
				case tablecore.NoticeEmpty:
					return s.TextColor(tok.Text.Muted)
				default:
					return s.Attr{}
				}
			}))
		})
	})
	return root
}

// PageOptions describes a caller-owned page (one-based). Total < 0 is unknown,
// including when Loaded is positive; HasMore is authoritative in that case.
// More shows a Load more action wired to OnNext and omits OnPrevious.
// Callbacks are local intents; the consumer adopts actual results separately.
// Disable the control using native Element.Disabled on the returned element or
// an ancestor container.
type PageOptions struct {
	// Page reads the current one-based page number.
	Page prop.Int
	// PageSize reads the host-configured maximum items per page.
	PageSize prop.Int
	// Loaded reads the number of items loaded in the current page or collection.
	Loaded prop.Int
	// Total reads the total item count; negative values mark the total as unknown.
	Total prop.Int
	// HasMore reports whether additional pages are available when Total is unknown.
	HasMore prop.Bool
	// Busy marks a page transition or load-more request in progress.
	Busy prop.Bool
	// More switches the controls to a single "Load more" action bound to OnNext.
	More bool
	// OnPrevious reports user intent to navigate to the previous page.
	OnPrevious func()
	// OnNext reports user intent to navigate to the next page or load more items.
	OnNext func()
}

// Pagination presents explicit previous/next or load-more intentions. It never
// infers network page size from the viewport or mutates selection, query, or
// scroll state.
func Pagination(o PageOptions) ui.Element {
	c := ui.Current()

	root := button.ActionGroup().Style(
		s.Width(s.Fill),
		s.Justify(s.SpaceBetween),
		s.Align(s.Center),
	)
	if o.Busy != nil {
		root.Busy(o.Busy)
	}

	tokens := paintutil.ObserveTheme(root)
	effDis := observeTableDisabled(root)
	disProbe := paintutil.DisabledProbe(root)
	isDisabledNow := func() bool {
		ui.Flush()
		if !root.Valid() {
			return true
		}
		if disProbe.Valid() {
			if !paintutil.DisabledNow(root, disProbe) {
				return false
			}
			_, _, ok := root.WindowToLocal(0, 0)
			return ok || effDis.Peek()
		}
		return effDis.Peek()
	}

	planFor := func(inheritedDis bool, peek bool) tablecore.PaginationPlan {
		var page, total int
		var hasMore, busy bool
		if peek {
			page = peekInt(o.Page)
			total = peekInt(o.Total)
			hasMore = readers.PeekBool(o.HasMore)
			busy = readers.PeekBool(o.Busy)
		} else {
			page = readInt(o.Page)
			total = readInt(o.Total)
			hasMore = prop.ReadBool(o.HasMore)
			busy = prop.ReadBool(o.Busy)
		}
		return tablecore.ResolvePagination(tablecore.PaginationInput{
			Page:              page,
			Total:             total,
			HasMore:           hasMore,
			More:              o.More,
			Busy:              busy,
			InheritedDisabled: inheritedDis,
			HasPreviousCB:     o.OnPrevious != nil,
			HasNextCB:         o.OnNext != nil,
		})
	}

	planMemo := ui.NewMemoFunc(func() *tablecore.PaginationPlan {
		p := planFor(effDis.Get(), false)
		return &p
	}, func(a, b *tablecore.PaginationPlan) bool { return *a == *b })

	root.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
			ui.Text(func() string {
				plan := planMemo.Get()
				statusKey := "paginationStatusTotal"
				if plan.TotalUnknown {
					statusKey = "paginationStatusUnknown"
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), statusKey, map[string]any{
					"page":     readInt(o.Page),
					"pageSize": readInt(o.PageSize),
					"loaded":   readInt(o.Loaded),
					"total":    readInt(o.Total),
				})
			}).Style(s.FontFeatures("tnum"), paintutil.MutedCaption(tokens))

			if o.Busy != nil {
				hidden := c.WindowHidden()
				ui.Show(func() bool {
					_ = hidden.Get()
					return o.Busy()
				}, func() {
					ui.Text(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "paginationLoading", nil)
					}).Style(paintutil.SecondaryCaption(tokens), s.FontWeight(s.Medium)).Role(ui.RoleStatus)
				})
			}
		})

		button.ActionGroup().Style(s.NoShrink(true)).Children(func() {
			if !o.More {
				prev := button.Button(
					func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "paginationPrevious", nil) },
					button.Options{
						Style: button.Style{
							Busy: o.Busy,
						},
					},
				).Disabled(func() bool { return planMemo.Get().PreviousDisabled })
				mount.BindGuardedClick(prev, func() bool {
					return planFor(isDisabledNow(), true).CanPrevious
				}, func() {
					if o.OnPrevious != nil {
						o.OnPrevious()
					}
				})
			}

			nextKey := "paginationNext"
			if o.More {
				nextKey = "paginationLoadMore"
			}
			next := button.LoadingButton(
				func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), nextKey, nil)
				},
				button.Options{
					Style: button.Style{
						Busy: o.Busy,
					},
				},
			).Disabled(func() bool { return planMemo.Get().NextDisabled })
			mount.BindGuardedClick(next, func() bool {
				return planFor(isDisabledNow(), true).CanNext
			}, func() {
				if o.OnNext != nil {
					o.OnNext()
				}
			})
		})
	})

	return root
}

// PageNavOptions configures bounded 1-based page-number navigation.
// Page and pageCount are caller-owned facts passed positionally to PageNav;
// pageCount <= 0 renders an empty navigation landmark without inventing a page.
// Displayed page clamps into 1..pageCount without mutating caller state or
// firing OnPageChange during render. OnPageChange reports explicit user
// navigation intents (1..pageCount) only when the target page differs from the
// clamped current page and OnPageChange is non-nil. Disable the control using
// native Element.Disabled on the returned element or an ancestor container,
// and configure reduced motion via theme.WithReducedMotion or motion.Adopt.
type PageNavOptions struct {
	// Label overrides the localized accessible name of the page navigation landmark.
	Label prop.Text
	// Busy indicates an active page load and suspends further navigation intents.
	Busy prop.Bool
	// OnPageChange reports an explicit one-based target page chosen by the user.
	OnPageChange func(page int)
}

var (
	pageNavMarkSpring = ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0.06, Precision: 0.05}
	pageNavBeltSpring = ui.SpringOptions{Duration: 340 * time.Millisecond, Bounce: 0.04, Precision: 0.05}
)

// PageNav renders compact 1-based page navigation with previous/next arrows,
// a centered five-page sliding window, and a spring-animated current-page mark.
// For collections whose total count is unknown, use Pagination with Total < 0
// or More instead of inventing a synthetic pageCount.
func PageNav[P prop.IntValue, C prop.IntValue](page P, pageCount C, o PageNavOptions) ui.Element {
	readPage, _, _ := intSource(page)
	readCount, _, _ := intSource(pageCount)
	return mountPageNav(readPage, readCount, o)
}

func mountPageNav(readPage, readCount func() int, o PageNavOptions) ui.Element {
	c := ui.Current()

	root := ui.Row().
		Style(s.NoShrink(true), s.Align(s.Center), s.Gap(tablecore.PageNavSlotGap)).
		Role(ui.RoleNavigation).
		Label(func() string {
			if lbl := prop.ReadText(o.Label); lbl != "" {
				return lbl
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "paginationLabel", nil)
		}).
		DimDisabled(false)

	if o.Busy != nil {
		root.Busy(o.Busy)
	}

	tokens := paintutil.ObserveTheme(root)
	effDis := observeTableDisabled(root)
	disProbe := paintutil.DisabledProbe(root)
	isDisabledNow := func() bool {
		ui.Flush()
		if !root.Valid() {
			return true
		}
		if disProbe.Valid() {
			if !paintutil.DisabledNow(root, disProbe) {
				return false
			}
			_, _, ok := root.WindowToLocal(0, 0)
			return ok || effDis.Peek()
		}
		return effDis.Peek()
	}
	if o.Busy != nil {
		root.Style(s.Opacity(func() float32 {
			if o.Busy() && !effDis.Get() {
				return 0.72
			}
			return 1
		}))
	}

	rtlReader := mount.WatchRTL(c, root)
	inView := root.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()
	reduced := motion.Reduced()

	planFor := func(inheritedDis bool, peek bool) tablecore.PageNavPlan {
		var page, count int
		var busy bool
		if peek {
			page = ui.Untrack(readPage)
			count = ui.Untrack(readCount)
			busy = readers.PeekBool(o.Busy)
		} else {
			page = readPage()
			count = readCount()
			busy = prop.ReadBool(o.Busy)
		}
		return tablecore.ResolvePageNav(tablecore.PageNavInput{
			Page:        page,
			PageCount:   count,
			Disabled:    inheritedDis,
			Busy:        busy,
			HasOnChange: o.OnPageChange != nil,
		})
	}

	planMemo := ui.NewMemoFunc(func() *tablecore.PageNavPlan {
		p := planFor(effDis.Get(), false)
		return &p
	}, func(a, b *tablecore.PageNavPlan) bool { return *a == *b })

	initPlan := *planMemo.Peek()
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
	readers.WatchAny(func() any {
		return motionSnap{
			plan:      *planMemo.Get(),
			reduced:   reduced.Get(),
			winHidden: winHidden.Get(),
			inView:    inView.Get(),
			disabled:  effDis.Get(),
			rtl:       rtlReader.Get(),
		}
	}, func(raw, _ any) {
		next := raw.(motionSnap)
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
		plan := *planMemo.Get()
		out := &layoutSnap{}
		if !plan.Empty {
			dis := effDis.Get()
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
		plan := planFor(isDisabledNow(), true)
		if next, ok := tablecore.ResolvePageNavAction(plan, kind, target); ok && o.OnPageChange != nil {
			o.OnPageChange(next)
		}
	}

	root.Children(func() {
		ui.Show(func() bool { return !planMemo.Get().Empty }, func() {
			// Previous arrow button.
			pageNavArrowButton(
				func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "paginationPrevious", nil) },
				func() *ui.SVG {
					if rtlReader.Get() {
						return icons.ChevronRight()
					}
					return icons.ChevronLeft()
				},
				func() bool { return planMemo.Get().PrevDisabled },
				func() bool { return planMemo.Get().PrevDim },
				isDisabledNow,
				func() { dispatchAction(tablecore.PageNavPrevious, 0) },
			)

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
						dis := effDis.Get()
						bg, border := tok.Surface.Raised, tok.Border.Control
						if dis {
							bg, border = tok.Disabled.Surface, tok.Disabled.Border
						}
						base := s.Of(
							s.Background(bg),
							s.BorderWidth(1),
							s.BorderColor(border),
							s.Disabled(
								s.Background(tok.Disabled.Surface),
								s.BorderColor(tok.Disabled.Border),
								s.Shadow(s.BoxShadow{}),
							),
						)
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
						findTransit := func(l *layoutSnap) tablecore.PageNavTransitSlot {
							for i := range l.transitN {
								if l.transit[i].Page == page {
									return l.transit[i]
								}
							}
							return tablecore.PageNavTransitSlot{Page: page}
						}
						fontTierMemo := ui.NewMemo(func() tablecore.PageNavFontTier {
							return findTransit(layoutMemo.Get()).FontTier
						})
						type transitPose struct {
							startX float32
							alpha  float32
							rtl    bool
						}
						readTransitPose := func(peek bool) transitPose {
							var l *layoutSnap
							var rtl bool
							if peek {
								l = layoutMemo.Peek()
								rtl = rtlReader.Peek()
							} else {
								l = layoutMemo.Get()
								rtl = rtlReader.Get()
							}
							sl := findTransit(l)
							return transitPose{startX: sl.StartX, alpha: sl.Alpha, rtl: rtl}
						}
						posX := ui.NewAnimated(0, ui.Animation{Duration: time.Nanosecond, NonMotion: true})
						opAnim := ui.NewAnimated(1, ui.Animation{Duration: time.Nanosecond, NonMotion: true})
						syncTransit := func(p transitPose) {
							if p.rtl {
								posX.Jump(-p.startX)
							} else {
								posX.Jump(p.startX)
							}
							opAnim.Jump(p.alpha)
						}
						syncTransit(readTransitPose(true))
						ui.Watch(func() transitPose {
							return readTransitPose(false)
						}, func(next, _ transitPose) {
							syncTransit(next)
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
								tier := fontTierMemo.Get()
								return s.Of(
									s.SingleLine(true),
									s.FontSize(pageNavFontSize(tier, tok.Typography)),
									s.FontWeight(s.Regular),
									s.FontFeatures("tnum"),
									s.TextColor(tok.Text.Muted),
								)
							})).AccessHidden(true)
						})
					})

					ui.For(windowPages.Get, func(p int) int { return p }, func(page int) {
						findWindow := func(l *layoutSnap) tablecore.PageNavWindowSlot {
							for i := range l.windowN {
								if l.window[i].Page == page {
									return l.window[i]
								}
							}
							return tablecore.PageNavWindowSlot{Page: page}
						}
						// Separate layout/accessibility fields from per-frame pose so
						// beltAnim spring ticks only drive posX/opAnim without re-running
						// button style/accessibility bindings every frame.
						type windowSlotMeta struct {
							active       bool
							fontTier     tablecore.PageNavFontTier
							ignoreInput  bool
							accessHidden bool
						}
						slotMemo := ui.NewMemo(func() windowSlotMeta {
							sl := findWindow(layoutMemo.Get())
							return windowSlotMeta{
								active:       sl.Active,
								fontTier:     sl.FontTier,
								ignoreInput:  sl.IgnoreInput,
								accessHidden: sl.AccessHidden,
							}
						})
						type slotPose struct {
							startX     float32
							alpha      float32
							hasOpacity bool
							rtl        bool
						}
						readSlotPose := func(peek bool) slotPose {
							var l *layoutSnap
							var rtl bool
							if peek {
								l = layoutMemo.Peek()
								rtl = rtlReader.Peek()
							} else {
								l = layoutMemo.Get()
								rtl = rtlReader.Get()
							}
							sl := findWindow(l)
							return slotPose{startX: sl.StartX, alpha: sl.Alpha, hasOpacity: sl.HasOpacity, rtl: rtl}
						}
						posX := ui.NewAnimated(0, ui.Animation{Duration: time.Nanosecond, NonMotion: true})
						opAnim := ui.NewAnimated(1, ui.Animation{Duration: time.Nanosecond, NonMotion: true})
						syncSlot := func(p slotPose) {
							if p.rtl {
								posX.Jump(-p.startX)
							} else {
								posX.Jump(p.startX)
							}
							if p.hasOpacity {
								opAnim.Jump(p.alpha)
							} else {
								opAnim.Jump(1)
							}
						}
						syncSlot(readSlotPose(true))
						ui.Watch(func() slotPose {
							return readSlotPose(false)
						}, func(next, _ slotPose) {
							syncSlot(next)
						})

						btn := button.Button(strconv.Itoa(page), button.Options{
							Style: button.Style{
								Size:     button.Small,
								Variant:  button.Quiet,
								Pill:     true,
								Selected: func() bool { return slotMemo.Get().active },
							},
						}).Disabled(func() bool { return !planMemo.Get().Interactive })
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
								dis := effDis.Get()
								interactive := planMemo.Get().Interactive
								base := s.FontSize(pageNavFontSize(slot.fontTier, tok.Typography))
								if slot.active {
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
										s.Disabled(s.TextColor(tok.Disabled.Text)),
									)
								}
								if interactive && !dis && !slot.ignoreInput {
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
						btn.IgnoreInput(func() bool { return slotMemo.Get().ignoreInput })
						btn.AccessHidden(func() bool { return slotMemo.Get().accessHidden })
						ui.Watch(func() bool { return slotMemo.Get().active }, func(active, _ bool) {
							if !btn.Valid() {
								return
							}
							if active {
								btn.Current(ui.CurrentPage)
							} else {
								btn.Current(ui.CurrentNone)
							}
						})

						mount.BindGuardedClick(btn, func() bool {
							if isDisabledNow() {
								return false
							}
							slot := slotMemo.Peek()
							return !slot.active && !slot.ignoreInput
						}, func() {
							dispatchAction(tablecore.PageNavJump, page)
						})
					})
				})
			})

			// Next arrow button.
			pageNavArrowButton(
				func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "paginationNext", nil) },
				func() *ui.SVG {
					if rtlReader.Get() {
						return icons.ChevronLeft()
					}
					return icons.ChevronRight()
				},
				func() bool { return planMemo.Get().NextDisabled },
				func() bool { return planMemo.Get().NextDim },
				isDisabledNow,
				func() { dispatchAction(tablecore.PageNavNext, 0) },
			)
		})
	})

	return root
}

func pageNavArrowButton(
	label func() string,
	icon func() *ui.SVG,
	disabled func() bool,
	dim func() bool,
	isDisabledNow func() bool,
	onClick func(),
) ui.Element {
	btn := button.Button(label, button.Options{
		Icon: icon,
		Style: button.Style{
			Size:     button.Small,
			Variant:  button.Quiet,
			IconOnly: true,
			Pill:     true,
		},
	}).Disabled(disabled)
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
	mount.BindGuardedClick(btn, func() bool {
		return !isDisabledNow() && !ui.Untrack(disabled)
	}, onClick)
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
