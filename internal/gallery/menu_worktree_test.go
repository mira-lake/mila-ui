package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWorktreeMenu01RegistrationAndScenarios(t *testing.T) {
	entry, ok := LookupCatalogCode("WorktreeMenu-01")
	if !ok || entry.Index != 797 || entry.Legacy || entry.NavigationGroup != "AI 协同与编排" || entry.NavigationModule != "会话动作菜单" {
		t.Fatalf("WorktreeMenu-01 not discoverable: ok=%v entry=%+v", ok, entry)
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/WorktreeMenu-01")
	tt := newGalleryTester(t, s.View, 1280, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	// 1. Default clean preset opens menu via real trigger click with aligned git commands and enabled 600ms hold remove.
	trig, okT := tt.Find("Worktree 操作 · feat/session-nav")
	if !okT {
		t.Fatal("missing SessionMenu-02 trigger button")
	}
	tt.ClickAt(ui.Point{X: trig.X + trig.W/2, Y: trig.Y + trig.H/2})
	tt.Frame()
	if !tt.HasText("本地合回主线") || !tt.HasText("git merge") || !tt.HasText("git worktree remove") {
		t.Fatal("clean worktree menu missing canonical actions or git command subtitles")
	}
	cmdBox, okCmd := tt.Find("git worktree remove")
	remItem, okR := tt.AccessByRole(ui.RoleMenuItem, "长按移除")
	if !okCmd || !okR || remItem.Disabled {
		t.Fatalf("clean worktree remove should be enabled with leading command: cmd=%v ok=%v disabled=%v", okCmd, okR, remItem.Disabled)
	}
	if cmdBox.X < remItem.Bounds.X || cmdBox.X+cmdBox.W+12 >= remItem.Bounds.X+remItem.Bounds.W {
		t.Fatalf("leading command did not leave room for trailing label: cmd=%+v row=%+v", cmdBox, remItem.Bounds)
	}
	cx, cy := remItem.Bounds.X+remItem.Bounds.W/2, remItem.Bounds.Y+remItem.Bounds.H/2
	tt.MoveTo(ui.Point{X: cx, Y: cy})
	tt.Press(ui.Point{X: cx, Y: cy}, 0)
	tt.Advance(350 * time.Millisecond)
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	tt.Release(ui.Point{X: cx, Y: cy})
	if !strings.Contains(s.WorktreeMenus.Form.Last.Peek(), worktreeMenuCopy("zh-Hans", "ActionRemove")) {
		t.Fatalf("600ms hold remove did not emit remove intent: last=%q", s.WorktreeMenus.Form.Last.Peek())
	}

	// 2. Switch to No Upstream preset -> Publish branch (git push -u) unlocks PR when clicked!
	noUpBtn, ok := tt.AccessByRole(ui.RoleButton, worktreeMenuCopy("zh-Hans", "PresetNoUpstream"))
	if !ok {
		t.Fatal("missing PresetNoUpstream button")
	}
	tt.ClickAt(ui.Point{X: noUpBtn.Bounds.X + noUpBtn.Bounds.W/2, Y: noUpBtn.Bounds.Y + noUpBtn.Bounds.H/2})
	tt.Frame()
	s.WorktreeMenus.Form.Menu.Open.Set(true)
	tt.Frame()
	tt.Frame()
	prBlocked, okPR := tt.AccessByRole(ui.RoleMenuItem, "创建 / 查看 PR")
	if !okPR || !prBlocked.Disabled || !tt.HasText("请先发布分支以配置远程上游") {
		t.Fatalf("no-upstream preset did not guard PR: ok=%v disabled=%v", okPR, prBlocked.Disabled)
	}
	pubBtn, okPub := tt.AccessByRole(ui.RoleMenuItem, "发布分支")
	if !okPub || pubBtn.Disabled {
		t.Fatalf("missing enabled Publish branch item: ok=%v", okPub)
	}
	tt.ClickAt(ui.Point{X: pubBtn.Bounds.X + pubBtn.Bounds.W/2, Y: pubBtn.Bounds.Y + pubBtn.Bounds.H/2})
	tt.Frame()
	if !s.WorktreeMenus.Form.HasUpstream.Peek() {
		t.Fatal("clicking Publish branch did not update live HasUpstream state")
	}

	// 3. Dirty preset guards merge/sync/remove while keeping Commit and Ask AI available.
	dirtyBtn, ok := tt.AccessByRole(ui.RoleButton, worktreeMenuCopy("zh-Hans", "PresetDirty"))
	if !ok {
		t.Fatal("missing PresetDirty button")
	}
	tt.ClickAt(ui.Point{X: dirtyBtn.Bounds.X + dirtyBtn.Bounds.W/2, Y: dirtyBtn.Bounds.Y + dirtyBtn.Bounds.H/2})
	tt.Frame()
	s.WorktreeMenus.Form.Menu.Open.Set(true)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("提交当前改动") || !tt.HasText("交给 AI 收口 / 处理冲突") {
		t.Fatal("dirty preset missing Commit or Ask AI wrap-up")
	}
	mergeItem, okM := tt.AccessByRole(ui.RoleMenuItem, "本地合回主线")
	if !okM || !mergeItem.Disabled {
		t.Fatalf("dirty preset did not disable Merge into base: ok=%v disabled=%v", okM, mergeItem.Disabled)
	}
	s.WorktreeMenus.Form.Menu.Open.Set(false)
	tt.Frame()

	// 4. Primary main preset hides Merge, Rename, and Remove completely.
	mainBtn, ok := tt.AccessByRole(ui.RoleButton, worktreeMenuCopy("zh-Hans", "PresetPrimary"))
	if !ok {
		t.Fatal("missing PresetPrimary button")
	}
	tt.ClickAt(ui.Point{X: mainBtn.Bounds.X + mainBtn.Bounds.W/2, Y: mainBtn.Bounds.Y + mainBtn.Bounds.H/2})
	tt.Frame()
	s.WorktreeMenus.Form.Menu.Open.Set(true)
	tt.Frame()
	tt.Frame()
	for _, hidden := range []string{"本地合回主线", "重命名分支", "长按移除"} {
		if _, ok := tt.AccessByRole(ui.RoleMenuItem, hidden); ok {
			t.Fatalf("primary main preset unexpectedly exposed %q", hidden)
		}
	}

	// 5. Static compiled source stays allocation-free and matches canonical example.
	detail := s.worktreeMenuSections()
	src := detail.resolveCode()
	if detail.BuildCode != nil || src != compiledExample("WorktreeMenu-01") || !strings.Contains(src, "sidebar.WorktreeActionMenu") {
		t.Fatalf("WorktreeMenu-01 expected static compiled example, dynamic=%v: %s", detail.BuildCode != nil, src)
	}
	if allocs := testing.AllocsPerRun(20, func() { _ = detail.resolveCode() }); allocs != 0 {
		t.Fatalf("steady worktree menu source allocated %.1f times", allocs)
	}
}

func TestWorktreeMenu01Evidence(t *testing.T) {
	dir := os.Getenv("MILA_WORKTREE_MENU_EVIDENCE")
	if dir == "" {
		return
	}
	for _, m := range []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	} {
		s := New()
		s.ComponentsOnly = true
		s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}))
		s.RestoreBrowserLocation("#components/WorktreeMenu-01")
		tt := newGalleryTester(t, s.View, 1280, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		capture := func(preset worktreeMenuPreset, suffix string) {
			s.WorktreeMenus.Form.applyPreset(preset)
			tt.Frame()
			s.WorktreeMenus.Form.Menu.Open.Set(true)
			tt.Frame()
			tt.Frame()
			f, err := os.Create(filepath.Join(dir, fmt.Sprintf("wtmenu-%s-%s.png", m.name, suffix)))
			if err != nil {
				t.Fatal(err)
			}
			err, closeErr := png.Encode(f, tt.Image()), f.Close()
			if err != nil || closeErr != nil {
				t.Fatalf("capture %s-%s failed: %v %v", m.name, suffix, err, closeErr)
			}
		}
		capture(wtPresetClean, "clean")
		if m.mode == theme.AppearanceDark {
			capture(wtPresetNoUpstream, "no-upstream")
			capture(wtPresetDirty, "dirty")
			capture(wtPresetRunning, "running")
			capture(wtPresetPrimary, "primary")
		}
		s.Close()
	}
}

