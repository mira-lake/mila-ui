package gallery

import (
	"strings"
	"testing"
)

func TestComposerFormsUseCompiledCanonicalCode(t *testing.T) {
	s := New()
	defer s.Close()
	cases := []struct {
		code    string
		section func() documentDetail
	}{
		{"Composer-01", s.composerSections},
		{"Composer-02", s.composerCompletionSections},
		{"Composer-03", s.composerAttachmentsSections},
		{"Composer-04", s.composerToolbarSections},
		{"Composer-05", s.composerUtilityRailDetail},
		{"Composer-06", s.composerOrchestrationDetail},
		{"Composer-07", s.composerConversationSections},
		{"Composer-08", s.composerSettingsSections},
		{"Composer-09", s.composerVerbatimSections},
	}
	for _, tc := range cases {
		want := compiledExample(tc.code)
		if !strings.Contains(want, "composer.Composer(") {
			t.Fatalf("%s compiled example missing composer.Composer(", tc.code)
		}
		for _, lang := range []string{"zh-Hans", "en"} {
			s.locale = lang
			detail := tc.section()
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s (%s): expected static compiled example, dynamic=%v", tc.code, lang, detail.BuildCode != nil)
			}
		}
	}
	// Toggling Composer-01 settings keeps static compiled Code invariant while mutating live demo state.
	s.Composers.Form.StatusKey.Set("streaming")
	s.Composers.Form.DraftBoxEnabled.Set(false)
	if detail := s.composerSections(); detail.BuildCode != nil || detail.resolveCode() != compiledExample("Composer-01") {
		t.Fatal("Composer-01 compiled code changed after toggling settings")
	}
}
