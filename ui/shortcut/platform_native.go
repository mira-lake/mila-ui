//go:build !js

package shortcut

import "runtime"

func hostIsMac() bool {
	return runtime.GOOS == "darwin"
}

func webMacSwapsCmd() bool {
	return false
}

func isBrowserRuntime() bool {
	return false
}
