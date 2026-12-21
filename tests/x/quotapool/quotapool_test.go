package quotapool_test

import (
	"image"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/quotapool"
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
		if !testkit.ImagesEqual(defImg, expImg) {
			t.Fatalf("indicator at %.0f%% with default DangerAt=0 must match explicit DangerAt=10", pct)
		}
	}
	dangerImg := renderIndicator(8, 8, 0)
	warnOverrideImg := renderIndicator(8, 8, 5) // forces 8% into amber warning (<=25, >5)
	if testkit.ImagesEqual(dangerImg, warnOverrideImg) {
		t.Fatal("8% default indicator should render danger red, distinct from amber warning")
	}
	warn25 := renderIndicator(25, 25, 0)
	normal26 := renderIndicator(26, 26, 0)
	if testkit.ImagesEqual(warn25, normal26) {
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
	if !testkit.ImagesEqual(renderCard(8, 0), renderCard(8, 10)) {
		t.Fatal("detail card bar at 8% with default DangerAt=0 must match explicit DangerAt=10")
	}
	if testkit.ImagesEqual(renderCard(8, 0), renderCard(8, 5)) {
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

func assertModeButtonGeometry(t *testing.T, img *image.RGBA, bounds ui.Rect) {
	t.Helper()
	if bounds.H != 22 {
		t.Fatalf("display mode button height = %v DIP, want 22", bounds.H)
	}
	// Sample through the middle of the 5 DIP dot, inside the button border.
	x := int(bounds.X + 9)
	y := int(bounds.Y + bounds.H/2)
	above, below := img.RGBAAt(x, y-4), img.RGBAAt(x, y+4)
	if above != below || img.RGBAAt(x, y) == above {
		t.Fatalf("expected a centered display mode dot at (%d, %d) in %v", x, y, bounds)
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
	if _, ok := tt.AccessByRole(ui.RoleText, "92%"); !ok || !tt.HasExactText("Used") {
		t.Fatal("expected default DisplayUsed mode to display Used and 92%")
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
	assertModeButtonGeometry(t, usedImg, tagBtn.Bounds)
	tt.ClickAt(tagBtn.Bounds.Center())
	if mode.Peek() != quotapool.DisplayRemaining || len(changes) != 1 || changes[0] != quotapool.DisplayRemaining {
		t.Fatalf("clicking mode tag did not switch to DisplayRemaining: mode=%v changes=%v", mode.Peek(), changes)
	}
	if _, ok := tt.AccessByRole(ui.RoleText, "8%"); !ok || !tt.HasExactText("Left") {
		t.Fatal("expected DisplayRemaining mode to display Left and 8%")
	}
	remMeter, ok := tt.AccessByRole(ui.RoleMeter, "5-hour window · 8.0% · Left · 92% used · 42% elapsed")
	if !ok || remMeter.Now != 8 {
		t.Fatalf("expected DisplayRemaining meter Now=8, ok=%v meter=%+v", ok, remMeter)
	}
	remImg := tt.Image()
	if testkit.ImagesEqual(usedImg, remImg) {
		t.Fatal("switching DisplayMode between DisplayUsed and DisplayRemaining must visibly change bar fill and elapsed tick")
	}

	// Click header mode tag again to switch back to DisplayUsed.
	tagBtn, ok = tt.AccessByRole(ui.RoleButton, "Showing remaining percentage; click to switch to used")
	if !ok {
		t.Fatal("missing header display mode toggle tag in DisplayRemaining mode")
	}
	assertModeButtonGeometry(t, remImg, tagBtn.Bounds)
	tt.ClickAt(tagBtn.Bounds.Center())
	if mode.Peek() != quotapool.DisplayUsed || len(changes) != 2 || changes[1] != quotapool.DisplayUsed {
		t.Fatalf("second click did not switch back to DisplayUsed: mode=%v changes=%v", mode.Peek(), changes)
	}
	if _, ok := tt.AccessByRole(ui.RoleText, "92%"); !ok || !tt.HasExactText("Used") {
		t.Fatal("expected returning to DisplayUsed mode to display Used and 92%")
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

	if !testkit.ImagesEqual(noTick, nanTick) {
		t.Fatal("NaN Elapsed should render identically to nil Elapsed (no reference tick)")
	}
	if testkit.ImagesEqual(noTick, used42) {
		t.Fatal("finite Elapsed=42 must paint a visible reference tick on the bar track")
	}
	if testkit.ImagesEqual(used42, rem42) {
		t.Fatal("at Remaining=50, switching DisplayUsed (tick 42%) to DisplayRemaining (tick 58%) must move the reference tick")
	}
	if testkit.ImagesEqual(noTick, tick0) || testkit.ImagesEqual(noTick, tick100) || testkit.ImagesEqual(tick0, tick100) {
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
