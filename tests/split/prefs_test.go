package split_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestShellLayoutPrefsJSONRoundTrip(t *testing.T) {
	var zero split.ShellLayoutPrefs
	raw, err := json.Marshal(zero)
	if err != nil {
		t.Fatalf("marshal zero ShellLayoutPrefs: %v", err)
	}
	if string(raw) != "{}" {
		t.Fatalf("zero ShellLayoutPrefs JSON = %s, want {}", raw)
	}

	in := split.ShellLayoutPrefs{
		NavigationWidth:  280,
		ToolWidth:        420,
		NavigationClosed: true,
		ToolClosed:       true,
	}
	raw, err = json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal ShellLayoutPrefs: %v", err)
	}
	text := string(raw)
	for _, want := range []string{
		`"navigation_width":280`,
		`"tool_width":420`,
		`"navigation_closed":true`,
		`"tool_closed":true`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("JSON %s missing %s", text, want)
		}
	}
	var out split.ShellLayoutPrefs
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal ShellLayoutPrefs: %v", err)
	}
	if out != in {
		t.Fatalf("round-trip mismatch: got %+v, want %+v", out, in)
	}

	var partial split.ShellLayoutPrefs
	if err := json.Unmarshal([]byte(`{"navigation_width":310}`), &partial); err != nil {
		t.Fatalf("unmarshal partial: %v", err)
	}
	if partial != (split.ShellLayoutPrefs{NavigationWidth: 310}) {
		t.Fatalf("partial = %+v", partial)
	}
}

func TestSplitLayoutOnWidthCommit(t *testing.T) {
	width := float32(200)
	var commits []float32
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		c.Key("split-commit")
		split.SplitLayout(c, split.Options{
			Width:         600,
			SideWidth:     &width,
			Reset:         240,
			OnWidthCommit: func(w float32) { commits = append(commits, w) },
		}, func() { ui.Text(c, "main") }, func() { ui.Text(c, "side") }).Height(300)
	}, 600, 300)

	r, ok := tt.Find("Divider")
	if !ok {
		t.Fatal("missing divider")
	}

	// Multi-frame drag: live width updates every move, OnWidthCommit fires ONCE on release.
	tt.Press(r.X, 150)
	tt.Move(r.X-20, 150)
	tt.Frame()
	tt.Move(r.X-50, 150)
	tt.Frame()
	tt.Move(r.X-80, 150)
	tt.Frame()
	if width != 280 {
		t.Fatalf("mid-drag width = %v, want 280", width)
	}
	if len(commits) != 0 {
		t.Fatalf("OnWidthCommit fired mid-drag: %v", commits)
	}
	tt.Release(r.X-80, 150)
	tt.Frame()
	if len(commits) != 1 || commits[0] != 280 {
		t.Fatalf("after drag release commits = %v, want [280]", commits)
	}

	// Dragging away and returning to the starting width must NOT fire OnWidthCommit.
	tt.Advance(time.Second)
	r, _ = tt.Find("Divider")
	tt.Press(r.X, 150)
	tt.Move(r.X-40, 150)
	tt.Frame()
	tt.Move(r.X, 150)
	tt.Frame()
	tt.Release(r.X, 150)
	tt.Frame()
	if width != 280 || len(commits) != 1 {
		t.Fatalf("no-op drag fired commit: width=%v commits=%v", width, commits)
	}

	// Canceled drag must roll back width AND must NOT fire OnWidthCommit.
	tt.Advance(time.Second)
	r, _ = tt.Find("Divider")
	tt.Press(r.X, 150)
	tt.Move(r.X-30, 150)
	tt.Frame()
	if width != 310 {
		t.Fatalf("mid-drag width before cancel = %v, want 310", width)
	}
	tt.CancelPress()
	tt.Frame()
	if width != 280 || len(commits) != 1 {
		t.Fatalf("canceled drag did not roll back cleanly: width=%v commits=%v", width, commits)
	}

	// Double-click resets width to 240 and commits ONCE; second double-click at 240 does not commit.
	tt.Advance(time.Second)
	r, _ = tt.Find("Divider")
	tt.ClickAt(r.X, 150)
	tt.ClickAt(r.X, 150)
	tt.Frame()
	if width != 240 || len(commits) != 2 || commits[1] != 240 {
		t.Fatalf("double-click reset: width=%v commits=%v", width, commits)
	}
	tt.Advance(time.Second)
	r, _ = tt.Find("Divider")
	tt.ClickAt(r.X, 150)
	tt.ClickAt(r.X, 150)
	tt.Frame()
	if len(commits) != 2 {
		t.Fatalf("redundant double-click fired commit: %v", commits)
	}

	// Keyboard arrow, Home, End, and Enter each commit once when width changes.
	tt.Key(0, ui.KeyLeft) // RTL side pane: left increases side width by +10 -> 250
	if width != 250 || len(commits) != 3 || commits[2] != 250 {
		t.Fatalf("KeyLeft: width=%v commits=%v", width, commits)
	}
	tt.Key(0, ui.KeyRight) // -> 240
	if width != 240 || len(commits) != 4 || commits[3] != 240 {
		t.Fatalf("KeyRight: width=%v commits=%v", width, commits)
	}
	tt.Key(0, ui.KeyHome) // minPane = 40
	if width != 40 || len(commits) != 5 || commits[4] != 40 {
		t.Fatalf("KeyHome: width=%v commits=%v", width, commits)
	}
	tt.Key(0, ui.KeyHome) // already at minPane -> no commit
	if len(commits) != 5 {
		t.Fatalf("redundant KeyHome fired commit: %v", commits)
	}
	tt.Key(0, ui.KeyEnd) // maxShown = 600 - 1 - 40 = 559
	if width != 559 || len(commits) != 6 || commits[5] != 559 {
		t.Fatalf("KeyEnd: width=%v commits=%v", width, commits)
	}
	tt.Key(0, ui.KeyEnter) // reset to 240
	if width != 240 || len(commits) != 7 || commits[6] != 240 {
		t.Fatalf("KeyEnter: width=%v commits=%v", width, commits)
	}
}

