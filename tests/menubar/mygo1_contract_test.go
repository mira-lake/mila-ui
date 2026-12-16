package menubar_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMenuBarZeroFrameAncestorDisableBlocksOpenUnderKeepFocus(t *testing.T) {
	open := ui.NewSignal("")
	parentDis := ui.NewSignal(false)
	var actions []string
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Disabled(parentDis).KeepFocus().Children(func() {
			menubar.MenuBar(open, barMenus(nil), menubar.Options{
				Label:    prop.Str("App"),
				OnAction: func(id string) { actions = append(actions, id) },
			})
		})
	}, testkit.WithSize(500, 320))
	tt := h.Tester

	file := menuAccess(t, tt, ui.RoleMenuItem, "File").Bounds
	// Disable ancestor with zero intervening frames before pressing the trigger.
	parentDis.Set(true)
	pt := ui.Point{X: file.X + file.W/2, Y: file.Y + file.H/2}
	tt.Press(pt, 0)
	tt.Release(pt)
	if open.Peek() != "" || len(actions) != 0 {
		t.Fatalf("zero-frame disabled ancestor opened menu: open=%q actions=%v", open.Peek(), actions)
	}
}

func TestMenuBarSecondaryButtonPressDoesNotOpenSiblingTriggerOrDispatchItem(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			open := ui.NewSignal("")
			var actions []string
			menus := []menubar.MenuBarMenu{
				{ID: "file", Label: "File", Groups: []menu.MenuGroup{{ID: "g", Items: []menu.Entry{
					{ID: "new", Label: "New file"},
					{ID: "save", Label: "Save"},
				}}}},
				{ID: "edit", Label: "Edit", Groups: []menu.MenuGroup{{ID: "e", Items: []menu.Entry{
					{ID: "copy", Label: "Copy"},
				}}}},
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
					menubar.MenuBar(open, menus, menubar.Options{
						Label:    prop.Str("App"),
						OnAction: func(id string) { actions = append(actions, id) },
					})
				})
			}, testkit.WithSize(500, 320))
			tt := h.Tester

			file := menuAccess(t, tt, ui.RoleMenuItem, "File").Bounds
			edit := menuAccess(t, tt, ui.RoleMenuItem, "Edit").Bounds
			filePt := ui.Point{X: file.X + file.W/2, Y: file.Y + file.H/2}
			editPt := ui.Point{X: edit.X + edit.W/2, Y: edit.Y + edit.H/2}

			// 1. Trigger level: primary press on File opens File; secondary/middle press
			//    on Edit dismisses the outside layer without opening Edit, and releasing
			//    primary on Edit while secondary/middle stays held must never open Edit.
			tt.Press(filePt, 0)
			if open.Peek() != "file" {
				t.Fatalf("primary press on File did not open File: %q", open.Peek())
			}
			tt.PressButton(editPt, btn, 0)
			tt.Release(editPt)
			tt.ReleaseButton(editPt, btn)
			if open.Peek() == "edit" || len(actions) != 0 {
				t.Fatalf("button=%d capture opened sibling Edit or dispatched: open=%q actions=%v", btn, open.Peek(), actions)
			}

			// 2. Popup item level: open File, primary press on first item (New file),
			//    secondary/middle press on sibling (Save), release primary on Save, then
			//    release secondary/middle. Must never dispatch OnAction.
			menuClick(t, tt, "File")
			itemA := menuAccess(t, tt, ui.RoleMenuItem, "New file").Bounds
			itemB := menuAccess(t, tt, ui.RoleMenuItem, "Save").Bounds
			ptA := ui.Point{X: itemA.X + itemA.W/2, Y: itemA.Y + itemA.H/2}
			ptB := ui.Point{X: itemB.X + itemB.W/2, Y: itemB.Y + itemB.H/2}
			tt.Press(ptA, 0)
			tt.PressButton(ptB, btn, 0)
			tt.Release(ptB)
			tt.ReleaseButton(ptB, btn)
			if len(actions) != 0 {
				t.Fatalf("button=%d capture on menu items dispatched action: %v", btn, actions)
			}

			// Normal primary click on File still opens cleanly afterward.
			tt.Key(0, ui.KeyEscape)
			tt.ClickAt(filePt)
			if open.Peek() != "file" {
				t.Fatalf("normal primary click after button=%d sequence failed: open=%q", btn, open.Peek())
			}
		})
	}
}

