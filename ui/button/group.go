package button

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	toggleGroupPad float32 = 3
	toggleGroupGap float32 = 2

	toggleEnterFadeDur  = 110 * time.Millisecond
	toggleEnterScaleDur = 135 * time.Millisecond
	toggleJoinDur       = 140 * time.Millisecond
	toggleExitFadeDur   = 95 * time.Millisecond
	toggleExitScaleDur  = 115 * time.Millisecond
	toggleSplitDur      = 120 * time.Millisecond
)

var (
	toggleGroupBaseStyle = s.Of(
		s.Direction(s.Horizontal),
		s.AlignSelf(s.Start),
		s.MinWidth(0),
		s.MaxWidth(s.Percent(100)),
		s.Padding(toggleGroupPad),
		s.Gap(toggleGroupGap),
		s.BorderWidth(theme.BorderWidthBase),
	)
	toggleItemBaseStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
	)
	toggleRingOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(2),
	)
)

// ToggleItem describes one independent on/off member of a ToggleGroup.
// IDs must be nonempty and unique within the group; Label is required,
// including for icon-only items. On holds caller-owned boolean state (pass a
// writable *ui.Signal[bool] to allow toggling, or a read-only ui.Reader[bool]
// or nil to leave the item read-only/unavailable).
type ToggleItem struct {
	// ID uniquely identifies this item within the group and is passed to OnChange.
	ID string
	// Label is the required visible text (and accessible name/tooltip when IconOnly).
	Label string
	// Description provides optional accessible description text for the item.
	Description string
	// Icon supplies an optional decorative SVG glyph for the item.
	Icon *ui.SVG
	// On binds the caller-owned boolean state (*ui.Signal[bool] for user edits, or a read-only ui.Reader[bool]).
	On ui.Reader[bool]
	// Disabled makes this individual item unavailable without changing its On value.
	Disabled bool
}

// ToggleGroupOptions configures a compact multiple-selection toggle strip.
// IconOnly renders square icon items with native tooltips while keeping Label
// as the accessible name. OnChange runs once after native input flips an item's
// caller-owned On value; rendering and external updates never invoke it.
// Disable the strip via native Element.Disabled on the returned element or an
// ancestor container, and configure reduced motion via theme.WithReducedMotion.
type ToggleGroupOptions struct {
	// Label sets the accessible group name announced for the toggle strip.
	Label prop.Text
	// Size selects the control height and icon metrics for items in the strip.
	Size Size
	// IconOnly renders square icon items with native tooltips while retaining Label for accessibility.
	IconOnly bool
	// OnChange runs once after user input flips an item's writable On signal.
	OnChange func(id string, on bool)
}

type toggleIndexedItem struct {
	item   ToggleItem
	prevID string
	prevOn ui.Reader[bool]
	nextID string
	nextOn ui.Reader[bool]
	nextOk bool
}

type toggleGroupIndex struct {
	keys  []string
	byKey map[string]toggleIndexedItem
}

func toggleItemWritable(r ui.Reader[bool]) bool {
	sig, ok := r.(*ui.Signal[bool])
	return ok && sig != nil
}

func buildToggleGroupIndex(items []ToggleItem) *toggleGroupIndex {
	keys := make([]string, len(items))
	byKey := make(map[string]toggleIndexedItem, len(items))
	used := make(map[string]struct{}, len(items))
	seen := make(map[string]int, len(items))
	for i, it := range items {
		base := it.ID
		if base == "" {
			base = fmt.Sprintf("__mila-tg-empty-%d", i)
		}
		k := base
		if _, dup := used[k]; dup {
			cnt := seen[base]
			if cnt == 0 {
				cnt = 1
			}
			for {
				cand := fmt.Sprintf("%s#%d", base, cnt)
				cnt++
				if _, taken := used[cand]; !taken {
					k = cand
					break
				}
			}
			seen[base] = cnt
		}
		used[k] = struct{}{}
		keys[i] = k
	}
	for i, it := range items {
		entry := toggleIndexedItem{item: it}
		if i > 0 {
			entry.prevID = keys[i-1]
			entry.prevOn = items[i-1].On
		}
		if i+1 < len(items) {
			entry.nextID = keys[i+1]
			entry.nextOn = items[i+1].On
			entry.nextOk = !items[i+1].Disabled && toggleItemWritable(items[i+1].On)
		}
		byKey[keys[i]] = entry
	}
	return &toggleGroupIndex{keys: keys, byKey: byKey}
}

