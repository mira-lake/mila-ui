package diffviewer_test

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"
	"weak"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func reducedTester(t testing.TB, view func(), w, h float32) *ui.Tester {
	t.Helper()
	return testkit.New(t, view, testkit.WithSize(w, h), testkit.WithoutTheme(), testkit.WithReduceMotion(true)).Tester
}

func sampleUnifiedDiff(oldSrc, newSrc string) *editor.DiffState {
	d := &editor.DiffState{
		Old:            editor.NewBuffer(oldSrc),
		New:            editor.NewBuffer(newSrc),
		Layout:         editor.DiffUnified,
		ContextLines:   2,
		KeepScrollbars: true,
	}
	d.Old.SetLanguage(editor.LanguageNamed("go"))
	d.New.SetLanguage(editor.LanguageNamed("go"))
	return d
}

func TestTurnChangesDefaultCollapsedTotalsAndIdle(t *testing.T) {
	var state diffviewer.TurnChangesState
	files := []diffviewer.FileChange{
		{
			ID:    "a",
			Path:  "ui/diffviewer/viewer.go",
			Kind:  diffviewer.FileModified,
			Stats: diffviewer.DiffCounts{Added: 14, Deleted: 4, Status: diffviewer.StatsComplete},
		},
		{
			ID:    "b",
			Path:  "ui/diffviewer/turn_changes.go",
			Kind:  diffviewer.FileAdded,
			Stats: diffviewer.DiffCounts{Added: 5, Deleted: 2, Status: diffviewer.StatsComplete},
		},
		{
			ID:    "c",
			Path:  "assets/preview.png",
			Kind:  diffviewer.FileAdded,
			Stats: diffviewer.DiffCounts{Status: diffviewer.StatsBinary},
		},
	}

	builds := 0
	tt := reducedTester(t, func() {
		builds++
		diffviewer.TurnChanges(&state, files, diffviewer.TurnChangesOptions{})
	}, 620, 260)
	tt.SetLocale("en")

	header, ok := tt.AccessByRole(ui.RoleButton, "3 changed files")
	if !ok {
		t.Fatal("collapsed summary header button missing")
	}
	if header.Expanded {
		t.Fatal("zero-value TurnChangesState should start collapsed")
	}
	if header.Value != "+19 −6" {
		t.Fatalf("aggregate header value = %q, want %q", header.Value, "+19 −6")
	}
	if tt.HasText("viewer.go") {
		t.Fatal("collapsed card should not mount file rows")
	}

	before := builds
	tt.Advance(time.Minute)
	if builds != before || tt.FrameRequested() {
		t.Fatalf("collapsed turn changes card started idle work: before=%d after=%d pending=%t", before, builds, tt.FrameRequested())
	}
}

func TestTurnChangesTotalHonestyAndSaturation(t *testing.T) {
	cases := []struct {
		name  string
		files []diffviewer.FileChange
		want  string
	}{
		{
			name: "partial lowers bound",
			files: []diffviewer.FileChange{
				{Path: "a.go", Stats: diffviewer.DiffCounts{Added: 10, Deleted: 1, Status: diffviewer.StatsComplete}},
				{Path: "b.go", Stats: diffviewer.DiffCounts{Added: 5, Deleted: 2, Status: diffviewer.StatsPartial}},
			},
			want: "≥ +15 −3",
		},
		{
			name: "pending with counted becomes partial",
			files: []diffviewer.FileChange{
				{Path: "a.go", Stats: diffviewer.DiffCounts{Added: 8, Deleted: 0, Status: diffviewer.StatsComplete}},
				{Path: "b.go", Stats: diffviewer.DiffCounts{Status: diffviewer.StatsPending}},
			},
			want: "≥ +8 −0",
		},
		{
			name: "binary only",
			files: []diffviewer.FileChange{
				{Path: "logo.png", Stats: diffviewer.DiffCounts{Status: diffviewer.StatsBinary}},
			},
			want: "Binary",
		},
		{
			name: "pending only",
			files: []diffviewer.FileChange{
				{Path: "a.go", Stats: diffviewer.DiffCounts{Status: diffviewer.StatsPending}},
			},
			want: "Counting",
		},
		{
			name: "uint64 saturates as partial lower bound",
			files: []diffviewer.FileChange{
				{Path: "a.go", Stats: diffviewer.DiffCounts{Added: math.MaxUint64 - 2, Deleted: 1, Status: diffviewer.StatsComplete}},
				{Path: "b.go", Stats: diffviewer.DiffCounts{Added: 10, Deleted: 2, Status: diffviewer.StatsComplete}},
			},
			want: fmt.Sprintf("≥ +%d −3", uint64(math.MaxUint64)),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state diffviewer.TurnChangesState
			tt := reducedTester(t, func() {
				diffviewer.TurnChanges(&state, tc.files, diffviewer.TurnChangesOptions{
					Title: prop.Str("Summary"),
				})
			}, 480, 120)
			tt.SetLocale("en")
			header, ok := tt.AccessByRole(ui.RoleButton, "Summary")
			if !ok {
				t.Fatal("summary button missing")
			}
			if header.Value != tc.want {
				t.Fatalf("header value = %q, want %q", header.Value, tc.want)
			}
		})
	}
}

