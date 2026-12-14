package quotapool_test

import (
	"image"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/quotapool"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func staticPool(p quotapool.Pool) func() quotapool.Pool {
	return func() quotapool.Pool { return p }
}

func staticDisplayMode(m quotapool.DisplayMode) func() quotapool.DisplayMode {
	return func() quotapool.DisplayMode { return m }
}

func samplePools() []quotapool.Pool {
	elapsedShort := 42.0
	elapsedWeek := 64.0
	elapsedMonth := 71.0
	return []quotapool.Pool{
		{
			ID:           "aurora",
			Label:        "Aurora",
			Account:      "Ultra",
			Updated:      "1m ago",
			Icon:         icons.Sun(),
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
					Subtitle: "Opal · Beacon",
					Windows: []quotapool.Window{
						{ID: "opal-5h", Label: "5-hour window", Remaining: 18, Elapsed: &elapsedShort, Detail: "42% elapsed", Meta: "Resets in 2h 54m"},
					},
				},
			},
		},
		{
			ID:           "beacon",
			Label:        "Beacon",
			Account:      "Plus",
			Updated:      "Just now",
			Icon:         icons.Globe(),
			Primary:      8,
			HasSecondary: true,
			Secondary:    22,
			Groups: []quotapool.Group{
				{
					ID: "beacon-main",
					Windows: []quotapool.Window{
						{ID: "5h", Label: "5-hour window", Remaining: 8, Elapsed: &elapsedShort, Detail: "42% elapsed", Meta: "Resets in 48m"},
						{ID: "7d", Label: "Weekly quota", Remaining: 22, Elapsed: &elapsedWeek, Detail: "64% elapsed", Meta: "Resets Thu"},
					},
				},
			},
		},
		{
			ID:           "canyon",
			Label:        "Canyon",
			Account:      "Pro",
			Icon:         icons.Layers(),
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
			ID:      "delta",
			Label:   "Delta",
			Icon:    icons.Star(),
			Primary: 68,
		},
		{
			ID:             "offline",
			Label:          "Estuary",
			Icon:           icons.Flower(),
			PrimaryUnknown: true,
			HasSecondary:   true,
			Secondary:      0,
		},
	}
}

func makeTwelvePools() []quotapool.Pool {
	pools := make([]quotapool.Pool, 0, 12)
	brandIcons := []*ui.SVG{icons.Sun(), icons.Globe(), icons.Layers(), icons.Star(), icons.Flower(), icons.Moon()}
	names := []string{
		"Aurora", "Beacon", "Canyon", "Delta", "Estuary", "Fjord",
		"Beacon Work", "Aurora Team", "Delta Backup", "Estuary Studio", "Canyon Lab", "Summit",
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
			tt := testkit.New(t, func() {
				quotapool.Indicator(staticPool(quotapool.Pool{
					ID:           "beacon",
					Label:        "Beacon",
					Icon:         icons.Globe(),
					Primary:      72,
					HasSecondary: true,
					Secondary:    55,
				}), quotapool.IndicatorOptions{
					Variant: variant,
					Size:    tc.in,
				})
			}, testkit.WithSize(160, 160), testkit.WithoutTheme())
			node, ok := tt.AccessByRole(ui.RoleMeter, "Beacon")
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
	ttSpecial := testkit.New(t, func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			quotapool.Indicator(staticPool(quotapool.Pool{
				ID: "full", Label: "Full", Icon: icons.Star(), Primary: 100,
			}), quotapool.IndicatorOptions{Variant: quotapool.VariantCornerBadge, Size: 36})
			quotapool.Indicator(staticPool(quotapool.Pool{
				ID: "empty", Label: "Empty", Icon: icons.Globe(), Primary: 0,
			}), quotapool.IndicatorOptions{Variant: quotapool.VariantCornerBadge, Size: 36})
			quotapool.Indicator(staticPool(quotapool.Pool{
				ID: "nan", Label: "NaNPool", Icon: icons.Flower(), Primary: math.NaN(),
			}), quotapool.IndicatorOptions{Variant: quotapool.VariantCornerBadge, Size: 36})
			quotapool.Indicator(staticPool(quotapool.Pool{
				ID: "posinf", Label: "PosInfPool", Icon: icons.Flower(), Primary: math.Inf(1),
			}), quotapool.IndicatorOptions{Variant: quotapool.VariantCornerBadge, Size: 36})
			quotapool.Indicator(staticPool(quotapool.Pool{
				ID: "neginf", Label: "NegInfPool", Icon: icons.Flower(), Primary: math.Inf(-1),
			}), quotapool.IndicatorOptions{Variant: quotapool.VariantCornerBadge, Size: 36})
			quotapool.Indicator(staticPool(quotapool.Pool{
				ID: "sub", Label: "Aurora", Badge: "Opal", Icon: icons.Sun(), Primary: 35,
			}), quotapool.IndicatorOptions{Variant: quotapool.VariantSubmergedLogo, Size: 36})
		})
	}, testkit.WithSize(360, 80), testkit.WithoutTheme())

	if !ttSpecial.HasText("100") || !ttSpecial.HasText("0%") || !ttSpecial.HasText("—") {
		t.Fatalf("expected 100, 0%%, and em-dash for full/depleted/non-finite indicators")
	}
	for _, label := range []string{"NaNPool", "PosInfPool", "NegInfPool"} {
		if _, ok := ttSpecial.AccessByRole(ui.RoleGroup, label); !ok {
			t.Fatalf("non-finite %s (without PrimaryUnknown) should expose RoleGroup", label)
		}
	}
	if _, ok := ttSpecial.AccessByRole(ui.RoleMeter, "Aurora · Op"); !ok {
		t.Fatalf("badge should truncate to 2 runes in accessible label")
	}
	if !ttSpecial.HasText("Op") {
		t.Fatalf("expected visible 2-character badge pill")
	}
}

