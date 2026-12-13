package gallery

// Keep only the current configuration's source, owned by the original demo.
// Never retain the builder: it can capture a build-scoped Context. Interactive
// values referenced as model fields in the source do not invalidate the source.
type exampleCodeCache struct {
	key   any
	text  string
	ready bool
}

// Only use comparable keys. Compare before passing a struct key to build
// or store so a cache hit does not allocate a boxed key.
func (s *exampleCodeCache) matches(key any) bool { return s.ready && s.key == key }

func (s *exampleCodeCache) store(key any, text string) string {
	s.key, s.text, s.ready = key, text, true
	return text
}

func (s *exampleCodeCache) build(key any, build func() string) string {
	return s.store(key, build())
}

func (s *exampleCodeCache) get(key string, build func() string) string {
	if s.matches(key) {
		return s.text
	}
	return s.build(key, build)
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
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.store(key, buildSliderCode(index, d, language))
}

type menuCodeKey struct {
	index                             int
	language, placement, trailingMode string
	disabled, custom, tall, showHints bool
}

func menuCodeForLocale(language string, index int, d *menuDemo) string {
	key := menuCodeKey{index: index, language: language, placement: d.Placement.Get(), trailingMode: d.TrailingMode.Get(),
		disabled: d.Disabled.Get(), custom: d.Custom.Get(), tall: d.Tall.Get(), showHints: d.ShowHints.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.store(key, buildMenuCode(language, index, d))
}