func TestMenuBarDynamicOwnerSwapAndDetachRetiresOpen(t *testing.T) {
	openA := ui.NewSignal("")
	openB := ui.NewSignal("")
	owner := ui.NewSignal(openA)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
			ui.DynamicOn(owner.Get, func(sig *ui.Signal[string]) {
				menubar.MenuBar(sig, barMenus(nil), menubar.Options{
					Label:    prop.Str("App"),
					OnAction: func(string) {},
				})
			})
		})
	}, testkit.WithSize(500, 320))
	tt := h.Tester

	menuClick(t, tt, "File")
	if openA.Peek() != "file" {
		t.Fatalf("expected file open on A, got %q", openA.Peek())
	}
	// A -> nil -> A cycle retires old open state cleanly.
	owner.Set(nil)
	tt.Frame()
	if openA.Peek() != "" {
		t.Fatalf("detaching A did not retire open state: %q", openA.Peek())
	}
	owner.Set(openA)
	tt.Frame()
	if openA.Peek() != "" || tt.HasText("New file") {
		t.Fatalf("reattaching A resurrected closed menu: %q", openA.Peek())
	}

	// Open on A, swap to empty B -> A closes, B stays closed.
	menuClick(t, tt, "Edit")
	if openA.Peek() != "edit" {
		t.Fatalf("expected edit open on A, got %q", openA.Peek())
	}
	owner.Set(openB)
	tt.Frame()
	if openA.Peek() != "" || openB.Peek() != "" {
		t.Fatalf("swap to B leaked open state: A=%q B=%q", openA.Peek(), openB.Peek())
	}

	// Swap A="file" -> B="file": A retires to "", B stays "file", File popup
	// stays mounted and visible, and Escape closes B and returns focus to File.
	owner.Set(openA)
	tt.Frame()
	openA.Set("file")
	tt.Frame()
	openB.Set("file")
	owner.Set(openB)
	tt.Frame()
	if openA.Peek() != "" || openB.Peek() != "file" {
		t.Fatalf("A=file -> B=file swap state mismatch: A=%q B=%q", openA.Peek(), openB.Peek())
	}
	if _, ok := tt.AccessByRole(ui.RoleMenu, "File"); !ok || !tt.HasText("New file") {
		t.Fatalf("A=file -> B=file swap detached visible File popup: texts=%v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if openB.Peek() != "" || !tt.Focused("File") {
		t.Fatalf("Escape after A=file -> B=file: B=%q focusedFile=%v", openB.Peek(), tt.Focused("File"))
	}

	// Swap A="file" -> B="edit": A retires to "", B stays "edit", Edit popup opens,
	// and Escape closes B and returns focus to Edit.
	owner.Set(openA)
	tt.Frame()
	openA.Set("file")
	tt.Frame()
	openB.Set("edit")
	owner.Set(openB)
	tt.Frame()
	if openA.Peek() != "" || openB.Peek() != "edit" {
		t.Fatalf("A=file -> B=edit swap state mismatch: A=%q B=%q", openA.Peek(), openB.Peek())
	}
	if _, ok := tt.AccessByRole(ui.RoleMenu, "Edit"); !ok || !tt.HasText("Copy") {
		t.Fatalf("A=file -> B=edit swap did not open Edit popup: texts=%v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if openB.Peek() != "" || !tt.Focused("Edit") {
		t.Fatalf("Escape after A=file -> B=edit: B=%q focusedEdit=%v", openB.Peek(), tt.Focused("Edit"))
	}
}

func TestMenuBarDynamicThemedSubtreeAndZeroStaticEffects(t *testing.T) {
	open := ui.NewSignal("")
	subTheme := ui.NewSignal(theme.Theme(false))
	h := testkit.New(t, func() {
		ui.Themed(subTheme).Children(func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
				menubar.MenuBar(open, barMenus(nil), menubar.Options{
					Label:    prop.Str("App"),
					OnAction: func(string) {},
				})
			})
		})
	}, testkit.WithSize(500, 320))
	tt := h.Tester
	before := append([]byte(nil), tt.Image().Pix...)
	subTheme.Set(theme.Theme(true))
	tt.Frame()
	tt.Frame()
	if string(before) == string(tt.Image().Pix) {
		t.Fatal("dynamic ui.Themed switch did not repaint menubar")
	}
	tt.Advance(time.Second)
	if tt.Timers() != 0 {
		t.Fatalf("idle menubar left pending work: timers=%d", tt.Timers())
	}
}

