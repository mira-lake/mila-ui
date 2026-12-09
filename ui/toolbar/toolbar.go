package toolbar

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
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
	firstSlots    map[string]int
	measured      bool
	lastWinW      float32
	laidOut       bool
	host          *State
	hostGen       uint64
	closeGen      uint64
	localMoreOpen bool
	wasMoreOpen   bool
	inlineKey     toolbarItemKey
	focusIndex    int
	focusKey      toolbarItemKey
	moreFocused   bool
}

type toolbarItemKey struct {
	hostGen uint64
	id      string
	// An unnamed or repeated command uses its source slot and label.
	slot  int
	label string
}

func (k toolbarItemKey) elementKey() string {
	switch {
	case k.hostGen == 0 && k.slot == 0:
		return "item:" + k.id
	case k.slot == 0:
		return fmt.Sprintf("item:%d:%s", k.hostGen, k.id)
	case k.hostGen == 0:
		return fmt.Sprintf("item:%s#%d:%s", k.id, k.slot, k.label)
	default:
		return fmt.Sprintf("item:%d:%s#%d:%s", k.hostGen, k.id, k.slot, k.label)
	}
}

func toolbarMoreElementKey(hostGen uint64) string {
	if hostGen == 0 {
		return "more"
	}
	return fmt.Sprintf("more:%d", hostGen)
}

func toolbarScopedKey(prefix, id string, seq int) string {
	return fmt.Sprintf("%s:%s#%d", prefix, id, seq)
}

