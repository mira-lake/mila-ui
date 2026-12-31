package diffviewer_test

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStatisticsCopyReceiptFollowsCountSnapshot(t *testing.T) {
	counts := diffviewer.DiffCounts{Added: 12, Deleted: 3, Status: diffviewer.StatsComplete}
	snapshot := ui.NewSignal(counts)
	tt := tester(t, func() {
		diffviewer.DiffStats(snapshot.Get, diffviewer.DiffStatsOptions{Label: prop.Str("Changes"), Variant: diffviewer.StatsCompact})
	}, 360, 180)
	tt.SetLocale("en")
	for _, label := range []string{"Changes", "Copy exact counts"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if copy, ok := tt.AccessByRole(ui.RoleButton, "Copy exact counts"); !ok || copy.Description != "Copied" || tt.Clipboard() != "+12 −3" {
		t.Fatalf("initial copy: button %+v, clipboard %q", copy, tt.Clipboard())
	}
	counts.Status = diffviewer.StatsPartial
	snapshot.Set(counts)
	tt.Frame()
	if copy, ok := tt.AccessByRole(ui.RoleButton, "Copy lower bounds"); !ok || copy.Description != "" {
		t.Fatalf("changed snapshot inherited the previous receipt: %+v", copy)
	}
	tt.FailClipboard(errors.New("write refused"))
	if err := tt.Click("Copy lower bounds"); err != nil {
		t.Fatal(err)
	}
	if copy, ok := tt.AccessByRole(ui.RoleButton, "Copy lower bounds"); !ok || copy.Description != "Copy failed" || tt.Clipboard() != "+12 −3" {
		t.Fatalf("refused copy: button %+v, clipboard %q", copy, tt.Clipboard())
	}
	tt.FailClipboard(nil)
	if err := tt.Click("Copy lower bounds"); err != nil {
		t.Fatal(err)
	}
	if copy, ok := tt.AccessByRole(ui.RoleButton, "Copy lower bounds"); !ok || copy.Description != "Copied" || tt.Clipboard() != "≥ +12 −3" {
		t.Fatalf("retried copy: button %+v, clipboard %q", copy, tt.Clipboard())
	}
}

func TestStandaloneStatisticsFactsAndIdle(t *testing.T) {
	for _, tc := range []struct {
		status diffviewer.StatsStatus
		want   string
	}{
		{diffviewer.StatsComplete, "+0 −0"}, {diffviewer.StatsPartial, "+0 −0"},
		{diffviewer.StatsUnknown, "Unknown"}, {diffviewer.StatsPending, "Counting"},
		{diffviewer.StatsBinary, "Binary"}, {diffviewer.StatsUncountable, "Uncountable"}, {255, "Unknown"},
	} {
		builds := 0
		tt := tester(t, func() {
			builds++
			diffviewer.DiffStats(diffviewer.DiffCounts{Status: tc.status}, diffviewer.DiffStatsOptions{Label: prop.Str("Changes")})
		}, 280, 90)
		tt.SetLocale("en")
		a, ok := tt.AccessByRole(ui.RoleGroup, "Changes")
		if !ok || a.Value != tc.want || a.Description == "" {
			t.Fatalf("status %v: %+v", tc.status, a)
		}
		before := builds
		tt.Advance(time.Minute)
		if builds != before || tt.FrameRequested() {
			t.Fatal("statistics started work")
		}
	}
}

func TestStatisticsExactDetailsKeyboardAndIndependentOwners(t *testing.T) {
	order := ui.NewSignalFunc([]int{0, 1}, nil)
	counts := []*ui.Signal[uint64]{ui.NewSignal(uint64(18446744073709551615)), ui.NewSignal(uint64(5))}
	tt := tester(t, func() {
		ui.Column().Children(func() {
			ui.For(order, func(i int) int { return i }, func(i int) {
				diffviewer.DiffStats(func() diffviewer.DiffCounts {
					return diffviewer.DiffCounts{Added: counts[i].Get(), Deleted: 7, Status: diffviewer.StatsPartial}
				}, diffviewer.DiffStatsOptions{Label: prop.Str(fmt.Sprintf("Change %d", i)), Variant: diffviewer.StatsBar})
			})
		})
	}, 280, 200)
	tt.SetLocale("en")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Partial counts (at least): 18,446,744,073,709,551,615 additions, 7 deletions") {
		t.Fatal("Enter did not reveal exact uint64 counts")
	}
	a, _ := tt.AccessByRole(ui.RoleButton, "Change 0")
	if a.Value != "+18446744073709551615 −7" || !a.Expanded {
		t.Fatalf("exact accessible value missing: %+v", a)
	}
	tt.Key(0, ui.KeyTab)
	copy, _ := tt.AccessByRole(ui.RoleButton, "Copy lower bounds")
	if !copy.Focused {
		t.Fatalf("copy is not keyboard reachable: %+v", copy)
	}
	tt.Key(0, ui.KeyEnter)
	if tt.Clipboard() != "≥ +18446744073709551615 −7" {
		t.Fatal("copy lost exact digits")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Partial counts (at least): 18,446,744,073,709,551,615 additions, 7 deletions") {
		t.Fatal("Escape did not dismiss")
	}
	order.Set([]int{1, 0})
	counts[0].Set(13)
	tt.Frame()
	a, _ = tt.AccessByRole(ui.RoleButton, "Change 0")
	if !a.Focused || !strings.Contains(a.Value, "13") {
		t.Fatalf("stable identity lost focus/value: %+v", a)
	}
	tt.Key(0, ui.KeySpace)
	if !tt.HasText("Partial counts (at least): 13 additions, 7 deletions") {
		t.Fatal("Space did not reveal new value")
	}
	b, _ := tt.AccessByRole(ui.RoleButton, "Change 1")
	if b.Expanded {
		t.Fatal("sibling disclosure leaked")
	}
	order.Set([]int{1})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy lower bounds"); ok {
		t.Fatal("unmounted owner left a popup action")
	}
	counts[0].Set(16)
	order.Set([]int{1, 0})
	tt.Frame()
	a, ok := tt.AccessByRole(ui.RoleButton, "Change 0")
	if !ok || a.Expanded || a.Value != "+16 −7" {
		t.Fatalf("remounted trigger retained old state: %+v", a)
	}
	for _, label := range []string{"Change 0", "Copy lower bounds"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if got := tt.Clipboard(); got != "≥ +16 −7" {
		t.Fatalf("remounted copy = %q, want ≥ +16 −7", got)
	}
}