func TestDefaultDangerThresholdMatchesExplicitTenPercent(t *testing.T) {
	renderIndicator := func(primary, secondary, dangerAt float64) *image.RGBA {
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(theme.Theme(true))
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Background)).Children(func() {
				quotapool.Indicator(staticPool(quotapool.Pool{
					ID:           "beacon",
					Label:        "Beacon",
					Icon:         icons.Globe(),
					Primary:      primary,
					HasSecondary: true,
					Secondary:    secondary,
					DangerAt:     dangerAt,
				}), quotapool.IndicatorOptions{
					Variant: quotapool.VariantSubmergedLogo,
					Size:    48,
				})
			})
		}, testkit.WithSize(96, 96), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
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
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(theme.Theme(true))
			quotapool.DetailCard(staticPool(quotapool.Pool{
				ID:    "beacon",
				Label: "Beacon",
				Groups: []quotapool.Group{{
					ID: "g",
					Windows: []quotapool.Window{{
						ID: "w", Label: "5-hour window", Remaining: rem, DangerAt: dangerAt,
					}},
				}},
			}), quotapool.DetailCardOptions{Width: 280})
		}, testkit.WithSize(300, 140), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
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

	tt := testkit.New(t, func() {
		quotapool.DetailCard(staticPool(pools[0]), quotapool.DetailCardOptions{
			Width:     320,
			ShowClose: true,
			OnClose:   func() {},
			RenderFooter: func(p ui.Reader[quotapool.Pool]) {
				ui.Button(func() string { return "Refresh " + p.Get().Label }).OnClick(func() { footerClicked = true })
			},
		})
	}, testkit.WithSize(420, 520), testkit.WithoutTheme())

	for _, want := range []string{"Aurora", "Primary pool", "Secondary bucket", "Opal · Beacon", "5-hour window", "7-day cycle", "26%", "38%", "82%"} {
		if !tt.HasText(want) {
			t.Fatalf("detail card missing expected text %q", want)
		}
	}
	tt.Click("Refresh Aurora")
	if !footerClicked {
		t.Fatal("footer action callback did not fire")
	}

	// Fallback when Groups is omitted: builds default primary + secondary rows in default DisplayUsed mode.
	ttFallback := testkit.New(t, func() {
		quotapool.DetailCard(staticPool(quotapool.Pool{
			ID:           "plain",
			Label:        "Plain",
			Primary:      64,
			HasSecondary: true,
			Secondary:    31,
		}), quotapool.DetailCardOptions{})
	}, testkit.WithSize(400, 300), testkit.WithoutTheme())
	if !ttFallback.HasText("36%") || !ttFallback.HasText("69%") {
		t.Fatal("fallback detail card should render primary and secondary rows in default used mode")
	}
}

func TestDetailCardNarrowWidthAccessibilityAndReduceMotion(t *testing.T) {
	elapsed := 42.0
	remaining := ui.NewSignal(8.0)
	refreshing := ui.NewSignal(true)

	tt := testkit.New(t, func() {
		theme.WithReducedMotion(ui.NewSignal(true), func() {
			quotapool.DetailCard(func() quotapool.Pool {
				return quotapool.Pool{
					ID:         "beacon",
					Label:      "Beacon",
					Refreshing: refreshing.Get(),
					Groups: []quotapool.Group{{
						ID: "g",
						Windows: []quotapool.Window{{
							ID:        "5h",
							Label:     "Extremely long enterprise subscription rolling capacity window name",
							Remaining: remaining.Get(),
							Elapsed:   &elapsed,
							Detail:    "Burst pool",
							Meta:      "Resets in 48m",
						}},
					}},
				}
			}, quotapool.DetailCardOptions{
				Width: 200,
			})
		})
	}, testkit.WithSize(240, 180), testkit.WithoutTheme())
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

	// Screen-reader semantics: CapacityBar distinguishes 92.0% used, 8% left and 42% elapsed.
	wantLabel := "Extremely long enterprise subscription rolling capacity window name · 92.0% · used · 8% left · 42% elapsed"
	barNode, ok := tt.AccessByRole(ui.RoleMeter, wantLabel)
	if !ok {
		t.Fatalf("missing unambiguous accessible meter label %q", wantLabel)
	}
	if barNode.Now != 92 {
		t.Fatalf("expected meter Now=92 (consumed), got %v", barNode.Now)
	}

	// Component-level ReduceMotion covers CapacityBar too: clearing Refreshing and changing value leaves zero pending frames.
	refreshing.Set(false)
	remaining.Set(65)
	tt.Frame()
	if pending(tt) {
		t.Fatal("DetailCardOptions.ReduceMotion should settle CapacityBar immediately with zero pending frames")
	}
}

