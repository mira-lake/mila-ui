package gallery

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestReadingLocalEvents(t *testing.T) {
	s := New()
	s.Page = 20
	tt := ui.NewTester(s.View, 1280, 900)
	// Select a real rendered paragraph with native pointer and keyboard input.
	r, ok := tt.Find("结论。后文紧邻中文，“强调”仍应加粗。*转义星号*与 **代码。**后文 保持字面。")
	if !ok {
		t.Fatalf("paragraph missing: %v", tt.Texts())
	}
	tt.ClickAt(r.X+2, r.Y+r.H/2)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	before := tt.Clipboard()
	if !strings.Contains(before, "结论。后文") {
		t.Fatal("selection copy missing")
	}
	mustClick(t, tt, "追加合成片段")
	mustClick(t, tt, "模拟局部失败")
	if !strings.HasPrefix(s.Reading.Objects[0].Source, readingSample) {
		t.Fatal("failure cleared text")
	}
	mustClick(t, tt, "渲染 / 源码")
	mustClick(t, tt, "切换甲 / 乙材料")
	if s.Reading.Objects[1].Raw {
		t.Fatal("mode leaked to other object")
	}
	mustClick(t, tt, "切换甲 / 乙材料")
	if !s.Reading.Objects[0].Raw {
		t.Fatal("mode lost")
	}
	mustClick(t, tt, "渲染 / 源码")
	tt.Key(ui.Cmd, ui.KeyC)
	// Focus returns by clicking the paragraph, while its selection remains local.
	tt.ClickAt(r.X+2, r.Y+r.H/2)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	if strings.Contains(tt.Clipboard(), "乙对象") {
		t.Fatal("other object selection leaked")
	}
}
func TestReadingGalleryEvidence(t *testing.T) {
	for _, tc := range []struct {
		page, w, h int
		dark       bool
	}{{20, 1280, 900, true}, {20, 390, 844, false}, {21, 390, 844, true}, {22, 1280, 900, false}, {22, 390, 844, true}, {23, 390, 844, false}} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			s := New()
			s.Page = tc.page
			s.Dark = tc.dark
			tt := ui.NewTester(s.View, tc.w, tc.h)
			shot(t, tt, fmt.Sprintf("reading-%d-%d-dark%v", tc.page, tc.w, tc.dark))
		})
	}
}
func TestJSONGalleryEvents(t *testing.T) {
	s := New()
	s.Page = 22
	tt := ui.NewTester(s.View, 390, 844)
	mustClick(t, tt, "格式化 / 原文")
	if !s.Reading.JSONRaw || s.Reading.JSON != jsonSample {
		t.Fatal("source altered")
	}
	mustClick(t, tt, "格式化 / 原文")
	mustClick(t, tt, "完整 / 截断 JSON")
	if !strings.Contains(strings.Join(tt.Texts(), "\n"), "JSON不完整或无效") {
		t.Fatal("partial not disclosed")
	}
	mustClick(t, tt, "完整 / 截断 JSON")
	if s.Reading.JSON != jsonSample {
		t.Fatal("source not restored")
	}
}

