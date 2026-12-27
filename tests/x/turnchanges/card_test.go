package turnchanges_test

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
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/turnchanges"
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

func TestCardDefaultCollapsedTotalsAndIdle(t *testing.T) {
	var state turnchanges.State
	files := []turnchanges.FileChange{
		{
			ID:    "a",
			Path:  "ui/diffviewer/viewer.go",
			Kind:  turnchanges.FileModified,
			Stats: diffviewer.DiffCounts{Added: 14, Deleted: 4, Status: diffviewer.StatsComplete},
		},
		{
			ID:    "b",
			Path:  "x/turnchanges/card.go",
			Kind:  turnchanges.FileAdded,
			Stats: diffviewer.DiffCounts{Added: 5, Deleted: 2, Status: diffviewer.StatsComplete},
		},
		{
			ID:    "c",
			Path:  "assets/preview.png",
			Kind:  turnchanges.FileAdded,
			Stats: diffviewer.DiffCounts{Status: diffviewer.StatsBinary},
		},
	}

	builds := 0
	tt := reducedTester(t, func() {
		builds++
		turnchanges.Card(&state, files, turnchanges.Options{})
	}, 620, 260)
	tt.SetLocale("en")

	header, ok := tt.AccessByRole(ui.RoleButton, "3 changed files")
	if !ok {
		t.Fatal("collapsed summary header button missing")
	}
	if header.Expanded {
		t.Fatal("zero-value turnchanges.State should start collapsed")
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

func TestCardTotalHonestyAndSaturation(t *testing.T) {
	cases := []struct {
		name  string
		files []turnchanges.FileChange
		want  string
	}{
		{
			name: "partial lowers bound",
			files: []turnchanges.FileChange{
				{Path: "a.go", Stats: diffviewer.DiffCounts{Added: 10, Deleted: 1, Status: diffviewer.StatsComplete}},
				{Path: "b.go", Stats: diffviewer.DiffCounts{Added: 5, Deleted: 2, Status: diffviewer.StatsPartial}},
			},
			want: "≥ +15 −3",
		},
		{
			name: "pending with counted becomes partial",
			files: []turnchanges.FileChange{
				{Path: "a.go", Stats: diffviewer.DiffCounts{Added: 8, Deleted: 0, Status: diffviewer.StatsComplete}},
				{Path: "b.go", Stats: diffviewer.DiffCounts{Status: diffviewer.StatsPending}},
			},
			want: "≥ +8 −0",
		},
		{
			name: "binary only",
			files: []turnchanges.FileChange{
				{Path: "logo.png", Stats: diffviewer.DiffCounts{Status: diffviewer.StatsBinary}},
			},
			want: "Binary",
		},
		{
			name: "pending only",
			files: []turnchanges.FileChange{
				{Path: "a.go", Stats: diffviewer.DiffCounts{Status: diffviewer.StatsPending}},
			},
			want: "Counting",
		},
		{
			name: "uint64 saturates as partial lower bound",
			files: []turnchanges.FileChange{
				{Path: "a.go", Stats: diffviewer.DiffCounts{Added: math.MaxUint64 - 2, Deleted: 1, Status: diffviewer.StatsComplete}},
				{Path: "b.go", Stats: diffviewer.DiffCounts{Added: 10, Deleted: 2, Status: diffviewer.StatsComplete}},
			},
			want: fmt.Sprintf("≥ +%d −3", uint64(math.MaxUint64)),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state turnchanges.State
			tt := reducedTester(t, func() {
				turnchanges.Card(&state, tc.files, turnchanges.Options{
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

func TestCardExpandRowPreviewTrailingActionsAndFallback(t *testing.T) {
	var state turnchanges.State
	viewerDiff := sampleUnifiedDiff(
		"package sample\n\nconst Timeout = 10\n",
		"package sample\n\nconst Timeout = 30\nconst Retries = 3\n",
	)
	files := []turnchanges.FileChange{
		{
			ID:    "viewer",
			Path:  "ui/diffviewer/viewer.go",
			Kind:  turnchanges.FileModified,
			Stats: diffviewer.DiffCounts{Added: 2, Deleted: 1, Status: diffviewer.StatsComplete},
			Diff:  viewerDiff,
		},
		{
			ID:           "renamed",
			Path:         "x/turnchanges/card.go",
			PreviousPath: "x/turnchanges/summary.go",
			Kind:         turnchanges.FileRenamed,
			Stats:        diffviewer.DiffCounts{Added: 18, Deleted: 0, Status: diffviewer.StatsComplete},
		},
		{
			ID:    "deleted",
			Path:  "ui/diffviewer/legacy.go",
			Kind:  turnchanges.FileDeleted,
			Stats: diffviewer.DiffCounts{Added: 0, Deleted: 12, Status: diffviewer.StatsComplete},
		},
		{
			ID:    "binary",
			Path:  "assets/icon.png",
			Kind:  turnchanges.FileAdded,
			Stats: diffviewer.DiffCounts{Status: diffviewer.StatsBinary},
		},
	}

	var openedDiff, openedFile []string
	openAllCount := 0

	tt := reducedTester(t, func() {
		turnchanges.Card(&state, files, turnchanges.Options{
			OnOpenDiff: func(f turnchanges.FileChange) { openedDiff = append(openedDiff, f.Path) },
			OnOpenFile: func(f turnchanges.FileChange) { openedFile = append(openedFile, f.Path) },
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
	renamedRow, ok := tt.AccessByRole(ui.RoleButton, "card.go")
	if !ok {
		t.Fatal("card.go row missing")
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

func TestCardVisibleLimitFolding(t *testing.T) {
	state := turnchanges.State{Expanded: true}
	files := make([]turnchanges.FileChange, 12)
	for i := range files {
		files[i] = turnchanges.FileChange{
			ID:    fmt.Sprintf("f-%d", i),
			Path:  fmt.Sprintf("internal/mod/file_%02d.go", i+1),
			Stats: diffviewer.DiffCounts{Added: uint64(i + 1), Deleted: 1, Status: diffviewer.StatsComplete},
		}
	}

	tt := reducedTester(t, func() {
		turnchanges.Card(&state, files, turnchanges.Options{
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

func TestCardKeyboardLayeredEscape(t *testing.T) {
	var state turnchanges.State
	previewClicked := false
	files := []turnchanges.FileChange{
		{
			ID:    "one",
			Path:  "x/turnchanges/card.go",
			Stats: diffviewer.DiffCounts{Added: 12, Deleted: 3, Status: diffviewer.StatsComplete},
		},
	}

	tt := reducedTester(t, func() {
		turnchanges.Card(&state, files, turnchanges.Options{
			RenderPreview: func(f turnchanges.FileChange) {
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
	rowBtn, _ := tt.AccessByRole(ui.RoleButton, "card.go")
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

func TestCardAppearancesDisabledHiddenAndNarrow(t *testing.T) {
	files := []turnchanges.FileChange{
		{
			Path:  "internal\\gallery\\nested\\very\\deep\\component_controller.go",
			Kind:  turnchanges.FileAdded,
			Stats: diffviewer.DiffCounts{Added: 120, Deleted: 0, Status: diffviewer.StatsComplete},
			Diff:  sampleUnifiedDiff("", "package nested\n\nfunc Ready() bool { return true }\n"),
		},
		{
			Path:  "README.md",
			Kind:  turnchanges.FileModified,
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
				state := turnchanges.State{Expanded: true}
				app := theme.NewAppearance(opt)
				builds := 0
				tt := reducedTester(t, func() {
					builds++
					ui.Themed(app.Theme).Style(st.Width(st.Fill)).Children(func() {
						turnchanges.Card(&state, files, turnchanges.Options{
							HideFileIcons: hideIcons,
							OnOpenDiff:    func(turnchanges.FileChange) {},
							OnOpenFile:    func(turnchanges.FileChange) {},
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
		var state turnchanges.State
		tt := reducedTester(t, func() {
			ui.Column().Disabled(true).Children(func() {
				turnchanges.Card(&state, files, turnchanges.Options{})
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
		threeFiles := append(append([]turnchanges.FileChange(nil), files...), turnchanges.FileChange{
			ID:    "third",
			Path:  "x/turnchanges/third.go",
			Stats: diffviewer.DiffCounts{Added: 4, Deleted: 0, Status: diffviewer.StatsComplete},
		})
		tt := reducedTester(t, func() {
			ui.Column().Style(st.Width(st.Fill)).Style(st.Gap(8)).Children(func() {
				turnchanges.Card(&turnchanges.State{}, []turnchanges.FileChange(nil), turnchanges.Options{})
				turnchanges.Card(nil, threeFiles, turnchanges.Options{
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

func TestCardFullBleedRowHoverAndConditionalTooltip(t *testing.T) {
	state := turnchanges.State{Expanded: true}
	files := []turnchanges.FileChange{
		{
			ID:    "complete",
			Path:  "ui/diffviewer/viewer.go",
			Kind:  turnchanges.FileModified,
			Stats: diffviewer.DiffCounts{Added: 12, Deleted: 5, Status: diffviewer.StatsComplete},
			Diff:  sampleUnifiedDiff("a\n", "b\n"),
		},
		{
			ID:           "renamed",
			Path:         "x/turnchanges/card.go",
			PreviousPath: "x/turnchanges/summary.go",
			Kind:         turnchanges.FileRenamed,
			Stats:        diffviewer.DiffCounts{Added: 42, Deleted: 0, Status: diffviewer.StatsComplete},
		},
	}

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := app.Tokens()
	tt := reducedTester(t, func() {
		ui.Themed(app.Theme).Style(st.Width(st.Fill)).Children(func() {
			turnchanges.Card(&state, files, turnchanges.Options{
				OnOpenDiff: func(turnchanges.FileChange) {},
				OnOpenFile: func(turnchanges.FileChange) {},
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

	if tip, ok := tt.AccessByRole(ui.RoleTooltip, files[0].Path); ok && !tip.Offscreen {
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
	tt.MoveTo(ui.Point{})
	tt.Advance(time.Second)
	tt.Resize(220, 260)
	tt.Frame()
	tt.Frame()
	row, ok = tt.AccessByRole(ui.RoleButton, "viewer.go")
	if !ok {
		t.Fatal("narrow viewer.go row missing")
	}
	tt.MoveTo(ui.Point{X: row.Bounds.X + 40, Y: row.Bounds.Center().Y})
	tt.Advance(time.Second)
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, files[0].Path); !ok || tip.Offscreen {
		t.Fatalf("missing full path tooltip for clipped row: %v", tt.Texts())
	}
	tt.Resize(620, 260)
	tt.Frame()
	tt.Advance(time.Second)
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok && !tip.Offscreen {
		t.Fatalf("widened row kept tooltip: %+v", tip)
	}
}

func TestCardBadgePlacementAndTintConcentration(t *testing.T) {
	files := []turnchanges.FileChange{
		{
			ID:    "added",
			Path:  "x/turnchanges/row.go",
			Kind:  turnchanges.FileAdded,
			Stats: diffviewer.DiffCounts{Added: 128, Deleted: 0, Status: diffviewer.StatsComplete},
		},
		{
			ID:           "renamed",
			Path:         "internal/panels/diff_summary_card.go",
			PreviousPath: "internal/panels/changes_box.go",
			Kind:         turnchanges.FileRenamed,
			Stats:        diffviewer.DiffCounts{Added: 19, Deleted: 7, Status: diffviewer.StatsComplete},
		},
	}

	// Verify single-letter A / R markers sit in a fixed right-hand column
	// strictly between the line statistics and trailing icon actions, keeping
	// the left filename + directory reading flow uninterrupted.
	state := turnchanges.State{Expanded: true}
	tt := reducedTester(t, func() {
		turnchanges.Card(&state, files, turnchanges.Options{
			OnOpenDiff: func(turnchanges.FileChange) {},
		})
	}, 680, 220)
	tt.SetLocale("en")
	tt.Frame()

	rowRect, okRow := tt.Find("row.go")
	dirRect, okDir := tt.Find("x/turnchanges")
	statsRect, okStats := tt.Find("+128")
	badgeRect, okBadge := tt.Find("A")
	openDiffBtn, okOpenDiff := tt.AccessByRole(ui.RoleButton, "Open full diff · row.go")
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
		s := turnchanges.State{Expanded: true}
		ttTint := reducedTester(t, func() {
			builds++
			ui.Themed(app.Theme).Style(st.Width(st.Fill)).Children(func() {
				turnchanges.Card(&s, files, turnchanges.Options{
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
	sHidden := turnchanges.State{Expanded: true}
	ttHidden := reducedTester(t, func() {
		turnchanges.Card(&sHidden, files, turnchanges.Options{
			HideKindBadges: true,
			OnOpenDiff:     func(turnchanges.FileChange) {},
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
	modOnly := []turnchanges.FileChange{
		{
			ID:    "mod",
			Path:  "x/turnchanges/row.go",
			Kind:  turnchanges.FileModified,
			Stats: diffviewer.DiffCounts{Added: 128, Deleted: 0, Status: diffviewer.StatsComplete},
		},
	}
	sMod := turnchanges.State{Expanded: true}
	ttMod := reducedTester(t, func() {
		turnchanges.Card(&sMod, modOnly, turnchanges.Options{
			OnOpenDiff: func(turnchanges.FileChange) {},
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

func TestCardClearsIdentitiesAndRestoresExpandedFile(t *testing.T) {
	oldPath := strings.Repeat("p", 4096)
	storage := weak.Make(unsafe.StringData(oldPath))
	files := []turnchanges.FileChange{{ID: "source", Path: "source.go", PreviousPath: oldPath}}
	s := turnchanges.State{Expanded: true, ExpandedFile: map[string]bool{"source": true}}
	snapshot := ui.NewSignalFunc(files, nil)
	tt := reducedTester(t, func() {
		turnchanges.Card(&s, snapshot.Get, turnchanges.Options{
			RenderPreview: func(f turnchanges.FileChange) { ui.Text("preview " + f.Path) },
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
	files = []turnchanges.FileChange{{ID: "source", Path: "renamed.go"}}
	snapshot.Set(files)
	tt.Frame()
	if !s.FileExpanded("source") || !tt.HasText("preview renamed.go") {
		t.Fatal("restored file lost its host disclosure state")
	}
}

func TestCardDuplicateIdentityReorderAndMidPressSwap(t *testing.T) {
	state := turnchanges.State{Expanded: true}
	files := []turnchanges.FileChange{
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
		turnchanges.Card(&state, snapshot.Get, turnchanges.Options{
			RenderPreview: func(f turnchanges.FileChange) {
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

func TestCardFocusRecoveryOnDeleteAndFold(t *testing.T) {
	t.Run("delete focused preview row recovers to neighbor", func(t *testing.T) {
		state := turnchanges.State{Expanded: true}
		files := []turnchanges.FileChange{
			{ID: "a", Path: "pkg/a.go", Stats: diffviewer.DiffCounts{Added: 1, Status: diffviewer.StatsComplete}},
			{ID: "b", Path: "pkg/b.go", Stats: diffviewer.DiffCounts{Added: 2, Status: diffviewer.StatsComplete}},
		}
		snapshot := ui.NewSignalFunc(files, nil)
		tt := reducedTester(t, func() {
			turnchanges.Card(&state, snapshot.Get, turnchanges.Options{
				RenderPreview: func(f turnchanges.FileChange) {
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
		rowA, ok := tt.AccessByRole(ui.RoleButton, "a.go")
		if !ok || !rowA.Focused {
			t.Fatalf("deleting focused row did not move focus to remaining row a: %+v", rowA)
		}
	})

	t.Run("fold focused row behind VisibleLimit recovers to toggle and allows Escape", func(t *testing.T) {
		state := turnchanges.State{Expanded: true, ShowAll: true}
		files := make([]turnchanges.FileChange, 6)
		for i := range files {
			files[i] = turnchanges.FileChange{
				ID:    fmt.Sprintf("f-%d", i+1),
				Path:  fmt.Sprintf("pkg/file_%02d.go", i+1),
				Stats: diffviewer.DiffCounts{Added: 1, Status: diffviewer.StatsComplete},
			}
		}
		tt := reducedTester(t, func() {
			turnchanges.Card(&state, files, turnchanges.Options{
				VisibleLimit: 2,
				OnOpenDiff:   func(turnchanges.FileChange) {},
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
		state := turnchanges.State{Expanded: true}
		files := []turnchanges.FileChange{
			{ID: "a", Path: "pkg/a.go", Stats: diffviewer.DiffCounts{Added: 1, Status: diffviewer.StatsComplete}},
			{ID: "b", Path: "pkg/b.go", Stats: diffviewer.DiffCounts{Added: 2, Status: diffviewer.StatsComplete}},
		}
		snapshot := ui.NewSignalFunc(files, nil)
		tt := reducedTester(t, func() {
			ui.Column().Style(st.Width(st.Fill)).Style(st.Gap(8)).Children(func() {
				ui.Button("Outside action")
				turnchanges.Card(&state, snapshot.Get, turnchanges.Options{
					OnOpenDiff: func(turnchanges.FileChange) {},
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

func TestCardTruncatedSingleSegmentDirTooltipAndRTL(t *testing.T) {
	longPath := "monolithic_super_long_directory_segment_without_any_slashes_at_all/item.go"
	state := turnchanges.State{Expanded: true}
	files := []turnchanges.FileChange{
		{
			ID:    "long-dir",
			Path:  longPath,
			Kind:  turnchanges.FileAdded,
			Stats: diffviewer.DiffCounts{Added: 12, Deleted: 0, Status: diffviewer.StatsComplete},
			Diff:  sampleUnifiedDiff("", "package item\n"),
		},
	}

	tt := reducedTester(t, func() {
		turnchanges.Card(&state, files, turnchanges.Options{
			OnOpenDiff: func(turnchanges.FileChange) {},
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
	rtlState := turnchanges.State{Expanded: true}
	builds := 0
	ttRTL := reducedTester(t, func() {
		builds++
		ui.Column().Direction(ui.RightToLeft).Style(st.Width(st.Fill)).Children(func() {
			turnchanges.Card(&rtlState, files, turnchanges.Options{
				OnOpenDiff: func(turnchanges.FileChange) {},
				OnOpenFile: func(turnchanges.FileChange) {},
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

func TestCardExpandedFooterSingleAction(t *testing.T) {
	file := turnchanges.FileChange{
		ID: "viewer", Path: "ui/diffviewer/viewer.go", Kind: turnchanges.FileModified,
		Stats: diffviewer.DiffCounts{Added: 1, Status: diffviewer.StatsComplete},
		Diff:  sampleUnifiedDiff("old\n", "new\n"),
	}
	for _, tc := range []struct {
		name, present, absent string
		set                   func(*turnchanges.Options, func(turnchanges.FileChange))
	}{
		{"only-open-diff", "Open full diff", "Open file", func(o *turnchanges.Options, fn func(turnchanges.FileChange)) { o.OnOpenDiff = fn }},
		{"only-open-file", "Open file", "Open full diff", func(o *turnchanges.Options, fn func(turnchanges.FileChange)) { o.OnOpenFile = fn }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := turnchanges.State{Expanded: true, ExpandedFile: map[string]bool{file.ID: true}}
			var hits []string
			var opts turnchanges.Options
			tc.set(&opts, func(f turnchanges.FileChange) { hits = append(hits, f.Path) })
			tt := reducedTester(t, func() { turnchanges.Card(&state, []turnchanges.FileChange{file}, opts) }, 680, 420)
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

func TestCardProposalsAndEquivalentSnapshots(t *testing.T) {
	d := sampleUnifiedDiff("before", "after")
	files := []turnchanges.FileChange{{ID: "src", Path: "source.go", Diff: d}}
	snapshots := ui.NewSignalFunc(files, nil)
	state := turnchanges.State{Expanded: true, ExpandedFile: map[string]bool{"other": true}}
	requests, builds := 0, 0
	tt := testkit.New(t, func() {
		motion.Adopt(motion.Policy{ReduceMotion: true})
		turnchanges.Card(&state, snapshots.Get, turnchanges.Options{
			RenderPreview: func(f turnchanges.FileChange) { builds++; ui.Text("preview " + f.Path) },
			OnStateChange: func(next turnchanges.State) {
				requests++
				if state.FileExpanded("src") || !next.FileExpanded("src") {
					t.Fatal("proposal mutated the original map")
				}
				if requests == 1 {
					next.CollapseFiles()
					return
				}
				state = next
				state.Refresh()
				ui.Flush()
				snapshots.Set(slices.Clone(files))
			},
		})
	}, testkit.WithSize(600, 420), testkit.WithoutTheme()).Tester
	if err := tt.Click("source.go"); err != nil {
		t.Fatal(err)
	}
	if !state.FileExpanded("other") || builds != 0 {
		t.Fatal("rejected proposal changed a disclosure")
	}
	if err := tt.Click("source.go"); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		snapshots.Set(slices.Clone(files))
		tt.Frame()
	}
	if requests != 2 || builds != 1 || !tt.HasText("preview source.go") {
		t.Fatalf("requests=%d builds=%d texts=%v", requests, builds, tt.Texts())
	}
}

func TestCardSpaceRetiresOnSameBatchDisableAndOwnerChange(t *testing.T) {
	t.Run("same-batch ancestor disable before Space release", func(t *testing.T) {
		var state turnchanges.State
		ancestorDisabled := ui.NewSignal(false)
		armDisable := true
		files := []turnchanges.FileChange{
			{ID: "a", Path: "pkg/a.go", Stats: diffviewer.DiffCounts{Added: 2, Status: diffviewer.StatsComplete}},
		}
		tt := reducedTester(t, func() {
			ui.Column().Style(st.Width(st.Fill)).Disabled(ancestorDisabled).ObserveInput(func(ev ui.InputEvent) {
				if armDisable && ev.Kind == ui.InputKeyUp && ev.Key == ui.KeySpace {
					ancestorDisabled.Set(true)
				}
			}).Children(func() {
				turnchanges.Card(&state, files, turnchanges.Options{})
			})
		}, 520, 260)
		tt.SetLocale("en")

		tt.Key(0, ui.KeyTab)
		if hdr, ok := tt.AccessByRole(ui.RoleButton, "1 changed file"); !ok || !hdr.Focused {
			t.Fatalf("failed to focus header: %+v", hdr)
		}
		tt.KeyPress(0, ui.KeySpace)
		tt.KeyRelease(0, ui.KeySpace)
		if state.Expanded {
			t.Fatal("same-batch ancestor disable before Space release did not block card expansion")
		}
		// Confirm a normal Space press/release expands when not disabled.
		armDisable = false
		ancestorDisabled.Set(false)
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.KeyPress(0, ui.KeySpace)
		tt.KeyRelease(0, ui.KeySpace)
		if !state.Expanded {
			t.Fatal("baseline Space release did not expand enabled card")
		}
	})

	t.Run("direct ancestor disable without frame before Space release", func(t *testing.T) {
		var state turnchanges.State
		ancestorDisabled := ui.NewSignal(false)
		files := []turnchanges.FileChange{
			{ID: "a", Path: "pkg/a.go", Stats: diffviewer.DiffCounts{Added: 2, Status: diffviewer.StatsComplete}},
		}
		tt := reducedTester(t, func() {
			ui.Column().Style(st.Width(st.Fill)).Disabled(ancestorDisabled).Children(func() {
				turnchanges.Card(&state, files, turnchanges.Options{})
			})
		}, 520, 260)
		tt.SetLocale("en")

		tt.Key(0, ui.KeyTab)
		tt.KeyPress(0, ui.KeySpace)
		ancestorDisabled.Set(true)
		tt.KeyRelease(0, ui.KeySpace)
		if state.Expanded {
			t.Fatal("ancestor disable without intermediate frame before Space release did not block card expansion")
		}
	})

	t.Run("disable and re-enable during Space hold retires press", func(t *testing.T) {
		var state turnchanges.State
		ancestorDisabled := ui.NewSignal(false)
		files := []turnchanges.FileChange{
			{ID: "a", Path: "pkg/a.go", Stats: diffviewer.DiffCounts{Added: 2, Status: diffviewer.StatsComplete}},
		}
		tt := reducedTester(t, func() {
			ui.Column().Style(st.Width(st.Fill)).Disabled(ancestorDisabled).Children(func() {
				turnchanges.Card(&state, files, turnchanges.Options{})
			})
		}, 520, 260)
		tt.SetLocale("en")

		tt.Key(0, ui.KeyTab)
		tt.KeyPress(0, ui.KeySpace)
		ancestorDisabled.Set(true)
		tt.Frame()
		ancestorDisabled.Set(false)
		tt.Frame()
		tt.KeyRelease(0, ui.KeySpace)
		if state.Expanded {
			t.Fatal("disabled Space press survived ancestor re-enable")
		}
	})

	t.Run("same-batch file reorder before Space release", func(t *testing.T) {
		state := turnchanges.State{Expanded: true}
		armSwap := true
		files := []turnchanges.FileChange{
			{ID: "a", Path: "pkg/a.go", Stats: diffviewer.DiffCounts{Added: 2, Status: diffviewer.StatsComplete}},
			{ID: "b", Path: "pkg/b.go", Stats: diffviewer.DiffCounts{Added: 3, Status: diffviewer.StatsComplete}},
		}
		snapshot := ui.NewSignalFunc(files, nil)
		tt := reducedTester(t, func() {
			ui.Column().Style(st.Width(st.Fill)).ObserveInput(func(ev ui.InputEvent) {
				if armSwap && ev.Kind == ui.InputKeyUp && ev.Key == ui.KeySpace {
					snapshot.Set([]turnchanges.FileChange{files[1], files[0]})
				}
			}).Children(func() {
				turnchanges.Card(&state, snapshot.Get, turnchanges.Options{
					RenderPreview: func(f turnchanges.FileChange) { ui.Text("preview " + f.Path) },
				})
			})
		}, 560, 320)
		tt.SetLocale("en")

		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyTab)
		if row, ok := tt.AccessByRole(ui.RoleButton, "a.go"); !ok || !row.Focused {
			t.Fatalf("failed to focus a.go row: %+v", row)
		}
		tt.KeyPress(0, ui.KeySpace)
		tt.KeyRelease(0, ui.KeySpace)
		if state.FileExpanded("a") || state.FileExpanded("b") {
			t.Fatalf("same-batch file reorder before Space release toggled row: %v", state.ExpandedFile)
		}
		// Confirm a normal Space press/release on the focused row toggles its preview.
		armSwap = false
		tt.Frame()
		tt.KeyPress(0, ui.KeySpace)
		tt.KeyRelease(0, ui.KeySpace)
		if !state.FileExpanded("a") {
			t.Fatalf("baseline row Space release did not expand a.go: %v", state.ExpandedFile)
		}
	})
}

func TestCardDisclosureFollowsIdentity(t *testing.T) {
	for _, id := range []string{"", "a.go"} {
		a := turnchanges.FileChange{ID: id, Path: "a.go"}
		b := turnchanges.FileChange{ID: "a.go", Path: "b.go"}
		files := ui.NewSignalFunc([]turnchanges.FileChange{a}, nil)
		state := turnchanges.State{Expanded: true, ExpandedFile: map[string]bool{"a.go": true}}
		tt := reducedTester(t, func() {
			turnchanges.Card(&state, files.Get, turnchanges.Options{RenderPreview: func(f turnchanges.FileChange) { ui.Text("preview " + f.Path) }})
		}, 620, 380)
		for i, rows := range [][]turnchanges.FileChange{{a, b}, {b, a}, {a}, {a, b}, {b}} {
			files.Set(rows)
			tt.Frame()
			tt.Frame()
			if tt.HasText("preview b.go") || tt.HasText("preview a.go") != (i < 4) {
				t.Errorf("id=%q step %d: %v", id, i, tt.Texts())
			}
		}
	}
}

func TestRowTypographyScale(t *testing.T) {
	for _, base := range []float32{11, 14, 14.5, 17} {
		ty := func(reading float32) theme.TypographyTokens {
			return theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: base, ReadingSize: reading}}).Tokens().Typography
		}
		a, b := ty(14), ty(19)
		if a.Body == b.Body && (a.Caption != b.Caption || a.Label != b.Label) {
			t.Errorf("sizes %v %v", a, b)
		}
	}
}

func TestControlledDisclosureWithKeyConflict(t *testing.T) {
	a, b := turnchanges.FileChange{Path: "a.go"}, turnchanges.FileChange{ID: "a.go", Path: "b.go"}
	state := turnchanges.State{Expanded: true, ExpandedFile: map[string]bool{"a.go": true}}
	files := ui.NewSignalFunc([]turnchanges.FileChange{a}, nil)
	tt := reducedTester(t, func() {
		turnchanges.Card(&state, files.Get, turnchanges.Options{RenderPreview: func(f turnchanges.FileChange) { ui.Text("preview " + f.Path) }, OnStateChange: func(next turnchanges.State) { state = next; state.Refresh() }})
	}, 620, 380)
	files.Set([]turnchanges.FileChange{a, b})
	tt.Frame()
	if !tt.HasText("preview a.go") || tt.HasText("preview b.go") || !state.FileExpanded("a.go") {
		t.Fatal("controlled state changed on file update")
	}
	if err := tt.Click("a.go"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("preview a.go") || tt.HasText("preview b.go") || len(state.ExpandedFile) != 0 {
		t.Fatal("proposal used stale keys")
	}
}
