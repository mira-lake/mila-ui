//go:build !js

package main

import (
	"github.com/mira-lake/mila-ui/internal/gallery"
)

func configureNavigation(_ *gallery.State, _ func(func())) func() { return func() {} }
