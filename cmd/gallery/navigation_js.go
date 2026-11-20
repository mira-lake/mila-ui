//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/mira-lake/mila-ui/internal/gallery"
)

func configureNavigation(s *gallery.State, update func(func())) func() {
	window := js.Global()
	location := window.Get("location")
	history := window.Get("history")
	hash := location.Get("hash").String()
	if hash != "" {
		s.RestoreBrowserLocation(hash)
	}
	// Mark gallery-owned entries so in-app traversal retains disclosure. A fresh
	// hash link has no matching marker and reveals its destination when opened.
	history.Call("replaceState", hash, "")
	s.ConfigureBrowserNavigation(func(fragment string, replace bool) {
		if hash == fragment {
			return
		}
		method := "pushState"
		if replace {
			method = "replaceState"
		}
		history.Call(method, fragment, "", fragment)
		hash = location.Get("hash").String()
	}, func(delta int) { history.Call("go", delta) })
	onHistory := js.FuncOf(func(_ js.Value, _ []js.Value) any {
		fragment := location.Get("hash").String()
		if fragment == hash {
			return nil
		}
		hash = fragment
		state := history.Get("state")
		if state.Type() == js.TypeString && state.String() == fragment {
			update(func() { s.RestoreBrowserHistory(fragment) })
		} else {
			history.Call("replaceState", fragment, "")
			update(func() { s.RestoreBrowserLocation(fragment) })
		}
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
