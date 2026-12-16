//go:build !js

package visual_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/galleryfont"
)

var (
	visualFontOnce sync.Once
	visualFontErr  error
)

func requireVisualFontFamily(t *testing.T) string {
	t.Helper()
	visualFontOnce.Do(func() {
		if err := galleryfont.Register(); err != nil {
			visualFontErr = fmt.Errorf("embedded desktop font registration unavailable: %w", err)
			return
		}
		registered := map[string]bool{}
		for _, family := range ui.FontFamilies() {
			if family.Registered {
				registered[family.Name] = true
			}
		}
		for _, want := range []string{"Mila UI Geist", "Mila UI Noto Sans SC"} {
			if !registered[want] {
				visualFontErr = fmt.Errorf("embedded font family %q not registered by text engine", want)
				return
			}
		}
	})
	if visualFontErr != nil {
		t.Fatalf("visual regression baseline requires native embedded fonts: %v", visualFontErr)
	}
	return galleryfont.Family
}
