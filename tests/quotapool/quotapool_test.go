package quotapool_test

import (
	"image"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/quotapool"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func samplePools() []quotapool.Pool {
	elapsedShort := 42.0
	elapsedWeek := 64.0
	elapsedMonth := 71.0
	return []quotapool.Pool{
		{
			ID:           "agy",
			Label:        "Antigravity",
			Account:      "Ultra",
			Updated:      "1m ago",
			Icon:         brands.Gemini(),
			Primary:      74,
			HasSecondary: true,
			Secondary:    62,
			Active:       true,
			Groups: []quotapool.Group{
				{
					ID:    "primary",
					Title: "Primary pool",
					Windows: []quotapool.Window{
						{ID: "5h", Label: "5-hour window", Remaining: 74, Elapsed: &elapsedShort, Detail: "42% elapsed", Meta: "Resets in 2h 54m"},
						{ID: "7d", Label: "7-day cycle", Remaining: 62, Elapsed: &elapsedWeek, Detail: "64% elapsed", Meta: "Resets Mon"},
					},
				},
				{
					ID:       "secondary-bucket",
					Title:    "Secondary bucket",
					Subtitle: "Opus · Codex",
					Windows: []quotapool.Window{
						{ID: "opus-5h", Label: "5-hour window", Remaining: 18, Elapsed: &elapsedShort, Detail: "42% elapsed", Meta: "Resets in 2h 54m"},
					},
				},
			},
		},
		{
			ID:           "codex",
			Label:        "Codex",
			Account:      "Plus",
			Updated:      "Just now",
			Icon:         brands.OpenAI(),
			Primary:      8,
			HasSecondary: true,
			Secondary:    22,
			Groups: []quotapool.Group{
				{
					ID: "codex-main",
					Windows: []quotapool.Window{
						{ID: "5h", Label: "5-hour window", Remaining: 8, Elapsed: &elapsedShort, Detail: "42% elapsed", Meta: "Resets in 48m"},
						{ID: "7d", Label: "Weekly quota", Remaining: 22, Elapsed: &elapsedWeek, Detail: "64% elapsed", Meta: "Resets Thu"},
					},
				},
			},
		},
		{
			ID:           "opencode",
			Label:        "OpenCode",
			Account:      "Pro",
			Icon:         brands.OpenCode(),
			Primary:      86,
			HasSecondary: true,
			Secondary:    54,
			Groups: []quotapool.Group{
				{
					ID: "oc-main",
					Windows: []quotapool.Window{
						{ID: "5h", Label: "5-hour window", Remaining: 86, Elapsed: &elapsedShort, Meta: "Resets in 4h 10m"},
						{ID: "7d", Label: "7-day cycle", Remaining: 54, Elapsed: &elapsedWeek, Meta: "Resets Fri"},
						{ID: "30d", Label: "Monthly quota", Remaining: 41, Elapsed: &elapsedMonth, Meta: "Resets Dec 1"},
					},
				},
			},
		},
		{
			ID:      "kimi",
			Label:   "Kimi",
			Icon:    brands.Kimi(),
			Primary: 68,
		},
		{
			ID:             "offline",
			Label:          "Claude",
			Icon:           brands.Claude(),
			PrimaryUnknown: true,
			HasSecondary:   true,
			Secondary:      0,
		},
	}
}

func makeTwelvePools() []quotapool.Pool {
	pools := make([]quotapool.Pool, 0, 12)
	brandIcons := []*ui.SVG{brands.Gemini(), brands.OpenAI(), brands.OpenCode(), brands.Kimi(), brands.Claude(), brands.Qwen()}
	names := []string{
		"Antigravity", "Codex", "OpenCode", "Kimi", "Claude", "Qwen",
		"Codex Work", "AGY Team", "Kimi Backup", "Claude Studio", "OpenCode Lab", "Volcengine",
	}
	for i, name := range names {
		pools = append(pools, quotapool.Pool{
			ID:           "p-" + string(rune('a'+i)),
			Label:        name,
			Icon:         brandIcons[i%len(brandIcons)],
			Primary:      float64(80 - i*5),
			HasSecondary: true,
			Secondary:    float64(90 - i*4),
		})
	}
	return pools
}

func imagesEqual(a, b *image.RGBA) bool {
	if a.Bounds() != b.Bounds() || len(a.Pix) != len(b.Pix) {
		return false
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}

func TestIndicatorVariantsSizesAndBoundaries(t *testing.T) {
	sizes := []struct {
		in   float32
		want float32
	}{
		{0, quotapool.DefaultSize},
		{-8, quotapool.DefaultSize},
		{float32(math.NaN()), quotapool.DefaultSize},
		{float32(math.Inf(1)), quotapool.DefaultSize},
		{12, 24},
		{36, 36},
		{140, 96},
	}
	for _, tc := range sizes {
		for _, variant := range []quotapool.Variant{quotapool.VariantCornerBadge, quotapool.VariantSubmergedLogo} {
			tt := ui.NewTester(func(c *ui.Context) {
				quotapool.Indicator(c, quotapool.Pool{
					ID:           "codex",
					Label:        "Codex",
					Icon:         brands.OpenAI(),
					Primary:      72,
					HasSecondary: true,
					Secondary:    55,
				}, quotapool.IndicatorOptions{
					Variant: variant,
					Size:    tc.in,
				})
			}, 160, 160)
			node, ok := tt.AccessByRole(ui.RoleMeter, "Codex")
			if !ok {
				t.Fatalf("variant=%v size=%v: missing meter accessible node", variant, tc.in)
			}
			if node.Bounds.W != tc.want || node.Bounds.H != tc.want {
				t.Fatalf("variant=%v size=%v: bounds=%+v want=%v", variant, tc.in, node.Bounds, tc.want)
			}
			if node.Now != 72 || node.Min != 0 || node.Max != 100 {
				t.Fatalf("unexpected meter range: min=%v max=%v now=%v", node.Min, node.Max, node.Now)
			}
			hasNum := tt.HasText("72%")
			if variant == quotapool.VariantCornerBadge && !hasNum {
				t.Fatalf("corner badge variant should show center percentage 72%%")
			}
			if variant == quotapool.VariantSubmergedLogo && hasNum {
				t.Fatalf("submerged logo variant should omit center percentage numeral")
			}
		}
	}

	// Verify 100% compact formatting, known 0% depleted, unflagged NaN/±Inf automatic unknown detection, and badge label suffix.
	ttSpecial := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Gap(8).Children(func() {
			quotapool.Indicator(c, quotapool.Pool{
				ID: "full", Label: "Full", Icon: brands.Kimi(), Primary: 100,
			}, quotapool.IndicatorOptions{Variant: quotapool.VariantCornerBadge, Size: 36})
			quotapool.Indicator(c, quotapool.Pool{
				ID: "empty", Label: "Empty", Icon: brands.OpenAI(), Primary: 0,
			}, quotapool.IndicatorOptions{Variant: quotapool.VariantCornerBadge, Size: 36})
			quotapool.Indicator(c, quotapool.Pool{
				ID: "nan", Label: "NaNPool", Icon: brands.Claude(), Primary: math.NaN(),
			}, quotapool.IndicatorOptions{Variant: quotapool.VariantCornerBadge, Size: 36})
			quotapool.Indicator(c, quotapool.Pool{
				ID: "posinf", Label: "PosInfPool", Icon: brands.Claude(), Primary: math.Inf(1),
			}, quotapool.IndicatorOptions{Variant: quotapool.VariantCornerBadge, Size: 36})
			quotapool.Indicator(c, quotapool.Pool{
				ID: "neginf", Label: "NegInfPool", Icon: brands.Claude(), Primary: math.Inf(-1),
			}, quotapool.IndicatorOptions{Variant: quotapool.VariantCornerBadge, Size: 36})
			quotapool.Indicator(c, quotapool.Pool{
				ID: "sub", Label: "Antigravity", Badge: "Opus", Icon: brands.Gemini(), Primary: 35,
			}, quotapool.IndicatorOptions{Variant: quotapool.VariantSubmergedLogo, Size: 36})
		})
	}, 360, 80)

	if !ttSpecial.HasText("100") || !ttSpecial.HasText("0%") || !ttSpecial.HasText("—") {
		t.Fatalf("expected 100, 0%%, and em-dash for full/depleted/non-finite indicators")
	}
	for _, label := range []string{"NaNPool", "PosInfPool", "NegInfPool"} {
		if _, ok := ttSpecial.AccessByRole(ui.RoleGroup, label); !ok {
			t.Fatalf("non-finite %s (without PrimaryUnknown) should expose RoleGroup instead of fabricating a meter", label)
		}
	}
	if _, ok := ttSpecial.AccessByRole(ui.RoleMeter, "Antigravity · Op"); !ok {
		t.Fatalf("badge should truncate to 2 runes in accessible label")
	}
	if !ttSpecial.HasText("Op") {
		t.Fatalf("expected visible 2-character badge pill")
	}
}

