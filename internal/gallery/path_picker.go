package gallery

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	pathPickerDialogID = "path-picker-dialog"
	pathPickerInputID  = "path-picker-input"
)

type pathPickerFamily struct {
	BrowserForm, BrowserModule, BrowserPreview pathPickerBrowserDemo
	InputForm, InputModule, InputPreview       pathPickerInputDemo
}

func (f *pathPickerFamily) close() {
	f.BrowserForm.close()
	f.BrowserModule.close()
	f.BrowserPreview.close()
	f.InputForm.close()
	f.InputModule.close()
	f.InputPreview.close()
}

type pathPickerBrowserDemo struct {
	Seeded        bool
	Picker        pathpicker.State
	DialogPicker  pathpicker.State
	DialogOpen    bool
	Tree          *pathDemoTree
	ModeKey       string
	PolicyKey     string
	StyleKey      string
	ScenarioKey   string
	ShowFiles     bool
	ShowContext   bool
	Narrow        bool
	ReduceMotion  bool
	TintPct       float64
	TintEdit      settings.SliderEdit
	Receipt       string
	pendingLoad   *pathpicker.LoadRequest
	pendingUntil  time.Time
	pendingTarget *pathpicker.State
}

func (d *pathPickerBrowserDemo) close() {
	d.Picker.Close()
	d.DialogPicker.Close()
	d.DialogOpen = false
	d.pendingLoad = nil
}

func (d *pathPickerBrowserDemo) seed() {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.ModeKey = "dir"
	d.PolicyKey = "explicit"
	d.StyleKey = "posix"
	d.ScenarioKey = "ready"
	d.ShowFiles = true
	d.ShowContext = true
	d.TintPct = float64(theme.DefaultTintPercent)
	d.resetTree(false)
}

func (d *pathPickerBrowserDemo) resetTree(windows bool) {
	d.Tree = newPathDemoTree(windows)
	start := "~/workspaces"
	if windows {
		start = `C:\Workspaces`
	}
	d.Picker.SetPath(start)
	d.DialogPicker.SetPath(start)
	d.pendingLoad = nil
	d.Picker.ApplyDirectoryResult(d.Tree.resultFor(pathpicker.LoadRequest{Path: start}))
	d.DialogPicker.ApplyDirectoryResult(d.Tree.resultFor(pathpicker.LoadRequest{Path: start}))
}

func (d *pathPickerBrowserDemo) mode() pathpicker.Mode {
	if d.ModeKey == "file" {
		return pathpicker.ModeFile
	}
	return pathpicker.ModeDirectory
}

func (d *pathPickerBrowserDemo) policy() pathpicker.CreatePolicy {
	switch d.PolicyKey {
	case "forbidden":
		return pathpicker.CreateForbidden
	case "auto":
		return pathpicker.CreateAuto
	default:
		return pathpicker.CreateExplicit
	}
}

func (d *pathPickerBrowserDemo) pumpDelayedLoad(c *ui.Context) {
	if d.pendingLoad == nil || d.pendingTarget == nil {
		return
	}
	now := c.Now()
	if remain := d.pendingUntil.Sub(now); remain > 0 {
		c.After(remain)
		return
	}
	req := *d.pendingLoad
	target := d.pendingTarget
	d.pendingLoad = nil
	d.pendingTarget = nil
	target.ApplyDirectoryResult(d.Tree.resultFor(req))
}

