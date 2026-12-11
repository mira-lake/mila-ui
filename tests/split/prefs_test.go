package split_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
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
	width := ui.NewSignal(float32(200))
	var commits []float32

	h := testkit.New(t, func() {
		split.SplitLayout(split.Options{
			Width:         600,
			SideWidth:     width,
			Reset:         240,
			OnWidthCommit: func(w float32) { commits = append(commits, w) },
		}, func() { ui.Text("main") }, func() { ui.Text("side") }).Key("split-commit").Style(s.Height(300))
	}, testkit.WithSize(600, 300), testkit.WithMode(theme.AppearanceLight))

	r, ok := h.Find("Divider")
	if !ok {
		t.Fatal("missing divider")
	}

	// Multi-frame drag: live width updates every move, OnWidthCommit fires ONCE on release.
	h.Press(ui.Point{X: r.X, Y: 150}, 0)
	h.MoveTo(ui.Point{X: r.X - 20, Y: 150})
	h.Frame()
	h.MoveTo(ui.Point{X: r.X - 50, Y: 150})
	h.Frame()
	h.MoveTo(ui.Point{X: r.X - 80, Y: 150})
	h.Frame()
	if width.Peek() != 280 {
		t.Fatalf("mid-drag width = %v, want 280", width.Peek())
	}
	if len(commits) != 0 {
		t.Fatalf("OnWidthCommit fired mid-drag: %v", commits)
	}
	h.Release(ui.Point{X: r.X - 80, Y: 150})
	h.Frame()
	if len(commits) != 1 || commits[0] != 280 {
		t.Fatalf("after drag release commits = %v, want [280]", commits)
	}

	// Dragging away and returning to the starting width must NOT fire OnWidthCommit.
	h.Advance(time.Second)
	r, _ = h.Find("Divider")
	h.Press(ui.Point{X: r.X, Y: 150}, 0)
	h.MoveTo(ui.Point{X: r.X - 40, Y: 150})
	h.Frame()
	h.MoveTo(ui.Point{X: r.X, Y: 150})
	h.Frame()
	h.Release(ui.Point{X: r.X, Y: 150})
	h.Frame()
	if width.Peek() != 280 || len(commits) != 1 {
		t.Fatalf("no-op drag fired commit: width=%v commits=%v", width.Peek(), commits)
	}

	// Canceled drag must roll back width AND must NOT fire OnWidthCommit.
	h.Advance(time.Second)
	r, _ = h.Find("Divider")
	h.Press(ui.Point{X: r.X, Y: 150}, 0)
	h.MoveTo(ui.Point{X: r.X - 30, Y: 150})
	h.Frame()
	if width.Peek() != 310 {
		t.Fatalf("mid-drag width before cancel = %v, want 310", width.Peek())
	}
	h.CancelPress()
	h.Frame()
	if width.Peek() != 280 || len(commits) != 1 {
		t.Fatalf("canceled drag did not roll back cleanly: width=%v commits=%v", width.Peek(), commits)
	}

	// Double-click resets width to 240 and commits ONCE; second double-click at 240 does not commit.
	h.Advance(time.Second)
	r, _ = h.Find("Divider")
	h.ClickCount(ui.Point{X: r.X, Y: 150}, 2)
	h.Frame()
	if width.Peek() != 240 || len(commits) != 2 || commits[1] != 240 {
		t.Fatalf("double-click reset: width=%v commits=%v", width.Peek(), commits)
	}
	h.Advance(time.Second)
	r, _ = h.Find("Divider")
	h.ClickCount(ui.Point{X: r.X, Y: 150}, 2)
	h.Frame()
	if len(commits) != 2 {
		t.Fatalf("redundant double-click fired commit: %v", commits)
	}

	// Keyboard arrow, Home, End, and Enter each commit once when width changes.
	h.Key(0, ui.KeyLeft) // RTL side pane: left increases side width by +10 -> 250
	if width.Peek() != 250 || len(commits) != 3 || commits[2] != 250 {
		t.Fatalf("KeyLeft: width=%v commits=%v", width.Peek(), commits)
	}
	h.Key(0, ui.KeyRight) // -> 240
	if width.Peek() != 240 || len(commits) != 4 || commits[3] != 240 {
		t.Fatalf("KeyRight: width=%v commits=%v", width.Peek(), commits)
	}
	h.Key(0, ui.KeyHome) // minPane = 40
	if width.Peek() != 40 || len(commits) != 5 || commits[4] != 40 {
		t.Fatalf("KeyHome: width=%v commits=%v", width.Peek(), commits)
	}
	h.Key(0, ui.KeyHome) // already at minPane -> no commit
	if len(commits) != 5 {
		t.Fatalf("redundant KeyHome fired commit: %v", commits)
	}
	h.Key(0, ui.KeyEnd) // maxShown = 600 - 1 - 40 = 559
	if width.Peek() != 559 || len(commits) != 6 || commits[5] != 559 {
		t.Fatalf("KeyEnd: width=%v commits=%v", width.Peek(), commits)
	}
	h.Key(0, ui.KeyEnter) // reset to 240
	if width.Peek() != 240 || len(commits) != 7 || commits[6] != 240 {
		t.Fatalf("KeyEnter: width=%v commits=%v", width.Peek(), commits)
	}
}

