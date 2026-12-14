package toolbar_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	h := testkit.New(b, func() {
		toolbar.Toolbar(nil, groups, toolbar.Options{Width: width})
	}, testkit.WithSize(float32(max(320, int(width))), 240), testkit.WithReduceMotion(true))
	tt := h.Tester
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
		current := ui.NewSignal(small)
		width := ui.NewSignal[float32](700)
		groups := []toolbar.Group{{Items: []toolbar.Item{
			{ID: "run", Label: "Run background process", Icon: icons.Play(), ShowLabel: true, Pinned: true},
		}}}
		h := testkit.New(t, func() {
			ui.Themed(current).Children(func() {
				ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
					toolbar.Toolbar(nil, groups, toolbar.Options{Size: size, MoreLabel: prop.Str("More")})
				})
			})
		}, testkit.WithSize(760, 300), testkit.WithReduceMotion(true))
		tt := h.Tester
		settleLayout(t, tt)
		full := mustAccess(t, tt, ui.RoleButton, "Run background process").Bounds.W
		width.Set(full)
		current.Set(large)
		tt.Frame()
		settleLayout(t, tt)
		compact := mustAccess(t, tt, ui.RoleButton, "Run background process")
		if compact.Bounds.W != size.Height() || compact.Bounds.W >= full {
			t.Fatalf("size %d: compact width = %g, full = %g", size, compact.Bounds.W, full)
		}
		if _, more := tt.AccessByRole(ui.RoleMenuButton, "More"); more {
			t.Fatalf("size %d: More appeared with no folded actions", size)
		}
		width.Set(size.Height())
		tt.Frame()
		settleLayout(t, tt)
		if got := mustAccess(t, tt, ui.RoleButton, "Run background process").Bounds.W; got != size.Height() {
			t.Fatalf("size %d: icon width = %g, available %g", size, got, size.Height())
		}
		width.Set(size.Height() - 1)
		tt.Frame()
		settleLayout(t, tt)
		mustClick(t, tt, "More")
		mustAccess(t, tt, ui.RoleMenuItem, "Run background process")
		width.Set(full)
		current.Set(small)
		tt.Frame()
		settleLayout(t, tt)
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
	rev := ui.NewSignal(0)
	width := ui.NewSignal[float32](600)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
			toolbar.Toolbar(nil, func() []toolbar.Group {
				_ = rev.Get()
				return groups
			}, toolbar.Options{Label: prop.Str("Actions"), Chrome: true, MoreLabel: prop.Str("More")})
		})
	}, testkit.WithSize(640, 180), testkit.WithReduceMotion(true))
	tt := h.Tester
	settleLayout(t, tt)

	// Measure the content-wrapped row including Chrome insets, divider and item spacing.
	barX := mustAccess(t, tt, ui.RoleToolbar, "Actions").Bounds.X
	saveBounds := mustAccess(t, tt, ui.RoleButton, "Save").Bounds
	redoBounds := mustAccess(t, tt, ui.RoleButton, "Redo").Bounds
	mixedWidth := (redoBounds.X + redoBounds.W - barX) + (saveBounds.X - barX)
	saveWidth := saveBounds.W
	iconWidth := mustAccess(t, tt, ui.RoleButton, "Undo").Bounds.W
	iconsWidth := mixedWidth - saveWidth + iconWidth
	for i := range groups[1].Items {
		groups[1].Items[i].ShowLabel = true
	}
	rev.Set(1)
	for _, tc := range []struct{ budget, wantSave float32 }{
		{mixedWidth, saveWidth},
		{iconsWidth, iconWidth},
		{mixedWidth, saveWidth},
	} {
		width.Set(tc.budget)
		tt.Frame()
		settleLayout(t, tt)
		if got := mustAccess(t, tt, ui.RoleButton, "Save").Bounds.W; got != tc.wantSave {
			t.Fatalf("budget %g: Save width = %g, want %g", tc.budget, got, tc.wantSave)
		}
		for _, label := range []string{"Undo", "Redo"} {
			if got := mustAccess(t, tt, ui.RoleButton, label).Bounds.W; got != iconWidth {
				t.Fatalf("budget %g: %s width = %g, want %g", tc.budget, label, got, iconWidth)
			}
		}
		if _, more := tt.AccessByRole(ui.RoleMenuButton, "More"); more {
			t.Fatalf("budget %g: More appeared with every action inline", tc.budget)
		}
	}

	// Once a command folds, the icon row also needs a gap and the More button.
	groups[0].Items = append(groups[0].Items, toolbar.Item{ID: "settings", Label: "Document settings"})
	rev.Set(2)
	width.Set(iconsWidth + 4 + iconWidth)
	tt.Frame()
	settleLayout(t, tt)
	for _, label := range []string{"Save", "Undo", "Redo"} {
		mustAccess(t, tt, ui.RoleButton, label)
	}
	mustClick(t, tt, "More")
	mustAccess(t, tt, ui.RoleMenuItem, "Document settings")
	width.Set(iconsWidth + 4 + iconWidth - 0.25)
	tt.Frame()
	settleLayout(t, tt)
	mustAccess(t, tt, ui.RoleButton, "Undo")
	mustAccess(t, tt, ui.RoleMenuItem, "Redo")
}