func (d *pathPickerBrowserDemo) buildOptions(c *ui.Context, target *pathpicker.State, locale string) pathpicker.Options {
	var exts []string
	if d.mode() == pathpicker.ModeFile {
		exts = []string{".go", ".md", ".json", ".yaml", ".toml"}
	}
	subtitle := ""
	if d.ShowContext {
		if d.StyleKey == "windows" {
			subtitle = `Workstation · C:\Workspaces`
		} else {
			subtitle = "Remote · ~/workspaces"
		}
	}
	return pathpicker.Options{

		Mode:                     d.mode(),
		ShowFilesInDirectoryMode: d.ShowFiles,
		AllowedExtensions:        exts,
		CreatePolicy:             d.policy(),
		PathStyle:                d.Tree.style,
		ContextSubtitle:          subtitle,
		HomePath:                 d.Tree.homePath,
		Shortcuts:                d.Tree.shortcuts,
		Favorites:                d.Tree.favorites,
		Recent:                   d.Tree.recent,
		ReduceMotion:             d.ReduceMotion,
		IconTint:                 theme.TintPercent(float32(d.TintEdit.Preview(d.TintPct))),
		OnLoadDirectory: func(req pathpicker.LoadRequest) {
			if d.ScenarioKey == "slow" {
				reqCopy := req
				d.pendingLoad = &reqCopy
				d.pendingTarget = target
				d.pendingUntil = c.Now().Add(450 * time.Millisecond)
				return
			}
			target.ApplyDirectoryResult(d.Tree.resultFor(req))
		},
		OnCreateDirectory: func(req pathpicker.CreateRequest) {
			target.ApplyCreateResult(d.Tree.createDir(req, locale))
		},
		OnToggleFavorite: func(path string, fav bool) {
			d.Tree.toggleFavorite(path, fav)
		},
		OnConfirm: func(ev pathpicker.ConfirmEvent) {
			if ev.IsDir {
				if ev.WillCreate {
					if _, exists := d.Tree.dirs[ev.Path]; !exists {
						d.Tree.dirs[ev.Path] = []pathpicker.Entry{}
					}
				}
				d.Tree.pushRecent(ev.Path)
			}
			kind := pathPickerCopy(locale, "KindDir")
			if !ev.IsDir {
				kind = pathPickerCopy(locale, "KindFile")
			}
			if ev.WillCreate {
				d.Receipt = fmt.Sprintf("%s · %s (%s)", pathPickerCopy(locale, "CreatedAndSelected"), ev.Path, kind)
			} else {
				d.Receipt = fmt.Sprintf("%s · %s (%s)", pathPickerCopy(locale, "Selected"), ev.Path, kind)
			}
		},
	}
}

func (d *pathPickerBrowserDemo) applyScenario(scenario string) {
	d.ScenarioKey = scenario
	d.pendingLoad = nil
	loadNow := func(target string) {
		d.Picker.SetPath(target)
		d.Picker.Refresh(func(req pathpicker.LoadRequest) {
			d.Picker.ApplyDirectoryResult(d.Tree.resultFor(req))
		})
	}
	switch scenario {
	case "ready", "slow":
		start := "~/workspaces"
		if d.StyleKey == "windows" {
			start = `C:\Workspaces`
		}
		loadNow(start)
	case "loading":
		d.Picker.Refresh(func(pathpicker.LoadRequest) {})
	case "empty":
		emptyPath := "~/workspaces/empty-sandbox"
		if d.StyleKey == "windows" {
			emptyPath = `C:\Workspaces\empty-sandbox`
		}
		loadNow(emptyPath)
	case "denied":
		deniedPath := "~/restricted"
		if d.StyleKey == "windows" {
			deniedPath = `C:\SystemLocked`
		}
		loadNow(deniedPath)
	case "notfound":
		missingPath := "~/workspaces/new-workspace"
		if d.StyleKey == "windows" {
			missingPath = `C:\Workspaces\new-workspace`
		}
		loadNow(missingPath)
	}
}

func pathPickerCopy(language, key string) string { return galleryText(language, "pathPicker"+key) }

func renderPathPickerBrowserShowcase(c *ui.Context, d *pathPickerBrowserDemo, compact bool) {
	d.seed()
	d.pumpDelayedLoad(c)
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())

	if compact {
		opts := d.buildOptions(c, &d.Picker, locale)
		opts.Width = 340
		opts.Height = 220
		opts.HideFooter = true
		opts.Title = pathPickerCopy(locale, "BrowserTitle")
		c.Key("path-browser-preview")
		pathpicker.Browser(c, &d.Picker, opts)
		return
	}

	width := float32(740)
	if d.Narrow {
		width = 420
	}

	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(width).Gap(12).Children(func() {
		ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			c.Key("open-dialog-btn")
			button.Button(c, pathPickerCopy(locale, "OpenDialog"), button.Options{
				Icon: icons.FolderSearch(),
				Style: button.Style{
					Variant:      button.Neutral,
					Size:         button.Small,
					ReduceMotion: d.ReduceMotion,
				},
			}).OnClick(func() {
				d.DialogPicker.SetPath(d.Picker.CurrentPath())
				d.DialogPicker.ApplyDirectoryResult(d.Tree.resultFor(pathpicker.LoadRequest{Path: d.DialogPicker.CurrentPath()}))
				d.DialogOpen = true
			})

			if d.Receipt != "" {
				ui.Text(c, d.Receipt).Role(ui.RoleStatus).
					Font("monospace").FontSize(theme.TokensOf(c).Typography.Caption).
					TextColor(tok.Text.Secondary).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
			}
		})

		browserOpts := d.buildOptions(c, &d.Picker, locale)
		browserOpts.Width = width
		browserOpts.Height = 496
		browserOpts.Title = pathPickerCopy(locale, "BrowserTitle")
		c.Key("embedded-browser")
		pathpicker.Browser(c, &d.Picker, browserOpts)
	})

	dialogOpts := pathpicker.DialogOptions{
		Options:   d.buildOptions(c, &d.DialogPicker, locale),
		MaxHeight: 540,
	}
	c.Key("modal-browser-dialog")
	pathpicker.PathPickerDialog(c, &d.DialogOpen, &d.DialogPicker, dialogOpts)
}

