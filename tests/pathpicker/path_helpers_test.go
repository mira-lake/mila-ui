package pathpicker_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestPathHelpersPOSIXAndWindows(t *testing.T) {
	t.Run("POSIX", func(t *testing.T) {
		if got := pathpicker.NormalizePath("~/workspaces/app/../web/", pathpicker.PathStylePOSIX); got != "~/workspaces/web" {
			t.Fatalf("NormalizePath POSIX = %q, want %q", got, "~/workspaces/web")
		}
		if !pathpicker.IsRootPath("~", pathpicker.PathStylePOSIX) || !pathpicker.IsRootPath("/", pathpicker.PathStylePOSIX) {
			t.Fatal("expected ~ and / to be POSIX roots")
		}
		if pathpicker.IsRootPath("~/workspaces", pathpicker.PathStylePOSIX) {
			t.Fatal("expected ~/workspaces not to be a POSIX root")
		}
		parent, ok := pathpicker.ParentPath("~/workspaces/web", pathpicker.PathStylePOSIX)
		if !ok || parent != "~/workspaces" {
			t.Fatalf("ParentPath POSIX = (%q, %v), want (%q, true)", parent, ok, "~/workspaces")
		}
		if got := pathpicker.BaseName("~/workspaces/web", pathpicker.PathStylePOSIX); got != "web" {
			t.Fatalf("BaseName POSIX = %q, want %q", got, "web")
		}
		if got := pathpicker.JoinPath("~/workspaces", "demo", pathpicker.PathStylePOSIX); got != "~/workspaces/demo" {
			t.Fatalf("JoinPath POSIX = %q, want %q", got, "~/workspaces/demo")
		}
	})

	t.Run("Windows", func(t *testing.T) {
		if got := pathpicker.NormalizePath(`c:/workspaces/app/../web/`, pathpicker.PathStyleWindows); got != `C:\workspaces\web` {
			t.Fatalf("NormalizePath Windows = %q, want %q", got, `C:\workspaces\web`)
		}
		if !pathpicker.IsRootPath(`C:\`, pathpicker.PathStyleWindows) {
			t.Fatal(`expected C:\ to be a Windows root`)
		}
		if pathpicker.IsRootPath(`C:\workspaces`, pathpicker.PathStyleWindows) {
			t.Fatal(`expected C:\workspaces not to be a Windows root`)
		}
		parent, ok := pathpicker.ParentPath(`C:\workspaces\web`, pathpicker.PathStyleWindows)
		if !ok || parent != `C:\workspaces` {
			t.Fatalf("ParentPath Windows = (%q, %v), want (%q, true)", parent, ok, `C:\workspaces`)
		}
		if got := pathpicker.BaseName(`C:\workspaces\web`, pathpicker.PathStyleWindows); got != "web" {
			t.Fatalf("BaseName Windows = %q, want %q", got, "web")
		}
		if got := pathpicker.JoinPath(`C:\workspaces`, "demo", pathpicker.PathStyleWindows); got != `C:\workspaces\demo` {
			t.Fatalf("JoinPath Windows = %q, want %q", got, `C:\workspaces\demo`)
		}
	})
}

func TestJoinPathWithMixedHints(t *testing.T) {
	for _, root := range []string{"/work", "~/work", "//server/share"} {
		want := pathpicker.NormalizePath(root, pathpicker.PathStylePOSIX) + `/reports\Q4`
		if got := pathpicker.JoinPath(root, `reports\Q4`, pathpicker.PathStyleAuto); got != want {
			t.Errorf("JoinPath=%q want %q", got, want)
		}
	}
	if got := pathpicker.JoinPath("~", `reports\Q4`, pathpicker.PathStyleAuto); got != `~\reports\Q4` {
		t.Errorf("neutral home=%q", got)
	}
}