type countingBoolReader struct {
	reads *int
}

func (r countingBoolReader) Get() bool  { *r.reads++; return false }
func (r countingBoolReader) Peek() bool { *r.reads++; return false }

func TestMenuBarDeepChainSharedDAGAndSelfLoopProjection(t *testing.T) {
	open := ui.NewSignal("")
	var actions []string
	var deepReads, dagReads, sharedReads int

	// 1. Deep 40,000-level acyclic chain (would stack-overflow eager recursion).
	deep := []menu.MenuGroup{{ID: "leaf", Items: []menu.Entry{{ID: "bottom", Label: "Bottom", Checked: countingBoolReader{reads: &deepReads}}}}}
	for i := 0; i < 40000; i++ {
		var chk ui.Reader[bool]
		if i == 39999 {
			chk = countingBoolReader{reads: &deepReads}
		}
		deep = []menu.MenuGroup{{ID: fmt.Sprintf("d%d", i), Items: []menu.Entry{{ID: "n", Label: "Nested", Checked: chk, Children: deep}}}}
	}

	// 2. Shared exponential DAG (32 levels => 2^32 paths if eagerly expanded).
	dag := []menu.MenuGroup{{ID: "dag-leaf", Items: []menu.Entry{{ID: "shared-ok", Label: "SharedLeaf", Checked: countingBoolReader{reads: &dagReads}}}}}
	for i := 0; i < 32; i++ {
		var chk ui.Reader[bool]
		if i == 31 {
			chk = countingBoolReader{reads: &dagReads}
		}
		dag = []menu.MenuGroup{{
			ID: fmt.Sprintf("dag-%d", i),
			Items: []menu.Entry{
				{ID: fmt.Sprintf("l%d", i), Label: fmt.Sprintf("Left%d", i), Checked: chk, Children: dag},
				{ID: fmt.Sprintf("r%d", i), Label: fmt.Sprintf("Right%d", i), Checked: chk, Children: dag},
			},
		}}
	}

	// 3. Direct shared leaf under two sibling branches + self-loop back-edge + valid leaf.
	sharedLeaf := []menu.MenuGroup{{ID: "sh", Items: []menu.Entry{{ID: "shared-cmd", Label: "SharedCmd", Checked: countingBoolReader{reads: &sharedReads}}}}}
	rootGroups := []menu.MenuGroup{{
		ID: "root",
		Items: []menu.Entry{
			{ID: "loop", Label: "LoopBranch"},
			{ID: "deep", Label: "DeepBranch", Children: deep},
			{ID: "dag", Label: "DAGBranch", Children: dag},
			{ID: "s1", Label: "ShareA", Children: sharedLeaf},
			{ID: "s2", Label: "ShareB", Children: sharedLeaf},
			{ID: "valid", Label: "ValidCmd"},
		},
	}}
	rootGroups[0].Items[0].Children = rootGroups // self-referencing back-edge

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
			menubar.MenuBar(open, []menubar.MenuBarMenu{
				{ID: "stress", Label: "Stress", Groups: rootGroups},
			}, menubar.Options{
				Label:    prop.Str("App"),
				OnAction: func(id string) { actions = append(actions, id) },
			})
		})
	}, testkit.WithSize(600, 360))
	tt := h.Tester

	// Lazy projection mounts only the visible top-level entries, never walking
	// the 40,000-level chain or exponential DAG eagerly.
	h.AssertBudget("lazy level projection", testkit.Budget{
		Made:     testkit.AtMost(128),
		Measured: testkit.AtMost(128),
	}, func() {
		menuClick(t, tt, "Stress")
	})
	if open.Peek() != "stress" {
		t.Fatalf("Stress menu did not open: %q", open.Peek())
	}
	if deepReads != 0 || dagReads != 0 || sharedReads != 0 {
		t.Fatalf("opening top-level Stress menu eagerly read unopened submenu probes: deep=%d dag=%d shared=%d", deepReads, dagReads, sharedReads)
	}

	// Self-loop back-edge must be disabled and non-dispatchable (never flattened to clickable leaf).
	loopItem := menuAccess(t, tt, ui.RoleMenuItem, "LoopBranch")
	if !loopItem.Disabled {
		t.Fatal("cyclic back-edge LoopBranch must be disabled")
	}
	tt.ClickAt(ui.Point{X: loopItem.Bounds.X + loopItem.Bounds.W/2, Y: loopItem.Bounds.Y + loopItem.Bounds.H/2})
	if len(actions) != 0 {
		t.Fatalf("cyclic back-edge dispatched action: %v", actions)
	}

	// Valid sibling leaf dispatches cleanly.
	menuClick(t, tt, "ValidCmd")
	if len(actions) != 1 || actions[0] != "valid" {
		t.Fatalf("ValidCmd dispatch=%v, want [valid]", actions)
	}

	// Shared non-cyclic subtree dispatches cleanly from both sibling branches.
	for _, branch := range []string{"ShareA", "ShareB"} {
		before := len(actions)
		menuClick(t, tt, "Stress")
		br := menuAccess(t, tt, ui.RoleMenuItem, branch).Bounds
		tt.MoveTo(ui.Point{X: br.X + br.W/2, Y: br.Y + br.H/2})
		tt.Advance(250 * time.Millisecond)
		menuClick(t, tt, "SharedCmd")
		if len(actions) != before+1 || actions[len(actions)-1] != "shared-cmd" {
			t.Fatalf("%s shared subtree dispatch=%v", branch, actions)
		}
	}
	if sharedReads == 0 {
		t.Fatal("opening shared submenu never invoked Checked probe")
	}
	if deepReads != 0 || dagReads != 0 {
		t.Fatalf("opening ShareA/ShareB unexpectedly read untouched deep/dag probes: deep=%d dag=%d", deepReads, dagReads)
	}
}

