package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestNativeExampleDetailModuleRoundTrips(t *testing.T) {
	ids := append(append(append([]string{}, codeEditorIDs...), codeBlockIDs...), fileTreeIDs...)
	ids = append(ids, diffViewerIDs...)
	ids = append(ids, markdownReaderIDs...)
	ids = append(ids, textDiffIDs...)
	ids = append(ids, inlineEditIDs...)
	ids = append(ids, annotationIDs...)
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + id)
			tt := ui.NewTester(s.View, 1440, 1000)
			entry, _ := LookupCatalogID(id)
			for range 2 {
				moduleLabel := navigationText("zh-Hans", entry.NavigationModule)
				if err := tt.Click(moduleLabel); err != nil {
					// Deep variants inside a large module may have been revealed below the
					// module header; scroll back to the top of the sidebar before clicking it.
					s.NavScroll.Y = 0
					tt.Frame()
					if err := tt.Click(moduleLabel); err != nil {
						t.Fatal(err)
					}
				}
				if s.Mode != "module" {
					t.Fatal("module row did not navigate")
				}
				s.activeContentsState().Pending = id
				tt.Frame()
				if !tt.HasText(displayName("zh-Hans", entry)) {
					t.Fatal("module lost its form")
				}
				if i := markdownReaderIndex(id); i >= 0 && s.MarkdownReaders.Forms[i] == s.MarkdownReaders.Modules[i] {
					t.Fatal("markdown owners are shared")
				}
				if i := diffViewerIndex(id); i >= 0 && s.DiffViewers.Forms[i] == s.DiffViewers.Modules[i] {
					t.Fatal("diff owners are shared")
				}
				if i := inlineEditIndex(id); i >= 0 && s.InlineEdits.Forms[i] == s.InlineEdits.Modules[i] {
					t.Fatal("inline edit owners are shared")
				}
				if i := annotationIndex(id); i >= 0 && s.Annotations.Forms[i] == s.Annotations.Modules[i] {
					t.Fatal("annotation owners are shared")
				}
				if i := textDiffIndex(id); i >= 0 && s.TextDiffs.Forms[i] == s.TextDiffs.Modules[i] {
					t.Fatal("text diff owners are shared")
				}
				if i := codeEditorIndex(id); i >= 0 && s.CodeEditors.Forms[i] == s.CodeEditors.Modules[i] {
					t.Fatal("editor owners are shared")
				}
				if i := codeBlockIndex(id); i >= 0 && s.CodeBlocks.Forms[i].reader(i) == s.CodeBlocks.Modules[i].reader(i) {
					t.Fatal("native reader owners are shared")
				}
				if i := fileTreeIndex(id); i >= 0 && s.FileTrees.Forms[i] == s.FileTrees.Modules[i] {
					t.Fatal("native tree owners are shared")
				}
				s.RestoreBrowserLocation("#components/" + id)
				tt.Frame()
				if s.Mode != "" || !tt.HasText(entry.Code) {
					t.Fatal("could not return to detail")
				}
			}
		})
	}
}

func TestNativeModuleOwnersAreLazyAndSeparate(t *testing.T) {
	for _, family := range []string{"code-editor", "code-display", "file-tree", "diff-viewer", "markdown-reader"} {
		t.Run(family, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/module/" + family)
			ui.NewTester(s.View, 1440, 1000)
			for i, d := range s.MarkdownReaders.Modules {
				if s.MarkdownReaders.Forms[i] != nil || s.MarkdownReaders.Previews[i] != nil {
					t.Fatal("module constructed unrelated markdown owners")
				}
				if d != nil && d != s.MarkdownReaders.module(i) {
					t.Fatal("module replaced markdown state")
				}
			}
			for i, d := range s.DiffViewers.Modules {
				if s.DiffViewers.Forms[i] != nil || s.DiffViewers.Previews[i] != nil {
					t.Fatal("module constructed unrelated diff owners")
				}
				if d != nil && d != s.DiffViewers.module(i) {
					t.Fatal("diff module replaced state")
				}
			}
			for i, d := range s.CodeEditors.Modules {
				if s.CodeEditors.Forms[i] != nil || s.CodeEditors.Previews[i] != nil {
					t.Fatal("module constructed unrelated editor owners")
				}
				if d != nil && d != s.CodeEditors.module(i) {
					t.Fatal("module replaced its retained editor")
				}
			}
			for i, d := range s.CodeBlocks.Modules {
				if s.CodeBlocks.Forms[i] != nil || s.CodeBlocks.Previews[i] != nil {
					t.Fatal("module constructed unrelated reader owners")
				}
				if d != nil && d != s.CodeBlocks.module(i) {
					t.Fatal("module replaced its retained reader")
				}
			}
			for i, d := range s.FileTrees.Modules {
				if s.FileTrees.Forms[i] != nil || s.FileTrees.Previews[i] != nil {
					t.Fatal("module constructed unrelated tree owners")
				}
				if d != nil && d != s.FileTrees.module(i) {
					t.Fatal("module replaced its retained tree")
				}
			}
		})
	}
}

func TestAllModulesDetailRoundTrips(t *testing.T) {
	for _, entry := range Catalog() {
		if entry.Legacy || entry.NavigationGroup == "" || entry.NavigationModule == "" {
			continue
		}
		modKey := browserModuleKey(entry.NavigationGroup, entry.NavigationModule)
		slug := browserModuleSlug(modKey)
		func() {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + entry.Code)
			if entry.Code == "DatePicker-01" {
				s.Calendars.Forms[3].Field.Open = true
			}
			tt := ui.NewTester(s.View, 1440, 1000)
			s.RestoreBrowserLocation("#components/module/" + slug)
			tt.Frame()
			s.RestoreBrowserLocation("#components/" + entry.Code)
			tt.Frame()
		}()
	}
}
