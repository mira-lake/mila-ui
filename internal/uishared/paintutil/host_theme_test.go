package paintutil

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHostThemeCoalescesBeforeDrain(t *testing.T) {
	base := theme.Resolve(theme.AppearanceLight, false)
	dark := *theme.Theme(true)
	oled := *theme.Resolve(theme.AppearanceBlack, false).Native
	o := &themeObserver{alive: true, base: ui.NewSignal(base), override: ui.NewSignal[*ui.Theme](nil)}
	current := ui.NewSignal(base.Native)
	var queue []func()
	post := func(fn func()) { queue = append(queue, fn) }
	writes := 0
	tt := ui.NewTester(func() {
		ui.Themed(current).Children(func() {
			o.box = ui.Box()
		})
		ui.Watch(o.override.Get, func(_, _ *ui.Theme) { writes++ })
	}, 100, 100)
	defer tt.Close()

	check := func(label string, posts, changes int, want *ui.Theme, samples ...*ui.Theme) {
		t.Helper()
		writes = 0
		for _, sample := range samples {
			current.Set(sample)
			o.sample(sample, post)
		}
		if len(queue) != posts || writes != 0 || o.themeQueued != (posts != 0) {
			t.Fatalf("%s before drain: posts=%d writes=%d pending=%t", label, len(queue), writes, o.themeQueued)
		}
		ui.Flush()
		for _, fn := range queue {
			fn()
		}
		queue = nil
		got := o.override.Peek()
		if o.themeQueued || writes != changes || (got == nil) != (want == nil) || got != nil && *got != *want {
			t.Fatalf("%s after drain: pending=%t writes=%d (want %d) override=%v (want %v)", label, o.themeQueued, writes, changes, got, want)
		}
	}
	check("base", 0, 0, nil, base.Native)
	check("reverse to base", 1, 0, nil, &dark, base.Native)
	check("publish only final", 1, 1, &oled, &dark, &oled)
	check("equal by value", 0, 0, &oled, &oled)
	check("reverse to override", 1, 0, &oled, &dark, &dark, &oled)
	check("replace pending clear", 1, 1, &dark, base.Native, &dark)
	check("clear", 1, 1, nil, base.Native)

	o.sample(&dark, post)
	if len(queue) != 1 {
		t.Fatalf("posts before unmount = %d, want 1", len(queue))
	}
	o.alive = false
	queue[0]()
	if o.override.Peek() != nil {
		t.Fatal("queued sample published after unmount")
	}
}

func TestHostThemeReversalDuringFrame(t *testing.T) {
	var o *themeObserver
	writes := 0
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		base := theme.TokensOf()
		box, _ := PassiveCanvas(ui.Box(), ProbeStyle)
		o = attachThemeObserver(base, InitialThemeOverride(base.Peek()), box, true, nil)
		ui.Watch(o.override.Get, func(_, _ *ui.Theme) { writes++ })
	}, 200, 100)
	defer tt.Close()

	writes = 0
	c := o.wp.Value()
	if c == nil {
		t.Fatal("themeObserver lost live context")
	}
	o.sample(theme.Theme(true), c.Post)
	if !o.themeQueued {
		t.Fatal("first diverging sample did not queue a post")
	}
	o.sample(theme.Theme(false), c.Post)
	if o.pendingTheme != nil {
		t.Fatal("reverse sample did not clear pending override")
	}
	tt.Frame()
	if o.themeQueued || o.override.Peek() != nil || writes != 0 {
		t.Fatalf("reverse sample left pending=%t override=%v writes=%d", o.themeQueued, o.override.Peek(), writes)
	}
}
