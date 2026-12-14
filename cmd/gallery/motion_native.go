//go:build !js || !wasm

package main

import "github.com/mira-lake/mila-ui/internal/gallery"

func configureReducedMotion(_ *gallery.State, _ bool, _ func(func())) func() {
	return func() {}
}
