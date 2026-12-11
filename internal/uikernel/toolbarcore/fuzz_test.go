package toolbarcore

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

func decodeFuzzFloat32(b byte) float32 {
	switch b {
	case 0:
		return 0
	case 1:
		return -0.0
	case 2:
		return -1
	case 3:
		return -1000
	case 4:
		return float32(math.NaN())
	case 5:
		return float32(math.Inf(1))
	case 6:
		return float32(math.Inf(-1))
	case 7:
		return math.MaxFloat32
	case 8:
		return math.MaxFloat32 / 2
	case 9:
		return 1e9
	case 10:
		return 0.125
	case 11:
		return 0.25
	default:
		return float32(int(b)-11) * 3.5
	}
}

// FuzzPartitionAndPriorityCollapse compares Layout.Partition against an
// independent O(N^2) float64 reference partitioner across extreme, negative,
// non-finite, and MaxFloat32 widths and budgets.
func FuzzPartitionAndPriorityCollapse(f *testing.F) {
	f.Add([]byte{3, 12, 1, 20, 2, 30, 3, 40, 0}, uint8(50), uint8(22))
	f.Add([]byte{2, 7, 1, 10, 3, 7, 2}, uint8(20), uint8(15))
	f.Add([]byte{4, 4, 0, 5, 1, 6, 2, 2, 3}, uint8(4), uint8(5))
	f.Add([]byte{1, 10, 3, 10, 3, 10, 3}, uint8(30), uint8(15))
	f.Add([]byte{}, uint8(0), uint8(0))

	f.Fuzz(func(t *testing.T, data []byte, budgetByte, moreByte uint8) {
		budget := decodeFuzzFloat32(budgetByte)
		moreW := decodeFuzzFloat32(moreByte)

		san := func(v float32) float32 {
			fv := float64(v)
			if math.IsNaN(fv) || math.IsInf(fv, 0) || v <= 0 {
				return 0
			}
			return v
		}
		refBudget := float64(san(budget))
		refMore := float64(san(moreW))

		type immutableSpec struct {
			group, inGroup int
			w, cw          float32
			pinned, comp   bool
		}
		specs := make([]immutableSpec, 0, 64)
		gCounts := make([]int, 0, 20)
		pos := 0
		for pos < len(data) && len(gCounts) < 20 && len(specs) < 64 {
			cnt := int(data[pos] % 6)
			pos++
			gi := len(gCounts)
			actual := 0
			for range cnt {
				if pos+2 >= len(data) || len(specs) >= 64 {
					break
				}
				specs = append(specs, immutableSpec{
					group: gi, inGroup: actual,
					w:      decodeFuzzFloat32(data[pos]),
					pinned: data[pos+1]&1 != 0,
					comp:   data[pos+1]&2 != 0,
					cw:     decodeFuzzFloat32(data[pos+2]),
				})
				pos += 3
				actual++
			}
			gCounts = append(gCounts, actual)
		}

		// Independent reference oracle (recomputes exact sum from scratch each step).
		oracleKept := make([]bool, len(specs))
		oracleCompact := make([]bool, len(specs))
		oracleW := make([]float32, len(specs))
		for i, sp := range specs {
			oracleKept[i] = true
			oracleW[i] = san(sp.w)
		}
		oRowW := func() (float64, int) {
			var sum float64
			kept := 0
			grpHas := make([]bool, len(gCounts))
			kg := 0
			for i := range specs {
				if !oracleKept[i] {
					continue
				}
				kept++
				sum += float64(oracleW[i])
				if !grpHas[specs[i].group] {
					grpHas[specs[i].group] = true
					kg++
				}
			}
			if kept > 1 {
				sum += float64(kept-1) * float64(ItemGap)
			}
			if kg > 1 {
				sum += float64(kg-1) * float64(groupGap-ItemGap)
			}
			return sum, kept
		}
		oFitsMore := func() bool {
			w, kept := oRowW()
			w += refMore
			if kept > 0 {
				w += float64(ItemGap)
			}
			return w <= refBudget
		}
		oFolded := false
		if len(specs) > 0 {
			if w, _ := oRowW(); w > refBudget {
				done := false
				for i := len(specs) - 1; i >= 0 && !done; i-- {
					if specs[i].pinned {
						continue
					}
					oracleKept[i] = false
					oFolded = true
					if oFitsMore() {
						done = true
					}
				}
				for i := len(specs) - 1; i >= 0 && !done; i-- {
					if !oracleKept[i] || !specs[i].comp {
						continue
					}
					oracleW[i] = san(specs[i].cw)
					oracleCompact[i] = true
					if !oFolded {
						if w, _ := oRowW(); w <= refBudget {
							done = true
						}
					} else if oFitsMore() {
						done = true
					}
				}
				for i := len(specs) - 1; i >= 0 && !done; i-- {
					if !oracleKept[i] {
						continue
					}
					oracleKept[i] = false
					oFolded = true
					if oFitsMore() {
						done = true
					}
				}
			}
		}

		// Kernel run (twice to verify idempotence).
		var l Layout
		l.Begin(len(gCounts), len(specs))
		flat := 0
		compactMap := make([][]float32, len(gCounts))
		for gi, cnt := range gCounts {
			l.BeginGroup(cnt)
			compactMap[gi] = make([]float32, cnt)
			for ii := range cnt {
				sp := specs[flat]
				l.AddItem(ItemFitInput{Width: sp.w, Pinned: sp.pinned, CanCompact: sp.comp})
				compactMap[gi][ii] = sp.cw
				flat++
			}
		}
		compactFn := func(gi, ii int) float32 { return compactMap[gi][ii] }
		l.Partition(budget, moreW, compactFn)
		if l.HasOverflow() != oFolded {
			t.Fatalf("HasOverflow = %v, oracle = %v", l.HasOverflow(), oFolded)
		}
		for i := range specs {
			got := l.Item(i)
			if got.Kept != oracleKept[i] || got.Compact != oracleCompact[i] || got.Width != oracleW[i] {
				t.Fatalf("item %d: got %+v, want kept=%v compact=%v w=%g", i, got, oracleKept[i], oracleCompact[i], oracleW[i])
			}
			if !isFinite32(got.Width) || got.Width < 0 {
				t.Fatalf("item %d non-finite/negative width %g", i, got.Width)
			}
		}
		// Verify group counts sum cleanly and second Partition is identical.
		for gi, cnt := range gCounts {
			span := l.Group(gi)
			folded := 0
			for ii := range cnt {
				if !oracleKept[span.Start+ii] {
					folded++
				}
			}
			if span.Folded != folded || span.Kept() != cnt-folded {
				t.Fatalf("group %d span=%+v, want folded=%d", gi, span, folded)
			}
		}
		l.Partition(budget, moreW, compactFn)
		for i := range specs {
			got := l.Item(i)
			if got.Kept != oracleKept[i] || got.Compact != oracleCompact[i] || got.Width != oracleW[i] {
				t.Fatalf("idempotence failed at item %d", i)
			}
		}
	})
}

