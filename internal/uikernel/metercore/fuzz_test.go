package metercore_test

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
)

func FuzzScalarAndClassification(f *testing.F) {
	f.Add(0.0, 100.0, 0.9, false, 25.0, 10.0)
	f.Add(math.NaN(), 100.0, 0.9, false, math.NaN(), math.Inf(1))
	f.Add(math.Inf(1), 0.0, -1.0, false, -5.0, 200.0)
	f.Add(math.MaxFloat64, 1e-300, 0.5, false, 5.0, 30.0)
	f.Add(150.0, 100.0, 0.8, true, 50.0, 50.0)

	f.Fuzz(func(t *testing.T, used, limit, warnAt float64, unknown bool, quotaWarn, quotaDanger float64) {
		cls := metercore.ClassifyUsage(used, limit, warnAt, unknown)
		if cls.Valid {
			if !metercore.IsFinite(cls.Ratio) || cls.Ratio < 0 {
				t.Fatalf("invalid ratio on valid classification: %+v", cls)
			}
			if cls.WarnAt <= 0 || cls.WarnAt > 1 {
				t.Fatalf("WarnAt out of (0,1]: %v", cls.WarnAt)
			}
			if cls.Remaining < 0 || cls.Overage < 0 {
				t.Fatalf("negative remaining/overage: %+v", cls)
			}
			if cls.Ratio > 1 && cls.Severity != metercore.UsageOver {
				t.Fatalf("ratio > 1 must classify as UsageOver: %+v", cls)
			}
		}

		w, d := metercore.ResolveQuotaThresholds(quotaWarn, quotaDanger)
		if !metercore.IsFinite(w) || !metercore.IsFinite(d) || w <= 0 || w > 100 || d <= 0 || d > w {
			t.Fatalf("invalid resolved quota thresholds: w=%v d=%v", w, d)
		}

		rem, tier := metercore.ClassifyHealth(used, unknown, quotaWarn, quotaDanger)
		if tier != metercore.HealthUnknown {
			if !metercore.IsFinite(rem) || rem < 0 || rem > 100 {
				t.Fatalf("clamped remaining out of [0,100]: %v", rem)
			}
			if rem <= d && tier != metercore.HealthDanger {
				t.Fatalf("rem=%v <= danger=%v must be HealthDanger, got %v", rem, d, tier)
			}
		}

		_ = metercore.FormatUsageQuantity(used, "MB")
		_ = metercore.FormatWindowPercent(used)
		_ = metercore.FormatCenterPercent(rem, tier, 36)
		_ = metercore.FormatCapacityBarLabel("cap", cls.Ratio, cls.Valid, "")
	})
}

func FuzzTrackLayoutAndSegmentGutter(f *testing.F) {
	f.Add(float32(300), float32(8), float32(1.5), float32(2), 100.0, []byte{10, 20, 30, 40})
	f.Add(float32(10), float32(6), float32(0), float32(1.25), 1e12, make([]byte, 140))
	f.Add(float32(0), float32(8), float32(2), float32(1), 0.0, []byte{0, 255, 1})
	f.Add(float32(240), float32(7), float32(2), float32(1.5), math.NaN(), []byte{1, 1, 50, 48})

	f.Fuzz(func(t *testing.T, railW, railH, gap, scale float32, denom float64, raw []byte) {
		n := min(len(raw), 200)
		items := make([]metercore.TrackItem, n)
		for i := range n {
			var v float64
			switch raw[i] {
			case 255:
				v = math.NaN()
			case 254:
				v = math.Inf(1)
			case 253:
				v = -float64(i + 1)
			default:
				v = float64(raw[i]) * 10
			}
			kind := metercore.ItemCategory
			if i == n-1 && n > 1 && raw[i]%5 == 0 {
				kind = metercore.ItemReserve
			}
			items[i] = metercore.TrackItem{
				Key:   metercore.ItemKey{ID: "seg", Kind: kind, Fallback: i + 1},
				Value: v,
			}
		}

		layouts := metercore.ProjectTrackLayout(nil, items, denom, true, railW > 0)
		if len(layouts) != len(items) {
			t.Fatalf("ProjectTrackLayout len=%d want %d", len(layouts), len(items))
		}
		for i, l := range layouts {
			if !metercore.IsFinite32(l.WidthPercent) || l.WidthPercent < 0 {
				t.Fatalf("layout[%d] invalid WidthPercent: %+v", i, l)
			}
			if !metercore.IsFinite32(l.UnclaimedBeforePercent) || l.UnclaimedBeforePercent < 0 {
				t.Fatalf("layout[%d] invalid UnclaimedBeforePercent: %+v", i, l)
			}
		}

		if !metercore.FinitePositive32(railW) || !metercore.FinitePositive32(railH) || railW > 1e6 || railH > 1e6 {
			return
		}
		rail := metercore.Rect{X: 12, Y: 4, W: railW, H: railH}
		effScale := scale
		if !metercore.FinitePositive32(effScale) {
			effScale = 1
		}
		if effScale > 100 {
			effScale = 100
		}
		tol := float32(1.5) / effScale
		cursor := rail.X
		railEnd := rail.X + rail.W
		needsLead := false
		var prevX float32
		hasPrev := false

		for i, l := range layouts {
			if l.UnclaimedBeforePercent > 0 {
				cursor += rail.W * (l.UnclaimedBeforePercent / 100)
			}
			w := rail.W * (l.WidthPercent / 100)
			if !metercore.FinitePositive32(w) || cursor >= railEnd {
				continue
			}
			if cursor+w > railEnd {
				w = railEnd - cursor
			}
			span := metercore.Rect{X: cursor, Y: rail.Y, W: w, H: rail.H}
			cursor += w
			box, nextLead, vis := metercore.ResolveSegmentBox(rail, span, items[i].Value, l.RestAfter, gap, effScale, needsLead)
			needsLead = nextLead
			if !vis {
				continue
			}
			if !metercore.FinitePositive32(box.W) || !metercore.IsFinite32(box.X) {
				t.Fatalf("resolved segment %d non-finite/non-positive: %+v", i, box)
			}
			if box.X < rail.X-tol || box.X+box.W > railEnd+tol {
				t.Fatalf("resolved segment %d %+v escaped rail %+v", i, box, rail)
			}
			if hasPrev && box.X < prevX-tol {
				t.Fatalf("resolved segment %d X regressed: prevX=%v cur=%+v", i, prevX, box)
			}
			prevX = box.X
			hasPrev = true
		}
	})
}

