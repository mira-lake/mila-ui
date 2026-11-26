package toolbar_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

// BenchmarkToolbarNarrow measures the public closed-toolbar frame when almost
// every item folds. Icon-only actions keep text measurement out of the sample.
func BenchmarkToolbarNarrow(b *testing.B) {
	for _, count := range []int{4, 12, 32, 64, 256, 1024} {
		b.Run(fmt.Sprint(count), func(b *testing.B) { benchmarkToolbarFrame(b, count, 4, 76, false) })
	}
}

func BenchmarkToolbarGroupLayout(b *testing.B) {
	for _, tc := range []struct {
		name      string
		groupSize int
		width     float32
		open      bool
	}{
		{"Wide", 4, 1800, false},
		{"WideSingleItemGroups", 1, 1800, false},
		{"NarrowSingleItemGroups", 1, 76, false},
		{"Open", 4, 76, true},
		{"OpenSingleItemGroups", 1, 76, true},
	} {
		b.Run(tc.name, func(b *testing.B) { benchmarkToolbarFrame(b, 32, tc.groupSize, tc.width, tc.open) })
	}
}

func benchmarkToolbarFrame(b *testing.B, count, groupSize int, width float32, open bool) {
	icon := icons.Play()
	groups := make([]toolbar.Group, count/groupSize)
	for i := range groups {
		groups[i].ID = fmt.Sprint(i)
		for j := range groupSize {
			groups[i].Items = append(groups[i].Items, toolbar.Item{ID: fmt.Sprint(groupSize*i + j), Label: "Run", Icon: icon})
		}
	}
	tt := ui.NewTester(func(c *ui.Context) {
		toolbar.Toolbar(c, nil, groups, toolbar.Options{Width: width, ReduceMotion: true})
	}, max(320, int(width)), 240)
	if open {
		trigger, ok := tt.AccessByRole(ui.RoleMenuButton, "")
		if !ok {
			b.Fatal("missing More trigger")
		}
		if err := tt.Click(trigger.Name); err != nil {
			b.Fatal(err)
		}
		if _, ok := tt.AccessByRole(ui.RoleMenu, trigger.Name); !ok {
			b.Fatal("More did not open")
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		tt.Frame()
	}
}

func TestToolbarPinnedLabelFitAfterFontChange(t *testing.T) {
	for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
		small, large := ui.LightTheme(), ui.LightTheme()
		small.FontSize, large.FontSize = 12, 24
		current := small
		width := float32(700)
		groups := []toolbar.Group{{Items: []toolbar.Item{
			{ID: "run", Label: "Run background process", Icon: icons.Play(), ShowLabel: true, Pinned: true},
		}}}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(current)
			toolbar.Toolbar(c, nil, groups, toolbar.Options{Width: width, Size: size, MoreLabel: "More", ReduceMotion: true})
		}, 760, 300)
		full := mustAccess(t, tt, ui.RoleButton, "Run background process").Bounds.W
		width, current = full, large
		tt.Frame()
		compact := mustAccess(t, tt, ui.RoleButton, "Run background process")
		if compact.Bounds.W != size.Height() || compact.Bounds.W >= full {
			t.Fatalf("size %d: compact width = %g, full = %g", size, compact.Bounds.W, full)
		}
		if _, more := tt.AccessByRole(ui.RoleMenuButton, "More"); more {
			t.Fatalf("size %d: More appeared with no folded actions", size)
		}
		width = size.Height() - 1
		tt.Frame()
		mustClick(t, tt, "More")
		mustAccess(t, tt, ui.RoleMenuItem, "Run background process")
		width, current = full, small
		tt.Frame()
		if got := mustAccess(t, tt, ui.RoleButton, "Run background process").Bounds.W; got != full {
			t.Fatalf("size %d: restored width = %g, want %g", size, got, full)
		}
	}
}
