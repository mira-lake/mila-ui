package gallery

import (
	"fmt"
	"math"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func threadInfoTester(t *testing.T, d *threadInfoModel, width int, dark bool, language string) *ui.Tester {
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(dark))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(8)).Children(func() { renderThreadInfo(d, 1480) })
	}, float32(width), 1500)
	tt.SetLocale(language)
	tt.Frame()
	return tt
}

// Hover-revealed controls require a pointer move before the input target exists.
func threadInfoClick(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	target, ok := tt.AccessNamed(label)
	if !ok {
		t.Fatalf("missing control %q", label)
	}
	tt.MoveTo(target.Bounds.Center())
	mustClick(t, tt, label)
}

func TestThreadInfoNativeComposition(t *testing.T) {
	for _, language := range []string{"zh-Hans", "en"} {
		for _, dark := range []bool{true, false} {
			for _, width := range []int{300, 380, 480} {
				t.Run(fmt.Sprintf("%s-%d-dark-%v", language, width, dark), func(t *testing.T) {
					d := threadInfoModel{}
					tt := threadInfoTester(t, &d, width, dark, language)
					label := func(key string) string { return threadInfoText(language, key) }
					for _, key := range []string{"Project", "Collaboration", "Commits", "FilesChanged", "Artifacts"} {
						if key == "FilesChanged" {
							continue
						}
						if _, ok := tt.AccessNamed(label(key)); !ok {
							t.Fatalf("missing %s", key)
						}
					}
					if added, deleted := threadInfoFileTotals(threadInfoCommittedFiles); added != 318 || deleted != 74 {
						t.Fatal("incoherent committed totals")
					}
					if len(threadInfoCollaborators) != 6 || len(threadInfoArtifacts) != 5 {
						t.Fatal("collaboration or artifact records missing")
					}
					saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), fmt.Sprintf("info-%s-%d-dark-%v.png", language, width, dark))
					threadInfoClick(t, tt, label("CopyDirectory"))
					if tt.Clipboard() != "/workspace/atlas/worktrees/review-markers" {
						t.Fatal("path copy lost original value")
					}
					mustClick(t, tt, label("Collaboration"))
					tt.Advance(time.Second)
					if *d.Open["collaboration"] || !*d.Open["commits"] || !*d.Open["artifacts"] {
						t.Fatal("fold crossed section state")
					}
					mustClick(t, tt, label("Collaboration"))
					tt.Advance(time.Second)
					collab, ok := tt.AccessByRole(ui.RoleDisclosure, label("Collaboration"))
					if !ok || !collab.Expanded || !*d.Open["collaboration"] {
						t.Fatalf("collaboration section did not reopen: ok=%v expanded=%v open=%v", ok, collab.Expanded, *d.Open["collaboration"])
					}
					tt.ClickAt(ui.Point{X: max(float32(1), collab.Bounds.X-6), Y: 1})
					tt.Advance(time.Second)
					d.Extras.Set(true)
					tt.Frame()
					if _, ok := tt.AccessNamed(label("Forks")); !ok {
						t.Fatal("conditional fork section missing")
					}
					if _, ok := tt.AccessNamed(label("Uncommitted")); !ok {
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
	tt := threadInfoTester(t, &d, 420, true, "en")
	parent, ok := tt.AccessByRole(ui.RoleComboBox, "Parent")
	if !ok {
		t.Fatal("missing parent picker")
	}
	tt.ClickAt(parent.Bounds.Center())
	tt.Type("Improve")
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if d.Parent != "review" {
		t.Fatalf("parent not confirmed: %q", d.Parent)
	}
	if _, ok := tt.AccessNamed("Notify parent"); !ok {
		t.Fatal("parent notifications did not appear")
	}
	if d.Expanded["commits"] || !tt.HasText("legacy.go") || !tt.HasText("review.md") {
		t.Fatal("commit window or complete file index has the wrong initial state")
	}
	// Expanding commit history must not affect the complete, separately folded file index.
	more, ok := tt.AccessByRole(ui.RoleButton, "Show 2 more")
	if !ok {
		t.Fatal("missing commit disclosure")
	}
	tt.ClickAt(ui.Point{X: more.Bounds.X + 10, Y: more.Bounds.Y + more.Bounds.H/2})
	saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), "parent-more.png")
	if !d.Expanded["commits"] || !*d.Open["files"] {
		t.Fatalf("commit disclosure changed the file section: %v at %v", d.Expanded, more.Bounds)
	}
	mustClick(t, tt, "Commits")
	tt.Advance(time.Second)
	mustClick(t, tt, "Commits")
	tt.Advance(time.Second)
	if !d.Expanded["commits"] {
		t.Fatal("folding discarded the list window")
	}
	threadInfoClick(t, tt, "Search artifacts")
	d.ArtifactQuery = "keyboard"
	d.Refresh()
	tt.Frame()
	if !tt.HasText("Keyboard navigation report") || !*d.CollaborationOpen["revision"] {
		t.Fatal("artifact search failed or crossed collaboration state")
	}
	mustClick(t, tt, "Close artifact search")
	if d.ArtifactQuery != "" || !*d.CollaborationOpen["revision"] {
		t.Fatal("closing artifact search changed collaboration state")
	}
}

func TestThreadInfoGitPeerSectionsAndFileHierarchy(t *testing.T) {
	d := threadInfoModel{}
	tt := threadInfoTester(t, &d, 300, true, "en")
	for _, name := range []string{"legacy.go · +0 −18", "review.md · +58 −12"} {
		if _, ok := tt.AccessByRole(ui.RoleTreeItem, name); !ok {
			t.Fatalf("the seven-file index hid %s behind another list window", name)
		}
	}
	mustClick(t, tt, "Commits")
	tt.Advance(time.Second)
	if *d.Open["commits"] || !*d.Open["files"] || !tt.HasText("legacy.go") || !tt.HasText("docs") {
		t.Fatal("folding history also hid its peer file index")
	}
	if tt.HasText("Show less") || tt.HasText("Show 2 more") {
		t.Fatal("the file index retained a redundant list disclosure")
	}
	file, ok := tt.AccessByRole(ui.RoleTreeItem, "review.md · +58 −12")
	if !ok {
		t.Fatal("missing document row")
	}
	tt.ClickAt(ui.Point{X: file.Bounds.X + 7, Y: file.Bounds.Y + 14})
	if d.Selected["files"] != "docs/review.md" {
		t.Fatal("directory grouping lost the original file identity")
	}
	tt.Key(0, ui.KeyUp)
	if d.Selected["files"] != "docs" {
		t.Fatal("native navigation skipped the directory row")
	}
	tt.Key(0, ui.KeyUp)
	if d.Selected["files"] != "internal/review/legacy.go" {
		t.Fatal("keyboard navigation did not cross the directory boundary")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if d.Selected["files"] != "docs/review.md" {
		t.Fatal("native navigation lost the original file")
	}
	mustClick(t, tt, "Committed changes")
	tt.Advance(time.Second)
	stats, ok := tt.AccessByRole(ui.RoleGroup, "Committed file statistics")
	if !ok || stats.Value != "+318 −74" || tt.HasText("legacy.go") || *d.Open["files"] {
		t.Fatalf("folded file header lost its summary or kept rows visible: %+v", stats)
	}
	mustClick(t, tt, "Committed changes")
	tt.Advance(time.Second)
	if d.Selected["files"] != "docs/review.md" || !tt.HasText("legacy.go") || !tt.HasText("review.md") {
		t.Fatal("file disclosure discarded selection or directory contents")
	}
	deep, ok := tt.AccessByRole(ui.RoleTreeItem, "filter.go · +22 −10")
	if !ok || deep.Level != 4 {
		t.Fatalf("fixture lacks real nested ancestry: %+v", deep)
	}
	mustClick(t, tt, "state")
	tt.Key(0, ui.KeyLeft)
	if tt.HasText("filter.go") || tt.HasText("store.go") || !tt.HasText("review_test.go") {
		t.Fatal("folder collapse crossed a sibling or left descendants visible")
	}
	mustClick(t, tt, "Committed changes")
	tt.Advance(time.Second)
	mustClick(t, tt, "Committed changes")
	tt.Advance(time.Second)
	if tt.HasText("filter.go") {
		t.Fatal("section folding discarded folder disclosure")
	}
	mustClick(t, tt, "state")
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("filter.go") || !tt.HasText("store.go") {
		t.Fatal("folder expansion did not restore nested contents")
	}
	selected := d.Selected["files"]
	mustClick(t, tt, "internal/review/state/cache/filter.go")
	mustClick(t, tt, "Copy exact counts")
	if tt.Clipboard() != "+22 −10" || d.Selected["files"] != selected {
		t.Fatal("nested statistics lost their original values or selected the file")
	}
	tt.Key(0, ui.KeyEscape)
	if !*d.Open["files"] {
		t.Fatal("closing file statistics folded the containing section")
	}
}

func TestThreadInfoGalleryOwnersAndRoute(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	entry, ok := LookupCatalogCode("ThreadPanel-01")
	if !ok || catalogText("en", entry, "purpose") != threadInfoText("en", "Purpose") {
		t.Fatal("Thread Info catalog purpose did not localize")
	}
	s.RestoreBrowserLocation("#components/ThreadPanel-01")
	tt := newGalleryTester(t, s.View, 1440, 1100)
	if s.Page != threadInfoPage {
		t.Fatal("composition route not registered")
	}
	if _, ok := tt.AccessNamed("项目"); !ok {
		t.Fatal("page did not mount Thread Info")
	}
	s.ThreadInfos[0].Parent = "review"
	s.ThreadInfos[0].Refresh()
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
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	tt.Frame()
	if _, ok := tt.AccessNamed("产物"); !ok {
		t.Fatal("Thread Info lost sections under pure black appearance")
	}
}

func TestThreadInfoDisclosureFromInitialFrame(t *testing.T) {
	d := threadInfoModel{}
	tt := threadInfoTester(t, &d, 420, true, "en")
	b, ok := tt.AccessByRole(ui.RoleButton, "Show 2 more")
	if !ok {
		t.Fatal("no disclosure")
	}
	tt.ClickAt(ui.Point{X: b.Bounds.X + 10, Y: b.Bounds.Y + b.Bounds.H/2})
	if !d.Expanded["commits"] {
		t.Fatalf("initial more: %v; selected: %v; bounds: %v", d.Expanded, d.Selected, b.Bounds)
	}
}

func TestThreadInfoOriginalActionsAndWorkingSummary(t *testing.T) {
	d := threadInfoModel{}
	tt := threadInfoTester(t, &d, 420, true, "en")
	copy, ok := tt.AccessByRole(ui.RoleButton, "Copy commit SHA")
	if !ok {
		t.Fatal("quiet copy action is no longer discoverable")
	}
	tt.MoveTo(copy.Bounds.Center())
	tt.ClickAt(copy.Bounds.Center())
	if tt.Clipboard() != threadInfoCommits[0].SHA || d.Selected["commits"] != "" {
		t.Fatal("independent copy lost original SHA or selected the row")
	}
	d.Extras.Set(true)
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	stats, ok := tt.AccessByRole(ui.RoleGroup, "Uncommitted change statistics")
	if !ok || stats.Value != "+42 −9" {
		t.Fatalf("working summary does not describe the supplied files: %+v", stats)
	}
	saveNativeEvidence(t, tt, os.Getenv("MILA_THREAD_INFO_EVIDENCE"), "info-related-rtl.png")
}

func TestThreadInfoComparisonRefSelection(t *testing.T) {
	for _, language := range []string{"zh-Hans", "en"} {
		for _, width := range []int{300, 420} {
			t.Run(fmt.Sprintf("%s-%d", language, width), func(t *testing.T) {
				d := threadInfoModel{}
				tt := threadInfoTester(t, &d, width, true, language)
				for _, ref := range []string{"origin/main", "main"} {
					field, ok := tt.AccessByRole(ui.RoleComboBox, threadInfoText(language, "Base"))
					if !ok {
						t.Fatal("missing comparison picker")
					}
					tt.ClickAt(field.Bounds.Center())
					tt.Key(ui.Ctrl, ui.KeyA)
					tt.Type(ref)
					tt.Key(0, ui.KeyEnter)
					tt.ClickAt(ui.Point{X: max(float32(1), field.Bounds.X-6), Y: 1})
					tt.Advance(time.Second)
					if d.Base != ref {
						t.Fatalf("selection=%s want=%s", d.Base, ref)
					}
					field, ok = tt.AccessByRole(ui.RoleComboBox, threadInfoText(language, "Base"))
					if !ok || field.Description != ref || !tt.HasText(ref) {
						t.Fatalf("current picker value did not follow %s: %+v", ref, field)
					}
					label := threadInfoComparisonLabel(language, ref)
					status, ok := tt.AccessNamed(label)
					if !ok {
						t.Fatalf("status did not follow selected ref: %s", label)
					}
					requireNameTooltip(t, tt, status)
					if added, deleted := threadInfoFileTotals(threadInfoCommittedFiles); added != 318 || deleted != 74 || len(threadInfoCommits) != 7 {
						t.Fatal("comparison ref changed shared revision statistics")
					}
				}
			})
		}
	}
}

func TestThreadInfoDropdownBaselineAndRightEdgeAlignment(t *testing.T) {
	for _, language := range []string{"en", "zh-Hans"} {
		for _, width := range []int{320, 480} {
			t.Run(fmt.Sprintf("%s-%d", language, width), func(t *testing.T) {
				d := threadInfoModel{}
				var fontFamily string
				tt := newGalleryTester(t, func() {
					c := ui.Current()
					fontFamily = ui.Untrack(c.Theme).Font
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { renderThreadInfo(&d, 1200) })
				}, float32(width), 1200)
				tt.SetLocale(language)
				tt.Frame()

				// 1. Dropdown values ("No parent", "main") align with plain text values ("atlas-workspace").
				project, ok := tt.Find("atlas-workspace")
				if !ok {
					t.Fatal("missing atlas-workspace value")
				}
				parentText, ok := tt.Find(threadInfoText(language, "NoParent"))
				if !ok {
					t.Fatal("missing Parent dropdown value")
				}
				baseText, ok := tt.Find("main")
				if !ok {
					t.Fatal("missing Comparison base dropdown value")
				}
				for name, b := range map[string]ui.Rect{"Parent": parentText, "Base": baseText} {
					if diff := b.X - project.X; diff < -1 || diff > 1 {
						t.Fatalf("%s dropdown text left edge %.1f misaligned with plain value %.1f", name, b.X, project.X)
					}
				}

				// 2. "+318 −74" aligns on text baseline with the "Files changed" header title.
				titleText := threadInfoText(language, "FilesChanged")
				filesTitle, ok := tt.Find(titleText)
				if !ok {
					t.Fatal("missing Files changed title")
				}
				addedTotal, ok := tt.Find("+318")
				if !ok {
					t.Fatal("missing +318 total")
				}
				deletedTotal, ok := tt.Find("−74")
				if !ok {
					t.Fatal("missing −74 total")
				}
				titleLines := ui.ShapeText(titleText, style.Of(style.Font(fontFamily), style.FontSize(theme.TokensFor(nil).Typography.Label), style.FontWeight(600)), 0).Lines
				statsLines := ui.ShapeText("+318", style.Of(style.Font(fontFamily), style.FontSize(theme.TokensFor(nil).Typography.Caption), style.FontWeight(400)), 0).Lines
				if len(titleLines) == 0 || len(statsLines) == 0 {
					t.Fatal("failed to shape header title or stats baseline")
				}
				titleBaseline := filesTitle.Y + (filesTitle.H-titleLines[0].Height)/2 + titleLines[0].Baseline
				statsBaseline := addedTotal.Y + (addedTotal.H-statsLines[0].Height)/2 + statsLines[0].Baseline
				if diff := statsBaseline - titleBaseline; diff < -1.5 || diff > 1.5 {
					t.Fatalf("+318 −74 baseline %.2f misaligned with Files changed title baseline %.2f (stats=%+v title=%+v)",
						statsBaseline, titleBaseline, addedTotal, filesTitle)
				}

				// 3. Right edges of Collaboration child count, Commits timestamp, Files changed
				// header total, and file row stats align on one vertical axis.
				collabRow, ok := tt.Find("3")
				if !ok {
					t.Fatal("missing Collaboration descendant count")
				}
				commitLabel := timer.FormatRelativeTime(d.Now.Add(-time.Duration(threadInfoCommits[0].Minutes)*time.Minute), d.Now, language)
				commitTime, ok := tt.Find(commitLabel)
				if !ok {
					t.Fatalf("missing commit timestamp %q: %v", commitLabel, tt.Texts())
				}
				fileDel, ok := tt.Find("−12")
				if !ok {
					t.Fatal("missing file row deletion count")
				}
				headerRight := deletedTotal.X + deletedTotal.W
				for name, r := range map[string]ui.Rect{
					"Collaboration count": {X: collabRow.X, Y: collabRow.Y, W: collabRow.W - threadInfoRelativeTimeInset, H: collabRow.H},
					"Commit timestamp":    commitTime,
					"File row stats":      fileDel,
				} {
					right := r.X + r.W
					if diff := right - headerRight; diff < -2 || diff > 2 {
						t.Fatalf("%s right edge %.1f misaligned with Files changed total %.1f (item=%+v header=%+v)",
							name, right, headerRight, r, deletedTotal)
					}
				}
			})
		}
	}
}

func TestThreadInfoPaneViewportAutoFit(t *testing.T) {
	// 1. Standard 900-DIP window (830-DIP body): Commits, Files changed, and Artifacts
	// fold in sync so every section fits cleanly within one screen with zero scroll.
	d := threadInfoModel{}
	tt := newGalleryTester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { renderThreadInfoPane(&d) })
	}, 340, 830, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	if *d.Open["commits"] || *d.Open["files"] || *d.Open["artifacts"] {
		t.Fatalf("at 830-DIP pane height expected all 3 secondary sections folded in sync: commits=%v files=%v artifacts=%v",
			*d.Open["commits"], *d.Open["files"], *d.Open["artifacts"])
	}
	if d.Scroll.MaxY() > 1 {
		t.Fatalf("at 830-DIP pane height expected zero vertical overflow, got MaxY=%.1f", d.Scroll.MaxY())
	}

	// 2. Medium 1080-DIP viewport (1010-DIP body): all 3 secondary sections open in sync
	// with equal balanced item quotas and zero vertical overflow.
	tt.Resize(340, 1010)
	tt.Frame()
	tt.Frame()
	if !*d.Open["commits"] || !*d.Open["files"] || !*d.Open["artifacts"] {
		t.Fatalf("at 1010-DIP pane height expected all 3 secondary sections open in sync: commits=%v files=%v artifacts=%v",
			*d.Open["commits"], *d.Open["files"], *d.Open["artifacts"])
	}
	cLim, fLim, aLim := d.OverviewAutoLimits()
	if cLim < 2 || cLim != fLim || fLim != aLim {
		t.Fatalf("at 1010-DIP pane height expected equal synchronized quotas >=2: commits=%d files=%d artifacts=%d",
			cLim, fLim, aLim)
	}
	if d.Scroll.MaxY() > 1 {
		t.Fatalf("at 1010-DIP pane height expected zero vertical overflow, got MaxY=%.1f", d.Scroll.MaxY())
	}

	// 3. Tall 1360-DIP viewport: all 3 secondary sections open completely with zero overflow.
	tt.Resize(340, 1360)
	tt.Frame()
	tt.Frame()
	cLim, fLim, aLim = d.OverviewAutoLimits()
	if !*d.Open["commits"] || cLim != 0 || !*d.Open["files"] || fLim != 0 || !*d.Open["artifacts"] || aLim != 0 {
		t.Fatalf("at 1360-DIP pane height expected full open: commits=(%v,%d) files=(%v,%d) artifacts=(%v,%d)",
			*d.Open["commits"], cLim, *d.Open["files"], fLim, *d.Open["artifacts"], aLim)
	}
	if d.Scroll.MaxY() > 1 {
		t.Fatalf("at 1360-DIP pane height expected zero vertical overflow, got MaxY=%.1f", d.Scroll.MaxY())
	}

	// 4. Back to 830-DIP, user clicks Files changed header -> expands ALL 7 files and stays user-owned.
	tt.Resize(340, 830)
	tt.Frame()
	tt.Frame()
	if *d.Open["files"] {
		t.Fatal("shrinking back before user toggle should fold secondary sections in sync again")
	}
	if err := tt.Click(threadInfoText("zh-Hans", "FilesChanged")); err != nil {
		t.Fatalf("click FilesChanged header: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !*d.Open["files"] || !d.FilesExpanded["files"] || !d.UserToggledSection("files") {
		t.Fatalf("clicking FilesChanged did not hand full expansion to user: open=%v exp=%v user=%v",
			*d.Open["files"], d.FilesExpanded["files"], d.UserToggledSection("files"))
	}
	if !tt.HasText("review.md") {
		t.Fatal("user-expanded FilesChanged did not show all files (missing docs/review.md)")
	}
}

func TestThreadInfoSiblingPanelsRoutesAndPreviews(t *testing.T) {
	cases := []struct {
		code     string
		page     int
		wantText string
	}{
		{"ThreadPanel-02", threadInfoGitPage, "feature/review-markers"},
		{"ChangesPanel-01", threadInfoChangesPage, "view.go"},
		{"ThreadPanel-03", threadInfoArtifactsPage, "Review specification"},
		{"FilePanel-01", threadInfoFilesPage, "README.md"},
		{"ThreadPanel-04", threadInfoCollaborationPage, "files-and-tabs"},
	}
	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.code)
			tt := newGalleryTester(t, s.View, 1440, 1000)
			tt.SetLocale("en")
			tt.Frame()
			if s.Page != tc.page {
				t.Fatalf("route %s landed on page %d, want %d", tc.code, s.Page, tc.page)
			}
			if !tt.HasText(tc.wantText) {
				t.Fatalf("route %s missing expected preview text %q", tc.code, tc.wantText)
			}
		})
	}
}

