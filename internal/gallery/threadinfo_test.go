package gallery

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func threadInfoTester(d *threadInfoModel, width int, dark bool, language string) *ui.Tester {
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(dark))
		ui.Column(c).Fill().Padding(8).Children(func() { renderThreadInfo(c, d, 1480) })
	}, width, 1500)
	tt.SetLocale(language)
	return tt
}

func TestThreadInfoNativeComposition(t *testing.T) {
	for _, language := range []string{"zh-Hans", "en"} {
		for _, dark := range []bool{true, false} {
			for _, width := range []int{300, 380, 480} {
				t.Run(fmt.Sprintf("%s-%d-dark-%v", language, width, dark), func(t *testing.T) {
					d := threadInfoModel{}
					tt := threadInfoTester(&d, width, dark, language)
					label := func(key string) string { return threadInfoText(language, key) }
					for _, key := range []string{"Project", "Children", "Commits", "FilesChanged", "Storage"} {
						if key == "FilesChanged" {
							continue
						}
						if _, ok := tt.Access(label(key)); !ok {
							t.Fatalf("missing %s", key)
						}
					}
					if added, deleted := threadInfoFileTotals(threadInfoCommittedFiles); added != 318 || deleted != 74 {
						t.Fatal("incoherent committed totals")
					}
					if threadInfoStorageCount(d.Storage.Nodes) != 7 {
						t.Fatal("storage count does not match files")
					}
					saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), fmt.Sprintf("info-%s-%d-dark-%v.png", language, width, dark))
					mustClick(t, tt, label("CopyDirectory"))
					if tt.Clipboard() != "/workspace/atlas/worktrees/review-markers" {
						t.Fatal("path copy lost original value")
					}
					mustClick(t, tt, label("Children"))
					tt.Advance(time.Second)
					if *d.Open["children"] || !*d.Open["commits"] || !*d.Open["storage"] {
						t.Fatal("fold crossed section state")
					}
					mustClick(t, tt, label("Children"))
					tt.Advance(time.Second)
					tt.ClickAt(0, 0)
					tt.Advance(time.Second)
					d.Extras = true
					tt.Frame()
					if _, ok := tt.Access(label("Forks")); !ok {
						t.Fatal("conditional fork section missing")
					}
					if _, ok := tt.Access(label("Uncommitted")); !ok {
						t.Fatal("conditional uncommitted section missing")
					}
					saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), fmt.Sprintf("info-related-%s-%d-dark-%v.png", language, width, dark))
				})
			}
		}
	}
}

func TestThreadInfoParentSearchAndListRetention(t *testing.T) {
	d := threadInfoModel{}
	tt := threadInfoTester(&d, 420, true, "en")
	parent, ok := tt.AccessByRole(ui.RoleComboBox, "Parent")
	if !ok {
		t.Fatal("missing parent picker")
	}
	tt.ClickAt(parent.Bounds.X+parent.Bounds.W/2, parent.Bounds.Y+parent.Bounds.H/2)
	tt.Type("Improve")
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if d.Parent != "review" {
		t.Fatalf("parent not confirmed: %q", d.Parent)
	}
	if _, ok := tt.Access("Notify parent"); !ok {
		t.Fatal("parent notifications did not appear")
	}
	if d.Expanded["commits"] || d.Expanded["files"] {
		t.Fatal("list windows unexpectedly expanded")
	}
	// The two independent lists each reveal two records, not one shared window.
	more, ok := tt.AccessByRole(ui.RoleButton, "2 more")
	if !ok {
		t.Fatal("missing commit disclosure")
	}
	tt.ClickAt(more.Bounds.X+10, more.Bounds.Y+more.Bounds.H/2)
	saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), "parent-more.png")
	if !d.Expanded["commits"] || d.Expanded["files"] {
		t.Fatalf("commit disclosure changed the file window: %v at %v", d.Expanded, more.Bounds)
	}
	mustClick(t, tt, "Commits")
	tt.Advance(time.Second)
	mustClick(t, tt, "Commits")
	tt.Advance(time.Second)
	if !d.Expanded["commits"] {
		t.Fatal("folding discarded the list window")
	}
	mustClick(t, tt, "Search artifacts")
	d.Storage.Query = "keyboard"
	tt.Frame()
	if !tt.HasText("keyboard-checklist.md") || d.Storage.Nodes[0].Expanded {
		t.Fatal("search failed or overwrote tree expansion")
	}
	mustClick(t, tt, "Close artifact search")
	if d.Storage.Query != "" || d.Storage.Nodes[0].Expanded {
		t.Fatal("closing search lost original tree state")
	}
}