func TestDetailCardDisplayModeUsedAndRemainingToggle(t *testing.T) {
	elapsed := 42.0
	mode := ui.NewSignal(quotapool.DisplayUsed)
	var changes []quotapool.DisplayMode

	pool := quotapool.Pool{
		ID:      "beacon",
		Label:   "Beacon",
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

	tt := testkit.New(t, func() {
		quotapool.DetailCard(staticPool(pool), quotapool.DetailCardOptions{
			Width:       320,
			DisplayMode: mode.Get,
			OnDisplayModeChange: func(next quotapool.DisplayMode) {
				changes = append(changes, next)
				mode.Set(next)
			},
		})
	}, testkit.WithSize(360, 220), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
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
	tt.ClickAt(tagBtn.Bounds.Center())
	if mode.Peek() != quotapool.DisplayRemaining || len(changes) != 1 || changes[0] != quotapool.DisplayRemaining {
		t.Fatalf("clicking mode tag did not switch to DisplayRemaining: mode=%v changes=%v", mode.Peek(), changes)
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
	tt.ClickAt(tagBtn.Bounds.Center())
	if mode.Peek() != quotapool.DisplayUsed || len(changes) != 2 || changes[1] != quotapool.DisplayUsed {
		t.Fatalf("second click did not switch back to DisplayUsed: mode=%v changes=%v", mode.Peek(), changes)
	}
	if _, ok := tt.AccessByRole(ui.RoleText, "92%"); !ok {
		t.Fatal("expected returning to DisplayUsed mode to display 92%")
	}
}

func TestDetailCardUnknownReadingKeepsElapsedAndHalfEvenRounding(t *testing.T) {
	elapsed := 42.0
	negZero := math.Copysign(0, -1)

	tt := testkit.New(t, func() {
		quotapool.DetailCard(staticPool(quotapool.Pool{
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
		}), quotapool.DetailCardOptions{
			Width:       320,
			DisplayMode: staticDisplayMode(quotapool.DisplayRemaining),
		})
	}, testkit.WithSize(360, 320), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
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
		tt := testkit.New(t, func() {
			ui.Current().SetTheme(theme.Theme(true))
			quotapool.DetailCard(staticPool(quotapool.Pool{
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
			}), quotapool.DetailCardOptions{
				Width:       300,
				DisplayMode: staticDisplayMode(mode),
			})
		}, testkit.WithSize(320, 160), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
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

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{
				OnDisplayModeChange: func(quotapool.DisplayMode) {
					calls++
				},
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})

	}, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	state.Open("aurora")
	tt.Frame()

	tagBtn, ok := tt.AccessByRole(ui.RoleButton, "Showing used percentage; click to switch to remaining")
	if !ok {
		t.Fatal("missing display mode tag in rail popover")
	}
	tt.Press(tagBtn.Bounds.Center(), 0)
	state.Dismiss()
	tt.Release(tagBtn.Bounds.Center())
	if calls != 0 {
		t.Fatalf("stale display mode callback fired %d times after host dismissed RailState", calls)
	}
}

func clickPool(t *testing.T, tt *testkit.Harness, label string) {
	t.Helper()
	n, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("missing button %q to click", label)
	}
	tt.ClickAt(n.Bounds.Center())
}

func hoverButton(t *testing.T, tt *testkit.Harness, label string) {
	t.Helper()
	n, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("missing button %q to hover", label)
	}
	tt.MoveTo(n.Bounds.Center())
}

func TestRailBrowseImmediatelyAndDebounceRefresh(t *testing.T) {
	var state quotapool.RailState
	var refreshes, changes []string
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			quotapool.Rail(&state, samplePools(), quotapool.RailOptions{
				OnRefresh:    func(pool quotapool.Pool) { refreshes = append(refreshes, pool.ID) },
				OnOpenChange: func(id string, _ bool) { changes = append(changes, id) },
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	for _, label := range []string{"Aurora", "Beacon", "Canyon"} {
		hoverButton(t, tt, label)
		tt.Advance(200 * time.Millisecond)
	}
	if state.OpenID() != "" || len(refreshes) != 0 {
		t.Fatalf("closed rail opened or refreshed on hover: open=%q, refreshes=%v", state.OpenID(), refreshes)
	}
	if err := tt.Click("Aurora"); err != nil {
		t.Fatal(err)
	}
	for _, pool := range samplePools()[1:4] {
		hoverButton(t, tt, pool.Label)
		if _, ok := tt.AccessByRole(ui.RoleDialog, pool.Label); !ok || state.OpenID() != pool.ID || !state.Pinned() {
			t.Fatalf("hover over %q did not immediately switch: open=%q", pool.Label, state.OpenID())
		}
		tt.Advance(45 * time.Millisecond)
	}
	if !slices.Equal(changes, []string{"aurora", "beacon", "canyon", "delta"}) || !slices.Equal(refreshes, []string{"aurora"}) {
		t.Fatalf("cards should follow the sweep without refreshing each pool: changes=%v, refreshes=%v", changes, refreshes)
	}

	// Entering the card keeps the pending refresh for that pool.
	hoverButton(t, tt, "Beacon")
	tt.Advance(45 * time.Millisecond)
	dialog, ok := tt.AccessByRole(ui.RoleDialog, "Beacon")
	if !ok {
		t.Fatal("missing Beacon detail card")
	}
	tt.MoveTo(ui.Point{X: dialog.Bounds.X + 20, Y: dialog.Bounds.Y + 20})
	tt.Advance(130 * time.Millisecond)
	if state.OpenID() != "beacon" || !slices.Equal(refreshes, []string{"aurora", "beacon"}) {
		t.Fatalf("only the settled card should refresh: open=%q, refreshes=%v", state.OpenID(), refreshes)
	}
	sibling, _ := tt.AccessByRole(ui.RoleButton, "Canyon")
	x, y := sibling.Bounds.X+sibling.Bounds.W/2, sibling.Bounds.Y+sibling.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Advance(210 * time.Millisecond)
	if state.OpenID() != "beacon" || len(refreshes) != 2 {
		t.Fatal("a held press must not turn into a hover switch before click release")
	}
	tt.Release(ui.Point{X: x, Y: y})
	if state.OpenID() != "canyon" || !slices.Equal(refreshes, []string{"aurora", "beacon", "canyon"}) {
		t.Fatalf("click did not switch and refresh immediately: open=%q, refreshes=%v", state.OpenID(), refreshes)
	}

	hoverButton(t, tt, "Delta")
	if err := tt.Click("Refresh quota"); err != nil {
		t.Fatal(err)
	}
	wantRefreshes := []string{"aurora", "beacon", "canyon", "delta"}
	if !slices.Equal(refreshes, wantRefreshes) {
		t.Fatalf("manual refresh should fire immediately: refreshes=%v", refreshes)
	}
	tt.Advance(200 * time.Millisecond)
	if !slices.Equal(refreshes, wantRefreshes) {
		t.Fatalf("manual refresh should consume the pending request: refreshes=%v", refreshes)
	}

	hoverButton(t, tt, "Aurora")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)
	if state.OpenID() != "" || !slices.Equal(refreshes, wantRefreshes) {
		t.Fatalf("closing a freshly switched card should cancel its pending refresh: open=%q, refreshes=%v", state.OpenID(), refreshes)
	}
}

func TestRailHiddenRouteCancelsRefreshAtDeadline(t *testing.T) {
	var state quotapool.RailState
	var refreshes []string
	pools := samplePools()
	hidden := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(hidden).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{
				OnRefresh: func(pool quotapool.Pool) { refreshes = append(refreshes, pool.ID) },
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	if err := tt.Click("Aurora"); err != nil {
		t.Fatal(err)
	}
	hoverButton(t, tt, "Beacon")
	if state.OpenID() != "beacon" {
		t.Fatalf("expected the Beacon card to switch before refreshing: open=%q", state.OpenID())
	}
	// MoveTo and Advance each include an extra 16 ms frame.
	tt.Advance((139 - 32) * time.Millisecond)
	hidden.Set(true)
	tt.Advance(time.Millisecond)
	tt.Advance(200 * time.Millisecond)
	if !slices.Equal(refreshes, []string{"aurora"}) || state.OpenID() != "" {
		t.Fatalf("hiding at the refresh deadline should retire the card and request: open=%q, refreshes=%v", state.OpenID(), refreshes)
	}
}

func TestRailBrowseGapRefreshAndDelayedClose(t *testing.T) {
	var state quotapool.RailState
	refreshes := 0
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			quotapool.Rail(&state, samplePools(), quotapool.RailOptions{
				OnRefresh: func(quotapool.Pool) { refreshes++ },
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(220, 360), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if err := tt.Click("Aurora"); err != nil {
		t.Fatal(err)
	}
	hoverButton(t, tt, "Beacon")
	tt.Advance(200 * time.Millisecond)
	dialog, ok := tt.AccessByRole(ui.RoleDialog, "Beacon")
	if !ok {
		t.Fatal("missing Beacon detail card")
	}
	if r := dialog.Bounds; r.X < 11.5 || r.X+r.W > 208.5 || r.Y < 11.5 || r.Y+r.H > 348.5 {
		t.Fatalf("narrow-window card escaped viewport margins: %+v", r)
	}
	icon, _ := tt.AccessByRole(ui.RoleButton, "Beacon")
	sibling, _ := tt.AccessByRole(ui.RoleButton, "Canyon")
	tt.MoveTo(ui.Point{X: icon.Bounds.X + icon.Bounds.W/2, Y: (icon.Bounds.Y + icon.Bounds.H + sibling.Bounds.Y) / 2})
	tt.Advance(320 * time.Millisecond)
	if state.OpenID() != "beacon" {
		t.Fatal("the gap between pool icons should still count as rail hover")
	}
	gapX := (icon.Bounds.X + icon.Bounds.W + dialog.Bounds.X) / 2
	tt.MoveTo(ui.Point{X: gapX, Y: icon.Bounds.Y + icon.Bounds.H/2})
	tt.Advance(60 * time.Millisecond)
	if state.OpenID() != "beacon" {
		t.Fatal("detail closed while crossing the gap")
	}
	if err := tt.Click("Refresh quota"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(320 * time.Millisecond)
	if state.OpenID() != "beacon" || refreshes != 3 {
		t.Fatalf("card didn't remain usable on entry: open=%q, refreshes=%d", state.OpenID(), refreshes)
	}

	tt.MoveTo(ui.Point{X: 185, Y: 330})
	tt.Advance((130 - 32) * time.Millisecond)
	if state.OpenID() != "beacon" {
		t.Fatal("card closed before the pointer leave grace period")
	}
	tt.Advance(30 * time.Millisecond)
	if state.OpenID() != "" || state.Pinned() {
		t.Fatal("card stayed open after leaving the rail and card")
	}
}

func TestRailPointerExitFades(t *testing.T) {
	var state quotapool.RailState
	background := s.RGBA(12, 22, 26, 1)
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(background)).Children(func() {
			quotapool.Rail(&state, samplePools(), quotapool.RailOptions{})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(540, 360), testkit.WithoutTheme())
	tt.SetLocale("en")
	canvas := tt.Image()
	if err := tt.Click("Beacon"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	card, ok := tt.AccessByRole(ui.RoleDialog, "Beacon")
	if !ok {
		t.Fatal("missing open Beacon card")
	}
	x, y := int(card.Bounds.X+8), int(card.Bounds.Y+card.Bounds.H/2)
	open := tt.Image().RGBAAt(x, y)

	tt.MoveTo(ui.Point{X: 480, Y: 300})
	tt.Advance(195 * time.Millisecond)
	if state.OpenID() != "" {
		t.Fatalf("pointer exit should already be fading: open=%q", state.OpenID())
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
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			quotapool.Rail(&state, samplePools(), quotapool.RailOptions{
				OnRefresh: func(quotapool.Pool) {},
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.MoveTo(ui.Point{X: 450, Y: 270})
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Aurora") {
		t.Fatal("Tab did not focus the first pool")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(350 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Refresh quota") {
		t.Fatal("Tab from the keyboard-opened card did not reach the refresh control")
	}
	hoverButton(t, tt, "Beacon")
	tt.Advance(350 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 450, Y: 270})
	tt.Advance(350 * time.Millisecond)
	if state.OpenID() != "aurora" || !tt.Focused("Refresh quota") {
		t.Fatal("pointer activity displaced focus from the open card")
	}
	tt.Key(0, ui.KeyEscape)
	if state.OpenID() != "" || !tt.Focused("Aurora") {
		t.Fatalf("Escape did not close and restore trigger focus: open=%q", state.OpenID())
	}
}

func TestRailClickPinHoverToggleAndEscape(t *testing.T) {
	pools := samplePools()
	var state quotapool.RailState
	openOnHover := ui.NewSignal(false)
	variant := ui.NewSignal(quotapool.VariantCornerBadge)
	var lastID string
	var lastPinned bool

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			ui.DynamicOn(func() [2]int {
				hoverBit := 0
				if openOnHover.Get() {
					hoverBit = 1
				}
				return [2]int{int(variant.Get()), hoverBit}
			}, func(cfg [2]int) {
				quotapool.Rail(&state, pools, quotapool.RailOptions{
					Variant:     quotapool.Variant(cfg[0]),
					AlignBottom: true,
					OpenOnHover: cfg[1] != 0,
					OnOpenChange: func(id string, pinned bool) {
						lastID, lastPinned = id, pinned
					},
				})
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill)).Label("Workspace canvas")
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme())
	defer state.Close()

	// Hover with OpenOnHover=false must NOT open the detail card.
	hoverButton(t, tt, "Beacon")
	tt.Advance(400 * time.Millisecond)
	if state.OpenID() != "" || tt.HasText("Weekly quota") {
		t.Fatalf("hover should not open detail card when OpenOnHover is false: open=%q", state.OpenID())
	}

	// Click always opens and pins the detail card.
	tt.Click("Beacon")
	if state.OpenID() != "beacon" || !state.Pinned() || lastID != "beacon" || !lastPinned {
		t.Fatalf("click should open and pin Beacon: state=%+v last=(%q,%v)", state, lastID, lastPinned)
	}
	if !tt.HasText("Weekly quota") || !tt.HasText("8%") {
		t.Fatal("opened detail card missing Beacon window readings")
	}

	// Clicking another pool switches directly to it and keeps it pinned.
	tt.Click("Canyon")
	if state.OpenID() != "canyon" || !state.Pinned() {
		t.Fatalf("clicking sibling pool should switch pinned card: state=%+v", state)
	}
	if !tt.HasText("Monthly quota") {
		t.Fatal("Canyon 3-window detail card missing Monthly quota")
	}

	// Escape dismisses and returns focus to the trigger.
	tt.Key(0, ui.KeyEscape)
	if state.OpenID() != "" || state.Pinned() {
		t.Fatalf("Escape should dismiss detail card: state=%+v", state)
	}
	if !tt.Focused("Canyon") {
		t.Fatal("Escape dismissal should return keyboard focus to the Canyon pool trigger")
	}

	// Enable OpenOnHover: hover opens an unpinned preview after a dwell.
	openOnHover.Set(true)
	variant.Set(quotapool.VariantSubmergedLogo)
	tt.Frame()
	hoverButton(t, tt, "Aurora")
	tt.Advance(220 * time.Millisecond)
	if state.OpenID() != "aurora" || state.Pinned() {
		t.Fatalf("hover with OpenOnHover=true should open unpinned card: state=%+v", state)
	}
	if !tt.HasText("Secondary bucket") {
		t.Fatal("Aurora hover detail card missing Secondary bucket")
	}

	// The open preview also follows a sibling hover immediately.
	hoverButton(t, tt, "Beacon")
	if state.OpenID() != "beacon" || state.Pinned() {
		t.Fatalf("sibling hover should switch the preview immediately: state=%+v", state)
	}

	// Disabling OpenOnHover while an unpinned card is open closes it immediately.
	openOnHover.Set(false)
	tt.Frame()
	if state.OpenID() != "" {
		t.Fatalf("disabling OpenOnHover should dismiss unpinned hover preview: open=%q", state.OpenID())
	}

	// Clicking the same pinned pool toggles it closed.
	clickPool(t, tt, "Delta")
	if state.OpenID() != "delta" || !state.Pinned() {
		t.Fatalf("expected Delta pinned, got %+v", state)
	}
	clickPool(t, tt, "Delta")
	if state.OpenID() != "" || state.Pinned() {
		t.Fatalf("clicking active pinned pool should toggle closed, got %+v", state)
	}
}

func TestRailEscapeAndClickCloseSuppressHoverReopen(t *testing.T) {
	pools := samplePools()
	var state quotapool.RailState
	defer state.Close()
	refreshCalls := 0

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{
				AlignBottom: true,
				OpenOnHover: true,
				OnRefresh: func(p quotapool.Pool) {
					refreshCalls++
				},
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill)).Label("Workspace")
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme())
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// 1. Hover-open Beacon, keep pointer on Beacon, press Escape -> must stay closed!
	hoverButton(t, tt, "Beacon")
	tt.Advance(220 * time.Millisecond)
	if state.OpenID() != "beacon" || state.Pinned() {
		t.Fatalf("expected hover-open Beacon, got %+v", state)
	}
	beforeEscRefresh := refreshCalls
	tt.Key(0, ui.KeyEscape)
	tt.Advance(400 * time.Millisecond)
	if state.OpenID() != "" || state.Pinned() {
		t.Fatalf("Escape while pointer stays on Beacon must keep card closed: state=%+v", state)
	}
	if refreshCalls != beforeEscRefresh {
		t.Fatalf("Escape should not re-trigger refresh while pointer stays on icon: before=%d after=%d", beforeEscRefresh, refreshCalls)
	}

	// Moving directly to sibling Canyon still allows quick switch.
	hoverButton(t, tt, "Canyon")
	tt.Advance(200 * time.Millisecond)
	if state.OpenID() != "canyon" {
		t.Fatalf("moving to sibling after Escape should open sibling: state=%+v", state)
	}

	// 2. Pin Beacon via click, click Beacon again to close while pointer stays on Beacon -> stays closed after 400ms!
	tt.Click("Beacon")
	if state.OpenID() != "beacon" || !state.Pinned() {
		t.Fatalf("expected pinned Beacon, got %+v", state)
	}
	beforeToggleRefresh := refreshCalls
	clickPool(t, tt, "Beacon")
	tt.Advance(400 * time.Millisecond)
	if state.OpenID() != "" || state.Pinned() {
		t.Fatalf("clicking pinned Beacon to close while pointer stays on icon must not reopen: state=%+v", state)
	}
	if refreshCalls != beforeToggleRefresh {
		t.Fatalf("toggle close must not re-open/refresh after hover delay: before=%d after=%d", beforeToggleRefresh, refreshCalls)
	}

	// Moving pointer away and back onto Beacon re-enables hover opening.
	tt.MoveTo(ui.Point{X: 480, Y: 240})
	tt.Frame()
	hoverButton(t, tt, "Beacon")
	tt.Advance(220 * time.Millisecond)
	if state.OpenID() != "beacon" {
		t.Fatalf("re-entering Beacon after leaving should allow hover open again: state=%+v", state)
	}
}

func TestRailEscapeClosesHoverPreviewWithVisibleTooltip(t *testing.T) {
	var state quotapool.RailState
	pools := samplePools()
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{
				OpenOnHover: true,
				OnRefresh:   func(quotapool.Pool) {},
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	hoverButton(t, tt, "Beacon")
	tt.Advance(210 * time.Millisecond)
	if state.OpenID() != "beacon" || state.Pinned() {
		t.Fatalf("expected the unfocused hover preview: open=%q pinned=%t", state.OpenID(), state.Pinned())
	}
	hoverButton(t, tt, "Refresh quota")
	tt.Advance(700 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("expected the refresh tooltip to be visible before Escape")
	}
	tt.Key(0, ui.KeyEscape)
	if state.OpenID() != "" || !tt.Focused("Beacon") {
		t.Fatalf("first Escape should bypass the tooltip, close the preview and restore focus: open=%q", state.OpenID())
	}
}

func TestRailLifecycleDisabledAncestorUnmountAndStateSwap(t *testing.T) {
	pools := samplePools()
	var state1, state2 quotapool.RailState
	defer state1.Close()
	defer state2.Close()

	activeState := ui.NewSignal(&state1)
	mounted := ui.NewSignal(true)
	ancestorDisabled := ui.NewSignal(false)
	disableBeacon := ui.NewSignal(false)
	refreshCalls := 0

	tt := testkit.New(t, func() {
		viewPools := func() []quotapool.Pool {
			viewPools := make([]quotapool.Pool, len(pools))
			copy(viewPools, pools)
			if disableBeacon.Get() {
				viewPools[1].Disabled = true
			}
			return viewPools
		}
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Disabled(ancestorDisabled).Style(s.Background(s.Palette.Background)).Children(func() {
			ui.Show(mounted, func() {
				ui.DynamicOn(activeState.Get, func(st *quotapool.RailState) {
					quotapool.Rail(st, viewPools, quotapool.RailOptions{
						AlignBottom: true,
						OnRefresh: func(p quotapool.Pool) {
							refreshCalls++
						},
					})
				})
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill)).Label("Canvas")
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme())
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// Open Beacon, then disable ancestor -> popover must close immediately and refresh button must not be clickable.
	tt.Click("Beacon")
	if state1.OpenID() != "beacon" {
		t.Fatalf("expected Beacon open, got %q", state1.OpenID())
	}
	ancestorDisabled.Set(true)
	// Inherited native state is committed after paint.
	tt.SettleFrames(2)
	if state1.OpenID() != "" {
		t.Fatalf("disabling ancestor must dismiss open popover: open=%q", state1.OpenID())
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Beacon"); ok {
		t.Fatal("overlay dialog remained mounted after ancestor became disabled")
	}

	// Re-enable ancestor, open Beacon, then disable Beacon pool -> popover must close immediately.
	ancestorDisabled.Set(false)
	tt.SettleFrames(2)
	tt.Click("Beacon")
	if state1.OpenID() != "beacon" {
		t.Fatalf("expected Beacon re-opened, got %q", state1.OpenID())
	}
	disableBeacon.Set(true)
	tt.Frame()
	if state1.OpenID() != "" {
		t.Fatalf("disabling active pool must dismiss open popover: open=%q", state1.OpenID())
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Beacon"); ok {
		t.Fatal("overlay dialog remained mounted after active pool became disabled")
	}

	// Re-enable Beacon, open it, unmount Rail -> unmount cleanup must retire state so remounting does not resurrect old card.
	disableBeacon.Set(false)
	tt.Frame()
	tt.Click("Beacon")
	if state1.OpenID() != "beacon" {
		t.Fatalf("expected Beacon open before unmount, got %q", state1.OpenID())
	}
	mounted.Set(false)
	tt.Frame()
	if state1.OpenID() != "" {
		t.Fatalf("unmounting Rail must retire RailState via unmount cleanup: open=%q", state1.OpenID())
	}
	mounted.Set(true)
	tt.Frame()
	if state1.OpenID() != "" {
		t.Fatalf("remounting Rail must not resurrect old open card: open=%q", state1.OpenID())
	}

	// Open with state1, swap to state2 -> unmount cleanup retires state1; pre-open state2 must NOT falsely trigger OnRefresh.
	tt.Click("Beacon")
	if state1.OpenID() != "beacon" {
		t.Fatalf("expected state1 open before swap, got %q", state1.OpenID())
	}
	state2.Open("aurora")
	beforeSwapRefresh := refreshCalls
	activeState.Set(&state2)
	tt.Frame()
	if state1.OpenID() != "" {
		t.Fatalf("swapping RailState must close previous state1: open=%q", state1.OpenID())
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

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{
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
			ui.Box().Style(s.Grow(1), s.Height(s.Fill)).Label("Canvas")
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme())
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// Programmatic Open after mount must NOT trigger OnRefresh.
	state.Open("beacon")
	tt.MoveTo(ui.Point{X: 480, Y: 240})
	tt.Advance(350 * time.Millisecond)
	if refreshCalls != 0 {
		t.Fatalf("programmatic state.Open must not trigger OnRefresh, got %d", refreshCalls)
	}
	if state.OpenID() != "beacon" {
		t.Fatal("programmatic opening should remain pinned outside the rail")
	}

	// Clicking header X close button MUST notify OnOpenChange("", false).
	events = nil
	if err := tt.Click("Close quota details"); err != nil {
		t.Fatalf("click close button: %v", err)
	}
	tt.Frame()
	if state.OpenID() != "" {
		t.Fatalf("expected closed after clicking X, got %q", state.OpenID())
	}
	if len(events) != 1 || events[0] != "close" {
		t.Fatalf("expected OnOpenChange close notification on X click, got %v", events)
	}
}

func TestRailShortViewportClampAndScrollOutDismiss(t *testing.T) {
	pools := makeTwelvePools()
	var state quotapool.RailState
	defer state.Close()

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{
				Variant:     quotapool.VariantSubmergedLogo,
				AlignBottom: false,
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill)).Label("Workspace")
		})
	}, testkit.WithSize(180, 165), testkit.WithoutTheme())
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// Open the 2nd item (Beacon) inside a tiny 180x165 viewport and verify dialog stays strictly inside bounds.
	beacon, ok := tt.AccessByRole(ui.RoleButton, "Beacon")
	if !ok {
		t.Fatal("missing Beacon button")
	}
	tt.ClickAt(beacon.Bounds.Center())
	for range 6 {
		tt.Advance(16 * time.Millisecond)
	}
	dlg, ok := tt.AccessByRole(ui.RoleDialog, "Beacon")
	if !ok {
		t.Fatal("missing Beacon dialog in short viewport")
	}
	if dlg.Bounds.X < 0 || dlg.Bounds.Y < 0 || dlg.Bounds.X+dlg.Bounds.W > 180.5 || dlg.Bounds.Y+dlg.Bounds.H > 165.5 {
		t.Fatalf("short-viewport detail card overflowed 180x165 window: dlg=%+v", dlg.Bounds)
	}

	if math.Abs(float64(dlg.Bounds.X-12)) > 0.5 || math.Abs(float64(dlg.Bounds.Y-12)) > 0.5 {
		t.Fatalf("narrow dialog lost the viewport inset: %+v", dlg.Bounds)
	}
	// Scroll to the end of the 12-pool rail so Beacon leaves the viewport -> detail card must close.
	state.Scroll().ScrollTo(0, state.Scroll().MaxY())
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}
	if state.OpenID() != "" {
		t.Fatalf("scrolling anchor out of view must dismiss detail card: open=%q scrollY=%v/%v", state.OpenID(), state.Scroll().Y(), state.Scroll().MaxY())
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Beacon"); ok {
		t.Fatal("dialog stayed mounted after anchor scrolled out of view")
	}
}

func TestDuplicateAndFallbackIDsNeverCollideOrPanic(t *testing.T) {
	pools := []quotapool.Pool{
		{
			ID:      "",
			Label:   "Anonymous First",
			Icon:    icons.Sun(),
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
		{ID: "pool-0", Label: "Explicit PoolZero", Icon: icons.Globe(), Primary: 50},
		{ID: "pool-0", Label: "Duplicate PoolZero", Icon: icons.Star(), Primary: 30},
	}
	var state quotapool.RailState
	defer state.Close()

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme())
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
			Icon:    icons.Globe(),
			Primary: 70,
			Groups:  []quotapool.Group{{ID: id + "-g", Windows: wins}},
		}
	}
	pools := []quotapool.Pool{
		makeTallPool("pool-a", "Pool A", "Alpha"),
		makeTallPool("pool-b", "Pool B", "Beta"),
	}
	data := ui.NewSignalFunc(pools, nil)
	var state quotapool.RailState
	defer state.Close()

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, data, quotapool.RailOptions{
				CardMaxHeight: 200,
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(520, 320), testkit.WithoutTheme())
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
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Scroll(ui.Point{X: x, Y: y}, 0, 240)
	tt.Advance(350 * time.Millisecond)
	if state.OpenID() != "pool-a" {
		t.Fatal("the card closed while scrolling inside it")
	}
	aScrolled, _ := tt.AccessByRole(ui.RoleText, "Alpha Window 1")
	if aScrolled.Bounds.Y-dlgA.Bounds.Y >= aInitialOffset-10 {
		t.Fatalf("expected Pool A card to scroll down: initialOffset=%v afterWheelOffset=%v", aInitialOffset, aScrolled.Bounds.Y-dlgA.Bounds.Y)
	}

	visible := tt.MustAccessByRole(ui.RoleText, "Alpha Window 7")
	if visible.Offscreen {
		t.Fatal("scroll did not expose the later rows")
	}
	zero := 0
	for _, change := range []bool{false, true} {
		next := []quotapool.Pool{makeTallPool("pool-a", "Pool A", "Alpha"), makeTallPool("pool-b", "Pool B", "Beta")}
		if change {
			next[0].Groups[0].Windows[6].Remaining = 3
		}
		tt.AssertBudget("same pool reading", testkit.Budget{Made: &zero}, func() { data.Set(next); tt.Frame() })
		row := tt.MustAccessByRole(ui.RoleText, "Alpha Window 7")
		if row.Offscreen || row.Bounds.Y != visible.Bounds.Y {
			t.Fatalf("same pool update reset scroll, changed=%t before=%v after=%v", change, visible.Bounds, row.Bounds)
		}
		if change && !tt.HasText("97%") {
			t.Fatal("live reading did not update in place")
		}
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
	data := ui.NewSignalFunc(pools, nil)
	var state quotapool.RailState
	defer state.Close()

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(52), s.Height(165), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, data, quotapool.RailOptions{
				Variant:     quotapool.VariantSubmergedLogo,
				AlignBottom: true,
			})
		})
	}, testkit.WithSize(260, 180), testkit.WithoutTheme())
	tt.SetLocale("en")
	for range 6 {
		tt.Advance(16 * time.Millisecond)
	}

	if state.Scroll().MaxY() <= 0 {
		t.Fatalf("expected overflow for 12 pools in 165 DIP rail, got MaxY=%v", state.Scroll().MaxY())
	}
	if math.Abs(float64(state.Scroll().Y()-state.Scroll().MaxY())) > 2 {
		t.Fatalf("AlignBottom overflowing rail should start scrolled to bottom: Y=%v MaxY=%v", state.Scroll().Y(), state.Scroll().MaxY())
	}
	volc, ok := tt.AccessByRole(ui.RoleButton, "Summit")
	if !ok || volc.Offscreen {
		t.Fatalf("bottommost pool Summit should be visible at initial bottom scroll: ok=%v node=%+v", ok, volc)
	}

	// Adding a 13th pool while at bottom keeps rail anchored to the new bottom.
	prevMaxY := state.Scroll().MaxY()
	pools = append(pools, quotapool.Pool{ID: "p-m", Label: "Extra 13", Icon: icons.Sun(), Primary: 55})
	data.Set(pools)
	tt.Frame()
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}
	if state.Scroll().MaxY() <= prevMaxY {
		t.Fatalf("expected MaxY to grow after appending 13th pool: prev=%v now=%v", prevMaxY, state.Scroll().MaxY())
	}
	if math.Abs(float64(state.Scroll().Y()-state.Scroll().MaxY())) > 2 {
		t.Fatalf("AlignBottom should follow bottom on append when already at bottom: Y=%v MaxY=%v", state.Scroll().Y(), state.Scroll().MaxY())
	}

	// User scrolls up -> reading position must be preserved when another pool is appended.
	tt.Scroll(ui.Point{X: 26, Y: 80}, 0, -180)
	tt.Advance(600 * time.Millisecond)
	if state.Scroll().Y() >= state.Scroll().MaxY()-20 {
		t.Fatalf("wheel up should move scroll away from bottom: Y=%v MaxY=%v", state.Scroll().Y(), state.Scroll().MaxY())
	}
	savedY := state.Scroll().Y()
	pools = append(pools, quotapool.Pool{ID: "p-n", Label: "Extra 14", Icon: icons.Globe(), Primary: 45})
	data.Set(pools)
	tt.Frame()
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}
	if math.Abs(float64(state.Scroll().Y()-savedY)) > 2 {
		t.Fatalf("AlignBottom should preserve user scroll position after scrolling up: savedY=%v nowY=%v MaxY=%v", savedY, state.Scroll().Y(), state.Scroll().MaxY())
	}
}

