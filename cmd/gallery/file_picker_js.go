//go:build js && wasm

package main

import (
	"github.com/egoist/mygo"

	"github.com/mira-lake/mila-ui/internal/gallery"
)

func configureFilePicker(_ *gallery.State, _ *mygo.Window) {}
