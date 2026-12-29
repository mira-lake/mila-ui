//go:build !js

package main

import (
	"fmt"

	"github.com/mira-lake/mila-ui/internal/gallery"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
)

func configureTypeface(choice string) (string, error) {
	switch choice {
	case "system":
		return "", nil
	case "geist":
		if err := galleryfont.Register(); err != nil {
			return "", err
		}
		return galleryfont.Family, nil
	default:
		return "", fmt.Errorf("unknown interface font %q; use system or geist", choice)
	}
}

func configureTypefaceUpdates(*gallery.State, func(func())) func() { return func() {} }
