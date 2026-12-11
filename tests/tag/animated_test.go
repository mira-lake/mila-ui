package tag_test

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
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
	selected := ui.NewSignalFunc([]string{"search", "locked"}, slices.Equal)
	var snapshots [][]string
	customClears := 0
	useCustomClear := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Width(520)).Children(func() {
			ui.Show(useCustomClear, func() {
				tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
					ShowClear:    true,
					OnClear:      func() { customClears++ },
					ReduceMotion: true,
					OnChange: func(next []string) {
						snapshots = append(snapshots, slices.Clone(next))
						if len(next) > 0 {
							next[0] = "corrupted"
						}
					},
				})
			}, func() {
				tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
					ShowClear:    true,
					ReduceMotion: true,
					OnChange: func(next []string) {
						snapshots = append(snapshots, slices.Clone(next))
						if len(next) > 0 {
							next[0] = "corrupted"
						}
					},
				})
			})
		})
	}, testkit.WithSize(560, 420), testkit.WithMode(theme.AppearanceDark))
	tt.SetLocale("en")

	if tt.HasText("Ignored empty ID") || tt.HasText("Duplicate ID ignored") {
		t.Fatal("empty or duplicate ID items were rendered")
	}

	// Click Available tag -> transfers into Selected.
	tt.MustClick("Add Terminal")
	if !slices.Equal(selected.Peek(), []string{"search", "locked", "terminal"}) {
		t.Fatalf("selected = %v, want [search locked terminal]", selected.Peek())
	}
	if len(snapshots) != 1 || !slices.Equal(snapshots[0], []string{"search", "locked", "terminal"}) {
		t.Fatalf("unexpected OnChange snapshot: %v", snapshots)
	}

	// Click Selected tag -> transfers back to Available.
	tt.MustClick("Remove Code Search")
	if !slices.Equal(selected.Peek(), []string{"locked", "terminal"}) {
		t.Fatalf("selected after remove = %v, want [locked terminal]", selected.Peek())
	}

	// Individually disabled selected tag resists removal.
	_ = tt.Click("Remove Locked Core")
	if !slices.Equal(selected.Peek(), []string{"locked", "terminal"}) {
		t.Fatalf("disabled item was removed: %v", selected.Peek())
	}

	// Custom OnClear intercepts Clear without mutating host state.
	useCustomClear.Set(true)
	tt.Frame()
	tt.MustClick("Clear")
	if customClears != 1 || !slices.Equal(selected.Peek(), []string{"locked", "terminal"}) {
		t.Fatalf("custom OnClear did not intercept: clears=%d selected=%v", customClears, selected.Peek())
	}

	// Default Clear removes all unlocked selected items while preserving locked ones.
	useCustomClear.Set(false)
	tt.Frame()
	tt.MustClick("Clear")
	if !slices.Equal(selected.Peek(), []string{"locked"}) {
		t.Fatalf("default Clear did not preserve locked item: %v", selected.Peek())
	}

	// Selecting every remaining item displays the Available empty state.
	all := slices.Clone(selected.Peek())
	all = append(all, "search", "terminal", "git", "browser", "sql", "patch", "tests", "audit")
	selected.Set(all)
	tt.Frame()
	if !tt.HasText("All tags are selected") {
		t.Fatal("missing Available empty hint when all items selected")
	}

	// Clearing host selection completely displays Selected empty state and hides Clear.
	selected.Set(nil)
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
	selected := ui.NewSignalFunc([]string{"search", "terminal", "git", "browser"}, slices.Equal)
	changes := 0

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Width(320)).Children(func() {
			tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
				ShowClear: true,
				OnChange:  func(_ []string) { changes++ },
			})
		})
	}, testkit.WithSize(360, 460), testkit.WithMode(theme.AppearanceDark))
	tt.SetLocale("en")

	// At rest after mount, zero frames should remain pending.
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("AnimatedTags left frames pending at initial rest")
	}

	// Verify multi-line wrapping actually occurred across the 320-DIP width:
	// row 1 holds Code Search + Terminal, row 2 holds Git Worktree + Web Browser.
	search0 := tt.MustAccessByRole(ui.RoleButton, "Remove Code Search")
	term0 := tt.MustAccessByRole(ui.RoleButton, "Remove Terminal")
	git0 := tt.MustAccessByRole(ui.RoleButton, "Remove Git Worktree")
	browser0 := tt.MustAccessByRole(ui.RoleButton, "Remove Web Browser")
	if term0.Bounds.Y != search0.Bounds.Y || term0.Bounds.X <= search0.Bounds.X+4 {
		t.Fatalf("expected Terminal beside Code Search on row 1: search=%+v term=%+v", search0.Bounds, term0.Bounds)
	}
	if git0.Bounds.Y <= search0.Bounds.Y+4 || browser0.Bounds.Y <= search0.Bounds.Y+4 {
		t.Fatalf("expected multi-line flex wrap in Selected: search=%+v git=%+v browser=%+v", search0.Bounds, git0.Bounds, browser0.Bounds)
	}

	// 1. Remove the trailing row-2 item (Web Browser) so its blurred ghost fades
	// out in trailing empty space; clicking its old physical coordinates strictly
	// inside the 180ms exit window must be completely ignored.
	tt.MustClick("Remove Web Browser")
	if !tt.FrameRequested() && !tt.Animating() {
		t.Fatal("expected active transition frames after tag transfer")
	}
	if !slices.Equal(selected.Peek(), []string{"search", "terminal", "git"}) || changes != 1 {
		t.Fatalf("after removing browser: selected=%v changes=%d", selected.Peek(), changes)
	}
	ghostPt := ui.Point{
		X: browser0.Bounds.X + browser0.Bounds.W/2,
		Y: browser0.Bounds.Y + browser0.Bounds.H/2,
	}
	tt.Advance(45 * time.Millisecond)
	// Steady reflow frame must never create/rebuild elements (Made == 0).
	tt.AssertBudget("animated tag steady reflow frame", testkit.Budget{
		Made: testkit.Zero,
	}, func() {
		tt.Frame()
	})
	tt.ClickAt(ghostPt)
	tt.Advance(30 * time.Millisecond)
	tt.ClickAt(ghostPt)
	if !slices.Equal(selected.Peek(), []string{"search", "terminal", "git"}) || changes != 1 {
		t.Fatalf("clicking exiting ghost inside 180ms mutated state: selected=%v changes=%d", selected.Peek(), changes)
	}

	// 2. Remove the first item on row 1 (Code Search) to force both same-row
	// horizontal reflow (Terminal slides left) and cross-row promotion (Git Worktree
	// glides upward from row 2 to row 1).
	tt.MustClick("Remove Code Search")
	if !slices.Equal(selected.Peek(), []string{"terminal", "git"}) || changes != 2 {
		t.Fatalf("after removing search: selected=%v changes=%d", selected.Peek(), changes)
	}

	// Sample progressive animation mid-flight strictly inside the 180ms exit window.
	mid0 := bytes.Clone(tt.Image().Pix)
	tt.Advance(45 * time.Millisecond)
	mid1 := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(mid0, mid1) {
		t.Fatal("no visual transition observed across 45ms mid-reflow")
	}
	termMid := tt.MustAccessByRole(ui.RoleButton, "Remove Terminal")
	gitMid := tt.MustAccessByRole(ui.RoleButton, "Remove Git Worktree")
	if termMid.Bounds.X >= term0.Bounds.X-2 {
		t.Fatalf("Terminal did not move left mid-flight: before=%+v mid=%+v", term0.Bounds, termMid.Bounds)
	}
	if gitMid.Bounds.Y >= git0.Bounds.Y-2 {
		t.Fatalf("Git Worktree did not glide upward from row 2 mid-flight: before=%+v mid=%+v", git0.Bounds, gitMid.Bounds)
	}

	// 3. Rapid same-ID round-trip strictly within the 180ms exit window.
	tt.Advance(65 * time.Millisecond)
	tt.MustClick("Add Code Search")
	if !slices.Equal(selected.Peek(), []string{"terminal", "git", "search"}) || changes != 3 {
		t.Fatalf("after mid-exit re-add: selected=%v changes=%d", selected.Peek(), changes)
	}
	tt.Advance(35 * time.Millisecond)
	tt.MustClick("Remove Code Search")
	if !slices.Equal(selected.Peek(), []string{"terminal", "git"}) || changes != 4 {
		t.Fatalf("after second remove search: selected=%v changes=%d", selected.Peek(), changes)
	}
	tt.Advance(35 * time.Millisecond)
	tt.MustClick("Add Policy Audit")
	if !slices.Equal(selected.Peek(), []string{"terminal", "git", "audit"}) || changes != 5 {
		t.Fatalf("after add Policy Audit: selected=%v changes=%d", selected.Peek(), changes)
	}

	// Settle completely and verify exact host truth, settled cross-row promotion, and zero idle frames.
	tt.SettleMotion(2 * time.Second)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("AnimatedTags kept scheduling frames after settling")
	}
	termEnd := tt.MustAccessByRole(ui.RoleButton, "Remove Terminal")
	gitEnd := tt.MustAccessByRole(ui.RoleButton, "Remove Git Worktree")
	if termEnd.Bounds.X > search0.Bounds.X+1 || gitEnd.Bounds.Y != search0.Bounds.Y {
		t.Fatalf("siblings did not settle onto row 1: search0=%+v termEnd=%+v gitEnd=%+v", search0.Bounds, termEnd.Bounds, gitEnd.Bounds)
	}
	want := []string{"terminal", "git", "audit"}
	if !slices.Equal(selected.Peek(), want) {
		t.Fatalf("selected after rapid transfers = %v, want %v", selected.Peek(), want)
	}
	if changes != 5 {
		t.Fatalf("OnChange fired %d times, want 5", changes)
	}

	// Same-row transfer (no tray height change) must be 100% pure paint (Made == 0, Measured == 0).
	tt.MustClick("Remove Terminal")
	tt.Advance(32 * time.Millisecond)
	tt.AssertBudget("animated tag same-row pure paint reflow", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		tt.Frame()
	})
	tt.SettleMotion(2 * time.Second)
}

