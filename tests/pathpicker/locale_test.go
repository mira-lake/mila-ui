package pathpicker_test

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func makeScrollableFS() *fakeFS {
	fs := newFakeFS()
	big := make([]pathpicker.Entry, 40)
	for i := range big {
		big[i] = pathpicker.Entry{Name: fmt.Sprintf("dir-%02d", i), IsDir: true}
	}
	fs.dirs["~/workspaces"] = append(fs.dirs["~/workspaces"], pathpicker.Entry{Name: "big", IsDir: true})
	fs.dirs["~/workspaces/big"] = big
	return fs
}

func TestBrowserLocaleSwitchPreservesWindowAndLocalState(t *testing.T) {
	fs := makeScrollableFS()
	state := pathpicker.NewState("~/workspaces/big")
	defer state.Close()

	rootMounts := 0
	var browserEl ui.Element
	tt := testkit.New(t, func() {
		rootMounts++
		c := ui.Current()
		browserEl = pathpicker.Browser(state, pathpicker.Options{
			HomePath: prop.Str("~"),
			Title: func() string {
				if c.Locale() == "zh-Hans" {
					return "选择文件夹"
				}
				return "Choose Folder"
			},
			ContextSubtitle: func() string {
				if c.Locale() == "zh-Hans" {
					return "远程工作区"
				}
				return "Remote workspace"
			},
			Favorites:         placesOf(pathpicker.Place{Label: "mila-ui", Path: "~/workspaces/mila-ui"}),
			Recent:            placesOf(pathpicker.Place{Label: "big", Path: "~/workspaces/big"}),
			OnLoadDirectory:   fs.load(state),
			OnCreateDirectory: func(pathpicker.CreateRequest) {},
			OnToggleFavorite:  func(string, bool) {},
		})
	}, testkit.WithSize(780, 540), testkit.WithoutTheme()).Tester

	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	if rootMounts != 1 {
		t.Fatalf("initial rootMounts = %d, want 1", rootMounts)
	}

	// Scroll down into the listing and select a deep entry.
	listBox, ok := tt.AccessByRole(ui.RoleList, "~/workspaces/big")
	if !ok {
		t.Fatal("missing directory list")
	}
	for range 8 {
		tt.Scroll(listBox.Bounds.Center(), 0, 120)
	}
	tt.Frame()
	targetRow, ok := tt.AccessByRole(ui.RoleListItem, "dir-28")
	if !ok {
		t.Fatalf("expected scrolled row dir-28 in view; texts=%v", tt.Texts())
	}
	tt.ClickAt(targetRow.Bounds.Center())
	tt.Frame()

	rowBefore, ok := tt.AccessByRole(ui.RoleListItem, "dir-28")
	if !ok || !rowBefore.Selected {
		t.Fatalf("dir-28 not selected before locale switch: ok=%t selected=%t", ok, rowBefore.Selected)
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "dir-00"); ok {
		t.Fatal("expected dir-00 to remain scrolled above the viewport")
	}
	if !tt.HasText("Choose Folder") || !tt.HasText("Remote workspace") {
		t.Fatalf("missing English title/subtitle: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Path breadcrumb"); !ok {
		t.Fatal("missing English breadcrumb navigation label")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "New Folder"); !ok {
		t.Fatal("missing English New Folder button")
	}
	madeBefore := tt.Stats().Made

	// Switch to zh-Hans without opening any popup: zero rebuilds, local state preserved.
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if rootMounts != 1 {
		t.Fatalf("SetLocale(\"zh-Hans\") rebuilt window root: rootMounts=%d, want 1", rootMounts)
	}
	if !browserEl.Valid() {
		t.Fatal("browser root element became invalid after locale switch")
	}
	if got := tt.Stats().Made; got != madeBefore {
		t.Fatalf("SetLocale(\"zh-Hans\") rebuilt browser nodes: made %d -> %d", madeBefore, got)
	}
	if state.CurrentPath() != "~/workspaces/big" || state.SelectedPath() != "~/workspaces/big/dir-28" {
		t.Fatalf("lost state across locale switch: dir=%q sel=%q", state.CurrentPath(), state.SelectedPath())
	}
	rowAfter, ok := tt.AccessByRole(ui.RoleListItem, "dir-28")
	if !ok || !rowAfter.Selected {
		t.Fatalf("dir-28 lost selection/visibility after locale switch: ok=%t selected=%t", ok, rowAfter.Selected)
	}
	if math.Abs(float64(rowAfter.Bounds.Y-rowBefore.Bounds.Y)) > 1 {
		t.Fatalf("list scroll position shifted on locale switch: y %.1f -> %.1f", rowBefore.Bounds.Y, rowAfter.Bounds.Y)
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "dir-00"); ok {
		t.Fatal("locale switch reset list scroll back to top")
	}
	if !tt.HasText("选择文件夹") || !tt.HasText("远程工作区") {
		t.Fatalf("title/subtitle did not localize to zh-Hans: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "当前路径导航"); !ok {
		t.Fatal("breadcrumb label did not localize to zh-Hans")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "新建文件夹"); !ok {
		t.Fatal("New Folder button did not localize to zh-Hans")
	}
	if !tt.HasText("快捷入口") || !tt.HasText("收藏夹") || !tt.HasText("最近目录") {
		t.Fatalf("places rail headings did not localize to zh-Hans: %v", tt.Texts())
	}
	if !tt.HasText("目标路径") {
		t.Fatalf("footer target label did not localize to zh-Hans: %v", tt.Texts())
	}

	// Open the help popover in zh-Hans, switch back to English, and verify live translation without window rebuild.
	if err := tt.Click("路径导航与快捷键"); err != nil {
		t.Fatalf("open zh-Hans help tip: %v", err)
	}
	if !tt.HasText("移动高亮项") || !tt.HasText("浏览导航") {
		t.Fatalf("missing zh-Hans help content: %v", tt.Texts())
	}
	tt.SetLocale("en")
	tt.Frame()
	if rootMounts != 1 {
		t.Fatalf("SetLocale(\"en\") with open help rebuilt window root: rootMounts=%d, want 1", rootMounts)
	}
	if !tt.HasText("Move selection") || !tt.HasText("Navigation") || !tt.HasText("Choose Folder") {
		t.Fatalf("open help/header did not localize back to English: %v", tt.Texts())
	}
}

func TestPathPickerDialogLocaleSwitchPreservesWindowAndState(t *testing.T) {
	fs := makeScrollableFS()
	state := pathpicker.NewState("~/workspaces/big")
	defer state.Close()
	open := ui.NewSignal(true)

	rootMounts := 0
	tt := testkit.New(t, func() {
		rootMounts++
		pathpicker.PathPickerDialog(open, state, pathpicker.DialogOptions{
			Options: pathpicker.Options{
				HomePath:          prop.Str("~"),
				OnLoadDirectory:   fs.load(state),
				OnCreateDirectory: func(pathpicker.CreateRequest) {},
			},
		})
	}, testkit.WithSize(820, 620), testkit.WithoutTheme()).Tester

	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	if rootMounts != 1 || !open.Peek() {
		t.Fatalf("initial dialog state: rootMounts=%d open=%t", rootMounts, open.Peek())
	}
	if !tt.HasText("Select Directory") {
		t.Fatalf("missing default English dialog title: %v", tt.Texts())
	}

	listBox, ok := tt.AccessByRole(ui.RoleList, "~/workspaces/big")
	if !ok {
		t.Fatal("missing dialog list")
	}
	for range 8 {
		tt.Scroll(listBox.Bounds.Center(), 0, 120)
	}
	tt.Frame()
	rowBefore, ok := tt.AccessByRole(ui.RoleListItem, "dir-28")
	if !ok {
		t.Fatal("missing scrolled dir-28 row in dialog")
	}
	tt.ClickAt(rowBefore.Bounds.Center())
	tt.Frame()
	madeBefore := tt.Stats().Made

	tt.SetLocale("zh-Hans")
	tt.Frame()
	if rootMounts != 1 {
		t.Fatalf("dialog SetLocale rebuilt window root: rootMounts=%d, want 1", rootMounts)
	}
	if !open.Peek() {
		t.Fatal("dialog closed on locale switch")
	}
	if got := tt.Stats().Made; got != madeBefore {
		t.Fatalf("dialog SetLocale rebuilt elements: made %d -> %d", madeBefore, got)
	}
	if state.CurrentPath() != "~/workspaces/big" || state.SelectedPath() != "~/workspaces/big/dir-28" {
		t.Fatalf("dialog state changed on locale switch: dir=%q sel=%q", state.CurrentPath(), state.SelectedPath())
	}
	rowAfter, ok := tt.AccessByRole(ui.RoleListItem, "dir-28")
	if !ok || !rowAfter.Selected || math.Abs(float64(rowAfter.Bounds.Y-rowBefore.Bounds.Y)) > 1 {
		t.Fatalf("dialog selection/scroll lost: ok=%t sel=%t y %.1f -> %.1f", ok, rowAfter.Selected, rowBefore.Bounds.Y, rowAfter.Bounds.Y)
	}
	if !tt.HasText("选择目录") || !tt.HasText("取消") {
		t.Fatalf("dialog title/cancel did not localize to zh-Hans: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "当前路径导航"); !ok {
		t.Fatal("dialog breadcrumb label did not localize to zh-Hans")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "前往主目录"); !ok {
		t.Fatal("dialog default Home shortcut did not localize to zh-Hans")
	}
}

func TestPathInputLocaleSwitchPreservesCompletionAndAttachedDialog(t *testing.T) {
	fs := makeScrollableFS()
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	value := ui.NewSignal("~/workspaces/")

	rootMounts := 0
	tt := testkit.New(t, func() {
		rootMounts++
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			pathpicker.PathInput(value, state, pathpicker.InputOptions{
				Options: pathpicker.Options{
					HomePath:          prop.Str("~"),
					OnLoadDirectory:   fs.load(state),
					OnCreateDirectory: func(pathpicker.CreateRequest) {},
				},
			})
		})
	}, testkit.WithSize(840, 620), testkit.WithoutTheme()).Tester

	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	focusOmnibar(t, tt)
	tt.Frame()
	if !tt.HasText("mila-ui") {
		t.Fatal("completion popover did not open")
	}
	madeBefore := tt.Stats().Made

	tt.SetLocale("zh-Hans")
	tt.Frame()
	if rootMounts != 1 {
		t.Fatalf("PathInput completion SetLocale rebuilt window root: rootMounts=%d, want 1", rootMounts)
	}
	if got := tt.Stats().Made; got != madeBefore {
		t.Fatalf("PathInput completion SetLocale rebuilt elements: made %d -> %d", madeBefore, got)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "浏览目录"); !ok {
		t.Fatal("Browse trigger did not localize to zh-Hans")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "路径导航与快捷键"); !ok {
		t.Fatal("completion help trigger did not localize to zh-Hans")
	}

	// Open the attached browse dialog (draftList presentation), select a row, then switch back to English.
	if err := tt.Click("浏览目录"); err != nil {
		t.Fatalf("open attached dialog: %v", err)
	}
	if !tt.HasText("选择目录") {
		t.Fatalf("attached dialog missing zh-Hans title: %v", tt.Texts())
	}
	if err := tt.Click("backend-api"); err != nil {
		t.Fatalf("select backend-api in attached dialog: %v", err)
	}
	madeDialogBefore := tt.Stats().Made

	tt.SetLocale("en")
	tt.Frame()
	if rootMounts != 1 {
		t.Fatalf("attached dialog SetLocale rebuilt window root: rootMounts=%d, want 1", rootMounts)
	}
	if got := tt.Stats().Made; got != madeDialogBefore {
		t.Fatalf("attached dialog SetLocale rebuilt elements: made %d -> %d", madeDialogBefore, got)
	}
	if !tt.HasText("Select Directory") || !tt.HasText("Cancel") {
		t.Fatalf("attached dialog did not localize back to English: %v", tt.Texts())
	}
	if row, ok := tt.AccessByRole(ui.RoleListItem, "backend-api"); !ok || !row.Selected {
		t.Fatalf("attached dialog lost selected row on locale switch: ok=%t selected=%t", ok, row.Selected)
	}
}

func TestPathPickerStatusCardsLocaleSwitchPreservesWindow(t *testing.T) {
	for _, tc := range []struct {
		name   string
		path   string
		enText string
		zhText string
	}{
		{"empty", "~/workspaces/empty-sandbox", "This directory is empty", "此目录为空"},
		{"denied", "~/restricted", "Permission denied", "没有权限访问此目录"},
		{"notfound", "~/workspaces/missing-dir", "Path does not exist", "路径不存在"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := newFakeFS()
			state := pathpicker.NewState(tc.path)
			defer state.Close()

			rootMounts := 0
			tt := testkit.New(t, func() {
				rootMounts++
				pathpicker.Browser(state, pathpicker.Options{
					HomePath:          prop.Str("~"),
					OnLoadDirectory:   fs.load(state),
					OnCreateDirectory: func(pathpicker.CreateRequest) {},
				})
			}, testkit.WithSize(780, 540), testkit.WithoutTheme()).Tester

			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()
			if !tt.HasText(tc.enText) {
				t.Fatalf("missing English status text %q; got %v", tc.enText, tt.Texts())
			}
			madeBefore := tt.Stats().Made

			tt.SetLocale("zh-Hans")
			tt.Frame()
			if rootMounts != 1 {
				t.Fatalf("%s status SetLocale rebuilt window root: rootMounts=%d, want 1", tc.name, rootMounts)
			}
			if got := tt.Stats().Made; got != madeBefore {
				t.Fatalf("%s status SetLocale rebuilt nodes: made %d -> %d", tc.name, madeBefore, got)
			}
			if !tt.HasText(tc.zhText) {
				t.Fatalf("missing zh-Hans status text %q; got %v", tc.zhText, tt.Texts())
			}
		})
	}
}

