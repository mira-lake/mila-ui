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

func TestCodeBlockFindBarRTLAndNarrowHostStayInsideWithEndGutter(t *testing.T) {
	source := strings.Repeat("const value = 42;\n", 12)
	cases := []struct {
		name string
		dir  ui.Direction
		winW int
	}{
		{"RTL-wide", ui.RightToLeft, 720},
		{"RTL-narrow", ui.RightToLeft, 280},
		{"LTR-narrow", ui.LeftToRight, 280},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state codeblock.State
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(0, 16).Children(func() {
					codeblock.CodeBlock(c, &state, source, codeblock.Options{
						Title:    "sample.ts",
						Language: "typescript",
						Height:   240,
						Controls: true,
					})
				})
			}, tc.winW, 360)
			tt.SetLocale("en")
			tt.SetDirection(tc.dir)
			tt.Frame()
			if err := tt.Click("Find in code"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			panel, ok := tt.AccessByRole(ui.RoleToolbar, "Find")
			if !ok {
				t.Fatal("missing Find toolbar")
			}
			hostLeft := float32(16)
			hostRight := float32(tc.winW - 16)
			if panel.Bounds.X < hostLeft || panel.Bounds.X+panel.Bounds.W > hostRight {
				t.Fatalf("%s: Find panel escaped host [%.1f, %.1f]: bounds=%+v", tc.name, hostLeft, hostRight, panel.Bounds)
			}
			// Native code panes always render LTR with the vertical scrollbar on the
			// trailing right edge; verify the panel clears that scrollbar gutter and
			// remains clear of the leading edge in wide hosts.
			rightGutter := hostRight - (panel.Bounds.X + panel.Bounds.W)
			if rightGutter < 12 {
				t.Fatalf("%s: scrollbar-side gutter too small: %.1f (bounds=%+v)", tc.name, rightGutter, panel.Bounds)
			}
			if tc.winW >= 700 && panel.Bounds.X < hostLeft+300 {
				t.Fatalf("%s: wide Find panel covered leading code lines: bounds=%+v", tc.name, panel.Bounds)
			}
		})
	}
}

func TestCodeBlockChainedRTLHostKeepsFindBarInsideWithEndGutter(t *testing.T) {
	source := strings.Repeat("const value = 42;\n", 12)
	var state codeblock.State
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(0, 16).Children(func() {
			codeblock.CodeBlock(c, &state, source, codeblock.Options{
				Title:    "sample.ts",
				Language: "typescript",
				Height:   240,
				Controls: true,
			}).Direction(ui.RightToLeft)
		})
	}, 720, 360)
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Find in code"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	panel, ok := tt.AccessByRole(ui.RoleToolbar, "Find")
	if !ok {
		t.Fatal("missing Find toolbar")
	}
	hostLeft := float32(16)
	hostRight := float32(720 - 16)
	if panel.Bounds.X < hostLeft || panel.Bounds.X+panel.Bounds.W > hostRight {
		t.Fatalf("chained RTL host Find panel escaped [%v, %v]: %+v", hostLeft, hostRight, panel.Bounds)
	}
	if rightGutter := hostRight - (panel.Bounds.X + panel.Bounds.W); rightGutter < 12 {
		t.Fatalf("chained RTL host Find panel overlapped scrollbar gutter: %.1f (bounds=%+v)", rightGutter, panel.Bounds)
	}
}