func TestDefaultDangerThresholdMatchesExplicitTenPercent(t *testing.T) {
	renderIndicator := func(primary, secondary, dangerAt float64) *image.RGBA {
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Box(c).Fill().Center().Background(c.Theme().Background).Children(func() {
				quotapool.Indicator(c, quotapool.Pool{
					ID:           "codex",
					Label:        "Codex",
					Icon:         brands.OpenAI(),
					Primary:      primary,
					HasSecondary: true,
					Secondary:    secondary,
					DangerAt:     dangerAt,
				}, quotapool.IndicatorOptions{
					Variant:      quotapool.VariantSubmergedLogo,
					Size:         48,
					ReduceMotion: true,
				})
			})
		}, 96, 96)
		tt.Frame()
		return tt.Image()
	}

	// Zero-value DangerAt must default to 10%, matching explicit DangerAt=10 at 8% and 10%
	// and staying distinct from amber warning (18% / 25%) and healthy (50%).
	for _, pct := range []float64{0, 8, 10} {
		defImg := renderIndicator(pct, pct, 0)
		expImg := renderIndicator(pct, pct, 10)
		if !imagesEqual(defImg, expImg) {
			t.Fatalf("indicator at %.0f%% with default DangerAt=0 must match explicit DangerAt=10", pct)
		}
	}
	dangerImg := renderIndicator(8, 8, 0)
	warnOverrideImg := renderIndicator(8, 8, 5) // forces 8% into amber warning (<=25, >5)
	if imagesEqual(dangerImg, warnOverrideImg) {
		t.Fatal("8% default indicator should render danger red, distinct from amber warning")
	}
	warn25 := renderIndicator(25, 25, 0)
	normal26 := renderIndicator(26, 26, 0)
	if imagesEqual(warn25, normal26) {
		t.Fatal("25% warning threshold should render distinct from 26% healthy neutral")
	}

	// Verify DetailCard window bars also honor default DangerAt=10 identically to explicit DangerAt=10.
	renderCard := func(rem, dangerAt float64) *image.RGBA {
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			quotapool.DetailCard(c, quotapool.Pool{
				ID:    "codex",
				Label: "Codex",
				Groups: []quotapool.Group{{
					ID: "g",
					Windows: []quotapool.Window{{
						ID: "w", Label: "5-hour window", Remaining: rem, DangerAt: dangerAt,
					}},
				}},
			}, quotapool.DetailCardOptions{Width: 280, ReduceMotion: true})
		}, 300, 140)
		tt.Frame()
		return tt.Image()
	}
	if !imagesEqual(renderCard(8, 0), renderCard(8, 10)) {
		t.Fatal("detail card bar at 8% with default DangerAt=0 must match explicit DangerAt=10")
	}
	if imagesEqual(renderCard(8, 0), renderCard(8, 5)) {
		t.Fatal("detail card bar at 8% with default DangerAt=0 should be danger red, not amber warning")
	}
}

func TestDetailCardGroupsAndFallback(t *testing.T) {
	pools := samplePools()
	footerClicked := false

	tt := ui.NewTester(func(c *ui.Context) {
		quotapool.DetailCard(c, pools[0], quotapool.DetailCardOptions{
			Width:     320,
			ShowClose: true,
			OnClose:   func() {},
			RenderFooter: func(p quotapool.Pool) {
				ui.Button(c, "Refresh "+p.Label).OnClick(func() { footerClicked = true })
			},
		})
	}, 420, 520)

	for _, want := range []string{"Antigravity", "Primary pool", "Secondary bucket", "Opus · Codex", "5-hour window", "7-day cycle", "26%", "38%", "82%"} {
		if !tt.HasText(want) {
			t.Fatalf("detail card missing expected text %q", want)
		}
	}
	tt.Click("Refresh Antigravity")
	if !footerClicked {
		t.Fatal("footer action callback did not fire")
	}

	// Fallback when Groups is omitted: builds default primary + secondary rows in default DisplayUsed mode.
	ttFallback := ui.NewTester(func(c *ui.Context) {
		quotapool.DetailCard(c, quotapool.Pool{
			ID:           "plain",
			Label:        "Plain",
			Primary:      64,
			HasSecondary: true,
			Secondary:    31,
		}, quotapool.DetailCardOptions{})
	}, 400, 300)
	if !ttFallback.HasText("36%") || !ttFallback.HasText("69%") {
		t.Fatal("fallback detail card should render primary and secondary rows in default used mode")
	}
}

func TestDetailCardNarrowWidthAccessibilityAndReduceMotion(t *testing.T) {
	elapsed := 42.0
	remaining := 8.0
	refreshing := true

	tt := ui.NewTester(func(c *ui.Context) {
		quotapool.DetailCard(c, quotapool.Pool{
			ID:         "codex",
			Label:      "Codex",
			Refreshing: refreshing,
			Groups: []quotapool.Group{{
				ID: "g",
				Windows: []quotapool.Window{{
					ID:        "5h",
					Label:     "Extremely long enterprise subscription rolling capacity window name",
					Remaining: remaining,
					Elapsed:   &elapsed,
					Detail:    "Burst pool",
					Meta:      "Resets in 48m",
				}},
			}},
		}, quotapool.DetailCardOptions{
			Width:        200,
			ReduceMotion: true,
		})
	}, 240, 180)
	tt.SetLocale("en")
	tt.Frame()

	// Narrow layout: percentage stays inside the 200 DIP card and label shrinks without overflowing it.
	pctNode, ok := tt.AccessByRole(ui.RoleText, "92%")
	if !ok {
		t.Fatal("missing 92% used percentage text in narrow detail card")
	}
	if pctNode.Bounds.X+pctNode.Bounds.W > 200 {
		t.Fatalf("percentage overflowed 200 DIP card: %+v", pctNode.Bounds)
	}
	lblNode, ok := tt.AccessByRole(ui.RoleText, "Extremely long enterprise subscription rolling capacity window name")
	if !ok {
		t.Fatal("missing long window label text")
	}
	if lblNode.Bounds.X+lblNode.Bounds.W > pctNode.Bounds.X+1 {
		t.Fatalf("long window label overlapped percentage column: label=%+v pct=%+v", lblNode.Bounds, pctNode.Bounds)
	}

	// Screen-reader semantics: CapacityBar explicitly distinguishes 92.0% used vs 8% left vs 42% elapsed.
	wantLabel := "Extremely long enterprise subscription rolling capacity window name · 92.0% · used · 8% left · 42% elapsed"
	barNode, ok := tt.AccessByRole(ui.RoleMeter, wantLabel)
	if !ok {
		t.Fatalf("missing unambiguous accessible meter label %q", wantLabel)
	}
	if barNode.Now != 92 {
		t.Fatalf("expected meter Now=92 (consumed), got %v", barNode.Now)
	}

	// Component-level ReduceMotion covers CapacityBar too: clearing Refreshing and changing value leaves zero pending frames.
	refreshing = false
	remaining = 65
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("DetailCardOptions.ReduceMotion should settle CapacityBar immediately with zero pending frames")
	}
}

func TestDetailCardDisplayModeUsedAndRemainingToggle(t *testing.T) {
	elapsed := 42.0
	var mode quotapool.DisplayMode
	var changes []quotapool.DisplayMode

	pool := quotapool.Pool{
		ID:      "codex",
		Label:   "Codex",
		Primary: 8,
		Groups: []quotapool.Group{{
			ID: "g",
			Windows: []quotapool.Window{{
				ID:        "5h",
				Label:     "5-hour window",
				Remaining: 8,
				Elapsed:   &elapsed,
				Meta:      "Resets in 48m",
			}},
		}},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		quotapool.DetailCard(c, pool, quotapool.DetailCardOptions{
			Width:        320,
			ReduceMotion: true,
			DisplayMode:  mode,
			OnDisplayModeChange: func(next quotapool.DisplayMode) {
				changes = append(changes, next)
				mode = next
			},
		})
	}, 360, 220)
	tt.SetLocale("en")
	tt.Frame()

	// Zero-value DisplayMode defaults to DisplayUsed: 92% text, Now=92, elapsed tick at 42%.
	if _, ok := tt.AccessByRole(ui.RoleText, "92%"); !ok {
		t.Fatal("expected default DisplayUsed mode to display 92%")
	}
	usedMeter, ok := tt.AccessByRole(ui.RoleMeter, "5-hour window · 92.0% · used · 8% left · 42% elapsed")
	if !ok || usedMeter.Now != 92 {
		t.Fatalf("expected DisplayUsed meter Now=92, ok=%v meter=%+v", ok, usedMeter)
	}
	usedImg := tt.Image()

	// Click header mode tag to switch from DisplayUsed -> DisplayRemaining.
	tagBtn, ok := tt.AccessByRole(ui.RoleButton, "Showing used percentage; click to switch to remaining")
	if !ok {
		t.Fatal("missing header display mode toggle tag in DisplayUsed mode")
	}
	tt.ClickAt(tagBtn.Bounds.X+tagBtn.Bounds.W/2, tagBtn.Bounds.Y+tagBtn.Bounds.H/2)
	if mode != quotapool.DisplayRemaining || len(changes) != 1 || changes[0] != quotapool.DisplayRemaining {
		t.Fatalf("clicking mode tag did not switch to DisplayRemaining: mode=%v changes=%v", mode, changes)
	}
	if _, ok := tt.AccessByRole(ui.RoleText, "8%"); !ok {
		t.Fatal("expected DisplayRemaining mode to display 8%")
	}
	remMeter, ok := tt.AccessByRole(ui.RoleMeter, "5-hour window · 8.0% · Left · 92% used · 42% elapsed")
	if !ok || remMeter.Now != 8 {
		t.Fatalf("expected DisplayRemaining meter Now=8, ok=%v meter=%+v", ok, remMeter)
	}
	remImg := tt.Image()
	if imagesEqual(usedImg, remImg) {
		t.Fatal("switching DisplayMode between DisplayUsed and DisplayRemaining must visibly change bar fill and elapsed tick")
	}

	// Click header mode tag again to switch back to DisplayUsed.
	tagBtn, ok = tt.AccessByRole(ui.RoleButton, "Showing remaining percentage; click to switch to used")
	if !ok {
		t.Fatal("missing header display mode toggle tag in DisplayRemaining mode")
	}
	tt.ClickAt(tagBtn.Bounds.X+tagBtn.Bounds.W/2, tagBtn.Bounds.Y+tagBtn.Bounds.H/2)
	if mode != quotapool.DisplayUsed || len(changes) != 2 || changes[1] != quotapool.DisplayUsed {
		t.Fatalf("second click did not switch back to DisplayUsed: mode=%v changes=%v", mode, changes)
	}
	if _, ok := tt.AccessByRole(ui.RoleText, "92%"); !ok {
		t.Fatal("expected returning to DisplayUsed mode to display 92%")
	}
}