func TestTurnChangesExpandRowPreviewTrailingActionsAndFallback(t *testing.T) {
	var state diffviewer.TurnChangesState
	viewerDiff := sampleUnifiedDiff(
		"package sample\n\nconst Timeout = 10\n",
		"package sample\n\nconst Timeout = 30\nconst Retries = 3\n",
	)
	files := []diffviewer.FileChange{
		{
			ID:    "viewer",
			Path:  "ui/diffviewer/viewer.go",
			Kind:  diffviewer.FileModified,
			Stats: diffviewer.DiffCounts{Added: 2, Deleted: 1, Status: diffviewer.StatsComplete},
			Diff:  viewerDiff,
		},
		{
			ID:           "renamed",
			Path:         "ui/diffviewer/turn_changes.go",
			PreviousPath: "ui/diffviewer/summary.go",
			Kind:         diffviewer.FileRenamed,
			Stats:        diffviewer.DiffCounts{Added: 18, Deleted: 0, Status: diffviewer.StatsComplete},
		},
		{
			ID:    "deleted",
			Path:  "ui/diffviewer/legacy.go",
			Kind:  diffviewer.FileDeleted,
			Stats: diffviewer.DiffCounts{Added: 0, Deleted: 12, Status: diffviewer.StatsComplete},
		},
		{
			ID:    "binary",
			Path:  "assets/icon.png",
			Kind:  diffviewer.FileAdded,
			Stats: diffviewer.DiffCounts{Status: diffviewer.StatsBinary},
		},
	}

	var openedDiff, openedFile []string
	openAllCount := 0

	tt := reducedTester(t, func() {
		diffviewer.TurnChanges(&state, files, diffviewer.TurnChangesOptions{
			OnOpenDiff: func(f diffviewer.FileChange) { openedDiff = append(openedDiff, f.Path) },
			OnOpenFile: func(f diffviewer.FileChange) { openedFile = append(openedFile, f.Path) },
			OnOpenAll:  func() { openAllCount++ },
		})
	}, 680, 680)
	tt.SetLocale("en")

	if err := tt.Click("4 changed files"); err != nil {
		t.Fatal(err)
	}
	if !state.Expanded {
		t.Fatal("clicking header did not expand card")
	}

	// Verify caller order and kind badges (Added/Deleted/Renamed present, Modified absent).
	viewerRow, ok := tt.AccessByRole(ui.RoleButton, "viewer.go")
	if !ok {
		t.Fatal("viewer.go row missing")
	}
	renamedRow, ok := tt.AccessByRole(ui.RoleButton, "turn_changes.go")
	if !ok {
		t.Fatal("turn_changes.go row missing")
	}
	if viewerRow.Bounds.Y >= renamedRow.Bounds.Y {
		t.Fatalf("caller order not preserved: viewer.Y=%v renamed.Y=%v", viewerRow.Bounds.Y, renamedRow.Bounds.Y)
	}
	if !tt.HasText("A") || !tt.HasText("D") || !tt.HasText("R") {
		t.Fatal("expected A, D, and R status markers")
	}
	if tt.HasText("Modified") {
		t.Fatal("ordinary Modified rows must not display a status marker")
	}

	// Clicking trailing icon button on viewer.go opens full diff without toggling inline preview.
	openDiffBtn, ok := tt.AccessByRole(ui.RoleButton, "Open full diff · viewer.go")
	if !ok {
		t.Fatal("trailing Open full diff icon button for viewer.go missing")
	}
	r := openDiffBtn.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if len(openedDiff) != 1 || openedDiff[0] != "ui/diffviewer/viewer.go" {
		t.Fatalf("trailing Open full diff fired %v", openedDiff)
	}
	if state.FileExpanded("viewer") {
		t.Fatal("clicking trailing icon button should not toggle inline preview")
	}

	// Clicking trailing Open file button fires OnOpenFile without toggling inline preview.
	openFileBtn, ok := tt.AccessByRole(ui.RoleButton, "Open file · viewer.go")
	if !ok {
		t.Fatal("trailing Open file icon button for viewer.go missing")
	}
	rf := openFileBtn.Bounds
	tt.ClickAt(ui.Point{X: rf.X + rf.W/2, Y: rf.Y + rf.H/2})
	if len(openedFile) != 1 || openedFile[0] != "ui/diffviewer/viewer.go" {
		t.Fatalf("trailing Open file fired %v", openedFile)
	}
	if state.FileExpanded("viewer") {
		t.Fatal("clicking Open file icon button should not toggle inline preview")
	}

	// Clicking viewer.go row expands inline quick-diff preview.
	if err := tt.Click("viewer.go"); err != nil {
		t.Fatal(err)
	}
	if !state.FileExpanded("viewer") {
		t.Fatal("clicking expandable row did not open inline preview")
	}
	if !tt.HasText("ui/diffviewer/viewer.go") {
		t.Fatal("expanded preview footer did not show full file path")
	}

	// Clicking binary row (no inline preview) falls back to OnOpenDiff.
	if err := tt.Click("icon.png"); err != nil {
		t.Fatal(err)
	}
	if state.FileExpanded("binary") {
		t.Fatal("non-previewable row should not mark inline preview expanded")
	}
	if len(openedDiff) != 2 || openedDiff[1] != "assets/icon.png" {
		t.Fatalf("binary row click did not fall back to OnOpenDiff: %v", openedDiff)
	}

	// Footer View all diffs fires OnOpenAll.
	if err := tt.Click("View all diffs"); err != nil {
		t.Fatal(err)
	}
	if openAllCount != 1 {
		t.Fatalf("openAllCount = %d, want 1", openAllCount)
	}

	// Expanded preview footer matches trailing icon order: Open full diff before Open file.
	footerDiff, okDiff := tt.AccessByRole(ui.RoleButton, "Open full diff")
	footerFile, okFile := tt.AccessByRole(ui.RoleButton, "Open file")
	if !okDiff || !okFile || !(r.X < rf.X) || !(footerDiff.Bounds.X+footerDiff.Bounds.W <= footerFile.Bounds.X+1) || math.Abs(float64(footerDiff.Bounds.Y-footerFile.Bounds.Y)) > 1 {
		t.Fatalf("action order mismatch: row=(%+v,%+v) footer=(%v %+v, %v %+v)", r, rf, okDiff, footerDiff.Bounds, okFile, footerFile.Bounds)
	}
	diffBefore, fileBefore := len(openedDiff), len(openedFile)
	if err := tt.Focus("Open full diff"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	if btn, _ := tt.AccessByRole(ui.RoleButton, "Open file"); !btn.Focused {
		t.Fatalf("Tab from Open full diff did not reach Open file: %+v", btn)
	}
	tt.Key(0, ui.KeyEnter)
	if err := tt.Click("Open full diff"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Open file"); err != nil {
		t.Fatal(err)
	}
	wantHits := []string{"ui/diffviewer/viewer.go", "ui/diffviewer/viewer.go"}
	if !slices.Equal(openedDiff[diffBefore:], wantHits) || !slices.Equal(openedFile[fileBefore:], wantHits) {
		t.Fatalf("footer callbacks = diff:%v file:%v, want %v each", openedDiff[diffBefore:], openedFile[fileBefore:], wantHits)
	}
}

func TestTurnChangesVisibleLimitFolding(t *testing.T) {
	state := diffviewer.TurnChangesState{Expanded: true}
	files := make([]diffviewer.FileChange, 12)
	for i := range files {
		files[i] = diffviewer.FileChange{
			ID:    fmt.Sprintf("f-%d", i),
			Path:  fmt.Sprintf("internal/mod/file_%02d.go", i+1),
			Stats: diffviewer.DiffCounts{Added: uint64(i + 1), Deleted: 1, Status: diffviewer.StatsComplete},
		}
	}

	tt := reducedTester(t, func() {
		diffviewer.TurnChanges(&state, files, diffviewer.TurnChangesOptions{
			VisibleLimit: 5,
		})
	}, 620, 760)
	tt.SetLocale("en")

	if !tt.HasText("file_01.go") || !tt.HasText("file_05.go") {
		t.Fatal("first 5 files should be visible")
	}
	if tt.HasText("file_06.go") {
		t.Fatal("file beyond VisibleLimit should be folded initially")
	}
	if err := tt.Click("Show 7 more files"); err != nil {
		t.Fatal(err)
	}
	if !state.ShowAll || !tt.HasText("file_12.go") {
		t.Fatal("Show more did not reveal remaining files")
	}
	if err := tt.Click("Show fewer files"); err != nil {
		t.Fatal(err)
	}
	if state.ShowAll || tt.HasText("file_06.go") {
		t.Fatal("Show fewer did not fold rows back to limit")
	}
}

func TestTurnChangesKeyboardLayeredEscape(t *testing.T) {
	var state diffviewer.TurnChangesState
	previewClicked := false
	files := []diffviewer.FileChange{
		{
			ID:    "one",
			Path:  "ui/diffviewer/turn_changes.go",
			Stats: diffviewer.DiffCounts{Added: 12, Deleted: 3, Status: diffviewer.StatsComplete},
		},
	}

	tt := reducedTester(t, func() {
		diffviewer.TurnChanges(&state, files, diffviewer.TurnChangesOptions{
			RenderPreview: func(f diffviewer.FileChange) {
				ui.Button("Inspect snippet").OnClick(func() { previewClicked = true })
			},
		})
	}, 620, 400)
	tt.SetLocale("en")

	// Tab to header, Enter expands card.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !state.Expanded {
		t.Fatal("Enter on focused header did not expand card")
	}

	// Tab to row trigger, Enter opens inline preview.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !state.FileExpanded("one") {
		t.Fatal("Enter on focused row did not expand inline preview")
	}

	// Tab into preview button and verify focus is inside preview.
	tt.Key(0, ui.KeyTab)
	insideBtn, ok := tt.AccessByRole(ui.RoleButton, "Inspect snippet")
	if !ok || !insideBtn.Focused {
		t.Fatalf("expected focus inside inline preview, got %+v", insideBtn)
	}
	_ = previewClicked

	// First Escape closes the inline preview and returns focus to the file row, keeping card open.
	tt.Key(0, ui.KeyEscape)
	if state.FileExpanded("one") || !state.Expanded {
		t.Fatalf("first Escape should close inline preview only: expanded=%t fileOpen=%t", state.Expanded, state.FileExpanded("one"))
	}
	rowBtn, _ := tt.AccessByRole(ui.RoleButton, "turn_changes.go")
	if !rowBtn.Focused {
		t.Fatalf("first Escape did not restore focus to row button: %+v", rowBtn)
	}

	// Second Escape collapses the card and returns focus to the card header.
	tt.Key(0, ui.KeyEscape)
	if state.Expanded {
		t.Fatal("second Escape did not collapse card")
	}
	headerBtn, _ := tt.AccessByRole(ui.RoleButton, "1 changed file")
	if !headerBtn.Focused {
		t.Fatalf("second Escape did not restore focus to card header: %+v", headerBtn)
	}
}