func FuzzContextWindowAndCapacity(f *testing.F) {
	f.Add(50.0, 100.0, 30.0, 20.0, true, false, 0.8, []byte{10, 20, 20, 0, 255})
	f.Add(math.NaN(), 0.0, -1.0, math.Inf(1), true, true, 1.5, make([]byte, 150))
	f.Add(150.0, 100.0, 0.0, 10.0, false, false, 0.73, []byte{50, 50, 50})

	f.Fuzz(func(t *testing.T, used, win, rem, bufVal float64, comparable, estimated bool, threshold float64, raw []byte) {
		n := min(len(raw), 160)
		cats := make([]metercore.ContextCategoryInput, n)
		idPool := []string{"", "sys", "msg", "tools", "files", "dup"}
		for i := range n {
			val := float64(raw[i])
			known := true
			switch raw[i] {
			case 255:
				val = math.NaN()
			case 254:
				val = math.Inf(1)
			case 253:
				known = false
			}
			cats[i] = metercore.ContextCategoryInput{
				ID:    idPool[int(raw[i])%len(idPool)],
				Name:  "Cat",
				Value: metercore.Amount{Known: known, Amount: val},
			}
		}
		snap := metercore.ContextSnapshotInput{
			Used:                 metercore.Amount{Known: true, Amount: used},
			Window:               metercore.Amount{Known: true, Amount: win},
			Remaining:            metercore.Amount{Known: true, Amount: rem},
			Categories:           cats,
			CategoriesComparable: comparable,
			CategoriesEstimated:  estimated,
		}
		buf := metercore.Amount{Known: true, Amount: bufVal}
		var uScratch metercore.ContextUsageScratch
		uPlan := metercore.PlanContextUsage(&uScratch, snap, &buf, metercore.ContextUsageLabels{Used: "U", Free: "F", Reserve: "R"})
		for _, r := range uPlan.Rows {
			if r.TrackIndex >= len(uPlan.Items) || r.TrackIndex < -1 {
				t.Fatalf("row TrackIndex out of bounds: %d vs len %d", r.TrackIndex, len(uPlan.Items))
			}
		}

		ratio, known := metercore.ContextPercentRatio(snap.Used, snap.Window)
		var cScratch metercore.CapacityScratch
		cPlan := metercore.PlanContextCapacity(&cScratch, snap, &buf, ratio, known, metercore.CapacityLabels{Used: "U", Available: "A", Reserve: "R"})
		for _, r := range cPlan.CatRows {
			if r.TrackIndex >= len(cPlan.Items) || r.TrackIndex < -1 {
				t.Fatalf("capacity row TrackIndex out of bounds: %d vs len %d", r.TrackIndex, len(cPlan.Items))
			}
		}
		_ = metercore.PlanContextCapacityTrack(snap.Used, snap.Window, len(snap.Categories) > 0 && snap.CategoriesComparable)

		var slots [metercore.WindowCells]metercore.WindowCellSlot
		metercore.ProjectWindowCells(snap.Window, uPlan.Items, &slots)
		for i, sl := range slots {
			if sl.ItemIndex >= len(uPlan.Items) || sl.ItemIndex < -1 {
				t.Fatalf("slot[%d].ItemIndex=%d out of range", i, sl.ItemIndex)
			}
		}
		var affected [metercore.WindowCells]bool
		metercore.ProjectCompactionAffected(snap.Window, uPlan.Items, []metercore.CompactionTarget{{CategoryID: "msg", Amount: 15}}, &affected)

		geom := metercore.ComputeWindowGridGeometry(metercore.Rect{X: 0, Y: 0, W: 320, H: 160}, 2)
		if geom.Side > 0 {
			for _, idx := range []int{0, 19, 100, 199} {
				r := geom.CellRect(idx)
				if hit := geom.CellAt(r.X+r.W/2, r.Y+r.H/2); hit != idx {
					t.Fatalf("CellAt(center of %d) = %d", idx, hit)
				}
			}
			_ = geom.ThresholdMarker(metercore.Rect{X: 0, Y: 0, W: 320, H: 160}, threshold)
		}
	})
}