func TestStatisticsLayoutThemesAndSigns(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{160, 390, 1280} {
			for variant := diffviewer.StatsNumbers; variant <= diffviewer.StatsCompact; variant++ {
				tt := tester(t, func() {
					ui.Current().SetTheme(theme.Theme(dark))
					ui.Column().Style(st.Width(st.Fill)).Children(func() {
						for i, n := range [][2]uint64{{0, 0}, {100, 0}, {0, 100}, {1, 1}, {18446744073709551615, 18446744073709551615}} {
							diffviewer.DiffStats(diffviewer.DiffCounts{Added: n[0], Deleted: n[1], Status: diffviewer.StatsComplete}, diffviewer.DiffStatsOptions{Label: prop.Str(fmt.Sprint(i)), Variant: variant})
						}
					})
				}, float32(width), 300)
				for i := range 5 {
					a, ok := tt.AccessNamed(fmt.Sprint(i))
					if !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width)+1 {
						t.Fatalf("clipped readout: dark=%t width=%d variant=%d %+v", dark, width, variant, a)
					}
				}
			}
		}
	}
}

func TestStatisticsUnavailableFactsCannotCopyForgedCounts(t *testing.T) {
	for _, status := range []diffviewer.StatsStatus{diffviewer.StatsUnknown, diffviewer.StatsPending, diffviewer.StatsBinary, diffviewer.StatsUncountable, 255} {
		tt := tester(t, func() {
			diffviewer.DiffStats(diffviewer.DiffCounts{Added: 999, Deleted: 888, Status: status}, diffviewer.DiffStatsOptions{Label: prop.Str("Changes"), Variant: diffviewer.StatsBar})
		}, 280, 220)
		tt.SetLocale("en")
		tt.Click("Changes")
		a, ok := tt.AccessByRole(ui.RoleButton, "Copy exact counts")
		if !ok || !a.Disabled {
			t.Fatalf("unknown counts can be copied: %+v", a)
		}
		tt.Click("Copy exact counts")
		if tt.Clipboard() != "" {
			t.Fatal("unavailable reading exported supplied count fields")
		}
	}
}