func TestDetailCardUnknownReadingKeepsElapsedAndHalfEvenRounding(t *testing.T) {
	elapsed := 42.0
	negZero := math.Copysign(0, -1)

	tt := ui.NewTester(func(c *ui.Context) {
		quotapool.DetailCard(c, quotapool.Pool{
			ID:    "edge",
			Label: "Edge",
			Groups: []quotapool.Group{{
				ID: "g",
				Windows: []quotapool.Window{
					{ID: "unk", Label: "Unknown win", Unknown: true, Elapsed: &elapsed},
					{ID: "nz", Label: "Neg zero", Remaining: negZero},
					{ID: "tie", Label: "Tie win", Remaining: 10.25},
				},
			}},
		}, quotapool.DetailCardOptions{
			Width:        320,
			DisplayMode:  quotapool.DisplayRemaining,
			ReduceMotion: true,
		})
	}, 360, 320)
	tt.SetLocale("en")
	tt.Frame()

	// Unknown reading with finite elapsed still announces cycle elapsed in accessible bar label.
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Unknown win · — · Unavailable · 42% elapsed"); !ok {
		t.Fatal("unknown window with finite Elapsed must keep elapsed cycle in accessible bar label")
	}
	// Negative zero normalizes to +0.0 (never "-0.0%").
	if _, ok := tt.AccessByRole(ui.RoleText, "0%"); !ok {
		t.Fatal("negative zero remaining should render 0%")
	}
	if _, ok := tt.AccessByRole(ui.RoleMeter, "Neg zero · 0.0% · Left · 100% used"); !ok {
		t.Fatal("negative zero remaining should normalize to 0.0% in meter label")
	}
	// 10.25 uses round-half-to-even ("10.2%") consistently across row text and meter label.
	if _, ok := tt.AccessByRole(ui.RoleText, "10.2%"); !ok {
		t.Fatal("10.25 remaining should format as 10.2% to match meter label rounding")
	}
	if _, ok := tt.AccessByRole(ui.RoleMeter, "Tie win · 10.2% · Left · 89.8% used"); !ok {
		t.Fatal("10.25 remaining meter label mismatch")
	}
}

func TestDetailCardElapsedReferenceTickCroppedBarPixels(t *testing.T) {
	renderBarCrop := func(mode quotapool.DisplayMode, elapsed *float64, wantMeterLabel string) *image.RGBA {
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			quotapool.DetailCard(c, quotapool.Pool{
				ID:    "tick",
				Label: "Tick",
				Groups: []quotapool.Group{{
					ID: "g",
					Windows: []quotapool.Window{{
						ID:        "5h",
						Label:     "5-hour window",
						Remaining: 50,
						Elapsed:   elapsed,
					}},
				}},
			}, quotapool.DetailCardOptions{
				Width:        300,
				DisplayMode:  mode,
				ReduceMotion: true,
			})
		}, 320, 160)
		tt.SetLocale("en")
		tt.Frame()
		node, ok := tt.AccessByRole(ui.RoleMeter, wantMeterLabel)
		if !ok || node.Bounds.W <= 0 || node.Bounds.H <= 0 {
			t.Fatalf("missing meter %q: ok=%v bounds=%+v", wantMeterLabel, ok, node.Bounds)
		}
		bounds := node.Bounds
		img := tt.Image()
		rect := image.Rect(
			max(0, int(math.Floor(float64(bounds.X)))-2),
			max(0, int(math.Floor(float64(bounds.Y)))-2),
			min(img.Bounds().Dx(), int(math.Ceil(float64(bounds.X+bounds.W)))+2),
			min(img.Bounds().Dy(), int(math.Ceil(float64(bounds.Y+bounds.H)))+2),
		)
		crop := image.NewRGBA(image.Rect(0, 0, rect.Dx(), rect.Dy()))
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				crop.SetRGBA(x-rect.Min.X, y-rect.Min.Y, img.RGBAAt(x, y))
			}
		}
		return crop
	}

	e42 := 42.0
	e0 := 0.0
	e100 := 100.0
	eNaN := math.NaN()

	noTick := renderBarCrop(quotapool.DisplayUsed, nil, "5-hour window · 50.0% · used · 50% left")
	nanTick := renderBarCrop(quotapool.DisplayUsed, &eNaN, "5-hour window · 50.0% · used · 50% left")
	used42 := renderBarCrop(quotapool.DisplayUsed, &e42, "5-hour window · 50.0% · used · 50% left · 42% elapsed")
	rem42 := renderBarCrop(quotapool.DisplayRemaining, &e42, "5-hour window · 50.0% · Left · 50% used · 42% elapsed")
	tick0 := renderBarCrop(quotapool.DisplayUsed, &e0, "5-hour window · 50.0% · used · 50% left · 0% elapsed")
	tick100 := renderBarCrop(quotapool.DisplayUsed, &e100, "5-hour window · 50.0% · used · 50% left · 100% elapsed")

	if !imagesEqual(noTick, nanTick) {
		t.Fatal("NaN Elapsed should render identically to nil Elapsed (no reference tick)")
	}
	if imagesEqual(noTick, used42) {
		t.Fatal("finite Elapsed=42 must paint a visible reference tick on the bar track")
	}
	if imagesEqual(used42, rem42) {
		t.Fatal("at Remaining=50, switching DisplayUsed (tick 42%) to DisplayRemaining (tick 58%) must move the reference tick")
	}
	if imagesEqual(noTick, tick0) || imagesEqual(noTick, tick100) || imagesEqual(tick0, tick100) {
		t.Fatal("boundary Elapsed=0 and Elapsed=100 ticks must render visibly at opposite track ends")
	}
}

func TestRailStaleDisplayModeCallbackIgnoredAfterHostSwitchOrDismiss(t *testing.T) {
	var state quotapool.RailState
	pools := samplePools()
	calls := 0
	dismissAfterBuild := false

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Children(func() {
			quotapool.Rail(c, &state, pools, quotapool.RailOptions{
				ReduceMotion: true,
				OnDisplayModeChange: func(quotapool.DisplayMode) {
					calls++
				},
			})
			ui.Box(c).Grow(1).FillHeight()
		})
		if dismissAfterBuild {
			state.Dismiss()
		}
	}, 640, 480)
	tt.SetLocale("en")
	state.Open("agy")
	tt.Frame()

	tagBtn, ok := tt.AccessByRole(ui.RoleButton, "Showing used percentage; click to switch to remaining")
	if !ok {
		t.Fatal("missing display mode tag in rail popover")
	}
	dismissAfterBuild = true
	tt.ClickAt(tagBtn.Bounds.X+tagBtn.Bounds.W/2, tagBtn.Bounds.Y+tagBtn.Bounds.H/2)
	if calls != 0 {
		t.Fatalf("stale display mode callback fired %d times after host dismissed RailState", calls)
	}
}

func hoverButton(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	n, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("missing button %q to hover", label)
	}
	tt.Move(n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2)
}

