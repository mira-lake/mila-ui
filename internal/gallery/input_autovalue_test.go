package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAutoValueInputGalleryFormAndInteraction(t *testing.T) {
	entry, ok := LookupCatalogCode("Input-11")
	if !ok || entry.Code != "Input-11" || entry.ID != autoValueInputID || entry.NavigationGroup != "输入与编辑" || entry.NavigationModule != "输入框" || entry.Topic != "input" {
		t.Fatalf("unexpected Input-11 registration: ok=%v entry=%+v", ok, entry)
	}

	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Input-11")
	tt := newGalleryTester(t, s.View, 1280, 900)
	if !tt.HasText("Input-11") || !tt.HasText("sa-amber-tide") || !tt.HasText("随机") {
		t.Fatalf("missing Input-11 auto-value content; texts=%v", tt.Texts())
	}

	mustClick(t, tt, "分支名")
	tt.Frame()
	editing := func(value string) string {
		return autoValueInputCopy("zh-Hans", "FeedbackEditing", map[string]any{"value": value})
	}
	if !tt.HasExactText(editing("sa-amber-tide")) {
		t.Fatalf("seed should still submit the automatic value: %v", tt.Texts())
	}
	tt.Type("gallery-demo")
	tt.Frame()
	if !tt.HasExactText(editing("sa-gallery-demo")) {
		t.Fatalf("editing feedback did not follow the draft: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasExactText(autoValueInputCopy("zh-Hans", "FeedbackCustom", map[string]any{"value": "sa-gallery-demo"})) {
		t.Fatalf("missing committed custom value: %v", tt.Texts())
	}
	if s.AutoValueInputs.Form.Value.Get() != "sa-gallery-demo" {
		t.Fatalf("Form.Value = %q, want %q", s.AutoValueInputs.Form.Value.Get(), "sa-gallery-demo")
	}
	if s.AutoValueInputs.Preview.Value.Get() != "" {
		t.Fatalf("preview state leaked: %q", s.AutoValueInputs.Preview.Value.Get())
	}

	// Live reroll updates the automatic branch preview while usage code stays canonical.
	d := newAutoValueInputDemo()
	if got := d.autoValue(); got != "sa-amber-tide" {
		t.Fatalf("initial autoValue = %q, want sa-amber-tide", got)
	}
	d.AutoIndex.Set(d.AutoIndex.Get() + 1)
	if got := d.autoValue(); got != "sa-cobalt-moss" {
		t.Fatalf("rerolled autoValue = %q, want sa-cobalt-moss", got)
	}
	d.AutoIndex.Set(d.AutoIndex.Get() + len(autoValueDemoSuffixes) - 1)
	if got := d.autoValue(); got != "sa-amber-tide" {
		t.Fatalf("wrapped autoValue = %q, want sa-amber-tide", got)
	}
	want := compiledExample("Input-11")
	for _, lang := range []string{"zh-Hans", "en"} {
		s.locale = lang
		detail := s.autoValueInputDetail()
		if detail.BuildCode != nil || detail.resolveCode() != want || !strings.Contains(want, "sa-amber-tide") {
			t.Fatalf("Input-11 (%s) expected static compiled example, dynamic=%v", lang, detail.BuildCode != nil)
		}
	}
}

func TestAutoValueInputFeedbackFollowsEditingAndLocale(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Input-11")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("en")
	feedback := func(lang, key, value string) {
		t.Helper()
		tt.Frame()
		want := autoValueInputCopy(lang, key, map[string]any{"value": value})
		if !tt.HasExactText(want) {
			t.Fatalf("missing %q in %v", want, tt.Texts())
		}
	}

	mustClick(t, tt, autoValueInputCopy("en", "FieldLabel"))
	tt.Type("x")
	feedback("en", "FeedbackEditing", "sa-x")
	tt.SetLocale("zh-Hans")
	feedback("zh-Hans", "FeedbackEditing", "sa-x")
	tt.Key(0, ui.KeyBackspace)
	feedback("zh-Hans", "FeedbackEditing", "sa-amber-tide")
	label := autoValueInputCopy("zh-Hans", "FieldLabel")
	field, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok || !field.Focused || field.Value != "sa-" || s.AutoValueInputs.Form.Value.Peek() != "" {
		t.Fatalf("expected the focused seed and an empty bound value, got %+v", field)
	}

	tt.Key(0, ui.KeyTab)
	feedback("zh-Hans", "FeedbackAuto", "sa-amber-tide")
	tt.Key(ui.Shift, ui.KeyTab)
	if active, _ := tt.TextInputActive(); active || !tt.Focused(label) {
		t.Fatal("expected focus on the display without opening the editor")
	}
	feedback("zh-Hans", "FeedbackAuto", "sa-amber-tide")

	mustClick(t, tt, label)
	tt.Type("other")
	feedback("zh-Hans", "FeedbackEditing", "sa-other")
	tt.Key(0, ui.KeyEscape)
	feedback("zh-Hans", "FeedbackAuto", "sa-amber-tide")
	if got := s.AutoValueInputs.Form.Value.Peek(); got != "" {
		t.Fatalf("cancel left a custom value %q", got)
	}
}

func TestInputDetailResizeKeepsNativeDraft(t *testing.T) {
	for _, tc := range []struct{ code, label, seed string }{
		{"Input-10", floatInputCopy("en", "BasicLabel"), ""},
		{"Input-11", autoValueInputCopy("en", "FieldLabel"), "sa-"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.code)
			tt := newGalleryTester(t, s.View, 390, 1000)
			tt.SetLocale("en")
			mustClick(t, tt, tc.label)
			tt.Type("draft")
			tt.Key(ui.Shift, ui.KeyLeft)
			editor := tt.TextInputState().Client
			if editor == nil {
				t.Fatal("missing native editor")
			}
			selection := editor.Selection()
			if selection.Range.End-selection.Range.Start != 1 {
				t.Fatalf("expected one selected character, got %+v", selection)
			}
			field := func() ui.AccessInfo {
				t.Helper()
				a, ok := tt.AccessByRole(ui.RoleTextField, tc.label)
				if !ok || !a.Focused || a.Bounds.W <= 0 || tt.TextInputState().Client != editor || editor.Selection() != selection {
					t.Fatalf("resize lost the original field, focus or selection: %+v", a)
				}
				return a
			}
			narrow := field()
			if narrow.Value != tc.seed+"draft" {
				t.Fatalf("unexpected initial draft %q", narrow.Value)
			}
			tt.Resize(1440, 1000)
			wide := field()
			// The 390-wide document leaves 302 DIP inside the preview. Both
			// fields grow with the stage until its 420 DIP limit.
			if delta := wide.Bounds.W - narrow.Bounds.W; delta < 117 || delta > 119 {
				t.Errorf("unexpected editor width change: narrow=%v wide=%v", narrow.Bounds.W, wide.Bounds.W)
			}
			tt.Resize(390, 1000)
			if back := field(); back.Bounds.W != narrow.Bounds.W || back.Value != narrow.Value {
				t.Fatalf("narrow field did not recover its bounds and value: %+v", back)
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if got, ok := tt.AccessByRole(ui.RoleTextField, tc.label); !ok || got.Value != tc.seed {
				t.Fatalf("resize lost native undo: %q -> %q", narrow.Value, got.Value)
			}
		})
	}
}