func TestTurnChangesAppearancesDisabledHiddenAndNarrow(t *testing.T) {
	files := []diffviewer.FileChange{
		{
			Path:  "internal\\gallery\\nested\\very\\deep\\component_controller.go",
			Kind:  diffviewer.FileAdded,
			Stats: diffviewer.DiffCounts{Added: 120, Deleted: 0, Status: diffviewer.StatsComplete},
			Diff:  sampleUnifiedDiff("", "package nested\n\nfunc Ready() bool { return true }\n"),
		},
		{
			Path:  "README.md",
			Kind:  diffviewer.FileModified,
			Stats: diffviewer.DiffCounts{Added: 3, Deleted: 1, Status: diffviewer.StatsComplete},
		},
	}

	modes := []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	}

	for _, opt := range modes {
		for _, hideIcons := range []bool{false, true} {
			t.Run(fmt.Sprintf("mode-%s-hc-%t-hideIcons-%t", opt.Mode, opt.HighContrast, hideIcons), func(t *testing.T) {
				state := diffviewer.TurnChangesState{Expanded: true}
				app := theme.NewAppearance(opt)
				builds := 0
				tt := reducedTester(t, func() {
					builds++
					ui.Themed(app.Theme).Style(st.Width(st.Fill)).Children(func() {
						diffviewer.TurnChanges(&state, files, diffviewer.TurnChangesOptions{
							HideFileIcons: hideIcons,
							OnOpenDiff:    func(diffviewer.FileChange) {},
							OnOpenFile:    func(diffviewer.FileChange) {},
						})
					})
				}, 360, 420)
				tt.SetLocale("en")
				tt.Frame() // allow cached list width to converge once

				row, ok := tt.AccessByRole(ui.RoleButton, "component_controller.go")
				if !ok || row.Bounds.W <= 0 || row.Bounds.X+row.Bounds.W > 361 {
					t.Fatalf("narrow row bounds out of viewport: %+v", row)
				}
				before := builds
				tt.Advance(time.Minute)
				if builds != before || tt.FrameRequested() {
					t.Fatalf("expanded card did idle work in appearance %+v", opt)
				}
			})
		}
	}

	t.Run("disabled ancestor blocks clicks", func(t *testing.T) {
		var state diffviewer.TurnChangesState
		tt := reducedTester(t, func() {
			ui.Column().Disabled(true).Children(func() {
				diffviewer.TurnChanges(&state, files, diffviewer.TurnChangesOptions{})
			})
		}, 480, 200)
		tt.SetLocale("en")
		header, ok := tt.AccessByRole(ui.RoleButton, "2 changed files")
		if !ok {
			t.Fatal("disabled header button missing")
		}
		if !header.Disabled {
			t.Fatal("header button did not inherit disabled state from ancestor")
		}
		tt.ClickAt(ui.Point{X: header.Bounds.X + header.Bounds.W/2, Y: header.Bounds.Y + header.Bounds.H/2})
		if state.Expanded {
			t.Fatal("disabled ancestor should prevent expanding card")
		}
	})

	t.Run("empty and nil state safety including VisibleLimit", func(t *testing.T) {
		threeFiles := append(append([]diffviewer.FileChange(nil), files...), diffviewer.FileChange{
			ID:    "third",
			Path:  "ui/diffviewer/third.go",
			Stats: diffviewer.DiffCounts{Added: 4, Deleted: 0, Status: diffviewer.StatsComplete},
		})
		tt := reducedTester(t, func() {
			ui.Column().Style(st.Width(st.Fill)).Style(st.Gap(8)).Children(func() {
				diffviewer.TurnChanges(&diffviewer.TurnChangesState{}, []diffviewer.FileChange(nil), diffviewer.TurnChangesOptions{})
				diffviewer.TurnChanges(nil, threeFiles, diffviewer.TurnChangesOptions{
					VisibleLimit: 1,
				})
			})
		}, 520, 360)
		tt.SetLocale("en")
		if !tt.HasText("No files changed") {
			t.Fatal("empty card missing localized empty heading")
		}
		if !tt.HasText("component_controller.go") || !tt.HasText("README.md") || !tt.HasText("third.go") {
			t.Fatal("nil state must render all files open even when VisibleLimit is positive")
		}
	})
}

