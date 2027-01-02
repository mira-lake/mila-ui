package toolbarcore

import (
	"math"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

func TestItemMetaClassification(t *testing.T) {
	// Children take precedence over Switch in both inline and overflow placement.
	subSwitch := ItemMeta{HasChildren: true, Switch: true, HasChecked: true, HasIcon: true, ShowLabel: true}
	if !subSwitch.HasSubmenu() || subSwitch.IsSwitch() || subSwitch.InlineKind() != InlineSubmenu {
		t.Fatalf("submenu+switch misclassified: %+v", subSwitch)
	}
	if subSwitch.IsInlineIconOnly() || !subSwitch.UsesLeadingSlot() || !subSwitch.CanCompact() {
		t.Fatalf("submenu+switch auxiliary predicates wrong")
	}

	sw := ItemMeta{Switch: true, HasChecked: true, HasIcon: false}
	if !sw.IsSwitch() || sw.InlineKind() != InlineSwitch || sw.IsInlineIconOnly() || sw.UsesLeadingSlot() {
		t.Fatalf("iconless switch misclassified: %+v", sw)
	}
	swIcon := ItemMeta{Switch: true, HasChecked: true, HasIcon: true}
	if !swIcon.UsesLeadingSlot() || swIcon.IsInlineIconOnly() {
		t.Fatalf("icon switch misclassified")
	}

	tog := ItemMeta{HasChecked: true}
	if tog.InlineKind() != InlineToggle || !tog.UsesLeadingSlot() {
		t.Fatalf("toggle misclassified")
	}

	act := ItemMeta{HasIcon: true}
	if act.InlineKind() != InlineAction || !act.IsInlineIconOnly() || act.CanCompact() {
		t.Fatalf("icon-only action misclassified")
	}

	// Dot-only trailing badge on icon-only button promotes to icon corner.
	dotIcon := ItemMeta{HasIcon: true, HasBadge: true, BadgeVisible: true, BadgeHasText: false}
	slots := dotIcon.ClassifyBadges()
	if slots.Corner != BadgeFromTrailing || slots.Trailing != BadgeNone || !dotIcon.IsInlineIconOnly() {
		t.Fatalf("dot badge corner promotion failed: %+v", slots)
	}
	// Text trailing badge stays trailing and disqualifies icon-only square sizing.
	textIcon := ItemMeta{HasIcon: true, HasBadge: true, BadgeVisible: true, BadgeHasText: true}
	slots = textIcon.ClassifyBadges()
	if slots.Corner != BadgeNone || slots.Trailing != BadgeFromTrailing || textIcon.IsInlineIconOnly() {
		t.Fatalf("text trailing badge misclassified: %+v", slots)
	}
	// IconBadge takes priority for corner; trailing dot stays trailing.
	both := ItemMeta{HasIcon: true, HasIconBadge: true, IconBadgeVisible: true, HasBadge: true, BadgeVisible: true}
	slots = both.ClassifyBadges()
	if slots.Corner != BadgeFromIcon || slots.Trailing != BadgeFromTrailing || both.IsInlineIconOnly() {
		t.Fatalf("both badges misclassified: %+v", slots)
	}
	// Iconless item puts visible IconBadge in fallback slot.
	fallback := ItemMeta{HasIcon: false, HasIconBadge: true, IconBadgeVisible: true}
	slots = fallback.ClassifyBadges()
	if slots.FallbackIcon != BadgeFromIcon || slots.Corner != BadgeNone || fallback.IsInlineIconOnly() {
		t.Fatalf("fallback icon badge misclassified: %+v", slots)
	}

	// Unavailable and ButtonVariant.
	if (ItemMeta{}).Unavailable() || !(ItemMeta{Disabled: true}).Unavailable() || !(ItemMeta{Busy: true}).Unavailable() {
		t.Fatal("Unavailable mismatch")
	}
	for _, tc := range []struct {
		m    ItemMeta
		want ButtonVariant
	}{
		{ItemMeta{Variant: VariantQuiet}, ButtonQuiet},
		{ItemMeta{Variant: VariantSubtle}, ButtonNeutral},
		{ItemMeta{Variant: VariantPrimary}, ButtonPrimary},
		{ItemMeta{Variant: VariantDanger}, ButtonDanger},
		{ItemMeta{Variant: VariantFilter}, ButtonQuiet},
		{ItemMeta{Variant: VariantPrimary, Danger: true}, ButtonDanger},
	} {
		if got := tc.m.ButtonVariant(); got != tc.want {
			t.Fatalf("ButtonVariant(%+v) = %v, want %v", tc.m, got, tc.want)
		}
	}
}

func TestFilterTooltipAndAccessibilityFormatting(t *testing.T) {
	if got := FilterValue(VariantFilter, true, false, "42"); got != "42" {
		t.Fatalf("FilterValue = %q, want 42", got)
	}
	if got := FilterValue(VariantQuiet, true, false, "42"); got != "" {
		t.Fatalf("non-filter FilterValue = %q", got)
	}
	if got := FilterValue(VariantFilter, true, true, "42"); got != "" {
		t.Fatalf("switch FilterValue = %q", got)
	}
	if got := FilterValue(VariantFilter, false, false, "42"); got != "" {
		t.Fatalf("nil-badge FilterValue = %q", got)
	}
	if got := AccessibleLabel("Thinking", "117"); got != "Thinking 117" {
		t.Fatalf("AccessibleLabel = %q", got)
	}
	if got := AccessibleLabel("Thinking", ""); got != "Thinking" {
		t.Fatalf("AccessibleLabel without filter = %q", got)
	}

	for _, tc := range []struct {
		tip, label, hint string
		iconOnly         bool
		want             string
	}{
		{"Explicit", "Save", "Ctrl+S", true, "Explicit"},
		{"", "Save", "", false, ""},
		{"", "Save", "", true, "Save"},
		{"", "Save", "Ctrl+S", false, "Save (Ctrl+S)"},
		{"", "", "Ctrl+S", true, ""},
	} {
		if got := TooltipText(tc.tip, tc.label, tc.hint, tc.iconOnly); got != tc.want {
			t.Fatalf("TooltipText(%+v) = %q, want %q", tc, got, tc.want)
		}
	}

	if got := FormatBadgeSummary("", "3", "Pending"); got != "" {
		t.Fatalf("empty summary = %q", got)
	}
	if got := FormatBadgeSummary("Pending", "3", "Pending"); got != "Pending: 3" {
		t.Fatalf("paired summary = %q", got)
	}
	if got := FormatBadgeSummary("Pending 3", "3", "Pending 3"); got != "Pending 3" {
		t.Fatalf("already-contained summary = %q", got)
	}

	if got := AccessibleDescription("", "", "", "", false, ""); got != "" {
		t.Fatalf("empty desc = %q", got)
	}
	if got := AccessibleDescription("Only", "", "", "", false, ""); got != "Only" {
		t.Fatalf("single desc = %q", got)
	}
	// Duplicate trailing badge summary omitted; unlabeled trailing skipped when filterValue present.
	if got := AccessibleDescription("Run", "Online", "Alert: 2", "Alert: 2", true, ""); got != "Run \u00b7 Online \u00b7 Alert: 2" {
		t.Fatalf("dedup desc = %q", got)
	}
	if got := AccessibleDescription("Filter", "", "", "117", false, "117"); got != "Filter" {
		t.Fatalf("filter suppressed trailing desc = %q", got)
	}
	if got := AccessibleDescription("Filter", "", "", "Count: 117", true, "117"); got != "Filter \u00b7 Count: 117" {
		t.Fatalf("labeled filter trailing desc = %q", got)
	}
}

func TestBadgeSeverityAndOverflowSummarySelection(t *testing.T) {
	if BadgeSeverityRank(false, PresenceError, ToneDanger) != 0 {
		t.Fatal("invisible badge must rank 0")
	}
	presenceCases := []struct {
		p    Presence
		want int
	}{
		{PresenceError, 60}, {PresenceDegraded, 50}, {PresenceBusy, 50},
		{PresenceOnline, 20}, {PresenceOffline, 10},
	}
	for _, tc := range presenceCases {
		if got := BadgeSeverityRank(true, tc.p, toneDefault); got != tc.want {
			t.Fatalf("presence %v rank = %d, want %d", tc.p, got, tc.want)
		}
	}
	toneCases := []struct {
		tone BadgeTone
		want int
	}{
		{ToneDanger, 60}, {ToneWarning, 50}, {ToneBrand, 40},
		{ToneAccent, 30}, {ToneSuccess, 20}, {toneDefault, 15},
	}
	for _, tc := range toneCases {
		if got := BadgeSeverityRank(true, PresenceNone, tc.tone); got != tc.want {
			t.Fatalf("tone %v rank = %d, want %d", tc.tone, got, tc.want)
		}
	}

	var layout Layout
	layout.Begin(2, 4)
	layout.BeginGroup()
	layout.AddItem(ItemFitInput{Width: 40, Pinned: true}) // kept
	layout.AddItem(ItemFitInput{Width: 100})              // folded, unavailable
	layout.BeginGroup()
	layout.AddItem(ItemFitInput{Width: 100}) // folded, warning icon & warning badge
	layout.AddItem(ItemFitInput{Width: 100}) // folded, danger badge
	layout.Partition(80, 36, nil)

	// Leading slot check ignores kept items and guards out-of-range indices.
	if GroupUsesLeadingSlot(nil, 0, nil) || GroupUsesLeadingSlot(&layout, -1, func(int) bool { return true }) || GroupUsesLeadingSlot(&layout, 5, func(int) bool { return true }) {
		t.Fatal("GroupUsesLeadingSlot failed boundary guard")
	}
	if GroupUsesLeadingSlot(&layout, 0, func(ii int) bool { return ii == 0 }) {
		t.Fatal("kept item should not affect folded leading slot")
	}
	if !GroupUsesLeadingSlot(&layout, 0, func(ii int) bool { return ii == 1 }) {
		t.Fatal("folded item should trigger leading slot")
	}
}

func TestClassifyOverflowRowAndDispatchEligibility(t *testing.T) {
	sub := ClassifyOverflowRow(OverflowRowInput{HasChildren: true, HasChecked: true, IsSwitch: true, HasIconBadge: true, IconBadgeVisible: true, HasAvatar: true})
	if sub.Kind != RowSubmenu || sub.IsSwitch || sub.IsToggle || sub.Trailing != TrailingSubmenuChevron || !sub.OverlayLeadingIconBadge {
		t.Fatalf("submenu row spec wrong: %+v", sub)
	}
	sw := ClassifyOverflowRow(OverflowRowInput{HasChecked: true, CheckedValue: true, IsSwitch: true, HasIcon: true, LeadSlot: false})
	if sw.Kind != RowCheck || !sw.IsSwitch || !sw.KeepOpen || !sw.ShowLeading || sw.Trailing != TrailingSwitchTrack || sw.ShowToggleCheck {
		t.Fatalf("switch row spec wrong: %+v", sw)
	}
	tog := ClassifyOverflowRow(OverflowRowInput{HasChecked: true, CheckedValue: true, HasIcon: true, LeadSlot: true, HasBadge: true, BadgeVisible: true, HasFilterValue: true})
	if tog.Kind != RowCheck || !tog.IsToggle || !tog.ShowToggleCheck || tog.ShowTrailingBadge || tog.ShowRadioCheck {
		t.Fatalf("toggle row spec wrong: %+v", tog)
	}
	rad := ClassifyOverflowRow(OverflowRowInput{HasSelected: true, SelectedValue: true, HasTrailingIcon: true, HasIconBadge: true, IconBadgeVisible: true})
	if rad.Kind != RowRadio || !rad.ShowRadioCheck || rad.Trailing != TrailingIcon || !rad.ShowFallbackIconBadge {
		t.Fatalf("radio row spec wrong: %+v", rad)
	}
	act := ClassifyOverflowRow(OverflowRowInput{ToolbarDisabled: true, HasBadge: true, BadgeVisible: true})
	if act.Kind != RowAction || !act.Disabled || !act.ShowTrailingBadge {
		t.Fatalf("disabled action row spec wrong: %+v", act)
	}

	if !MenuEntryDisabled(false, false, false, false) {
		t.Fatal("unbound plain entry must be disabled")
	}
	if MenuEntryDisabled(false, false, true, false) || MenuEntryDisabled(false, true, false, false) {
		t.Fatal("checkable or submenu entry should stay enabled without OnAction")
	}
	if tog, inv := CanDispatchMenuEntry(true, false, false, true, true); tog || inv {
		t.Fatal("disabled ancestor must block dispatch")
	}
	if tog, inv := CanDispatchMenuEntry(false, false, true, true, true); tog || inv {
		t.Fatal("submenu node must not dispatch leaf action")
	}
	if tog, inv := CanDispatchMenuEntry(false, false, false, true, false); !tog || inv {
		t.Fatal("bound-only checkable leaf should toggle without OnAction")
	}
	if tog, inv := CanDispatchOverflowItem(false, false, false, true); !tog || !inv {
		t.Fatal("available folded toggle should toggle and invoke")
	}
	if tog, inv := CanDispatchOverflowItem(true, false, false, true); tog || inv {
		t.Fatal("disabled toolbar should block overflow item")
	}
}

func TestSizingAndNumericRobustness(t *testing.T) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))

	if SanitizePositiveWidth(nan) != 0 || SanitizePositiveWidth(posInf) != 0 || SanitizePositiveWidth(-5) != 0 || SanitizePositiveWidth(120) != 120 {
		t.Fatal("SanitizePositiveWidth mismatch")
	}
	if NormalizeFontSize(0, 14) != 14 || NormalizeFontSize(nan, 14) != 14 || NormalizeFontSize(posInf, 14) != 14 || NormalizeFontSize(18, 14) != 18 {
		t.Fatal("NormalizeFontSize mismatch")
	}
	if w, h, th := SwitchTrackDims(SizeSmall); w != 32 || h != 18 || th != 14 {
		t.Fatalf("small switch dims = %g,%g,%g", w, h, th)
	}
	if w, h, th := SwitchTrackDims(SizeMedium); w != 36 || h != 20 || th != 16 {
		t.Fatalf("medium switch dims = %g,%g,%g", w, h, th)
	}
	if DividerLength(SizeSmall) != 16 || DividerLength(SizeLarge) != 20 {
		t.Fatal("DividerLength mismatch")
	}
	if FilterBadgeWidth(nan) != 0 || FilterBadgeWidth(-3) != 0 || FilterBadgeWidth(12.2) != 13 {
		t.Fatal("FilterBadgeWidth mismatch")
	}

	// SmallBadgeWidth cases + saturation.
	if SmallBadgeWidth(SmallBadgeMetrics{Visible: false}) != 0 {
		t.Fatal("invisible badge width must be 0")
	}
	if SmallBadgeWidth(SmallBadgeMetrics{Visible: true, Dot: true}) != 7 {
		t.Fatal("dot badge width must be 7")
	}
	if w := SmallBadgeWidth(SmallBadgeMetrics{Visible: true, HasIcon: true}); w != 15 {
		t.Fatalf("icon-only badge = %g, want 15", w)
	}
	if w := SmallBadgeWidth(SmallBadgeMetrics{Visible: true, Text: "9", MeasuredTextW: 6}); w != 15 {
		t.Fatalf("single-rune badge = %g, want 15", w)
	}
	if w := SmallBadgeWidth(SmallBadgeMetrics{Visible: true, HasIcon: true, Text: "PRO", MeasuredTextW: 20.1, Subtle: true, BorderWidth: 1}); w != 42 {
		t.Fatalf("icon+text+subtle badge = %g, want 42", w)
	}
	if w := SmallBadgeWidth(SmallBadgeMetrics{Visible: true, Text: "BIG", MeasuredTextW: math.MaxFloat32, Subtle: true, BorderWidth: math.MaxFloat32}); !kernelbase.IsFinite32(w) || w != math.MaxFloat32 {
		t.Fatalf("overflow badge did not saturate cleanly: %g", w)
	}

	// InlineItemWidth cases + non-finite guards.
	if w := InlineItemWidth(InlineItemMetrics{Height: 32, IconOnly: true}); w != 32 {
		t.Fatalf("icon-only width = %g", w)
	}
	if w := InlineItemWidth(InlineItemMetrics{
		Height: 32, PadX: 12, Gap: 6, IconSize: 16, HasIcon: true, ShowLabel: true, HasLabel: true,
		MeasuredLabelW: 40.2, FallbackBadgeW: 15, TrailingBadgeW: 20, HasSubmenu: true, SubmenuChevronW: 12,
	}); w <= 100 || !kernelbase.IsFinite32(w) {
		t.Fatalf("composite inline width = %g", w)
	}
	if w := InlineItemWidth(InlineItemMetrics{
		Height: nan, PadX: posInf, Gap: negInf, HasLabel: true, MeasuredLabelW: math.MaxFloat32, IsSwitch: true, SwitchTrackW: math.MaxFloat32,
	}); !kernelbase.IsFinite32(w) || w < 0 {
		t.Fatalf("non-finite inline width = %g", w)
	}

	// ClampPopupWidth & PopupMaxHeight.
	if ClampPopupWidth(300, 200) != 176 || ClampPopupWidth(nan, 200) != 0 || ClampPopupWidth(100, 10) != 0 {
		t.Fatal("ClampPopupWidth mismatch")
	}
	if PopupMaxHeight(0, 500) != 360 || PopupMaxHeight(nan, 500) != 360 || PopupMaxHeight(500, 200) != 176 || PopupMaxHeight(100, 10) != 0 {
		t.Fatal("PopupMaxHeight mismatch")
	}

	// OverflowWidthCalc.
	var ovf OverflowWidthCalc
	if w, ok := ovf.ResolveExplicit(240, 200); !ok || w != 176 {
		t.Fatalf("explicit overflow width = %g, %v", w, ok)
	}
	if _, ok := ovf.ResolveExplicit(nan, 200); ok {
		t.Fatal("NaN explicit width must not resolve")
	}
	ovf.AddRow(OverflowRowMetrics{
		IsSwitch: true, HasIcon: true, HasDescription: true, HasTrailingBadge: true, HasFallbackIconBadge: true,
		HasShortcutHint: true, IconDefault: 16, IconSmall: 12, SpaceInline: 8,
		MeasuredLabelW: 80, MeasuredDescW: 500, TrailingBadgeW: 24, FallbackIconBadgeW: 15, MeasuredShortcutW: 40,
	})
	ovf.AddRow(OverflowRowMetrics{
		LeadSlot: true, HasSubmenu: true, IconDefault: 16, IconSmall: 12, SpaceInline: 8, MeasuredLabelW: 40,
	})
	if w := ovf.Finish(500); w < 180 || w > 320 {
		t.Fatalf("overflow panel width out of [180,320]: %g", w)
	}

	// OverflowWidthCalc includes full panel+row chrome (34) and ignores zero-width badges.
	var exactOvf OverflowWidthCalc
	exactOvf.AddRow(OverflowRowMetrics{
		LeadSlot: true, HasTrailingBadge: true, HasFallbackIconBadge: true,
		IconDefault: 16, SpaceInline: 6, MeasuredLabelW: 100, TrailingBadgeW: 32, FallbackIconBadgeW: 0,
	})
	if got, want := exactOvf.Finish(500), float32(34+22+104+38); got != want {
		t.Fatalf("badged overflow width = %g, want %g", got, want)
	}
	var zeroBadgeOvf OverflowWidthCalc
	zeroBadgeOvf.AddRow(OverflowRowMetrics{
		LeadSlot: true, HasTrailingBadge: true, IconDefault: 16, SpaceInline: 6, MeasuredLabelW: 140, TrailingBadgeW: 0,
	})
	if got, want := zeroBadgeOvf.Finish(500), float32(34+22+144); got != want {
		t.Fatalf("zero-width trailing badge added phantom gap: got %g, want %g", got, want)
	}

	// SubmenuWidthCalc.
	var sub SubmenuWidthCalc
	sub.ObservePrefix(12.2)
	if w, pw, ok := sub.ResolveExplicit(220); !ok || w != 220 || pw != 13 {
		t.Fatalf("explicit submenu dims = (%g, %g, %v)", w, pw, ok)
	}
	if _, _, ok := sub.ResolveExplicit(negInf); ok {
		t.Fatal("negInf explicit submenu width must not resolve")
	}
	sub.AddGroupHeader(false, false, 100, 100)
	sub.AddGroupHeader(true, true, 50, 40)
	sub.AddEntry(SubmenuEntryMetrics{
		HasPrefix: true, HasDescription: true, InlineDescription: true, HasAvatar: true,
		HasFallbackIconBadge: true, HasBadge: true, HasValue: true, HasShortcutHint: true,
		HasChecked: true, Control: SubmenuControlSwitch, HasChildren: true,
		IconDefault: 16, IconSmall: 12, MeasuredLabelW: 60, MeasuredDescW: 40,
		FallbackIconBadgeW: 15, BadgeW: 20, MeasuredValueW: 24, MeasuredShortcutW: 36,
	})
	sub.AddEntry(SubmenuEntryMetrics{
		HasDescription: true, HasChecked: true, Control: SubmenuControlVisibility, IconDefault: 16, MeasuredLabelW: 40, MeasuredDescW: 120,
	})
	sub.AddEntry(SubmenuEntryMetrics{
		HasSelected: true, IconDefault: 16, MeasuredLabelW: 40,
	})
	if w, pw := sub.Finish(); w < 160 || w > 340 || pw != 13 {
		t.Fatalf("submenu Finish = (%g, %g)", w, pw)
	}
}

