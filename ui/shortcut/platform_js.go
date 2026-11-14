//go:build js

package shortcut

import (
	"strings"
	"sync"
	"syscall/js"
)

var detectWebMac = sync.OnceValue(func() bool {
	nav := js.Global().Get("navigator")
	if nav.IsNull() || nav.IsUndefined() {
		return false
	}
	if p := nav.Get("platform"); p.Type() == js.TypeString {
		s := strings.ToLower(p.String())
		if strings.Contains(s, "mac") || strings.Contains(s, "iphone") || strings.Contains(s, "ipad") {
			return true
		}
	}
	if ua := nav.Get("userAgent"); ua.Type() == js.TypeString {
		s := strings.ToLower(ua.String())
		if strings.Contains(s, "macintosh") || strings.Contains(s, "mac os") {
			return true
		}
	}
	return false
})

func hostIsMac() bool {
	return detectWebMac()
}

// MyGo's web surface maps DOM metaKey (Command) to ui.Ctrl and ctrlKey to ui.Super on macOS browsers.
func webMacSwapsCmd() bool {
	return detectWebMac()
}

func isBrowserRuntime() bool {
	return true
}
