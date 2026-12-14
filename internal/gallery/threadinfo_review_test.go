package gallery

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func TestThreadInfoReviewRefreshesFilesAndRetainsFolderState(t *testing.T) {
	var state threadpanel.OverviewState
	files := []threadpanel.GitCommitFile{{Path: "src/a.go", Added: 1, Deleted: 2}, {Path: "src/nested/b.go", Added: 3, Deleted: 4}}
	data := ui.NewSignal(&threadpanel.OverviewData{
		RootPath:       "/workspace/atlas",
		CommittedFiles: files,
	})
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			threadpanel.Overview(&state, data, threadpanel.OverviewOptions{})
		})
	}, 420, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	mustClick(t, tt, "nested")
	tt.Key(0, ui.KeyLeft)
	mustClick(t, tt, "a.go")
	files[0].Added = 9 // Mutate the supplied backing array as well as replacing it.
	files = append(files, threadpanel.GitCommitFile{Path: "src/new.go", Added: 5, Deleted: 0})
	data.Set(&threadpanel.OverviewData{
		RootPath:       "/workspace/atlas",
		CommittedFiles: files,
	})
	state.Refresh()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "a.go · +9 −2"); !ok || !tt.HasText("new.go") {
		t.Fatal("file rows kept their initial snapshot while the header updated")
	}
	if tt.HasText("b.go") || state.Selected["files"] != "src/a.go" {
		t.Fatal("refresh discarded folder disclosure or original-path selection")
	}
	stats, ok := tt.AccessByRole(ui.RoleGroup, "Committed file statistics")
	if !ok || stats.Value != "+17 −6" {
		t.Fatalf("header did not reflect the same snapshot: %+v", stats)
	}
	files = files[1:]
	data.Set(&threadpanel.OverviewData{
		RootPath:       "/workspace/atlas",
		CommittedFiles: files,
	})
	state.Refresh()
	tt.Frame()
	if state.Selected["files"] != "" || tt.HasText("a.go") {
		t.Fatal("removing the selected file left a stale selection or row")
	}
}

func TestThreadInfoReviewSearchOpensCollapsedSection(t *testing.T) {
	for _, tc := range []struct{ id, title, search string }{
		{"collaboration", "Collaboration", "Search collaboration"},
		{"artifacts", "Artifacts", "Search artifacts"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			d := threadInfoModel{}
			tt := threadInfoTester(t, &d, 420, true, "en")
			mustClick(t, tt, tc.title)
			tt.Advance(time.Second)
			threadInfoClick(t, tt, tc.search)
			tt.Advance(time.Second)
			field, ok := tt.AccessByRole(ui.RoleTextField, tc.search)
			if !*d.Open[tc.id] || !ok || !field.Focused {
				t.Fatal("header search targeted an invisible editor in a folded section")
			}
		})
	}
}

func TestThreadInfoReviewPathCopyKeepsNativeReverseTab(t *testing.T) {
	var state threadpanel.OverviewState
	data := ui.NewSignal(&threadpanel.OverviewData{
		Directory: "/workspace/project",
	})
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Button("Before")
			ui.Column().Style(s.Width(s.Fill), s.Height(60)).Children(func() {
				threadpanel.Overview(&state, data, threadpanel.OverviewOptions{})
			})
			ui.Button("After")
		})
	}, 320, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	threadInfoClick(t, tt, "Copy directory")
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("Before") {
		t.Fatal("reverse Tab was redirected to a noninteractive path container")
	}
	tt.MoveTo(ui.Point{X: 310, Y: 250})
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Copy directory") {
		t.Fatal("the resting path action disappeared from native Tab order")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Collaboration") {
		t.Fatal("Tab did not leave the path action normally")
	}
}

func TestThreadInfoReviewCopyEnterInsideCommitList(t *testing.T) {
	d := threadInfoModel{}
	tt := threadInfoTester(t, &d, 420, true, "en")
	threadInfoClick(t, tt, "Copy commit SHA")
	tt.Advance(4 * time.Second)
	tt.SetClipboard("unchanged")
	tt.Key(0, ui.KeyEnter)
	if tt.Clipboard() != threadInfoCommits[0].SHA {
		t.Fatal("the commit list swallowed Enter on its focused copy action")
	}
}

func TestThreadInfoReviewStatisticsEnterInsideFileTree(t *testing.T) {
	d := threadInfoModel{}
	tt := threadInfoTester(t, &d, 420, true, "en")
	mustClick(t, tt, "internal/review/view.go")
	mustClick(t, tt, "Copy exact counts")
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy exact counts"); ok || !*d.Open["files"] {
		t.Fatal("statistics popup did not close independently before reactivation")
	}
	tt.Key(0, ui.KeyEnter)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy exact counts"); !ok {
		t.Fatal("the file tree swallowed Enter on its focused statistics action")
	}
}

func TestThreadInfoReviewStatisticsEscapeDoesNotFoldSection(t *testing.T) {
	d := threadInfoModel{}
	tt := threadInfoTester(t, &d, 420, true, "en")
	mustClick(t, tt, "internal/review/view.go")
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy exact counts"); ok || !*d.Open["files"] {
		t.Fatal("Escape from newly opened statistics closed the section instead of the popup")
	}
}

func TestThreadInfoReviewVersionEnterTargetsFocusedArtifact(t *testing.T) {
	d := threadInfoModel{}
	tt := threadInfoTester(t, &d, 420, true, "en")
	d.ArtifactSelected = "keyboard-report"
	d.Refresh()
	tt.Frame()
	mustClick(t, tt, "Artifact details: Review specification")
	tt.Key(0, ui.KeyEscape)
	anchor, _ := tt.AccessByRole(ui.RoleButton, "Artifact details: Review specification")
	if !anchor.Focused {
		t.Fatalf("closing details did not restore the version control: %+v", anchor)
	}
	tt.Key(0, ui.KeyEnter)
	if !d.ArtifactDetailsOpen("specification") || d.ArtifactDetailsOpen("keyboard-report") {
		t.Fatalf("Enter activated the selected row instead of the focused version action: specification=%v keyboard=%v", d.ArtifactDetailsOpen("specification"), d.ArtifactDetailsOpen("keyboard-report"))
	}
}

func TestThreadInfoReviewTimestampKeyboardStaysInsideDisclosure(t *testing.T) {
	d := threadInfoModel{}
	tt := threadInfoTester(t, &d, 420, true, "en")
	mustClick(t, tt, "Updated")
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy full date"); ok || !*d.Open["commits"] {
		t.Fatal("timestamp Escape folded commit history instead of dismissing its detail")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	want := d.Now.Add(-3 * time.Minute).Format("2006-01-02 15:04:05 -07:00 MST")
	if tt.Clipboard() != want {
		t.Fatal("timestamp Enter/Tab copied no date or the wrong original event")
	}
}