func TestRailScrollsManyPoolsAndThemesRenderCleanly(t *testing.T) {
	pools := make([]quotapool.Pool, 0, 14)
	icons := []*ui.SVG{icons.Sun(), icons.Globe(), icons.Flower(), icons.Star(), icons.Layers(), icons.Moon()}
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
		tt := testkit.New(t, func() {
			if dark {
				ui.Current().SetTheme(theme.Theme(true))
			} else {
				ui.Current().SetTheme(theme.Theme(false))
			}
			ui.Box().Style(s.Width(52), s.Height(240), s.Background(s.Palette.Background)).Children(func() {
				quotapool.Rail(&state, pools, quotapool.RailOptions{
					Variant:     quotapool.VariantSubmergedLogo,
					AlignBottom: true,
				})
			})
		}, testkit.WithSize(400, 320), testkit.WithoutTheme())
		for range 5 {
			tt.Advance(16 * time.Millisecond)
		}
		if state.Scroll().MaxY() <= 0 {
			t.Fatalf("dark=%v: expected 14 pools inside 240 DIP height to overflow and scroll (MaxY=%v)", dark, state.Scroll().MaxY())
		}
		if strings.TrimSpace(state.OpenID()) != "" {
			t.Fatalf("unexpected open state: %q", state.OpenID())
		}
		// Real wheel scroll upward reveals earlier items and settles with zero idle frames.
		beforeY := state.Scroll().Y()
		tt.Scroll(ui.Point{X: 26, Y: 120}, 0, -200)
		for range 4 {
			tt.Advance(16 * time.Millisecond)
		}
		if state.Scroll().Y() >= beforeY {
			t.Fatalf("dark=%v: expected wheel input to scroll rail upward: before=%v after=%v", dark, beforeY, state.Scroll().Y())
		}
		tt.Advance(1 * time.Second)
		if pending(tt) {
			t.Fatalf("dark=%v: idle quota rail should not schedule continuous frames", dark)
		}
		state.Close()
	}
}

