//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/mira-lake/mila-ui/internal/galleryfont"
)

func configureTypeface(_ string) (string, error) {
	// The host awaits every FontFace before starting Wasm. The SDK's Web
	// RegisterFont returns before loading and cannot provide this startup gate.
	state := js.Global().Get("milaTypeface")
	if state.Type() == js.TypeObject && state.Get("ready").Truthy() && state.Get("selected").String() == "geist" {
		return galleryfont.Family, nil
	}
	return "", nil
}