func TestShellLayoutPrefsDragCommitResetAndCollapse(t *testing.T) {
	prefs := ui.NewSignal(split.ShellLayoutPrefs{})
	var changes []split.ShellLayoutPrefs
	var navCollapsed, toolCollapsed int
	var a2, c1 ui.Element

	h := testkit.New(t, func() {
		size := ui.Current().Size()
		split.ShellLayout(split.ShellLayoutOptions{
			WidthFunc:            func() float32 { return size.Get().Width },
			RailWidth:            52,
			Prefs:                prefs,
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
			NavigationRail: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
			Navigation:     func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&a2) },
			Conversation:   func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
			Tool:           func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&c1) },
		}).Key("shell-prefs").Style(s.Height(s.Fill))
	}, testkit.WithSize(1440, 800), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()

	bA2, bC1 := a2.Bounds(), c1.Bounds()
	// Zero-value prefs renders default 280/340 widths without mutating prefs or firing OnPrefsChange.
	if !almostEq(bA2.W, 280) || !almostEq(bC1.W, 340) {
		t.Fatalf("zero-value prefs default widths: A2=%v C1=%v, want 280/340", bA2.W, bC1.W)
	}
	if prefs.Peek() != (split.ShellLayoutPrefs{}) || len(changes) != 0 {
		t.Fatalf("render mutated zero prefs or fired change: prefs=%+v changes=%v", prefs.Peek(), changes)
	}

	// Drag A2 across multiple moves: live width updates, OnPrefsChange fires ONCE on release.
	navSeam := bA2.X + bA2.W
	h.Press(ui.Point{X: navSeam, Y: 300}, 0)
	h.MoveTo(ui.Point{X: navSeam + 30, Y: 300})
	h.Frame()
	h.MoveTo(ui.Point{X: navSeam + 60, Y: 300})
	h.Frame()
	if !almostEq(prefs.Peek().NavigationWidth, 340) {
		t.Fatalf("mid-drag prefs.NavigationWidth = %v, want 340", prefs.Peek().NavigationWidth)
	}
	if len(changes) != 0 {
		t.Fatalf("OnPrefsChange fired mid-drag: %+v", changes)
	}
	h.Release(ui.Point{X: navSeam + 60, Y: 300})
	h.Frame()
	if len(changes) != 1 || !almostEq(changes[0].NavigationWidth, 340) || changes[0].ToolWidth != 0 || changes[0].NavigationClosed {
		t.Fatalf("after A2 release changes = %+v", changes)
	}

	// Double-click A2 resets to 280 and fires OnPrefsChange ONCE.
	h.Advance(time.Second)
	bA2 = a2.Bounds()
	navSeam = bA2.X + bA2.W
	h.ClickCount(ui.Point{X: navSeam, Y: 300}, 2)
	h.Frame()
	if !almostEq(prefs.Peek().NavigationWidth, 280) || len(changes) != 2 || !almostEq(changes[1].NavigationWidth, 280) {
		t.Fatalf("after A2 double-click reset: prefs=%+v changes=%+v", prefs.Peek(), changes)
	}

	// Keyboard resize steps on already-focused A2 divider commit once per step.
	h.Key(0, ui.KeyRight) // 280 -> 290
	if !almostEq(prefs.Peek().NavigationWidth, 290) || len(changes) != 3 || !almostEq(changes[2].NavigationWidth, 290) {
		t.Fatalf("after A2 KeyRight: prefs=%+v changes=%+v", prefs.Peek(), changes)
	}
	h.Key(0, ui.KeyEnter) // reset -> 280
	if !almostEq(prefs.Peek().NavigationWidth, 280) || len(changes) != 4 || !almostEq(changes[3].NavigationWidth, 280) {
		t.Fatalf("after A2 KeyEnter: prefs=%+v changes=%+v", prefs.Peek(), changes)
	}

	// Drag C1 across multiple moves and release: fires OnPrefsChange ONCE.
	h.Advance(time.Second)
	bC1 = c1.Bounds()
	toolSeam := bC1.X - 1
	h.Press(ui.Point{X: toolSeam, Y: 300}, 0)
	h.MoveTo(ui.Point{X: toolSeam - 40, Y: 300})
	h.Frame()
	h.MoveTo(ui.Point{X: toolSeam - 80, Y: 300})
	h.Frame()
	if len(changes) != 4 {
		t.Fatalf("OnPrefsChange fired mid C1 drag: %+v", changes)
	}
	h.Release(ui.Point{X: toolSeam - 80, Y: 300})
	h.Frame()
	if len(changes) != 5 || !almostEq(changes[4].ToolWidth, 420) {
		t.Fatalf("after C1 release changes = %+v", changes)
	}

	// Drag-collapse A2: restores saved width (280), sets NavigationClosed=true, fires OnPrefsChange ONCE.
	h.Advance(time.Second)
	bA2 = a2.Bounds()
	navSeam = bA2.X + bA2.W
	h.Press(ui.Point{X: navSeam, Y: 300}, 0)
	h.MoveTo(ui.Point{X: 10, Y: 300})
	h.Frame()
	if len(changes) != 5 {
		t.Fatalf("OnPrefsChange fired mid drag-collapse: %+v", changes)
	}
	h.Release(ui.Point{X: 10, Y: 300})
	h.Frame()
	if !prefs.Peek().NavigationClosed || !almostEq(prefs.Peek().NavigationWidth, 280) || navCollapsed != 1 {
		t.Fatalf("A2 drag-collapse state wrong: prefs=%+v navCollapsed=%d", prefs.Peek(), navCollapsed)
	}
	if len(changes) != 6 || !changes[5].NavigationClosed || !almostEq(changes[5].NavigationWidth, 280) {
		t.Fatalf("A2 drag-collapse changes = %+v", changes)
	}

	// Drag-collapse C1: restores saved width (420), sets ToolClosed=true, fires OnPrefsChange ONCE.
	h.Advance(time.Second)
	bC1 = c1.Bounds()
	toolSeam = bC1.X - 1
	h.Press(ui.Point{X: toolSeam, Y: 300}, 0)
	h.MoveTo(ui.Point{X: 1435, Y: 300})
	h.Frame()
	h.Release(ui.Point{X: 1435, Y: 300})
	h.Frame()
	if !prefs.Peek().ToolClosed || !almostEq(prefs.Peek().ToolWidth, 420) || toolCollapsed != 1 {
		t.Fatalf("C1 drag-collapse state wrong: prefs=%+v toolCollapsed=%d", prefs.Peek(), toolCollapsed)
	}
	if len(changes) != 7 || !changes[6].ToolClosed || !almostEq(changes[6].ToolWidth, 420) {
		t.Fatalf("C1 drag-collapse changes = %+v", changes)
	}
}