// FuzzSeparatorPruningAndBadgeSummary verifies GroupSeparatorTracker,
// GroupUsesLeadingSlot, BadgeSeverityRank, and SelectOverflowSummaryBadge
// against independent linear-scan reference oracles.
func FuzzSeparatorPruningAndBadgeSummary(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}, true, false, uint8(40))
	f.Add([]byte{255, 0, 128, 64, 32, 16, 8, 4, 2, 1}, false, false, uint8(10))
	f.Add([]byte{}, true, true, uint8(0))

	f.Fuzz(func(t *testing.T, data []byte, summaryEnabled, toolbarDisabled bool, budgetByte uint8) {
		type itemSpec struct {
			w         float32
			pinned    bool
			avail     bool
			leading   bool
			iconVis   bool
			iconPres  Presence
			iconTone  BadgeTone
			badgeVis  bool
			badgePres Presence
			badgeTone BadgeTone
		}
		var groups [][]itemSpec
		pos := 0
		for pos < len(data) && len(groups) < 12 {
			cnt := int(data[pos] % 5)
			pos++
			var grp []itemSpec
			for range cnt {
				if pos+3 >= len(data) {
					break
				}
				f0, f1, f2, f3 := data[pos], data[pos+1], data[pos+2], data[pos+3]
				pos += 4
				grp = append(grp, itemSpec{
					w:         float32(f0%60) + 10,
					pinned:    f1&1 != 0,
					avail:     f1&2 != 0,
					leading:   f1&4 != 0,
					iconVis:   f1&8 != 0,
					badgeVis:  f1&16 != 0,
					iconPres:  Presence(f2 % 6),
					iconTone:  BadgeTone((f2 >> 3) % 6),
					badgePres: Presence(f3 % 6),
					badgeTone: BadgeTone((f3 >> 3) % 6),
				})
			}
			groups = append(groups, grp)
		}

		total := 0
		for _, g := range groups {
			total += len(g)
		}
		var layout Layout
		layout.Begin(len(groups), total)
		for _, g := range groups {
			layout.BeginGroup(len(g))
			for _, it := range g {
				layout.AddItem(ItemFitInput{Width: it.w, Pinned: it.pinned})
			}
		}
		layout.Partition(decodeFuzzFloat32(budgetByte), 36, nil)

		// Independent separator oracle for both inline and overflow groups.
		for _, overflow := range []bool{false, true} {
			var tr GroupSeparatorTracker
			nonEmptyCount := 0
			sepCount := 0
			for gi := range layout.GroupCount() {
				span := layout.Group(gi)
				has := span.Kept() > 0
				if overflow {
					has = span.Folded > 0
				}
				show, sep, idx := tr.Next(has)
				if show != has {
					t.Fatalf("overflow=%v gi=%d show=%v want %v", overflow, gi, show, has)
				}
				if has {
					if idx != nonEmptyCount {
						t.Fatalf("overflow=%v gi=%d idx=%d want %d", overflow, gi, idx, nonEmptyCount)
					}
					if sep != (nonEmptyCount > 0) {
						t.Fatalf("overflow=%v gi=%d sep=%v want %v", overflow, gi, sep, nonEmptyCount > 0)
					}
					if sep {
						sepCount++
					}
					nonEmptyCount++
				} else if sep {
					t.Fatalf("empty group emitted separator")
				}
			}
			wantSeps := max(0, nonEmptyCount-1)
			if sepCount != wantSeps {
				t.Fatalf("sepCount=%d want %d", sepCount, wantSeps)
			}
		}

		// Independent leading-slot oracle per group.
		for gi, grp := range groups {
			span := layout.Group(gi)
			wantLead := false
			for ii, it := range grp {
				if !layout.Item(span.Start+ii).Kept && it.leading {
					wantLead = true
					break
				}
			}
			gotLead := GroupUsesLeadingSlot(&layout, gi, func(ii int) bool { return grp[ii].leading })
			if gotLead != wantLead {
				t.Fatalf("gi=%d GroupUsesLeadingSlot=%v want %v", gi, gotLead, wantLead)
			}
		}

		// Independent overflow summary badge oracle.
		wantGI, wantII, wantIcon, wantOK := 0, 0, false, false
		best := 0
		if summaryEnabled && !toolbarDisabled {
			for gi, grp := range groups {
				span := layout.Group(gi)
				for ii, it := range grp {
					if layout.Item(span.Start+ii).Kept || !it.avail {
						continue
					}
					ir := BadgeSeverityRank(it.iconVis, it.iconPres, it.iconTone)
					if ir > best {
						best, wantGI, wantII, wantIcon, wantOK = ir, gi, ii, true, true
					}
					br := BadgeSeverityRank(it.badgeVis, it.badgePres, it.badgeTone)
					if br > best {
						best, wantGI, wantII, wantIcon, wantOK = br, gi, ii, false, true
					}
				}
			}
		}
		gotGI, gotII, gotIcon, gotOK := SelectOverflowSummaryBadge(&layout, summaryEnabled, toolbarDisabled, func(gi, ii int) (int, int, bool) {
			it := groups[gi][ii]
			if !it.avail {
				return 0, 0, false
			}
			return BadgeSeverityRank(it.iconVis, it.iconPres, it.iconTone),
				BadgeSeverityRank(it.badgeVis, it.badgePres, it.badgeTone),
				true
		})
		if gotOK != wantOK || gotGI != wantGI || gotII != wantII || gotIcon != wantIcon {
			t.Fatalf("summary = (%d,%d,%v,%v), want (%d,%d,%v,%v)", gotGI, gotII, gotIcon, gotOK, wantGI, wantII, wantIcon, wantOK)
		}
	})
}