func TestBrowserHelpTipSurvivesLocalizedPlacesAndHeaderChanges(t *testing.T) {
	fs := newFakeFS()
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()

	title := ui.NewSignal("Choose Folder")
	subtitle := ui.NewSignal("")
	extraFav := ui.NewSignal(false)
	rootMounts := 0
	tt := testkit.New(t, func() {
		rootMounts++
		c := ui.Current()
		pathpicker.Browser(state, pathpicker.Options{
			HomePath:        prop.Str("~"),
			Title:           title.Get,
			ContextSubtitle: subtitle.Get,
			Favorites: func() []pathpicker.Place {
				label := "Workspace"
				if c.Locale() == "zh-Hans" {
					label = "工作区"
				}
				items := []pathpicker.Place{{Label: label, Path: "~/workspaces/mila-ui"}}
				if extraFav.Get() {
					items = append(items, pathpicker.Place{Label: "API", Path: "~/workspaces/backend-api"})
				}
				return items
			},
			OnLoadDirectory:   fs.load(state),
			OnCreateDirectory: func(pathpicker.CreateRequest) {},
		})
	}, testkit.WithSize(780, 540), testkit.WithoutTheme()).Tester

	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	if err := tt.Click("Navigation & Shortcuts"); err != nil {
		t.Fatalf("open English help tip: %v", err)
	}
	if !tt.HasText("Move selection") {
		t.Fatalf("help tip did not open: %v", tt.Texts())
	}

	// 1. Favorite label changes with locale while path remains unchanged.
	madeBefore := tt.Stats().Made
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if rootMounts != 1 {
		t.Fatalf("locale switch rebuilt root: rootMounts=%d, want 1", rootMounts)
	}
	if got := tt.Stats().Made; got != madeBefore {
		t.Fatalf("localized favorite label + open help switch rebuilt nodes: made %d -> %d", madeBefore, got)
	}
	if !tt.HasText("工作区") {
		t.Fatalf("favorite label did not update on locale switch: %v", tt.Texts())
	}
	if !tt.HasText("移动高亮项") {
		t.Fatalf("help tip closed when favorite label changed on locale switch: %v", tt.Texts())
	}

	// 1b. Structural places list update (adding a favorite) also keeps help open.
	extraFav.Set(true)
	tt.Frame()
	if !tt.HasText("API") || !tt.HasText("移动高亮项") {
		t.Fatalf("help tip closed when favorites list changed: %v", tt.Texts())
	}

	// 2. Subtitle transitions from empty to non-empty and back to empty.
	subtitle.Set("远程工作区")
	tt.Frame()
	if !tt.HasText("远程工作区") || !tt.HasText("移动高亮项") {
		t.Fatalf("help tip closed when subtitle became non-empty: %v", tt.Texts())
	}
	subtitle.Set("")
	tt.Frame()
	if tt.HasText("远程工作区") || !tt.HasText("移动高亮项") {
		t.Fatalf("help tip closed when subtitle cleared: %v", tt.Texts())
	}

	// 3. Title transitions from non-empty to empty (moving help button from
	// header row to omnibar row) and back to non-empty.
	title.Set("")
	tt.Frame()
	if tt.HasText("Choose Folder") {
		t.Fatalf("stale title remained after clearing: %v", tt.Texts())
	}
	if !tt.HasText("移动高亮项") {
		t.Fatalf("help tip closed when title cleared and trigger moved to omnibar: %v", tt.Texts())
	}
	title.Set("选择文件夹")
	tt.Frame()
	if !tt.HasText("选择文件夹") || !tt.HasText("移动高亮项") {
		t.Fatalf("help tip closed when title returned: %v", tt.Texts())
	}

	// 4. Explicit Escape dismissal still closes the help bubble cleanly.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("移动高亮项") {
		t.Fatalf("Escape did not dismiss help tip after header transitions: %v", tt.Texts())
	}
}