func TestShellLayoutPrefsDragCommitResetAndCollapse(t *testing.T) {
	var prefs split.ShellLayoutPrefs
	var changes []split.ShellLayoutPrefs
	var navCollapsed, toolCollapsed int
	var a2, c1 ui.Handle
	var bA2, bC1 ui.Rect

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		w, _ := c.Size()
		c.Key("shell-prefs")
		split.ShellLayout(c, split.ShellLayoutOptions{
			Width:                w,
			RailWidth:            52,
			Prefs:                &prefs,
			OnPrefsChange:        func(p split.ShellLayoutPrefs) { changes = append(changes, p) },
			NavigationMin:        220,
			NavigationMax:        420,
			ToolMin:              280,
			ToolMax:              600,
			ConversationMin:      320,
			DragCollapse:         true,
			OnNavigationCollapse: func() { navCollapsed++ },
			OnToolCollapse:       func() { toolCollapsed++ },
			CardsClosed:          true,
			ReduceMotion:         true,
		}, split.ShellLayoutSlots{
			NavigationRail: func() { ui.Box(c).Fill() },
			Navigation:     func() { ui.Box(c).Fill().Bind(&a2) },
			Conversation:   func() { ui.Box(c).Fill() },
			Tool:           func() { ui.Box(c).Fill().Bind(&c1) },
		}).FillHeight()
		bA2 = a2.Bounds(c)
		bC1 = c1.Bounds(c)
	}, 1440, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	// Zero-value prefs renders default 260/340 widths without mutating prefs or firing OnPrefsChange.
	if !almostEq(bA2.W, 260) || !almostEq(bC1.W, 340) {
		t.Fatalf("zero-value prefs default widths: A2=%v C1=%v, want 260/340", bA2.W, bC1.W)
	}
	if prefs != (split.ShellLayoutPrefs{}) || len(changes) != 0 {
		t.Fatalf("render mutated zero prefs or fired change: prefs=%+v changes=%v", prefs, changes)
	}

	// Drag A2 across multiple moves: live width updates, OnPrefsChange fires ONCE on release.
	navSeam := bA2.X + bA2.W
	tt.Press(navSeam, 300)
	tt.Move(navSeam+30, 300)
	tt.Frame()
	tt.Move(navSeam+60, 300)
	tt.Frame()
	if !almostEq(prefs.NavigationWidth, 320) {
		t.Fatalf("mid-drag prefs.NavigationWidth = %v, want 320", prefs.NavigationWidth)
	}
	if len(changes) != 0 {
		t.Fatalf("OnPrefsChange fired mid-drag: %+v", changes)
	}
	tt.Release(navSeam+60, 300)
	tt.Frame()
	if len(changes) != 1 || !almostEq(changes[0].NavigationWidth, 320) || changes[0].ToolWidth != 0 || changes[0].NavigationClosed {
		t.Fatalf("after A2 release changes = %+v", changes)
	}

	// Double-click A2 resets to 260 and fires OnPrefsChange ONCE.
	tt.Advance(time.Second)
	navSeam = bA2.X + bA2.W
	tt.ClickAt(navSeam, 300)
	tt.ClickAt(navSeam, 300)
	tt.Frame()
	if !almostEq(prefs.NavigationWidth, 260) || len(changes) != 2 || !almostEq(changes[1].NavigationWidth, 260) {
		t.Fatalf("after A2 double-click reset: prefs=%+v changes=%+v", prefs, changes)
	}

	// Keyboard resize steps on already-focused A2 divider commit once per step.
	tt.Key(0, ui.KeyRight) // 260 -> 270
	if !almostEq(prefs.NavigationWidth, 270) || len(changes) != 3 || !almostEq(changes[2].NavigationWidth, 270) {
		t.Fatalf("after A2 KeyRight: prefs=%+v changes=%+v", prefs, changes)
	}
	tt.Key(0, ui.KeyEnter) // reset -> 260
	if !almostEq(prefs.NavigationWidth, 260) || len(changes) != 4 || !almostEq(changes[3].NavigationWidth, 260) {
		t.Fatalf("after A2 KeyEnter: prefs=%+v changes=%+v", prefs, changes)
	}

	// Drag C1 across multiple moves and release: fires OnPrefsChange ONCE.
	tt.Advance(time.Second)
	toolSeam := bC1.X - 1
	tt.Press(toolSeam, 300)
	tt.Move(toolSeam-40, 300)
	tt.Frame()
	tt.Move(toolSeam-80, 300)
	tt.Frame()
	if len(changes) != 4 {
		t.Fatalf("OnPrefsChange fired mid C1 drag: %+v", changes)
	}
	tt.Release(toolSeam-80, 300)
	tt.Frame()
	if len(changes) != 5 || !almostEq(changes[4].ToolWidth, 420) {
		t.Fatalf("after C1 release changes = %+v", changes)
	}

	// Drag-collapse A2: restores saved width (260), sets NavigationClosed=true, fires OnPrefsChange ONCE.
	tt.Advance(time.Second)
	navSeam = bA2.X + bA2.W
	tt.Press(navSeam, 300)
	tt.Move(10, 300)
	tt.Frame()
	if len(changes) != 5 {
		t.Fatalf("OnPrefsChange fired mid drag-collapse: %+v", changes)
	}
	tt.Release(10, 300)
	tt.Frame()
	if !prefs.NavigationClosed || !almostEq(prefs.NavigationWidth, 260) || navCollapsed != 1 {
		t.Fatalf("A2 drag-collapse state wrong: prefs=%+v navCollapsed=%d", prefs, navCollapsed)
	}
	if len(changes) != 6 || !changes[5].NavigationClosed || !almostEq(changes[5].NavigationWidth, 260) {
		t.Fatalf("A2 drag-collapse changes = %+v", changes)
	}

	// Drag-collapse C1: restores saved width (420), sets ToolClosed=true, fires OnPrefsChange ONCE.
	tt.Advance(time.Second)
	toolSeam = bC1.X - 1
	tt.Press(toolSeam, 300)
	tt.Move(1435, 300)
	tt.Frame()
	tt.Release(1435, 300)
	tt.Frame()
	if !prefs.ToolClosed || !almostEq(prefs.ToolWidth, 420) || toolCollapsed != 1 {
		t.Fatalf("C1 drag-collapse state wrong: prefs=%+v toolCollapsed=%d", prefs, toolCollapsed)
	}
	if len(changes) != 7 || !changes[6].ToolClosed || !almostEq(changes[6].ToolWidth, 420) {
		t.Fatalf("C1 drag-collapse changes = %+v", changes)
	}
}