func TestLayoutPartitionPhasesCancellationAndScratchCap(t *testing.T) {
	var l Layout
	// Empty layout & negative guards.
	l.Begin(-1, -1)
	l.BeginGroup()
	l.Partition(100, 36, nil)
	if l.HasOverflow() || l.GroupCount() != 1 {
		t.Fatalf("empty layout unexpected state: overflow=%v groups=%d", l.HasOverflow(), l.GroupCount())
	}

	// Phase 1 (unpinned fold) -> Phase 2 (pinned compact) -> Phase 3 (pinned fold).
	buildThree := func(budget float32) int {
		compactCalls := 0
		l.Begin(2, 3)
		l.BeginGroup()
		l.AddItem(ItemFitInput{Width: 100, Pinned: true, CanCompact: true})
		l.AddItem(ItemFitInput{Width: 80, Pinned: false})
		l.BeginGroup()
		l.AddItem(ItemFitInput{Width: 100, Pinned: true, CanCompact: true})
		l.Partition(budget, 36, func(gi, ii int) float32 {
			compactCalls++
			return 36
		})
		return compactCalls
	}

	// All fit: 100 + 4 + 80 + 13 + 100 = 297.
	if calls := buildThree(297); calls != 0 || l.HasOverflow() {
		t.Fatalf("wide: calls=%d overflow=%v", calls, l.HasOverflow())
	}
	// Phase 1 sufficient: drop unpinned (80) -> 100 + 13 + 100 + 4 + 36 = 253.
	if calls := buildThree(253); calls != 0 || !l.HasOverflow() || l.Item(1).Kept || !l.Item(0).Kept || !l.Item(2).Kept {
		t.Fatalf("phase 1: calls=%d items=(%v,%v,%v)", calls, l.Item(0), l.Item(1), l.Item(2))
	}
	// Phase 2 compacts only trailing pinned item: 100 + 13 + 36 + 4 + 36 = 189.
	if calls := buildThree(189); calls != 1 || !l.Item(2).Compact || l.Item(0).Compact {
		t.Fatalf("phase 2 partial: calls=%d items=(%v,%v)", calls, l.Item(0), l.Item(2))
	}
	// Phase 2 compacts both pinned items: 36 + 13 + 36 + 4 + 36 = 125.
	if calls := buildThree(125); calls != 2 || !l.Item(0).Compact || !l.Item(2).Compact || !l.Item(0).Kept || !l.Item(2).Kept {
		t.Fatalf("phase 2 both: calls=%d items=(%v,%v)", calls, l.Item(0), l.Item(2))
	}
	// Phase 3 folds trailing compact pinned item: 36 + 4 + 36 = 76.
	if calls := buildThree(76); calls != 2 || !l.Item(0).Kept || l.Item(2).Kept {
		t.Fatalf("phase 3 one: calls=%d items=(%v,%v)", calls, l.Item(0), l.Item(2))
	}
	// Extreme tight budget folds all items.
	buildThree(20)
	if l.Item(0).Kept || l.Item(1).Kept || l.Item(2).Kept || l.Group(0).Kept() != 0 || l.Group(1).Kept() != 0 {
		t.Fatalf("tight budget did not fold all items")
	}

	// All-pinned Phase 2 compaction WITHOUT folding any item (More trigger not needed!).
	l.Begin(1, 2)
	l.BeginGroup()
	l.AddItem(ItemFitInput{Width: 100, Pinned: true, CanCompact: true})
	l.AddItem(ItemFitInput{Width: 100, Pinned: true, CanCompact: true})
	l.Partition(140, 36, func(gi, ii int) float32 { return 36 })
	if l.HasOverflow() || !l.Item(1).Compact || l.Item(0).Compact {
		t.Fatalf("all-pinned compact should fit without More: overflow=%v items=(%v,%v)", l.HasOverflow(), l.Item(0), l.Item(1))
	}

	// Catastrophic cancellation immunity: MaxFloat32 unpinned item alongside small pinned item.
	l.Begin(1, 2)
	l.BeginGroup()
	l.AddItem(ItemFitInput{Width: 60, Pinned: true})
	l.AddItem(ItemFitInput{Width: math.MaxFloat32, Pinned: false})
	l.Partition(50, 36, nil)
	if l.Item(0).Kept || l.Item(1).Kept {
		t.Fatalf("MaxFloat32 cancellation hid remaining 60-wide item: items=(%v,%v)", l.Item(0), l.Item(1))
	}

	// Exact boundary at budget = MaxFloat32: MaxFloat32 + 129.5 + ItemGap exceeds MaxFloat32.
	l.Begin(1, 2)
	l.BeginGroup()
	l.AddItem(ItemFitInput{Width: math.MaxFloat32})
	l.AddItem(ItemFitInput{Width: 129.5})
	l.Partition(math.MaxFloat32, 301, nil)
	if !l.HasOverflow() || l.Item(0).Kept || l.Item(1).Kept {
		t.Fatalf("MaxFloat32 + small item exceeded MaxFloat32 budget: overflow=%v items=(%v,%v)", l.HasOverflow(), l.Item(0), l.Item(1))
	}

	// Huge overflow trigger width (MaxFloat32/2) alongside MaxFloat32/2 + small pinned item
	// must not swallow the small item or gaps when checking fits(true):
	// even Item 0 alone + ItemGap + More exceeds MaxFloat32.
	l.Begin(1, 3)
	l.BeginGroup()
	l.AddItem(ItemFitInput{Width: math.MaxFloat32 / 2, Pinned: true})
	l.AddItem(ItemFitInput{Width: 10, Pinned: true})
	l.AddItem(ItemFitInput{Width: math.MaxFloat32, Pinned: false})
	l.Partition(math.MaxFloat32, math.MaxFloat32/2, nil)
	if !l.HasOverflow() || l.Item(0).Kept || l.Item(1).Kept || l.Item(2).Kept {
		t.Fatalf("huge moreW swallowed small item/gaps: overflow=%v items=(%v,%v,%v)", l.HasOverflow(), l.Item(0), l.Item(1), l.Item(2))
	}

	// Huge moreW (MaxFloat32) with small inline items must still activate exact bucketing.
	l.Begin(1, 2)
	l.BeginGroup()
	l.AddItem(ItemFitInput{Width: 10, Pinned: true})
	l.AddItem(ItemFitInput{Width: 10, Pinned: false})
	l.Partition(math.MaxFloat32, math.MaxFloat32, nil)
	if l.HasOverflow() || !l.Item(0).Kept || !l.Item(1).Kept {
		t.Fatalf("small items fitting without More should not overflow: overflow=%v", l.HasOverflow())
	}
	l.Begin(1, 2)
	l.BeginGroup()
	l.AddItem(ItemFitInput{Width: 10, Pinned: true})
	l.AddItem(ItemFitInput{Width: math.MaxFloat32, Pinned: false})
	l.Partition(math.MaxFloat32, math.MaxFloat32, nil)
	if !l.HasOverflow() || l.Item(0).Kept || l.Item(1).Kept {
		t.Fatalf("MaxFloat32 moreW swallowed 10 + ItemGap: overflow=%v items=(%v,%v)", l.HasOverflow(), l.Item(0), l.Item(1))
	}

	// Extreme tiny+gap ratio: two tiny items plus ItemGap exceed budget = ItemGap;
	// after folding Item 1, Item 0 + ItemGap + moreW (1) = 5 + 1e-20 > ItemGap so Item 0 folds too.
	l.Begin(1, 2)
	l.BeginGroup()
	l.AddItem(ItemFitInput{Width: 1e-20, Pinned: true})
	l.AddItem(ItemFitInput{Width: 1e-20, Pinned: false})
	l.Partition(ItemGap, 1, nil)
	if !l.HasOverflow() || l.Item(0).Kept || l.Item(1).Kept {
		t.Fatalf("tiny items plus gaps exceeded budget=ItemGap: overflow=%v items=(%v,%v)", l.HasOverflow(), l.Item(0), l.Item(1))
	}

	// Phase 2 lazy bucket activation when compactWidth returns >= 1e9 DIP.
	l.Begin(1, 2)
	l.BeginGroup()
	l.AddItem(ItemFitInput{Width: 60, Pinned: true, CanCompact: false})
	l.AddItem(ItemFitInput{Width: 100, Pinned: true, CanCompact: true})
	l.Partition(80, 36, func(gi, ii int) float32 { return 1e12 })
	if l.Item(0).Kept || l.Item(1).Kept {
		t.Fatalf("giant compact width did not fold cleanly: items=(%v,%v)", l.Item(0), l.Item(1))
	}

	// Giant width bucket O(1) folding: 2,000 items of 1e12 DIP fold linearly without O(N^2) rescan.
	const giantN = 2000
	l.Begin(1, giantN)
	l.BeginGroup()
	for range giantN {
		l.AddItem(ItemFitInput{Width: 1e12})
	}
	l.Partition(500, 36, nil)
	if !l.HasOverflow() || l.Group(0).Kept() != 0 {
		t.Fatalf("giant N fold mismatch: overflow=%v kept=%d", l.HasOverflow(), l.Group(0).Kept())
	}

	// Scratch cap drops oversized backing slices whenever need < cap/4, including 65 items / 17 groups.
	l.Begin(1000, 2000)
	for range 1000 {
		l.BeginGroup()
		l.AddItem(ItemFitInput{Width: 36})
		l.AddItem(ItemFitInput{Width: 36})
	}
	l.Partition(100, 36, nil)
	if cap(l.items) < 2000 || cap(l.groups) < 1000 {
		t.Fatalf("expected grown capacity")
	}
	// Shrink to 65 items / 17 groups (above maxRetained/4 but well below cap/4).
	l.Begin(17, 65)
	if cap(l.items) >= 500 || cap(l.groups) >= 250 {
		t.Fatalf("oversized buffers retained after shrink to 65 items / 17 groups: items cap=%d groups cap=%d", cap(l.items), cap(l.groups))
	}
	l.Begin(100, 400)
	l.reset()
	if l.items != nil || l.groups != nil {
		t.Fatal("reset did not release oversized buffers")
	}
}

