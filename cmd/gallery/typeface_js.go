//go:build js && wasm

package main

import (
	"strings"
	"sync"
	"sync/atomic"
	"syscall/js"

	"github.com/mira-lake/mila-ui/internal/gallery"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
)

const typefaceChangeEvent = "mila:typeface-change"

func webTypefaceFamily() string {
	state := js.Global().Get("milaTypeface")
	if state.Type() != js.TypeObject || !state.Get("ready").Truthy() || state.Get("selected").String() != "geist" {
		return ""
	}
	if family := state.Get("family"); family.Type() == js.TypeString {
		if trimmed := strings.TrimSpace(family.String()); trimmed != "" {
			return trimmed
		}
	}
	return galleryfont.Family
}

func configureTypeface(_ string) (string, error) {
	// The host awaits the startup font gate before starting Wasm.
	return webTypefaceFamily(), nil
}

func configureTypefaceUpdates(s *gallery.State, update func(func())) func() {
	if s == nil {
		return func() {}
	}
	window := js.Global()
	if window.Get("addEventListener").Type() != js.TypeFunction {
		return func() {}
	}
	var closed atomic.Bool
	var mu sync.Mutex
	lastFamily := webTypefaceFamily()

	syncFamily := func() {
		if closed.Load() {
			return
		}
		nextFamily := webTypefaceFamily()
		if nextFamily == "" {
			return
		}
		mu.Lock()
		same := nextFamily == lastFamily
		mu.Unlock()
		if same {
			return
		}
		apply := func() {
			if closed.Load() {
				return
			}
			mu.Lock()
			if nextFamily == lastFamily {
				mu.Unlock()
				return
			}
			lastFamily = nextFamily
			mu.Unlock()
			s.UpdateTypeface(nextFamily)
		}
		if update != nil {
			update(apply)
		} else {
			apply()
		}
	}

	onChange := js.FuncOf(func(_ js.Value, _ []js.Value) any {
		syncFamily()
		return nil
	})
	window.Call("addEventListener", typefaceChangeEvent, onChange)
	syncFamily()

	return func() {
		closed.Store(true)
		if window.Get("removeEventListener").Type() == js.TypeFunction {
			window.Call("removeEventListener", typefaceChangeEvent, onChange)
		}
		onChange.Release()
	}
}
