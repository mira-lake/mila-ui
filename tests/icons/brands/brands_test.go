package brands_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
)

func TestBrandGlyphsLookupAndIdentity(t *testing.T) {
	accessors := []struct {
		name string
		fn   func() *ui.SVG
	}{
		{name: "claude", fn: brands.Claude},
		{name: "codex", fn: brands.Codex},
		{name: "commandcode", fn: brands.CommandCode},
		{name: "deepseek", fn: brands.DeepSeek},
		{name: "devin", fn: brands.Devin},
		{name: "gemini", fn: brands.Gemini},
		{name: "kimi", fn: brands.Kimi},
		{name: "kiro", fn: brands.Kiro},
		{name: "minimax", fn: brands.MiniMax},
		{name: "openai", fn: brands.OpenAI},
		{name: "opencode", fn: brands.OpenCode},
		{name: "qwen", fn: brands.Qwen},
		{name: "stepfun", fn: brands.StepFun},
		{name: "tencentcloud", fn: brands.TencentCloud},
		{name: "volcengine", fn: brands.Volcengine},
		{name: "zhipu", fn: brands.Zhipu},
	}

	names := brands.Names()
	if len(names) != len(accessors) {
		t.Fatalf("brands.Names() len = %d, want %d (%v)", len(names), len(accessors), names)
	}
	for i := 1; i < len(names); i++ {
		if names[i-1] >= names[i] {
			t.Fatalf("brands.Names() not strictly sorted: %q >= %q", names[i-1], names[i])
		}
	}

	// Mutating the returned slice must not affect subsequent calls.
	first := names[0]
	names[0] = "mutated"
	if got := brands.Names()[0]; got != first {
		t.Fatalf("brands.Names() leaked internal backing slice: got %q, want %q", got, first)
	}

	for _, tc := range accessors {
		svg := tc.fn()
		if svg == nil {
			t.Fatalf("typed accessor for %q returned nil", tc.name)
		}
		w, h := svg.Size()
		if w <= 0 || h <= 0 {
			t.Fatalf("glyph %q has non-positive dimensions: %vx%v", tc.name, w, h)
		}
		byName, ok := brands.ByName("  " + tc.name + "\t")
		if !ok || byName != svg {
			t.Fatalf("ByName(%q) = (%p, %v), want (%p, true)", tc.name, byName, ok, svg)
		}
		if must := brands.Must(tc.name); must != svg {
			t.Fatalf("Must(%q) = %p, want %p", tc.name, must, svg)
		}
		if gotName, ok := brands.NameOf(svg); !ok || gotName != tc.name {
			t.Fatalf("NameOf(%q) = (%q, %v), want (%q, true)", tc.name, gotName, ok, tc.name)
		}
		if !slices.Contains(brands.Names(), tc.name) {
			t.Fatalf("brands.Names() missing %q", tc.name)
		}
	}

	if got, ok := brands.ByName("unknown-brand-glyph"); ok || got != nil {
		t.Fatalf("ByName(unknown) = (%p, %v), want (nil, false)", got, ok)
	}
	if got, ok := brands.NameOf(nil); ok || got != "" {
		t.Fatalf("NameOf(nil) = (%q, %v), want (\"\", false)", got, ok)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("Must(unknown) did not panic")
			}
		}()
		brands.Must("unknown-brand-glyph")
	}()
}

func TestBrandsZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	selected := ui.NewSignal("claude")
	names := brands.Names()

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					ui.Row().Style(s.Gap(8)).Children(func() {
						for _, name := range names {
							svg := brands.Must(name)
							ui.Icon(svg).Style(s.Width(24), s.Height(24)).Label(name).Key("brand-" + name)
						}
					})
					ui.DynamicOn(selected.Get, func(name string) {
						ui.Icon(brands.Must(name)).Style(s.Width(32), s.Height(32)).Label("active-" + name).Key("active-brand")
					})
				})
			})
		})
	}, testkit.WithSize(420, 220))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	selected.Set("openai")
	h.Frame()
	testkit.Settle(t, h, 120)
	if _, ok := h.AccessNamed("active-openai"); !ok {
		t.Fatal("active brand icon did not update after selection change")
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
