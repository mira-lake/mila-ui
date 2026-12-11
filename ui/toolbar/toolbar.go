package toolbar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Align controls horizontal placement of inline items when all items fit
// inside the toolbar's available width.
type Align uint8

const (
	// AlignStart packs items from the inline start edge.
	AlignStart Align = iota
	// AlignEnd packs items against the inline end edge.
	AlignEnd
)

// OverflowSummary controls how hidden item badges are summarized on the
// trailing overflow trigger. Hidden item counts are never combined with
// notification or status counts.
type OverflowSummary uint8

const (
	// OverflowSummaryDot marks the overflow trigger with a semantic dot when
	// at least one hidden enabled item carries a visible badge.
	OverflowSummaryDot OverflowSummary = iota
	// OverflowSummaryNone suppresses automatic badge summarization on the
	// overflow trigger while preserving individual badges inside the menu.
	OverflowSummaryNone
)

// ItemVariant selects the resting visual emphasis of an inline toolbar item.
type ItemVariant uint8

const (
	// VariantQuiet renders a low-emphasis toolbar face with hover and press states.
	VariantQuiet ItemVariant = iota
	// VariantSubtle renders a soft surface fill and hairline border at rest.
	VariantSubtle
	// VariantPrimary highlights the primary action in the toolbar.
	VariantPrimary
	// VariantDanger marks a destructive toolbar action.
	VariantDanger
	// VariantFilter underlines the checked category and sets a trailing badge
	// value as secondary text on the same baseline.
	VariantFilter
)

// State retains per-instance interaction state for one mounted Toolbar,
// including whether its overflow menu is currently open. Callers may pass nil
// when external observation or programmatic dismissal is unnecessary.
type State struct {
	MoreOpen bool
	closeGen uint64
}

// Close dismisses open overflow and inline dropdown menus. Hosts retaining
// State across mounts can call Close before unmounting or replacing bound
// content to dismiss active menus even while the toolbar stays mounted.
func (s *State) Close() {
	if s != nil {
		s.MoreOpen = false
		s.closeGen++
	}
}

// Item describes one command, persistent toggle, immediate switch, or submenu
// inside a Toolbar Group. Use a stable, unique ID for action dispatch and
// identity across edits. An unnamed inline item uses its source slot and label.
type Item struct {
	ID          string
	Label       string
	Description string
	Tooltip     string
	Icon        *ui.SVG
	IconBadge   *badge.Options
	Badge       *badge.Options
	Shortcut    *menu.MenuShortcut
	Variant     ItemVariant
	ShowLabel   bool
	Pinned      bool
	Disabled    bool
	Busy        bool
	Danger      bool
	KeepOpen    bool
	// Checked turns the item into a persistent toggle button when non-nil,
	// or an immediate pill switch when paired with Switch: true.
	Checked  *bool
	Switch   bool
	Children []menu.MenuGroup
	OnClick  func()
}

// Group clusters related toolbar items separated by visual dividers inline
// and menu separators (with optional group headings) when overflowed.
type Group struct {
	ID    string
	Label string
	Items []Item
}

// Options configures layout, sizing, overflow summarization, and shared
// action dispatch for a Toolbar.
type Options struct {
	// FontSize sets the label size used for layout and rendering. Zero uses the body size.
	FontSize        float32
	Label           string
	MoreLabel       string
	MoreIcon        *ui.SVG
	MoreBadge       *badge.Options
	OverflowSummary OverflowSummary
	Size            theme.ControlSize
	Align           Align
	Chrome          bool // Chrome adds a padded frame around the toolbar.
	Disabled        bool
	ReduceMotion    bool
	// Width sets the overflow budget in DIP when positive. With Chrome,
	// AlignStart wraps the frame within that budget and AlignEnd keeps its full width.
	// A nonpositive Width uses FillWidth. In a horizontal ui.Row with siblings,
	// wrap the toolbar in a Grow(1).MinWidth(0) slot or pass a positive Width.
	Width         float32
	MenuWidth     float32
	MenuMaxHeight float32
	OnAction      func(id string)
}

type toolbarGuard struct {
	host *State
	core toolbarcore.State
}