func FuzzQuotaPoolWindowAndGeometry(f *testing.F) {
	f.Add(60.0, 35.0, float32(36), float32(200), float32(12), true, []byte{0, 1, 2, 1, 0})
	f.Add(math.NaN(), math.Inf(1), float32(0), float32(-5), float32(12), false, make([]byte, 64))
	f.Add(120.0, -5.0, float32(96), float32(320), float32(12), true, []byte{3, 3, 3, 2, 1})

	f.Fuzz(func(t *testing.T, remVal, elapsedVal float64, poolSize, barW, tickW float32, cornerBadge bool, raw []byte) {
		el := elapsedVal
		in := metercore.WindowInput{Remaining: remVal, Elapsed: &el}
		uProj := metercore.ProjectWindow(in, 25, 10, metercore.DisplayUsed)
		rProj := metercore.ProjectWindow(in, 25, 10, metercore.DisplayRemaining)
		if uProj.Tier != rProj.Tier {
			t.Fatalf("tier differed across display modes: %v vs %v", uProj.Tier, rProj.Tier)
		}
		if uProj.Tier != metercore.HealthUnknown {
			if math.Abs((uProj.BarValue+rProj.BarValue)-100) > 1e-9 {
				t.Fatalf("used+remaining bar inversion broken: used=%v rem=%v", uProj.BarValue, rProj.BarValue)
			}
		}
		if uProj.HasElapsed {
			if math.Abs((uProj.ReferenceMarker+rProj.ReferenceMarker)-100) > 1e-9 {
				t.Fatalf("elapsed marker inversion broken: usedRef=%v remRef=%v", uProj.ReferenceMarker, rProj.ReferenceMarker)
			}
			if left, ok := metercore.ElapsedTickLeft(barW, uProj.ReferenceMarker, tickW); ok {
				if !metercore.IsFinite32(left) || left < 0 {
					t.Fatalf("ElapsedTickLeft invalid: left=%v", left)
				}
			}
		}

		sz := metercore.ClampPoolSize(poolSize, 36)
		proj := metercore.ProjectPoolIndicator(metercore.PoolIndicatorInput{
			Primary:      remVal,
			HasSecondary: true,
			Secondary:    elapsedVal,
			Size:         sz,
			CornerBadge:  cornerBadge,
		})
		if proj.PrimaryTarget < 0 || proj.PrimaryTarget > 1 || proj.SecondaryTarget < 0 || proj.SecondaryTarget > 1 {
			t.Fatalf("indicator targets out of [0,1]: %+v", proj)
		}

		g := metercore.ComputePoolGeometry(metercore.Rect{X: 0, Y: 0, W: sz, H: sz}, cornerBadge)
		if g.Valid {
			spec := metercore.ResolveSecondaryArc(g.ArcStart, g.ArcSpan, proj.SecondaryTarget, proj.SecondaryTier, g.HasCornerBadge)
			if spec.Kind == metercore.SecondaryArcPartial || spec.Kind == metercore.SecondaryArcDepletedDanger {
				pts := metercore.SampleArc(nil, g.CX, g.CY, g.RingR, spec.StartAngle, spec.EndAngle, false)
				if len(pts) < 2 {
					t.Fatalf("SampleArc produced <2 points for %+v", spec)
				}
			}
			vf, _ := metercore.VisualLiquidFraction(proj.PrimaryTarget)
			amp := metercore.WaveAmplitude(g.InnerR, vf, 0.5)
			var samples [metercore.WaveSampleCount][2]float32
			metercore.SampleWave(&samples, g.InnerRect, vf, metercore.RestingWavePhase, amp)
		}

		vocab := []string{"", "primary", "secondary", "bucket"}
		ids := make([]string, min(len(raw), 64))
		for i := range ids {
			ids[i] = vocab[int(raw[i])%len(vocab)]
		}
		keys, _ := metercore.ResolveOccurrenceKeys(nil, nil, ids)
		seen := make(map[metercore.OccurrenceKey]struct{}, len(keys))
		for _, k := range keys {
			if _, dup := seen[k]; dup {
				t.Fatalf("duplicate OccurrenceKey %+v", k)
			}
			seen[k] = struct{}{}
		}
	})
}