func TestStatisticsSmallMixedChangeShowsBothDirections(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			palette := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true}).Theme
			tok := theme.TokensFor(palette)
			counts := diffviewer.DiffCounts{Added: 1, Deleted: 1, Status: diffviewer.StatsComplete}
			snapshot := ui.NewSignal(counts)
			tt := tester(t, func() {
				ui.Current().SetTheme(palette)
				diffviewer.DiffStats(snapshot.Get, diffviewer.DiffStatsOptions{Label: prop.Str("Changes"), Variant: diffviewer.StatsBar})
			}, 120, 50)
			a, ok := tt.AccessByRole(ui.RoleButton, "Changes")
			if !ok {
				t.Fatal("missing statistics trigger")
			}
			check := func(wants ...st.Color) {
				t.Helper()
				im := tt.Image()
				for i, want := range wants {
					p := im.RGBAAt(int(a.Bounds.X)+6+i*7, int(a.Bounds.Y)+12)
					if p.R != want.R || p.G != want.G || p.B != want.B {
						t.Fatalf("cell %d: %v, want %v", i, p, want)
					}
				}
			}
			check(tok.Diff.AddedText, tok.Diff.DeletedText, tok.Border.Base)
			counts.Status = diffviewer.StatsPending
			snapshot.Set(counts)
			tt.Frame()
			check(tok.Border.Strong, tok.Border.Base, tok.Border.Strong)
		})
	}
}

func TestDiffStatsPendingAlternatesOnBlack(t *testing.T) {
	counts := ui.NewSignal(diffviewer.DiffCounts{Status: diffviewer.StatsComplete})
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme)
		diffviewer.DiffStats(counts.Get, diffviewer.DiffStatsOptions{Label: prop.Str("Changes"), Variant: diffviewer.StatsBar})
	}, 120, 50)
	trigger := buttonCenter(t, tt, "Changes")
	x, y := int(trigger.X), int(trigger.Y)
	empty := tt.Image().RGBAAt(x, y)
	counts.Set(diffviewer.DiffCounts{Status: diffviewer.StatsPending})
	tt.Frame()
	im := tt.Image()
	for i := range 5 {
		got := im.RGBAAt(x+(i-2)*7, y)
		if (got != empty) != (i%2 == 0) {
			t.Fatalf("pending cell %d: %v, empty cell: %v", i, got, empty)
		}
	}
}