func TestRailBrowseImmediatelyAndDebounceRefresh(t *testing.T) {
	var state quotapool.RailState
	var refreshes, changes []string
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Children(func() {
			quotapool.Rail(c, &state, samplePools(), quotapool.RailOptions{
				ReduceMotion: true,
				OnRefresh:    func(pool quotapool.Pool) { refreshes = append(refreshes, pool.ID) },
				OnOpenChange: func(id string, _ bool) { changes = append(changes, id) },
			})
			ui.Box(c).Grow(1).FillHeight()
		})
	}, 640, 480)
	tt.SetLocale("en")

	for _, label := range []string{"Antigravity", "Codex", "OpenCode"} {
		hoverButton(t, tt, label)
		tt.Advance(200 * time.Millisecond)
	}
	if state.OpenID != "" || len(refreshes) != 0 {
		t.Fatalf("closed rail opened or refreshed on hover: open=%q, refreshes=%v", state.OpenID, refreshes)
	}
	if err := tt.Click("Antigravity"); err != nil {
		t.Fatal(err)
	}
	for _, pool := range samplePools()[1:4] {
		hoverButton(t, tt, pool.Label)
		if _, ok := tt.AccessByRole(ui.RoleDialog, pool.Label); !ok || state.OpenID != pool.ID || !state.Pinned {
			t.Fatalf("hover over %q did not immediately switch: open=%q", pool.Label, state.OpenID)
		}
		tt.Advance(45 * time.Millisecond)
	}
	if !slices.Equal(changes, []string{"agy", "codex", "opencode", "kimi"}) || !slices.Equal(refreshes, []string{"agy"}) {
		t.Fatalf("cards should follow the sweep without refreshing each pool: changes=%v, refreshes=%v", changes, refreshes)
	}

	// Entering the card keeps the pending refresh for that pool.
	hoverButton(t, tt, "Codex")
	tt.Advance(45 * time.Millisecond)
	dialog, ok := tt.AccessByRole(ui.RoleDialog, "Codex")
	if !ok {
		t.Fatal("missing Codex detail card")
	}
	tt.Move(dialog.Bounds.X+20, dialog.Bounds.Y+20)
	tt.Advance(130 * time.Millisecond)
	if state.OpenID != "codex" || !slices.Equal(refreshes, []string{"agy", "codex"}) {
		t.Fatalf("only the settled card should refresh: open=%q, refreshes=%v", state.OpenID, refreshes)
	}
	sibling, _ := tt.AccessByRole(ui.RoleButton, "OpenCode")
	x, y := sibling.Bounds.X+sibling.Bounds.W/2, sibling.Bounds.Y+sibling.Bounds.H/2
	tt.Press(x, y)
	tt.Advance(210 * time.Millisecond)
	if state.OpenID != "codex" || len(refreshes) != 2 {
		t.Fatal("a held press must not turn into a hover switch before click release")
	}
	tt.Release(x, y)
	if state.OpenID != "opencode" || !slices.Equal(refreshes, []string{"agy", "codex", "opencode"}) {
		t.Fatalf("click did not switch and refresh immediately: open=%q, refreshes=%v", state.OpenID, refreshes)
	}

	hoverButton(t, tt, "Kimi")
	if err := tt.Click("Refresh quota"); err != nil {
		t.Fatal(err)
	}
	wantRefreshes := []string{"agy", "codex", "opencode", "kimi"}
	if !slices.Equal(refreshes, wantRefreshes) {
		t.Fatalf("manual refresh should fire immediately: refreshes=%v", refreshes)
	}
	tt.Advance(200 * time.Millisecond)
	if !slices.Equal(refreshes, wantRefreshes) {
		t.Fatalf("manual refresh should consume the pending request: refreshes=%v", refreshes)
	}

	hoverButton(t, tt, "Antigravity")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)
	if state.OpenID != "" || !slices.Equal(refreshes, wantRefreshes) {
		t.Fatalf("closing a freshly switched card should cancel its pending refresh: open=%q, refreshes=%v", state.OpenID, refreshes)
	}
}

func TestRailHiddenRouteCancelsRefreshAtDeadline(t *testing.T) {
	var state quotapool.RailState
	var refreshes []string
	pools := samplePools()
	hidden := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Hidden(hidden).Children(func() {
			quotapool.Rail(c, &state, pools, quotapool.RailOptions{
				ReduceMotion: true,
				OnRefresh:    func(pool quotapool.Pool) { refreshes = append(refreshes, pool.ID) },
			})
			ui.Box(c).Grow(1).FillHeight()
		})
	}, 640, 480)
	if err := tt.Click("Antigravity"); err != nil {
		t.Fatal(err)
	}
	hoverButton(t, tt, "Codex")
	if state.OpenID != "codex" {
		t.Fatalf("expected the Codex card to switch before refreshing: open=%q", state.OpenID)
	}
	tt.Advance(139 * time.Millisecond)
	hidden = true
	tt.Advance(time.Millisecond)
	tt.Advance(200 * time.Millisecond)
	if !slices.Equal(refreshes, []string{"agy"}) || state.OpenID != "" {
		t.Fatalf("hiding at the refresh deadline should retire the card and request: open=%q, refreshes=%v", state.OpenID, refreshes)
	}
}

func TestRailBrowseGapRefreshAndDelayedClose(t *testing.T) {
	var state quotapool.RailState
	refreshes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Children(func() {
			quotapool.Rail(c, &state, samplePools(), quotapool.RailOptions{
				ReduceMotion: true,
				OnRefresh:    func(quotapool.Pool) { refreshes++ },
			})
			ui.Box(c).Grow(1).FillHeight()
		})
	}, 220, 360)
	tt.SetLocale("en")
	if err := tt.Click("Antigravity"); err != nil {
		t.Fatal(err)
	}
	hoverButton(t, tt, "Codex")
	tt.Advance(200 * time.Millisecond)
	dialog, ok := tt.AccessByRole(ui.RoleDialog, "Codex")
	if !ok {
		t.Fatal("missing Codex detail card")
	}
	if r := dialog.Bounds; r.X < 11.5 || r.X+r.W > 208.5 || r.Y < 11.5 || r.Y+r.H > 348.5 {
		t.Fatalf("narrow-window card escaped viewport margins: %+v", r)
	}
	icon, _ := tt.AccessByRole(ui.RoleButton, "Codex")
	sibling, _ := tt.AccessByRole(ui.RoleButton, "OpenCode")
	tt.Move(icon.Bounds.X+icon.Bounds.W/2, (icon.Bounds.Y+icon.Bounds.H+sibling.Bounds.Y)/2)
	tt.Advance(320 * time.Millisecond)
	if state.OpenID != "codex" {
		t.Fatal("the gap between pool icons should still count as rail hover")
	}
	gapX := (icon.Bounds.X + icon.Bounds.W + dialog.Bounds.X) / 2
	tt.Move(gapX, icon.Bounds.Y+icon.Bounds.H/2)
	tt.Advance(60 * time.Millisecond)
	if state.OpenID != "codex" {
		t.Fatal("detail closed while crossing the gap")
	}
	if err := tt.Click("Refresh quota"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(320 * time.Millisecond)
	if state.OpenID != "codex" || refreshes != 3 {
		t.Fatalf("card didn't remain usable on entry: open=%q, refreshes=%d", state.OpenID, refreshes)
	}

	tt.Move(185, 330)
	tt.Advance(130 * time.Millisecond)
	if state.OpenID != "codex" {
		t.Fatal("card closed before the pointer leave grace period")
	}
	tt.Advance(30 * time.Millisecond)
	if state.OpenID != "" || state.Pinned {
		t.Fatal("card stayed open after leaving the rail and card")
	}
}

func TestRailPointerExitFades(t *testing.T) {
	var state quotapool.RailState
	background := ui.RGBA(12, 22, 26, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Background(background).Children(func() {
			quotapool.Rail(c, &state, samplePools(), quotapool.RailOptions{})
			ui.Box(c).Grow(1).FillHeight()
		})
	}, 540, 360)
	tt.SetLocale("en")
	canvas := tt.Image()
	if err := tt.Click("Codex"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	card, ok := tt.AccessByRole(ui.RoleDialog, "Codex")
	if !ok {
		t.Fatal("missing open Codex card")
	}
	x, y := int(card.Bounds.X+8), int(card.Bounds.Y+card.Bounds.H/2)
	open := tt.Image().RGBAAt(x, y)

	tt.Move(480, 300)
	tt.Advance(195 * time.Millisecond)
	if state.OpenID != "" {
		t.Fatalf("pointer exit should already be fading: open=%q", state.OpenID)
	}
	fading := tt.Image().RGBAAt(x, y)
	tt.Advance(100 * time.Millisecond)
	closed := tt.Image().RGBAAt(x, y)
	if blank := canvas.RGBAAt(x, y); closed != blank || fading == open || fading == closed {
		t.Fatalf("expected a fade toward the background: open=%v fading=%v closed=%v background=%v", open, fading, closed, blank)
	}
}

func TestRailKeyboardFocusHoldsCardAndEscapeRestoresTrigger(t *testing.T) {
	var state quotapool.RailState
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Children(func() {
			quotapool.Rail(c, &state, samplePools(), quotapool.RailOptions{
				ReduceMotion: true,
				OnRefresh:    func(quotapool.Pool) {},
			})
			ui.Box(c).Grow(1).FillHeight()
		})
	}, 640, 480)
	tt.SetLocale("en")
	tt.Move(450, 270)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Antigravity") {
		t.Fatal("Tab did not focus the first pool")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(350 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Refresh quota") {
		t.Fatal("Tab from the keyboard-opened card did not reach the refresh control")
	}
	hoverButton(t, tt, "Codex")
	tt.Advance(350 * time.Millisecond)
	tt.Move(450, 270)
	tt.Advance(350 * time.Millisecond)
	if state.OpenID != "agy" || !tt.Focused("Refresh quota") {
		t.Fatal("pointer activity displaced focus from the open card")
	}
	tt.Key(0, ui.KeyEscape)
	if state.OpenID != "" || !tt.Focused("Antigravity") {
		t.Fatalf("Escape did not close and restore trigger focus: open=%q", state.OpenID)
	}
}