func TestShellLayoutPrefsDragCollapseWithoutLegacyCollapseCallbacks(t *testing.T) {
	var prefs split.ShellLayoutPrefs
	var changes []split.ShellLayoutPrefs
	var a2 ui.Handle
	var bA2 ui.Rect

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		w, _ := c.Size()
		c.Key("shell-prefs-only")
		split.ShellLayout(c, split.ShellLayoutOptions{
			Width:           w,
			RailWidth:       52,
			Prefs:           &prefs,
			OnPrefsChange:   func(p split.ShellLayoutPrefs) { changes = append(changes, p) },
			NavigationMin:   220,
			ConversationMin: 320,
			DragCollapse:    true,
			CardsClosed:     true,
			ReduceMotion:    true,
		}, split.ShellLayoutSlots{
			NavigationRail: func() { ui.Box(c).Fill() },
			Navigation:     func() { ui.Box(c).Fill().Bind(&a2) },
			Conversation:   func() { ui.Box(c).Fill() },
		}).FillHeight()
		bA2 = a2.Bounds(c)
	}, 1280, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	navSeam := bA2.X + bA2.W
	tt.Press(navSeam, 300)
	tt.Move(10, 300)
	tt.Frame()
	tt.Release(10, 300)
	tt.Frame()

	if !prefs.NavigationClosed || prefs.NavigationWidth != 0 {
		t.Fatalf("prefs-only drag-collapse failed: %+v", prefs)
	}
	if len(changes) != 1 || !changes[0].NavigationClosed || changes[0].NavigationWidth != 0 {
		t.Fatalf("prefs-only drag-collapse changes = %+v", changes)
	}
}

