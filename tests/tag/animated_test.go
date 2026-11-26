package tag_test

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleAnimatedItems() []tag.AnimatedItem {
	return []tag.AnimatedItem{
		{ID: "search", Label: "Code Search", Icon: icons.Search()},
		{ID: "terminal", Label: "Terminal", Icon: icons.Terminal()},
		{ID: "git", Label: "Git Worktree", Icon: icons.GitBranch()},
		{ID: "browser", Label: "Web Browser", Icon: icons.Globe()},
		{ID: "sql", Label: "SQL Query", Icon: icons.Database()},
		{ID: "patch", Label: "Code Patch", Icon: icons.FileCode()},
		{ID: "tests", Label: "Test Runner", Icon: icons.Zap()},
		{ID: "audit", Label: "Policy Audit", Icon: icons.Shield()},
	}
}

func TestAnimatedTagsTransferClearAndHostOwnership(t *testing.T) {
	items := append(sampleAnimatedItems(),
		tag.AnimatedItem{ID: "", Label: "Ignored empty ID"},
		tag.AnimatedItem{ID: "search", Label: "Duplicate ID ignored"},
		tag.AnimatedItem{ID: "locked", Label: "Locked Core", Disabled: true},
	)
	selected := []string{"search", "locked"}
	var snapshots [][]string
	customClears := 0
	useCustomClear := false

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Padding(16).Width(520).Children(func() {
			var onClear func()
			if useCustomClear {
				onClear = func() { customClears++ }
			}
			c.Key("animated-tags")
			tag.AnimatedTags(c, &selected, items, tag.AnimatedTagsOptions{
				ShowClear:    true,
				OnClear:      onClear,
				ReduceMotion: true,
				OnChange: func(next []string) {
					// Mutate the snapshot to prove host state is isolated.
					snapshots = append(snapshots, slices.Clone(next))
					if len(next) > 0 {
						next[0] = "corrupted"
					}
				},
			})
		})
	}, 560, 420)
	tt.SetLocale("en")

	if tt.HasText("Ignored empty ID") || tt.HasText("Duplicate ID ignored") {
		t.Fatal("empty or duplicate ID items were rendered")
	}

	// Click Available tag -> transfers into Selected.
	if err := tt.Click("Add Terminal"); err != nil {
		t.Fatalf("click Add Terminal: %v", err)
	}
	if !slices.Equal(selected, []string{"search", "locked", "terminal"}) {
		t.Fatalf("selected = %v, want [search locked terminal]", selected)
	}
	if len(snapshots) != 1 || !slices.Equal(snapshots[0], []string{"search", "locked", "terminal"}) {
		t.Fatalf("unexpected OnChange snapshot: %v", snapshots)
	}

	// Click Selected tag -> transfers back to Available.
	if err := tt.Click("Remove Code Search"); err != nil {
		t.Fatalf("click Remove Code Search: %v", err)
	}
	if !slices.Equal(selected, []string{"locked", "terminal"}) {
		t.Fatalf("selected after remove = %v, want [locked terminal]", selected)
	}

	// Individually disabled selected tag resists removal.
	_ = tt.Click("Remove Locked Core")
	if !slices.Equal(selected, []string{"locked", "terminal"}) {
		t.Fatalf("disabled item was removed: %v", selected)
	}

	// Custom OnClear intercepts Clear without mutating host state.
	useCustomClear = true
	tt.Frame()
	if err := tt.Click("Clear"); err != nil {
		t.Fatalf("click custom Clear: %v", err)
	}
	if customClears != 1 || !slices.Equal(selected, []string{"locked", "terminal"}) {
		t.Fatalf("custom OnClear did not intercept: clears=%d selected=%v", customClears, selected)
	}

	// Default Clear removes all unlocked selected items while preserving locked ones.
	useCustomClear = false
	tt.Frame()
	if err := tt.Click("Clear"); err != nil {
		t.Fatalf("click default Clear: %v", err)
	}
	if !slices.Equal(selected, []string{"locked"}) {
		t.Fatalf("default Clear did not preserve locked item: %v", selected)
	}

	// Selecting every remaining item displays the Available empty state.
	for _, id := range []string{"search", "terminal", "git", "browser", "sql", "patch", "tests", "audit"} {
		selected = append(selected, id)
	}
	tt.Frame()
	if !tt.HasText("All tags are selected") {
		t.Fatal("missing Available empty hint when all items selected")
	}

	// Clearing host selection completely displays Selected empty state and hides Clear.
	selected = nil
	tt.Frame()
	if !tt.HasText("Click tags below to add them here") {
		t.Fatal("missing Selected empty hint when no items selected")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Clear"); ok {
		t.Fatal("Clear button stayed mounted while Selected is empty")
	}
}

