package codeblock_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
)

func TestCodeBlockFindBarAnchorsTopRightWithoutCoveringLeadingCode(t *testing.T) {
	source := strings.Repeat("const value = 42;\n", 12)
	var state codeblock.State
	tt := ui.NewTester(func(c *ui.Context) {
		codeblock.CodeBlock(c, &state, source, codeblock.Options{
			Title:    "sample.ts",
			Language: "typescript",
			Height:   240,
			Controls: true,
		})
	}, 720, 360)
	tt.SetLocale("en")
	if err := tt.Click("Find in code"); err != nil {
		t.Fatal(err)
	}
	panel, ok := tt.AccessByRole(ui.RoleToolbar, "Find")
	if !ok {
		t.Fatal("missing Find toolbar")
	}
	if panel.Bounds.X < 300 {
		t.Fatalf("expected Find panel anchored top-right, got bounds %+v", panel.Bounds)
	}
	if panel.Bounds.X+panel.Bounds.W > 712 {
		t.Fatalf("expected Find panel clear of right scrollbar edge, got bounds %+v", panel.Bounds)
	}
	if panel.Bounds.W > 362 {
		t.Fatalf("expected Find panel capped near 360 DIP, got width %v", panel.Bounds.W)
	}
}