func TestStatisticsCompactThresholdsKeepExactFacts(t *testing.T) {
	counts := diffviewer.DiffCounts{Status: diffviewer.StatsComplete}
	snapshot := ui.NewSignal(counts)
	tt := tester(t, func() {
		diffviewer.DiffStats(snapshot.Get, diffviewer.DiffStatsOptions{Label: prop.Str("Changes"), Variant: diffviewer.StatsCompact})
	}, 340, 220)
	tt.SetLocale("en")
	for _, tc := range []struct {
		n    uint64
		want string
	}{
		{0, "0"}, {999, "999"}, {1_000, "1k"}, {999_999, "999k"},
		{1_000_000, "1M"}, {999_999_999, "999M"},
		{1_000_000_000, "1G"}, {999_999_999_999, "999G"},
		{1_000_000_000_000, "1T"}, {999_999_999_999_999, "999T"},
		{1_000_000_000_000_000, "1P"}, {999_999_999_999_999_999, "999P"},
		{1_000_000_000_000_000_000, "1E"}, {math.MaxUint64, "18E"},
	} {
		counts.Added, counts.Deleted = tc.n, tc.n
		snapshot.Set(counts)
		tt.Frame()
		texts := tt.Texts()
		if !slices.Contains(texts, "+"+tc.want) || !slices.Contains(texts, "−"+tc.want) {
			t.Fatalf("compact %d: %v", tc.n, texts)
		}
		a, ok := tt.AccessByRole(ui.RoleButton, "Changes")
		want := fmt.Sprintf("+%d −%d", tc.n, tc.n)
		if !ok || a.Value != want || a.Description != fmt.Sprintf("Complete counts: %d additions, %d deletions", tc.n, tc.n) {
			t.Fatalf("exact facts %d: %+v", tc.n, a)
		}
		if err := tt.Click("Changes"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("Copy exact counts"); err != nil {
			t.Fatal(err)
		}
		if tt.Clipboard() != want {
			t.Fatalf("copy %d: %q", tc.n, tt.Clipboard())
		}
		tt.Key(0, ui.KeyEscape)
	}
}

func TestStatisticsLocalizedStatusSemantics(t *testing.T) {
	for _, language := range []string{"en", "zh-Hans"} {
		for _, variant := range []diffviewer.StatsVariant{diffviewer.StatsNumbers, diffviewer.StatsBar, diffviewer.StatsCompact} {
			counts := diffviewer.DiffCounts{Added: math.MaxUint64, Deleted: 7}
			snapshot := ui.NewSignal(counts)
			tt := tester(t, func() {
				diffviewer.DiffStats(snapshot.Get, diffviewer.DiffStatsOptions{Label: prop.Str("Changes"), Variant: variant})
			}, 340, 220)
			tt.SetLocale(language)
			for _, tc := range []struct {
				status diffviewer.StatsStatus
				en, zh string
			}{
				{diffviewer.StatsUnknown, "Unknown", "未知"},
				{diffviewer.StatsPending, "Counting", "统计中"},
				{diffviewer.StatsBinary, "Binary", "二进制"},
				{diffviewer.StatsUncountable, "Uncountable", "不可计数"},
				{255, "Unknown", "未知"},
			} {
				counts.Status = tc.status
				snapshot.Set(counts)
				tt.Frame()
				want := tc.en
				if language == "zh-Hans" {
					want = tc.zh
				}
				role := ui.RoleButton
				if variant == diffviewer.StatsNumbers {
					role = ui.RoleGroup
				}
				a, ok := tt.AccessByRole(role, "Changes")
				if !ok || a.Value != want || a.Description != want {
					t.Fatalf("%s/%d/%d: %+v, want %q", language, variant, tc.status, a, want)
				}
				if variant != diffviewer.StatsNumbers {
					if err := tt.Click("Changes"); err != nil {
						t.Fatal(err)
					}
					copyLabel := "Copy exact counts"
					if language == "zh-Hans" {
						copyLabel = "复制精确计数"
					}
					copy, ok := tt.AccessByRole(ui.RoleButton, copyLabel)
					if !ok || !copy.Disabled {
						t.Fatalf("%s/%d/%d copy: %+v", language, variant, tc.status, copy)
					}
					tt.Key(0, ui.KeyEscape)
				}
			}
		}
	}
}

func TestStatisticsFiveCellMagnitudeAndOverflow(t *testing.T) {
	palette := theme.Theme(false)
	tok := theme.TokensFor(palette)
	counts := diffviewer.DiffCounts{Status: diffviewer.StatsComplete}
	snapshot := ui.NewSignal(counts)
	tt := tester(t, func() {
		ui.Current().SetTheme(palette)
		diffviewer.DiffStats(snapshot.Get, diffviewer.DiffStatsOptions{Label: prop.Str("Changes"), Variant: diffviewer.StatsBar})
	}, 120, 50)
	for _, tc := range []struct {
		added, deleted uint64
		cells          string
	}{
		{0, 0, "....."}, {1, 0, "+...."}, {0, 1, "-...."},
		{3, 0, "++..."}, {9, 0, "++..."}, {10, 0, "+++.."},
		{31, 0, "++++."}, {99, 0, "++++."}, {100, 0, "+++++"},
		{1, 1, "+-..."}, {30, 10, "+++-."},
		{math.MaxUint64, 0, "+++++"}, {0, math.MaxUint64, "-----"},
		{math.MaxUint64, 1, "++++-"}, {1, math.MaxUint64, "+----"},
		{1 << 63, 1 << 63, "+++--"}, {math.MaxUint64, math.MaxUint64, "+++--"},
	} {
		counts.Added, counts.Deleted = tc.added, tc.deleted
		snapshot.Set(counts)
		tt.Frame()
		a, ok := tt.AccessByRole(ui.RoleButton, "Changes")
		if !ok || a.Bounds.W != 43 || a.Bounds.H != 24 {
			t.Fatalf("five-cell geometry changed: %+v", a)
		}
		im := tt.Image()
		for i, sign := range tc.cells {
			want := tok.Border.Base
			switch sign {
			case '+':
				want = tok.Diff.AddedText
			case '-':
				want = tok.Diff.DeletedText
			}
			p := im.RGBAAt(int(a.Bounds.X)+6+i*7, int(a.Bounds.Y)+12)
			if p.R != want.R || p.G != want.G || p.B != want.B {
				t.Fatalf("+%d −%d cell %d: %v, want %v (%s)", tc.added, tc.deleted, i, p, want, tc.cells)
			}
		}
	}
}

func TestStatisticsCopyChecksOwnerOnRelease(t *testing.T) {
	disabled := ui.NewSignal(false)
	tt := tester(t, func() {
		parent := ui.Column().Style(st.Size(st.Fill))
		parent.Children(func() {
			diffviewer.DiffStats(diffviewer.DiffCounts{
				Status: diffviewer.StatsComplete, Added: 5,
			}, diffviewer.DiffStatsOptions{
				Label: prop.Str("Changes"), Variant: diffviewer.StatsBar,
			})
		})
		parent.Disabled(disabled)
	}, 550, 400)
	tt.SetLocale("en")
	if err := tt.Click("Changes"); err != nil {
		t.Fatal(err)
	}
	r, ok := tt.Find("Copy exact counts")
	if !ok {
		t.Fatal("missing copy action")
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	disabled.Set(true)
	tt.Release(ui.Point{X: x, Y: y})
	if got := tt.Clipboard(); got != "" {
		t.Fatalf("release on a disabled owner copied %q", got)
	}
}

func TestStatisticsLiveDisclosureAndCopy(t *testing.T) {
	counts := diffviewer.DiffCounts{Added: 12, Deleted: 7, Status: diffviewer.StatsComplete}
	variant := ui.NewSignal(diffviewer.StatsBar)
	hidden := ui.NewSignal(false)
	snapshot := ui.NewSignal(counts)
	tt := tester(t, func() {
		ui.Column().Hidden(hidden).Children(func() {
			ui.DynamicOn(variant.Get, func(v diffviewer.StatsVariant) {
				diffviewer.DiffStats(snapshot.Get, diffviewer.DiffStatsOptions{Label: prop.Str("Changes"), Variant: v})
			})
		})
	}, 340, 240)
	tt.SetLocale("en")
	if err := tt.Click("Changes"); err != nil {
		t.Fatal(err)
	}
	counts.Added, counts.Deleted, counts.Status = math.MaxUint64, math.MaxUint64, diffviewer.StatsPartial
	snapshot.Set(counts)
	tt.Frame()
	if !tt.HasText("Partial counts (at least): 18,446,744,073,709,551,615 additions, 18,446,744,073,709,551,615 deletions") {
		t.Fatal("open detail retained replaced facts")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if tt.Clipboard() != "≥ +18446744073709551615 −18446744073709551615" {
		t.Fatal("keyboard copy retained old count/status")
	}
	counts.Status = diffviewer.StatsBinary
	snapshot.Set(counts)
	tt.Frame()
	a, ok := tt.AccessByRole(ui.RoleButton, "Copy exact counts")
	if !ok || !a.Disabled {
		t.Fatalf("replacement unavailable status retained enabled copy: %+v", a)
	}
	counts.Added, counts.Deleted, counts.Status = 0, 0, diffviewer.StatsPartial
	snapshot.Set(counts)
	hidden.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy lower bounds"); ok {
		t.Fatal("hidden owner retained an accessible copy action")
	}
	hidden.Set(false)
	tt.Frame()
	tt.Frame() // Position the popover after the anchor returns to view.
	if popup, ok := tt.AccessByRole(ui.RoleButton, "Copy lower bounds"); !ok || popup.Disabled {
		t.Fatal("showing the trigger did not restore its disclosure")
	}
	if err := tt.Click("Copy lower bounds"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "≥ +0 −0" {
		t.Fatal("partial zero copy lost its lower bound after hide/show")
	}
	tt.Key(0, ui.KeyEscape)
	a, _ = tt.AccessByRole(ui.RoleButton, "Changes")
	if a.Expanded || !a.Focused {
		t.Fatalf("Escape did not restore trigger focus: %+v", a)
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		tt.Key(0, key)
		a, _ = tt.AccessByRole(ui.RoleButton, "Changes")
		if !a.Expanded {
			t.Fatalf("%v activation did not open exactly once: %+v", key, a)
		}
		tt.Key(0, key)
		a, _ = tt.AccessByRole(ui.RoleButton, "Changes")
		if a.Expanded {
			t.Fatalf("%v activation did not close exactly once: %+v", key, a)
		}
	}
	tt.Click("Changes")
	counts.Status = diffviewer.StatsComplete
	snapshot.Set(counts)
	variant.Set(diffviewer.StatsNumbers)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy exact counts"); ok {
		t.Fatal("numbers variant retained a detail action")
	}
	a, ok = tt.AccessByRole(ui.RoleGroup, "Changes")
	if !ok || a.Value != "+0 −0" || a.Focusable {
		t.Fatalf("numbers variant is not a current noninteractive group: %+v", a)
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		tt.Key(0, key)
		if _, ok := tt.AccessByRole(ui.RoleButton, "Copy exact counts"); ok {
			t.Fatal("numbers variant retained trigger activation")
		}
	}
}

// BenchmarkDiffStatsWarmFrame measures steady-state warm frames in the software renderer.
func BenchmarkDiffStatsWarmFrame(b *testing.B) {
	for _, tc := range []struct {
		name    string
		variant diffviewer.StatsVariant
		rows    int
		open    bool
	}{
		{"numbers-30", diffviewer.StatsNumbers, 30, false},
		{"bar-30", diffviewer.StatsBar, 30, false},
		{"compact-30", diffviewer.StatsCompact, 30, false},
		{"compact-open", diffviewer.StatsCompact, 1, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			tt := tester(b, func() {
				ui.Column().Children(func() {
					for range tc.rows {
						diffviewer.DiffStats(diffviewer.DiffCounts{
							Added: math.MaxUint64, Deleted: 7, Status: diffviewer.StatsPartial,
						}, diffviewer.DiffStatsOptions{
							Label: prop.Str("Changes"), Variant: tc.variant,
						})
					}
				})
			}, 340, 900)
			tt.SetLocale("en")
			if tc.open {
				if err := tt.Click("Changes"); err != nil {
					b.Fatal(err)
				}
			}
			tt.Advance(time.Second)
			tt.Frame()
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

func TestStatisticsDetailsCloseWhenTriggerBecomesNumbers(t *testing.T) {
	counts := diffviewer.DiffCounts{Added: 12, Deleted: 7, Status: diffviewer.StatsComplete}
	variant := ui.NewSignal(diffviewer.StatsBar)
	tt := tester(t, func() {
		ui.DynamicOn(variant.Get, func(v diffviewer.StatsVariant) {
			diffviewer.DiffStats(counts, diffviewer.DiffStatsOptions{Label: prop.Str("Changes"), Variant: v})
		})
	}, 340, 240)
	tt.SetLocale("en")
	if err := tt.Click("Changes"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RolePopup, ""); !ok {
		t.Fatal("opening statistics did not mount a popup")
	}
	variant.Set(diffviewer.StatsNumbers)
	tt.Frame()
	variant.Set(diffviewer.StatsCompact)
	tt.Frame()
	trigger, ok := tt.AccessByRole(ui.RoleButton, "Changes")
	if !ok || trigger.Expanded {
		t.Fatalf("returning to an interactive variant reopened a dismissed disclosure: %+v", trigger)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy exact counts"); ok {
		t.Fatal("copy action returned without reopening the detail")
	}
}

func TestStatisticsEscapeUsesFocusedPopup(t *testing.T) {
	tt := tester(t, func() {
		ui.Row().Style(st.Gap(60)).Children(func() {
			for i, label := range []string{"First change", "Second change"} {
				diffviewer.DiffStats(diffviewer.DiffCounts{
					Added: uint64(i + 1), Status: diffviewer.StatsComplete,
				}, diffviewer.DiffStatsOptions{
					Label: prop.Str(label), Variant: diffviewer.StatsCompact,
				})
			}
			ui.Button("Destination")
		})
	}, 500, 260)
	tt.SetLocale("en")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	second, ok := tt.AccessByRole(ui.RoleButton, "Second change")
	if !ok || !second.Focused {
		t.Fatalf("Tab did not reach the second trigger: %+v", second)
	}
	tt.Key(0, ui.KeySpace)
	tt.Key(ui.Shift, ui.KeyTab)
	copy, ok := tt.AccessByRole(ui.RoleButton, "Copy exact counts")
	if !ok || !copy.Focused {
		t.Fatalf("reverse Tab did not focus the first popup's copy action: %+v", copy)
	}
	tt.Key(0, ui.KeyEscape)
	first, _ := tt.AccessByRole(ui.RoleButton, "First change")
	second, _ = tt.AccessByRole(ui.RoleButton, "Second change")
	if first.Expanded || !first.Focused || !second.Expanded {
		t.Fatalf("Escape did not close only the focused popup and restore its trigger: first %+v, second %+v", first, second)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	copy, ok = tt.AccessByRole(ui.RoleButton, "Copy exact counts")
	if !ok || !copy.Focused {
		t.Fatalf("Tab did not focus the remaining popup's copy action: %+v", copy)
	}
	if err := tt.Click("Destination"); err != nil {
		t.Fatal(err)
	}
	destination, _ := tt.AccessByRole(ui.RoleButton, "Destination")
	second, _ = tt.AccessByRole(ui.RoleButton, "Second change")
	if !destination.Focused || second.Expanded {
		t.Fatalf("outside press did not close the second popup and focus its destination: destination %+v, second %+v", destination, second)
	}
}

func TestStatisticsClosesWhenDisabledOrWindowHidden(t *testing.T) {
	for _, hideWindow := range []bool{false, true} {
		disabled := ui.NewSignal(false)
		tt := tester(t, func() {
			ui.Column().Disabled(disabled).Children(func() {
				diffviewer.DiffStats(diffviewer.DiffCounts{Added: 8, Status: diffviewer.StatsComplete}, diffviewer.DiffStatsOptions{Label: prop.Str("Changes"), Variant: diffviewer.StatsBar})
			})
		}, 300, 220)
		tt.SetLocale("en")
		if err := tt.Click("Changes"); err != nil {
			t.Fatal(err)
		}
		if _, ok := tt.AccessNamed("Copy exact counts"); !ok {
			t.Fatal("details did not open")
		}
		if hideWindow {
			tt.SetWindowHidden(true)
			tt.SetWindowHidden(false)
		} else {
			disabled.Set(true)
			tt.Frame()
			if _, ok := tt.AccessNamed("Copy exact counts"); ok {
				t.Error("disabled owner retained an accessible copy action")
			}
			disabled.Set(false)
		}
		tt.Frame()
		if trigger, _ := tt.AccessNamed("Changes"); trigger.Expanded {
			t.Errorf("hide window=%t: statistics detail remained expanded", hideWindow)
		}
	}
}

func TestStatisticsClosesWhenTriggerScrollsAway(t *testing.T) {
	scroll := ui.NewScrollState()
	tt := tester(t, func() {
		ui.ScrollView().Style(st.Size(st.Fill)).Scrollbars(false).TrackScroll(scroll).Children(func() {
			diffviewer.DiffStats(diffviewer.DiffCounts{Added: 8, Status: diffviewer.StatsComplete}, diffviewer.DiffStatsOptions{Label: prop.Str("Changes"), Variant: diffviewer.StatsCompact})
			ui.Box().Style(st.Height(600)).Style(st.Shrink(0))
		})
	}, 300, 200)
	tt.SetLocale("en")
	if err := tt.Click("Changes"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Copy exact counts") {
		t.Fatal("copy action did not take focus")
	}
	scroll.ScrollTo(0, scroll.MaxY())
	tt.Frame()
	if _, open := tt.AccessNamed("Copy exact counts"); open || scroll.Y() == 0 {
		t.Fatalf("scrolled disclosure: open=%v scroll=%g", open, scroll.Y())
	}
	scroll.ScrollTo(0, 0)
	tt.Frame()
	if trigger, ok := tt.AccessNamed("Changes"); !ok || trigger.Expanded {
		t.Fatal("scrolling back reopened the disclosure")
	}
}

func TestStatisticsInvalidCountWidthUsesNaturalWidth(t *testing.T) {
	size := ui.NewSignal(float32(0))
	var width float32
	tt := tester(t, func() {
		ui.Row().Children(func() {
			ui.DynamicOn(size.Get, func(cw float32) {
				diffviewer.DiffStats(diffviewer.DiffCounts{Added: 5, Deleted: 10, Status: diffviewer.StatsComplete}, diffviewer.DiffStatsOptions{CountWidth: cw})
			})
			ui.Text("Next")
		})
	}, 440, 160)
	baseline, ok := tt.Find("Next")
	if !ok {
		t.Fatal("sibling of default statistics missing")
	}
	for _, width = range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		size.Set(width)
		tt.Frame()
		got, ok := tt.Find("Next")
		if !ok || got != baseline {
			t.Fatalf("count width %v placed sibling at %+v, want %+v", width, got, baseline)
		}
	}
}

func TestStatisticsPopoverShortWindowScrollsReachable(t *testing.T) {
	tt := tester(t, func() {
		ui.Column().Style(st.Size(st.Fill)).Style(st.Justify(st.Center), st.Align(st.Center)).Children(func() {
			diffviewer.DiffStats(diffviewer.DiffCounts{
				Added:   1234,
				Deleted: 567,
				Status:  diffviewer.StatsComplete,
			}, diffviewer.DiffStatsOptions{
				Label:   prop.Str("Changes"),
				Variant: diffviewer.StatsCompact,
			})
		})
	}, 360, 120)
	tt.SetLocale("en")
	if err := tt.Click("Changes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Complete counts: 1,234 additions, 567 deletions") {
		t.Fatalf("short-window popover lost exact counts: texts=%v", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	copyBtn, ok := tt.AccessByRole(ui.RoleButton, "Copy exact counts")
	if !ok || !copyBtn.Focused {
		t.Fatalf("short-window copy button not reachable via keyboard: ok=%v btn=%+v", ok, copyBtn)
	}
	tt.Key(0, ui.KeyEnter)
	if got := tt.Clipboard(); got != "+1234 −567" {
		t.Fatalf("short-window copy clipboard = %q, want +1234 −567", got)
	}
}

func TestStatisticsDescriptionOnceAcrossPopup(t *testing.T) {
	for _, variant := range []diffviewer.StatsVariant{diffviewer.StatsBar, diffviewer.StatsCompact} {
		tt := tester(t, func() {
			diffviewer.DiffStats(diffviewer.DiffCounts{Status: diffviewer.StatsComplete, Added: 12, Deleted: 3}, diffviewer.DiffStatsOptions{Label: prop.Str("Changes"), Variant: variant})
		}, 340, 220)
		tt.SetLocale("en")
		check := func() {
			t.Helper()
			a, ok := tt.AccessByRole(ui.RoleButton, "Changes")
			if !ok || a.Description != "Complete counts: 12 additions, 3 deletions" {
				t.Fatalf("variant %d description %q", variant, a.Description)
			}
		}
		check()
		if err := tt.Click("Changes"); err != nil {
			t.Fatal(err)
		}
		if _, ok := tt.AccessNamed("Copy exact counts"); !ok {
			t.Fatal("statistics popup did not open")
		}
		check()
		tt.Key(0, ui.KeyEscape)
		check()
	}
}

func TestPartialStatsAccessibleDescription(t *testing.T) {
	for _, v := range []diffviewer.StatsVariant{diffviewer.StatsNumbers, diffviewer.StatsBar, diffviewer.StatsCompact} {
		tt := tester(t, func() {
			diffviewer.DiffStats(diffviewer.DiffCounts{Status: diffviewer.StatsPartial, Added: 12, Deleted: 3}, diffviewer.DiffStatsOptions{Variant: v, Label: prop.Str("Changes")})
		}, 440, 130)
		tt.SetLocale("en")
		role := ui.RoleButton
		if v == diffviewer.StatsNumbers {
			role = ui.RoleGroup
		}
		a, ok := tt.AccessByRole(role, "Changes")
		if !ok || !strings.Contains(a.Description, "at least") {
			t.Errorf("variant %v: %+v", v, a)
		}
	}
}

func TestStatisticsCopyFocusClearsClip(t *testing.T) {
	tt := tester(t, func() {
		diffviewer.DiffStats(diffviewer.DiffCounts{Added: 1280, Deleted: 3, Status: diffviewer.StatsComplete}, diffviewer.DiffStatsOptions{Label: prop.Str("Changes"), Variant: diffviewer.StatsCompact})
	}, 360, 220)
	tt.SetLocale("en")
	clickEditingTool(t, tt, "Changes")
	tt.Frame()
	before := tt.Image()
	tt.Key(0, ui.KeyTab)
	btn, ok := tt.AccessByRole(ui.RoleButton, "Copy exact counts")
	if !ok || !btn.Focused {
		t.Fatal("copy not focused")
	}
	after := tt.Image()
	b := btn.Bounds
	x := int(b.X + b.W/2)
	visible := false
	for y := int(b.Y+b.H) - 4; y <= int(b.Y+b.H)+4; y++ {
		visible = visible || before.RGBAAt(x, y) != after.RGBAAt(x, y)
	}
	if !visible {
		t.Fatalf("missing bottom focus edge at %v", b)
	}
}
