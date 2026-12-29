package composer

import (
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
)

func TestReferenceTooltipMetadata(t *testing.T) {
	for _, tc := range []struct {
		ref  composercore.TrackedRef
		want string
	}{
		{composercore.TrackedRef{
			Trigger: composercore.TriggerMention, Token: "@dir/", FullToken: "@src/dir/",
			Label: "dir", Variant: "local",
			Meta: map[string]string{"z": " last ", "path": " src/dir\\ ", "a": " first ", "empty": " "},
		}, "src/dir/ · local"},
		{composercore.TrackedRef{
			Trigger: composercore.TriggerMention, Token: "@doc", FullToken: "@src/doc(v2)", Variant: "v2",
			Meta: map[string]string{"path": "src/doc"},
		}, "src/doc(v2)"},
		{composercore.TrackedRef{
			Trigger: composercore.TriggerMention, Token: "@doc", Label: "doc", Subtitle: "note", Variant: "draft",
			FullToken: "@doc", Meta: map[string]string{"path": " doc ", "author": " team "},
		}, "doc · note · draft"},
		{composercore.TrackedRef{Token: "raw", Meta: map[string]string{"empty": " "}}, "raw"},
	} {
		if got := formatReferenceTooltip(tc.ref); got != tc.want {
			t.Errorf("tooltip for %q = %q, want %q", tc.ref.Token, got, tc.want)
		}
	}
}
