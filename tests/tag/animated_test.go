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
		ui.Column(c).Padding(16).Width(320).Children(func() {
			c.Key("wrap-tags")
			tag.AnimatedTags(c, &selected, items, tag.AnimatedTagsOptions{
				ShowClear: true,
				OnChange:  func(_ []string) { changes++ },
			})
		})
	}, 360, 460)
	tt.SetLocale("en")

	// At rest after mount, zero frames should remain pending.
	if tt.FramePending() {
		t.Fatal("AnimatedTags left FramePending true at initial rest")
	}

	// Verify multi-line wrapping actually occurred across the 320-DIP width:
	// row 1 holds Code Search + Terminal, row 2 holds Git Worktree + Web Browser.
	search0, ok1 := tt.AccessByRole(ui.RoleButton, "Remove Code Search")
	term0, ok2 := tt.AccessByRole(ui.RoleButton, "Remove Terminal")
	git0, ok3 := tt.AccessByRole(ui.RoleButton, "Remove Git Worktree")
	browser0, ok4 := tt.AccessByRole(ui.RoleButton, "Remove Web Browser")
	if !ok1 || !ok2 || !ok3 || !ok4 {
		t.Fatalf("missing selected items: ok=%v,%v,%v,%v", ok1, ok2, ok3, ok4)
	}
	if term0.Bounds.Y != search0.Bounds.Y || term0.Bounds.X <= search0.Bounds.X+4 {
		t.Fatalf("expected Terminal beside Code Search on row 1: search=%+v term=%+v", search0.Bounds, term0.Bounds)
	}
	if git0.Bounds.Y <= search0.Bounds.Y+4 || browser0.Bounds.Y <= search0.Bounds.Y+4 {
		t.Fatalf("expected multi-line flex wrap in Selected: search=%+v git=%+v browser=%+v", search0.Bounds, git0.Bounds, browser0.Bounds)
	}

	// 1. Remove the trailing row-2 item (Web Browser) so its blurred ghost fades
	// out in trailing empty space; clicking its old physical coordinates strictly
	// inside the 180ms exit window must be completely ignored.
	if err := tt.Click("Remove Web Browser"); err != nil {
		t.Fatal(err)
	}
	if !tt.FramePending() {
		t.Fatal("expected active transition frames after tag transfer")
	}
	if !slices.Equal(selected, []string{"search", "terminal", "git"}) || changes != 1 {
		t.Fatalf("after removing browser: selected=%v changes=%d", selected, changes)
	}
	ghostX := browser0.Bounds.X + browser0.Bounds.W/2
	ghostY := browser0.Bounds.Y + browser0.Bounds.H/2
	tt.Advance(45 * time.Millisecond)
	tt.ClickAt(ghostX, ghostY)
	tt.Advance(45 * time.Millisecond) // 90ms < 180ms exit duration
	tt.ClickAt(ghostX, ghostY)
	if !slices.Equal(selected, []string{"search", "terminal", "git"}) || changes != 1 {
		t.Fatalf("clicking exiting ghost inside 180ms mutated state: selected=%v changes=%d", selected, changes)
	}

	// 2. Remove the first item on row 1 (Code Search) to force both same-row
	// horizontal reflow (Terminal slides left) and cross-row promotion (Git Worktree
	// glides upward from row 2 to row 1).
	if err := tt.Click("Remove Code Search"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(selected, []string{"terminal", "git"}) || changes != 2 {
		t.Fatalf("after removing search: selected=%v changes=%d", selected, changes)
	}

	// Sample progressive animation mid-flight strictly inside the 180ms exit window.
	mid0 := bytes.Clone(tt.Image().Pix)
	tt.Advance(45 * time.Millisecond)
	mid1 := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(mid0, mid1) {
		t.Fatal("no visual transition observed across 45ms mid-reflow")
	}
	termMid, okT := tt.AccessByRole(ui.RoleButton, "Remove Terminal")
	gitMid, okG := tt.AccessByRole(ui.RoleButton, "Remove Git Worktree")
	if !okT || !okG {
		t.Fatalf("missing reflowing siblings at 45ms: okT=%v okG=%v", okT, okG)
	}
	// Verify smooth continuous displacement mid-flight (moving toward target, not frozen).
	if termMid.Bounds.X >= term0.Bounds.X-2 {
		t.Fatalf("Terminal did not move left mid-flight: before=%+v mid=%+v", term0.Bounds, termMid.Bounds)
	}
	if gitMid.Bounds.Y >= git0.Bounds.Y-2 {
		t.Fatalf("Git Worktree did not glide upward from row 2 mid-flight: before=%+v mid=%+v", git0.Bounds, gitMid.Bounds)
	}

	// 3. Rapid same-ID round-trip strictly within the 180ms exit window:
	// advance +65ms (110ms total < 180ms exit duration so Code Search's Selected
	// ghost is still fading out while Available siblings have cleared slot 0),
	// re-add Code Search, remove it again at +35ms (145ms < 180ms), then add Policy Audit.
	tt.Advance(65 * time.Millisecond)
	if err := tt.Click("Add Code Search"); err != nil {
		t.Fatalf("mid-exit re-add Code Search failed: %v", err)
	}
	if !slices.Equal(selected, []string{"terminal", "git", "search"}) || changes != 3 {
		t.Fatalf("after mid-exit re-add: selected=%v changes=%d", selected, changes)
	}
	tt.Advance(35 * time.Millisecond)
	if err := tt.Click("Remove Code Search"); err != nil {
		t.Fatalf("rapid second remove Code Search failed: %v", err)
	}
	if !slices.Equal(selected, []string{"terminal", "git"}) || changes != 4 {
		t.Fatalf("after second remove search: selected=%v changes=%d", selected, changes)
	}
	tt.Advance(35 * time.Millisecond)
	if err := tt.Click("Add Policy Audit"); err != nil {
		t.Fatalf("mid-flight add Policy Audit failed: %v", err)
	}
	if !slices.Equal(selected, []string{"terminal", "git", "audit"}) || changes != 5 {
		t.Fatalf("after add Policy Audit: selected=%v changes=%d", selected, changes)
	}

	// Settle completely and verify exact host truth, settled cross-row promotion, and zero idle frames.
	tt.Advance(800 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("AnimatedTags kept scheduling frames after settling")
	}
	termEnd, okTE := tt.AccessByRole(ui.RoleButton, "Remove Terminal")
	gitEnd, okGE := tt.AccessByRole(ui.RoleButton, "Remove Git Worktree")
	if !okTE || !okGE {
		t.Fatalf("missing settled siblings: okTE=%v okGE=%v", okTE, okGE)
	}
	if termEnd.Bounds.X > search0.Bounds.X+1 || gitEnd.Bounds.Y != search0.Bounds.Y {
		t.Fatalf("siblings did not settle onto row 1: search0=%+v termEnd=%+v gitEnd=%+v", search0.Bounds, termEnd.Bounds, gitEnd.Bounds)
	}
	want := []string{"terminal", "git", "audit"}
	if !slices.Equal(selected, want) {
		t.Fatalf("selected after rapid transfers = %v, want %v", selected, want)
	}
	if changes != 5 {
		t.Fatalf("OnChange fired %d times, want 5", changes)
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

func TestOutlineRemoveInkUsesTrayBackdrop(t *testing.T) {
	selected := []string{"search"}
	appearance := theme.Theme(false)
	tok := theme.TokensFor(appearance)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(appearance)
		tag.AnimatedTags(c, &selected, sampleAnimatedItems(), tag.AnimatedTagsOptions{Variant: tag.TagOutline, ReduceMotion: true})
	}, 480, 320)
	tt.SetLocale("en")
	tt.SetScale(3)
	node, ok := tt.AccessByRole(ui.RoleButton, "Remove Code Search")
	if !ok {
		t.Fatal("missing selected item")
	}
	b := node.Bounds
	want := tok.Selection.Text.Mix(tok.Surface.Inset, .24)
	img := tt.Image()
	for y := int(3 * (b.Y + b.H/2 - 6)); y < int(3*(b.Y+b.H/2+6)); y++ {
		for x := int(3 * (b.X + b.W - 22)); x < int(3*(b.X+b.W-6)); x++ {
			p := img.RGBAAt(x, y)
			if p.R == want.R && p.G == want.G && p.B == want.B {
				return
			}
		}
	}
	t.Fatalf("remove glyph missing tray-mixed ink %v in %v, image %v", want, b, img.Bounds())
}