func TestTurnChangesFullBleedRowHoverAndConditionalTooltip(t *testing.T) {
	state := diffviewer.TurnChangesState{Expanded: true}
	files := []diffviewer.FileChange{
		{
			ID:    "complete",
			Path:  "ui/diffviewer/viewer.go",
			Kind:  diffviewer.FileModified,
			Stats: diffviewer.DiffCounts{Added: 12, Deleted: 5, Status: diffviewer.StatsComplete},
			Diff:  sampleUnifiedDiff("a\n", "b\n"),
		},
		{
			ID:           "renamed",
			Path:         "ui/diffviewer/turn_changes.go",
			PreviousPath: "ui/diffviewer/summary.go",
			Kind:         diffviewer.FileRenamed,
			Stats:        diffviewer.DiffCounts{Added: 42, Deleted: 0, Status: diffviewer.StatsComplete},
		},
	}

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := app.Tokens()
	tt := reducedTester(t, func() {
		ui.Themed(app.Theme).Style(st.Width(st.Fill)).Children(func() {
			diffviewer.TurnChanges(&state, files, diffviewer.TurnChangesOptions{
				OnOpenDiff: func(diffviewer.FileChange) {},
				OnOpenFile: func(diffviewer.FileChange) {},
			})
		})
	}, 620, 260)
	tt.SetLocale("en")
	tt.Frame() // allow cached list width to converge once

	row, ok := tt.AccessByRole(ui.RoleButton, "viewer.go")
	if !ok {
		t.Fatal("viewer.go row missing")
	}
	// Hover the row trigger and settle past tooltip delay; the full-bleed hover
	// background must reach the card's left and right edges, and an un-truncated
	// non-renamed row must not pop a redundant path tooltip.
	tt.MoveTo(ui.Point{X: row.Bounds.X + 40, Y: row.Bounds.Y + row.Bounds.H/2})
	tt.Advance(time.Second)

	if tt.HasText("ui/diffviewer/viewer.go") {
		t.Fatal("un-truncated non-renamed row unexpectedly popped a path tooltip")
	}

	img := tt.Image()
	rowMidY := int(row.Bounds.Y + row.Bounds.H/2)
	leftPix := img.RGBAAt(3, rowMidY)
	rightPix := img.RGBAAt(616, rowMidY)
	want := tok.Surface.Hover
	if leftPix.R != want.R || leftPix.G != want.G || leftPix.B != want.B {
		t.Fatalf("left edge pixel = (%d,%d,%d), want full-bleed row hover (%d,%d,%d)", leftPix.R, leftPix.G, leftPix.B, want.R, want.G, want.B)
	}
	if rightPix.R != want.R || rightPix.G != want.G || rightPix.B != want.B {
		t.Fatalf("right edge pixel behind trailing actions = (%d,%d,%d), want full-bleed row hover (%d,%d,%d)", rightPix.R, rightPix.G, rightPix.B, want.R, want.G, want.B)
	}
}

func TestTurnChangesBadgePlacementAndTintConcentration(t *testing.T) {
	files := []diffviewer.FileChange{
		{
			ID:    "added",
			Path:  "ui/diffviewer/turn_changes_row.go",
			Kind:  diffviewer.FileAdded,
			Stats: diffviewer.DiffCounts{Added: 128, Deleted: 0, Status: diffviewer.StatsComplete},
		},
		{
			ID:           "renamed",
			Path:         "internal/panels/diff_summary_card.go",
			PreviousPath: "internal/panels/changes_box.go",
			Kind:         diffviewer.FileRenamed,
			Stats:        diffviewer.DiffCounts{Added: 19, Deleted: 7, Status: diffviewer.StatsComplete},
		},
	}

	// Verify single-letter A / R markers sit in a fixed right-hand column
	// strictly between the line statistics and trailing icon actions, keeping
	// the left filename + directory reading flow uninterrupted.
	state := diffviewer.TurnChangesState{Expanded: true}
	tt := reducedTester(t, func() {
		diffviewer.TurnChanges(&state, files, diffviewer.TurnChangesOptions{
			OnOpenDiff: func(diffviewer.FileChange) {},
		})
	}, 680, 220)
	tt.SetLocale("en")
	tt.Frame()

	rowRect, okRow := tt.Find("turn_changes_row.go")
	dirRect, okDir := tt.Find("ui/diffviewer")
	statsRect, okStats := tt.Find("+128")
	badgeRect, okBadge := tt.Find("A")
	openDiffBtn, okOpenDiff := tt.AccessByRole(ui.RoleButton, "Open full diff · turn_changes_row.go")
	if !okRow || !okDir || !okStats || !okBadge || !okOpenDiff {
		t.Fatalf("missing row geometry: row=%t dir=%t stats=%t badge=%t openDiff=%t", okRow, okDir, okStats, okBadge, okOpenDiff)
	}
	if !(rowRect.X < dirRect.X && dirRect.X+dirRect.W <= statsRect.X+1 && statsRect.X+statsRect.W <= badgeRect.X+1 && badgeRect.X+badgeRect.W <= openDiffBtn.Bounds.X+1) {
		t.Fatalf("unexpected horizontal order: row=%+v dir=%+v stats=%+v badge=%+v openDiff=%+v", rowRect, dirRect, statsRect, badgeRect, openDiffBtn.Bounds)
	}

	// Verify explicit tint concentrations (0% mono, default 40%, 100% vivid)
	// actually scale rendered marker chroma with zero idle work.
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	maxChroma := func(ttImg *ui.Tester, rect ui.Rect) int {
		img := ttImg.Image()
		b := img.Bounds()
		x0 := max(b.Min.X, int(math.Floor(float64(rect.X))))
		y0 := max(b.Min.Y, int(math.Floor(float64(rect.Y))))
		x1 := min(b.Max.X, int(math.Ceil(float64(rect.X+rect.W))))
		y1 := min(b.Max.Y, int(math.Ceil(float64(rect.Y+rect.H))))
		best := 0
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				p := img.RGBAAt(x, y)
				hi := max(int(p.R), max(int(p.G), int(p.B)))
				lo := min(int(p.R), min(int(p.G), int(p.B)))
				if hi-lo > best {
					best = hi - lo
				}
			}
		}
		return best
	}
	chromas := make([]int, 0, 3)
	for _, tint := range []theme.Tint{theme.TintPercent(0), {}, theme.TintPercent(100)} {
		builds := 0
		s := diffviewer.TurnChangesState{Expanded: true}
		ttTint := reducedTester(t, func() {
			builds++
			ui.Themed(app.Theme).Style(st.Width(st.Fill)).Children(func() {
				diffviewer.TurnChanges(&s, files, diffviewer.TurnChangesOptions{
					BadgeTint: tint,
				})
			})
		}, 620, 200)
		ttTint.SetLocale("en")
		ttTint.Frame()
		rectA, okA := ttTint.Find("A")
		if !okA || !ttTint.HasText("R") {
			t.Fatalf("status markers missing for tint %+v", tint)
		}
		chromas = append(chromas, maxChroma(ttTint, rectA))
		before := builds
		ttTint.Advance(time.Minute)
		if builds != before || ttTint.FrameRequested() {
			t.Fatalf("tint %+v caused idle work", tint)
		}
	}
	if !(chromas[0] < chromas[1] && chromas[1] < chromas[2]) {
		t.Fatalf("expected strictly increasing marker chroma across 0%%/40%%/100%% tints, got %v", chromas)
	}

	// HideKindBadges omits markers and collapses the fixed status column so
	// statistics reclaim that width.
	sHidden := diffviewer.TurnChangesState{Expanded: true}
	ttHidden := reducedTester(t, func() {
		diffviewer.TurnChanges(&sHidden, files, diffviewer.TurnChangesOptions{
			HideKindBadges: true,
			OnOpenDiff:     func(diffviewer.FileChange) {},
		})
	}, 680, 220)
	ttHidden.SetLocale("en")
	ttHidden.Frame()
	if ttHidden.HasText("A") || ttHidden.HasText("R") {
		t.Fatal("HideKindBadges=true should omit status markers")
	}
	hiddenStatsRect, okHiddenStats := ttHidden.Find("+128")
	if !okHiddenStats || hiddenStatsRect.X <= statsRect.X {
		t.Fatalf("hiding kind column should let stats shift right: withKind=%+v hidden=%+v", statsRect, hiddenStatsRect)
	}

	// A Modified-only list automatically collapses the status column to zero width.
	modOnly := []diffviewer.FileChange{
		{
			ID:    "mod",
			Path:  "ui/diffviewer/turn_changes_row.go",
			Kind:  diffviewer.FileModified,
			Stats: diffviewer.DiffCounts{Added: 128, Deleted: 0, Status: diffviewer.StatsComplete},
		},
	}
	sMod := diffviewer.TurnChangesState{Expanded: true}
	ttMod := reducedTester(t, func() {
		diffviewer.TurnChanges(&sMod, modOnly, diffviewer.TurnChangesOptions{
			OnOpenDiff: func(diffviewer.FileChange) {},
		})
	}, 680, 220)
	ttMod.SetLocale("en")
	ttMod.Frame()
	if ttMod.HasText("A") || ttMod.HasText("D") || ttMod.HasText("R") {
		t.Fatal("Modified-only list should not render any status marker")
	}
	modStatsRect, okModStats := ttMod.Find("+128")
	if !okModStats || modStatsRect.X <= statsRect.X {
		t.Fatalf("Modified-only list should collapse status column: withKind=%+v modOnly=%+v", statsRect, modStatsRect)
	}
}