func TestCreateFolderSubmittedValidationErrorUpdatesOnLocaleSwitch(t *testing.T) {
	fs := newFakeFS()
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	var reqs []pathpicker.CreateRequest

	rootMounts := 0
	tt := testkit.New(t, func() {
		rootMounts++
		pathpicker.Browser(state, pathpicker.Options{
			HomePath:          prop.Str("~"),
			OnLoadDirectory:   fs.load(state),
			OnCreateDirectory: func(req pathpicker.CreateRequest) { reqs = append(reqs, req) },
		})
	}, testkit.WithSize(780, 540), testkit.WithoutTheme()).Tester

	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	if err := tt.Click("New Folder"); err != nil {
		t.Fatalf("open create row: %v", err)
	}
	tt.Frame()

	// 1. Submitting empty name translates dynamically across locale switches.
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("Folder name cannot be empty") {
		t.Fatalf("missing English empty-name alert: %v", tt.Texts())
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if rootMounts != 1 {
		t.Fatalf("locale switch rebuilt root: rootMounts=%d, want 1", rootMounts)
	}
	if !tt.HasText("文件夹名称不能为空") {
		t.Fatalf("submitted empty-name alert stayed in old locale: %v", tt.Texts())
	}

	// 2. Submitting an existing name translates dynamically across locale switches.
	tt.SetLocale("en")
	tt.Frame()
	tt.Type("mila-ui")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("An entry with this name already exists") {
		t.Fatalf("missing English duplicate-name alert: %v", tt.Texts())
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("当前目录已存在同名条目") {
		t.Fatalf("submitted duplicate-name alert stayed in old locale: %v", tt.Texts())
	}

	// 3. Host-supplied ErrorMessage stays literal across locale switches.
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("brand-new")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(reqs) != 1 {
		t.Fatalf("expected 1 create request, got %d", len(reqs))
	}
	state.ApplyCreateResult(pathpicker.CreateResult{
		RequestID:    reqs[0].RequestID,
		ParentPath:   reqs[0].ParentPath,
		ErrorMessage: "disk full",
	})
	tt.Frame()
	if !tt.HasText("disk full") {
		t.Fatalf("missing host error message: %v", tt.Texts())
	}
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("disk full") {
		t.Fatalf("host error message lost on locale switch: %v", tt.Texts())
	}
}

func TestOpenHelpTipLocaleSwitchAvoidsBodyRebuild(t *testing.T) {
	fs := newFakeFS()
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()

	rootMounts := 0
	tt := testkit.New(t, func() {
		rootMounts++
		pathpicker.Browser(state, pathpicker.Options{
			HomePath:          prop.Str("~"),
			Title:             prop.Str("Workspace"),
			OnLoadDirectory:   fs.load(state),
			OnCreateDirectory: func(pathpicker.CreateRequest) {},
		})
	}, testkit.WithSize(780, 540), testkit.WithoutTheme()).Tester

	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	if err := tt.Click("Navigation & Shortcuts"); err != nil {
		t.Fatalf("open English help tip: %v", err)
	}
	if !tt.HasText("Move selection") || !tt.HasText("Type leading") {
		t.Fatalf("missing English help body: %v", tt.Texts())
	}
	madeBefore := tt.Stats().Made

	tt.SetLocale("zh-Hans")
	tt.Frame()
	if rootMounts != 1 {
		t.Fatalf("locale switch rebuilt root: rootMounts=%d, want 1", rootMounts)
	}
	if got := tt.Stats().Made; got != madeBefore {
		t.Fatalf("locale switch with open help tip rebuilt body nodes: made %d -> %d", madeBefore, got)
	}
	for _, want := range []string{"路径导航与快捷键", "左右方向键", "浏览导航", "移动高亮项", "输入前导"} {
		if !tt.HasText(want) {
			t.Fatalf("missing localized help text %q after locale switch: %v", want, tt.Texts())
		}
	}
}
