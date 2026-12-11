package table

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tablecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// QueryBar groups caller-built query fields and distinct actions. Children wrap
// at the available width; caller owns query, filters and request lifecycle.
func QueryBar(c *ui.Context, children func()) ui.Element {
	return button.ActionGroup(c).FillWidth().AlignItems(ui.Center).Role(ui.RoleToolbar).
		Label(i18n.Text(c, "collectionQueryToolbar", nil)).Children(children)
}

// CollectionStatus describes data availability separately from retained rows.
// Unknown is not empty; Count is the number of currently available local rows.
type CollectionStatus struct {
	Count            int
	Unknown, Loading bool
	Error            string
}

// CollectionNotice renders availability without hiding or clearing caller rows.
func CollectionNotice(c *ui.Context, s CollectionStatus) {
	switch tablecore.ResolveCollectionNotice(s.Count, s.Unknown, s.Loading, s.Error) {
	case tablecore.NoticeError:
		ui.Text(c, i18n.Text(c, "collectionError", map[string]any{"error": s.Error})).Role(ui.RoleStatus).TextColor(theme.TokensOf(c).Status.Danger.Text)
	case tablecore.NoticeErrorRetained:
		ui.Text(c, i18n.Text(c, "collectionErrorRetained", map[string]any{"error": s.Error})).Role(ui.RoleStatus).TextColor(theme.TokensOf(c).Status.Danger.Text)
	case tablecore.NoticeLoading:
		ui.Text(c, i18n.Text(c, "collectionLoading", nil)).Role(ui.RoleStatus)
	case tablecore.NoticeLoadingRetained:
		ui.Text(c, i18n.Text(c, "collectionLoadingRetained", nil)).Role(ui.RoleStatus)
	case tablecore.NoticeUnknown:
		ui.Text(c, i18n.Text(c, "collectionUnknown", nil)).Role(ui.RoleStatus)
	case tablecore.NoticeEmpty:
		ui.Text(c, i18n.Text(c, "collectionEmpty", nil)).Role(ui.RoleStatus).TextColor(theme.TokensOf(c).Text.Muted)
	}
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

// paginationLive holds the current build's pagination plan and callbacks in
// ui.Local so deferred OnClick closures re-validate live availability instead
// of capturing stale page bounds or handlers. Bound click callbacks are cached
// once per instance so repeated builds allocate no replacement closures.
type paginationLive struct {
	plan          tablecore.PaginationPlan
	onPrevious    func()
	onNext        func()
	previousClick func()
	nextClick     func()
}

func (l *paginationLive) triggerPrevious() {
	if l.plan.CanPrevious && l.onPrevious != nil {
		l.onPrevious()
	}
}

func (l *paginationLive) triggerNext() {
	if l.plan.CanNext && l.onNext != nil {
		l.onNext()
	}
}

func (l *paginationLive) prevAction() func() {
	if l.previousClick == nil {
		l.previousClick = l.triggerPrevious
	}
	return l.previousClick
}

func (l *paginationLive) nextAction() func() {
	if l.nextClick == nil {
		l.nextClick = l.triggerNext
	}
	return l.nextClick
}

// Pagination presents explicit previous/next or load-more intentions. It never
// infers network page size from the viewport or mutates selection/query/scroll.
func Pagination(c *ui.Context, o PageOptions) ui.Element {
	tok := theme.TokensOf(c)
	root := button.ActionGroup(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Busy(o.Busy).Disabled(o.Disabled)
	plan := tablecore.ResolvePagination(tablecore.PaginationInput{
		Page:              o.Page,
		Total:             o.Total,
		HasMore:           o.HasMore,
		More:              o.More,
		Busy:              o.Busy,
		Disabled:          o.Disabled,
		InheritedDisabled: root.IsDisabled(),
		HasPreviousCB:     o.OnPrevious != nil,
		HasNextCB:         o.OnNext != nil,
	})
	live := ui.Local(root, "pagination-live", func() paginationLive { return paginationLive{} })
	live.plan = plan
	if plan.CanPrevious {
		live.onPrevious = o.OnPrevious
	} else {
		live.onPrevious = nil
	}
	if plan.CanNext {
		live.onNext = o.OnNext
	} else {
		live.onNext = nil
	}

	return root.Children(func() {
		statusKey := "paginationStatusTotal"
		args := map[string]any{
			"page":     o.Page,
			"pageSize": o.PageSize,
			"loaded":   o.Loaded,
			"total":    o.Total,
		}
		if plan.TotalUnknown {
			statusKey = "paginationStatusUnknown"
		}
		ui.Row(c.Key("status")).AlignItems(ui.Center).Gap(8).Wrap().Children(func() {
			ui.Text(c, i18n.Text(c, statusKey, args)).FontFeatures("tnum").FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			if o.Busy {
				c.Key("loading")
				ui.Text(c, i18n.Text(c, "paginationLoading", nil)).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Secondary).Role(ui.RoleStatus)
			}
		})
		c.Key("actions")
		button.ActionGroup(c).Shrink(0).Children(func() {
			if plan.ShowPrevious {
				c.Key("previous")
				prev := button.Button(c, i18n.Text(c, "paginationPrevious", nil), button.Options{
					Style: button.Style{
						Busy:     o.Busy,
						Disabled: plan.PreviousDisabled,
					},
				})
				if plan.CanPrevious {
					prev.OnClick(live.prevAction())
				}
			}
			nextKey := "paginationNext"
			if plan.NextIsLoadMore {
				nextKey = "paginationLoadMore"
			}
			c.Key("next")
			next := button.LoadingButton(c, i18n.Text(c, nextKey, nil), button.Options{
				Style: button.Style{
					Busy:     o.Busy,
					Disabled: plan.NextDisabled,
				},
			})
			if plan.CanNext {
				next.OnClick(live.nextAction())
			}
		})
	})
}

// PageNavOptions configures bounded 1-based page-number navigation.
// Page and PageCount are caller-owned facts; PageCount <= 0 renders an empty
// navigation landmark without inventing a page. Displayed Page clamps into
// 1..PageCount without mutating caller state or firing OnPageChange during render.
// OnPageChange reports explicit user navigation intents (1..PageCount) only when
// the target page differs from the clamped current page and OnPageChange is non-nil.
type PageNavOptions struct {
	Label                        string
	Page, PageCount              int
	Disabled, Busy, ReduceMotion bool
	OnPageChange                 func(page int)
}

var (
	pageNavMarkSpring = ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0.06, Precision: 0.05}
	pageNavBeltSpring = ui.SpringOptions{Duration: 340 * time.Millisecond, Bounce: 0.04, Precision: 0.05}
)