type pathPickerInputDemo struct {
	Seeded       bool
	DirState     pathpicker.State
	FileState    pathpicker.State
	DirValue     string
	FileValue    string
	Tree         *pathDemoTree
	PolicyKey    string
	StyleKey     string
	Compact      bool
	ReadOnly     bool
	Disabled     bool
	HideBrowse   bool
	ReduceMotion bool
	TintPct      float64
	TintEdit     settings.SliderEdit
	Receipt      string
}

func (d *pathPickerInputDemo) close() {
	d.DirState.Close()
	d.FileState.Close()
}

func (d *pathPickerInputDemo) seed() {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.PolicyKey = "auto"
	d.StyleKey = "posix"
	d.TintPct = float64(theme.DefaultTintPercent)
	d.resetTree(false)
}

func (d *pathPickerInputDemo) resetTree(windows bool) {
	d.Tree = newPathDemoTree(windows)
	if windows {
		d.DirValue = `C:\Workspaces\`
		d.FileValue = `C:\Workspaces\atlas-api\config.yaml`
		d.DirState.SetPath(`C:\Workspaces`)
		d.FileState.SetPath(`C:\Workspaces\atlas-api`)
		d.DirState.ApplyDirectoryResult(d.Tree.resultFor(pathpicker.LoadRequest{Path: `C:\Workspaces`}))
		d.FileState.ApplyDirectoryResult(d.Tree.resultFor(pathpicker.LoadRequest{Path: `C:\Workspaces\atlas-api`}))
	} else {
		d.DirValue = "~/workspaces/"
		d.FileValue = "~/workspaces/atlas-api/config.yaml"
		d.DirState.SetPath("~/workspaces")
		d.FileState.SetPath("~/workspaces/atlas-api")
		d.DirState.ApplyDirectoryResult(d.Tree.resultFor(pathpicker.LoadRequest{Path: "~/workspaces"}))
		d.FileState.ApplyDirectoryResult(d.Tree.resultFor(pathpicker.LoadRequest{Path: "~/workspaces/atlas-api"}))
	}
}

func (d *pathPickerInputDemo) policy() pathpicker.CreatePolicy {
	switch d.PolicyKey {
	case "forbidden":
		return pathpicker.CreateForbidden
	case "explicit":
		return pathpicker.CreateExplicit
	default:
		return pathpicker.CreateAuto
	}
}

func renderPathPickerInputShowcase(c *ui.Context, d *pathPickerInputDemo, compact bool) {
	d.seed()
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())

	if compact {
		ui.Column(c).FillWidth().MinWidth(0).MaxWidth(320).Gap(8).Children(func() {
			ui.Text(c, pathPickerCopy(locale, "WorkspaceField")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).TextColor(tok.Text.Secondary)
			c.Key("path-input-preview")
			pathpicker.PathInput(c, &d.DirValue, &d.DirState, pathpicker.InputOptions{
				Label:   pathPickerCopy(locale, "WorkspaceField"),
				Compact: true,
				Options: pathpicker.Options{

					CreatePolicy:    d.policy(),
					PathStyle:       d.Tree.style,
					HomePath:        d.Tree.homePath,
					Shortcuts:       d.Tree.shortcuts,
					Favorites:       d.Tree.favorites,
					Recent:          d.Tree.recent,
					OnLoadDirectory: func(req pathpicker.LoadRequest) { d.DirState.ApplyDirectoryResult(d.Tree.resultFor(req)) },
				},
			})
		})
		return
	}

	card := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(580).Padding(16).Gap(16)
	tok.ApplyPanel(card)
	iconTint := theme.TintPercent(float32(d.TintEdit.Preview(d.TintPct)))
	card.Children(func() {
		// Field 1: Directory PathInput.
		ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
			ui.Text(c, pathPickerCopy(locale, "WorkspaceField")).FontSize(theme.TokensOf(c).Typography.Label).FontWeight(600).TextColor(tok.Text.Primary)
			ui.Text(c, pathPickerCopy(locale, "WorkspaceHint")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted)
			c.Key("dir-path-input")
			pathpicker.PathInput(c, &d.DirValue, &d.DirState, pathpicker.InputOptions{
				Label:            pathPickerCopy(locale, "WorkspaceField"),
				Compact:          d.Compact,
				ReadOnly:         d.ReadOnly,
				HideBrowseButton: d.HideBrowse,
				Options: pathpicker.Options{

					Mode:                     pathpicker.ModeDirectory,
					ShowFilesInDirectoryMode: true,
					CreatePolicy:             d.policy(),
					PathStyle:                d.Tree.style,
					ContextSubtitle:          "Remote · ~/workspaces",
					HomePath:                 d.Tree.homePath,
					Shortcuts:                d.Tree.shortcuts,
					Favorites:                d.Tree.favorites,
					Recent:                   d.Tree.recent,
					Disabled:                 d.Disabled,
					ReduceMotion:             d.ReduceMotion,
					IconTint:                 iconTint,
					OnLoadDirectory: func(req pathpicker.LoadRequest) {
						d.DirState.ApplyDirectoryResult(d.Tree.resultFor(req))
					},
					OnCreateDirectory: func(req pathpicker.CreateRequest) {
						d.DirState.ApplyCreateResult(d.Tree.createDir(req, locale))
					},
					OnToggleFavorite: func(path string, fav bool) {
						d.Tree.toggleFavorite(path, fav)
					},
					OnConfirm: func(ev pathpicker.ConfirmEvent) {
						d.Tree.pushRecent(ev.Path)
						if ev.WillCreate {
							d.Receipt = pathPickerCopy(locale, "CreatedAndSelected") + " · " + ev.Path
						} else {
							d.Receipt = pathPickerCopy(locale, "Selected") + " · " + ev.Path
						}
					},
				},
			})
		})

		// Field 2: Single-file PathInput with extension filter.
		ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
			ui.Text(c, pathPickerCopy(locale, "ConfigField")).FontSize(theme.TokensOf(c).Typography.Label).FontWeight(600).TextColor(tok.Text.Primary)
			ui.Text(c, pathPickerCopy(locale, "ConfigHint")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted)
			c.Key("file-path-input")
			pathpicker.PathInput(c, &d.FileValue, &d.FileState, pathpicker.InputOptions{
				Label:            pathPickerCopy(locale, "ConfigField"),
				Compact:          d.Compact,
				ReadOnly:         d.ReadOnly,
				HideBrowseButton: d.HideBrowse,
				Options: pathpicker.Options{

					Mode:              pathpicker.ModeFile,
					AllowedExtensions: []string{".json", ".yaml", ".toml"},
					PathStyle:         d.Tree.style,
					HomePath:          d.Tree.homePath,
					Shortcuts:         d.Tree.shortcuts,
					Favorites:         d.Tree.favorites,
					Recent:            d.Tree.recent,
					Disabled:          d.Disabled,
					ReduceMotion:      d.ReduceMotion,
					IconTint:          iconTint,
					OnLoadDirectory: func(req pathpicker.LoadRequest) {
						d.FileState.ApplyDirectoryResult(d.Tree.resultFor(req))
					},
					OnConfirm: func(ev pathpicker.ConfirmEvent) {
						d.Receipt = pathPickerCopy(locale, "Selected") + " · " + ev.Path
					},
				},
			})
		})

		if d.Receipt != "" {
			ui.Row(c).FillWidth().Padding(8, 10).Radius(theme.TokensOf(c).Radius.Control).
				Background(tok.Surface.Subtle).Border(theme.BorderWidthBase, tok.Border.Subtle).
				AlignItems(ui.Center).Gap(6).Children(func() {
				ui.Icon(c, icons.Check()).Size(13, 13).TextColor(tok.Status.Success.Mark).Shrink(0).AccessHidden(true)
				ui.Text(c, d.Receipt).Role(ui.RoleStatus).Font("monospace").FontSize(theme.TokensOf(c).Typography.Caption).
					TextColor(tok.Text.Secondary).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
			})
		}
	})
}

func (s *State) pathPickerBrowserSections() []documentSection {
	d := &s.PathPickers.BrowserForm
	if s.Browser.ModuleStageOnly {
		d = &s.PathPickers.BrowserModule
	}
	d.seed()
	return []documentSection{
		{ID: "usage", Title: pathPickerCopy(s.locale, "BrowserTitle"), Body: func(c *ui.Context, _ float32) {
			locale := c.Locale()
			code := fmt.Sprintf(`// Imports: MyGo ui; Mila ui/pathpicker, ui/theme.
type WorkspacePicker struct {
    Open   bool
    Picker pathpicker.State
    Chosen string
}

func (m *WorkspacePicker) View(c *ui.Context) {
    c.Key("workspace-picker")
    pathpicker.PathPickerDialog(c, &m.Open, &m.Picker, pathpicker.DialogOptions{
        Options: pathpicker.Options{
            Mode:                     pathpicker.%s,
            ShowFilesInDirectoryMode: %t,
            CreatePolicy:             pathpicker.%s,
            IconTint:                 theme.TintPercent(%d),
            ContextSubtitle:          "Remote · ~/workspaces",
            HomePath:                 "~",
            OnLoadDirectory: func(req pathpicker.LoadRequest) {
                // Fetch entries asynchronously and echo req.RequestID back.
                m.Picker.ApplyDirectoryResult(pathpicker.DirectoryResult{
                    RequestID: req.RequestID,
                    Path:      req.Path,
                    Status:    pathpicker.LoadReady,
                    Entries:   []pathpicker.Entry{{Name: "mila-ui", IsDir: true, GitBranch: "main"}},
                })
            },
            OnConfirm: func(ev pathpicker.ConfirmEvent) { m.Chosen = ev.Path },
        },
    })
}`, modeGoName(d.mode()), d.ShowFiles, policyGoName(d.policy()), int(math.Round(d.TintPct)))

			s.documentExample(c, documentExampleOptions{
				ID:      pathPickerDialogID,
				Label:   pathPickerCopy(locale, "BrowserTitle"),
				Code:    code,
				Preview: func() { renderPathPickerBrowserShowcase(c, d, false) },
				Settings: func() {
					ui.Column(c).Gap(12).Children(func() {
						ui.Row(c).Wrap().AlignItems(ui.Center).Gap(12).Children(func() {
							ui.Text(c, pathPickerCopy(locale, "ModeLabel")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(theme.TokensFor(c.Theme()).Text.Muted)
							c.Key("mode-seg")
							segmented.Segmented(c, &d.ModeKey, []segmented.SegmentOption{
								{ID: "dir", Label: pathPickerCopy(locale, "ModeDir")},
								{ID: "file", Label: pathPickerCopy(locale, "ModeFile")},
							}, segmented.Options{Label: pathPickerCopy(locale, "ModeLabel"), Size: button.Small})
						})

						ui.Row(c).Wrap().AlignItems(ui.Center).Gap(12).Children(func() {
							ui.Text(c, pathPickerCopy(locale, "PolicyLabel")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(theme.TokensFor(c.Theme()).Text.Muted)
							c.Key("policy-seg")
							segmented.Segmented(c, &d.PolicyKey, []segmented.SegmentOption{
								{ID: "forbidden", Label: pathPickerCopy(locale, "PolicyForbidden")},
								{ID: "explicit", Label: pathPickerCopy(locale, "PolicyExplicit")},
								{ID: "auto", Label: pathPickerCopy(locale, "PolicyAuto")},
							}, segmented.Options{Label: pathPickerCopy(locale, "PolicyLabel"), Size: button.Small})
						})

						ui.Row(c).Wrap().AlignItems(ui.Center).Gap(12).Children(func() {
							ui.Text(c, pathPickerCopy(locale, "StyleLabel")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(theme.TokensFor(c.Theme()).Text.Muted)
							c.Key("style-seg")
							segmented.Segmented(c, &d.StyleKey, []segmented.SegmentOption{
								{ID: "posix", Label: "POSIX (~/)"},
								{ID: "windows", Label: `Windows (C:\)`},
							}, segmented.Options{
								Label: pathPickerCopy(locale, "StyleLabel"),
								Size:  button.Small,
								OnChange: func(id string) {
									d.resetTree(id == "windows")
								},
							})
						})

						ui.Row(c).Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
							ui.Text(c, pathPickerCopy(locale, "ScenarioLabel")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(theme.TokensFor(c.Theme()).Text.Muted)
							for _, sc := range []struct{ id, key string }{
								{"ready", "ScenarioReady"},
								{"slow", "ScenarioSlow"},
								{"loading", "ScenarioLoading"},
								{"empty", "ScenarioEmpty"},
								{"denied", "ScenarioDenied"},
								{"notfound", "ScenarioNotFound"},
							} {
								scID := sc.id
								v := button.Quiet
								if d.ScenarioKey == scID {
									v = button.Neutral
								}
								c.Key("sc-" + scID)
								button.Button(c, pathPickerCopy(locale, sc.key), button.Options{
									Style: button.Style{Variant: v, Size: button.Small, ReduceMotion: true},
								}).OnClick(func() { d.applyScenario(scID) })
							}
						})

						ui.Row(c).Wrap().Gap(16).Children(func() {
							checkbox.Checkbox(c, &d.ShowFiles, checkbox.Options{Label: pathPickerCopy(locale, "ShowFiles")})
							checkbox.Checkbox(c, &d.ShowContext, checkbox.Options{Label: pathPickerCopy(locale, "ShowContext")})
							checkbox.Checkbox(c, &d.Narrow, checkbox.Options{Label: pathPickerCopy(locale, "Narrow")})
							checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: pathPickerCopy(locale, "ReduceMotion")})
						})

						renderFileIconTintSetting(c, "path-picker-browser-tint", &d.TintEdit, &d.TintPct)
					})
				},
			})
		}},
		{ID: "contract", Title: pathPickerCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, pathPickerCopy(c.Locale(), "BrowserContract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(theme.LineHeightBody)
		}},
	}
}

func (s *State) pathPickerInputSections() []documentSection {
	d := &s.PathPickers.InputForm
	if s.Browser.ModuleStageOnly {
		d = &s.PathPickers.InputModule
	}
	d.seed()
	return []documentSection{
		{ID: "usage", Title: pathPickerCopy(s.locale, "InputTitle"), Body: func(c *ui.Context, _ float32) {
			locale := c.Locale()
			code := fmt.Sprintf(`// Imports: MyGo ui; Mila ui/pathpicker, ui/theme.
type SettingsForm struct {
    Dir   string
    State pathpicker.State
}

func (m *SettingsForm) View(c *ui.Context) {
    c.Key("workspace-input")
    pathpicker.PathInput(c, &m.Dir, &m.State, pathpicker.InputOptions{
        Label:            "Workspace directory",
        Compact:          %t,
        ReadOnly:         %t,
        HideBrowseButton: %t,
        Options: pathpicker.Options{
            CreatePolicy: pathpicker.%s,
            IconTint:     theme.TintPercent(%d),
            HomePath:     "~",
            OnLoadDirectory: func(req pathpicker.LoadRequest) {
                m.State.ApplyDirectoryResult(pathpicker.DirectoryResult{
                    RequestID: req.RequestID,
                    Path:      req.Path,
                    Status:    pathpicker.LoadReady,
                    Entries:   []pathpicker.Entry{{Name: "mila-ui", IsDir: true, GitBranch: "main"}},
                })
            },
        },
    })
}`, d.Compact, d.ReadOnly, d.HideBrowse, policyGoName(d.policy()), int(math.Round(d.TintPct)))

			s.documentExample(c, documentExampleOptions{
				ID:      pathPickerInputID,
				Label:   pathPickerCopy(locale, "InputTitle"),
				Code:    code,
				Preview: func() { renderPathPickerInputShowcase(c, d, false) },
				Settings: func() {
					ui.Column(c).Gap(12).Children(func() {
						ui.Row(c).Wrap().AlignItems(ui.Center).Gap(12).Children(func() {
							ui.Text(c, pathPickerCopy(locale, "PolicyLabel")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(theme.TokensFor(c.Theme()).Text.Muted)
							c.Key("in-policy-seg")
							segmented.Segmented(c, &d.PolicyKey, []segmented.SegmentOption{
								{ID: "forbidden", Label: pathPickerCopy(locale, "PolicyForbidden")},
								{ID: "explicit", Label: pathPickerCopy(locale, "PolicyExplicit")},
								{ID: "auto", Label: pathPickerCopy(locale, "PolicyAuto")},
							}, segmented.Options{Label: pathPickerCopy(locale, "PolicyLabel"), Size: button.Small})
						})

						ui.Row(c).Wrap().AlignItems(ui.Center).Gap(12).Children(func() {
							ui.Text(c, pathPickerCopy(locale, "StyleLabel")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(theme.TokensFor(c.Theme()).Text.Muted)
							c.Key("in-style-seg")
							segmented.Segmented(c, &d.StyleKey, []segmented.SegmentOption{
								{ID: "posix", Label: "POSIX (~/)"},
								{ID: "windows", Label: `Windows (C:\)`},
							}, segmented.Options{
								Label: pathPickerCopy(locale, "StyleLabel"),
								Size:  button.Small,
								OnChange: func(id string) {
									d.resetTree(id == "windows")
								},
							})
						})

						ui.Row(c).Wrap().Gap(16).Children(func() {
							checkbox.Checkbox(c, &d.Compact, checkbox.Options{Label: pathPickerCopy(locale, "Compact")})
							checkbox.Checkbox(c, &d.ReadOnly, checkbox.Options{Label: pathPickerCopy(locale, "ReadOnly")})
							checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: pathPickerCopy(locale, "Disabled")})
							checkbox.Checkbox(c, &d.HideBrowse, checkbox.Options{Label: pathPickerCopy(locale, "HideBrowse")})
							checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: pathPickerCopy(locale, "ReduceMotion")})
						})

						renderFileIconTintSetting(c, "path-picker-input-tint", &d.TintEdit, &d.TintPct)
					})
				},
			})
		}},
		{ID: "contract", Title: pathPickerCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, pathPickerCopy(c.Locale(), "InputContract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(theme.LineHeightBody)
		}},
	}
}

func modeGoName(m pathpicker.Mode) string {
	if m == pathpicker.ModeFile {
		return "ModeFile"
	}
	return "ModeDirectory"
}

func policyGoName(p pathpicker.CreatePolicy) string {
	switch p {
	case pathpicker.CreateForbidden:
		return "CreateForbidden"
	case pathpicker.CreateAuto:
		return "CreateAuto"
	default:
		return "CreateExplicit"
	}
}

func pathPickerCatalogEntry(form int) CatalogEntry {
	if form == 1 {
		return CatalogEntry{
			Index:            787,
			ID:               pathPickerInputID,
			Name:             pathPickerCopy("zh-Hans", "InputTitle"),
			ShortName:        pathPickerCopy("zh-Hans", "InputShort"),
			Purpose:          pathPickerCopy("zh-Hans", "InputPurpose"),
			NavigationGroup:  "专业组件",
			NavigationModule: "路径选择器",
			Category:         "输入与选择",
			Topic:            "path-picker",
			sourceFile:       "path_picker.go",
			Measure:          MeasureReading,
			LivePreview:      true,
			frame:            scrollFrame,
			sections:         func(s *State) []documentSection { return s.pathPickerInputSections() },
			render: func(s *State, c *ui.Context, d demoSize) {
				for _, section := range s.pathPickerInputSections() {
					c.Key(section.ID)
					ui.Column(c).FillWidth().Gap(14).Children(func() {
						ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
						section.Body(c, d.ContentWidth)
					})
				}
			},
		}
	}
	return CatalogEntry{
		Index:            786,
		ID:               pathPickerDialogID,
		Name:             pathPickerCopy("zh-Hans", "BrowserTitle"),
		ShortName:        pathPickerCopy("zh-Hans", "BrowserShort"),
		Purpose:          pathPickerCopy("zh-Hans", "BrowserPurpose"),
		NavigationGroup:  "专业组件",
		NavigationModule: "路径选择器",
		Category:         "输入与选择",
		Topic:            "path-picker",
		sourceFile:       "path_picker.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.pathPickerBrowserSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.pathPickerBrowserSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
