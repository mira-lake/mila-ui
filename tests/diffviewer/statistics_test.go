package diffviewer_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			diffviewer.DiffStats(c, diffviewer.DiffStatsOptions{Label: "Changes", Status: tc.status})
		}, 280, 90)
		tt.SetLocale("en")
		a, ok := tt.AccessByRole(ui.RoleGroup, "Changes")
		if !ok || a.Value != tc.want || a.Description == "" {
			t.Fatalf("status %v: %+v", tc.status, a)
		}
		before := builds
		tt.Advance(time.Minute)
		if builds != before || tt.FramePending() {
			t.Fatal("statistics started work")
		}
	}
}

func TestStatisticsExactDetailsKeyboardAndIndependentOwners(t *testing.T) {
	shown, reversed := true, false
	counts := []uint64{18446744073709551615, 5}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			order := []int{0, 1}
			if reversed {
				order = []int{1, 0}
			}
			for _, i := range order {
				if !shown && i == 0 {
					continue
				}
				diffviewer.DiffStats(c.Key(i), diffviewer.DiffStatsOptions{Label: fmt.Sprintf("Change %d", i), Added: counts[i], Deleted: 7, Status: diffviewer.StatsPartial, Variant: diffviewer.StatsBar})
			}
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
	copy, _ := tt.AccessByRole(ui.RoleButton, "Copy exact counts")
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
	reversed = true
	counts[0] = 13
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
	shown = false
	tt.Frame()
	shown = true
	tt.Frame()
	tt.Frame()
}

func TestStatisticsLayoutThemesAndSigns(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{160, 390, 1280} {
			for variant := diffviewer.StatsNumbers; variant <= diffviewer.StatsCompact; variant++ {
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					ui.Column(c).FillWidth().Children(func() {
						for i, n := range [][2]uint64{{0, 0}, {100, 0}, {0, 100}, {1, 1}, {18446744073709551615, 18446744073709551615}} {
							diffviewer.DiffStats(c.Key(i), diffviewer.DiffStatsOptions{Label: fmt.Sprint(i), Added: n[0], Deleted: n[1], Status: diffviewer.StatsComplete, Variant: variant})
						}
					})
				}, width, 300)
				for i := range 5 {
					a, ok := tt.Access(fmt.Sprint(i))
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
		tt := ui.NewTester(func(c *ui.Context) {
			diffviewer.DiffStats(c, diffviewer.DiffStatsOptions{Label: "Changes", Added: 999, Deleted: 888, Status: status, Variant: diffviewer.StatsBar})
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
	palette := theme.Theme(false)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(palette)
		diffviewer.DiffStats(c, diffviewer.DiffStatsOptions{Added: 1, Deleted: 1, Status: diffviewer.StatsComplete, Variant: diffviewer.StatsBar})
	}, 120, 50)
	green, red := false, false
	im := tt.Image()
	for y := im.Bounds().Min.Y; y < im.Bounds().Max.Y; y++ {
		for x := im.Bounds().Min.X; x < im.Bounds().Max.X; x++ {
			p := im.RGBAAt(x, y)
			green = green || (p.R == palette.Success.R && p.G == palette.Success.G && p.B == palette.Success.B)
			red = red || (p.R == palette.Danger.R && p.G == palette.Danger.G && p.B == palette.Danger.B)
		}
	}
	if !green || !red {
		t.Fatal("small mixed change lost a nonzero direction in its overview")
	}
}