func readToggleReader(r ui.Reader[bool]) bool {
	if buttonface.IsNilBoolReader(r) {
		return false
	}
	return r.Get()
}

func peekToggleReader(r ui.Reader[bool]) bool {
	if buttonface.IsNilBoolReader(r) {
		return false
	}
	return r.Peek()
}

// ToggleGroup builds a single-row bordered multiple-selection toggle strip.
// Each enabled item binds to its caller-owned On signal through native toggle
// semantics, allowing zero or multiple active items simultaneously. Adjacent
// active items bridge their gap and square inner corners into one continuous
// fill via paint-driven motion, splitting cleanly when separated without
// layout passes. The strip is a single Tab stop using native FocusGroup
// navigation: entering at the last focused enabled item, or the first enabled
// item. Left/Right (mirrored in RTL) and Home/End move focus without toggling;
// Space, Enter, or Click toggles.
func ToggleGroup[V ui.ListValue[ToggleItem]](items V, o ToggleGroupOptions) ui.Element {
	read, live, initial := readers.LiveList[ToggleItem](items)
	return mountToggleGroup(read, live, initial, o)
}

func mountToggleGroup(readItems func() []ToggleItem, itemsDyn bool, initItems []ToggleItem, o ToggleGroupOptions) ui.Element {
	c := ui.Current()
	reduced := motion.Reduced()
	pace := motion.PaceOf(motion.CadenceInteractive)

	group := ui.Row().
		BaseStyle(toggleGroupBaseStyle).
		Role(ui.RoleGroup).
		Orientation(ui.Horizontal).
		FocusGroup(ui.Horizontal).
		DimDisabled(false)

	if o.Label != nil {
		group.Label(o.Label)
	}

	tokens := paintutil.ObserveTheme(group)
	groupDis := buttonface.ObserveDisabled(group)
	rtlReader := mount.WatchRTL(c, group)

	group.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		innerRadius := buttonface.Radius(tok, buttonface.Style{Size: o.Size})
		return s.Of(
			s.Radius(theme.OuterRadius(innerRadius, toggleGroupPad)),
			s.Background(tok.Surface.Inset),
			s.BorderColor(tok.Border.Control),
			s.Disabled(
				s.Background(tok.Disabled.Surface),
				s.BorderColor(tok.Disabled.Border),
			),
		)
	}))

	itemHeight := o.Size.Height()
	iconSize := o.Size.IconSize()
	if !o.IconOnly && iconSize > 18 {
		iconSize = 18
	}

	var indexMemo *ui.Memo[*toggleGroupIndex]
	var staticIndex *toggleGroupIndex
	if itemsDyn {
		indexMemo = ui.NewMemo(func() *toggleGroupIndex {
			return buildToggleGroupIndex(readItems())
		})
	} else {
		staticIndex = buildToggleGroupIndex(initItems)
	}
	lookupEntry := func(key string) toggleIndexedItem {
		if indexMemo != nil {
			return indexMemo.Get().byKey[key]
		}
		return staticIndex.byKey[key]
	}
	peekEntry := func(key string) toggleIndexedItem {
		if indexMemo != nil {
			return indexMemo.Peek().byKey[key]
		}
		return staticIndex.byKey[key]
	}

	renderItem := func(key string) {
		mountToggleGroupItem(
			c, key, o, itemsDyn, itemHeight, iconSize,
			tokens, reduced, groupDis, rtlReader, pace,
			lookupEntry, peekEntry,
		)
	}

	group.Children(func() {
		if itemsDyn {
			mount.ForStrings(func() []string { return indexMemo.Get().keys }, renderItem)
		} else {
			for _, key := range staticIndex.keys {
				renderItem(key)
			}
		}
	})

	return group
}
