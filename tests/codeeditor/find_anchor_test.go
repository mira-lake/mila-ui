package codeeditor_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCodeEditorFindReplaceAnchorsTopRight(t *testing.T) {
	source := strings.Repeat("let count = 1;\n", 14)
	state := editor.State{Buffer: editor.NewBuffer(source)}
	tt := testkit.New(t, func() {
		codeeditor.CodeEditor(&state, codeeditor.Options{
			Title:    prop.Str("editor.ts"),
			Controls: true,
			Height:   360,
		})
	}, testkit.WithSize(720, 520))
	tt.SetLocale("en")
	if err := tt.Click("Find and replace"); err != nil {
		t.Fatal(err)
	}
	panel, ok := tt.AccessByRole(ui.RoleGroup, "Find")
	if !ok {
		t.Fatal("missing Find toolbar")
	}
	if panel.Bounds.X < 300 {
		t.Fatalf("expected Find/Replace panel anchored top-right, got bounds %+v", panel.Bounds)
	}
	if panel.Bounds.X+panel.Bounds.W > 712 {
		t.Fatalf("expected Find/Replace panel clear of right scrollbar edge, got bounds %+v", panel.Bounds)
	}
}

func TestCodeEditorFindReplaceRTLAndNarrowHostStayInsideWithEndGutter(t *testing.T) {
	source := strings.Repeat("let count = 1;\n", 14)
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
			state := editor.State{Buffer: editor.NewBuffer(source)}
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(0, 16)).Children(func() {
					codeeditor.CodeEditor(&state, codeeditor.Options{
						Title:    prop.Str("editor.ts"),
						Controls: true,
						Height:   360,
					})
				})
			}, testkit.WithSize(tc.winW, 520))
			tt.SetLocale("en")
			tt.SetDirection(tc.dir)
			tt.Frame()
			if err := tt.Click("Find and replace"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			panel, ok := tt.AccessByRole(ui.RoleGroup, "Find")
			if !ok {
				t.Fatal("missing Find toolbar")
			}
			hostLeft := float32(16)
			hostRight := float32(tc.winW - 16)
			if panel.Bounds.X < hostLeft || panel.Bounds.X+panel.Bounds.W > hostRight {
				t.Fatalf("%s: Find/Replace panel escaped host [%.1f, %.1f]: bounds=%+v", tc.name, hostLeft, hostRight, panel.Bounds)
			}
			// Native code panes always render LTR with the vertical scrollbar on the
			// trailing right edge; verify the panel clears that scrollbar gutter and
			// remains clear of the leading edge in wide hosts.
			rightGutter := hostRight - (panel.Bounds.X + panel.Bounds.W)
			if rightGutter < 12 {
				t.Fatalf("%s: scrollbar-side gutter too small: %.1f (bounds=%+v)", tc.name, rightGutter, panel.Bounds)
			}
			if tc.winW >= 700 && panel.Bounds.X < hostLeft+300 {
				t.Fatalf("%s: wide Find/Replace panel covered leading code lines: bounds=%+v", tc.name, panel.Bounds)
			}
		})
	}
}

func TestCodeEditorChainedRTLFlipsFindBarToLogicalEnd(t *testing.T) {
	source := strings.Repeat("let count = 1;\n", 14)
	state := editor.State{Buffer: editor.NewBuffer(source)}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(0, 16)).Children(func() {
			codeeditor.CodeEditor(&state, codeeditor.Options{
				Title:    prop.Str("editor.ts"),
				Controls: true,
				Height:   360,
			}).Direction(ui.RightToLeft)
		})
	}, testkit.WithSize(720, 520))
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Find in code"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	panel, ok := tt.AccessByRole(ui.RoleGroup, "Find")
	if !ok {
		t.Fatal("missing Find toolbar")
	}
	hostLeft := float32(16)
	hostRight := float32(720 - 16)
	if panel.Bounds.X < hostLeft || panel.Bounds.X+panel.Bounds.W > hostRight {
		t.Fatalf("chained RTL Find panel escaped host: %+v", panel.Bounds)
	}
	if leftGutter := panel.Bounds.X - hostLeft; leftGutter < 12 {
		t.Fatalf("chained RTL Find panel missing logical-end gutter: %.1f (bounds=%+v)", leftGutter, panel.Bounds)
	}
	if panel.Bounds.X+panel.Bounds.W > hostRight-200 {
		t.Fatalf("chained RTL Find panel stayed on right instead of flipping to logical end: %+v", panel.Bounds)
	}
}
