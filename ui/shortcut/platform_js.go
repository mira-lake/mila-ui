//go:build js

package shortcut

import (
	"strings"
	"syscall/js"
)

// isWebMac matches MyGo's internal/web platform check (navigator.platform
// starting with "Mac"), ensuring host detection and Ctrl/Super modifier mapping
// stay aligned with MyGo's DOM event translation.
func isWebMac() bool {
	nav := js.Global().Get("navigator")
	if nav.IsNull() || nav.IsUndefined() {
		return false
	}
	p := nav.Get("platform")
	return p.Type() == js.TypeString && strings.HasPrefix(p.String(), "Mac")
}

func hostIsMac() bool {
	return isWebMac()
}

func webMacSwapsCmd() bool {
	return isWebMac()
}