func TestRailClickPinHoverToggleAndEscape(t *testing.T) {
	pools := samplePools()
	var state quotapool.RailState
	openOnHover := false
	variant := quotapool.VariantCornerBadge
	var lastID string
	var lastPinned bool

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Background(c.Theme().Background).Children(func() {
			quotapool.Rail(c, &state, pools, quotapool.RailOptions{
				Variant:     variant,
				AlignBottom: true,
				OpenOnHover: openOnHover,
				OnOpenChange: func(id string, pinned bool) {
					lastID, lastPinned = id, pinned
				},
			})
			ui.Box(c).Grow(1).FillHeight().Label("Workspace canvas")
		})
	}, 640, 480)
	defer state.Close()

	// Hover with OpenOnHover=false must NOT open the detail card.
	hoverButton(t, tt, "Codex")
	tt.Advance(400 * time.Millisecond)
	if state.OpenID != "" || tt.HasText("Weekly quota") {
		t.Fatalf("hover should not open detail card when OpenOnHover is false: open=%q", state.OpenID)
	}

	// Click always opens and pins the detail card.
	tt.Click("Codex")
	if state.OpenID != "codex" || !state.Pinned || lastID != "codex" || !lastPinned {
		t.Fatalf("click should open and pin Codex: state=%+v last=(%q,%v)", state, lastID, lastPinned)
	}
	if !tt.HasText("Weekly quota") || !tt.HasText("8%") {
		t.Fatal("opened detail card missing Codex window readings")
	}

	// Clicking another pool switches directly to it and keeps it pinned.
	tt.Click("OpenCode")
	if state.OpenID != "opencode" || !state.Pinned {
		t.Fatalf("clicking sibling pool should switch pinned card: state=%+v", state)
	}
	if !tt.HasText("Monthly quota") {
		t.Fatal("OpenCode 3-window detail card missing Monthly quota")
	}

	// Escape dismisses and returns focus to the trigger.
	tt.Key(0, ui.KeyEscape)
	if state.OpenID != "" || state.Pinned {
		t.Fatalf("Escape should dismiss detail card: state=%+v", state)
	}
	if !tt.Focused("OpenCode") {
		t.Fatal("Escape dismissal should return keyboard focus to the OpenCode pool trigger")
	}

	// Enable OpenOnHover: hover opens an unpinned preview after a dwell.
	openOnHover = true
	variant = quotapool.VariantSubmergedLogo
	hoverButton(t, tt, "Antigravity")
	tt.Advance(220 * time.Millisecond)
	if state.OpenID != "agy" || state.Pinned {
		t.Fatalf("hover with OpenOnHover=true should open unpinned card: state=%+v", state)
	}
	if !tt.HasText("Secondary bucket") {
		t.Fatal("Antigravity hover detail card missing Secondary bucket")
	}

	// The open preview also follows a sibling hover immediately.
	hoverButton(t, tt, "Codex")
	if state.OpenID != "codex" || state.Pinned {
		t.Fatalf("sibling hover should switch the preview immediately: state=%+v", state)
	}

	// Disabling OpenOnHover while an unpinned card is open closes it immediately.
	openOnHover = false
	tt.Frame()
	if state.OpenID != "" {
		t.Fatalf("disabling OpenOnHover should dismiss unpinned hover preview: open=%q", state.OpenID)
	}

	// Clicking the same pinned pool toggles it closed.
	tt.Click("Kimi")
	if state.OpenID != "kimi" || !state.Pinned {
		t.Fatalf("expected Kimi pinned, got %+v", state)
	}
	tt.Click("Kimi")
	if state.OpenID != "" || state.Pinned {
		t.Fatalf("clicking active pinned pool should toggle closed, got %+v", state)
	}
}

func TestRailEscapeAndClickCloseSuppressHoverReopen(t *testing.T) {
	pools := samplePools()
	var state quotapool.RailState
	defer state.Close()
	refreshCalls := 0

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Background(c.Theme().Background).Children(func() {
			quotapool.Rail(c, &state, pools, quotapool.RailOptions{
				AlignBottom: true,
				OpenOnHover: true,
				OnRefresh: func(p quotapool.Pool) {
					refreshCalls++
				},
			})
			ui.Box(c).Grow(1).FillHeight().Label("Workspace")
		})
	}, 640, 480)
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// 1. Hover-open Codex, keep pointer on Codex, press Escape -> must stay closed!
	hoverButton(t, tt, "Codex")
	tt.Advance(220 * time.Millisecond)
	if state.OpenID != "codex" || state.Pinned {
		t.Fatalf("expected hover-open Codex, got %+v", state)
	}
	beforeEscRefresh := refreshCalls
	tt.Key(0, ui.KeyEscape)
	tt.Advance(400 * time.Millisecond)
	if state.OpenID != "" || state.Pinned {
		t.Fatalf("Escape while pointer stays on Codex must keep card closed: state=%+v", state)
	}
	if refreshCalls != beforeEscRefresh {
		t.Fatalf("Escape should not re-trigger refresh while pointer stays on icon: before=%d after=%d", beforeEscRefresh, refreshCalls)
	}

	// Moving directly to sibling OpenCode still allows quick switch.
	hoverButton(t, tt, "OpenCode")
	tt.Advance(200 * time.Millisecond)
	if state.OpenID != "opencode" {
		t.Fatalf("moving to sibling after Escape should open sibling: state=%+v", state)
	}

	// 2. Pin Codex via click, click Codex again to close while pointer stays on Codex -> stays closed after 400ms!
	tt.Click("Codex")
	if state.OpenID != "codex" || !state.Pinned {
		t.Fatalf("expected pinned Codex, got %+v", state)
	}
	beforeToggleRefresh := refreshCalls
	tt.Click("Codex")
	tt.Advance(400 * time.Millisecond)
	if state.OpenID != "" || state.Pinned {
		t.Fatalf("clicking pinned Codex to close while pointer stays on icon must not reopen: state=%+v", state)
	}
	if refreshCalls != beforeToggleRefresh {
		t.Fatalf("toggle close must not re-open/refresh after hover delay: before=%d after=%d", beforeToggleRefresh, refreshCalls)
	}

	// Moving pointer away and back onto Codex re-enables hover opening.
	tt.Move(480, 240)
	tt.Frame()
	hoverButton(t, tt, "Codex")
	tt.Advance(220 * time.Millisecond)
	if state.OpenID != "codex" {
		t.Fatalf("re-entering Codex after leaving should allow hover open again: state=%+v", state)
	}
}

func TestRailEscapeClosesHoverPreviewWithVisibleTooltip(t *testing.T) {
	var state quotapool.RailState
	pools := samplePools()
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Children(func() {
			quotapool.Rail(c, &state, pools, quotapool.RailOptions{
				OpenOnHover:  true,
				ReduceMotion: true,
				OnRefresh:    func(quotapool.Pool) {},
			})
			ui.Box(c).Grow(1).FillHeight()
		})
	}, 640, 480)
	tt.SetLocale("en")
	hoverButton(t, tt, "Codex")
	tt.Advance(210 * time.Millisecond)
	if state.OpenID != "codex" || state.Pinned {
		t.Fatalf("expected the unfocused hover preview: open=%q pinned=%t", state.OpenID, state.Pinned)
	}
	hoverButton(t, tt, "Refresh quota")
	tt.Advance(700 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("expected the refresh tooltip to be visible before Escape")
	}
	tt.Key(0, ui.KeyEscape)
	if state.OpenID != "" || !tt.Focused("Codex") {
		t.Fatalf("first Escape should bypass the tooltip, close the preview and restore focus: open=%q", state.OpenID)
	}
}

func TestRailLifecycleDisabledAncestorUnmountAndStateSwap(t *testing.T) {
	pools := samplePools()
	var state1, state2 quotapool.RailState
	defer state1.Close()
	defer state2.Close()

	activeState := &state1
	mounted := true
	ancestorDisabled := false
	disableCodex := false
	refreshCalls := 0

	tt := ui.NewTester(func(c *ui.Context) {
		viewPools := make([]quotapool.Pool, len(pools))
		copy(viewPools, pools)
		if disableCodex {
			viewPools[1].Disabled = true
		}
		ui.Row(c).Fill().Disabled(ancestorDisabled).Background(c.Theme().Background).Children(func() {
			if mounted {
				quotapool.Rail(c, activeState, viewPools, quotapool.RailOptions{
					AlignBottom: true,
					OnRefresh: func(p quotapool.Pool) {
						refreshCalls++
					},
				})
			}
			ui.Box(c).Grow(1).FillHeight().Label("Canvas")
		})
	}, 640, 480)
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// Open Codex, then disable ancestor -> popover must close immediately and refresh button must not be clickable.
	tt.Click("Codex")
	if state1.OpenID != "codex" {
		t.Fatalf("expected Codex open, got %q", state1.OpenID)
	}
	ancestorDisabled = true
	tt.Frame()
	if state1.OpenID != "" {
		t.Fatalf("disabling ancestor must dismiss open popover: open=%q", state1.OpenID)
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Codex"); ok {
		t.Fatal("overlay dialog remained mounted after ancestor became disabled")
	}

	// Re-enable ancestor, open Codex, then disable Codex pool -> popover must close immediately.
	ancestorDisabled = false
	tt.Frame()
	tt.Click("Codex")
	if state1.OpenID != "codex" {
		t.Fatalf("expected Codex re-opened, got %q", state1.OpenID)
	}
	disableCodex = true
	tt.Frame()
	if state1.OpenID != "" {
		t.Fatalf("disabling active pool must dismiss open popover: open=%q", state1.OpenID)
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Codex"); ok {
		t.Fatal("overlay dialog remained mounted after active pool became disabled")
	}

	// Re-enable Codex, open it, unmount Rail -> mount.Bind must retire state so remounting does not resurrect old card.
	disableCodex = false
	tt.Frame()
	tt.Click("Codex")
	if state1.OpenID != "codex" {
		t.Fatalf("expected Codex open before unmount, got %q", state1.OpenID)
	}
	mounted = false
	tt.Frame()
	if state1.OpenID != "" {
		t.Fatalf("unmounting Rail must retire RailState via mount.Bind: open=%q", state1.OpenID)
	}
	mounted = true
	tt.Frame()
	if state1.OpenID != "" {
		t.Fatalf("remounting Rail must not resurrect old open card: open=%q", state1.OpenID)
	}

	// Open with state1, swap to state2 -> mount.Bind retires state1; pre-open state2 must NOT falsely trigger OnRefresh.
	tt.Click("Codex")
	if state1.OpenID != "codex" {
		t.Fatalf("expected state1 open before swap, got %q", state1.OpenID)
	}
	state2.Open("agy")
	beforeSwapRefresh := refreshCalls
	activeState = &state2
	tt.Frame()
	if state1.OpenID != "" {
		t.Fatalf("swapping RailState must close previous state1: open=%q", state1.OpenID)
	}
	if refreshCalls != beforeSwapRefresh {
		t.Fatalf("swapping in an already-open RailState must not fire OnRefresh: before=%d after=%d", beforeSwapRefresh, refreshCalls)
	}
}

