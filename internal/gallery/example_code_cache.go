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

func (s *exampleCodeCache) get(key string, build func() string) string {
	if s.matches(key) {
		return s.text
	}
	return s.store(key, build())
}
