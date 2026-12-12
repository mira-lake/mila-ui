package gallery

import (
	"github.com/egoist/mygo/ui"
)

// Keep only the current configuration's source, owned by the original demo.
// Never retain the builder: it can capture a build-scoped Context. Interactive
// values referenced as model fields in the source do not invalidate the source.
type exampleCodeCache[K comparable] struct {
	key   K
	text  string
	ready bool
}

func (s *exampleCodeCache[K]) get(key K, build func() string) string {
	if !s.ready || s.key != key {
		s.text = build()
		s.key, s.ready = key, true
	}
	return s.text
}

type sliderCodeKey struct {
	index                    int
	language                 string
	segments                 string
	disabled, hideBubble     bool
	reduced, accent, stepped bool
}

func sliderCode(index int, d *sliderDemo, language string) string {
	key := sliderCodeKey{index: index, language: language, segments: d.Segments.Get(), disabled: d.Disabled.Get(), hideBubble: d.HideBubble.Get(), reduced: d.ReduceMotion.Get(), accent: d.Accent.Get(), stepped: d.Stepped.Get()}
	return d.code.get(key, func() string { return buildSliderCode(index, d, language) })
}

type menuCodeKey struct {
	index                             int
	language, placement, trailingMode string
	disabled, custom, tall, showHints bool
}

func menuCode(index int, d *menuDemo) string {
	c := ui.Current()
	return menuCodeForLocale(c.Locale(), index, d)
}

func menuCodeForLocale(language string, index int, d *menuDemo) string {
	key := menuCodeKey{index: index, language: language, placement: d.Placement.Get(), trailingMode: d.TrailingMode.Get(),
		disabled: d.Disabled.Get(), custom: d.Custom.Get(), tall: d.Tall.Get(), showHints: d.ShowHints.Get()}
	return d.code.get(key, func() string { return buildMenuCode(language, index, d) })
}
