package codeblock_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCodeBlockFindBarAnchorsTopRightWithoutCoveringLeadingCode(t *testing.T) {
	source := strings.Repeat("const value = 42;\n", 12)
	var state codeblock.State
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&state, source, codeblock.Options{
			Title:    prop.Str("sample.ts"),
			Language: prop.Str("typescript"),
			Height:   240,
			Controls: true,
		})
	}, testkit.WithSize(720, 360))
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Find in code"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	panel, ok := findBarPanel(tt.Tester)
	if !ok {
		t.Fatal("missing Find toolbar")
	}
	code, ok := tt.AccessByRole(ui.RoleTextField, "sample.ts")
	if !ok {
		t.Fatal("missing code viewport")
	}
	if panel.Bounds.Y+panel.Bounds.H > code.Bounds.Y+0.5 {
		t.Fatalf("expected docked Find panel above code viewport %+v, got bounds %+v", code.Bounds, panel.Bounds)
	}
	if panel.Bounds.X < 0 || panel.Bounds.X+panel.Bounds.W > 720 {
		t.Fatalf("expected Find panel inside host width, got bounds %+v", panel.Bounds)
	}
}

func TestCodeBlockFindBarRTLAndNarrowHostStayInsideWithEndGutter(t *testing.T) {
	source := strings.Repeat("const value = 42;\n", 12)
	cases := []struct {
		name string
		dir  ui.Direction
		winW float32
	}{
		{"RTL-wide", ui.RightToLeft, 720},
		{"RTL-narrow", ui.RightToLeft, 280},
		{"LTR-narrow", ui.LeftToRight, 280},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state codeblock.State
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(0, 16)).Children(func() {
					codeblock.CodeBlock(&state, source, codeblock.Options{
						Title:    prop.Str("sample.ts"),
						Language: prop.Str("typescript"),
						Height:   240,
						Controls: true,
					})
				})
			}, testkit.WithSize(tc.winW, 360))
			tt.SetLocale("en")
			tt.SetDirection(tc.dir)
			tt.Frame()
			if err := tt.Click("Find in code"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			panel, ok := findBarPanel(tt.Tester)
			if !ok {
				t.Fatal("missing Find toolbar")
			}
			code, ok := tt.AccessByRole(ui.RoleTextField, "sample.ts")
			if !ok {
				t.Fatal("missing code viewport")
			}
			hostLeft := float32(16)
			hostRight := tc.winW - 16
			if panel.Bounds.X < hostLeft || panel.Bounds.X+panel.Bounds.W > hostRight {
				t.Fatalf("%s: Find panel escaped host [%.1f, %.1f]: bounds=%+v", tc.name, hostLeft, hostRight, panel.Bounds)
			}
			if panel.Bounds.Y+panel.Bounds.H > code.Bounds.Y+0.5 {
				t.Fatalf("%s: docked Find panel %+v overlapped code viewport %+v", tc.name, panel.Bounds, code.Bounds)
			}
			if closeBtn, ok := tt.AccessByRole(ui.RoleButton, "Close find"); !ok ||
				closeBtn.Bounds.X < hostLeft || closeBtn.Bounds.X+closeBtn.Bounds.W > hostRight {
				t.Fatalf("%s: Close find button escaped host [%.1f, %.1f]: %+v", tc.name, hostLeft, hostRight, closeBtn)
			}
		})
	}
}

func TestCodeBlockChainedRTLHostKeepsFindBarInsideWithEndGutter(t *testing.T) {
	source := strings.Repeat("const value = 42;\n", 12)
	var state codeblock.State
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(0, 16)).Children(func() {
			codeblock.CodeBlock(&state, source, codeblock.Options{
				Title:    prop.Str("sample.ts"),
				Language: prop.Str("typescript"),
				Height:   240,
				Controls: true,
			}).Direction(ui.RightToLeft)
		})
	}, testkit.WithSize(720, 360))
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Find in code"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	panel, ok := findBarPanel(tt.Tester)
	if !ok {
		t.Fatal("missing Find toolbar")
	}
	code, ok := tt.AccessByRole(ui.RoleTextField, "sample.ts")
	if !ok {
		t.Fatal("missing code viewport")
	}
	hostLeft := float32(16)
	hostRight := float32(720 - 16)
	if panel.Bounds.X < hostLeft || panel.Bounds.X+panel.Bounds.W > hostRight {
		t.Fatalf("chained RTL host Find panel escaped [%v, %v]: %+v", hostLeft, hostRight, panel.Bounds)
	}
	if panel.Bounds.Y+panel.Bounds.H > code.Bounds.Y+0.5 {
		t.Fatalf("chained RTL host Find panel %+v overlapped code viewport %+v", panel.Bounds, code.Bounds)
	}
	query, okQ := tt.AccessByRole(ui.RoleTextField, "Find text")
	closeBtn, okC := tt.AccessByRole(ui.RoleButton, "Close find")
	if !okQ || !okC || closeBtn.Bounds.X >= query.Bounds.X {
		t.Fatalf("chained RTL host did not mirror docked find bar: query=%+v close=%+v", query.Bounds, closeBtn.Bounds)
	}
}