func TestShellLayoutLegacyDragCollapseWithOnlyOnPrefsChange(t *testing.T) {
	navW, toolW := float32(280), float32(360)
	navClosed, toolClosed := false, false
	var changes []split.ShellLayoutPrefs
	var a2, c1 ui.Handle
	var bA2, bC1 ui.Rect

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
		w, _ := c.Size()
		c.Key("shell-legacy-onprefs-collapse")
		split.ShellLayout(c, split.ShellLayoutOptions{
			Width:            w,
			RailWidth:        52,
			NavigationWidth:  &navW,
			ToolWidth:        &toolW,
			NavigationClosed: navClosed,
			ToolClosed:       toolClosed,
			NavigationMin:    220,
			ToolMin:          280,
			ConversationMin:  320,
			DragCollapse:     true,
			OnPrefsChange: func(p split.ShellLayoutPrefs) {
				changes = append(changes, p)
				navClosed = p.NavigationClosed
				toolClosed = p.ToolClosed
			},
			CardsClosed:  true,
			ReduceMotion: true,
		}, split.ShellLayoutSlots{
			NavigationRail: func() { ui.Box(c).Fill() },
			Navigation:     func() { ui.Box(c).Fill().Bind(&a2) },
			Conversation:   func() { ui.Box(c).Fill() },
			Tool:           func() { ui.Box(c).Fill().Bind(&c1) },
		}).FillHeight()
		bA2 = a2.Bounds(c)
		bC1 = c1.Bounds(c)
	}, 1440, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	// Drag-collapse navigation pane with Prefs == nil and nil OnNavigationCollapse.
	navSeam := bA2.X + bA2.W
	tt.Press(navSeam, 300)
	tt.Move(10, 300)
	tt.Frame()
	if len(changes) != 0 {
		t.Fatalf("OnPrefsChange fired mid navigation drag-collapse: %+v", changes)
	}
	tt.Release(10, 300)
	tt.Frame()
	if len(changes) != 1 || !changes[0].NavigationClosed || changes[0].ToolClosed || !almostEq(changes[0].NavigationWidth, 280) || !almostEq(navW, 280) {
		t.Fatalf("navigation legacy drag-collapse failed: navW=%v navClosed=%v changes=%+v", navW, navClosed, changes)
	}

	// Drag-collapse tool pane with Prefs == nil and nil OnToolCollapse.
	tt.Advance(time.Second)
	toolSeam := bC1.X - 1
	tt.Press(toolSeam, 300)
	tt.Move(1435, 300)
	tt.Frame()
	if len(changes) != 1 {
		t.Fatalf("OnPrefsChange fired mid tool drag-collapse: %+v", changes)
	}
	tt.Release(1435, 300)
	tt.Frame()
	if len(changes) != 2 || !changes[1].ToolClosed || !changes[1].NavigationClosed || !almostEq(changes[1].ToolWidth, 360) || !almostEq(toolW, 360) {
		t.Fatalf("tool legacy drag-collapse failed: toolW=%v toolClosed=%v changes=%+v", toolW, toolClosed, changes)
	}
}

