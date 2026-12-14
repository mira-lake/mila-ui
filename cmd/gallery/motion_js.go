//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/mira-lake/mila-ui/internal/gallery"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func applyReducedMotion(s *gallery.State, reduced bool) {
	if s == nil {
		return
	}
	var opts theme.AppearanceOptions
	if s.Appearance != nil {
		opts = s.Appearance.Options
		opts.Mode = theme.ModeOf(s.Appearance.Theme)
	} else {
		opts.Mode = theme.AppearanceDark
	}
	if s.Appearance != nil && opts.ReduceMotion == reduced && s.Appearance.ReduceMotion == reduced {
		return
	}
	opts.ReduceMotion = reduced
	s.AdoptAppearance(theme.NewAppearance(opts))
}

func configureReducedMotion(s *gallery.State, forced bool, update func(func())) func() {
	window := js.Global()
	matchMedia := window.Get("matchMedia")
	if matchMedia.Type() != js.TypeFunction {
		return func() {}
	}
	mql := matchMedia.Invoke("(prefers-reduced-motion: reduce)")
	if mql.Type() != js.TypeObject || mql.IsNull() || mql.IsUndefined() {
		return func() {}
	}
	apply := func(matches bool) {
		applyReducedMotion(s, forced || matches)
	}
	apply(mql.Get("matches").Bool())
	if mql.Get("addEventListener").Type() != js.TypeFunction {
		return func() {}
	}
	onChange := js.FuncOf(func(_ js.Value, args []js.Value) any {
		matches := mql.Get("matches").Bool()
		if len(args) > 0 && args[0].Type() == js.TypeObject && !args[0].IsNull() && !args[0].IsUndefined() {
			if v := args[0].Get("matches"); v.Type() == js.TypeBoolean {
				matches = v.Bool()
			}
		}
		if update != nil {
			update(func() { apply(matches) })
		} else {
			apply(matches)
		}
		return nil
	})
	mql.Call("addEventListener", "change", onChange)
	return func() {
		if mql.Get("removeEventListener").Type() == js.TypeFunction {
			mql.Call("removeEventListener", "change", onChange)
		}
		onChange.Release()
	}
}
