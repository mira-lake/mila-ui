package metercore_test

import (
	"math"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
)

func TestFiniteAndClamping(t *testing.T) {
	nan := math.NaN()
	posInf := math.Inf(1)
	negInf := math.Inf(-1)

	if !metercore.IsFinite(0.0) || !metercore.IsFinite32(float32(-42.5)) {
		t.Fatal("finite numbers reported non-finite")
	}
	for _, bad := range []float64{nan, posInf, negInf} {
		if metercore.IsFinite(bad) || metercore.IsFinite32(float32(bad)) {
			t.Fatalf("non-finite %v reported finite", bad)
		}
		if metercore.FinitePositive(bad) || metercore.FinitePositive32(float32(bad)) {
			t.Fatalf("non-finite %v reported FinitePositive", bad)
		}
	}
	if metercore.FinitePositive(0.0) || metercore.FinitePositive(-1.0) || !metercore.FinitePositive(0.5) ||
		metercore.FinitePositive32(0) || metercore.FinitePositive32(-1) || !metercore.FinitePositive32(0.5) {
		t.Fatal("FinitePositive sign check failed")
	}

	for _, tc := range []struct {
		in, want01, wantPct float64
	}{
		{nan, 0, 0}, {posInf, 0, 0}, {negInf, 0, 0}, {-5, 0, 0}, {0, 0, 0},
		{0.4, 0.4, 0.4}, {1.5, 1, 1.5}, {55, 1, 55}, {120, 1, 100},
	} {
		if got := metercore.Clamp01(tc.in); got != tc.want01 {
			t.Errorf("Clamp01(%v) = %v, want %v", tc.in, got, tc.want01)
		}
		if got := metercore.Clamp01Float32(float32(tc.in)); got != float32(tc.want01) {
			t.Errorf("Clamp01Float32(%v) = %v, want %v", tc.in, got, tc.want01)
		}
		if got := metercore.ClampPercent(tc.in); got != tc.wantPct {
			t.Errorf("ClampPercent(%v) = %v, want %v", tc.in, got, tc.wantPct)
		}
	}

	if got := metercore.PositiveOr(0, 316); got != 316 {
		t.Fatalf("PositiveOr(0) = %v", got)
	}
	if got := metercore.PositiveOr(float32(nan), 316); got != 316 {
		t.Fatalf("PositiveOr(NaN) = %v", got)
	}
	if got := metercore.PositiveOr(200, 316); got != 200 {
		t.Fatalf("PositiveOr(200) = %v", got)
	}
	if got := metercore.PositiveOrZero(-5); got != 0 {
		t.Fatalf("PositiveOrZero(-5) = %v", got)
	}
	if got := metercore.PositiveOrZero(float32(nan)); got != 0 {
		t.Fatalf("PositiveOrZero(NaN) = %v", got)
	}
	if got := metercore.PositiveOrZero(120); got != 120 {
		t.Fatalf("PositiveOrZero(120) = %v", got)
	}
	if got := metercore.ClampPoolSize(0, 36); got != 36 {
		t.Fatalf("ClampPoolSize(0) = %v", got)
	}
	if got := metercore.ClampPoolSize(10, 36); got != 24 {
		t.Fatalf("ClampPoolSize(10) = %v", got)
	}
	if got := metercore.ClampPoolSize(200, 36); got != 96 {
		t.Fatalf("ClampPoolSize(200) = %v", got)
	}
	if got := metercore.ClampPoolSize(48, 36); got != 48 {
		t.Fatalf("ClampPoolSize(48) = %v", got)
	}
}