func TestThreadInfoGalleryOwnersAndRoute(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	entry, ok := LookupCatalogCode("ThreadInfo-01")
	if !ok || catalogText("en", entry, "purpose") != threadInfoText("en", "Purpose") {
		t.Fatal("Thread Info catalog purpose did not localize")
	}
	s.RestoreBrowserLocation("#components/ThreadInfo-01")
	tt := ui.NewTester(s.View, 1440, 1100)
	if s.Page != threadInfoPage {
		t.Fatal("composition route not registered")
	}
	if _, ok := tt.Access("项目"); !ok {
		t.Fatal("page did not mount Thread Info")
	}
	s.ThreadInfos[0].Parent = "review"
	s.Browser.ModuleStageOnly = true
	d := s.threadInfoModel()
	d.init()
	if d == &s.ThreadInfos[0] || d.Parent != "none" {
		t.Fatal("module and detail share mutable state")
	}
	s.Browser.ModuleStageOnly = false
	tt.Frame()
	if s.ThreadInfos[0].Parent != "review" {
		t.Fatal("detail state lost across host switch")
	}
}

func TestThreadInfoDisclosureFromInitialFrame(t *testing.T) {
	d := threadInfoModel{}
	tt := threadInfoTester(&d, 420, true, "en")
	b, ok := tt.AccessByRole(ui.RoleButton, "2 more")
	if !ok {
		t.Fatal("no disclosure")
	}
	tt.ClickAt(b.Bounds.X+10, b.Bounds.Y+b.Bounds.H/2)
	if !d.Expanded["commits"] {
		t.Fatalf("initial more: %v; selected: %v; bounds: %v", d.Expanded, d.Selected, b.Bounds)
	}
}

func TestThreadInfoEmbeddedStorageAndOriginalActions(t *testing.T) {
	d := threadInfoModel{}
	tt := threadInfoTester(&d, 420, true, "en")
	tt.Frame()
	tree, ok := tt.AccessByRole(ui.RoleTree, "Files")
	if !ok || tree.Bounds.H > 60 {
		t.Fatalf("collapsed storage kept a fixed empty viewport: %+v", tree)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Reveal active file"); ok {
		t.Fatal("storage repeated the standalone tree toolbar")
	}
	root, ok := tt.AccessByRole(ui.RoleTreeItem, "Artifacts")
	if !ok {
		t.Fatal("missing original artifact folder")
	}
	tt.ClickAt(root.Bounds.X+14, root.Bounds.Y+root.Bounds.H/2)
	tt.Frame()
	if !d.Storage.Nodes[0].Expanded {
		t.Fatal("embedded storage disclosure failed")
	}
	mustClick(t, tt, "Collapse all folders")
	tt.Frame()
	if d.Storage.Nodes[0].Expanded {
		t.Fatal("host collapse action did not reach the original tree")
	}
	copy, ok := tt.AccessByRole(ui.RoleButton, "Copy commit SHA")
	if !ok {
		t.Fatal("quiet copy action is no longer discoverable")
	}
	tt.ClickAt(copy.Bounds.X+copy.Bounds.W/2, copy.Bounds.Y+copy.Bounds.H/2)
	if tt.Clipboard() != threadInfoCommits[0].SHA || d.Selected["commits"] != "" {
		t.Fatal("independent copy lost original SHA or selected the row")
	}
	d.Extras = true
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	stats, ok := tt.AccessByRole(ui.RoleGroup, "Uncommitted change statistics")
	if !ok || stats.Value != "+42 −9" {
		t.Fatalf("working summary does not describe the supplied files: %+v", stats)
	}
	saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), "info-related-rtl.png")
}