func TestInlineItemWidthAssociativityBoundary(t *testing.T) {
	// Baseline computes max(h, (contentW + 2*pad) + 2) left-associatively.
	// At contentW=134217744, pad=12: (134217744 + 24) + 2 rounds to 134217760,
	// whereas 134217744 + (24 + 2) would round up to 134217776 and fold at budget=134217760.
	w := InlineItemWidth(InlineItemMetrics{
		Height:    32,
		PadX:      12,
		Gap:       6,
		HasIcon:   true,
		IconSize:  134217744,
		ShowLabel: true,
	})
	if w != 134217760 {
		t.Fatalf("InlineItemWidth = %g, want 134217760 (baseline left-associative rounding)", w)
	}

	var l Layout
	l.Begin(1, 1)
	l.BeginGroup()
	l.AddItem(ItemFitInput{Width: w})
	l.Partition(134217760, 32, nil)
	if l.HasOverflow() || !l.Item(0).Kept {
		t.Fatalf("item of width %g should stay inline at budget=134217760", w)
	}
	l.Partition(134217744, 32, nil)
	if !l.HasOverflow() || l.Item(0).Kept {
		t.Fatalf("item of width %g should fold at budget=134217744", w)
	}
}

func TestGroupSeparatorTracker(t *testing.T) {
	var tr GroupSeparatorTracker
	seq := []bool{false, true, false, false, true, true, false}
	var gotShow, gotSep []bool
	var gotIdx []int
	for _, nonEmpty := range seq {
		show, sep, idx := tr.Next(nonEmpty)
		gotShow = append(gotShow, show)
		gotSep = append(gotSep, sep)
		gotIdx = append(gotIdx, idx)
	}
	wantShow := []bool{false, true, false, false, true, true, false}
	wantSep := []bool{false, false, false, false, true, true, false}
	wantIdx := []int{0, 0, 0, 0, 1, 2, 0}
	for i := range seq {
		if gotShow[i] != wantShow[i] || gotSep[i] != wantSep[i] || gotIdx[i] != wantIdx[i] {
			t.Fatalf("step %d: got (%v,%v,%d) want (%v,%v,%d)", i, gotShow[i], gotSep[i], gotIdx[i], wantShow[i], wantSep[i], wantIdx[i])
		}
	}
}

