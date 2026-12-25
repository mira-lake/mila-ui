package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestButtonDetailsLabelAndDisabledState(t *testing.T) {
	for _, tc := range []struct{ locale, label string }{{"en", "Details"}, {"zh-Hans", "详情"}} {
		t.Run(tc.locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Button-09")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale(tc.locale)
			mustClick(t, tt, tc.label)
			s.buttonExample("button-motion-toggle").Disabled.Set(true)
			tt.Frame()
			button := validationTarget(t, tt, ui.RoleToggleButton, tc.label)
			tt.ClickAt(button.Bounds.Center())
			if !button.Disabled || !button.Checked || !tt.Checked(tc.label) || !tt.HasExactText(galleryText(tc.locale, "catalog_button_motion_summary")) {
				t.Fatalf("disabled details must stay expanded: %+v", button)
			}
		})
	}
}