func TestTurnChangesInlinePreviewStrictlyReadOnly(t *testing.T) {
	oldSrc := "package sample\n\nconst Timeout = 10\n"
	newSrc := "package sample\n\nconst Timeout = 30\nconst Retries = 3\n"
	gutterFired, selectionFired := false, false
	callerDiff := &editor.DiffState{
		Old:            editor.NewBuffer(oldSrc),
		New:            editor.NewBuffer(newSrc),
		Layout:         editor.DiffUnified,
		ContextLines:   2,
		Editable:       true,
		HunkActions:    true,
		LineSelection:  true,
		Bindings:       []editor.Binding{{Key: ui.KeyX, Command: editor.DeleteLine}},
		OnGutterButton: func(editor.DiffLineRange) { gutterFired = true },
		OnLineSelection: func(editor.DiffLineRange) {
			selectionFired = true
		},
	}
	state := diffviewer.TurnChangesState{
		Expanded:     true,
		ExpandedFile: map[string]bool{"editable": true},
	}
	files := []diffviewer.FileChange{
		{
			ID:    "editable",
			Path:  "ui/diffviewer/sample.go",
			Kind:  diffviewer.FileModified,
			Stats: diffviewer.DiffCounts{Added: 2, Deleted: 1, Status: diffviewer.StatsComplete},
			Diff:  callerDiff,
		},
	}

	tt := reducedTester(t, func() {
		diffviewer.TurnChanges(&state, files, diffviewer.TurnChangesOptions{
			PreviewHeight: 200,
		})
	}, 640, 420)
	tt.SetLocale("en")
	tt.Frame()

	// Hover inside the diff viewport and attempt typing, backspace, and bound key.
	var preview ui.Rect
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTextField && a.Bounds.W > 0 && a.Bounds.H > 0 {
			preview = a.Bounds
			break
		}
	}
	if preview.Empty() {
		t.Fatal("missing inline diff preview viewport")
	}
	previewCenter := ui.Point{X: preview.X + preview.W/2, Y: preview.Y + preview.H/2}
	tt.MoveTo(previewCenter)
	tt.Frame()
	if tt.HasText("Revert") || tt.HasText("Keep") {
		t.Fatal("read-only inline preview unexpectedly rendered hunk mutation actions")
	}
	tt.ClickAt(previewCenter)
	tt.Type("MUTATED")
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyX)
	tt.Frame()

	if callerDiff.Old.String() != oldSrc || callerDiff.New.String() != newSrc {
		t.Fatalf("inline preview mutated buffers: old=%q new=%q", callerDiff.Old.String(), callerDiff.New.String())
	}
	if gutterFired || selectionFired {
		t.Fatalf("host callbacks fired inside read-only preview: gutter=%t sel=%t", gutterFired, selectionFired)
	}
	if !callerDiff.Editable || !callerDiff.HunkActions || !callerDiff.LineSelection || len(callerDiff.Bindings) != 1 || callerDiff.OnGutterButton == nil {
		t.Fatal("TurnChanges mutated caller's DiffState configuration")
	}
}

func TestTurnChangesMissingDiffSideKeepsReadingPosition(t *testing.T) {
	for _, missing := range []string{"old", "new"} {
		t.Run(missing, func(t *testing.T) {
			var source strings.Builder
			for i := range 120 {
				fmt.Fprintf(&source, "line %03d\n", i)
			}
			diff := &editor.DiffState{Old: editor.NewBuffer(source.String())}
			side, role := &diff.New, ui.RoleDeletion
			if missing == "old" {
				diff.Old, diff.New = nil, diff.Old
				side, role = &diff.Old, ui.RoleInsertion
			}
			files := []diffviewer.FileChange{{ID: "first", Diff: diff}, {ID: "second", Diff: diff}}
			s := diffviewer.TurnChangesState{Expanded: true, ExpandedFile: map[string]bool{"first": true}}
			rev := ui.NewSignal(uint64(0))
			tt := reducedTester(t, func() {
				diffviewer.TurnChanges(&s, files, diffviewer.TurnChangesOptions{Revision: rev.Get, PreviewHeight: 120})
			}, 680, 600)
			scrollAway := func() ui.AccessInfo {
				t.Helper()
				top, ok := tt.AccessByRole(role, "line 000")
				if !ok {
					t.Fatal("expected the first line after replacing a buffer")
				}
				r := top.Bounds
				tt.Scroll(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0, 240)
				tt.Frame()
				if _, ok := tt.AccessByRole(role, "line 000"); ok {
					t.Fatal("redraw lost the preview's scroll position")
				}
				for _, a := range tt.AccessAll() {
					if a.Role == role && strings.HasPrefix(a.Name, "line ") {
						return a
					}
				}
				t.Fatal("no visible lines in the scrolled preview")
				return ui.AccessInfo{}
			}
			line := scrollAway()
			s.SetFileExpanded("second", true)
			tt.Frame()
			secondTop, ok := tt.AccessByRole(role, "line 000")
			firstLine, stillVisible := tt.AccessByRole(role, line.Name)
			if !ok || !stillVisible || secondTop.Bounds.Y <= line.Bounds.Y || firstLine.Bounds != line.Bounds || *side != nil {
				t.Fatal("previews sharing host buffers did not retain independent positions")
			}
			s.SetFileExpanded("second", false)
			for _, replacement := range []*editor.Buffer{editor.NewBuffer(""), editor.NewBuffer(""), nil} {
				*side = replacement
				rev.Set(rev.Peek() + 1)
				tt.Frame()
				scrollAway()
			}
			if *side != nil {
				t.Fatal("preview assigned a placeholder to the caller")
			}
		})
	}
}

