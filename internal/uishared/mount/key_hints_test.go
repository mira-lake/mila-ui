package mount

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMountKeyHintsRendersStaticAndReactiveHints(t *testing.T) {
	ui.TakeTurn(t)
	caption := ui.NewSignal("Navigate")
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		MountKeyHints(ui.Current(), []KeyHint{
			{Keys: []string{"↑", "↓"}, CaptionText: caption.Get},
			{Keys: []string{"↵"}, Caption: "Select"},
		})
	}, 360, 60)
	defer tt.Close()

	tt.Frame()
	if !tt.HasText("↑") || !tt.HasText("↓") || !tt.HasText("Navigate") || !tt.HasText("Select") {
		t.Fatalf("unexpected hint texts: %q", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "↑ ↓ Navigate"); !ok {
		t.Fatalf("expected accessible group label for reactive hint")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "↵ Select"); !ok {
		t.Fatalf("expected accessible group label for static hint")
	}

	caption.Set("Browse")
	tt.Frame()
	if !tt.HasText("Browse") {
		t.Fatalf("reactive caption did not update: %q", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "↑ ↓ Browse"); !ok {
		t.Fatalf("expected updated accessible group label")
	}
}
