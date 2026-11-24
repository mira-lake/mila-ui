//go:build !mila_enhanced

package markdown

import native "github.com/egoist/mygo/ui/markdown"

func readerReveal(host *native.Reveal, _ bool) native.Reveal {
	return defaultReaderReveal(host)
}