func TestAnimatedTagsMultiLineWrapReflowRapidClickAndIdleZeroFrames(t *testing.T) {
	items := sampleAnimatedItems()
	selected := []string{"search", "terminal", "git", "browser"}
	changes := 0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Padding(16).Width(300).Children(func() {
			c.Key("wrap-tags")
			tag.AnimatedTags(c, &selected, items, tag.AnimatedTagsOptions{
				ShowClear: true,
				OnChange:  func(_ []string) { changes++ },
			})
		})
	}, 340, 460)
	tt.SetLocale("en")

	// At rest after mount, zero frames should remain pending.
	if tt.FramePending() {
		t.Fatal("AnimatedTags left FramePending true at initial rest")
	}

	// Verify multi-line wrapping actually occurred across the 300-DIP width.
	first, ok1 := tt.AccessByRole(ui.RoleButton, "Remove Code Search")
	last, ok2 := tt.AccessByRole(ui.RoleButton, "Remove Web Browser")
	if !ok1 || !ok2 {
		t.Fatalf("missing selected items: ok1=%v ok2=%v", ok1, ok2)
	}
	if last.Bounds.Y <= first.Bounds.Y+4 {
		t.Fatalf("expected multi-line flex wrap in Selected: first=%+v last=%+v", first.Bounds, last.Bounds)
	}

	// Remove the first item on row 1 so siblings reflow across lines.
	if err := tt.Click("Remove Code Search"); err != nil {
		t.Fatal(err)
	}
	if !tt.FramePending() {
		t.Fatal("expected active transition frames after tag transfer")
	}

	// Mid-flight sample shows progressive animation, and exiting ghosts stay
	// input-inert so clicking rapid transfers never triggers duplicate removal.
	mid0 := bytes.Clone(tt.Image().Pix)
	tt.Advance(45 * time.Millisecond)
	mid1 := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(mid0, mid1) {
		t.Fatal("no visual transition observed across 45ms mid-reflow")
	}

	// Click directly where Code Search just exited while its soft-focus ghost
	// is still fading out; input passes through the inert ghost without
	// re-removing Code Search, and clicking another Available tag mid-flight succeeds.
	if err := tt.Click("Add SQL Query"); err != nil {
		t.Fatalf("mid-flight add SQL Query failed: %v", err)
	}
	tt.Advance(140 * time.Millisecond)
	// Rapidly click Code Search back into Selected while transitions are still active.
	if err := tt.Click("Add Code Search"); err != nil {
		t.Fatalf("rapid re-add Code Search failed: %v", err)
	}
	tt.Advance(30 * time.Millisecond)
	if err := tt.Click("Remove Terminal"); err != nil {
		t.Fatalf("rapid remove Terminal failed: %v", err)
	}

	// Settle completely and verify exact host truth and zero idle frames.
	tt.Advance(800 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("AnimatedTags kept scheduling frames after settling")
	}
	want := []string{"git", "browser", "sql", "search"}
	if !slices.Equal(selected, want) {
		t.Fatalf("selected after rapid transfers = %v, want %v", selected, want)
	}
	if changes != 4 {
		t.Fatalf("OnChange fired %d times, want 4", changes)
	}
}

