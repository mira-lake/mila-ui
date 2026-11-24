package markdown

import (
	"time"

	native "github.com/egoist/mygo/ui/markdown"
)

func defaultReaderReveal(host *native.Reveal) native.Reveal {
	var r native.Reveal
	if host != nil {
		r = *host
	}
	if r.Fade == 0 {
		r.Fade = 700 * time.Millisecond
	}
	return r
}