func TestRailAlignBottomAnchorsPoolsToLowerEdge(t *testing.T) {
	pools := samplePools()[:3]
	var state quotapool.RailState
	defer state.Close()

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(52), s.Height(480), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{
				Variant:     quotapool.VariantCornerBadge,
				AlignBottom: true,
			})
		})
	}, testkit.WithSize(400, 480), testkit.WithoutTheme())
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	rail, ok := tt.AccessByRole(ui.RoleGroup, "Subscription quota pools")
	if !ok {
		t.Fatal("missing quota rail group")
	}
	lastBtn, ok := tt.AccessByRole(ui.RoleButton, "Canyon")
	if !ok {
		t.Fatal("missing bottommost pool button")
	}
	gapToBottom := (rail.Bounds.Y + rail.Bounds.H) - (lastBtn.Bounds.Y + lastBtn.Bounds.H)
	if gapToBottom < 6 || gapToBottom > 14 {
		t.Fatalf("expected AlignBottom to anchor pools near rail bottom (gap ~10 DIP): rail=%+v lastBtn=%+v gap=%v",
			rail.Bounds, lastBtn.Bounds, gapToBottom)
	}
	if pending(tt) {
		t.Fatal("AlignBottom rail should settle with zero idle frames")
	}
}

func TestRailClickDismissAndReHoverNeverLocks(t *testing.T) {
	pools := samplePools()
	var state quotapool.RailState
	defer state.Close()
	refreshCalls := 0
	var lastRefreshID string
	refreshingID := ui.NewSignal("")

	tt := testkit.New(t, func() {
		viewPools := func() []quotapool.Pool {
			viewPools := make([]quotapool.Pool, len(pools))
			copy(viewPools, pools)
			for i := range viewPools {
				if viewPools[i].ID == refreshingID.Get() {
					viewPools[i].Refreshing = true
				}
			}
			return viewPools
		}
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, viewPools, quotapool.RailOptions{
				Variant:     quotapool.VariantCornerBadge,
				AlignBottom: true,
				OnRefresh: func(p quotapool.Pool) {
					refreshCalls++
					lastRefreshID = p.ID
					refreshingID.Set(p.ID)
				},
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill)).Label("Workspace canvas")
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme())
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// Step 1: Click Beacon -> opens and immediately triggers refresh.
	beacon, ok := tt.AccessByRole(ui.RoleButton, "Beacon")
	if !ok {
		t.Fatal("missing Beacon button")
	}
	tt.ClickAt(beacon.Bounds.Center())
	tt.Advance(16 * time.Millisecond)
	if state.OpenID() != "beacon" || refreshCalls != 1 || lastRefreshID != "beacon" {
		t.Fatalf("click should open Beacon and fire OnRefresh once: open=%q calls=%d last=%q", state.OpenID(), refreshCalls, lastRefreshID)
	}
	if !tt.HasText("Refreshing…") {
		t.Fatal("opened card should display Refreshing indicator while pool.Refreshing is true")
	}
	// Clear refreshing state and verify card settles.
	refreshingID.Set("")
	for range 30 {
		tt.Advance(16 * time.Millisecond)
	}

	// Step 2: Move outside and click canvas to dismiss.
	tt.MoveTo(ui.Point{X: 480, Y: 240})
	tt.Advance(16 * time.Millisecond)
	tt.ClickAt(ui.Point{X: 480, Y: 240})
	if state.OpenID() != "" || state.Pinned() {
		t.Fatalf("outside click should dismiss without waiting for the leave timer: state=%+v", state)
	}
	for range 40 {
		tt.Advance(16 * time.Millisecond)
	}
	beaconRest, _ := tt.AccessByRole(ui.RoleButton, "Beacon")
	if math.Abs(float64(beaconRest.Bounds.W-quotapool.DefaultSize)) > 0.5 {
		t.Fatalf("Beacon should return to resting 36 DIP size after outside dismiss, got %+v", beaconRest.Bounds)
	}

	// Step 3: Hover Beacon again -> magnifies cleanly -> move away -> returns cleanly to 36 DIP (no lockup!).
	tt.MoveTo(beaconRest.Bounds.Center())
	for range 20 {
		tt.Advance(16 * time.Millisecond)
	}
	beaconHovered, _ := tt.AccessByRole(ui.RoleButton, "Beacon")
	if beaconHovered.Bounds.W <= quotapool.DefaultSize+2 {
		t.Fatalf("expected Beacon to magnify on hover after dismiss, got %+v", beaconHovered.Bounds)
	}
	tt.MoveTo(ui.Point{X: 480, Y: 240})
	for range 45 {
		tt.Advance(16 * time.Millisecond)
	}
	beaconAfterLeave, _ := tt.AccessByRole(ui.RoleButton, "Beacon")
	if math.Abs(float64(beaconAfterLeave.Bounds.W-quotapool.DefaultSize)) > 0.5 {
		t.Fatalf("Beacon locked magnified after leaving hover: got %+v", beaconAfterLeave.Bounds)
	}
	if pending(tt) {
		t.Fatal("rail should settle with zero idle frames after leaving hover")
	}

	// Step 4: Click Beacon again, dismiss via X close button, move away -> must NOT stay stuck zoomed!
	tt.ClickAt(beaconAfterLeave.Bounds.Center())
	for range 15 {
		tt.Advance(16 * time.Millisecond)
	}
	if state.OpenID() != "beacon" || refreshCalls != 2 {
		t.Fatalf("re-clicking Beacon after dismiss should re-open and refresh again: open=%q calls=%d", state.OpenID(), refreshCalls)
	}
	refreshingID.Set("")
	if err := tt.Click("Close quota details"); err != nil {
		t.Fatalf("click X close button: %v", err)
	}
	tt.MoveTo(ui.Point{X: 480, Y: 240})
	for range 45 {
		tt.Advance(16 * time.Millisecond)
	}
	beaconAfterX, _ := tt.AccessByRole(ui.RoleButton, "Beacon")
	if math.Abs(float64(beaconAfterX.Bounds.W-quotapool.DefaultSize)) > 0.5 {
		t.Fatalf("Beacon stayed stuck zoomed after X close: got %+v", beaconAfterX.Bounds)
	}
	if pending(tt) {
		t.Fatal("rail should settle with zero idle frames after X close")
	}
}