func TestThreadInfoSingleStagePagesCompactHeaderAndNarrowWidth(t *testing.T) {
	cases := []struct {
		code          string
		page          int
		titleKey      string
		anchorText    func(string) string
		wantWidth     float32
		wantMinHeight float32
	}{
		{"ThreadPanel-01", threadInfoPage, "Title", func(string) string { return "atlas-workspace" }, 420, 950},
		{"ThreadPanel-02", threadInfoGitPage, "GitTitle", func(string) string { return "feature/review-markers" }, 360, 610},
		{"ChangesPanel-01", threadInfoChangesPage, "ChangesTitle", func(string) string { return "view.go" }, 360, 610},
		{"ThreadPanel-03", threadInfoArtifactsPage, "ArtifactsTitle", func(loc string) string { return threadInfoText(loc, "ArtifactSpecification") }, 360, 610},
		{"FilePanel-01", threadInfoFilesPage, "FilesTitle", func(string) string { return "README.md" }, 760, 570},
		{"ThreadPanel-04", threadInfoCollaborationPage, "CollabTitle", func(string) string { return "files-and-tabs" }, 380, 570},
	}
	for _, tc := range cases {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(tc.code+"/"+locale, func(t *testing.T) {
				s := New()
				t.Cleanup(s.Close)
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/DesignFoundation-01")
				var secBox ui.Element
				hasWrappedStage := false
				s.Browser.documentStageProbe = func(id string, box ui.Element) {
					if len(id) > len("section:") && id[:len("section:")] == "section:" {
						secBox = box
					} else {
						hasWrappedStage = true
					}
				}
				tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.SetLocale(locale)
				tt.Frame()
				secBox = ui.Element{}
				hasWrappedStage = false
				s.RestoreBrowserLocation("#components/" + tc.code)
				tt.Frame()
				tt.Frame()

				entry, ok := LookupCatalogCode(tc.code)
				if !ok || s.Page != tc.page {
					t.Fatalf("route %s landed on page %d, want %d", tc.code, s.Page, tc.page)
				}
				mainTitle := displayName(locale, entry)
				if !tt.HasText(mainTitle) {
					t.Fatalf("route %s missing main page title %q", tc.code, mainTitle)
				}
				codeRect, ok := tt.Find(tc.code)
				if !ok {
					t.Fatalf("route %s missing breadcrumb code %q", tc.code, tc.code)
				}
				stageTitle := threadInfoText(locale, tc.titleKey)
				if heading, found := tt.AccessByRole(ui.RoleHeading, stageTitle); found {
					t.Fatalf("route %s still rendered duplicate stage heading %q at %+v", tc.code, stageTitle, heading.Bounds)
				}
				if hasWrappedStage || !secBox.Valid() {
					t.Fatalf("route %s expected DirectStage without outer stage padding: wrapped=%v valid=%v", tc.code, hasWrappedStage, secBox.Valid())
				}
				// Panel starts directly below the main title's standard 36-DIP section gap
				// without duplicate heading or 36-DIP outer stage padding.
				secRect := secBox.Bounds()
				if codeRect.X < secRect.X {
					t.Fatalf("route %s breadcrumb code %+v fell outside document column %+v", tc.code, codeRect, secRect)
				}
				if gap := secRect.Y - (codeRect.Y + codeRect.H); gap < 60 || gap > 105 {
					t.Fatalf("route %s unexpected vertical gap below document header: code=%+v sec=%+v gap=%.1f", tc.code, codeRect, secRect, gap)
				}
				if secRect.Y > 245 {
					t.Fatalf("route %s panel started too low in 900-DIP viewport: sec=%+v", tc.code, secRect)
				}
				anchorLabel := tc.anchorText(locale)
				for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
					s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
					tt.Frame()
					if !tt.HasText(anchorLabel) {
						t.Fatalf("route %s mode %v missing panel anchor %q", tc.code, mode, anchorLabel)
					}
				}

				tt.Resize(1440, 1500)
				tt.Frame()
				tt.Frame()
				// Measure the full panel in this window, without clipping its bottom edge.
				checkPanel := func(width float32) {
					t.Helper()
					section := secBox.Bounds()
					inset := float32(1)
					if tc.page == threadInfoPage {
						inset += 2 // The combined panel also pads its content.
					}
					for _, n := range tt.AccessAll() {
						r := n.Bounds
						if n.Offscreen || (n.Role != ui.RoleGroup && n.Role != ui.RoleRegion) || r.H < tc.wantMinHeight || math.Abs(float64(r.Y-section.Y-inset)) > 1 {
							continue
						}
						if math.Abs(float64(r.W+2*inset-width)) <= 1 && math.Abs(float64(r.Center().X-section.Center().X)) <= 1 {
							return
						}
					}
					t.Fatalf("%s has no centered %.0f-DIP panel at least %.0f DIP tall in %+v", tc.code, width, tc.wantMinHeight, section)
				}
				checkPanel(tc.wantWidth)
				if tc.page == threadInfoFilesPage {
					mustClick(t, tt, threadInfoText(locale, "FilesWidthNarrow"))
					tt.Frame()
					tt.Frame()
					checkPanel(380)
				}
			})
		}
	}
}

func renderThreadInfoPane(d *threadInfoModel) {
	d.init()
	d.overview(true)
}

func threadInfoComparisonLabel(language, ref string) string {
	return fmt.Sprintf(threadInfoText(language, "AheadBehind"), len(threadInfoCommits), threadInfoComparison.Behind, ref+" · "+threadInfoComparison.Revision)
}

func threadInfoFileTotals(files []threadInfoFile) (added, deleted uint64) {
	for _, file := range files {
		added += file.Added
		deleted += file.Deleted
	}
	return added, deleted
}