func TestShellLayoutPrefsDragCollapseWithoutLegacyCollapseCallbacks(t *testing.T) {
	prefs := ui.NewSignal(split.ShellLayoutPrefs{})
	var changes []split.ShellLayoutPrefs
	var a2 ui.Element

	h := testkit.New(t, func() {
		size := ui.Current().Size()
		split.ShellLayout(split.ShellLayoutOptions{
			WidthFunc:       func() float32 { return size.Get().Width },
			RailWidth:       52,
			Prefs:           prefs,
			OnPrefsChange:   func(p split.ShellLayoutPrefs) { changes = append(changes, p) },
			NavigationMin:   220,
			ConversationMin: 320,
			DragCollapse:    true,
			CardsClosed:     true,
			ReduceMotion:    true,
		}, split.ShellLayoutSlots{
			NavigationRail: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
			Navigation:     func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&a2) },
			Conversation:   func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
		}).Key("shell-prefs-only").Style(s.Height(s.Fill))
	}, testkit.WithSize(1280, 720), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.Frame()

	bA2 := a2.Bounds()
	navSeam := bA2.X + bA2.W
	h.Press(ui.Point{X: navSeam, Y: 300}, 0)
	h.MoveTo(ui.Point{X: 10, Y: 300})
	h.Frame()
	h.Release(ui.Point{X: 10, Y: 300})
	h.Frame()

	if !prefs.Peek().NavigationClosed || prefs.Peek().NavigationWidth != 0 {
		t.Fatalf("prefs-only drag-collapse failed: %+v", prefs.Peek())
	}
	if len(changes) != 1 || !changes[0].NavigationClosed || changes[0].NavigationWidth != 0 {
		t.Fatalf("prefs-only drag-collapse changes = %+v", changes)
	}
}