func TestRatiosThresholdsAndClassification(t *testing.T) {
	if !metercore.UsageValid(0, 100) || !metercore.UsageValid(150, 100) {
		t.Fatal("valid usage rejected")
	}
	if metercore.UsageValid(-1, 100) || metercore.UsageValid(10, 0) || metercore.UsageValid(10, -5) || metercore.UsageValid(math.MaxFloat64, 1e-10) {
		t.Fatal("invalid or overflowing usage accepted")
	}

	if r, ok := metercore.CapacityRatio(25, 100, false); !ok || r != 0.25 {
		t.Fatalf("CapacityRatio = (%v, %v)", r, ok)
	}
	if r, ok := metercore.CapacityRatio(25, 100, true); ok || r != 0 {
		t.Fatalf("unknown CapacityRatio = (%v, %v)", r, ok)
	}

	ref := 40.0
	if share, ok := metercore.ReferenceRatio(&ref, 100); !ok || share != 0.4 {
		t.Fatalf("ReferenceRatio valid = (%v, %v)", share, ok)
	}
	overRef := 120.0
	if _, ok := metercore.ReferenceRatio(&overRef, 100); ok {
		t.Fatal("ReferenceRatio accepted out-of-range ref")
	}
	if _, ok := metercore.ReferenceRatio(nil, 100); ok {
		t.Fatal("ReferenceRatio accepted nil")
	}

	if !metercore.ThresholdValid(0.5) || !metercore.ThresholdValid(1) || metercore.ThresholdValid(0) || metercore.ThresholdValid(1.1) || metercore.ThresholdValid(math.NaN()) {
		t.Fatal("ThresholdValid failed")
	}
	if got := metercore.NormalizeWarnAt(0); got != metercore.DefaultUsageWarnAt {
		t.Fatalf("NormalizeWarnAt(0) = %v", got)
	}
	if got := metercore.NormalizeWarnAt(0.75); got != 0.75 {
		t.Fatalf("NormalizeWarnAt(0.75) = %v", got)
	}
	if !metercore.UsageMatches(100+1e-8, 100) || metercore.UsageMatches(101, 100) || metercore.UsageMatches(math.NaN(), 100) {
		t.Fatal("UsageMatches failed")
	}

	if metercore.ClassifyOccupancy(0.5, false) != metercore.OccupancyUnknown ||
		metercore.ClassifyOccupancy(math.NaN(), true) != metercore.OccupancyUnknown ||
		metercore.ClassifyOccupancy(0.699, true) != metercore.OccupancyNormal ||
		metercore.ClassifyOccupancy(0.7, true) != metercore.OccupancyWarning ||
		metercore.ClassifyOccupancy(0.9, true) != metercore.OccupancyDanger {
		t.Fatal("ClassifyOccupancy mismatch")
	}

	if cls := metercore.ClassifyUsage(50, 100, 0, true); cls.Valid || cls.Severity != metercore.UsageUnknown {
		t.Fatalf("unknown ClassifyUsage = %+v", cls)
	}
	if cls := metercore.ClassifyUsage(50, 100, 0, false); !cls.Valid || cls.Severity != metercore.UsageNormal || cls.Remaining != 50 {
		t.Fatalf("normal ClassifyUsage = %+v", cls)
	}
	if cls := metercore.ClassifyUsage(92, 100, 0.9, false); !cls.Valid || cls.Severity != metercore.UsageNear || cls.Remaining != 8 {
		t.Fatalf("near ClassifyUsage = %+v", cls)
	}
	if cls := metercore.ClassifyUsage(125, 100, 0.9, false); !cls.Valid || cls.Severity != metercore.UsageOver || cls.Overage != 25 || cls.Remaining != 0 {
		t.Fatalf("over ClassifyUsage = %+v", cls)
	}

	w, d := metercore.ResolveQuotaThresholds(0, -1)
	if w != 25 || d != 10 {
		t.Fatalf("default thresholds = (%v, %v)", w, d)
	}
	w, d = metercore.ResolveQuotaThresholds(15, 20)
	if w != 15 || d != 15 {
		t.Fatalf("clamped danger > warn = (%v, %v)", w, d)
	}
	w, d = metercore.InheritQuotaThresholds(0, math.NaN(), 30, 12)
	if w != 30 || d != 12 {
		t.Fatalf("inherited thresholds = (%v, %v)", w, d)
	}
	w, d = metercore.InheritQuotaThresholds(40, 18, 30, 12)
	if w != 40 || d != 18 {
		t.Fatalf("child override thresholds = (%v, %v)", w, d)
	}

	if v, tier := metercore.ClassifyHealth(50, true, 25, 10); tier != metercore.HealthUnknown || v != 0 {
		t.Fatalf("unknown health = (%v, %v)", v, tier)
	}
	if v, tier := metercore.ClassifyHealth(5, false, 25, 10); tier != metercore.HealthDanger || v != 5 {
		t.Fatalf("danger health = (%v, %v)", v, tier)
	}
	if v, tier := metercore.ClassifyHealth(20, false, 25, 10); tier != metercore.HealthWarn || v != 20 {
		t.Fatalf("warn health = (%v, %v)", v, tier)
	}
	if v, tier := metercore.ClassifyHealth(140, false, 25, 10); tier != metercore.HealthNormal || v != 100 {
		t.Fatalf("normal clamped health = (%v, %v)", v, tier)
	}

	if metercore.ColorSlotIndex(-3, 7) != 0 || metercore.ColorSlotIndex(9, 7) != 2 || metercore.ColorSlotIndex(2, 0) != 0 {
		t.Fatal("ColorSlotIndex failed")
	}
}