func TestShellLayoutDragRollbackOnCancelEscapeInterruptAndSourceSwap(t *testing.T) {
	prefsA := split.ShellLayoutPrefs{NavigationWidth: 280, ToolWidth: 360}
	prefsB := split.ShellLayoutPrefs{NavigationWidth: 310, ToolWidth: 390}
	activePrefs := &prefsA
	mounted := true
	disabled := false
	var changes []split.ShellLayoutPrefs
	var navCollapsed int
	var a2 ui.Handle
	var bA2 ui.Rect

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		if !mounted {
			ui.Box(c).Fill()
			return
		}
		w, _ := c.Size()
		ui.Box(c.Key("host")).Fill().Disabled(disabled).Children(func() {
			c.Key("shell-rollback")
			split.ShellLayout(c, split.ShellLayoutOptions{
				Width:                w,
				RailWidth:            52,
				Prefs:                activePrefs,
				OnPrefsChange:        func(p split.ShellLayoutPrefs) { changes = append(changes, p) },
				NavigationMin:        220,
				NavigationMax:        420,
				ToolMin:              280,
				ToolMax:              600,
				ConversationMin:      320,
				DragCollapse:         true,
				OnNavigationCollapse: func() { navCollapsed++ },
				CardsClosed:          true,
				ReduceMotion:         true,
			}, split.ShellLayoutSlots{
				NavigationRail: func() { ui.Box(c).Fill() },
				Navigation:     func() { ui.Box(c).Fill().Bind(&a2) },
				Conversation:   func() { ui.Box(c).Fill() },
				Tool:           func() { ui.Box(c).Fill() },
			}).FillHeight()
		})
		bA2 = a2.Bounds(c)
	}, 1440, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	// 1. Ordinary drag canceled via CancelPress rolls back and fires 0 callbacks.
	navSeam := bA2.X + bA2.W
	tt.Press(navSeam, 300)
	tt.Move(navSeam+50, 300)
	tt.Frame()
	if !almostEq(prefsA.NavigationWidth, 330) {
		t.Fatalf("mid-drag width = %v, want 330", prefsA.NavigationWidth)
	}
	tt.CancelPress()
	tt.Frame()
	if !almostEq(prefsA.NavigationWidth, 280) || len(changes) != 0 {
		t.Fatalf("CancelPress ordinary drag rollback failed: prefs=%+v changes=%+v", prefsA, changes)
	}

	// 2. Ordinary drag canceled via Escape while dragging rolls back and ignores subsequent move/release.
	tt.Advance(time.Second)
	navSeam = bA2.X + bA2.W
	tt.Press(navSeam, 300)
	tt.Move(navSeam+45, 300)
	tt.Frame()
	if !almostEq(prefsA.NavigationWidth, 325) {
		t.Fatalf("mid-drag width before Escape = %v, want 325", prefsA.NavigationWidth)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Move(navSeam+70, 300)
	tt.Release(navSeam+70, 300)
	tt.Frame()
	if !almostEq(prefsA.NavigationWidth, 280) || len(changes) != 0 {
		t.Fatalf("Escape ordinary drag rollback failed: prefs=%+v changes=%+v", prefsA, changes)
	}

	// 3. Collapse-armed drag canceled via CancelPress and Escape rolls back with 0 collapse/prefs callbacks.
	for _, viaEscape := range []bool{false, true} {
		tt.Advance(time.Second)
		navSeam = bA2.X + bA2.W
		tt.Press(navSeam, 300)
		tt.Move(10, 300)
		tt.Frame()
		if viaEscape {
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			tt.Release(10, 300)
		} else {
			tt.CancelPress()
		}
		tt.Frame()
		if !almostEq(prefsA.NavigationWidth, 280) || prefsA.NavigationClosed || navCollapsed != 0 || len(changes) != 0 {
			t.Fatalf("collapse-armed cancel (escape=%v) failed: prefs=%+v collapsed=%d changes=%+v", viaEscape, prefsA, navCollapsed, changes)
		}
	}

	// 4. Source swap mid-drag restores old Prefs and delivers no stale commit to new Prefs.
	tt.Advance(time.Second)
	navSeam = bA2.X + bA2.W
	tt.Press(navSeam, 300)
	tt.Move(navSeam+40, 300)
	tt.Frame()
	if !almostEq(prefsA.NavigationWidth, 320) {
		t.Fatalf("mid-drag width before swap = %v, want 320", prefsA.NavigationWidth)
	}
	activePrefs = &prefsB
	tt.Frame()
	tt.Move(navSeam+80, 300)
	tt.Release(navSeam+80, 300)
	tt.Frame()
	if !almostEq(prefsA.NavigationWidth, 280) || !almostEq(prefsB.NavigationWidth, 310) || len(changes) != 0 {
		t.Fatalf("source swap rollback failed: prefsA=%+v prefsB=%+v changes=%+v", prefsA, prefsB, changes)
	}

	// 5. Disabling host mid-drag restores width with 0 callbacks.
	tt.Advance(time.Second)
	navSeam = bA2.X + bA2.W
	tt.Press(navSeam, 300)
	tt.Move(navSeam+35, 300)
	tt.Frame()
	if !almostEq(prefsB.NavigationWidth, 345) {
		t.Fatalf("mid-drag width before disable = %v, want 345", prefsB.NavigationWidth)
	}
	disabled = true
	tt.Frame()
	tt.Release(navSeam+35, 300)
	disabled = false
	tt.Frame()
	if !almostEq(prefsB.NavigationWidth, 310) || len(changes) != 0 {
		t.Fatalf("disable mid-drag rollback failed: prefsB=%+v changes=%+v", prefsB, changes)
	}

	// 6. Unmounting shell mid-drag calls Close() and restores width with 0 callbacks.
	tt.Advance(time.Second)
	navSeam = bA2.X + bA2.W
	tt.Press(navSeam, 300)
	tt.Move(navSeam+30, 300)
	tt.Frame()
	if !almostEq(prefsB.NavigationWidth, 340) {
		t.Fatalf("mid-drag width before unmount = %v, want 340", prefsB.NavigationWidth)
	}
	mounted = false
	tt.Frame()
	tt.Release(navSeam+30, 300)
	tt.Frame()
	if !almostEq(prefsB.NavigationWidth, 310) || len(changes) != 0 {
		t.Fatalf("unmount mid-drag rollback failed: prefsB=%+v changes=%+v", prefsB, changes)
	}
}