func TestTurnChangesClearsIdentitiesAndRestoresExpandedFile(t *testing.T) {
	oldPath := strings.Repeat("p", 4096)
	storage := weak.Make(unsafe.StringData(oldPath))
	files := []diffviewer.FileChange{{ID: "source", Path: "source.go", PreviousPath: oldPath}}
	s := diffviewer.TurnChangesState{Expanded: true, ExpandedFile: map[string]bool{"source": true}}
	snapshot := ui.NewSignalFunc(files, nil)
	tt := reducedTester(t, func() {
		diffviewer.TurnChanges(&s, snapshot.Get, diffviewer.TurnChangesOptions{
			RenderPreview: func(f diffviewer.FileChange) { ui.Text("preview " + f.Path) },
		})
	}, 520, 300)
	if !tt.HasText("preview source.go") {
		t.Fatal("initial preview missing")
	}
	files = nil
	snapshot.Set(files)
	tt.Frame()
	tt.Frame()
	runtime.GC()
	if storage.Value() != nil {
		t.Fatal("empty card retained the previous file identity")
	}
	files = []diffviewer.FileChange{{ID: "source", Path: "renamed.go"}}
	snapshot.Set(files)
	tt.Frame()
	if !s.FileExpanded("source") || !tt.HasText("preview renamed.go") {
		t.Fatal("restored file lost its host disclosure state")
	}
}