// FuzzItemClassificationFilterAndSizing verifies ItemMeta, filter/tooltip/
// accessibility strings, row classification, and width calculators against
// independent specifications and finiteness/non-negativity invariants.
func FuzzItemClassificationFilterAndSizing(f *testing.F) {
	f.Add(uint32(0), "Filter", "99+", "Ctrl+K", "Description", uint8(10), uint8(20), uint8(30))
	f.Add(uint32(0xffffffff), "", "中", "", "", uint8(4), uint8(5), uint8(7))
	f.Add(uint32(0x12345678), "Thinking", "117", "Alt+T", "Events", uint8(7), uint8(7), uint8(7))
	// User text containing the middle-dot separator must be preserved verbatim.
	f.Add(uint32(0), "", "", "", " \u00b7 x", uint8(12), uint8(12), uint8(12))
	f.Add(uint32(0), "x \u00b7 ", " \u00b7 ", "", " \u00b7 ", uint8(12), uint8(12), uint8(12))

	f.Fuzz(func(t *testing.T, bits uint32, label, badgeText, hint, desc string, wA, wB, wC uint8) {
		bit := func(n uint) bool { return (bits>>n)&1 != 0 }
		meta := ItemMeta{
			Variant:          ItemVariant(bits % 5),
			HasIcon:          bit(3),
			ShowLabel:        bit(4),
			HasChildren:      bit(5),
			HasChecked:       bit(6),
			Switch:           bit(7),
			Disabled:         bit(8),
			Busy:             bit(9),
			Danger:           bit(10),
			HasIconBadge:     bit(11),
			IconBadgeVisible: bit(12),
			HasBadge:         bit(13),
			BadgeVisible:     bit(14),
			BadgeHasText:     badgeText != "",
		}
		// Invariant: Children always override Switch and Toggle.
		if meta.HasChildren && (meta.IsSwitch() || meta.InlineKind() != InlineSubmenu) {
			t.Fatalf("Children did not override switch/kind: %+v", meta)
		}
		// Invariant: BadgeFromTrailing cannot simultaneously occupy Corner and Trailing.
		slots := meta.ClassifyBadges()
		if slots.Corner == BadgeFromTrailing && slots.Trailing == BadgeFromTrailing {
			t.Fatalf("trailing badge duplicated in corner and trailing slots: %+v", slots)
		}
		if meta.IsInlineIconOnly() && (meta.IsSwitch() || meta.HasSubmenu() || !meta.HasIcon || meta.ShowLabel || slots.Trailing != BadgeNone || slots.FallbackIcon != BadgeNone) {
			t.Fatalf("IsInlineIconOnly violated invariant: %+v %+v", meta, slots)
		}

		fv := FilterValue(meta.Variant, meta.HasBadge, meta.IsSwitch(), badgeText)
		wantFV := ""
		if meta.Variant == VariantFilter && meta.HasBadge && !meta.IsSwitch() {
			wantFV = badgeText
		}
		if fv != wantFV {
			t.Fatalf("FilterValue=%q want %q", fv, wantFV)
		}
		al := AccessibleLabel(label, fv)
		if fv == "" && al != label {
			t.Fatalf("AccessibleLabel=%q want %q", al, label)
		}
		if fv != "" && al != label+" "+fv {
			t.Fatalf("AccessibleLabel=%q want %q", al, label+" "+fv)
		}

		// Independent fragment-joining oracle for AccessibleDescription.
		iconSum := FormatBadgeSummary(badgeText, badgeText, label)
		trailingSum := FormatBadgeSummary(badgeText, badgeText, label)
		trailingHasLabel := bit(15)
		ad := AccessibleDescription(desc, label, iconSum, trailingSum, trailingHasLabel, fv)
		var wantParts []string
		if desc != "" {
			wantParts = append(wantParts, desc)
		}
		if label != "" {
			wantParts = append(wantParts, label)
		}
		if iconSum != "" {
			wantParts = append(wantParts, iconSum)
		}
		if trailingSum != "" && (trailingHasLabel || fv == "") {
			if len(wantParts) == 0 || wantParts[len(wantParts)-1] != trailingSum {
				wantParts = append(wantParts, trailingSum)
			}
		}
		if wantAD := strings.Join(wantParts, " \u00b7 "); ad != wantAD {
			t.Fatalf("AccessibleDescription = %q, want %q", ad, wantAD)
		}

		// Overflow row invariants.
		spec := ClassifyOverflowRow(OverflowRowInput{
			HasChildren: meta.HasChildren, HasChecked: meta.HasChecked, CheckedValue: bit(16),
			IsSwitch: meta.IsSwitch(), HasSelected: bit(17), SelectedValue: bit(18),
			HasIcon: meta.HasIcon, HasAvatar: bit(19),
			HasIconBadge: meta.HasIconBadge, IconBadgeVisible: meta.IconBadgeVisible,
			HasBadge: meta.HasBadge, BadgeVisible: meta.BadgeVisible,
			HasTrailingIcon: bit(20), HasFilterValue: fv != "",
			KeepOpen: bit(21), ToolbarDisabled: bit(22), EntryDisabled: meta.Disabled, LeadSlot: bit(23),
		})
		if spec.IsSwitch && spec.IsToggle {
			t.Fatal("row cannot be both switch and toggle")
		}
		if spec.ShowToggleCheck && spec.ShowRadioCheck {
			t.Fatal("row cannot show both toggle check and radio check")
		}
		if spec.OverlayLeadingIconBadge && spec.ShowFallbackIconBadge {
			t.Fatal("IconBadge cannot render both leading overlay and fallback")
		}

		// Width calculators must always produce finite, non-negative float32 results.
		fa, fb, fc := decodeFuzzFloat32(wA), decodeFuzzFloat32(wB), decodeFuzzFloat32(wC)
		bw := SmallBadgeWidth(SmallBadgeMetrics{Visible: bit(24), Dot: bit(25), HasIcon: bit(26), Subtle: bit(27), Text: badgeText, MeasuredTextW: fa, BorderWidth: fb})
		iw := InlineItemWidth(InlineItemMetrics{
			Height: fa, PadX: fb, Gap: fc, IconSize: 16, IconOnly: meta.IsInlineIconOnly(),
			HasIcon: meta.HasIcon, ShowLabel: meta.ShowLabel, HasLabel: label != "",
			HasSubmenu: meta.HasSubmenu(), IsSwitch: meta.IsSwitch(),
			MeasuredLabelW: fa, FallbackBadgeW: bw, TrailingBadgeW: bw, SubmenuChevronW: 12, SwitchTrackW: 36,
		})
		var ovf OverflowWidthCalc
		ovf.AddRow(OverflowRowMetrics{
			IsSwitch: meta.IsSwitch(), HasIcon: meta.HasIcon, LeadSlot: bit(23), HasDescription: desc != "",
			HasTrailingBadge: meta.BadgeVisible, HasFallbackIconBadge: bit(11), HasShortcutHint: hint != "",
			HasSubmenu: meta.HasSubmenu(), HasCheckedIcon: meta.HasChecked,
			IconDefault: 16, IconSmall: 12, SpaceInline: 8,
			MeasuredLabelW: fa, MeasuredDescW: fb, TrailingBadgeW: bw, FallbackIconBadgeW: bw, MeasuredShortcutW: fc,
		})
		ow := ovf.Finish(fc)
		var sub SubmenuWidthCalc
		sub.ObservePrefix(fa)
		sub.AddGroupHeader(label != "", hint != "", fa, fb)
		sub.AddEntry(SubmenuEntryMetrics{
			HasPrefix: bit(28), HasDescription: desc != "", InlineDescription: bit(29), HasAvatar: bit(19),
			HasFallbackIconBadge: bit(11), HasBadge: meta.HasBadge, HasValue: bit(30), HasShortcutHint: hint != "",
			HasChecked: meta.HasChecked, HasSelected: bit(17), HasChildren: meta.HasChildren, HasTrailingIcon: bit(20),
			Control: SubmenuControlKind(bits % 3), IconDefault: 16, IconSmall: 12,
			MeasuredLabelW: fa, MeasuredDescW: fb, FallbackIconBadgeW: bw, BadgeW: bw, MeasuredValueW: fc, MeasuredShortcutW: fa,
		})
		sw, pw := sub.Finish()
		for name, val := range map[string]float32{
			"SmallBadgeWidth": bw, "InlineItemWidth": iw, "OverflowFinish": ow, "SubmenuW": sw, "PrefixW": pw,
			"ClampPopupWidth": ClampPopupWidth(fa, fb), "PopupMaxHeight": PopupMaxHeight(fa, fb),
			"FilterBadgeWidth": FilterBadgeWidth(fa),
		} {
			if !isFinite32(val) || val < 0 {
				t.Fatalf("%s produced invalid float32: %g", name, val)
			}
		}
		// Filter underline geometry finiteness.
		if ux, uy, uw, uh, ur, ok := FilterUnderlineGeometry(fa, fb, fc, fa); ok {
			if !isFinite32(ux) || !isFinite32(uy) || !isFinite32(uw) || !isFinite32(uh) || !isFinite32(ur) || uw <= 0 {
				t.Fatalf("invalid underline geometry: (%g,%g,%g,%g,%g)", ux, uy, uw, uh, ur)
			}
		}
	})
}