func TestFloatInputRowFollowsAvailableWidth(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Input-10")
	tt := newGalleryTester(t, s.View, 390, 1320)
	tt.SetLocale("en")
	peer := floatInputCopy("en", "RowPeerLabel")
	if _, ok := tt.AccessByRole(ui.RoleTextField, peer); ok {
		t.Fatal("narrow row exposes the peer field")
	}
	note := floatInputCopy("en", "InsideNoteLabel")
	narrow, ok := tt.AccessByRole(ui.RoleTextField, note)
	if !ok || narrow.Bounds.W == 0 {
		t.Fatal("missing narrow style example")
	}
	tt.Resize(1440, 1320)
	tt.Frame()
	wide, ok := tt.AccessByRole(ui.RoleTextField, note)
	if delta := wide.Bounds.W - narrow.Bounds.W; !ok || delta < 217 || delta > 219 {
		t.Errorf("expected the style example to grow from 302 to 520 DIP: narrow=%+v wide=%+v", narrow.Bounds, wide.Bounds)
	}
	mustClick(t, tt, peer)
	tt.Type("first")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("second")
	// The host field is only shown when the row has at least 360 DIP.
	tt.Resize(447, 1320)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, peer); ok {
		t.Fatal("peer field stayed visible after narrowing")
	}
	tt.Resize(448, 1320)
	tt.Frame()
	if node, ok := tt.AccessByRole(ui.RoleTextField, peer); !ok || node.Value != "second" {
		t.Fatalf("peer field lost its draft: %+v", node)
	}
	mustClick(t, tt, peer)
	tt.Key(ui.Ctrl, ui.KeyZ)
	if got := s.FloatInputs.Form.RowHost.Get(); got != "first" {
		t.Fatalf("hidden peer lost its native history: %q", got)
	}
}

func TestFloatInputModuleFollowsAvailableWidth(t *testing.T) {
	s := New()
	defer s.Close()
	for _, section := range s.moduleSections(browserModuleKey("输入与编辑", "输入框")) {
		if section.ID != floatInputID {
			continue
		}
		tt := newGalleryTester(t, func() { section.Body(390) }, 390, 1300)
		tt.SetLocale("en")
		label := floatInputCopy("en", "BasicLabel")
		mustClick(t, tt, label)
		tt.Type("module")
		start, ok := tt.AccessByRole(ui.RoleTextField, label)
		if !ok || !start.Focused || start.Value != "module" {
			t.Fatalf("missing module draft: %+v", start)
		}
		tt.Resize(960, 1300)
		tt.Frame()
		wide, ok := tt.AccessByRole(ui.RoleTextField, label)
		// Each side has 12 DIP of stage padding and a 24 DIP example inset.
		// The available width grows from 318 DIP to the 420 DIP limit.
		if delta := wide.Bounds.W - start.Bounds.W; !ok || !wide.Focused || wide.Value != start.Value || delta < 101 || delta > 103 {
			t.Fatalf("module field after resize: narrow=%+v wide=%+v", start.Bounds, wide)
		}
		tt.Resize(390, 1300)
		tt.Frame()
		if back, ok := tt.AccessByRole(ui.RoleTextField, label); !ok || !back.Focused || back.Bounds.W != start.Bounds.W || back.Value != start.Value {
			t.Fatalf("returning to the narrow module lost width, focus or draft: %+v", back)
		}
		return
	}
	t.Fatal("missing floating input module")
}
