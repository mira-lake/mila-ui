//go:build !js

package shortcut

import (
	"runtime"

	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
)

func hostEnv() shortcutcore.HostEnv {
	isMac := runtime.GOOS == "darwin"
	return shortcutcore.HostEnv{IsMac: isMac, DarwinEditCommands: isMac}
}