func TestFormattingAndReadingHelpers(t *testing.T) {
	if got := metercore.FormatUsageNumber(math.NaN()); got != "—" {
		t.Fatalf("FormatUsageNumber(NaN) = %q", got)
	}
	if got := metercore.FormatUsageNumber(1500); got != "1.5k" {
		t.Fatalf("FormatUsageNumber(1500) = %q", got)
	}
	if got := metercore.FormatUsageQuantity(12.34, "GB"); got != "12.3 GB" {
		t.Fatalf("FormatUsageQuantity = %q", got)
	}
	if got := metercore.FormatUsageQuantity(12.34, ""); got != "12.3" {
		t.Fatalf("FormatUsageQuantity no unit = %q", got)
	}

	if got := metercore.FormatContextUsageAmount(metercore.Amount{Known: false, Amount: 10}); got != "—" {
		t.Fatalf("unknown context usage amount = %q", got)
	}
	if got := metercore.FormatContextUsageAmount(metercore.Amount{Known: true, Amount: 2450, Quality: "≈"}); got != "≈ 2.5k" {
		t.Fatalf("kilo context usage amount = %q", got)
	}
	if got := metercore.FormatContextUsageAmount(metercore.Amount{Known: true, Amount: 42}); got != "42" {
		t.Fatalf("small context usage amount = %q", got)
	}
	if got := metercore.FormatContextUsageAmount(metercore.Amount{Known: true, Amount: 42, Text: "42 tok"}); got != "42 tok" {
		t.Fatalf("host text context usage amount = %q", got)
	}

	if got := metercore.FormatContextCapacityAmount(metercore.Amount{Known: false}); got != "—" {
		t.Fatalf("unknown capacity amount = %q", got)
	}
	if got := metercore.FormatContextCapacityAmount(metercore.Amount{Known: true, Amount: 0.2}); got != "0.2" {
		t.Fatalf("fraction capacity amount = %q", got)
	}
	if got := metercore.FormatContextCapacityAmount(metercore.Amount{Known: true, Amount: 0.2, Text: "≈0.20"}); got != "≈0.20" {
		t.Fatalf("host text capacity amount = %q", got)
	}

	win := metercore.Amount{Known: true, Amount: 10000}
	if got := metercore.FormatContextPercent(metercore.Amount{Known: true, Amount: 1}, win); got != "<0.1%" {
		t.Fatalf("tiny FormatContextPercent = %q", got)
	}
	if got := metercore.FormatContextPercent(metercore.Amount{Known: true, Amount: 2500}, win); got != "25.0%" {
		t.Fatalf("normal FormatContextPercent = %q", got)
	}
	if got := metercore.FormatContextPercent(metercore.Amount{Known: false, Amount: 10}, win); got != "—" {
		t.Fatalf("unknown FormatContextPercent = %q", got)
	}

	if got := metercore.FormatOccupancyPercent(0.5, false, "50%", "—"); got != "—" {
		t.Fatalf("unknown occupancy percent = %q", got)
	}
	if got := metercore.FormatOccupancyPercent(0.5, true, "half", "—"); got != "half" {
		t.Fatalf("host occupancy percent = %q", got)
	}
	if got := metercore.FormatOccupancyPercent(0.525, true, "", "—"); got != "52.5%" {
		t.Fatalf("computed occupancy percent = %q", got)
	}

	if got := metercore.FormatThresholdPercent(0.8); got != "80" {
		t.Fatalf("FormatThresholdPercent(0.8) = %q", got)
	}
	if got := metercore.FormatThresholdPercent(0.825); got != "82.5" {
		t.Fatalf("FormatThresholdPercent(0.825) = %q", got)
	}
	if got := metercore.FormatThresholdPercent(math.NaN()); got != "0" {
		t.Fatalf("FormatThresholdPercent(NaN) = %q", got)
	}

	if got := metercore.FormatWindowPercent(40); got != "40%" {
		t.Fatalf("FormatWindowPercent(40) = %q", got)
	}
	if got := metercore.FormatWindowPercent(40.5); got != "40.5%" {
		t.Fatalf("FormatWindowPercent(40.5) = %q", got)
	}

	if got := metercore.FormatCenterPercent(100, metercore.HealthNormal, 36); got != "100" {
		t.Fatalf("FormatCenterPercent compact 100 = %q", got)
	}
	if got := metercore.FormatCenterPercent(100, metercore.HealthNormal, 56); got != "100%" {
		t.Fatalf("FormatCenterPercent large 100 = %q", got)
	}
	if got := metercore.FormatCenterPercent(0, metercore.HealthUnknown, 36); got != "—" {
		t.Fatalf("FormatCenterPercent unknown = %q", got)
	}

	if got := metercore.ShortBadgeText("  PRO  "); got != "PR" {
		t.Fatalf("ShortBadgeText = %q", got)
	}
	if got := metercore.ShortBadgeText("   "); got != "" {
		t.Fatalf("ShortBadgeText blank = %q", got)
	}
	if got := metercore.ShortBadgeText("甲乙丙"); got != "甲乙" {
		t.Fatalf("ShortBadgeText unicode = %q", got)
	}

	if got := metercore.FormatCapacityBarLabel("Disk", 0.5, true, "50 GB", false); got != "Disk · 50.0% · 50 GB" {
		t.Fatalf("FormatCapacityBarLabel = %q", got)
	}
	if got := metercore.FormatCapacityBarLabel("", 0, false, "", false); got != "—" {
		t.Fatalf("FormatCapacityBarLabel unknown = %q", got)
	}

	lw, vw := metercore.ResolveReadingWidths(0, 0, false)
	if lw != 96 || vw != 104 {
		t.Fatalf("ResolveReadingWidths regular = (%v, %v)", lw, vw)
	}
	lw, vw = metercore.ResolveReadingWidths(-1, -1, true)
	if lw != 96 || vw != 88 {
		t.Fatalf("ResolveReadingWidths compact = (%v, %v)", lw, vw)
	}
	lw, vw = metercore.ResolveReadingWidths(120, 80, true)
	if lw != 120 || vw != 80 {
		t.Fatalf("ResolveReadingWidths explicit = (%v, %v)", lw, vw)
	}

	val, reading := metercore.FormatReadingValue("42%", "Left", false)
	if val != "—" || reading != "Left —" {
		t.Fatalf("FormatReadingValue unknown = (%q, %q)", val, reading)
	}
	val, reading = metercore.FormatReadingValue("42%", "", true)
	if val != "42%" || reading != "42%" {
		t.Fatalf("FormatReadingValue known = (%q, %q)", val, reading)
	}

	if got := metercore.CategoryReadLabel("Files", "10k", "≈", "20.0%"); got != "Files, 10k, ≈, 20.0%" {
		t.Fatalf("CategoryReadLabel = %q", got)
	}
	if got := metercore.CategoryReadLabel("Files", "≈ 10k", "≈", "—"); got != "Files, ≈ 10k" {
		t.Fatalf("CategoryReadLabel dedup quality/dash = %q", got)
	}

	if got := metercore.JoinNonEmpty(" · ", "", "a", "", "b", ""); got != "a · b" {
		t.Fatalf("JoinNonEmpty = %q", got)
	}
}