func TestRailCallbacksCloseButtonAndProgrammaticOpen(t *testing.T) {
	pools := samplePools()
	var state quotapool.RailState
	defer state.Close()

	var events []string
	refreshCalls := 0

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Background(c.Theme().Background).Children(func() {
			quotapool.Rail(c, &state, pools, quotapool.RailOptions{
				AlignBottom: true,
				OnOpenChange: func(id string, pinned bool) {
					if id == "" {
						events = append(events, "close")
					} else {
						events = append(events, id)
					}
				},
				OnRefresh: func(p quotapool.Pool) {
					refreshCalls++
				},
			})
			ui.Box(c).Grow(1).FillHeight().Label("Canvas")
		})
	}, 640, 480)
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// Programmatic Open after mount must NOT trigger OnRefresh.
	state.Open("codex")
	tt.Move(480, 240)
	tt.Advance(350 * time.Millisecond)
	if refreshCalls != 0 {
		t.Fatalf("programmatic state.Open must not trigger OnRefresh, got %d", refreshCalls)
	}
	if state.OpenID != "codex" {
		t.Fatal("programmatic opening should remain pinned outside the rail")
	}

	// Clicking header X close button MUST notify OnOpenChange("", false).
	events = nil
	if err := tt.Click("Close quota details"); err != nil {
		t.Fatalf("click close button: %v", err)
	}
	tt.Frame()
	if state.OpenID != "" {
		t.Fatalf("expected closed after clicking X, got %q", state.OpenID)
	}
	if len(events) != 1 || events[0] != "close" {
		t.Fatalf("expected OnOpenChange close notification on X click, got %v", events)
	}
}

func TestRailShortViewportClampAndScrollOutDismiss(t *testing.T) {
	pools := makeTwelvePools()
	var state quotapool.RailState
	defer state.Close()

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Background(c.Theme().Background).Children(func() {
			quotapool.Rail(c, &state, pools, quotapool.RailOptions{
				Variant:     quotapool.VariantSubmergedLogo,
				AlignBottom: false,
			})
			ui.Box(c).Grow(1).FillHeight().Label("Workspace")
		})
	}, 180, 165)
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// Open the 2nd item (Codex) inside a tiny 180x165 viewport and verify dialog stays strictly inside bounds.
	codex, ok := tt.AccessByRole(ui.RoleButton, "Codex")
	if !ok {
		t.Fatal("missing Codex button")
	}
	tt.ClickAt(codex.Bounds.X+codex.Bounds.W/2, codex.Bounds.Y+codex.Bounds.H/2)
	for range 6 {
		tt.Advance(16 * time.Millisecond)
	}
	dlg, ok := tt.AccessByRole(ui.RoleDialog, "Codex")
	if !ok {
		t.Fatal("missing Codex dialog in short viewport")
	}
	if dlg.Bounds.X < 0 || dlg.Bounds.Y < 0 || dlg.Bounds.X+dlg.Bounds.W > 180.5 || dlg.Bounds.Y+dlg.Bounds.H > 165.5 {
		t.Fatalf("short-viewport detail card overflowed 180x165 window: dlg=%+v", dlg.Bounds)
	}

	// Scroll to the end of the 12-pool rail so Codex leaves the viewport -> detail card must close.
	state.Scroll.Y = state.Scroll.MaxY
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}
	if state.OpenID != "" {
		t.Fatalf("scrolling anchor out of view must dismiss detail card: open=%q scrollY=%v/%v", state.OpenID, state.Scroll.Y, state.Scroll.MaxY)
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Codex"); ok {
		t.Fatal("dialog stayed mounted after anchor scrolled out of view")
	}
}

func TestDuplicateAndFallbackIDsNeverCollideOrPanic(t *testing.T) {
	pools := []quotapool.Pool{
		{
			ID:      "",
			Label:   "Anonymous First",
			Icon:    brands.Gemini(),
			Primary: 70,
			Groups: []quotapool.Group{
				{ID: "", Title: "Anon Group", Windows: []quotapool.Window{
					{ID: "", Label: "Anon Win", Remaining: 70},
					{ID: "win-0-0", Label: "Explicit Win", Remaining: 40},
					{ID: "win-0-0", Label: "Dup Win", Remaining: 20},
				}},
				{ID: "group-0", Title: "Explicit Group", Windows: []quotapool.Window{
					{ID: "w1", Label: "G2 Win", Remaining: 55},
				}},
				{ID: "group-0", Title: "Dup Group", Windows: []quotapool.Window{
					{ID: "w1", Label: "G3 Win", Remaining: 35},
				}},
			},
		},
		{ID: "pool-0", Label: "Explicit PoolZero", Icon: brands.OpenAI(), Primary: 50},
		{ID: "pool-0", Label: "Duplicate PoolZero", Icon: brands.Kimi(), Primary: 30},
	}
	var state quotapool.RailState
	defer state.Close()

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Background(c.Theme().Background).Children(func() {
			quotapool.Rail(c, &state, pools, quotapool.RailOptions{})
			ui.Box(c).Grow(1).FillHeight()
		})
	}, 640, 480)
	tt.Frame()

	// Explicit state.Open("pool-0") must select pools[1] ("Explicit PoolZero"), not pools[0] (empty ID).
	state.Open("pool-0")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Explicit PoolZero"); !ok {
		t.Fatal("state.Open(\"pool-0\") should open explicit pool-0, not empty-ID item at index 0")
	}

	// Clicking pools[0] ("Anonymous First") opens its multi-group card without duplicate-key panics.
	if err := tt.Click("Anonymous First"); err != nil {
		t.Fatalf("click Anonymous First: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Explicit Win") || !tt.HasText("Dup Group") {
		t.Fatal("Anonymous First detail card missing expected colliding/duplicate group/window entries")
	}

	// Clicking duplicate pools[2] opens it independently without colliding with pools[1].
	if err := tt.Click("Duplicate PoolZero"); err != nil {
		t.Fatalf("click Duplicate PoolZero: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Duplicate PoolZero"); !ok {
		t.Fatal("clicking duplicate explicit ID pool should open its own detail card")
	}
}

func TestRailSwitchPoolResetsCardScrollPosition(t *testing.T) {
	makeTallPool := func(id, label, prefix string) quotapool.Pool {
		wins := make([]quotapool.Window, 0, 8)
		for i := range 8 {
			wins = append(wins, quotapool.Window{
				ID:        id + "-" + string(rune('0'+i)),
				Label:     prefix + " Window " + string(rune('1'+i)),
				Remaining: float64(80 - i*7),
			})
		}
		return quotapool.Pool{
			ID:      id,
			Label:   label,
			Icon:    brands.OpenAI(),
			Primary: 70,
			Groups:  []quotapool.Group{{ID: id + "-g", Windows: wins}},
		}
	}
	pools := []quotapool.Pool{
		makeTallPool("pool-a", "Pool A", "Alpha"),
		makeTallPool("pool-b", "Pool B", "Beta"),
	}
	var state quotapool.RailState
	defer state.Close()

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Background(c.Theme().Background).Children(func() {
			quotapool.Rail(c, &state, pools, quotapool.RailOptions{
				CardMaxHeight: 200,
			})
			ui.Box(c).Grow(1).FillHeight()
		})
	}, 520, 320)
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// Open Pool A and record its first row Y, then scroll down inside Pool A's card.
	tt.Click("Pool A")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}
	aFirst, ok := tt.AccessByRole(ui.RoleText, "Alpha Window 1")
	if !ok {
		t.Fatal("missing Alpha Window 1")
	}
	dlgA, _ := tt.AccessByRole(ui.RoleDialog, "Pool A")
	aInitialOffset := aFirst.Bounds.Y - dlgA.Bounds.Y
	x, y := dlgA.Bounds.X+dlgA.Bounds.W/2, dlgA.Bounds.Y+dlgA.Bounds.H/2
	tt.Move(x, y)
	tt.Wheel(x, y, 0, 240)
	tt.Advance(350 * time.Millisecond)
	if state.OpenID != "pool-a" {
		t.Fatal("the card closed while scrolling inside it")
	}
	aScrolled, _ := tt.AccessByRole(ui.RoleText, "Alpha Window 1")
	if aScrolled.Bounds.Y-dlgA.Bounds.Y >= aInitialOffset-10 {
		t.Fatalf("expected Pool A card to scroll down: initialOffset=%v afterWheelOffset=%v", aInitialOffset, aScrolled.Bounds.Y-dlgA.Bounds.Y)
	}

	// Switch to Pool B -> Pool B must start fresh at scroll Y=0 (first row at top of Pool B's dialog, not scrolled out).
	hoverButton(t, tt, "Pool B")
	tt.Advance(220 * time.Millisecond)
	dlgB, ok := tt.AccessByRole(ui.RoleDialog, "Pool B")
	if !ok {
		t.Fatal("missing Pool B dialog")
	}
	bFirst, ok := tt.AccessByRole(ui.RoleText, "Beta Window 1")
	if !ok {
		t.Fatal("missing Beta Window 1")
	}
	bOffset := bFirst.Bounds.Y - dlgB.Bounds.Y
	if bFirst.Offscreen || math.Abs(float64(bOffset-aInitialOffset)) > 4 {
		t.Fatalf("Pool B inherited Pool A's scrolled offset: aInitialOffset=%v bOffset=%v offscreen=%v", aInitialOffset, bOffset, bFirst.Offscreen)
	}
}

