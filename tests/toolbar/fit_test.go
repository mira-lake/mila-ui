package toolbar_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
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
		width = size.Height()
		tt.Frame()
		if got := mustAccess(t, tt, ui.RoleButton, "Run background process").Bounds.W; got != width {
			t.Fatalf("size %d: icon width = %g, available %g", size, got, width)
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

func TestToolbarPinnedLabelsCompactOnlyAsNeeded(t *testing.T) {
	groups := []toolbar.Group{
		{ID: "file", Items: []toolbar.Item{
			{ID: "save", Label: "Save", Icon: icons.Save(), Pinned: true, ShowLabel: true},
		}},
		{ID: "history", Items: []toolbar.Item{
			{ID: "undo", Label: "Undo", Icon: icons.Undo2(), Pinned: true},
			{ID: "redo", Label: "Redo", Icon: icons.Redo2(), Pinned: true},
		}},
	}
	width := float32(600)
	tt := ui.NewTester(func(c *ui.Context) {
		toolbar.Toolbar(c, nil, groups, toolbar.Options{Label: "Actions", Width: width, Chrome: true, MoreLabel: "More", ReduceMotion: true})
	}, 640, 180)

	// The content-wrapped row includes Chrome, the divider and item spacing.
	mixedWidth := mustAccess(t, tt, ui.RoleToolbar, "Actions").Bounds.W
	saveWidth := mustAccess(t, tt, ui.RoleButton, "Save").Bounds.W
	iconWidth := mustAccess(t, tt, ui.RoleButton, "Undo").Bounds.W
	iconsWidth := mixedWidth - saveWidth + iconWidth
	for i := range groups[1].Items {
		groups[1].Items[i].ShowLabel = true
	}
	for _, tc := range []struct{ budget, wantSave float32 }{
		{mixedWidth, saveWidth},
		{iconsWidth, iconWidth},
		{mixedWidth, saveWidth},
	} {
		width = tc.budget
		tt.Frame()
		if got := mustAccess(t, tt, ui.RoleButton, "Save").Bounds.W; got != tc.wantSave {
			t.Fatalf("budget %g: Save width = %g, want %g", width, got, tc.wantSave)
		}
		for _, label := range []string{"Undo", "Redo"} {
			if got := mustAccess(t, tt, ui.RoleButton, label).Bounds.W; got != iconWidth {
				t.Fatalf("budget %g: %s width = %g, want %g", width, label, got, iconWidth)
			}
		}
		if _, more := tt.AccessByRole(ui.RoleMenuButton, "More"); more {
			t.Fatalf("budget %g: More appeared with every action inline", width)
		}
	}

	// Once a command folds, the icon row also needs a gap and the More button.
	groups[0].Items = append(groups[0].Items, toolbar.Item{ID: "settings", Label: "Document settings"})
	width = iconsWidth + 4 + iconWidth
	tt.Frame()
	for _, label := range []string{"Save", "Undo", "Redo"} {
		mustAccess(t, tt, ui.RoleButton, label)
	}
	mustClick(t, tt, "More")
	mustAccess(t, tt, ui.RoleMenuItem, "Document settings")
	width -= 0.25
	tt.Frame()
	mustAccess(t, tt, ui.RoleButton, "Undo")
	mustAccess(t, tt, ui.RoleMenuItem, "Redo")
}

func TestToolbarFitAccountsForIconAndSubtleBadgeWidths(t *testing.T) {
	cases := []struct {
		name  string
		label string
		bo    badge.Options
	}{
		{
			name:  "IconOnly",
			label: "Verified",
			bo:    badge.Options{Icon: icons.Check(), Tone: badge.BadgeSuccess, Label: "Verified"},
		},
		{
			name:  "IconCount",
			label: "Alerts",
			bo:    badge.Options{Icon: icons.Bell(), Count: 12, Tone: badge.BadgeDanger},
		},
		{
			name:  "IconText",
			label: "Tier",
			bo:    badge.Options{Icon: icons.Star(), Text: "PRO", Tone: badge.BadgeBrand},
		},
		{
			name:  "SubtleText",
			label: "Channel",
			bo:    badge.Options{Text: "BETA", Tone: badge.BadgeAccent, Subtle: true},
		},
	}

	measureRendered := func(t *testing.T, label string, bo badge.Options) float32 {
		t.Helper()
		boCopy := bo
		groups := []toolbar.Group{{ID: "g", Items: []toolbar.Item{
			{ID: "act", Label: label, Icon: icons.Sparkles(), ShowLabel: true, Badge: &boCopy},
		}}}
		tt := ui.NewTester(func(c *ui.Context) {
			toolbar.Toolbar(c, nil, groups, toolbar.Options{Label: "Tools", Width: 500, MoreLabel: "More", ReduceMotion: true})
		}, 560, 120)
		return mustAccess(t, tt, ui.RoleButton, label).Bounds.W
	}

	if got, dot := measureRendered(t, "Verified", badge.Options{Icon: icons.Check(), Tone: badge.BadgeSuccess}), measureRendered(t, "Verified", badge.Options{Dot: true, Tone: badge.BadgeSuccess}); got < dot+7 {
		t.Fatalf("pure-icon badge button width = %g, want >= dot width %g + 7", got, dot)
	}
	if got, plain := measureRendered(t, "Alerts", badge.Options{Icon: icons.Bell(), Count: 12, Tone: badge.BadgeDanger}), measureRendered(t, "Alerts", badge.Options{Count: 12, Tone: badge.BadgeDanger}); got < plain+10 {
		t.Fatalf("icon+count badge button width = %g, want >= count width %g + 10", got, plain)
	}
	if got, plain := measureRendered(t, "Tier", badge.Options{Icon: icons.Star(), Text: "PRO", Tone: badge.BadgeBrand}), measureRendered(t, "Tier", badge.Options{Text: "PRO", Tone: badge.BadgeBrand}); got < plain+10 {
		t.Fatalf("icon+text badge button width = %g, want >= text width %g + 10", got, plain)
	}
	if got, solid := measureRendered(t, "Channel", badge.Options{Text: "BETA", Tone: badge.BadgeAccent, Subtle: true}), measureRendered(t, "Channel", badge.Options{Text: "BETA", Tone: badge.BadgeAccent}); got < solid+1.5 {
		t.Fatalf("subtle+text badge button width = %g, want >= solid width %g + 1.5", got, solid)
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bo := tc.bo
			groups := []toolbar.Group{{ID: "g", Items: []toolbar.Item{
				{ID: "act", Label: tc.label, Icon: icons.Sparkles(), ShowLabel: true, Badge: &bo},
			}}}
			width := float32(500)
			tt := ui.NewTester(func(c *ui.Context) {
				toolbar.Toolbar(c, nil, groups, toolbar.Options{Label: "Tools", Width: width, MoreLabel: "More", ReduceMotion: true})
			}, 560, 180)

			btn := mustAccess(t, tt, ui.RoleButton, tc.label)
			renderedW := btn.Bounds.W

			// At exact rendered width, the item stays inline without overflowing or squeezing badge text.
			width = renderedW
			tt.Frame()
			inlineBtn := mustAccess(t, tt, ui.RoleButton, tc.label)
			if inlineBtn.Bounds.X+inlineBtn.Bounds.W > width+0.5 {
				t.Fatalf("inline button %+v overflowed toolbar width %g", inlineBtn.Bounds, width)
			}
			if _, more := tt.AccessByRole(ui.RoleMenuButton, "More"); more {
				t.Fatalf("unexpected More trigger at exact fitted width %g", width)
			}
			if disp := badge.BadgeDisplayText(bo); disp != "" {
				bdgRect, ok := tt.Find(disp)
				if !ok {
					t.Fatalf("missing inline badge text %q", disp)
				}
				if bdgRect.X < inlineBtn.Bounds.X || bdgRect.X+bdgRect.W > inlineBtn.Bounds.X+inlineBtn.Bounds.W+0.5 {
					t.Fatalf("badge %q (%+v) overflowed button (%+v)", disp, bdgRect, inlineBtn.Bounds)
				}
			}

			// Tightening the budget by 2 DIP must fold the item into More rather than overflowing.
			width = renderedW - 2
			tt.Frame()
			if _, stillInline := tt.AccessByRole(ui.RoleButton, tc.label); stillInline {
				t.Fatalf("item stayed inline and overflowed tight width %g (rendered %g)", width, renderedW)
			}
			mustClick(t, tt, "More")
			mustAccess(t, tt, ui.RoleMenuItem, tc.label)
		})
	}
}