func TestNegativeZeroAndQualityPrefixDedup(t *testing.T) {
	nz := math.Copysign(0, -1)
	if got := metercore.FormatUsageNumber(nz); got != "0.0" {
		t.Errorf("FormatUsageNumber(-0.0) = %q, want 0.0", got)
	}
	if got := metercore.FormatContextUsageAmount(metercore.Amount{Known: true, Amount: nz}); got != "0" {
		t.Errorf("FormatContextUsageAmount(-0.0) = %q, want 0", got)
	}
	if got := metercore.FormatContextCapacityAmount(metercore.Amount{Known: true, Amount: nz}); got != "0" {
		t.Errorf("FormatContextCapacityAmount(-0.0) = %q, want 0", got)
	}
	if got := metercore.FormatContextPercent(metercore.Amount{Known: true, Amount: nz}, metercore.Amount{Known: true, Amount: 100}); got != "0.0%" {
		t.Errorf("FormatContextPercent(-0.0) = %q, want 0.0%%", got)
	}
	if r, ok := metercore.ContextRatio(metercore.Amount{Known: true, Amount: nz}, metercore.Amount{Known: true, Amount: 100}); !ok || math.Signbit(r) {
		t.Errorf("ContextRatio(-0.0) = (%v, %v), signbit=%v", r, ok, math.Signbit(r))
	}
	if r, ok := metercore.CapacityRatio(nz, 100, false); !ok || math.Signbit(r) {
		t.Errorf("CapacityRatio(-0.0) = (%v, %v), signbit=%v", r, ok, math.Signbit(r))
	}
	if got := metercore.FormatOccupancyPercent(nz, true, "", "—"); got != "0.0%" {
		t.Errorf("FormatOccupancyPercent(-0.0) = %q, want 0.0%%", got)
	}
	if got := metercore.ComparisonLabel("Disk", "", nz, true); got != "Disk · 0" {
		t.Errorf("ComparisonLabel(-0.0) = %q, want Disk · 0", got)
	}
	if got := metercore.FormatContextUsageAmount(metercore.Amount{Known: true, Amount: 100, Text: "≈100", Quality: "≈"}); got != "≈100" {
		t.Errorf("FormatContextUsageAmount duplicate quality = %q, want ≈100", got)
	}
	if got := metercore.FormatContextUsageAmount(metercore.Amount{Known: true, Amount: 15, Text: "15", Quality: "≈"}); got != "≈ 15" {
		t.Errorf("FormatContextUsageAmount distinct quality = %q, want ≈ 15", got)
	}
}