// pageNavLive holds the current build's page-nav plan and callback in ui.Local
// so deferred OnClick closures re-validate live bounds and enabled status
// through tablecore.ResolvePageNavAction at dispatch time. Bound callbacks are
// cached once per instance so repeated builds avoid per-render closure allocs.
type pageNavLive struct {
	plan          tablecore.PageNavPlan
	onChange      func(int)
	previousClick func()
	nextClick     func()
	slotPages     [tablecore.PageNavMaxWindow]int
	slotClicks    [tablecore.PageNavMaxWindow]func()
}

func (l *pageNavLive) triggerPrevious() {
	if next, ok := tablecore.ResolvePageNavAction(l.plan, tablecore.PageNavPrevious, 0); ok && l.onChange != nil {
		l.onChange(next)
	}
}

func (l *pageNavLive) triggerNext() {
	if next, ok := tablecore.ResolvePageNavAction(l.plan, tablecore.PageNavNext, 0); ok && l.onChange != nil {
		l.onChange(next)
	}
}

func (l *pageNavLive) triggerJump(page int) {
	if next, ok := tablecore.ResolvePageNavAction(l.plan, tablecore.PageNavJump, page); ok && l.onChange != nil {
		l.onChange(next)
	}
}

func (l *pageNavLive) prevAction() func() {
	if l.previousClick == nil {
		l.previousClick = l.triggerPrevious
	}
	return l.previousClick
}

func (l *pageNavLive) nextAction() func() {
	if l.nextClick == nil {
		l.nextClick = l.triggerNext
	}
	return l.nextClick
}

func (l *pageNavLive) slotAction(index int) func() {
	if l.slotClicks[index] == nil {
		idx := index
		l.slotClicks[index] = func() { l.triggerJump(l.slotPages[idx]) }
	}
	return l.slotClicks[index]
}

