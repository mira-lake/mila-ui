//go:build js && wasm

package main

import (
	"syscall/js"
	"testing"

	"github.com/mira-lake/mila-ui/internal/gallery"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func installMockTypefaceHost(t *testing.T, initialFamily string) (setFamily func(string), dispatch func(), listenerCount func() int) {
	t.Helper()
	global := js.Global()
	prevState := global.Get("milaTypeface")
	prevAdd := global.Get("addEventListener")
	prevRemove := global.Get("removeEventListener")
	t.Cleanup(func() {
		if prevState.IsUndefined() {
			global.Delete("milaTypeface")
		} else {
			global.Set("milaTypeface", prevState)
		}
		if prevAdd.IsUndefined() {
			global.Delete("addEventListener")
		} else {
			global.Set("addEventListener", prevAdd)
		}
		if prevRemove.IsUndefined() {
			global.Delete("removeEventListener")
		} else {
			global.Set("removeEventListener", prevRemove)
		}
	})

	harness := global.Get("Function").New("initialFamily", `
		const listeners = new Map();
		globalThis.milaTypeface = {
			requested: "geist",
			selected: "geist",
			ready: true,
			family: initialFamily,
		};
		globalThis.addEventListener = (name, fn) => {
			if (!listeners.has(name)) listeners.set(name, new Set());
			listeners.get(name).add(fn);
		};
		globalThis.removeEventListener = (name, fn) => {
			listeners.get(name)?.delete(fn);
		};
		return {
			setFamily(next) { globalThis.milaTypeface.family = next; },
			dispatch() {
				for (const fn of [...(listeners.get("mila:typeface-change") || [])]) fn({});
			},
			count() { return (listeners.get("mila:typeface-change") || new Set()).size; },
		};
	`).Invoke(initialFamily)

	return func(next string) { harness.Call("setFamily", next) },
		func() { harness.Call("dispatch") },
		func() int { return harness.Call("count").Int() }
}

func TestConfigureTypefaceUsesHostFamily(t *testing.T) {
	const lazyHost = "Mila UI Geist, Mila UI Noto Sans SC, system-ui"
	setFamily, _, _ := installMockTypefaceHost(t, lazyHost)

	family, err := configureTypeface("geist")
	if err != nil {
		t.Fatalf("configureTypeface error: %v", err)
	}
	if family != lazyHost {
		t.Fatalf("configureTypeface = %q, want %q", family, lazyHost)
	}

	setFamily("")
	family, err = configureTypeface("geist")
	if err != nil {
		t.Fatalf("configureTypeface fallback error: %v", err)
	}
	if family != galleryfont.Family {
		t.Fatalf("empty family fallback = %q, want %q", family, galleryfont.Family)
	}
}

func TestConfigureTypefaceUpdatesPreservesCurrentAppearanceAndStopsOnClose(t *testing.T) {
	const lazyHost = "Mila UI Geist, Mila UI Noto Sans SC, system-ui"
	const fullHost = "Mila UI Geist, Mila UI Noto Sans SC, system-ui, sans-serif"
	setFamily, dispatch, listenerCount := installMockTypefaceHost(t, lazyHost)

	s := gallery.New()
	t.Cleanup(s.Close)
	s.ConfigureTypeface(lazyHost)
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{
		Mode:         theme.AppearanceLight,
		ReduceMotion: true,
		HighContrast: true,
	}))

	updates := 0
	var pending []func()
	closeUpdates := configureTypefaceUpdates(s, func(fn func()) {
		updates++
		pending = append(pending, fn)
	})
	if listenerCount() != 1 {
		t.Fatalf("listener count = %d, want 1", listenerCount())
	}
	if updates != 0 {
		t.Fatalf("unchanged initial family scheduled %d updates, want 0", updates)
	}

	// Simulate user switching appearance after startup, before CJK arrives.
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{
		Mode:         theme.AppearanceBlack,
		ReduceMotion: true,
		HighContrast: true,
	}))
	s.Query = "button"
	s.Mode = "catalog"

	setFamily(fullHost)
	dispatch()
	if updates != 1 || len(pending) != 1 {
		t.Fatalf("updates = %d, pending = %d, want 1", updates, len(pending))
	}
	pending[0]()
	pending = pending[:0]

	if got := s.Appearance.Theme.Font; got != fullHost {
		t.Fatalf("Theme.Font = %q, want %q", got, fullHost)
	}
	if got := theme.ModeOf(s.Appearance.Theme); got != theme.AppearanceBlack {
		t.Fatalf("Mode = %v, want AppearanceBlack", got)
	}
	if !s.Appearance.Options.ReduceMotion || !s.Appearance.Options.HighContrast {
		t.Fatalf("appearance preferences lost: %+v", s.Appearance.Options)
	}
	if s.Query != "button" || s.Mode != "catalog" {
		t.Fatalf("page state changed: mode=%q query=%q", s.Mode, s.Query)
	}

	// Duplicate event with same family must not re-apply.
	dispatch()
	if updates != 1 {
		t.Fatalf("duplicate event scheduled update: count = %d, want 1", updates)
	}

	// Queued update after close must be ignored and listener detached.
	setFamily("Mila UI Geist, Custom, system-ui")
	dispatch()
	if len(pending) != 1 {
		t.Fatalf("expected 1 queued update before close, got %d", len(pending))
	}
	closeUpdates()
	if listenerCount() != 0 {
		t.Fatalf("listener count after close = %d, want 0", listenerCount())
	}
	pending[0]()
	if got := s.Appearance.Theme.Font; got != fullHost {
		t.Fatalf("queued update mutated closed state: Theme.Font = %q, want %q", got, fullHost)
	}

	// Events after close are ignored.
	dispatch()
	if updates != 2 {
		t.Fatalf("post-close event scheduled update: count = %d, want 2", updates)
	}
}
