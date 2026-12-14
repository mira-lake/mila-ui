package codeblock_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCodeAppearanceUsesCompositedCustomBackground(t *testing.T) {
	for _, tc := range []struct {
		parentDark bool
		background string
		wantDark   bool
	}{
		{false, "#00000001", false},
		{false, "#0000007f", false},
		{false, "#000000cc", true},
		{false, "#000000fe", true},
		{false, "#000000ff", true},
		{true, "#ffffff01", true},
		{true, "#ffffff40", true},
		{true, "#ffffff7f", false},
		{true, "#fffffffe", false},
		{true, "#ffffffff", false},
	} {
		t.Run(fmt.Sprintf("%t/%s", tc.parentDark, tc.background), func(t *testing.T) {
			var appearance codeblock.AppearanceState
			parent := theme.Theme(tc.parentDark)
			custom := &editor.Theme{Background: s.Hex(tc.background)}
			face, syntax := resolveFace(&appearance, parent, codeblock.CodeStyleMila, codeblock.CodeColorAuto, custom)
			if face.Dark != tc.wantDark || face.Background != custom.Background || syntax != custom || parent.Dark != tc.parentDark {
				t.Fatal("custom background resolved the wrong chrome mode or changed the supplied theme")
			}
		})
	}
}

func TestCodeBlockTranslucentThemeFindControls(t *testing.T) {
	for _, parentDark := range []bool{false, true} {
		t.Run(fmt.Sprint(parentDark), func(t *testing.T) {
			var state codeblock.State
			mode := theme.AppearanceLight
			if parentDark {
				mode = theme.AppearanceDark
			}
			custom := codeblock.CodeTheme(theme.Theme(!parentDark))
			custom.Background = custom.Background.Alpha(.8)
			tt := testkit.New(t, func() {
				codeblock.CodeBlock(&state, "let value = 42;", codeblock.Options{
					Title: prop.Str("custom.ts"), Controls: true, Language: prop.Str("typescript"), Theme: custom,
				})
			}, testkit.WithSize(480, 300), testkit.WithMode(mode))
			if state.ResolvedTheme().Dark != !parentDark {
				t.Fatal("translucent code theme left controls in the parent mode")
			}
			if err := tt.Click("查找代码"); err != nil {
				t.Fatal(err)
			}
			tt.Type("value")
			if count, _ := state.Editor().FindMatches(); count != 1 {
				t.Fatal("translucent local theme broke native find")
			}
			saveCodeBlockRender(t, tt.Tester, fmt.Sprintf("translucent-find-parent-dark-%t", parentDark))
		})
	}
}