func TestRailPopoverTracksClickedPoolInTallTwelvePoolRail(t *testing.T) {
	pools := makeTwelvePools()
	var state quotapool.RailState
	defer state.Close()

	// Tall 720 DIP window where all 12 pools fit without scrolling (MaxY == 0).
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{
				Variant:     quotapool.VariantSubmergedLogo,
				AlignBottom: true,
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill)).Label("Workspace")
		})
	}, testkit.WithSize(640, 720), testkit.WithoutTheme())
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// 1. Click bottommost pool (Summit) -> popover bottom aligns near bottom.
	volc, ok := tt.AccessByRole(ui.RoleButton, "Summit")
	if !ok {
		t.Fatal("missing Summit button")
	}
	tt.ClickAt(volc.Bounds.Center())
	for range 10 {
		tt.Advance(16 * time.Millisecond)
	}
	dlgVolc, ok := tt.AccessByRole(ui.RoleDialog, "Summit")
	if !ok {
		t.Fatal("missing Summit dialog")
	}
	volcBottomDiff := math.Abs(float64((dlgVolc.Bounds.Y + dlgVolc.Bounds.H) - (volc.Bounds.Y + volc.Bounds.H)))
	if volcBottomDiff > 24 {
		t.Fatalf("Summit popover should align near bottom trigger: trigger=%+v dlg=%+v", volc.Bounds, dlgVolc.Bounds)
	}

	// 2. Switch to topmost pool (Aurora), then 2nd pool (Beacon) ->
	// popover must stay right beside Beacon at the top, never stuck at rail bottom.
	aurora, _ := tt.AccessByRole(ui.RoleButton, "Aurora")
	tt.ClickAt(aurora.Bounds.Center())
	for range 8 {
		tt.Advance(16 * time.Millisecond)
	}
	beacon, ok := tt.AccessByRole(ui.RoleButton, "Beacon")
	if !ok {
		t.Fatal("missing Beacon button")
	}
	tt.ClickAt(beacon.Bounds.Center())
	for range 12 {
		tt.Advance(16 * time.Millisecond)
	}
	dlgBeacon, ok := tt.AccessByRole(ui.RoleDialog, "Beacon")
	if !ok {
		t.Fatal("missing Beacon dialog")
	}
	if math.Abs(float64(dlgBeacon.Bounds.Y-beacon.Bounds.Y)) > 36 {
		t.Fatalf("Beacon popover drifted away from 2nd icon: beacon=%+v dlg=%+v", beacon.Bounds, dlgBeacon.Bounds)
	}
}

