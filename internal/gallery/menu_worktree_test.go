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
	tt := ui.NewTesterWith(s.View, 1280, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	// 1. Default clean preset opens menu via real trigger click with aligned git commands and enabled 600ms hold remove.
	trig, okT := tt.Find("Worktree 操作 · feat/session-nav")
	if !okT {
		t.Fatal("missing SessionMenu-02 trigger button")
	}
	tt.ClickAt(trig.X+trig.W/2, trig.Y+trig.H/2)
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
	tt.Move(cx, cy)
	tt.Press(cx, cy)
	tt.Advance(350 * time.Millisecond)
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	tt.Release(cx, cy)
	if !strings.Contains(s.WorktreeMenus.Form.Last, worktreeMenuCopy("zh-Hans", "ActionRemove")) {
		t.Fatalf("600ms hold remove did not emit remove intent: last=%q", s.WorktreeMenus.Form.Last)
	}

	// 2. Switch to No Upstream preset -> Publish branch (git push -u) unlocks PR when clicked!
	noUpBtn, ok := tt.AccessByRole(ui.RoleButton, worktreeMenuCopy("zh-Hans", "PresetNoUpstream"))
	if !ok {
		t.Fatal("missing PresetNoUpstream button")
	}
	tt.ClickAt(noUpBtn.Bounds.X+noUpBtn.Bounds.W/2, noUpBtn.Bounds.Y+noUpBtn.Bounds.H/2)
	tt.Frame()
	s.WorktreeMenus.Form.Menu.Open = true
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
	tt.ClickAt(pubBtn.Bounds.X+pubBtn.Bounds.W/2, pubBtn.Bounds.Y+pubBtn.Bounds.H/2)
	tt.Frame()
	if !s.WorktreeMenus.Form.HasUpstream {
		t.Fatal("clicking Publish branch did not update live HasUpstream state")
	}

	// 3. Dirty preset guards merge/sync/remove while keeping Commit and Ask AI available.
	dirtyBtn, ok := tt.AccessByRole(ui.RoleButton, worktreeMenuCopy("zh-Hans", "PresetDirty"))
	if !ok {
		t.Fatal("missing PresetDirty button")
	}
	tt.ClickAt(dirtyBtn.Bounds.X+dirtyBtn.Bounds.W/2, dirtyBtn.Bounds.Y+dirtyBtn.Bounds.H/2)
	tt.Frame()
	s.WorktreeMenus.Form.Menu.Open = true
	tt.Frame()
	tt.Frame()
	if !tt.HasText("提交当前改动") || !tt.HasText("交给 AI 收口 / 处理冲突") {
		t.Fatal("dirty preset missing Commit or Ask AI wrap-up")
	}
	mergeItem, okM := tt.AccessByRole(ui.RoleMenuItem, "本地合回主线")
	if !okM || !mergeItem.Disabled {
		t.Fatalf("dirty preset did not disable Merge into base: ok=%v disabled=%v", okM, mergeItem.Disabled)
	}
	s.WorktreeMenus.Form.Menu.Open = false
	tt.Frame()

	// 4. Primary main preset hides Merge, Rename, and Remove completely.
	mainBtn, ok := tt.AccessByRole(ui.RoleButton, worktreeMenuCopy("zh-Hans", "PresetPrimary"))
	if !ok {
		t.Fatal("missing PresetPrimary button")
	}
	tt.ClickAt(mainBtn.Bounds.X+mainBtn.Bounds.W/2, mainBtn.Bounds.Y+mainBtn.Bounds.H/2)
	tt.Frame()
	s.WorktreeMenus.Form.Menu.Open = true
	tt.Frame()
	tt.Frame()
	for _, hidden := range []string{"本地合回主线", "重命名分支", "长按移除"} {
		if _, ok := tt.AccessByRole(ui.RoleMenuItem, hidden); ok {
			t.Fatalf("primary main preset unexpectedly exposed %q", hidden)
		}
	}

	// 5. Generated source stays allocation-free on steady frames.
	src := s.WorktreeMenus.Form.source()
	if !strings.Contains(src, "sidebar.WorktreeActionMenu") || !strings.Contains(src, "Primary:         true") {
		t.Fatalf("unexpected generated source: %s", src)
	}
	if allocs := testing.AllocsPerRun(20, func() { s.WorktreeMenus.Form.source() }); allocs != 0 {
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
		tt := ui.NewTesterWith(s.View, 1280, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

		capture := func(preset worktreeMenuPreset, suffix string) {
			s.WorktreeMenus.Form.applyPreset(preset)
			tt.Frame()
			s.WorktreeMenus.Form.Menu.Open = true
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