// FuzzIdentitySlotIndexAndSubmenuProjection tests OccurrenceTracker,
// EncodeScopedKey injectivity, SlotIndex folding stability, and live MenuPath
// resolution + SubmenuActionProjection against independent map/tree oracles.
func FuzzIdentitySlotIndexAndSubmenuProjection(f *testing.F) {
	f.Add([]byte{0, 1, 2, 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17}, "ovf-item", uint64(0))
	f.Add([]byte{0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4}, "ovf-sub-grp", uint64(3))
	f.Add([]byte{}, "sep", uint64(1))

	vocab := []string{
		"", "a", "b", "dup", "#2:x", "x", "2:a", "\x00", "\x00c0:a", "\x00p0:a", "\x000:a", "\x00\x00a",
		"ovf-item:1:a", "ovf-item:1:", "ovf-sub-grp:2:b", "items:0:1:0::x", "itemg:1:a", "x:y#2",
	}

	f.Fuzz(func(t *testing.T, data []byte, prefix string, hostGen uint64) {
		n := min(len(data), 96)
		ids := make([]string, n)
		labels := make([]string, n)
		for i := range n {
			b := data[i]
			if int(b) < len(vocab) {
				ids[i] = vocab[b]
			} else {
				ids[i] = string([]byte{b, byte(i)})
			}
			lb := data[(i+1)%n]
			if int(lb) < len(vocab) {
				labels[i] = vocab[lb]
			} else {
				labels[i] = "L" + strconv.Itoa(i)
			}
		}

		// 1. OccurrenceTracker + EncodeScopedKey injectivity.
		var tr OccurrenceTracker
		oracleOcc := make(map[string]int, n)
		encodedSeen := make(map[string]int, n)
		for i, id := range ids {
			oracleOcc[id]++
			want := IdentityKey{ID: id, Occurrence: oracleOcc[id]}
			got := tr.Next(id)
			if got != want {
				t.Fatalf("idx %d: tracker.Next(%q) = %+v, want %+v", i, id, got, want)
			}
			ek := EncodeScopedKey(prefix, got)
			if prev, dup := encodedSeen[ek]; dup {
				t.Fatalf("EncodeScopedKey(%q) collision between %d (%q#%d) and %d (%q#%d): %q",
					prefix, prev, ids[prev], oracleOcc[ids[prev]], i, id, want.Occurrence, ek)
			}
			encodedSeen[ek] = i
		}
		tr.Reset()

		// 2. SlotIndex (verified via independent forward needed-ID oracle) + ElementKey injectivity.
		var l Layout
		l.Begin(1, n)
		l.BeginGroup(n)
		for i := range n {
			l.AddItem(ItemFitInput{Width: 40, Pinned: i%3 == 0})
		}
		budget := float32(0)
		if n > 0 {
			budget = float32(data[0]) * 2
		}
		l.Partition(budget, 36, nil)

		focusID := ""
		if n > 0 {
			focusID = ids[n-1]
		}
		var si SlotIndex
		si.IndexInlineSlots(&l, focusID, func(_, ii int) string { return ids[ii] })

		// Independent forward oracle: collect needed non-empty IDs, then scan forward for first slot.
		needed := make(map[string]bool)
		if focusID != "" {
			needed[focusID] = true
		}
		for i := range n {
			if ids[i] != "" && l.Item(i).Kept {
				needed[ids[i]] = true
			}
		}
		oracleFirst := make(map[string]int, len(needed))
		for i, id := range ids {
			if needed[id] && oracleFirst[id] == 0 {
				oracleFirst[id] = i + 1
			}
		}
		elemSeen := make(map[string]int)
		for i := range n {
			id := ids[i]
			if id != "" && si.FirstSlot(id) != oracleFirst[id] {
				t.Fatalf("SlotIndex(%q) = %d, forward oracle = %d", id, si.FirstSlot(id), oracleFirst[id])
			}
			if !l.Item(i).Kept {
				continue
			}
			key := InlineItemKey(hostGen, id, labels[i], i, si.FirstSlot(id))
			ek := key.ElementKey()
			if prev, dup := elemSeen[ek]; dup {
				t.Fatalf("ElementKey collision between %d (%q/%q) and %d (%q/%q): %q", prev, ids[prev], labels[prev], i, id, labels[i], ek)
			}
			elemSeen[ek] = i
		}
		si.Reset()

		// 3. SubmenuActionProjection + ResolveProjectedAction across duplicate/NUL IDs & live mutations.
		if n == 0 {
			return
		}
		m := min(n, 24)
		flags := make([]bool, m)
		root := []testMenuGroup{{id: ids[0], items: make([]testMenuEntry, m)}}
		for i := range m {
			var chk *bool
			if data[i]&1 != 0 {
				chk = &flags[i]
			}
			root[0].items[i] = testMenuEntry{
				id:       ids[i],
				disabled: data[i]&2 != 0,
				checked:  chk,
			}
		}
		var proj SubmenuActionProjection
		for _, forceClone := range []bool{false, true} {
			proj.Reset()
			projected, _, wasCloned := ProjectSubmenuLevel(&proj, root, root, MenuPath{}, forceClone, true, nil, &testAdapter)
			for i := range m {
				dispID := projected[0].items[i].id
				liveID, tog, ptr, inv := ResolveProjectedAction(&proj, root, dispID, true, &testAdapter)
				wantDisabled := root[0].items[i].disabled
				wantChecked := root[0].items[i].checked != nil
				if !wasCloned {
					if dispID != ids[i] || liveID != ids[i] || tog || ptr != nil || !inv {
						t.Fatalf("fast-path item %d: disp=%q live=%q tog=%v inv=%v", i, dispID, liveID, tog, inv)
					}
					continue
				}
				if wantDisabled {
					if tog || inv {
						t.Fatalf("projected item %d disabled but resolved tog=%v inv=%v", i, tog, inv)
					}
					continue
				}
				if liveID != ids[i] || tog != wantChecked || !inv {
					t.Fatalf("projected item %d (%q): got (%q, tog=%v, inv=%v), want (%q, %v, true)", i, dispID, liveID, tog, inv, ids[i], wantChecked)
				}
				if wantChecked && ptr != &flags[i] {
					t.Fatalf("projected item %d check pointer hit wrong target", i)
				}
			}
			if wasCloned && len(projected[0].items) > 0 {
				orig := root[0].items[0].disabled
				root[0].items[0].disabled = true
				if _, tog, _, inv := ResolveProjectedAction(&proj, root, projected[0].items[0].id, true, &testAdapter); tog || inv {
					t.Fatalf("live disable on item 0 bypassed projection validation")
				}
				root[0].items[0].disabled = orig
			}
		}
		proj.Reset()
	})
}