// Toolbar renders a single-line native RoleToolbar with horizontal roving
// focus, folding non-fitting items from the trailing end into a rich overflow
// menu. Both inline items and overflow menu entries operate on the same
// caller-owned state and callbacks without index-based aliasing. A nil state
// uses element-local fallback state scoped to the mounted toolbar lifetime.
func Toolbar(c *ui.Context, state *State, groups []Group, o Options) ui.Element {
	tok := theme.TokensOf(c)
	o.FontSize = toolbarcore.NormalizeFontSize(o.FontSize, tok.Typography.Body)
	barLabel := o.Label
	if barLabel == "" {
		barLabel = i18n.Text(c, "toolbarLabel", nil)
	}

	explicitW := toolbarcore.SanitizePositiveWidth(o.Width)
	windowHidden := c.WindowHidden()
	root := ui.Row(c).MinWidth(0).AlignItems(ui.Center).Gap(toolbarcore.ItemGap).
		FontSize(o.FontSize).Role(ui.RoleToolbar).Label(barLabel).FocusGroup(ui.Horizontal).Disabled(o.Disabled || windowHidden)
	if explicitW > 0 {
		if o.Chrome && o.Align == AlignStart {
			root.MaxWidth(explicitW).AlignSelf(ui.Start).Shrink(0)
		} else {
			root.Width(explicitW).Shrink(0)
		}
	} else {
		root.FillWidth()
	}
	if o.Align == AlignEnd {
		root.Justify(ui.End)
	}
	if o.Chrome {
		root.Padding(3).Radius(theme.OuterRadius(tok.Radius.Control, 2)).Background(tok.Surface.Base).Border(1, tok.Border.Subtle)
	}

	mount.Bind(c, root, "toolbar-state", state, (*State).Close)
	guard := ui.Local(root, "mila-toolbar-guard", func() toolbarGuard { return toolbarGuard{} })
	hostChanged := guard.host != state
	hadHost := guard.host != nil
	var hostCloseGen uint64
	if state != nil {
		hostCloseGen = state.closeGen
	}
	guard.core.SyncHost(hostChanged, hadHost, state != nil, hostCloseGen)
	guard.host = state

	moreOpenPtr := &guard.core.LocalMoreOpen
	if state != nil {
		moreOpenPtr = &state.MoreOpen
	}

	bounds := root.LayoutBounds()
	layoutHidden := guard.core.UpdateLayoutHidden(bounds.H)
	winW, _ := c.Size()
	budgetRes := guard.core.ResolveBudget(toolbarcore.BudgetInput{
		ExplicitWidth: explicitW,
		BoundsW:       bounds.W,
		WindowW:       winW,
		ControlHeight: o.Size.Height(),
		Chrome:        o.Chrome,
	})
	if budgetRes.NeedLayoutFrame {
		motion.RequestLayoutFrame(c)
	}
	if explicitW <= 0 {
		observeToolbarLayout(c, root, budgetRes.AvailW)
	}
	if budgetRes.CollapseChrome {
		root.Padding(0).Border(0, tok.Border.Subtle)
	}

	partitionToolbar(c, &guard.core.Layout, groups, budgetRes.Budget, budgetRes.MoreW, o)
	layout := &guard.core.Layout
	hasMore := layout.HasOverflow()

	// A hidden layout can regain height without another host event. Observe
	// that transition and late ancestor disables in the committed tree.
	var collapsed *ui.Rect
	if layoutHidden {
		visual := root.Bounds()
		collapsed = &visual
	}
	layoutReady := overlay.WatchAnchorLayout(c, root, root, collapsed)
	o.Disabled = root.IsDisabled() || layoutHidden || !layoutReady
	if !hasMore || o.Disabled {
		*moreOpenPtr = false
	}

	hadFocusWithin := root.FocusWithin()
	prevMoreOpen := guard.core.WasMoreOpen
	prevInline := guard.core.InlineKey
	prevMoreFocused := guard.core.MoreFocused
	builtHostGen := guard.core.HostGen
	builtCloseGen := guard.core.CloseGen
	inlineHostValid := func() bool {
		return guard.core.HostGen == builtHostGen && !c.WindowHidden()
	}
	popupEpochValid := func() bool {
		var liveCloseGen uint64
		if state != nil {
			liveCloseGen = state.closeGen
		}
		return guard.core.CheckEpoch(builtHostGen, builtCloseGen, state != nil, liveCloseGen)
	}

	var (
		nearInline          ui.Element
		lastInline          ui.Element
		moreParts           ui.MenuParts
		moreOpenLocal       bool
		activeInline        *bool
		activeKey           toolbarcore.ItemKey
		activeItem          Item
		activeParts         ui.MenuParts
		prevInlineAvailable bool
	)

	root.Children(func() {
		focusPass := guard.core.BeginFocusPass(prevInline)
		guard.core.SlotIndex.IndexInlineSlots(layout, focusPass.PrevFocusKey.ID, func(gi, ii int) string {
			return groups[gi].Items[ii].ID
		})
		defer guard.core.SlotIndex.Reset()

		var sepTracker toolbarcore.GroupSeparatorTracker
		divLen := toolbarcore.DividerLength(coreSize(o.Size))

		for gi := range layout.GroupCount() {
			span := layout.Group(gi)
			grp := &groups[gi]
			if _, sep, seq := sepTracker.Next(span.Kept() > 0); sep {
				c.Key(toolbarcore.ScopedKey("sep", grp.ID, seq))
				divider.Divider(c, divider.Options{
					Orientation: ui.Vertical,
					Hairline:    true,
					Length:      divLen,
					Decorative:  true,
				}).Margin(0, 2)
			}

			for ii := range span.Count {
				flatIdx := span.Start + ii
				fit := layout.Item(flatIdx)
				source := &grp.Items[ii]
				if !fit.Kept && source.ID != focusPass.PrevFocusKey.ID {
					continue
				}
				key := toolbarcore.InlineItemKey(builtHostGen, source.ID, source.Label, flatIdx, guard.core.SlotIndex.FirstSlot(source.ID))
				if !fit.Kept {
					focusPass.ObserveFolded(key, itemMeta(*source).Unavailable())
					continue
				}
				c.Key(key.ElementKey())
				item := *source
				item.Disabled = item.Disabled || o.Disabled
				if fit.Compact {
					item.ShowLabel = false
				}

				meta := itemMeta(item)
				var elem ui.Element
				switch meta.InlineKind() {
				case toolbarcore.InlineSubmenu:
					available := !meta.Unavailable()
					wasOpen, open := toolbarcore.InlineSubmenuStep(key, prevInline, !available, *moreOpenPtr)
					prevInlineAvailable = prevInlineAvailable || (wasOpen && available)
					// MenuBase binds to this pass's open flag for this trigger.
					parts := renderInlineMenuTrigger(c, &open, item, fit.Width, o)
					elem = parts.Trigger
					if !available || elem.IsDisabled() {
						open = false
					}
					if open {
						take, clearPrev := toolbarcore.SelectActiveInline(activeInline != nil, wasOpen)
						if take {
							if clearPrev {
								*activeInline = false
							}
							activeInline, activeKey, activeItem, activeParts = &open, key, item, parts
						} else {
							open = false
						}
					}
				case toolbarcore.InlineSwitch:
					elem = renderInlineSwitch(c, item, fit.Width, o, inlineHostValid)
				default:
					elem = renderInlineActionOrToggle(c, item, fit.Width, o, inlineHostValid)
				}

				becameNearest, becameLast := focusPass.ObserveInline(flatIdx, key, elem.IsDisabled(), elem.Focused(), &guard.core)
				if becameNearest {
					nearInline = elem
				}
				if becameLast {
					lastInline = elem
				}
			}
		}

		if hasMore {
			c.Key(toolbarcore.MoreElementKey(builtHostGen))
			moreOpenLocal = !o.Disabled && *moreOpenPtr
			moreParts = renderMoreTrigger(c, &moreOpenLocal, groups, layout, budgetRes.MoreW, o)
			if o.Disabled || moreParts.Trigger.IsDisabled() {
				moreOpenLocal = false
			}
			focusPass.ObserveMore(moreParts.Trigger.Focused(), &guard.core)
		}

		decision := toolbarcore.ArbitratePopups(prevInline, prevMoreOpen, activeInline != nil, activeKey, hasMore, moreOpenLocal)
		if decision.ClearActiveInline && activeInline != nil {
			*activeInline = false
			activeInline = nil
		}
		guard.core.InlineKey = toolbarcore.ItemKey{}

		switch decision.Mode {
		case toolbarcore.PopupInline:
			guard.core.InlineKey = activeKey
			*moreOpenPtr = false
			if decision.FocusInlineTrigger {
				activeParts.Trigger.Focus()
				c.After(time.Nanosecond)
			}
			anchorGuard := overlay.WatchAnchor(c, activeParts.Trigger, nil, func() {
				*activeInline = false
				guard.core.InlineKey = toolbarcore.ItemKey{}
				guard.core.SubmenuActions.Reset()
			})
			if anchorGuard != nil {
				available := func() bool {
					return popupEpochValid() && anchorGuard()
				}
				buildInlinePopup(c, activeParts, &guard.core, activeItem, o, available)
			} else {
				guard.core.SubmenuActions.Reset()
			}
			if !*activeInline {
				guard.core.InlineKey = toolbarcore.ItemKey{}
			}
		case toolbarcore.PopupMore:
			guard.core.SubmenuActions.Reset()
			moreOpenLocal = decision.MoreOpen
			*moreOpenPtr = moreOpenLocal
			// MyGo may close the menu before dispatching the selected item.
			// Keep the guard independent of that normal close.
			var anchorGuard func() bool
			if moreOpenLocal {
				anchorGuard = overlay.WatchAnchor(c, moreParts.Trigger, nil, func() { *moreOpenPtr = false })
			}
			if anchorGuard != nil {
				if decision.FocusMoreTrigger {
					moreParts.Trigger.Focus()
					c.After(time.Nanosecond)
				}
				popupGuard := func() bool {
					return popupEpochValid() && anchorGuard()
				}
				built := buildOverflowPopup(c, moreParts, groups, &guard.core, o, popupGuard)
				*moreOpenPtr = moreOpenLocal && built
			}
		default:
			guard.core.ResetOverflowScratch()
			*moreOpenPtr = false
		}

		switch target := focusPass.ResolveRecovery(
			o.Disabled, *moreOpenPtr, activeInline != nil,
			hadFocusWithin, prevMoreOpen, prevMoreFocused, hasMore,
			prevInline, prevInlineAvailable,
		); target.Kind {
		case toolbarcore.FocusMore:
			moreParts.Trigger.Focus()
			guard.core.MoreFocused = true
		case toolbarcore.FocusInline:
			if target.UseLast && lastInline.Valid() {
				lastInline.Focus()
			} else if nearInline.Valid() {
				nearInline.Focus()
			}
		}

		guard.core.WasMoreOpen = *moreOpenPtr
	})

	return root
}
