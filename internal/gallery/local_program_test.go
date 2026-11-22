package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestGalleryCopiesLocalPrograms(t *testing.T) {
	for _, tc := range []struct{ code, source string }{
		{"Select-02", searchableSelectProgram},
		{"CodeEditor-08", codeCompletionsProgram},
	} {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(tc.code+"/"+locale, func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/" + tc.code)
				tt := ui.NewTester(s.View, 1440, 900)
				tt.SetLocale(locale)
				title := galleryText(locale, "localProgramTitle")
				jump := galleryText(locale, "browserContents01", map[string]any{"section": title})
				mustClick(t, tt, jump)
				tt.Frame()
				copyLabel := galleryText(locale, "codeAction", map[string]any{
					"action": galleryText(locale, "documentCodeCopy"), "example": title,
				})
				mustClick(t, tt, copyLabel)
				if tt.Clipboard() != tc.source {
					t.Fatal("clipboard did not contain the complete program")
				}
			})
		}
	}
}