func TestToolbarFitAccountsForIconAndSubtleBadgeWidths(t *testing.T) {
	cases := []struct {
		name  string
		label string
		bo    badge.Item
	}{
		{
			name:  "IconOnly",
			label: "Verified",
			bo:    badge.Item{Icon: icons.Check(), Tone: badge.BadgeSuccess, Label: "Verified"},
		},
		{
			name:  "IconCount",
			label: "Alerts",
			bo:    badge.Item{Icon: icons.Bell(), Count: 12, Tone: badge.BadgeDanger},
		},
		{
			name:  "IconText",
			label: "Tier",
			bo:    badge.Item{Icon: icons.Star(), Text: "PRO", Tone: badge.BadgeBrand},
		},
		{
			name:  "SubtleText",
			label: "Channel",
			bo:    badge.Item{Text: "BETA", Tone: badge.BadgeAccent, Subtle: true},
		},
	}

	measureRendered := func(t *testing.T, label string, bo badge.Item) float32 {
		t.Helper()
		boCopy := bo
		groups := []toolbar.Group{{ID: "g", Items: []toolbar.Item{
			{ID: "act", Label: label, Icon: icons.Sparkles(), ShowLabel: true, Badge: &boCopy},
		}}}
		h := testkit.New(t, func() {
			toolbar.Toolbar(nil, groups, toolbar.Options{Label: prop.Str("Tools"), Width: 500, MoreLabel: prop.Str("More")})
		}, testkit.WithSize(560, 120), testkit.WithReduceMotion(true))
		return mustAccess(t, h.Tester, ui.RoleButton, label).Bounds.W
	}

	if got, dot := measureRendered(t, "Verified", badge.Item{Icon: icons.Check(), Tone: badge.BadgeSuccess}), measureRendered(t, "Verified", badge.Item{Dot: true, Tone: badge.BadgeSuccess}); got < dot+7 {
		t.Fatalf("pure-icon badge button width = %g, want >= dot width %g + 7", got, dot)
	}
	if got, plain := measureRendered(t, "Alerts", badge.Item{Icon: icons.Bell(), Count: 12, Tone: badge.BadgeDanger}), measureRendered(t, "Alerts", badge.Item{Count: 12, Tone: badge.BadgeDanger}); got < plain+10 {
		t.Fatalf("icon+count badge button width = %g, want >= count width %g + 10", got, plain)
	}
	if got, plain := measureRendered(t, "Tier", badge.Item{Icon: icons.Star(), Text: "PRO", Tone: badge.BadgeBrand}), measureRendered(t, "Tier", badge.Item{Text: "PRO", Tone: badge.BadgeBrand}); got < plain+10 {
		t.Fatalf("icon+text badge button width = %g, want >= text width %g + 10", got, plain)
	}
	if got, solid := measureRendered(t, "Channel", badge.Item{Text: "BETA", Tone: badge.BadgeAccent, Subtle: true}), measureRendered(t, "Channel", badge.Item{Text: "BETA", Tone: badge.BadgeAccent}); got < solid+1.5 {
		t.Fatalf("subtle+text badge button width = %g, want >= solid width %g + 1.5", got, solid)
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bo := tc.bo
			groups := []toolbar.Group{{ID: "g", Items: []toolbar.Item{
				{ID: "act", Label: tc.label, Icon: icons.Sparkles(), ShowLabel: true, Badge: &bo},
			}}}
			width := ui.NewSignal[float32](500)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
					toolbar.Toolbar(nil, groups, toolbar.Options{Label: prop.Str("Tools"), MoreLabel: prop.Str("More")})
				})
			}, testkit.WithSize(560, 180), testkit.WithReduceMotion(true))
			tt := h.Tester
			settleLayout(t, tt)

			btn := mustAccess(t, tt, ui.RoleButton, tc.label)
			renderedW := btn.Bounds.W

			// At exact rendered width, the item stays inline without overflowing or squeezing badge text.
			width.Set(renderedW)
			tt.Frame()
			settleLayout(t, tt)
			inlineBtn := mustAccess(t, tt, ui.RoleButton, tc.label)
			if inlineBtn.Bounds.X+inlineBtn.Bounds.W > renderedW+0.5 {
				t.Fatalf("inline button %+v overflowed toolbar width %g", inlineBtn.Bounds, renderedW)
			}
			if _, more := tt.AccessByRole(ui.RoleMenuButton, "More"); more {
				t.Fatalf("unexpected More trigger at exact fitted width %g", renderedW)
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
			width.Set(renderedW - 2)
			tt.Frame()
			settleLayout(t, tt)
			if _, stillInline := tt.AccessByRole(ui.RoleButton, tc.label); stillInline {
				t.Fatalf("item stayed inline and overflowed tight width %g (rendered %g)", renderedW-2, renderedW)
			}
			mustClick(t, tt, "More")
			mustAccess(t, tt, ui.RoleMenuItem, tc.label)
		})
	}
}
