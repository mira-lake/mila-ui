package codeblock_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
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
			custom := &editor.Theme{Background: ui.Hex(tc.background)}
			face, syntax := appearance.Resolve(parent, codeblock.CodeStyleMila, codeblock.CodeColorAuto, custom)
			if face.Dark != tc.wantDark || face.Background != custom.Background || syntax != custom || parent.Dark != tc.parentDark {
				t.Fatal("custom background resolved the wrong chrome mode or changed the supplied theme")
			}
		})
	}
}

func TestCodeBlockTranslucentThemeFindControls(t *testing.T) {
	for _, parentDark := range []bool{false, true} {
		t.Run(fmt.Sprint(parentDark), func(t *testing.T) {
			var state codeblock.CodeBlockState
			parent := theme.Theme(parentDark)
			custom := codeblock.CodeTheme(theme.Theme(!parentDark))
			custom.Background = custom.Background.Alpha(.8)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(parent)
				codeblock.CodeBlock(c, &state, "let value = 42;", codeblock.CodeBlockOptions{
					Title: "custom.ts", Controls: true, Language: "typescript", Theme: custom,
				})
			}, 480, 300)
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
			saveCodeBlockRender(t, tt, fmt.Sprintf("translucent-find-parent-dark-%t", parentDark))
		})
	}
}
