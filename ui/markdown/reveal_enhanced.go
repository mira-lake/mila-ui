//go:build mila_enhanced

package markdown

import native "github.com/egoist/mygo/ui/markdown"

func readerReveal(host *native.Reveal, dark bool) native.Reveal {
	r := defaultReaderReveal(host)
	if r.Fade >= 0 {
		if r.Blur == 0 {
			r.Blur = 8
			if dark {
				r.Blur = 6
			}
		}
		if r.Rise == 0 {
			r.Rise = .35
		}
	}
	return r
}