func TestReadingAppendAndScrollOwnership(t *testing.T) {
	s := New()
	s.Page = 20
	tt := ui.NewTester(s.View, 1280, 900)
	r, ok := tt.Find("结论。后文紧邻中文，“强调”仍应加粗。*转义星号*与 **代码。**后文 保持字面。")
	if !ok {
		t.Fatal("paragraph missing")
	}
	y := r.Y + r.H/2
	tt.Press(r.X, y)
	tt.Move(r.X+42, y)
	tt.Release(r.X+42, y)
	tt.Key(ui.Cmd, ui.KeyC)
	before := tt.Clipboard()
	if before == "" {
		t.Fatal("pointer selected nothing")
	}
	mustClick(t, tt, "追加合成片段")
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != before {
		t.Fatalf("append changed selection: %q -> %q", before, got)
	}
	mustClick(t, tt, "模拟局部失败")
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != before {
		t.Fatalf("local failure changed selection: %q -> %q", before, got)
	}
	shot(t, tt, "reading-root-append-selection")
	tt.Scroll(700, 500, 0, 300)
	tt.Frame()
	tt.Advance(1e9)
	offset := s.Reading.Objects[0].Scroll.Y
	if offset <= 0 {
		t.Fatal("native scroll did not move")
	}
	mustClick(t, tt, "渲染 / 源码")
	mustClick(t, tt, "切换甲 / 乙材料")
	if s.Reading.Objects[1].Scroll.Y != 0 {
		t.Fatal("scroll leaked")
	}
	mustClick(t, tt, "切换甲 / 乙材料")
	mustClick(t, tt, "渲染 / 源码")
	if got := s.Reading.Objects[0].Scroll.Y; got != offset {
		t.Fatalf("scroll lost: %v -> %v", offset, got)
	}
	// Hidden preserves scroll, but this native shared selection is cleared.
	// Require actual reselection instead of mistaking an old clipboard for a copy.
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != "" {
		t.Fatalf("hidden selection unexpectedly copied: %q", got)
	}
	tt.Scroll(700, 500, 0, -10000)
	tt.Frame()
	tt.Advance(1e9)
	r, ok = tt.Find("结论。后文紧邻中文，“强调”仍应加粗。*转义星号*与 **代码。**后文 保持字面。")
	if !ok {
		t.Fatal("returned material missing")
	}
	y = r.Y + r.H/2
	tt.Press(r.X, y)
	tt.Move(r.X+42, y)
	tt.Release(r.X+42, y)
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != before {
		t.Fatalf("returned material cannot be reselected: %q -> %q", before, got)
	}
}
func TestCodeReadingEvents(t *testing.T) {
	s := New()
	s.Page = 21
	tt := ui.NewTester(s.View, 1280, 900)
	a, ok := tt.AccessByRole(ui.RoleTextField, "合成代码0")
	if !ok {
		t.Fatal("missing native editor")
	}
	tt.ClickAt(a.Bounds.X+100, a.Bounds.Y+20)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != s.Reading.Objects[0].Code.Buffer.String() {
		t.Fatal("code copy mismatch")
	}
	tt.Key(ui.Cmd, ui.KeyEnd)
	tt.Frame()
	if s.Reading.Objects[0].Code.ScrollY() <= 0 {
		t.Fatal("code end not reached")
	}
	mustClick(t, tt, "Go / 未知语言")
	if s.Reading.Objects[0].Code.Buffer.Language() != nil {
		t.Fatal("unknown language guessed")
	}
	mustClick(t, tt, "切换甲 / 乙材料")
	mustClick(t, tt, "切换甲 / 乙材料")
	if s.Reading.Objects[0].Code.ScrollY() <= 0 {
		t.Fatal("code scroll lost")
	}
}

func TestJSONSourceAndScrollOwnership(t *testing.T) {
	s := New()
	s.Page = 22
	tt := ui.NewTester(s.View, 390, 844)
	mustClick(t, tt, "格式化 / 原文")
	r, ok := tt.Find(jsonSample)
	if !ok {
		t.Fatal("raw JSON not built")
	}
	tt.ClickAt(r.X+3, r.Y+8)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != jsonSample {
		t.Fatal("raw selection not exact")
	}
	mustClick(t, tt, "格式化 / 原文")
	mustClick(t, tt, "格式化 / 原文")
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != "" {
		t.Fatal("hidden raw selection unexpectedly copied")
	}
	r, ok = tt.Find(jsonSample)
	if !ok {
		t.Fatal("returned raw JSON missing")
	}
	tt.ClickAt(r.X+3, r.Y+8)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != jsonSample {
		t.Fatal("returned JSON cannot be selected and copied exactly")
	}
	tt.Scroll(180, 390, 400, 0)
	tt.Frame()
	tt.Advance(1e9)
	x := s.Reading.JSONScroll[1].X
	if x <= 0 {
		t.Fatal("JSON did not scroll horizontally")
	}
	mustClick(t, tt, "格式化 / 原文")
	mustClick(t, tt, "格式化 / 原文")
	if s.Reading.JSONScroll[1].X != x {
		t.Fatal("raw JSON scroll lost over format switch")
	}
}