func TestRailAlignBottomStartsAtEndAndFollowsUntilUserScrollsUp(t *testing.T) {
	pools := makeTwelvePools()
	var state quotapool.RailState
	defer state.Close()

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(52, 165).Background(c.Theme().Background).Children(func() {
			quotapool.Rail(c, &state, pools, quotapool.RailOptions{
				Variant:     quotapool.VariantSubmergedLogo,
				AlignBottom: true,
			})
		})
	}, 260, 180)
	tt.SetLocale("en")
	for range 6 {
		tt.Advance(16 * time.Millisecond)
	}

	if state.Scroll.MaxY <= 0 {
		t.Fatalf("expected overflow for 12 pools in 165 DIP rail, got MaxY=%v", state.Scroll.MaxY)
	}
	if math.Abs(float64(state.Scroll.Y-state.Scroll.MaxY)) > 2 {
		t.Fatalf("AlignBottom overflowing rail should start scrolled to bottom: Y=%v MaxY=%v", state.Scroll.Y, state.Scroll.MaxY)
	}
	volc, ok := tt.AccessByRole(ui.RoleButton, "Volcengine")
	if !ok || volc.Offscreen {
		t.Fatalf("bottommost pool Volcengine should be visible at initial bottom scroll: ok=%v node=%+v", ok, volc)
	}

	// Adding a 13th pool while at bottom keeps rail anchored to the new bottom.
	prevMaxY := state.Scroll.MaxY
	pools = append(pools, quotapool.Pool{ID: "p-m", Label: "Extra 13", Icon: brands.Gemini(), Primary: 55})
	tt.Frame()
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}
	if state.Scroll.MaxY <= prevMaxY {
		t.Fatalf("expected MaxY to grow after appending 13th pool: prev=%v now=%v", prevMaxY, state.Scroll.MaxY)
	}
	if math.Abs(float64(state.Scroll.Y-state.Scroll.MaxY)) > 2 {
		t.Fatalf("AlignBottom should follow bottom on append when already at bottom: Y=%v MaxY=%v", state.Scroll.Y, state.Scroll.MaxY)
	}

	// User scrolls up -> reading position must be preserved when another pool is appended.
	tt.Wheel(26, 80, 0, -180)
	tt.Advance(600 * time.Millisecond)
	if state.Scroll.Y >= state.Scroll.MaxY-20 {
		t.Fatalf("wheel up should move scroll away from bottom: Y=%v MaxY=%v", state.Scroll.Y, state.Scroll.MaxY)
	}
	savedY := state.Scroll.Y
	pools = append(pools, quotapool.Pool{ID: "p-n", Label: "Extra 14", Icon: brands.OpenAI(), Primary: 45})
	tt.Frame()
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}
	if math.Abs(float64(state.Scroll.Y-savedY)) > 2 {
		t.Fatalf("AlignBottom should preserve user scroll position after scrolling up: savedY=%v nowY=%v MaxY=%v", savedY, state.Scroll.Y, state.Scroll.MaxY)
	}
}

func TestRailScrollsManyPoolsAndThemesRenderCleanly(t *testing.T) {
	pools := make([]quotapool.Pool, 0, 14)
	icons := []*ui.SVG{brands.Gemini(), brands.OpenAI(), brands.Claude(), brands.Kimi(), brands.OpenCode(), brands.Qwen()}
	for i := range 14 {
		pools = append(pools, quotapool.Pool{
			ID:           "p-" + string(rune('a'+i)),
			Label:        "Provider " + string(rune('A'+i)),
			Icon:         icons[i%len(icons)],
			Primary:      float64((i * 17) % 101),
			HasSecondary: i%2 == 0,
			Secondary:    float64((i * 29) % 101),
		})
	}

	for _, dark := range []bool{false, true} {
		var state quotapool.RailState
		tt := ui.NewTester(func(c *ui.Context) {
			if dark {
				c.SetTheme(theme.Theme(true))
			} else {
				c.SetTheme(theme.Theme(false))
			}
			ui.Box(c).Size(52, 240).Background(c.Theme().Background).Children(func() {
				quotapool.Rail(c, &state, pools, quotapool.RailOptions{
					Variant:     quotapool.VariantSubmergedLogo,
					AlignBottom: true,
				})
			})
		}, 400, 320)
		for range 5 {
			tt.Advance(16 * time.Millisecond)
		}
		if state.Scroll.MaxY <= 0 {
			t.Fatalf("dark=%v: expected 14 pools inside 240 DIP height to overflow and scroll (MaxY=%v)", dark, state.Scroll.MaxY)
		}
		if strings.TrimSpace(state.OpenID) != "" {
			t.Fatalf("unexpected open state: %q", state.OpenID)
		}
		// Real wheel scroll upward reveals earlier items and settles with zero idle frames.
		beforeY := state.Scroll.Y
		tt.Wheel(26, 120, 0, -200)
		for range 4 {
			tt.Advance(16 * time.Millisecond)
		}
		if state.Scroll.Y >= beforeY {
			t.Fatalf("dark=%v: expected wheel input to scroll rail upward: before=%v after=%v", dark, beforeY, state.Scroll.Y)
		}
		tt.Advance(1 * time.Second)
		if tt.FramePending() {
			t.Fatalf("dark=%v: idle quota rail should not schedule continuous frames", dark)
		}
		state.Close()
	}
}

func TestRailAlignBottomAnchorsPoolsToLowerEdge(t *testing.T) {
	pools := samplePools()[:3]
	var state quotapool.RailState
	defer state.Close()

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(52, 480).Background(c.Theme().Background).Children(func() {
			quotapool.Rail(c, &state, pools, quotapool.RailOptions{
				Variant:     quotapool.VariantCornerBadge,
				AlignBottom: true,
			})
		})
	}, 400, 480)
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	rail, ok := tt.AccessByRole(ui.RoleGroup, "Subscription quota pools")
	if !ok {
		t.Fatal("missing quota rail group")
	}
	lastBtn, ok := tt.AccessByRole(ui.RoleButton, "OpenCode")
	if !ok {
		t.Fatal("missing bottommost pool button")
	}
	gapToBottom := (rail.Bounds.Y + rail.Bounds.H) - (lastBtn.Bounds.Y + lastBtn.Bounds.H)
	if gapToBottom < 6 || gapToBottom > 14 {
		t.Fatalf("expected AlignBottom to anchor pools near rail bottom (gap ~10 DIP): rail=%+v lastBtn=%+v gap=%v",
			rail.Bounds, lastBtn.Bounds, gapToBottom)
	}
	if tt.FramePending() {
		t.Fatal("AlignBottom rail should settle with zero idle frames")
	}
}