func TestIndicatorDefaultVariantAndHidePercentOption(t *testing.T) {
	// Zero-value Variant defaults to VariantSubmergedLogo (no center numeral).
	ttDefault := testkit.New(t, func() {
		quotapool.Indicator(staticPool(quotapool.Pool{
			ID: "aurora", Label: "Aurora", Icon: icons.Sun(), Primary: 75,
		}), quotapool.IndicatorOptions{Size: 36})
	}, testkit.WithSize(120, 120), testkit.WithoutTheme())
	if ttDefault.HasText("75%") {
		t.Fatal("default Variant should be VariantSubmergedLogo without center percentage")
	}

	// VariantCornerBadge with HidePercent: true suppresses the center percentage.
	ttHidden := testkit.New(t, func() {
		quotapool.Indicator(staticPool(quotapool.Pool{
			ID: "beacon", Label: "Beacon", Icon: icons.Globe(), Primary: 75,
		}), quotapool.IndicatorOptions{
			Variant:     quotapool.VariantCornerBadge,
			HidePercent: true,
			Size:        36,
		})
	}, testkit.WithSize(120, 120), testkit.WithoutTheme())
	if ttHidden.HasText("75%") {
		t.Fatal("VariantCornerBadge with HidePercent=true should omit center percentage")
	}
}

