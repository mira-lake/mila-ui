package table

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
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
	switch {
	case s.Error != "":
		key := "collectionError"
		if s.Count > 0 {
			key = "collectionErrorRetained"
		}
		ui.Text(c, i18n.Text(c, key, map[string]any{"error": s.Error})).Role(ui.RoleStatus).TextColor(theme.TokensFor(c.Theme()).Status.Danger.Text)
	case s.Loading:
		key := "collectionLoading"
		if s.Count > 0 {
			key = "collectionLoadingRetained"
		}
		ui.Text(c, i18n.Text(c, key, nil)).Role(ui.RoleStatus)
	case s.Unknown:
		ui.Text(c, i18n.Text(c, "collectionUnknown", nil)).Role(ui.RoleStatus)
	case s.Count == 0:
		ui.Text(c, i18n.Text(c, "collectionEmpty", nil)).Role(ui.RoleStatus).TextColor(theme.TokensFor(c.Theme()).Text.Muted)
	}
}

// PageOptions describes a caller-owned page (one based). Total < 0 is unknown,
// including when Loaded is positive. HasMore is authoritative in that case.
// More shows a Load more action wired to Next and omits Previous.
// Callbacks are local intents; the consumer adopts actual results separately.
type PageOptions struct {
	Page, PageSize, Loaded, Total int
	HasMore, More, Busy           bool
	Previous, Next                func()
}

