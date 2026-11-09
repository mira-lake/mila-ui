package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"testing"
)

func TestGitDiffReceiptsAndLocate(t *testing.T) {
	s := NewGitDiff(gitTestRef(), GitUncommitted, "")
	s.SetFiles([]GitFile{{ID: "a", Path: "a.go"}})
	r, _ := s.Begin("a", false)
	body := GitDiffBody{Kind: "text", Old: "a\r\n", New: "b\r\n", Language: "go", Observation: GitObservation{State: "ready", Complete: true}}
	if !s.Apply(r, body, "") || s.File("a").Body.New != "b\r\n" {
		t.Fatal("bytes")
	}
	f := s.File("a")
	native := f.Native.New
	r, _ = s.Begin("a", true)
	s.Apply(r, GitDiffBody{}, "failure")
	if f.Native.New != native || f.Body.New != body.New {
		t.Fatal("failure lost reader")
	}
	if !s.Locate("a", editor.DiffNew, 1) || s.Locate("a", editor.DiffNew, 90) {
		t.Fatal("line bounds")
	}
	r, _ = s.Begin("a", false)
	s.Close()
	s.Reopen()
	if s.Apply(r, body, "") {
		t.Fatal("closed token")
	}
	s.SetFiles([]GitFile{{ID: "a", Path: "renamed.go"}})
	if s.File("a") != f {
		t.Fatal("reader replaced")
	}
}
func TestGitPatchNativeRange(t *testing.T) {
	s := NewGitDiff(gitTestRef(), GitUnstaged, "")
	s.SetFiles([]GitFile{{ID: "a"}})
	r, _ := s.Begin("a", false)
	patch := "--- a/a.go\n+++ b/a.go\n@@ -40,2 +40,2 @@\n a\n-b\n+c\n"
	s.Apply(r, GitDiffBody{Kind: "text", Patch: patch, Language: "go"}, "")
	if !s.Locate("a", editor.DiffNew, 41) || s.Locate("a", editor.DiffNew, 1) {
		t.Fatal("patch file line mapping")
	}
	tt := ui.NewTester(func(c *ui.Context) { GitDiff(c, s, GitDiffOptions{}) }, 390, 844)
	tt.Frame()
	if len(s.File("a").Native.Hunks()) != 1 {
		t.Fatal("native patch consumer")
	}
}
func TestGitDiffNativeModes(t *testing.T) {
	for _, width := range []int{1280, 390} {
		for _, dark := range []bool{false, true} {
			s := NewGitDiff(gitTestRef(), GitUncommitted, "")
			s.SetFiles([]GitFile{{ID: "a", Path: "a.go"}})
			r, _ := s.Begin("a", false)
			s.Apply(r, GitDiffBody{Kind: "text", Old: "package a\n", New: "package b\n"}, "")
			tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(Theme(dark)); GitDiff(c, s, GitDiffOptions{}) }, width, 844)
			for _, label := range []string{"统一／并排", "全部折叠", "全部展开", "视觉折行"} {
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
			}
			tt.Frame()
		}
	}
}

func TestGitDiffOriginalFileList(t *testing.T) {
	s := NewGitDiff(gitTestRef(), GitScope("commit c"), "c")
	r := s.BeginFiles()
	old := r
	r = s.BeginFiles()
	if s.ApplyFiles(old, []GitFile{{ID: "wrong"}}, "") {
		t.Fatal("superseded list")
	}
	s.ApplyFiles(r, []GitFile{{ID: "a"}}, "")
	f := s.File("a")
	r = s.BeginFiles()
	s.ApplyFiles(r, nil, "fail")
	if s.File("a") != f {
		t.Fatal("failed list lost reader")
	}
	r = s.BeginFiles()
	r.Commit = "other"
	if s.ApplyFiles(r, nil, "") {
		t.Fatal("cross commit")
	}
}

func TestGitDiffObservationVariants(t *testing.T) {
	for _, kind := range []string{"text", "二进制", "冲突", "仅元数据", "不支持", "超限"} {
		s := NewGitDiff(gitTestRef(), GitUncommitted, "")
		s.SetFiles([]GitFile{{ID: "a", OldPath: "原名", Path: "新名", Conflict: kind == "冲突"}})
		r, _ := s.Begin("a", false)
		b := GitDiffBody{Kind: kind, Detail: "exact detail", Observation: GitObservation{State: "ready", Complete: false, Detail: "truncated"}}
		s.Apply(r, b, "")
		tt := ui.NewTester(func(c *ui.Context) { GitDiff(c, s, GitDiffOptions{}) }, 390, 844)
		tt.Frame()
		if !tt.HasText("truncated") {
			t.Fatal("partial omitted")
		}
		if kind != "text" && !tt.HasText("exact detail") {
			t.Fatal("kind detail lost")
		}
	}
}

func TestGitPatchUnchangedRefreshKeepsNativeBuffers(t *testing.T) {
	s := NewGitDiff(gitTestRef(), GitUnstaged, "")
	s.SetFiles([]GitFile{{ID: "a"}})
	b := GitDiffBody{Kind: "text", Patch: "--- a/a\n+++ b/a\n@@ -1 +1 @@\n-old\n+new\n"}
	r, _ := s.Begin("a", false)
	s.Apply(r, b, "")
	native := s.File("a").Native.New
	r, _ = s.Begin("a", false)
	b.Observation.At = "later"
	s.Apply(r, b, "")
	if s.File("a").Native.New != native {
		t.Fatal("unchanged patch reset native caret owner")
	}
}