func TestShellLayoutLegacyDragCollapseWithOnlyOnPrefsChange(t *testing.T) {
	navW := ui.NewSignal(float32(280))
	toolW := ui.NewSignal(float32(360))
	navClosed := ui.NewSignal(false)
	toolClosed := ui.NewSignal(false)
	var changes []split.ShellLayoutPrefs
	var a2, c1 ui.Element

	h := testkit.New(t, func() {
		size := ui.Current().Size()
		split.ShellLayout(split.ShellLayoutOptions{
			WidthFunc:            func() float32 { return size.Get().Width },
			RailWidth:            52,
			NavigationWidth:      navW,
			ToolWidth:            toolW,
			NavigationClosedFunc: navClosed.Get,
			ToolClosedFunc:       toolClosed.Get,
			NavigationMin:        220,
			ToolMin:              280,
			ConversationMin:      320,
			DragCollapse:         true,
			OnPrefsChange: func(p split.ShellLayoutPrefs) {
				changes = append(changes, p)
				navClosed.Set(p.NavigationClosed)
				toolClosed.Set(p.ToolClosed)
			},
			CardsClosed:  true,
			ReduceMotion: true,
		}, split.ShellLayoutSlots{
			NavigationRail: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
			Navigation:     func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&a2) },
			Conversation:   func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
			Tool:           func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&c1) },
		}).Key("shell-legacy-onprefs-collapse").Style(s.Height(s.Fill))
	}, testkit.WithSize(1440, 800), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.Frame()

	// Drag-collapse navigation pane with Prefs == nil and nil OnNavigationCollapse.
	bA2 := a2.Bounds()
	navSeam := bA2.X + bA2.W
	h.Press(ui.Point{X: navSeam, Y: 300}, 0)
	h.MoveTo(ui.Point{X: 10, Y: 300})
	h.Frame()
	if len(changes) != 0 {
		t.Fatalf("OnPrefsChange fired mid navigation drag-collapse: %+v", changes)
	}
	h.Release(ui.Point{X: 10, Y: 300})
	h.Frame()
	if len(changes) != 1 || !changes[0].NavigationClosed || changes[0].ToolClosed || !almostEq(changes[0].NavigationWidth, 280) || !almostEq(navW.Peek(), 280) {
		t.Fatalf("navigation legacy drag-collapse failed: navW=%v navClosed=%v changes=%+v", navW.Peek(), navClosed.Peek(), changes)
	}

	// Drag-collapse tool pane with Prefs == nil and nil OnToolCollapse.
	h.Advance(time.Second)
	bC1 := c1.Bounds()
	toolSeam := bC1.X - 1
	h.Press(ui.Point{X: toolSeam, Y: 300}, 0)
	h.MoveTo(ui.Point{X: 1435, Y: 300})
	h.Frame()
	if len(changes) != 1 {
		t.Fatalf("OnPrefsChange fired mid tool drag-collapse: %+v", changes)
	}
	h.Release(ui.Point{X: 1435, Y: 300})
	h.Frame()
	if len(changes) != 2 || !changes[1].ToolClosed || !changes[1].NavigationClosed || !almostEq(changes[1].ToolWidth, 360) || !almostEq(toolW.Peek(), 360) {
		t.Fatalf("tool legacy drag-collapse failed: toolW=%v toolClosed=%v changes=%+v", toolW.Peek(), toolClosed.Peek(), changes)
	}
}