func FuzzRailIdentityAndPopover(f *testing.F) {
	f.Add(float32(640), float32(480), float32(8), float32(100), float32(36), float32(316), float32(400), []byte{0, 1, 2, 3, 4, 5})
	f.Add(float32(120), float32(100), float32(50), float32(40), float32(36), float32(316), float32(0), make([]byte, 80))

	f.Fuzz(func(t *testing.T, vw, vh, ax, ay, aw, desiredW, desiredMaxH float32, raw []byte) {
		idVocab := []string{"", "pool-0", "pool-1", "a", "a#1", "a#2", "pool-0#1", "x"}
		n := min(len(raw), 100)
		inputs := make([]metercore.RailPoolInput, n)
		for i := range n {
			inputs[i] = metercore.RailPoolInput{
				ID:       idVocab[int(raw[i])%len(idVocab)],
				Disabled: raw[i]%11 == 0,
			}
		}
		rows, _ := metercore.ResolveRailPools(nil, nil, inputs)
		if len(rows) != n {
			t.Fatalf("ResolveRailPools len=%d want %d", len(rows), n)
		}
		seenIDs := make(map[string]struct{}, n)
		seenKeys := make(map[metercore.PoolItemKey]struct{}, n)
		for i, r := range rows {
			if r.OpenID == "" || !r.Key.Present || r.Index != i {
				t.Fatalf("invalid resolved row[%d]: %+v", i, r)
			}
			if _, dup := seenIDs[r.OpenID]; dup {
				t.Fatalf("duplicate OpenID %q in %+v", r.OpenID, rows)
			}
			seenIDs[r.OpenID] = struct{}{}
			if _, dup := seenKeys[r.Key.Native]; dup {
				t.Fatalf("duplicate native key %+v", r.Key.Native)
			}
			seenKeys[r.Key.Native] = struct{}{}
		}

		// Exercise selection state machine with single-source-of-truth openID/pinned.
		var sel metercore.RailSelection
		var openID string
		var pinned bool
		if n > 0 {
			pick := int(raw[0]) % n
			sel.Open(&openID, &pinned, rows[pick].OpenID)
			rec := sel.ReconcileOpen(&openID, &pinned, rows, true, false)
			if rows[pick].Disabled && !rec.Retired {
				t.Fatal("disabled pool remained open after ReconcileOpen")
			}
			if !rows[pick].Disabled && !sel.Owns(openID, rows[pick].Key) {
				t.Fatal("enabled pool not owned after ReconcileOpen")
			}
		}

		// Exercise popover viewport clamping invariants.
		layout := metercore.ComputePopoverLayout(
			vw, vh,
			metercore.Rect{X: 0, Y: 0, W: 52, H: vh},
			metercore.Rect{X: ax, Y: ay, W: aw, H: 36},
			desiredW, desiredMaxH, len(raw)%2 == 1,
		)
		if !metercore.FinitePositive32(layout.EffWidth) || !metercore.FinitePositive32(layout.EffMaxHeight) {
			t.Fatalf("invalid popover dimensions: %+v", layout)
		}
		if !layout.UseAnchored {
			if !metercore.IsFinite32(layout.AbsLeft) || !metercore.IsFinite32(layout.AbsTop) {
				t.Fatalf("non-finite fallback popover coords: %+v", layout)
			}
			if layout.AbsLeft < layout.EdgeMargin || layout.AbsTop < layout.EdgeMargin {
				t.Fatalf("fallback popover violated edge margin: %+v", layout)
			}
		}

		// Exercise pool geometry with arbitrary float32 bit patterns.
		if len(raw) >= 8 {
			bits := binary.LittleEndian.Uint32(raw[:4])
			side := math.Float32frombits(bits)
			g := metercore.ComputePoolGeometry(metercore.Rect{X: 0, Y: 0, W: side, H: side}, raw[4]%2 == 0)
			if g.Valid {
				if !metercore.FinitePositive32(g.InnerR) || !metercore.FinitePositive32(g.RingR) {
					t.Fatalf("invalid valid PoolGeometry: %+v", g)
				}
			}
		}
	})
}