func TestIndicatorDisabledAccessibleAndBlocksInteraction(t *testing.T) {
	t.Run("non-interactive-meter", func(t *testing.T) {
		tt := testkit.New(t, func() {
			quotapool.Indicator(staticPool(quotapool.Pool{
				ID: "estuary", Label: "Estuary", Primary: 64,
			}), quotapool.IndicatorOptions{Size: 36}).Disabled(true)
		}, testkit.WithSize(120, 120), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
		tt.Frame()
		meter, ok := tt.AccessByRole(ui.RoleMeter, "Estuary")
		if !ok {
			t.Fatal("missing non-interactive RoleMeter node")
		}
		if !meter.Disabled {
			t.Fatal("expected non-interactive RoleMeter to expose Disabled=true")
		}
	})

	t.Run("interactive-blocks-pointer-and-keyboard", func(t *testing.T) {
		clicks := 0
		tt := testkit.New(t, func() {
			quotapool.Indicator(staticPool(quotapool.Pool{
				ID: "beacon", Label: "Beacon", Primary: 52,
			}), quotapool.IndicatorOptions{
				Size:        36,
				Interactive: true,
				OnClick:     func() { clicks++ },
			}).Disabled(true)
		}, testkit.WithSize(120, 120), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
		tt.Frame()
		btn, ok := tt.AccessByRole(ui.RoleButton, "Beacon")
		if !ok {
			t.Fatal("missing interactive RoleButton node")
		}
		if !btn.Disabled {
			t.Fatal("expected interactive RoleButton to expose Disabled=true")
		}
		tt.ClickAt(btn.Bounds.Center())
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		if clicks != 0 {
			t.Fatalf("disabled interactive Indicator invoked OnClick %d times", clicks)
		}
	})
}