func TestShellLayoutDragRollbackOnCancelEscapeInterruptAndSourceSwap(t *testing.T) {
	prefsA := ui.NewSignal(split.ShellLayoutPrefs{NavigationWidth: 280, ToolWidth: 360})
	prefsB := ui.NewSignal(split.ShellLayoutPrefs{NavigationWidth: 310, ToolWidth: 390})
	activePrefs := ui.NewSignal(prefsA)
	mounted := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	var changes []split.ShellLayoutPrefs
	var navCollapsed int
	var a2 ui.Element

	h := testkit.New(t, func() {
		size := ui.Current().Size()
		ui.Show(mounted, func() {
			ui.Box().Key("host").Style(s.Width(s.Fill), s.Height(s.Fill)).Disabled(disabled).Children(func() {
				split.ShellLayout(split.ShellLayoutOptions{
					WidthFunc:            func() float32 { return size.Get().Width },
					RailWidth:            52,
					PrefsFunc:            activePrefs.Get,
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
					NavigationRail: func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
					Navigation:     func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&a2) },
					Conversation:   func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
					Tool:           func() { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)) },
				}).Key("shell-rollback").Style(s.Height(s.Fill))
			})
		}, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	}, testkit.WithSize(1440, 800), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()

	// 1. Ordinary drag canceled via CancelPress rolls back and fires 0 callbacks.
	bA2 := a2.Bounds()
	navSeam := bA2.X + bA2.W
	h.Press(ui.Point{X: navSeam, Y: 300}, 0)
	h.MoveTo(ui.Point{X: navSeam + 50, Y: 300})
	h.Frame()
	if !almostEq(prefsA.Peek().NavigationWidth, 330) {
		t.Fatalf("mid-drag width = %v, want 330", prefsA.Peek().NavigationWidth)
	}
	h.CancelPress()
	h.Frame()
	if !almostEq(prefsA.Peek().NavigationWidth, 280) || len(changes) != 0 {
		t.Fatalf("CancelPress ordinary drag rollback failed: prefs=%+v changes=%+v", prefsA.Peek(), changes)
	}

	// 2. Ordinary drag canceled via Escape while dragging rolls back and ignores subsequent move/release.
	h.Advance(time.Second)
	bA2 = a2.Bounds()
	navSeam = bA2.X + bA2.W
	h.Press(ui.Point{X: navSeam, Y: 300}, 0)
	h.MoveTo(ui.Point{X: navSeam + 45, Y: 300})
	h.Frame()
	if !almostEq(prefsA.Peek().NavigationWidth, 325) {
		t.Fatalf("mid-drag width before Escape = %v, want 325", prefsA.Peek().NavigationWidth)
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()
	h.MoveTo(ui.Point{X: navSeam + 70, Y: 300})
	h.Release(ui.Point{X: navSeam + 70, Y: 300})
	h.Frame()
	if !almostEq(prefsA.Peek().NavigationWidth, 280) || len(changes) != 0 {
		t.Fatalf("Escape ordinary drag rollback failed: prefs=%+v changes=%+v", prefsA.Peek(), changes)
	}

	// 3. Collapse-armed drag canceled via CancelPress and Escape rolls back with 0 collapse/prefs callbacks.
	for _, viaEscape := range []bool{false, true} {
		h.Advance(time.Second)
		bA2 = a2.Bounds()
		navSeam = bA2.X + bA2.W
		h.Press(ui.Point{X: navSeam, Y: 300}, 0)
		h.MoveTo(ui.Point{X: 10, Y: 300})
		h.Frame()
		if viaEscape {
			h.Key(0, ui.KeyEscape)
			h.Frame()
			h.Release(ui.Point{X: 10, Y: 300})
		} else {
			h.CancelPress()
		}
		h.Frame()
		if !almostEq(prefsA.Peek().NavigationWidth, 280) || prefsA.Peek().NavigationClosed || navCollapsed != 0 || len(changes) != 0 {
			t.Fatalf("collapse-armed cancel (escape=%v) failed: prefs=%+v collapsed=%d changes=%+v", viaEscape, prefsA.Peek(), navCollapsed, changes)
		}
	}

	// 4. Source swap mid-drag restores old Prefs and delivers no stale commit to new Prefs.
	h.Advance(time.Second)
	bA2 = a2.Bounds()
	navSeam = bA2.X + bA2.W
	h.Press(ui.Point{X: navSeam, Y: 300}, 0)
	h.MoveTo(ui.Point{X: navSeam + 40, Y: 300})
	h.Frame()
	if !almostEq(prefsA.Peek().NavigationWidth, 320) {
		t.Fatalf("mid-drag width before swap = %v, want 320", prefsA.Peek().NavigationWidth)
	}
	activePrefs.Set(prefsB)
	h.Frame()
	h.MoveTo(ui.Point{X: navSeam + 80, Y: 300})
	h.Release(ui.Point{X: navSeam + 80, Y: 300})
	h.Frame()
	if !almostEq(prefsA.Peek().NavigationWidth, 280) || !almostEq(prefsB.Peek().NavigationWidth, 310) || len(changes) != 0 {
		t.Fatalf("source swap rollback failed: prefsA=%+v prefsB=%+v changes=%+v", prefsA.Peek(), prefsB.Peek(), changes)
	}

	// 5. Disabling host mid-drag restores width with 0 callbacks.
	h.Advance(time.Second)
	bA2 = a2.Bounds()
	navSeam = bA2.X + bA2.W
	h.Press(ui.Point{X: navSeam, Y: 300}, 0)
	h.MoveTo(ui.Point{X: navSeam + 35, Y: 300})
	h.Frame()
	if !almostEq(prefsB.Peek().NavigationWidth, 345) {
		t.Fatalf("mid-drag width before disable = %v, want 345", prefsB.Peek().NavigationWidth)
	}
	disabled.Set(true)
	h.Frame()
	h.Release(ui.Point{X: navSeam + 35, Y: 300})
	disabled.Set(false)
	h.Frame()
	if !almostEq(prefsB.Peek().NavigationWidth, 310) || len(changes) != 0 {
		t.Fatalf("disable mid-drag rollback failed: prefsB=%+v changes=%+v", prefsB.Peek(), changes)
	}

	// 6. Unmounting shell mid-drag invokes OnCleanup and restores width with 0 callbacks.
	h.Advance(time.Second)
	bA2 = a2.Bounds()
	navSeam = bA2.X + bA2.W
	h.Press(ui.Point{X: navSeam, Y: 300}, 0)
	h.MoveTo(ui.Point{X: navSeam + 30, Y: 300})
	h.Frame()
	if !almostEq(prefsB.Peek().NavigationWidth, 340) {
		t.Fatalf("mid-drag width before unmount = %v, want 340", prefsB.Peek().NavigationWidth)
	}
	mounted.Set(false)
	h.Frame()
	h.Release(ui.Point{X: navSeam + 30, Y: 300})
	h.Frame()
	if !almostEq(prefsB.Peek().NavigationWidth, 310) || len(changes) != 0 {
		t.Fatalf("unmount mid-drag rollback failed: prefsB=%+v changes=%+v", prefsB.Peek(), changes)
	}
}

