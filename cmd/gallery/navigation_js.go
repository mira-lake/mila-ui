//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/mira-lake/mila-ui/internal/gallery"
)

func configureNavigation(s *gallery.State, update func(func())) func() {
	window := js.Global()
	location := window.Get("location")
	if hash := location.Get("hash").String(); hash != "" {
		s.RestoreBrowserLocation(hash)
	}
	s.ConfigureBrowserNavigation(func(fragment string, replace bool) {
		if location.Get("hash").String() == fragment {
			return
		}
		method := "pushState"
		if replace {
			method = "replaceState"
		}
		window.Get("history").Call(method, js.Null(), "", fragment)
	}, func(delta int) { window.Get("history").Call("go", delta) })
	onHistory := js.FuncOf(func(_ js.Value, _ []js.Value) any {
		fragment := location.Get("hash").String()
		update(func() { s.RestoreBrowserLocation(fragment) })
		return nil
	})
	window.Call("addEventListener", "popstate", onHistory)
	window.Call("addEventListener", "hashchange", onHistory)
	return func() {
		window.Call("removeEventListener", "popstate", onHistory)
		window.Call("removeEventListener", "hashchange", onHistory)
		onHistory.Release()
	}
}
