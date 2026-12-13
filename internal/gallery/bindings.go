package gallery

import "github.com/egoist/mygo/ui"

func inverted(value ui.Reader[bool]) func() bool {
	return func() bool { return !value.Get() }
}

func textEquals(value ui.Reader[string], expected string) func() bool {
	return func() bool { return value.Get() == expected }
}

func textDiffers(value ui.Reader[string], expected string) func() bool {
	return func() bool { return value.Get() != expected }
}

func setFlag(value *ui.Signal[bool], next bool) func() {
	return func() { value.Set(next) }
}

func toggleFlag(value *ui.Signal[bool]) func() {
	return func() { value.Set(!value.Peek()) }
}

func setText(value *ui.Signal[string], next string) func() {
	return func() { value.Set(next) }
}