func TestSplitLayoutDragRollbackOnEscapeSwapAndUnmount(t *testing.T) {
	wA := ui.NewSignal(float32(200))
	wB := ui.NewSignal(float32(250))
	target := ui.NewSignal(wA)
	mounted := ui.NewSignal(true)
	var commits []float32

	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			split.SplitLayout(split.Options{
				Width:         600,
				SideWidthFunc: target.Get,
				Reset:         240,
				OnWidthCommit: func(w float32) { commits = append(commits, w) },
			}, func() { ui.Text("main") }, func() { ui.Text("side") }).Key("split-rollback").Style(s.Height(300))
		}, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	}, testkit.WithSize(600, 300), testkit.WithMode(theme.AppearanceLight))

	// Escape while dragging restores width and ignores remaining motion/release.
	r, ok := h.Find("Divider")
	if !ok {
		t.Fatal("missing divider")
	}
	h.Press(ui.Point{X: r.X, Y: 150}, 0)
	h.MoveTo(ui.Point{X: r.X - 40, Y: 150})
	h.Frame()
	if wA.Peek() != 240 {
		t.Fatalf("mid-drag wA = %v, want 240", wA.Peek())
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()
	h.MoveTo(ui.Point{X: r.X - 60, Y: 150})
	h.Release(ui.Point{X: r.X - 60, Y: 150})
	h.Frame()
	if wA.Peek() != 200 || len(commits) != 0 {
		t.Fatalf("Escape rollback failed: wA=%v commits=%v", wA.Peek(), commits)
	}

	// Source swap mid-drag restores wA and leaves wB untouched with 0 commits.
	h.Advance(time.Second)
	r, _ = h.Find("Divider")
	h.Press(ui.Point{X: r.X, Y: 150}, 0)
	h.MoveTo(ui.Point{X: r.X - 30, Y: 150})
	h.Frame()
	if wA.Peek() != 230 {
		t.Fatalf("mid-drag wA before swap = %v, want 230", wA.Peek())
	}
	target.Set(wB)
	h.Frame()
	h.MoveTo(ui.Point{X: r.X - 50, Y: 150})
	h.Release(ui.Point{X: r.X - 50, Y: 150})
	h.Frame()
	if wA.Peek() != 200 || wB.Peek() != 250 || len(commits) != 0 {
		t.Fatalf("source swap rollback failed: wA=%v wB=%v commits=%v", wA.Peek(), wB.Peek(), commits)
	}

	// Unmount mid-drag restores wB with 0 commits.
	h.Advance(time.Second)
	r, _ = h.Find("Divider")
	h.Press(ui.Point{X: r.X, Y: 150}, 0)
	h.MoveTo(ui.Point{X: r.X - 25, Y: 150})
	h.Frame()
	if wB.Peek() != 275 {
		t.Fatalf("mid-drag wB before unmount = %v, want 275", wB.Peek())
	}
	mounted.Set(false)
	h.Frame()
	h.Release(ui.Point{X: r.X - 25, Y: 150})
	h.Frame()
	if wB.Peek() != 250 || len(commits) != 0 {
		t.Fatalf("unmount rollback failed: wB=%v commits=%v", wB.Peek(), commits)
	}
}