func TestSplitLayoutDragRollbackOnEscapeSwapAndUnmount(t *testing.T) {
	wA, wB := float32(200), float32(250)
	target := &wA
	mounted := true
	var commits []float32
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		if !mounted {
			ui.Box(c).Fill()
			return
		}
		c.Key("split-rollback")
		split.SplitLayout(c, split.Options{
			Width:         600,
			SideWidth:     target,
			Reset:         240,
			OnWidthCommit: func(w float32) { commits = append(commits, w) },
		}, func() { ui.Text(c, "main") }, func() { ui.Text(c, "side") }).Height(300)
	}, 600, 300)

	// Escape while dragging restores width and ignores remaining motion/release.
	r, ok := tt.Find("Divider")
	if !ok {
		t.Fatal("missing divider")
	}
	tt.Press(r.X, 150)
	tt.Move(r.X-40, 150)
	tt.Frame()
	if wA != 240 {
		t.Fatalf("mid-drag wA = %v, want 240", wA)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Move(r.X-60, 150)
	tt.Release(r.X-60, 150)
	tt.Frame()
	if wA != 200 || len(commits) != 0 {
		t.Fatalf("Escape rollback failed: wA=%v commits=%v", wA, commits)
	}

	// Source swap mid-drag restores wA and leaves wB untouched with 0 commits.
	tt.Advance(time.Second)
	r, _ = tt.Find("Divider")
	tt.Press(r.X, 150)
	tt.Move(r.X-30, 150)
	tt.Frame()
	if wA != 230 {
		t.Fatalf("mid-drag wA before swap = %v, want 230", wA)
	}
	target = &wB
	tt.Frame()
	tt.Move(r.X-50, 150)
	tt.Release(r.X-50, 150)
	tt.Frame()
	if wA != 200 || wB != 250 || len(commits) != 0 {
		t.Fatalf("source swap rollback failed: wA=%v wB=%v commits=%v", wA, wB, commits)
	}

	// Unmount mid-drag restores wB with 0 commits.
	tt.Advance(time.Second)
	r, _ = tt.Find("Divider")
	tt.Press(r.X, 150)
	tt.Move(r.X-25, 150)
	tt.Frame()
	if wB != 275 {
		t.Fatalf("mid-drag wB before unmount = %v, want 275", wB)
	}
	mounted = false
	tt.Frame()
	tt.Release(r.X-25, 150)
	tt.Frame()
	if wB != 250 || len(commits) != 0 {
		t.Fatalf("unmount rollback failed: wB=%v commits=%v", wB, commits)
	}
}