func TestTurnChangesDuplicateIdentityReorderAndMidPressSwap(t *testing.T) {
	state := diffviewer.TurnChangesState{Expanded: true}
	files := []diffviewer.FileChange{
		{
			ID:    "dup",
			Path:  "pkg/a.go",
			Stats: diffviewer.DiffCounts{Added: 5, Deleted: 0, Status: diffviewer.StatsComplete},
		},
		{
			ID:    "dup",
			Path:  "pkg/b.go",
			Stats: diffviewer.DiffCounts{Added: 3, Deleted: 1, Status: diffviewer.StatsComplete},
		},
		{
			ID:    "#0",
			Path:  "pkg/hash.go",
			Stats: diffviewer.DiffCounts{Added: 1, Deleted: 0, Status: diffviewer.StatsComplete},
		},
		{
			ID:    "",
			Path:  "",
			Stats: diffviewer.DiffCounts{Added: 2, Deleted: 0, Status: diffviewer.StatsComplete},
		},
		{
			ID:    "same",
			Path:  "pkg/same.go",
			Stats: diffviewer.DiffCounts{Added: 1, Deleted: 1, Status: diffviewer.StatsComplete},
		},
		{
			ID:    "same",
			Path:  "pkg/same.go",
			Stats: diffviewer.DiffCounts{Added: 1, Deleted: 1, Status: diffviewer.StatsComplete},
		},
	}

	snapshot := ui.NewSignalFunc(files, nil)
	tt := reducedTester(t, func() {
		diffviewer.TurnChanges(&state, snapshot.Get, diffviewer.TurnChangesOptions{
			RenderPreview: func(f diffviewer.FileChange) {
				ui.Text("preview:" + f.Path + "|" + f.ID)
			},
		})
	}, 640, 620)
	tt.SetLocale("en")

	// Clicking first dup (a.go) must not open second dup (b.go).
	if err := tt.Click("a.go"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("preview:pkg/a.go|dup") {
		t.Fatal("a.go preview did not open")
	}
	if tt.HasText("preview:pkg/b.go|dup") {
		t.Fatal("duplicate ID b.go cross-opened when clicking a.go")
	}

	// Reordering [a, b] -> [b, a] keeps preview attached to a.go, not b.go.
	files[0], files[1] = files[1], files[0]
	snapshot.Set(files)
	tt.Frame()
	if !tt.HasText("preview:pkg/a.go|dup") || tt.HasText("preview:pkg/b.go|dup") {
		t.Fatal("reordering duplicate-ID rows drifted disclosure state")
	}

	// Mid-press swap: press on row 0 (b.go), swap [b, a] -> [a, b] before
	// release at row 0's position; release must not erroneously toggle either row.
	rowB, ok := tt.AccessByRole(ui.RoleButton, "b.go")
	if !ok {
		t.Fatal("b.go row missing")
	}
	px, py := rowB.Bounds.X+40, rowB.Bounds.Y+rowB.Bounds.H/2
	tt.MoveTo(ui.Point{X: px, Y: py})
	tt.Press(ui.Point{X: px, Y: py}, 0)
	files[0], files[1] = files[1], files[0]
	snapshot.Set(files)
	tt.Frame()
	tt.Release(ui.Point{X: px, Y: py})
	if !tt.HasText("preview:pkg/a.go|dup") || tt.HasText("preview:pkg/b.go|dup") {
		t.Fatal("mid-press reorder erroneously toggled swapped row")
	}

	// Literal ID "#0" must not collide with anonymous empty ID/Path entry.
	if err := tt.Click("hash.go"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("preview:pkg/hash.go|#0") || tt.HasText("preview:|") {
		t.Fatal("literal #0 collided with anonymous empty entry")
	}

	// Identical duplicate entries must not cross-open each other.
	sameRect, okSame := tt.Find("same.go")
	if !okSame {
		t.Fatal("same.go row missing")
	}
	tt.ClickAt(ui.Point{X: sameRect.X + 20, Y: sameRect.Y + sameRect.H/2})
	expandedCount := 0
	for _, open := range state.ExpandedFile {
		if open {
			expandedCount++
		}
	}
	if expandedCount != 3 {
		t.Fatalf("expected exactly 3 open rows (a.go, hash.go, first same.go), got %d (%v)", expandedCount, state.ExpandedFile)
	}
}

func TestTurnChangesFocusRecoveryOnDeleteAndFold(t *testing.T) {
	t.Run("delete focused preview row recovers to header", func(t *testing.T) {
		state := diffviewer.TurnChangesState{Expanded: true}
		files := []diffviewer.FileChange{
			{ID: "a", Path: "pkg/a.go", Stats: diffviewer.DiffCounts{Added: 1, Status: diffviewer.StatsComplete}},
			{ID: "b", Path: "pkg/b.go", Stats: diffviewer.DiffCounts{Added: 2, Status: diffviewer.StatsComplete}},
		}
		snapshot := ui.NewSignalFunc(files, nil)
		tt := reducedTester(t, func() {
			diffviewer.TurnChanges(&state, snapshot.Get, diffviewer.TurnChangesOptions{
				RenderPreview: func(f diffviewer.FileChange) {
					ui.Button("Inside " + f.ID)
				},
			})
		}, 600, 400)
		tt.SetLocale("en")

		// Tab to header -> row a -> row b -> Enter to open b preview -> Tab into preview button.
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyTab)
		inside, ok := tt.AccessByRole(ui.RoleButton, "Inside b")
		if !ok || !inside.Focused {
			t.Fatalf("expected focus on Inside b button, got %+v", inside)
		}

		// Externally remove focused row b.
		files = files[:1]
		snapshot.Set(files)
		tt.Frame()
		header, ok := tt.AccessByRole(ui.RoleButton, "1 changed file")
		if !ok || !header.Focused {
			t.Fatalf("deleting focused row did not recover focus to card header: %+v", header)
		}
		// Verify next Tab reaches remaining row a cleanly.
		tt.Key(0, ui.KeyTab)
		rowA, ok := tt.AccessByRole(ui.RoleButton, "a.go")
		if !ok || !rowA.Focused {
			t.Fatalf("Tab after focus recovery did not move to remaining row a: %+v", rowA)
		}
	})

	t.Run("fold focused row behind VisibleLimit recovers to toggle and allows Escape", func(t *testing.T) {
		state := diffviewer.TurnChangesState{Expanded: true, ShowAll: true}
		files := make([]diffviewer.FileChange, 6)
		for i := range files {
			files[i] = diffviewer.FileChange{
				ID:    fmt.Sprintf("f-%d", i+1),
				Path:  fmt.Sprintf("pkg/file_%02d.go", i+1),
				Stats: diffviewer.DiffCounts{Added: 1, Status: diffviewer.StatsComplete},
			}
		}
		tt := reducedTester(t, func() {
			diffviewer.TurnChanges(&state, files, diffviewer.TurnChangesOptions{
				VisibleLimit: 2,
				OnOpenDiff:   func(diffviewer.FileChange) {},
			})
		}, 600, 480)
		tt.SetLocale("en")

		// Focus file_05.go via Tab (header + 4 rows*(trigger + openDiff) + row 5 trigger).
		for range 12 {
			tt.Key(0, ui.KeyTab)
			if r, ok := tt.AccessByRole(ui.RoleButton, "file_05.go"); ok && r.Focused {
				break
			}
		}
		r5, ok := tt.AccessByRole(ui.RoleButton, "file_05.go")
		if !ok || !r5.Focused {
			t.Fatalf("failed to focus file_05.go: %+v", r5)
		}

		// Externally fold overflow rows back to VisibleLimit.
		state.ShowAll = false
		state.Refresh()
		tt.Frame()
		toggle, ok := tt.AccessByRole(ui.RoleButton, "Show 4 more files")
		if !ok || !toggle.Focused {
			t.Fatalf("folding focused row did not recover focus to Show more toggle: %+v", toggle)
		}
		// Escape from focused toggle collapses the card and focuses header.
		tt.Key(0, ui.KeyEscape)
		if state.Expanded {
			t.Fatal("Escape after fold focus recovery did not collapse card")
		}
		header, _ := tt.AccessByRole(ui.RoleButton, "6 changed files")
		if !header.Focused {
			t.Fatalf("Escape did not return focus to header: %+v", header)
		}
	})

	t.Run("deleting unfocused row does not steal external focus", func(t *testing.T) {
		state := diffviewer.TurnChangesState{Expanded: true}
		files := []diffviewer.FileChange{
			{ID: "a", Path: "pkg/a.go", Stats: diffviewer.DiffCounts{Added: 1, Status: diffviewer.StatsComplete}},
			{ID: "b", Path: "pkg/b.go", Stats: diffviewer.DiffCounts{Added: 2, Status: diffviewer.StatsComplete}},
		}
		snapshot := ui.NewSignalFunc(files, nil)
		tt := reducedTester(t, func() {
			ui.Column().Style(st.Width(st.Fill)).Style(st.Gap(8)).Children(func() {
				ui.Button("Outside action")
				diffviewer.TurnChanges(&state, snapshot.Get, diffviewer.TurnChangesOptions{
					OnOpenDiff: func(diffviewer.FileChange) {},
				})
			})
		}, 600, 320)
		tt.SetLocale("en")

		// Focus row b first, then move focus explicitly to Outside action.
		for range 8 {
			tt.Key(0, ui.KeyTab)
			if r, ok := tt.AccessByRole(ui.RoleButton, "b.go"); ok && r.Focused {
				break
			}
		}
		if err := tt.Click("Outside action"); err != nil {
			t.Fatal(err)
		}
		// Deleting row b while focus is outside must not steal focus back.
		files = files[:1]
		snapshot.Set(files)
		tt.Frame()
		outBtn, ok := tt.AccessByRole(ui.RoleButton, "Outside action")
		if !ok || !outBtn.Focused {
			t.Fatalf("external focus was stolen after deleting unfocused row: %+v", outBtn)
		}
	})
}

func TestTurnChangesTruncatedSingleSegmentDirTooltipAndRTL(t *testing.T) {
	longPath := "monolithic_super_long_directory_segment_without_any_slashes_at_all/item.go"
	state := diffviewer.TurnChangesState{Expanded: true}
	files := []diffviewer.FileChange{
		{
			ID:    "long-dir",
			Path:  longPath,
			Kind:  diffviewer.FileAdded,
			Stats: diffviewer.DiffCounts{Added: 12, Deleted: 0, Status: diffviewer.StatsComplete},
			Diff:  sampleUnifiedDiff("", "package item\n"),
		},
	}

	tt := reducedTester(t, func() {
		diffviewer.TurnChanges(&state, files, diffviewer.TurnChangesOptions{
			OnOpenDiff: func(diffviewer.FileChange) {},
		})
	}, 360, 220)
	tt.SetLocale("en")
	tt.Frame()

	row, ok := tt.AccessByRole(ui.RoleButton, "item.go")
	if !ok {
		t.Fatal("item.go row missing")
	}
	tt.MoveTo(ui.Point{X: row.Bounds.X + 40, Y: row.Bounds.Y + row.Bounds.H/2})
	tt.Advance(time.Second)
	if !tt.HasText(longPath) {
		t.Fatal("truncated single-segment directory row did not show full path tooltip on hover")
	}

	// Verify RTL direction across expanded header + inline preview with zero idle frames.
	rtlState := diffviewer.TurnChangesState{Expanded: true}
	builds := 0
	ttRTL := reducedTester(t, func() {
		builds++
		ui.Column().Direction(ui.RightToLeft).Style(st.Width(st.Fill)).Children(func() {
			diffviewer.TurnChanges(&rtlState, files, diffviewer.TurnChangesOptions{
				OnOpenDiff: func(diffviewer.FileChange) {},
				OnOpenFile: func(diffviewer.FileChange) {},
			})
		})
	}, 480, 380)
	ttRTL.SetLocale("en")
	ttRTL.Frame()
	if err := ttRTL.Click("item.go"); err != nil {
		t.Fatal(err)
	}
	if !rtlState.FileExpanded("long-dir") {
		t.Fatal("clicking row in RTL direction did not expand inline preview")
	}
	before := builds
	ttRTL.Advance(time.Minute)
	if builds != before || ttRTL.FrameRequested() {
		t.Fatalf("RTL expanded card started idle work: before=%d after=%d pending=%t", before, builds, ttRTL.FrameRequested())
	}
}

func TestTurnPreviewRebindsVisibleRenderers(t *testing.T) {
	for _, slot := range []string{"separator", "find", "line"} {
		t.Run(slot, func(t *testing.T) {
			body := strings.Repeat("context\n", 26)
			d := &editor.DiffState{Old: editor.NewBuffer("before\n" + body + "old"), New: editor.NewBuffer("after\n" + body + "new"), ContextLines: 2}
			rev := ui.NewSignal(uint64(0))
			files := []diffviewer.FileChange{{ID: "a", Path: "file", Diff: d}}
			state := diffviewer.TurnChangesState{Expanded: true, ExpandedFile: map[string]bool{"a": true}}
			var input *ui.Signal[string]
			var field ui.Element
			builds := 0
			set := func(name string) {
				switch slot {
				case "separator":
					d.RenderSeparator = func(el ui.Element, s *editor.DiffSeparator) {
						builds++
						ui.Text(name)
					}
				case "find":
					d.RenderFindBar = func(el ui.Element, f *editor.FindBar) {
						builds++
						input = f.Query()
						ui.Text(name)
						field = f.QueryInput(ui.TextInput(input)).Element
					}
				case "line":
					d.RenderGoToLine = func(el ui.Element, g *editor.GoToLineBar) {
						builds++
						input = g.Text()
						ui.Text(name)
						field = g.Input(ui.TextInput(input)).Element
					}
				}
			}
			set("first renderer")
			tt := reducedTester(t, func() {
				diffviewer.TurnChanges(&state, files, diffviewer.TurnChangesOptions{Revision: rev.Get, PreviewHeight: 240})
			}, 800, 520)
			old, ok := tt.AccessByRole(ui.RoleTextField, "Old text")
			if !ok {
				t.Fatal("preview missing")
			}
			from := ui.Point{X: old.Bounds.X + old.Bounds.W + .5, Y: old.Bounds.Y + 10}
			tt.Drag(from, ui.Point{X: from.X + 40, Y: from.Y})
			pane, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
			if pane.Bounds.W <= old.Bounds.W {
				t.Fatal("preview split did not move")
			}
			if slot != "separator" {
				focusNativeCode(t, tt, "New text")
				if slot == "find" {
					tt.Key(ui.Ctrl, ui.KeyF)
				} else {
					tt.Key(ui.Ctrl, ui.KeyG)
				}
				tt.Type("2")
				if input == nil || input.Peek() != "2" {
					t.Fatal("missing panel input")
				}
			}
			if !tt.HasText("first renderer") {
				t.Fatalf("initial renderer missing: %v", tt.Texts())
			}
			start, pending := builds, input
			set("next renderer")
			rev.Set(1)
			tt.Frame()
			if !tt.HasText("next renderer") || tt.HasText("first renderer") || builds <= start {
				t.Errorf("replacement not visible: %v", tt.Texts())
			}
			if input != pending || input != nil && (input.Peek() != "2" || !field.Focused()) {
				t.Error("replacing panel contents lost its input")
			}
			next, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
			if pane.Bounds != next.Bounds || d.SplitPercent != 0 {
				t.Errorf("preview split changed from %+v to %+v, source %g", pane.Bounds, next.Bounds, d.SplitPercent)
			}
			start = builds
			rev.Set(2)
			tt.Frame()
			if builds != start {
				t.Error("unchanged renderer rebuilt")
			}
			d.SplitPercent = 64
			d.RenderSeparator, d.RenderFindBar, d.RenderGoToLine = nil, nil, nil
			rev.Set(3)
			tt.Frame()
			reset, _ := tt.AccessByRole(ui.RoleTextField, "Old text")
			if tt.HasText("next renderer") || reset.Bounds.W <= next.Bounds.W {
				t.Fatalf("preview ignored the host reset: %+v, %v", reset.Bounds, tt.Texts())
			}
		})
	}
}

func TestTurnPreviewUsesCurrentMountedSourceHooks(t *testing.T) {
	d := &editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer("after")}
	set := func(label string) {
		d.RenderFindBar = func(_ ui.Element, f *editor.FindBar) {
			ui.Text(label)
			f.QueryInput(ui.TextInput(f.Query()))
		}
	}
	set("first search")
	main := ui.NewSignal(true)
	rev := ui.NewSignal(uint64(0))
	state := diffviewer.TurnChangesState{Expanded: true, ExpandedFile: map[string]bool{"file": true}}
	tt := reducedTester(t, func() {
		ui.Column().Style(st.Width(st.Fill)).Children(func() {
			ui.Show(main, func() {
				diffviewer.DiffViewer(d, diffviewer.Options{Height: 140})
			})
			diffviewer.TurnChanges(&state, []diffviewer.FileChange{{ID: "file", Path: "file", Diff: d}},
				diffviewer.TurnChangesOptions{PreviewHeight: 160, Revision: rev.Get})
		})
	}, 770, 600)
	var preview ui.Rect
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTextField && a.Name == "New text" && a.Bounds.Y > preview.Y {
			preview = a.Bounds
		}
	}
	if preview.Empty() {
		t.Fatal("missing comparison")
	}
	tt.ClickAt(ui.Point{X: preview.X + 80, Y: preview.Y + 12})
	tt.Key(ui.Ctrl, ui.KeyF)
	if !tt.HasText("first search") {
		t.Fatal("preview did not use the source renderer")
	}
	set("updated search")
	rev.Set(1)
	tt.Frame()
	if tt.HasText("first search") || !tt.HasText("updated search") {
		t.Fatal("mounted source masked a new host callback")
	}
	main.Set(false)
	tt.Frame()
	rev.Set(2)
	tt.Frame()
	if d.RenderFindBar == nil || d.RenderGoToLine != nil || d.RenderSeparator != nil || !tt.HasText("updated search") {
		t.Fatal("releasing the main viewer affected the preview or host hooks")
	}
}