func TestAnimatedTagsKeyboardFocusContinuityAndDelete(t *testing.T) {
	items := sampleAnimatedItems()[:4]
	selected := ui.NewSignalFunc([]string{"search", "terminal"}, slices.Equal)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Width(480)).Children(func() {
			tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
				ReduceMotion: true,
			})
		})
	}, testkit.WithSize(520, 320), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")

	// Tab to first Selected tag and remove with Delete -> focus continues to next Selected tag.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Remove Code Search") {
		t.Fatal("expected initial Tab focus on Remove Code Search")
	}
	tt.Key(0, ui.KeyDelete)
	tt.Frame()
	if !slices.Equal(selected.Peek(), []string{"terminal"}) {
		t.Fatalf("Delete did not remove focused selected tag: %v", selected.Peek())
	}
	if !tt.Focused("Remove Terminal") {
		t.Fatal("focus did not advance to remaining selected tag Remove Terminal")
	}

	// Remove the last Selected tag with Backspace -> focus follows it to Available.
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if len(selected.Peek()) != 0 {
		t.Fatalf("Backspace did not remove last selected tag: %v", selected.Peek())
	}
	if !tt.Focused("Add Terminal") {
		t.Fatal("focus did not follow emptied selection to Add Terminal in Available")
	}

	// Press Enter on Available tag -> adds it back and advances focus to next Available tag.
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !slices.Equal(selected.Peek(), []string{"terminal"}) {
		t.Fatalf("Enter did not add Available tag: %v", selected.Peek())
	}
	if !tt.Focused("Add Git Worktree") {
		t.Fatal("focus did not advance to next Available tag after adding Terminal")
	}
}