func TestMenuBarStaleHoverPostInvalidatedByEscapeAndHostReopen(t *testing.T) {
	t.Run("host-reopen-before-post-fires", func(t *testing.T) {
		open := ui.NewSignal("")
		menus := []menubar.MenuBarMenu{
			{ID: "file", Label: "File", Groups: []menu.MenuGroup{{Items: []menu.Entry{{ID: "new", Label: "New file"}}}}},
			{ID: "edit", Label: "Edit", Groups: []menu.MenuGroup{{Items: []menu.Entry{{ID: "undo", Label: "Undo"}}}}},
			{ID: "view", Label: "View", Groups: []menu.MenuGroup{{Items: []menu.Entry{{ID: "zoom", Label: "Zoom in"}}}}},
		}
		var ctx *ui.Context
		h := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
				menubar.MenuBar(open, menus, menubar.Options{
					Label:    prop.Str("App"),
					OnAction: func(string) {},
				})
			})
		}, testkit.WithSize(500, 320))
		tt := h.Tester

		menuClick(t, tt, "File")
		edit := menuAccess(t, tt, ui.RoleMenuItem, "Edit").Bounds

		// Pre-schedule a Post ahead of the hover-switch Post queued during MoveTo
		// so host state switches to View BEFORE Edit's deferred hover Post runs.
		ctx.Post(func() {
			open.Set("")
			open.Set("view")
		})
		tt.MoveTo(ui.Point{X: edit.X + edit.W/2, Y: edit.Y + edit.H/2})
		tt.Frame()

		if open.Peek() != "view" {
			t.Fatalf("stale hover Post overwrote host openID: got %q, want \"view\"", open.Peek())
		}
		if _, ok := tt.AccessByRole(ui.RoleMenu, "View"); !ok || !tt.HasText("Zoom in") {
			t.Fatalf("View menu lost after draining stale hover Post: texts=%v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleMenu, "Edit"); ok {
			t.Fatal("stale hover Post opened Edit over View")
		}
	})

	t.Run("edit-disabled-or-closed-before-post-fires", func(t *testing.T) {
		open := ui.NewSignal("")
		editDisabled := ui.NewSignal(false)
		var ctx *ui.Context
		h := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
				menubar.MenuBar(open, func() []menubar.MenuBarMenu {
					return []menubar.MenuBarMenu{
						{ID: "file", Label: "File", Groups: []menu.MenuGroup{{Items: []menu.Entry{{ID: "new", Label: "New file"}}}}},
						{ID: "edit", Label: "Edit", Disabled: editDisabled.Get(), Groups: []menu.MenuGroup{{Items: []menu.Entry{{ID: "undo", Label: "Undo"}}}}},
					}
				}, menubar.Options{
					Label:    prop.Str("App"),
					OnAction: func(string) {},
				})
			})
		}, testkit.WithSize(500, 320))
		tt := h.Tester

		menuClick(t, tt, "File")
		edit := menuAccess(t, tt, ui.RoleMenuItem, "Edit").Bounds
		// Disable Edit in a pre-scheduled Post BEFORE Edit's hover-switch Post executes.
		ctx.Post(func() { editDisabled.Set(true) })
		tt.MoveTo(ui.Point{X: edit.X + edit.W/2, Y: edit.Y + edit.H/2})
		tt.Frame()

		if open.Peek() != "file" {
			t.Fatalf("disabled Edit opened via stale hover Post: open=%q, want \"file\"", open.Peek())
		}
		if _, ok := tt.AccessByRole(ui.RoleMenu, "Edit"); ok {
			t.Fatal("stale hover Post opened newly disabled Edit")
		}
	})
}

func TestMenuBarDisabledContractAndConstPropsZeroStaticEffects(t *testing.T) {
	fires := 0
	open := ui.NewSignal("")
	rev := ui.NewSignal(0)
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return menubar.MenuBar(open, func() []menubar.MenuBarMenu {
				_ = rev.Get()
				return barMenus(nil)
			}, menubar.Options{
				Label:     prop.Str("App"),
				Width:     240,
				MaxHeight: 300,
				OnAction:  func(string) { fires++ },
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			rev.Set(rev.Peek() + 1)
			open.Set("file")
		},
		Trigger: func(h *testkit.Harness) {
			file, ok := h.AccessByRole(ui.RoleMenuItem, "File")
			if !ok {
				return
			}
			h.ClickAt(testkit.AccessCenter(file))
			if item, ok := h.AccessByRole(ui.RoleMenuItem, "New file"); ok {
				h.ClickAt(testkit.AccessCenter(item))
			}
		},
		Fires: func() int { return fires },
	})
}