func TestTurnChangesExpandedFooterSingleAction(t *testing.T) {
	file := diffviewer.FileChange{
		ID: "viewer", Path: "ui/diffviewer/viewer.go", Kind: diffviewer.FileModified,
		Stats: diffviewer.DiffCounts{Added: 1, Status: diffviewer.StatsComplete},
		Diff:  sampleUnifiedDiff("old\n", "new\n"),
	}
	for _, tc := range []struct {
		name, present, absent string
		set                   func(*diffviewer.TurnChangesOptions, func(diffviewer.FileChange))
	}{
		{"only-open-diff", "Open full diff", "Open file", func(o *diffviewer.TurnChangesOptions, fn func(diffviewer.FileChange)) { o.OnOpenDiff = fn }},
		{"only-open-file", "Open file", "Open full diff", func(o *diffviewer.TurnChangesOptions, fn func(diffviewer.FileChange)) { o.OnOpenFile = fn }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := diffviewer.TurnChangesState{Expanded: true, ExpandedFile: map[string]bool{file.ID: true}}
			var hits []string
			var opts diffviewer.TurnChangesOptions
			tc.set(&opts, func(f diffviewer.FileChange) { hits = append(hits, f.Path) })
			tt := reducedTester(t, func() { diffviewer.TurnChanges(&state, []diffviewer.FileChange{file}, opts) }, 680, 420)
			tt.SetLocale("en")
			if _, ok := tt.AccessByRole(ui.RoleButton, tc.absent); ok {
				t.Fatalf("%q rendered when its callback is nil", tc.absent)
			}
			if err := tt.Click(tc.present); err != nil || !slices.Equal(hits, []string{file.Path}) {
				t.Fatalf("%s click err=%v hits=%v", tc.name, err, hits)
			}
		})
	}
}