func TestAnimatedTagsKeyboardFocusContinuityAndDelete(t *testing.T) {
	items := sampleAnimatedItems()[:4]
	selected := []string{"search", "terminal"}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Width(480).Children(func() {
			c.Key("kbd-tags")
			tag.AnimatedTags(c, &selected, items, tag.AnimatedTagsOptions{
				ReduceMotion: true,
			})
		})
	}, 520, 320)
	tt.SetLocale("en")

	// Tab to first Selected tag and remove with Delete -> focus continues to next Selected tag.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Remove Code Search") {
		t.Fatal("expected initial Tab focus on Remove Code Search")
	}
	tt.Key(0, ui.KeyDelete)
	if !slices.Equal(selected, []string{"terminal"}) {
		t.Fatalf("Delete did not remove focused selected tag: %v", selected)
	}
	if !tt.Focused("Remove Terminal") {
		t.Fatal("focus did not advance to remaining selected tag Remove Terminal")
	}

	// Remove the last Selected tag with Backspace -> focus follows it to Available.
	tt.Key(0, ui.KeyBackspace)
	if len(selected) != 0 {
		t.Fatalf("Backspace did not remove last selected tag: %v", selected)
	}
	if !tt.Focused("Add Terminal") {
		t.Fatal("focus did not follow emptied selection to Add Terminal in Available")
	}

	// Press Enter on Available tag -> adds it back and advances focus to next Available tag.
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(selected, []string{"terminal"}) {
		t.Fatalf("Enter did not add Available tag: %v", selected)
	}
	if !tt.Focused("Add Git Worktree") {
		t.Fatal("focus did not advance to next Available tag after adding Terminal")
	}
}

func TestAnimatedTagsLongLabelsCJKRTLDisabledHiddenAndThemes(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			selected := []string{"cjk"}
			disabled := false
			ancestorDisabled := false
			hidden := false
			items := []tag.AnimatedItem{
				{ID: "cjk", Label: "多行弹性换行与超长中文能力标签校验测试项"},
				{ID: "long", Label: "Extremely Long Workspace Capability Name That Must Truncate Cleanly"},
				{ID: "short", Label: "RTL Item"},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(a.Theme)
				ui.Column(c).Fill().Padding(12).Background(a.Theme.Background).Disabled(ancestorDisabled).Hidden(hidden).Children(func() {
					c.Key("theme-tags")
					tag.AnimatedTags(c, &selected, items, tag.AnimatedTagsOptions{
						ShowClear: true,
						Disabled:  disabled,
					})
				})
			}, 260, 360)
			tt.SetDirection(ui.RightToLeft)

			// Long label must stay inside the 260 DIP viewport bounds.
			info, ok := tt.AccessByRole(ui.RoleButton, "移除 多行弹性换行与超长中文能力标签校验测试项")
			if !ok || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > 260 {
				t.Fatalf("long CJK tag overflowed narrow RTL container: %+v ok=%v", info.Bounds, ok)
			}

			// OLED resting tray preserves pure #000000 background.
			if mode == theme.AppearanceBlack {
				px := tt.Image().RGBAAt(int(info.Bounds.X), int(info.Bounds.Y+info.Bounds.H+8))
				if px.R != 0 || px.G != 0 || px.B != 0 {
					t.Fatalf("OLED tray surface not pure black: %+v", px)
				}
			}

			// Disabled ancestor blocks clicks cleanly.
			ancestorDisabled = true
			tt.Frame()
			_ = tt.Click("添加 RTL Item")
			if slices.Contains(selected, "short") {
				t.Fatal("disabled ancestor allowed tag transfer")
			}

			// System ReduceMotion snaps immediately with zero pending frames.
			ancestorDisabled = false
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			if err := tt.Click("添加 RTL Item"); err != nil {
				t.Fatalf("RTL click failed: %v", err)
			}
			if !slices.Contains(selected, "short") || tt.FramePending() {
				t.Fatalf("system ReduceMotion did not snap cleanly: selected=%v pending=%v", selected, tt.FramePending())
			}

			// Hidden route and window hidden settle with zero pending frames.
			hidden = true
			tt.Frame()
			tt.SetWindowHidden(true)
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("hidden AnimatedTags kept frames pending")
			}
		})
	}

	// Nil selected pointer renders disabled safely without panicking.
	tt := ui.NewTester(func(c *ui.Context) {
		tag.AnimatedTags(c, nil, sampleAnimatedItems(), tag.AnimatedTagsOptions{ShowClear: true})
	}, 400, 200)
	tt.SetLocale("en")
	if info, ok := tt.AccessByRole(ui.RoleButton, "Add Code Search"); !ok || !info.Disabled {
		t.Fatalf("nil selected did not render disabled: %+v ok=%v", info, ok)
	}
}