// Toolbar renders a single-line native RoleToolbar with horizontal roving
// focus, folding non-fitting items from the trailing end into a rich overflow
// menu. Both inline items and overflow menu entries operate on the same
// caller-owned state and callbacks without index-based aliasing. A nil state
// uses element-local fallback state scoped to the mounted toolbar lifetime.
func Toolbar(c *ui.Context, state *State, groups []Group, o Options) ui.Element {
	tok := theme.TokensOf(c)
	if !(o.FontSize > 0) {
		o.FontSize = tok.Typography.Body
	}
	barLabel := o.Label
	if barLabel == "" {
		barLabel = i18n.Text(c, "toolbarLabel", nil)
	}

	windowHidden := c.WindowHidden()
	root := ui.Row(c).MinWidth(0).AlignItems(ui.Center).Gap(toolbarItemGap).
		FontSize(o.FontSize).Role(ui.RoleToolbar).Label(barLabel).FocusGroup(ui.Horizontal).Disabled(o.Disabled || windowHidden)
	if o.Width > 0 {
		if o.Chrome && o.Align == AlignStart {
			root.MaxWidth(o.Width).AlignSelf(ui.Start).Shrink(0)
		} else {
			root.Width(o.Width).Shrink(0)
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
	guard := ui.Local(root, "mila-toolbar-guard", func() toolbarGuard { return toolbarGuard{firstSlots: make(map[string]int)} })
	if guard.host != state {
		if guard.host != nil || state != nil {
			guard.hostGen++
		}
		guard.host = state
		guard.closeGen = 0
		if state != nil {
			guard.closeGen = state.closeGen
		}
		guard.inlineKey = toolbarItemKey{}
		guard.wasMoreOpen = false
		guard.localMoreOpen = false
		guard.focusIndex = 0
		guard.focusKey = toolbarItemKey{}
		guard.moreFocused = false
	} else if state != nil && guard.closeGen != state.closeGen {
		guard.closeGen = state.closeGen
		guard.inlineKey = toolbarItemKey{}
		guard.wasMoreOpen = false
		guard.localMoreOpen = false
	}
	moreOpenPtr := &guard.localMoreOpen
	if state != nil {
		moreOpenPtr = &state.MoreOpen
	}

	bounds := root.LayoutBounds()
	layoutHidden := guard.laidOut && bounds.H == 0
	guard.laidOut = guard.laidOut || bounds.H > 0
	winW, _ := c.Size()
	availW := o.Width
	if availW <= 0 {
		availW = bounds.W
		if availW <= 0 {
			availW = max(float32(0), winW)
			if !guard.measured {
				guard.measured = true
				guard.lastWinW = winW
				motion.RequestLayoutFrame(c)
			}
		} else {
			guard.measured = true
			if winW != guard.lastWinW {
				guard.lastWinW = winW
				motion.RequestLayoutFrame(c)
			}
		}
	}

	if o.Width <= 0 {
		observeToolbarLayout(c, root, availW)
	}

	budget := availW
	if o.Chrome {
		budget -= toolbarChromeInset
		if budget <= 0 && availW > 0 {
			// Leave room for the trigger even when Chrome's insets alone
			// would consume the budget.
			root.Padding(0).Border(0, tok.Border.Subtle)
			budget = availW
		}
	}
	moreW := min(o.Size.Height(), max(0, budget))
	layout := partitionToolbar(c, groups, budget, moreW, o)
	hasMore := layout.folded != nil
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
	prevMoreOpen := guard.wasMoreOpen
	prevInline := guard.inlineKey
	prevMoreFocused := guard.moreFocused
	guard.moreFocused = false

	var (
		anyChildFocused     bool
		nearInline          ui.Element
		lastInline          ui.Element
		moreParts           ui.MenuParts
		moreOpenLocal       bool
		activeInline        *bool
		activeKey           toolbarItemKey
		activeItem          Item
		activeParts         ui.MenuParts
		prevInlineAvailable bool
	)

	root.Children(func() {
		shownGroups := 0
		focusIndex := guard.focusIndex
		nearestDistance := 0
		focusFolded := false
		focusKey := guard.focusKey
		if prevInline != (toolbarItemKey{}) {
			focusKey = prevInline
		}
		firstSlots := guard.firstSlots
		clear(firstSlots)
		layout.indexInlineSlots(firstSlots, focusKey.id)

		index := -1
		for g := range layout.groups {
			grp := g.source
			if g.kept > 0 {
				if shownGroups > 0 {
					c.Key(toolbarScopedKey("sep", grp.ID, shownGroups))
					divH := float32(16)
					if o.Size != button.Small {
						divH = 20
					}
					divider.Divider(c, divider.Options{
						Orientation: ui.Vertical,
						Hairline:    true,
						Length:      divH,
						Decorative:  true,
					}).Margin(0, 2)
				}
				shownGroups++
			}
			for ii, fit := range g.items {
				index++
				source := &grp.Items[ii]
				if !fit.kept && source.ID != focusKey.id {
					continue
				}
				key := toolbarItemKey{hostGen: guard.hostGen, id: source.ID}
				if source.ID == "" || firstSlots[source.ID] != index+1 {
					key.slot, key.label = index+1, source.Label
				}
				if !fit.kept {
					focusFolded = focusFolded || (focusKey == key && !source.Disabled && !source.Busy)
					continue
				}
				c.Key(key.elementKey())
				item := *source
				item.Disabled = item.Disabled || o.Disabled
				if fit.compact {
					item.ShowLabel = false
				}

				var elem ui.Element
				switch {
				case item.hasSubmenu():
					wasOpen := key == prevInline
					available := !item.unavailable()
					prevInlineAvailable = prevInlineAvailable || (wasOpen && available)
					// MenuBase binds to this pass's open flag for this trigger.
					open := wasOpen && available && !*moreOpenPtr
					parts := renderInlineMenuTrigger(c, &open, item, fit.width, o)
					elem = parts.Trigger
					if !available || elem.IsDisabled() {
						open = false
					}
					if open {
						if activeInline == nil || !wasOpen {
							if activeInline != nil {
								*activeInline = false
							}
							activeInline, activeKey, activeItem, activeParts = &open, key, item, parts
						} else {
							open = false
						}
					}
				case item.isSwitch():
					elem = renderInlineSwitch(c, item, fit.width, o)
				default:
					elem = renderInlineActionOrToggle(c, item, fit.width, o)
				}

				if !elem.IsDisabled() {
					lastInline = elem
					distance := max(index-focusIndex, focusIndex-index)
					if !nearInline.Valid() || distance <= nearestDistance {
						nearInline = elem
						nearestDistance = distance
					}
					if elem.Focused() {
						anyChildFocused = true
						guard.focusIndex = index
						guard.focusKey = key
					}
				}
			}
		}

		if hasMore {
			c.Key(toolbarMoreElementKey(guard.hostGen))
			moreOpenLocal = !o.Disabled && *moreOpenPtr
			moreParts = renderMoreTrigger(c, &moreOpenLocal, layout, moreW, o)
			if o.Disabled || moreParts.Trigger.IsDisabled() {
				moreOpenLocal = false
			}
			if moreParts.Trigger.Focused() {
				anyChildFocused = true
				guard.moreFocused = true
			}
		}

		// A newly opened More wins over the previous inline menu. An
		// inline menu newly opened from More takes over its popup.
		if activeInline != nil {
			if moreOpenLocal && !prevMoreOpen {
				*activeInline = false
				activeInline = nil
			} else {
				moreOpenLocal = false
			}
		}
		guard.inlineKey = toolbarItemKey{}
		if activeInline != nil {
			guard.inlineKey = activeKey
			*moreOpenPtr = false
			if prevInline != activeKey && prevMoreOpen {
				activeParts.Trigger.Focus()
				c.After(time.Nanosecond)
			}
			available := overlay.WatchAnchor(c, activeParts.Trigger, nil, func() {
				*activeInline = false
				guard.inlineKey = toolbarItemKey{}
			})
			if available != nil {
				buildInlinePopup(c, activeParts, activeItem, o, available)
			}
			if !*activeInline {
				guard.inlineKey = toolbarItemKey{}
			}
		} else if hasMore {
			*moreOpenPtr = moreOpenLocal
			// MyGo may close the menu before dispatching the selected item.
			// Keep the guard independent of that normal close.
			var popupGuard func() bool
			if moreOpenLocal {
				popupGuard = overlay.WatchAnchor(c, moreParts.Trigger, nil, func() { *moreOpenPtr = false })
			}
			if popupGuard != nil {
				if !prevMoreOpen && prevInline != (toolbarItemKey{}) {
					moreParts.Trigger.Focus()
					c.After(time.Nanosecond)
				}
				built := buildOverflowPopup(c, moreParts, layout, o, popupGuard)
				*moreOpenPtr = moreOpenLocal && built
			}
		} else {
			*moreOpenPtr = false
		}

		// Recover focus cleanly if a focused inline item folded into More, was
		// removed/disabled, or More itself disappeared when widening.
		if !o.Disabled && !*moreOpenPtr && activeInline == nil && !anyChildFocused {
			if hadFocusWithin || (prevMoreOpen && !hasMore) || (prevInline != (toolbarItemKey{}) && !prevInlineAvailable) {
				switch {
				case hasMore && (focusFolded || !nearInline.Valid()):
					moreParts.Trigger.Focus()
					guard.moreFocused = true
				case (prevMoreOpen || prevMoreFocused) && lastInline.Valid():
					lastInline.Focus()
				case nearInline.Valid():
					nearInline.Focus()
				}
			}
		}

		guard.wasMoreOpen = *moreOpenPtr
	})

	return root
}