// Pagination presents explicit previous/next or load-more intentions. It never
// infers network page size from the viewport or mutates selection/query/scroll.
func Pagination(c *ui.Context, o PageOptions) ui.Element {
	tok := theme.TokensFor(c.Theme())
	return button.ActionGroup(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Busy(o.Busy).Children(func() {
		statusKey := "paginationStatusTotal"
		args := map[string]any{
			"page":     o.Page,
			"pageSize": o.PageSize,
			"loaded":   o.Loaded,
			"total":    o.Total,
		}
		if o.Total < 0 {
			statusKey = "paginationStatusUnknown"
		}
		ui.Row(c.Key("status")).AlignItems(ui.Center).Gap(8).Wrap().Children(func() {
			ui.Text(c, i18n.Text(c, statusKey, args)).FontFeatures("tnum").FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
			if o.Busy {
				c.Key("loading")
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					spinner.Spinner(c, spinner.Options{Size: spinner.XSmall, Color: tok.Text.Secondary}).AccessHidden(true)
					ui.Text(c, i18n.Text(c, "paginationLoading", nil)).FontSize(theme.FontCaption).FontWeight(500).TextColor(tok.Text.Secondary).Role(ui.RoleStatus)
				})
			}
		})
		c.Key("actions")
		button.ActionGroup(c).Shrink(0).Children(func() {
			if !o.More {
				c.Key("previous")
				prev := button.Button(c, i18n.Text(c, "paginationPrevious", nil), button.Options{
					Style: button.Style{
						Busy:     o.Busy,
						Disabled: !o.Busy && (o.Page <= 1 || o.Previous == nil),
					},
				})
				if !o.Busy && o.Page > 1 && o.Previous != nil {
					prev.OnClick(o.Previous)
				}
			}
			nextKey := "paginationNext"
			if o.More {
				nextKey = "paginationLoadMore"
			}
			c.Key("next")
			next := button.LoadingButton(c, i18n.Text(c, nextKey, nil), button.Options{
				Style: button.Style{
					Busy:     o.Busy,
					Disabled: !o.Busy && (!o.HasMore || o.Next == nil),
				},
			})
			if !o.Busy && o.HasMore && o.Next != nil {
				next.OnClick(o.Next)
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

const (
	pageNavSlotSize  float32 = 34
	pageNavSlotGap   float32 = 2
	pageNavPitch     float32 = pageNavSlotSize + pageNavSlotGap
	pageNavMaxWindow int     = 5
	pageNavFadeSpan  float32 = 22
	pageNavClipPadX  float32 = 14
	pageNavClipPadY  float32 = 4
)

var (
	pageNavMarkSpring = ui.SpringOptions{Duration: theme.DurationSpring, Bounce: 0.06, Precision: 0.05}
	pageNavBeltSpring = ui.SpringOptions{Duration: 340 * time.Millisecond, Bounce: 0.04, Precision: 0.05}
)

type pageNavMotionKey int

type pageNavItemKey struct {
	page int
}

type pageNavTransitKey struct {
	page int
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
	root := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(pageNavSlotGap).
		Role(ui.RoleNavigation).Label(label).Disabled(o.Disabled).Busy(o.Busy).DimDisabled(false)
	if o.Busy && !o.Disabled {
		root.Opacity(.72)
	}
	wasVisible := ui.Local(root, "visible", func() bool { return false })
	if o.PageCount <= 0 {
		*wasVisible = false
		return root
	}

	pageCount := o.PageCount
	page := min(max(o.Page, 1), pageCount)
	visible := min(pageNavMaxWindow, pageCount)
	maxStart := max(1, pageCount-visible+1)
	windowStart := min(max(page-2, 1), maxStart)
	windowEnd := windowStart + (visible - 1)

	interactive := !o.Disabled && !o.Busy && o.OnPageChange != nil
	onChange := o.OnPageChange
	inView := root.InView()
	*wasVisible = *wasVisible || inView
	tok := theme.TokensFor(c.Theme())
	still := o.ReduceMotion || c.Preferences().ReduceMotion || c.WindowHidden() || root.IsDisabled() || *wasVisible && !inView

	root.Children(func() {
		// Both springs measure distance from the viewport's logical start.
		markX := float32(page-windowStart) * pageNavPitch
		var beltX float32
		if !still {
			beltX, markX = pageNavMotionOffsets(c, pageCount, windowStart, maxStart, markX)
		}

		prevIcon, nextIcon := icons.ChevronLeft(), icons.ChevronRight()
		if c.Direction() == ui.RightToLeft {
			prevIcon, nextIcon = nextIcon, prevIcon
		}
		c.Key("previous")
		prevTarget := page - 1
		prevBoundary := page <= 1
		pageNavArrowButton(c, &tok, i18n.Text(c, "paginationPrevious", nil), prevIcon, !interactive || prevBoundary, o.Disabled || prevBoundary || onChange == nil, func() {
			onChange(prevTarget)
		})

		viewportW := float32(visible)*pageNavSlotSize + float32(visible-1)*pageNavSlotGap
		maxSlotX := float32(visible-1) * pageNavPitch
		beltSettled := pageNavAbs(beltX) <= 0.05

		c.Key("viewport")
		viewport := ui.Box(c).Shrink(0).Size(viewportW, pageNavSlotSize).ZIndex(0)
		viewport.Children(func() {
			c.Key("active-mark")
			pageNavActiveMark(c, &tok, markX, o.Disabled)

			c.Key("belt")
			clipW := viewportW + pageNavClipPadX*2
			clipH := pageNavSlotSize + pageNavClipPadY*2
			belt := ui.Box(c).Absolute().Start(-pageNavClipPadX).Top(-pageNavClipPadY).
				Size(clipW, clipH).Clip().HitTest(pageNavNoHitTest)
			belt.Children(func() {
				if !beltSettled {
					visMin := max(1-windowStart, int(math.Floor(float64(beltX-pageNavFadeSpan)/float64(pageNavPitch))))
					visMax := min(pageCount-windowStart, int(math.Ceil(float64(beltX+maxSlotX+pageNavFadeSpan)/float64(pageNavPitch))))
					for offset := visMin; offset <= visMax; offset++ {
						p := windowStart + offset
						if p >= windowStart && p <= windowEnd {
							continue
						}
						slotX := float32(offset)*pageNavPitch - beltX
						alpha := pageNavEdgeAlpha(slotX, maxSlotX)
						if alpha <= 0.01 {
							continue
						}
						c.Key(pageNavTransitKey{page: p})
						pageNavTransitItem(c, &tok, p, slotX, alpha, o.Disabled)
					}
				}

				for offset := range visible {
					targetPage := windowStart + offset
					slotX := float32(offset)*pageNavPitch - beltX
					alpha := float32(1)
					if !beltSettled {
						alpha = pageNavEdgeAlpha(slotX, maxSlotX)
						slotX = min(max(slotX, -pageNavPitch*2), viewportW+pageNavPitch*2)
					}
					c.Key(pageNavItemKey{page: targetPage})
					pageNavPageButton(c, &tok, targetPage, targetPage == page, slotX, alpha, interactive, o.Disabled, onChange)
				}
			})
		})

		c.Key("next")
		nextTarget := min(page, pageCount-1) + 1
		nextBoundary := page >= pageCount
		pageNavArrowButton(c, &tok, i18n.Text(c, "paginationNext", nil), nextIcon, !interactive || nextBoundary, o.Disabled || nextBoundary || onChange == nil, func() {
			onChange(nextTarget)
		})
	})
	return root
}

func pageNavMotionOffsets(c *ui.Context, pageCount, windowStart, maxStart int, markTarget float32) (beltX, markX float32) {
	// Retire the tracks when structure or motion preference changes. A fresh
	// native spring starts at its target, with no velocity from a previous jump.
	track := ui.Box(c.Key(pageNavMotionKey(pageCount))).Absolute().Size(0, 0).Invisible()
	previousStart := ui.Local(track, "window-start", func() int { return windowStart })
	delta := windowStart - *previousStart
	*previousStart = windowStart

	// The belt is always relative to the target window, never the global page.
	const beltTarget float32 = 0
	switch {
	case delta > 2 || delta < -2:
		// Far jumps enter near the destination instead of sweeping unrelated pages.
		entry := -1.5 * pageNavPitch
		if delta < 0 {
			entry = 1.5 * pageNavPitch
		}
		// Clamp in local units before adding any global page numbers.
		entry = min(max(entry, -float32(min(windowStart-1, 2))*pageNavPitch), float32(min(maxStart-windowStart, 2))*pageNavPitch)
		track.Jump("belt-x", entry)
	case delta != 0:
		// Sample at this frame's time before rebasing. Jump at the same time
		// preserves the spring velocity, including a mid-flight reversal.
		x := track.Spring("belt-x", beltTarget, pageNavBeltSpring)
		track.Jump("belt-x", x-float32(delta)*pageNavPitch)
	}
	return track.Spring("belt-x", beltTarget, pageNavBeltSpring), track.Spring("mark-x", markTarget, pageNavMarkSpring)
}

func pageNavArrowButton(c *ui.Context, tok *theme.Tokens, label string, icon *ui.SVG, disabled, dim bool, onClick func()) {
	btn := ui.ButtonBase(c).
		Size(pageNavSlotSize, pageNavSlotSize).Radius(pageNavSlotSize / 2).
		Center().Shrink(0).ZIndex(2).FocusRingOffset(-2).FocusRingColor(tok.Focus.Ring).
		Label(label).Tooltip(label).Disabled(disabled).DimDisabled(false)
	color := tok.Text.Muted
	if dim {
		btn.Opacity(.6)
	}
	if !btn.IsDisabled() {
		btn.Cursor(ui.CursorPointer).OnClick(onClick)
		if btn.Pressed() {
			color = tok.Text.Primary
			btn.Background(tok.Surface.Pressed)
		} else if btn.Hovered() {
			color = tok.Text.Primary
			btn.Background(tok.Surface.Hover)
		}
	}
	btn.Children(func() {
		ui.Icon(c, icon).Size(theme.IconDefault, theme.IconDefault).TextColor(color).AccessHidden(true)
	})
}

func pageNavActiveMark(c *ui.Context, tok *theme.Tokens, markX float32, disabled bool) {
	mark := ui.Box(c).Absolute().Start(markX).Top(0).
		Size(pageNavSlotSize, pageNavSlotSize).Radius(pageNavSlotSize/2).
		Background(tok.Surface.Raised).Border(1, tok.Border.Control).ZIndex(-1).
		AccessHidden(true).HitTest(pageNavNoHitTest)
	if disabled {
		mark.Opacity(.78)
	} else {
		tok.Shadow.Subtle.Apply(mark)
	}
}

func pageNavPageButton(c *ui.Context, tok *theme.Tokens, page int, active bool, slotX, alpha float32, interactive, groupDisabled bool, onChange func(int)) {
	btn := ui.ButtonBase(c).
		Absolute().Start(slotX+pageNavClipPadX).Top(pageNavClipPadY).
		Size(pageNavSlotSize, pageNavSlotSize).Radius(pageNavSlotSize / 2).
		Center().Shrink(0).FocusRingOffset(-2).FocusRingColor(tok.Focus.Ring).
		Label(i18n.Text(c, "paginationPage", map[string]any{"page": page})).
		Disabled(!interactive).DimDisabled(false)
	if alpha <= 0 {
		// Opacity alone leaves native input active. Keep the host's current
		// page readable to assistive technology even while its numeral enters.
		btn.IgnoreInput(true).AccessHidden(!active)
	}
	if groupDisabled {
		if active {
			alpha *= .78
		} else {
			alpha *= .45
		}
	}
	if alpha < 0.999 {
		btn.Opacity(alpha)
	}
	color := tok.Text.Muted
	weight := 400
	if active {
		btn.Current(ui.CurrentPage)
		color = tok.Text.Primary
		weight = 600
	} else if !btn.IsDisabled() {
		btn.Cursor(ui.CursorPointer).OnClick(func() {
			onChange(page)
		})
		if btn.Pressed() {
			color = tok.Text.Primary
			btn.Background(tok.Surface.Pressed)
		} else if btn.Hovered() {
			color = tok.Text.Primary
			btn.Background(tok.Surface.Hover)
		}
	}
	btn.Children(func() {
		ui.Text(c, strconv.Itoa(page)).
			SingleLine().FontSize(pageNavFontSize(page)).FontWeight(weight).
			FontFeatures("tnum").TextColor(color).AccessHidden(true)
	})
}

func pageNavTransitItem(c *ui.Context, tok *theme.Tokens, page int, slotX, alpha float32, groupDisabled bool) {
	if groupDisabled {
		alpha *= .45
	}
	ui.Box(c).
		Absolute().Start(slotX+pageNavClipPadX).Top(pageNavClipPadY).
		Size(pageNavSlotSize, pageNavSlotSize).Center().
		Opacity(alpha).AccessHidden(true).HitTest(pageNavNoHitTest).
		Children(func() {
			ui.Text(c, strconv.Itoa(page)).
				SingleLine().FontSize(pageNavFontSize(page)).FontWeight(400).
				FontFeatures("tnum").TextColor(tok.Text.Muted).AccessHidden(true)
		})
}

func pageNavFontSize(page int) float32 {
	switch {
	case page >= 10000:
		return theme.FontMicro
	case page >= 1000:
		return theme.FontCaption
	default:
		return theme.FontBody
	}
}

func pageNavEdgeAlpha(slotX, maxSlotX float32) float32 {
	if slotX < 0 {
		return min(max(1+slotX/pageNavFadeSpan, 0), 1)
	}
	if slotX > maxSlotX {
		return min(max(1-(slotX-maxSlotX)/pageNavFadeSpan, 0), 1)
	}
	return 1
}

func pageNavAbs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func pageNavNoHitTest(float32, float32, ui.Rect) bool { return false }

// StyleTreeRow styles a native TreeBase Item.Row without replacing its focus or
// keyboard engine. Call before Children; supply native Depth and selected ID match.
func StyleTreeRow(c *ui.Context, row ui.Element, depth int, selected bool) ui.Element {
	tok := theme.TokensFor(c.Theme())
	row.FillWidth().MinHeight(32).Gap(theme.SpaceInline).Padding(6, 8).PaddingStart(8+16*float32(depth)).Radius(c.Theme().Radius).Selected(selected).Border(1, ui.Transparent)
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