func TestAnimatedTagsLongLabelsCJKRTLDisabledHiddenAndThemes(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			selected := ui.NewSignalFunc([]string{"cjk"}, slices.Equal)
			disabled := ui.NewSignal(false)
			ancestorDisabled := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			items := []tag.AnimatedItem{
				{ID: "cjk", Label: "多行弹性换行与超长中文能力标签校验测试项"},
				{ID: "long", Label: "Extremely Long Workspace Capability Name That Must Truncate Cleanly"},
				{ID: "short", Label: "RTL Item"},
			}
			tt := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Column().
					Style(
						s.Size(s.Fill, s.Fill),
						s.Padding(12),
						s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
					).
					Disabled(ancestorDisabled).
					Hidden(hidden).
					Children(func() {
						tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
							ShowClear:    true,
							DisabledFunc: disabled.Get,
						})
					})
			}, testkit.WithSize(260, 360), testkit.WithMode(mode))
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
			ancestorDisabled.Set(true)
			tt.SettleFrames(2)
			_ = tt.Click("添加 RTL Item")
			if slices.Contains(selected.Peek(), "short") {
				t.Fatal("disabled ancestor allowed tag transfer")
			}

			// System ReduceMotion snaps immediately with zero pending frames.
			ancestorDisabled.Set(false)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.SettleFrames(2)
			tt.MustClick("添加 RTL Item")
			tt.Frame()
			if !slices.Contains(selected.Peek(), "short") || tt.FrameRequested() || tt.Animating() {
				t.Fatalf("system ReduceMotion did not snap cleanly: selected=%v frameRequested=%v animating=%v",
					selected.Peek(), tt.FrameRequested(), tt.Animating())
			}

			// Hidden route and window hidden settle with zero pending frames.
			hidden.Set(true)
			tt.Frame()
			tt.SetWindowHidden(true)
			tt.Frame()
			if tt.FrameRequested() || tt.Animating() {
				t.Fatal("hidden AnimatedTags kept frames pending")
			}
		})
	}

	// Nil selected pointer renders disabled safely without panicking.
	tt := testkit.New(t, func() {
		tag.AnimatedTags(nil, sampleAnimatedItems(), tag.AnimatedTagsOptions{ShowClear: true})
	}, testkit.WithSize(400, 200))
	tt.SetLocale("en")
	if info, ok := tt.AccessByRole(ui.RoleButton, "Add Code Search"); !ok || !info.Disabled {
		t.Fatalf("nil selected did not render disabled: %+v ok=%v", info, ok)
	}
}

func TestOutlineRemoveInkUsesTrayBackdrop(t *testing.T) {
	selected := ui.NewSignalFunc([]string{"search"}, slices.Equal)
	tok := theme.Resolve(theme.AppearanceLight, false)
	tt := testkit.New(t, func() {
		tag.AnimatedTags(selected, sampleAnimatedItems(), tag.AnimatedTagsOptions{Variant: tag.Outline, ReduceMotion: true})
	}, testkit.WithSize(480, 320), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.SetScale(3)
	node := tt.MustAccessByRole(ui.RoleButton, "Remove Code Search")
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