// FuzzStateFocusRecoveryAndPopupArbitration replays arbitrary event/frame
// sequences through State, ResolveBudget, ArbitratePopups, and FocusPass,
// asserting invariants and equivalence with an independent reference model.
func FuzzStateFocusRecoveryAndPopupArbitration(f *testing.F) {
	f.Add([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12})
	f.Add([]byte{255, 128, 64, 32, 16, 8, 4, 2, 1, 0})
	f.Add([]byte{7, 7, 7, 4, 4, 4, 5, 5, 5, 6, 6, 6})

	f.Fuzz(func(t *testing.T, data []byte) {
		var st State
		var refHostGen, refCloseGen uint64
		var refHasHost bool
		var refLaidOut bool

		pos := 0
		for pos+5 < len(data) {
			op := data[pos]
			a, b, c, d, e := data[pos+1], data[pos+2], data[pos+3], data[pos+4], data[pos+5]
			pos += 6

			switch op % 4 {
			case 0: // SyncHost
				hostChanged := a&1 != 0
				hasHost := a&2 != 0
				closeGen := uint64(b % 5)
				hadHost := refHasHost
				st.SyncHost(hostChanged, hadHost, hasHost, closeGen)
				if hostChanged {
					if hadHost || hasHost {
						refHostGen++
					}
					if hasHost {
						refCloseGen = closeGen
					} else {
						refCloseGen = 0
					}
					refHasHost = hasHost
				} else if hasHost && refCloseGen != closeGen {
					refCloseGen = closeGen
				}
				if st.HostGen != refHostGen || st.CloseGen != refCloseGen {
					t.Fatalf("SyncHost mismatch: got (%d,%d) want (%d,%d)", st.HostGen, st.CloseGen, refHostGen, refCloseGen)
				}
				if !st.CheckEpoch(refHostGen, refCloseGen, refHasHost, refCloseGen) {
					t.Fatal("fresh epoch rejected")
				}

			case 1: // UpdateLayoutHidden + ResolveBudget
				bh := decodeFuzzFloat32(a)
				hidden := st.UpdateLayoutHidden(bh)
				sanBH := nonNegFinite32(bh)
				wantHidden := refLaidOut && sanBH == 0
				refLaidOut = refLaidOut || sanBH > 0
				if hidden != wantHidden {
					t.Fatalf("UpdateLayoutHidden(%g) = %v, want %v", bh, hidden, wantHidden)
				}
				res := st.ResolveBudget(BudgetInput{
					ExplicitWidth: decodeFuzzFloat32(b),
					BoundsW:       decodeFuzzFloat32(c),
					WindowW:       decodeFuzzFloat32(d),
					ControlHeight: decodeFuzzFloat32(e),
					Chrome:        a&4 != 0,
				})
				if !isFinite32(res.AvailW) || !isFinite32(res.Budget) || !isFinite32(res.MoreW) ||
					res.AvailW < 0 || res.Budget < 0 || res.MoreW < 0 || res.MoreW > res.Budget {
					t.Fatalf("invalid BudgetResult: %+v", res)
				}

			case 2: // ArbitratePopups
				prevInline := ItemKey{}
				if a&1 != 0 {
					prevInline = ItemKey{HostGen: refHostGen, ID: "inA"}
				}
				activeKey := ItemKey{}
				if a&2 != 0 {
					activeKey = ItemKey{HostGen: refHostGen, ID: "inA"}
				} else {
					activeKey = ItemKey{HostGen: refHostGen, ID: "inB"}
				}
				prevMoreOpen := a&4 != 0
				hasActive := a&8 != 0
				hasMore := a&16 != 0
				moreLocal := a&32 != 0
				dec := ArbitratePopups(prevInline, prevMoreOpen, hasActive, activeKey, hasMore, moreLocal)
				// Invariant: Inline and More popups are mutually exclusive.
				if dec.Mode == PopupInline && dec.MoreOpen {
					t.Fatalf("both inline and More open: %+v", dec)
				}
				if !hasMore && dec.Mode == PopupMore {
					t.Fatalf("PopupMore without hasMore: %+v", dec)
				}
				if dec.Mode == PopupInline && !hasActive {
					t.Fatalf("PopupInline without active inline: %+v", dec)
				}
				if dec.Mode == PopupInline {
					st.InlineKey = activeKey
				} else {
					st.InlineKey = ItemKey{}
				}

			case 3: // FocusPass + ResolveRecovery
				prevInline := st.InlineKey
				prevMoreFocused := st.MoreFocused
				fp := st.BeginFocusPass(prevInline)
				nItems := int(a%8) + 1
				wantLast := -1
				wantNear := -1
				wantNearDist := 0
				wantAny := false
				wantFolded := false
				for i := range nItems {
					key := ItemKey{HostGen: refHostGen, ID: "i" + strconv.Itoa(i)}
					kept := (b>>uint(i%8))&1 != 0
					disabled := (c>>uint(i%8))&1 != 0
					focused := !disabled && kept && int(d%uint8(nItems+2)) == i
					if !kept {
						fp.ObserveFolded(key, disabled)
						if fp.PrevFocusKey == key && !disabled {
							wantFolded = true
						}
						continue
					}
					fp.ObserveInline(i, key, disabled, focused, &st)
					if !disabled {
						wantLast = i
						dist := i - fp.prevFocusIndex
						if dist < 0 {
							dist = -dist
						}
						if wantNear < 0 || dist <= wantNearDist {
							wantNear = i
							wantNearDist = dist
						}
						if focused {
							wantAny = true
						}
					}
				}
				moreFocused := !wantAny && (e&1 != 0)
				if moreFocused {
					fp.ObserveMore(true, &st)
					wantAny = true
				}
				if fp.lastFlatIdx != wantLast || fp.nearestFlatIdx != wantNear || fp.anyChildFocused != wantAny || fp.focusFolded != wantFolded {
					t.Fatalf("FocusPass tracking mismatch: got %+v want last=%d near=%d any=%v folded=%v", fp, wantLast, wantNear, wantAny, wantFolded)
				}
				rec := fp.ResolveRecovery(
					e&2 != 0, e&4 != 0, e&8 != 0, e&16 != 0, e&32 != 0, prevMoreFocused, e&64 != 0,
					prevInline, e&128 != 0,
				)
				// Independent recovery oracle.
				wantKind := FocusNone
				wantUseLast := false
				if !(e&2 != 0 || e&4 != 0 || e&8 != 0 || wantAny) &&
					(e&16 != 0 || (e&32 != 0 && e&64 == 0) || (prevInline != (ItemKey{}) && e&128 == 0)) {
					switch {
					case e&64 != 0 && (wantFolded || wantNear < 0):
						wantKind = FocusMore
					case (e&32 != 0 || prevMoreFocused) && wantLast >= 0:
						wantKind = FocusInline
						wantUseLast = true
					case wantNear >= 0:
						wantKind = FocusInline
					}
				}
				if rec.Kind != wantKind || rec.UseLast != wantUseLast {
					t.Fatalf("ResolveRecovery = %+v, want kind=%v useLast=%v", rec, wantKind, wantUseLast)
				}
			}
		}
	})
}