func TestHotFittingAndOverflowPathsZeroAllocs(t *testing.T) {
	var layout Layout
	runPartition := func() {
		layout.Begin(4, 16)
		for range 4 {
			layout.BeginGroup()
			for ii := range 4 {
				layout.AddItem(ItemFitInput{Width: 48, Pinned: ii == 0, CanCompact: ii == 0})
			}
		}
		layout.Partition(180, 36, func(gi, ii int) float32 { return 36 })
	}
	runPartition() // warm up
	if allocs := testing.AllocsPerRun(200, runPartition); allocs != 0 {
		t.Fatalf("Layout.Partition steady state allocated %.2f allocs/op, want 0", allocs)
	}

	if allocs := testing.AllocsPerRun(200, func() {
		_ = GroupUsesLeadingSlot(&layout, 2, func(i int) bool { return i == 3 })
	}); allocs != 0 {
		t.Fatalf("GroupUsesLeadingSlot allocated %.2f allocs/op, want 0", allocs)
	}

	if allocs := testing.AllocsPerRun(200, func() {
		var calc OverflowWidthCalc
		calc.AddRow(OverflowRowMetrics{LeadSlot: true, HasDescription: true, IconDefault: 16, SpaceInline: 8, MeasuredLabelW: 60, MeasuredDescW: 90})
		_ = calc.Finish(500)
		var sub SubmenuWidthCalc
		sub.ObservePrefix(14)
		sub.AddGroupHeader(true, false, 40, 0)
		sub.AddEntry(SubmenuEntryMetrics{HasPrefix: true, IconDefault: 16, MeasuredLabelW: 60})
		_, _ = sub.Finish()
		_ = SmallBadgeWidth(SmallBadgeMetrics{Visible: true, Text: "99+", MeasuredTextW: 20})
		_ = InlineItemWidth(InlineItemMetrics{Height: 32, PadX: 12, Gap: 6, HasIcon: true, IconSize: 16, ShowLabel: true, HasLabel: true, MeasuredLabelW: 40})
		_ = AccessibleDescription("Single fragment", "", "", "", false, "")
		var tr GroupSeparatorTracker
		_, _, _ = tr.Next(true)
		_, _, _ = tr.Next(true)
	}); allocs != 0 {
		t.Fatalf("sizing/formatting hot paths allocated %.2f allocs/op, want 0", allocs)
	}
}
