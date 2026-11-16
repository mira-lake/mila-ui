//go:build !js

package galleryfont

import (
	"embed"
	"fmt"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed assets/*.ttf
var files embed.FS

var registerOnce sync.Once
var registerErr error

// Register loads the complete app-private desktop font families before layout.
// No fonts are installed into the operating system. A failure leaves selection
// of the platform font to the caller; registered faces are not rolled back.
func Register() error {
	registerOnce.Do(func() {
		for _, face := range []struct{ file, family string }{
			{"geist.ttf", "Mila UI Geist"},
			{"geist-italic.ttf", "Mila UI Geist"},
			{"noto-sc.ttf", "Mila UI Noto Sans SC"},
		} {
			data, err := files.ReadFile("assets/" + face.file)
			if err == nil {
				err = ui.RegisterFont(data, face.family)
			}
			if err != nil {
				registerErr = fmt.Errorf("register gallery font %s: %w", face.file, err)
				return
			}
		}
	})
	return registerErr
}
