package markdown

import (
	"time"

	nativemd "github.com/egoist/mygo/ui/markdown"
)

var markdownStillReveal = nativemd.Reveal{Unit: nativemd.AtOnce, Fade: -1}

func defaultReaderReveal(host *nativemd.Reveal) nativemd.Reveal {
	var r nativemd.Reveal
	if host != nil {
		r = *host
	}
	if r.Fade == 0 {
		r.Fade = 700 * time.Millisecond
	}
	return r
}