func TestRailClickDismissAndReHoverNeverLocks(t *testing.T) {
	pools := samplePools()
	var state quotapool.RailState
	defer state.Close()
	refreshCalls := 0
	var lastRefreshID string
	refreshingID := ""

	tt := ui.NewTester(func(c *ui.Context) {
		viewPools := make([]quotapool.Pool, len(pools))
		copy(viewPools, pools)
		for i := range viewPools {
			if viewPools[i].ID == refreshingID {
				viewPools[i].Refreshing = true
			}
		}
		ui.Row(c).Fill().Background(c.Theme().Background).Children(func() {
			quotapool.Rail(c, &state, viewPools, quotapool.RailOptions{
				Variant:     quotapool.VariantCornerBadge,
				AlignBottom: true,
				OnRefresh: func(p quotapool.Pool) {
					refreshCalls++
					lastRefreshID = p.ID
					refreshingID = p.ID
				},
			})
			ui.Box(c).Grow(1).FillHeight().Label("Workspace canvas")
		})
	}, 640, 480)
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// Step 1: Click Codex -> opens and immediately triggers refresh.
	codex, ok := tt.AccessByRole(ui.RoleButton, "Codex")
	if !ok {
		t.Fatal("missing Codex button")
	}
	tt.ClickAt(codex.Bounds.X+codex.Bounds.W/2, codex.Bounds.Y+codex.Bounds.H/2)
	tt.Advance(16 * time.Millisecond)
	if state.OpenID != "codex" || refreshCalls != 1 || lastRefreshID != "codex" {
		t.Fatalf("click should open Codex and fire OnRefresh once: open=%q calls=%d last=%q", state.OpenID, refreshCalls, lastRefreshID)
	}
	if !tt.HasText("Refreshing…") {
		t.Fatal("opened card should display Refreshing indicator while pool.Refreshing is true")
	}
	// Clear refreshing state and verify card settles.
	refreshingID = ""
	for range 30 {
		tt.Advance(16 * time.Millisecond)
	}

	// Step 2: Move outside and click canvas to dismiss.
	tt.Move(480, 240)
	tt.Advance(16 * time.Millisecond)
	tt.ClickAt(480, 240)
	if state.OpenID != "" || state.Pinned {
		t.Fatalf("outside click should dismiss without waiting for the leave timer: state=%+v", state)
	}
	for range 40 {
		tt.Advance(16 * time.Millisecond)
	}
	codexRest, _ := tt.AccessByRole(ui.RoleButton, "Codex")
	if math.Abs(float64(codexRest.Bounds.W-quotapool.DefaultSize)) > 0.5 {
		t.Fatalf("Codex should return to resting 36 DIP size after outside dismiss, got %+v", codexRest.Bounds)
	}

	// Step 3: Hover Codex again -> magnifies cleanly -> move away -> returns cleanly to 36 DIP (no lockup!).
	tt.Move(codexRest.Bounds.X+codexRest.Bounds.W/2, codexRest.Bounds.Y+codexRest.Bounds.H/2)
	for range 20 {
		tt.Advance(16 * time.Millisecond)
	}
	codexHovered, _ := tt.AccessByRole(ui.RoleButton, "Codex")
	if codexHovered.Bounds.W <= quotapool.DefaultSize+2 {
		t.Fatalf("expected Codex to magnify on hover after dismiss, got %+v", codexHovered.Bounds)
	}
	tt.Move(480, 240)
	for range 45 {
		tt.Advance(16 * time.Millisecond)
	}
	codexAfterLeave, _ := tt.AccessByRole(ui.RoleButton, "Codex")
	if math.Abs(float64(codexAfterLeave.Bounds.W-quotapool.DefaultSize)) > 0.5 {
		t.Fatalf("Codex locked magnified after leaving hover: got %+v", codexAfterLeave.Bounds)
	}
	if tt.FramePending() {
		t.Fatal("rail should settle with zero idle frames after leaving hover")
	}

	// Step 4: Click Codex again, dismiss via X close button, move away -> must NOT stay stuck zoomed!
	tt.ClickAt(codexAfterLeave.Bounds.X+codexAfterLeave.Bounds.W/2, codexAfterLeave.Bounds.Y+codexAfterLeave.Bounds.H/2)
	for range 15 {
		tt.Advance(16 * time.Millisecond)
	}
	if state.OpenID != "codex" || refreshCalls != 2 {
		t.Fatalf("re-clicking Codex after dismiss should re-open and refresh again: open=%q calls=%d", state.OpenID, refreshCalls)
	}
	refreshingID = ""
	if err := tt.Click("Close quota details"); err != nil {
		t.Fatalf("click X close button: %v", err)
	}
	tt.Move(480, 240)
	for range 45 {
		tt.Advance(16 * time.Millisecond)
	}
	codexAfterX, _ := tt.AccessByRole(ui.RoleButton, "Codex")
	if math.Abs(float64(codexAfterX.Bounds.W-quotapool.DefaultSize)) > 0.5 {
		t.Fatalf("Codex stayed stuck zoomed after X close: got %+v", codexAfterX.Bounds)
	}
	if tt.FramePending() {
		t.Fatal("rail should settle with zero idle frames after X close")
	}
}

func TestRailPopoverTracksClickedPoolInTallTwelvePoolRail(t *testing.T) {
	pools := makeTwelvePools()
	var state quotapool.RailState
	defer state.Close()

	// Tall 720 DIP window where all 12 pools fit without scrolling (MaxY == 0).
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Background(c.Theme().Background).Children(func() {
			quotapool.Rail(c, &state, pools, quotapool.RailOptions{
				Variant:     quotapool.VariantSubmergedLogo,
				AlignBottom: true,
			})
			ui.Box(c).Grow(1).FillHeight().Label("Workspace")
		})
	}, 640, 720)
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// 1. Click bottommost pool (Volcengine) -> popover bottom aligns near bottom.
	volc, ok := tt.AccessByRole(ui.RoleButton, "Volcengine")
	if !ok {
		t.Fatal("missing Volcengine button")
	}
	tt.ClickAt(volc.Bounds.X+volc.Bounds.W/2, volc.Bounds.Y+volc.Bounds.H/2)
	for range 10 {
		tt.Advance(16 * time.Millisecond)
	}
	dlgVolc, ok := tt.AccessByRole(ui.RoleDialog, "Volcengine")
	if !ok {
		t.Fatal("missing Volcengine dialog")
	}
	volcBottomDiff := math.Abs(float64((dlgVolc.Bounds.Y + dlgVolc.Bounds.H) - (volc.Bounds.Y + volc.Bounds.H)))
	if volcBottomDiff > 24 {
		t.Fatalf("Volcengine popover should align near bottom trigger: trigger=%+v dlg=%+v", volc.Bounds, dlgVolc.Bounds)
	}

	// 2. Switch to topmost pool (Antigravity), then 2nd pool (Codex) ->
	// popover must stay right beside Codex at the top, never stuck at rail bottom.
	agy, _ := tt.AccessByRole(ui.RoleButton, "Antigravity")
	tt.ClickAt(agy.Bounds.X+agy.Bounds.W/2, agy.Bounds.Y+agy.Bounds.H/2)
	for range 8 {
		tt.Advance(16 * time.Millisecond)
	}
	codex, ok := tt.AccessByRole(ui.RoleButton, "Codex")
	if !ok {
		t.Fatal("missing Codex button")
	}
	tt.ClickAt(codex.Bounds.X+codex.Bounds.W/2, codex.Bounds.Y+codex.Bounds.H/2)
	for range 12 {
		tt.Advance(16 * time.Millisecond)
	}
	dlgCodex, ok := tt.AccessByRole(ui.RoleDialog, "Codex")
	if !ok {
		t.Fatal("missing Codex dialog")
	}
	if math.Abs(float64(dlgCodex.Bounds.Y-codex.Bounds.Y)) > 36 {
		t.Fatalf("Codex popover drifted away from 2nd icon: codex=%+v dlg=%+v", codex.Bounds, dlgCodex.Bounds)
	}
}

func TestIndicatorDefaultVariantAndHidePercentOption(t *testing.T) {
	// Zero-value Variant defaults to VariantSubmergedLogo (no center numeral).
	ttDefault := ui.NewTester(func(c *ui.Context) {
		quotapool.Indicator(c, quotapool.Pool{
			ID: "agy", Label: "Antigravity", Icon: brands.Gemini(), Primary: 75,
		}, quotapool.IndicatorOptions{Size: 36})
	}, 120, 120)
	if ttDefault.HasText("75%") {
		t.Fatal("default Variant should be VariantSubmergedLogo without center percentage")
	}

	// VariantCornerBadge with HidePercent: true suppresses the center percentage.
	ttHidden := ui.NewTester(func(c *ui.Context) {
		quotapool.Indicator(c, quotapool.Pool{
			ID: "codex", Label: "Codex", Icon: brands.OpenAI(), Primary: 75,
		}, quotapool.IndicatorOptions{
			Variant:     quotapool.VariantCornerBadge,
			HidePercent: true,
			Size:        36,
		})
	}, 120, 120)
	if ttHidden.HasText("75%") {
		t.Fatal("VariantCornerBadge with HidePercent=true should omit center percentage")
	}
}

func TestIndicatorDisabledAccessibleAndBlocksInteraction(t *testing.T) {
	t.Run("non-interactive-meter", func(t *testing.T) {
		tt := ui.NewTester(func(c *ui.Context) {
			quotapool.Indicator(c, quotapool.Pool{
				ID: "claude", Label: "Claude", Primary: 64,
			}, quotapool.IndicatorOptions{Size: 36, Disabled: true, ReduceMotion: true})
		}, 120, 120)
		tt.Frame()
		meter, ok := tt.AccessByRole(ui.RoleMeter, "Claude")
		if !ok {
			t.Fatal("missing non-interactive RoleMeter node")
		}
		if !meter.Disabled {
			t.Fatal("expected non-interactive RoleMeter to expose Disabled=true")
		}
	})

	t.Run("interactive-blocks-pointer-and-keyboard", func(t *testing.T) {
		clicks := 0
		tt := ui.NewTester(func(c *ui.Context) {
			quotapool.Indicator(c, quotapool.Pool{
				ID: "codex", Label: "Codex", Primary: 52,
			}, quotapool.IndicatorOptions{
				Size:         36,
				Interactive:  true,
				Disabled:     true,
				ReduceMotion: true,
				OnClick:      func() { clicks++ },
			})
		}, 120, 120)
		tt.Frame()
		btn, ok := tt.AccessByRole(ui.RoleButton, "Codex")
		if !ok {
			t.Fatal("missing interactive RoleButton node")
		}
		if !btn.Disabled {
			t.Fatal("expected interactive RoleButton to expose Disabled=true")
		}
		tt.ClickAt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		if clicks != 0 {
			t.Fatalf("disabled interactive Indicator invoked OnClick %d times", clicks)
		}
	})
}