func TestWorktreeMenuCopiedActionsTargetRow(t *testing.T) {
	source := `package input_test
import (
	"testing"
	"time"
	"github.com/egoist/mygo/ui"
)
type worktreeModel struct {
	states map[string]*menu.ActionMenuState
}
func (m worktreeModel) WorktreeMenuState(id string) *menu.ActionMenuState { return m.states[id] }

func TestCopiedWorktreeMenuTargets(t *testing.T) {
	states := map[string]*menu.ActionMenuState{"first": {}, "second": {}}
	model := worktreeModel{states: states}
	externalTargets := []sidebar.WorktreeExternalApp{{ID: "editor", Label: "Editor"}}
	var external [][2]string
	openExternal := func(id, app string) { external = append(external, [2]string{id, app}) }
	type receipt struct {
		id string
		action sidebar.WorktreeMenuActionID
	}
	var got []receipt
	dispatchAction := func(id string, action sidebar.WorktreeMenuActionID) {
		got = append(got, receipt{id, action})
	}
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			for _, wt := range []struct{ ID string }{{"first"}, {"second"}} {
				worktreeRow := ui.Row().Style(style.Width(style.Fill), style.Height(48)).Role(ui.RoleListItem).Label(wt.ID)
				worktreeRow.Children(func() {
					ui.Text(wt.ID).Style(style.Grow(1))
` + compiledExample("WorktreeMenu-01") + `
				})
			}
		})
	}, 900, 1100)
	defer tt.Close()
	tt.SetLocale("en")
	open := func(id string) {
		t.Helper()
		if err := tt.RightClick(id); err != nil { t.Fatal(err) }
		for key, state := range states {
			if state.IsOpen() || state.IsContextOpen() != (key == id) {
				t.Fatalf("incorrect menu state for %q after right-clicking %q", key, id)
			}
		}
	}
	open("first")
	if err := tt.Click("Open in"); err != nil { t.Fatal(err) }
	if err := tt.Click("Editor"); err != nil { t.Fatal(err) }
	if len(external) != 1 || external[0] != [2]string{"first", "editor"} || len(got) != 0 {
		t.Fatalf("external action dispatched to %v, ordinary actions %v", external, got)
	}
	open("second")
	if err := tt.Click("View changes"); err != nil { t.Fatal(err) }
	if len(got) != 1 || got[0] != (receipt{"second", sidebar.WorktreeActionViewDiff}) || states["second"].IsContextOpen() {
		t.Errorf("view changes dispatched to %v", got)
	}
	open("second")
	remove, ok := tt.AccessByRole(ui.RoleMenuItem, "Hold to remove")
	if !ok || remove.Disabled || remove.Offscreen { t.Fatal("remove action unavailable") }
	p := remove.Bounds.Center()
	tt.Press(p, 0)
	tt.Advance((600 - 2*16) * time.Millisecond)
	if len(got) != 2 || got[1] != (receipt{"second", sidebar.WorktreeActionRemove}) || states["second"].IsContextOpen() {
		t.Fatalf("hold removal dispatched to %v", got)
	}
	tt.Release(p)
	if len(got) != 2 || len(external) != 1 { t.Fatal("release repeated an action") }
}
`
	testCopiedUsage(t, source, "TestCopiedWorktreeMenuTargets")
}
