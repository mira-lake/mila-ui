package catalogref

import (
	"slices"
	"testing"
)

func TestFamilyPackageIndexResolution(t *testing.T) {
	idx := NewFamilyPackageIndex()
	idx.AddPackage("ui/button", "button")
	idx.AddControl("ui/button", "button", "Button")
	idx.AddControl("ui/button", "button", "ToggleGroup")

	idx.AddPackage("ui/holdbutton", "holdbutton")
	idx.AddControl("ui/holdbutton", "holdbutton", "Button")

	idx.AddPackage("ui/markdown", "markdown")
	idx.AddControl("ui/markdown", "markdown", "Reader")

	idx.AddPackage("x/changespanel", "changespanel")
	idx.AddControl("x/changespanel", "changespanel", "Panel")

	idx.AddPackage("x/filepanel", "filepanel")
	idx.AddControl("x/filepanel", "filepanel", "Panel")

	for _, tc := range []struct {
		family string
		want   string
		cands  []string
	}{
		{"Button", "ui/button", []string{"ui/button"}},
		{"HoldButton", "ui/holdbutton", []string{"ui/holdbutton"}},
		{"ToggleGroup", "ui/button", []string{"ui/button"}},
		{"MarkdownReader", "ui/markdown", []string{"ui/markdown"}},
		{"ChangesPanel", "x/changespanel", []string{"x/changespanel"}},
		{"Panel", "", []string{"x/changespanel", "x/filepanel"}},
		{"Options", "", nil},
		{"NewState", "", nil},
	} {
		got, cands := idx.Resolve(tc.family)
		if got != tc.want || !slices.Equal(cands, tc.cands) {
			t.Errorf("Resolve(%q) = (%q, %v), want (%q, %v)", tc.family, got, cands, tc.want, tc.cands)
		}
	}
}