// PageNav renders compact 1-based page navigation with previous/next arrows,
// a centered five-page sliding window and a spring-animated current-page mark.
// Give the control a stable Context key before calling. For collections whose
// total count is unknown, use Pagination with Total < 0 or More instead of
// inventing a synthetic PageCount.
func PageNav(c *ui.Context, o PageNavOptions) ui.Element {
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "paginationLabel", nil)
	}
	root := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(tablecore.PageNavSlotGap).
		Role(ui.RoleNavigation).Label(label).Disabled(o.Disabled).Busy(o.Busy).DimDisabled(false)
	if o.Busy && !o.Disabled {
		root.Opacity(.72)
	}
	wasVisible := ui.Local(root, "visible", func() bool { return false })
	live := ui.Local(root, "nav-live", func() pageNavLive { return pageNavLive{} })

	disabled := o.Disabled || root.IsDisabled()
	plan := tablecore.ResolvePageNav(tablecore.PageNavInput{
		Page:        o.Page,
		PageCount:   o.PageCount,
		Disabled:    disabled,
		Busy:        o.Busy,
		HasOnChange: o.OnPageChange != nil,
	})
	live.plan = plan
	if plan.Interactive {
		live.onChange = o.OnPageChange
	} else {
		live.onChange = nil
	}
	if plan.Empty {
		*wasVisible = false
		live.slotPages = [tablecore.PageNavMaxWindow]int{}
		return root
	}

	inView := root.InView()
	*wasVisible = *wasVisible || inView
	tok := theme.TokensOf(c)
	still := motion.Reduced(c, o.ReduceMotion) || c.WindowHidden() || disabled || *wasVisible && !inView

	root.Children(func() {
		// Both springs measure distance from the viewport's logical start.
		markX := plan.MarkTargetX
		var beltX float32
		if !still {
			beltX, markX = pageNavMotionOffsets(c, plan)
		}

		prevIcon, nextIcon := icons.ChevronLeft(), icons.ChevronRight()
		if c.Direction() == ui.RightToLeft {
			prevIcon, nextIcon = nextIcon, prevIcon
		}
		c.Key("previous")
		pageNavArrowButton(c, i18n.Text(c, "paginationPrevious", nil), prevIcon, plan.PrevDisabled, plan.PrevDim, still, live.prevAction())

		var transitBuf [tablecore.PageNavMaxTransit]tablecore.PageNavTransitSlot
		var windowBuf [tablecore.PageNavMaxWindow]tablecore.PageNavWindowSlot
		transitN, windowN := tablecore.LayoutPageNavSlots(plan, beltX, disabled, &transitBuf, &windowBuf)
		live.slotPages = [tablecore.PageNavMaxWindow]int{}

		c.Key("viewport")
		viewport := ui.Box(c).Shrink(0).Size(plan.ViewportW, tablecore.PageNavSlotSize).ZIndex(0)
		viewport.Children(func() {
			c.Key("active-mark")
			pageNavActiveMark(c, &tok, markX, disabled)

			c.Key("belt")
			belt := ui.Box(c).Absolute().Start(-tablecore.PageNavClipPadX).Top(-tablecore.PageNavClipPadY).
				Size(plan.ClipW, plan.ClipH).Clip().HitTest(pageNavNoHitTest)
			belt.Children(func() {
				for i := range transitN {
					slot := transitBuf[i]
					c.Key("transit-" + strconv.Itoa(slot.Page))
					pageNavTransitItem(c, &tok, slot)
				}
				for i := range windowN {
					slot := windowBuf[i]
					live.slotPages[i] = slot.Page
					c.Key("page-" + strconv.Itoa(slot.Page))
					pageNavPageButton(c, &tok, slot, i, plan.Interactive, disabled, still, live)
				}
			})
		})

		c.Key("next")
		pageNavArrowButton(c, i18n.Text(c, "paginationNext", nil), nextIcon, plan.NextDisabled, plan.NextDim, still, live.nextAction())
	})
	return root
}

func pageNavMotionOffsets(c *ui.Context, plan tablecore.PageNavPlan) (beltX, markX float32) {
	// Retire the tracks when structure or motion preference changes. A fresh
	// native spring starts at its target, with no velocity from a previous jump.
	track := ui.Box(c.Key("motion-"+strconv.Itoa(plan.PageCount))).Absolute().Size(0, 0).Invisible()
	previousStart := ui.Local(track, "window-start", func() int { return plan.WindowStart })
	step := tablecore.PlanPageNavBeltStep(*previousStart, plan.WindowStart, plan.MaxStart)
	*previousStart = plan.WindowStart

	// The belt is always relative to the target window, never the global page.
	const beltTarget float32 = 0
	switch step.Op {
	case tablecore.PageNavBeltFarJump:
		track.Jump("belt-x", step.Offset)
	case tablecore.PageNavBeltRebase:
		// Sample at this frame's time before rebasing. Jump at the same time
		// preserves the spring velocity, including a mid-flight reversal.
		x := track.Spring("belt-x", beltTarget, pageNavBeltSpring)
		track.Jump("belt-x", tablecore.RebasePageNavBelt(x, step))
	}
	return track.Spring("belt-x", beltTarget, pageNavBeltSpring), track.Spring("mark-x", plan.MarkTargetX, pageNavMarkSpring)
}

func pageNavArrowButton(c *ui.Context, label string, icon *ui.SVG, disabled, dim, reduced bool, onClick func()) {
	btn := button.IconButton(c, label, icon, button.Style{
		Size: button.Small, Variant: button.Quiet, Pill: true, Disabled: disabled, ReduceMotion: reduced,
	}).Size(tablecore.PageNavSlotSize, tablecore.PageNavSlotSize).ZIndex(2).FocusRingOffset(-2)
	if dim {
		btn.Opacity(.6)
	}
	if !btn.IsDisabled() {
		btn.Cursor(ui.CursorPointer).OnClick(onClick)
	}
}

func pageNavActiveMark(c *ui.Context, tok *theme.Tokens, markX float32, disabled bool) {
	bg, border := tok.Surface.Raised, tok.Border.Control
	if disabled {
		bg, border = tok.Disabled.Surface, tok.Disabled.Border
	}
	mark := ui.Box(c).Absolute().Start(markX).Top(0).
		Size(tablecore.PageNavSlotSize, tablecore.PageNavSlotSize).Radius(theme.RadiusPill).
		Background(bg).Border(1, border).ZIndex(-1).
		AccessHidden(true).HitTest(pageNavNoHitTest)
	if !disabled {
		tok.Shadow.Subtle.Apply(mark)
	}
}

func pageNavPageButton(c *ui.Context, tok *theme.Tokens, slot tablecore.PageNavWindowSlot, slotIndex int, interactive, groupDisabled, reduced bool, live *pageNavLive) {
	btn := button.Button(c, strconv.Itoa(slot.Page), button.Options{
		Style: button.Style{
			Size: button.Small, Variant: button.Quiet, Pill: true,
			Selected: slot.Active, Disabled: !interactive, ReduceMotion: reduced,
		},
	}).Absolute().Start(slot.StartX).Top(slot.TopY).
		Size(tablecore.PageNavSlotSize, tablecore.PageNavSlotSize).Padding(0).Center().FocusRingOffset(-2).
		Label(i18n.Text(c, "paginationPage", map[string]any{"page": slot.Page})).
		FontSize(pageNavFontSize(slot.FontTier, tok.Typography)).FontFeatures("tnum").FontWeight(400)
	if slot.IgnoreInput {
		// Opacity alone leaves native input active. Keep the host's current
		// page readable to assistive technology even while its numeral enters.
		btn.IgnoreInput(true).AccessHidden(slot.AccessHidden)
	}
	if slot.HasOpacity {
		btn.Opacity(slot.Alpha)
	}
	if slot.Active {
		// The sliding mark paints the selected face beneath the numeral.
		ink := tok.Text.Primary
		if groupDisabled {
			ink = tok.Disabled.Text
		}
		btn.Current(ui.CurrentPage).Background(ui.Transparent).BorderColor(ui.Transparent).
			TextColor(ink).FontWeight(600)
	} else if !btn.IsDisabled() {
		if !slot.IgnoreInput {
			btn.Cursor(ui.CursorPointer).OnClick(live.slotAction(slotIndex))
		}
		if !btn.Hovered() && !btn.Pressed() {
			btn.TextColor(tok.Text.Muted)
		}
	}
}

func pageNavTransitItem(c *ui.Context, tok *theme.Tokens, slot tablecore.PageNavTransitSlot) {
	ui.Box(c).
		Absolute().Start(slot.StartX).Top(slot.TopY).
		Size(tablecore.PageNavSlotSize, tablecore.PageNavSlotSize).Center().
		Opacity(slot.Alpha).AccessHidden(true).HitTest(pageNavNoHitTest).
		Children(func() {
			ui.Text(c, strconv.Itoa(slot.Page)).
				SingleLine().FontSize(pageNavFontSize(slot.FontTier, tok.Typography)).FontWeight(400).
				FontFeatures("tnum").TextColor(tok.Text.Muted).AccessHidden(true)
		})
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

// StyleTreeRow styles a native TreeBase Item.Row without replacing its focus or
// keyboard engine. Call before Children; supply native Depth and selected ID match.
func StyleTreeRow(c *ui.Context, row ui.Element, depth int, selected bool) ui.Element {
	tok := theme.TokensOf(c)
	row.FillWidth().MinHeight(32).Gap(theme.SpaceInline).Padding(6, 8).PaddingStart(8+16*float32(depth)).Radius(tok.Radius.Control).Selected(selected).Border(1, ui.Transparent)
	if selected {
		fill := tok.Selection.Surface
		switch {
		case row.Pressed():
			fill = tok.Selection.SurfacePressed
		case row.Hovered():
			fill = tok.Selection.SurfaceHover
		}
		row.Background(fill).BorderColor(tok.Selection.Border).TextColor(tok.Selection.Text)
	} else if row.Pressed() {
		row.Background(tok.Surface.Pressed)
	} else if row.Hovered() {
		row.Background(tok.Surface.Hover)
	}
	if row.FocusVisible() {
		row.BorderColor(tok.Focus.Ring)
	}
	return row
}
