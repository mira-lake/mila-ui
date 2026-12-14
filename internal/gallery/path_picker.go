package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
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

// Each path syntax has its own navigation and outstanding request tokens.
type pathPickerSource struct {
	*pathDemoTree
	main, secondary *pathpicker.State
}

func newPathPickerSource(windows, inline bool) *pathPickerSource {
	t := newPathDemoTree(windows)
	start, config := "~/workspaces", "~/workspaces/atlas-api"
	if windows {
		start, config = `C:\Workspaces`, `C:\Workspaces\atlas-api`
	}
	load := func(path string) *pathpicker.State {
		p := pathpicker.NewState(path)
		p.ApplyDirectoryResult(t.resultFor(pathpicker.LoadRequest{Path: path}))
		return p
	}
	second := start
	if inline {
		second = config
	}
	return &pathPickerSource{t, load(start), load(second)}
}

type pathPickerDemo struct {
	sourceTree                   *ui.Signal[*pathPickerSource]
	places                       *ui.Signal[uint64]
	PolicyKey, StyleKey, Receipt *ui.Signal[string]
	ScenarioKey                  *ui.Signal[string] // Set only for the browser and its dialog.
	ReduceMotion                 *ui.Signal[bool]
	IconTint                     *ui.Signal[theme.Tint]
	TintEdit                     settings.SliderEdit
}

func (d *pathPickerDemo) init(policy string, inline bool) {
	d.sourceTree = ui.NewSignal(newPathPickerSource(false, inline))
	d.places = ui.NewSignal(uint64(0))
	d.PolicyKey, d.StyleKey = ui.NewSignal(policy), ui.NewSignal("posix")
	d.Receipt = ui.NewSignal("")
	d.ReduceMotion = ui.NewSignal(false)
	d.IconTint = ui.NewSignal(theme.Tint{})
}

func (d *pathPickerDemo) close() {
	if d.sourceTree != nil {
		t := d.sourceTree.Peek()
		t.main.Close()
		t.secondary.Close()
	}
}

func (d *pathPickerDemo) main() *pathpicker.State      { return d.sourceTree.Get().main }
func (d *pathPickerDemo) secondary() *pathpicker.State { return d.sourceTree.Get().secondary }

func (d *pathPickerDemo) policy() pathpicker.CreatePolicy {
	switch d.PolicyKey.Get() {
	case "forbidden":
		return pathpicker.CreateForbidden
	case "auto":
		return pathpicker.CreateAuto
	default:
		return pathpicker.CreateExplicit
	}
}

func (d *pathPickerDemo) tint() theme.Tint {
	return d.TintEdit.PreviewTint(d.IconTint.Get())
}

func (d *pathPickerDemo) options(target func() *pathpicker.State, src *pathPickerSource, tint theme.Tint) pathpicker.Options {
	return pathpicker.Options{
		PathStyle: src.style,
		HomePath:  func() string { return d.sourceTree.Get().homePath },
		Shortcuts: func() []pathpicker.Place { return d.sourceTree.Get().shortcuts },
		Favorites: func() []pathpicker.Place { d.places.Get(); return d.sourceTree.Get().favorites },
		Recent:    func() []pathpicker.Place { d.places.Get(); return d.sourceTree.Get().recent },
		IconTint:  tint,
		OnLoadDirectory: func(req pathpicker.LoadRequest) {
			target().ApplyDirectoryResult(d.sourceTree.Peek().resultFor(req))
		},
	}
}

func (d *pathPickerDemo) toggleFavorite(path string, fav bool) {
	d.sourceTree.Peek().toggleFavorite(path, fav)
	d.places.Set(d.places.Peek() + 1)
}

func (d *pathPickerDemo) holdingMainLoad() bool {
	return d.ScenarioKey != nil && d.ScenarioKey.Peek() == "loading"
}

// A confirmed folder must be visible both in its parent listing and when
// opened directly. The two pickers can be displaying different directories.
func (d *pathPickerDemo) createConfirmed(ev pathpicker.ConfirmEvent, locale string) bool {
	t := d.sourceTree.Peek()
	parent, ok := pathpicker.ParentPath(ev.Path, t.style)
	if !ok {
		return false
	}
	listed := false
	for _, entry := range t.dirs[parent] {
		if entry.Name == ev.Name || t.style == pathpicker.PathStyleWindows && strings.EqualFold(entry.Name, ev.Name) {
			if !entry.IsDir {
				return false
			}
			listed = true
			break
		}
	}
	if listed {
		if _, ok := t.dirs[ev.Path]; !ok {
			t.dirs[ev.Path] = nil
		}
	} else {
		result := t.createDir(pathpicker.CreateRequest{ParentPath: parent, FullPath: ev.Path, Name: ev.Name}, locale)
		if result.ErrorMessage != "" {
			return false
		}
	}
	for _, p := range []*pathpicker.State{t.main, t.secondary} {
		if p == t.main && d.holdingMainLoad() {
			continue
		}
		if path := p.CurrentPath(); path == parent || path == ev.Path {
			p.Refresh(func(req pathpicker.LoadRequest) { p.ApplyDirectoryResult(t.resultFor(req)) })
		}
	}
	return true
}

func (d *pathPickerDemo) confirm(ev pathpicker.ConfirmEvent, locale string, withKind bool) {
	t := d.sourceTree.Peek()
	if ev.IsDir {
		if ev.WillCreate && !d.createConfirmed(ev, locale) {
			d.Receipt.Set("")
			return
		}
		t.pushRecent(ev.Path)
		d.places.Set(d.places.Peek() + 1)
	}
	key := "Selected"
	if ev.WillCreate {
		key = "CreatedAndSelected"
	}
	receipt := pathPickerCopy(locale, key) + " · " + ev.Path
	if withKind {
		kind := "KindDir"
		if !ev.IsDir {
			kind = "KindFile"
		}
		receipt += " (" + pathPickerCopy(locale, kind) + ")"
	}
	d.Receipt.Set(receipt)
}

type pathPickerBrowserDemo struct {
	pathPickerDemo
	DialogOpen                     *ui.Signal[bool]
	ModeKey                        *ui.Signal[string]
	ShowFiles, ShowContext, Narrow *ui.Signal[bool]
}

func (d *pathPickerBrowserDemo) close() {
	if d.DialogOpen != nil {
		d.DialogOpen.Set(false)
	}
	d.pathPickerDemo.close()
}

func (d *pathPickerBrowserDemo) seed() {
	if d.sourceTree != nil {
		return
	}
	d.init("explicit", false)
	d.DialogOpen = ui.NewSignal(false)
	d.ModeKey, d.ScenarioKey = ui.NewSignal("dir"), ui.NewSignal("ready")
	d.ShowFiles, d.ShowContext, d.Narrow = ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false)
}

func (d *pathPickerBrowserDemo) resetTree(windows bool) {
	prev := d.sourceTree.Peek()
	d.sourceTree.Set(newPathPickerSource(windows, false))
	if d.holdingMainLoad() {
		d.applyScenario("loading")
	}
	prev.main.Close()
	prev.secondary.Close()
}

func (d *pathPickerBrowserDemo) mode() pathpicker.Mode {
	if d.ModeKey.Get() == "file" {
		return pathpicker.ModeFile
	}
	return pathpicker.ModeDirectory
}

func (d *pathPickerBrowserDemo) subtitle() string {
	if !d.ShowContext.Get() {
		return ""
	}
	return d.contextSubtitle()
}

func (d *pathPickerDemo) contextSubtitle() string {
	if d.sourceTree.Get().style == pathpicker.PathStyleWindows {
		return `Workstation · C:\Workspaces`
	}
	return "Remote · ~/workspaces"
}

func (d *pathPickerBrowserDemo) allowedExtensions() []string {
	if d.mode() == pathpicker.ModeFile {
		return []string{".go", ".md", ".json", ".yaml", ".toml"}
	}
	return nil
}

func (d *pathPickerBrowserDemo) buildOptions(dialog bool, locale string, src *pathPickerSource, mode pathpicker.Mode, showFiles bool, policy pathpicker.CreatePolicy, tint theme.Tint) pathpicker.Options {
	target := d.main
	if dialog {
		target = d.secondary
	}
	o := d.options(target, src, tint)
	o.Mode = mode
	o.ShowFilesInDirectoryMode = showFiles
	o.CreatePolicy = policy
	if mode == pathpicker.ModeFile {
		o.AllowedExtensions = []string{".go", ".md", ".json", ".yaml", ".toml"}
	}
	o.ContextSubtitle = d.subtitle
	// The embedded browser and dialog can have independent requests in flight.
	c := ui.Current()
	type load struct {
		req    pathpicker.LoadRequest
		picker *pathpicker.State
	}
	pending := ui.NewSignalFunc(&load{}, func(a, b *load) bool { return *a == *b })
	readers.WatchSnapshot(func() load {
		p := *pending.Get()
		if p.picker == nil || target() != p.picker || c.WindowHidden().Get() || dialog && !d.DialogOpen.Get() {
			return load{}
		}
		p.picker.CurrentPath() // Request retirement also advances the picker revision.
		select {
		case <-p.req.Done:
			return load{}
		default:
			return p
		}
	}, func(p, _ load) {
		if p.picker == nil {
			return
		}
		ui.OnCleanup(c.After(450*time.Millisecond, func() {
			pending.Set(&load{})
			select {
			case <-p.req.Done:
				return
			default:
				p.picker.ApplyDirectoryResult(d.sourceTree.Peek().resultFor(p.req))
			}
		}))
	})
	o.OnLoadDirectory = func(req pathpicker.LoadRequest) {
		if d.ScenarioKey.Peek() == "slow" {
			pending.Set(&load{req, target()})
			return
		}
		pending.Set(&load{})
		if !dialog && d.holdingMainLoad() {
			return
		}
		target().ApplyDirectoryResult(d.sourceTree.Peek().resultFor(req))
	}
	o.OnCreateDirectory = func(req pathpicker.CreateRequest) {
		target().ApplyCreateResult(d.sourceTree.Peek().createDir(req, locale))
	}
	o.OnToggleFavorite = d.toggleFavorite
	o.OnConfirm = func(ev pathpicker.ConfirmEvent) { d.confirm(ev, locale, true) }
	return o
}

func (d *pathPickerBrowserDemo) applyScenario(scenario string) {
	d.ScenarioKey.Set(scenario)
	t := d.sourceTree.Peek()
	loadNow := func(target string) {
		t.main.SetPath(target)
		t.main.Refresh(func(req pathpicker.LoadRequest) {
			t.main.ApplyDirectoryResult(t.resultFor(req))
		})
	}
	switch scenario {
	case "ready", "slow":
		start := "~/workspaces"
		if d.StyleKey.Peek() == "windows" {
			start = `C:\Workspaces`
		}
		loadNow(start)
	case "loading":
		t.main.Refresh(func(pathpicker.LoadRequest) {})
	case "empty":
		emptyPath := "~/workspaces/empty-sandbox"
		if d.StyleKey.Peek() == "windows" {
			emptyPath = `C:\Workspaces\empty-sandbox`
		}
		loadNow(emptyPath)
	case "denied":
		deniedPath := "~/restricted"
		if d.StyleKey.Peek() == "windows" {
			deniedPath = `C:\SystemLocked`
		}
		loadNow(deniedPath)
	case "notfound":
		missingPath := "~/workspaces/new-workspace"
		if d.StyleKey.Peek() == "windows" {
			missingPath = `C:\Workspaces\new-workspace`
		}
		loadNow(missingPath)
	}
}

func pathPickerCopy(language, key string) string { return galleryText(language, "pathPicker"+key) }

func pathReceipt(text *ui.Signal[string]) {
	ui.Text(text).Role(ui.RoleStatus).Style(style.SingleLine(true), style.MinWidth(0), style.Shrink(1), style.Ellipsis("…"), theme.Style(func(t *theme.Tokens) style.Attr {
		return style.Of(style.Font(t.Typography.MonoFont), style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Secondary))
	}))
}

func renderPathPickerBrowserShowcase(d *pathPickerBrowserDemo, compact bool) {
	d.seed()
	locale := ui.Current().Locale()
	type browserConfigKey struct {
		src       *pathPickerSource
		mode      pathpicker.Mode
		showFiles bool
		policy    pathpicker.CreatePolicy
		tint      theme.Tint
	}
	readKey := func() browserConfigKey {
		return browserConfigKey{
			src:       d.sourceTree.Get(),
			mode:      d.mode(),
			showFiles: d.ShowFiles.Get(),
			policy:    d.policy(),
			tint:      d.tint(),
		}
	}
	if compact {
		theme.WithReducedMotion(d.ReduceMotion, func() {
			ui.DynamicOn(readKey, func(k browserConfigKey) {
				opts := d.buildOptions(false, locale, k.src, k.mode, k.showFiles, k.policy, k.tint)
				opts.Title = prop.Str(pathPickerCopy(locale, "BrowserTitle"))
				opts.Width, opts.Height, opts.HideFooter = 340, 220, true
				pathpicker.Browser(k.src.main, opts).Key("path-browser-preview")
			})
		}).Style(style.Width(style.Fill), style.MinWidth(0))
		return
	}
	ui.OnCleanup(setFlag(d.DialogOpen, false))
	width := func() float32 {
		if d.Narrow.Get() {
			return 420
		}
		return 740
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(width), style.Gap(12)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
			button.Button(pathPickerCopy(locale, "OpenDialog"), button.Options{
				Icon:  icons.FolderSearch,
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).Key("open-dialog-btn").OnClick(func() {
				t := d.sourceTree.Peek()
				path := t.main.CurrentPath()
				t.secondary.SetPath(path)
				t.secondary.ApplyDirectoryResult(t.resultFor(pathpicker.LoadRequest{Path: path}))
				d.DialogOpen.Set(true)
			})
			ui.Show(textDiffers(d.Receipt, ""), func() { pathReceipt(d.Receipt) })
		})
		theme.WithReducedMotion(d.ReduceMotion, func() {
			ui.DynamicOn(readKey, func(k browserConfigKey) {
				opts := d.buildOptions(false, locale, k.src, k.mode, k.showFiles, k.policy, k.tint)
				opts.Title = prop.Str(pathPickerCopy(locale, "BrowserTitle"))
				opts.Height = 496
				pathpicker.Browser(k.src.main, opts).Style(style.Width(func() style.Length { return style.Px(width()) })).Key("embedded-browser")
			})
		}).Style(style.Width(style.Fill), style.MinWidth(0))
	})
	theme.WithReducedMotion(d.ReduceMotion, func() {
		ui.DynamicOn(readKey, func(k browserConfigKey) {
			pathpicker.PathPickerDialog(d.DialogOpen, k.src.secondary, pathpicker.DialogOptions{
				Options: d.buildOptions(true, locale, k.src, k.mode, k.showFiles, k.policy, k.tint), MaxHeight: 540,
			}).Key("modal-browser-dialog")
		})
	})
}

type pathPickerInputDemo struct {
	pathPickerDemo
	DirValue, FileValue                     *ui.Signal[string]
	Compact, ReadOnly, Disabled, HideBrowse *ui.Signal[bool]
}

func (d *pathPickerInputDemo) seed() {
	if d.sourceTree != nil {
		return
	}
	d.init("auto", true)
	d.DirValue, d.FileValue = ui.NewSignal("~/workspaces/"), ui.NewSignal("~/workspaces/atlas-api/config.yaml")
	d.Compact, d.ReadOnly, d.Disabled, d.HideBrowse = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
}

func (d *pathPickerInputDemo) resetTree(windows bool) {
	prev := d.sourceTree.Peek()

	d.sourceTree.Set(newPathPickerSource(windows, true))
	if windows {
		d.DirValue.Set(`C:\Workspaces\`)
		d.FileValue.Set(`C:\Workspaces\atlas-api\config.yaml`)
	} else {
		d.DirValue.Set("~/workspaces/")
		d.FileValue.Set("~/workspaces/atlas-api/config.yaml")
	}
	prev.main.Close()
	prev.secondary.Close()
}

func renderPathPickerInputShowcase(d *pathPickerInputDemo, compact bool) {
	d.seed()
	locale := ui.Current().Locale()
	type inputConfigKey struct {
		src        *pathPickerSource
		policy     pathpicker.CreatePolicy
		tint       theme.Tint
		compact    bool
		hideBrowse bool
	}
	readKey := func() inputConfigKey {
		return inputConfigKey{
			src:        d.sourceTree.Get(),
			policy:     d.policy(),
			tint:       d.tint(),
			compact:    d.Compact.Get(),
			hideBrowse: d.HideBrowse.Get(),
		}
	}
	if compact {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(320), style.Gap(8)).Children(func() {
			label := pathPickerCopy(locale, "WorkspaceField")
			ui.Text(label).Style(style.FontWeight(style.Medium), theme.Style(func(t *theme.Tokens) style.Attr {
				return style.Of(style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Secondary))
			}))
			theme.WithReducedMotion(d.ReduceMotion, func() {
				ui.DynamicOn(readKey, func(k inputConfigKey) {
					dir := d.options(d.main, k.src, k.tint)
					dir.CreatePolicy = k.policy
					dir.OnConfirm = func(ev pathpicker.ConfirmEvent) { d.confirm(ev, locale, false) }
					pathpicker.PathInput(d.DirValue, k.src.main, pathpicker.InputOptions{Label: prop.Str(label), Compact: true, Options: dir}).Key("path-input-preview")
				})
			}).Style(style.Width(style.Fill), style.MinWidth(0))
		})
		return
	}
	field := func(key, name string, value *ui.Signal[string], st *pathpicker.State, o pathpicker.Options, isCompact, hideBrowse bool) {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
			label := pathPickerCopy(locale, name+"Field")
			ui.Text(label).Style(style.FontWeight(style.Semibold), theme.Style(func(t *theme.Tokens) style.Attr {
				return style.Of(style.FontSize(t.Typography.Label), style.TextColor(t.Text.Primary))
			}))
			ui.Text(pathPickerCopy(locale, name+"Hint")).Style(pathPickerCaption())
			pathpicker.PathInput(value, st, pathpicker.InputOptions{
				Label: prop.Str(label), Compact: isCompact, ReadOnly: d.ReadOnly.Get, HideBrowseButton: hideBrowse, Options: o,
			}).Disabled(d.Disabled.Get).Key(key)
		})
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(580), style.Padding(16), style.Gap(16), theme.Style(func(t *theme.Tokens) style.Attr { return t.PanelStyle() })).Children(func() {
		theme.WithReducedMotion(d.ReduceMotion, func() {
			ui.DynamicOn(readKey, func(k inputConfigKey) {
				dir := d.options(d.main, k.src, k.tint)
				dir.CreatePolicy = k.policy
				dir.OnConfirm = func(ev pathpicker.ConfirmEvent) { d.confirm(ev, locale, false) }
				dir.ShowFilesInDirectoryMode = true
				dir.ContextSubtitle = d.contextSubtitle
				dir.OnCreateDirectory = func(req pathpicker.CreateRequest) {
					d.sourceTree.Peek().main.ApplyCreateResult(d.sourceTree.Peek().createDir(req, locale))
				}
				dir.OnToggleFavorite = d.toggleFavorite
				file := d.options(d.secondary, k.src, k.tint)
				file.Mode = pathpicker.ModeFile
				file.OnConfirm = dir.OnConfirm
				file.AllowedExtensions = []string{".json", ".yaml", ".toml"}
				field("dir-path-input", "Workspace", d.DirValue, k.src.main, dir, k.compact, k.hideBrowse)
				field("file-path-input", "Config", d.FileValue, k.src.secondary, file, k.compact, k.hideBrowse)
			})
		}).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16))
		ui.Show(textDiffers(d.Receipt, ""), func() {
			ui.Row().Style(style.Width(style.Fill), style.Padding(8, 10), style.Align(style.Center), style.Gap(6), theme.Style(func(t *theme.Tokens) style.Attr {
				return style.Of(style.Radius(t.Radius.Control), style.Background(t.Surface.Subtle), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(t.Border.Subtle))
			})).Children(func() {
				ui.Icon(icons.Check()).Style(style.Size(13), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Status.Success.Mark })), style.Shrink(0)).AccessHidden(true)
				pathReceipt(d.Receipt)
			})
		})
	})
}

func pathPickerCaption() style.Attr {
	return theme.Style(func(t *theme.Tokens) style.Attr {
		return style.Of(style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Muted))
	})
}

func (d *pathPickerDemo) tintSettings(key, locale string) {
	settings.Section(settings.SectionOptions{
		Title: prop.Str(galleryText(locale, "fileTreeIconTintSectionTitle")),
		ModifiedCount: func() int {
			if d.IconTint.Get().IsSet() {
				return 1
			}
			return 0
		},
		OnReset: func() { d.IconTint.Set(theme.Tint{}) },
	}, func(sc *settings.Scope) {
		sc.TintRow(&d.TintEdit, d.IconTint, settings.TintRowOptions{Description: prop.Str(galleryText(locale, "fileTreeIconTintDesc"))}).Key("tint-intensity")
	}).Key(key)
}

func (t *pathPickerSource) styleName() string {
	if t.style == pathpicker.PathStyleWindows {
		return "PathStyleWindows"
	}
	return "PathStylePOSIX"
}

func (d *pathPickerBrowserDemo) source() string {
	t := d.sourceTree.Get()
	dialogCall := fmt.Sprintf(`    pathpicker.PathPickerDialog(m.Open, m.Picker, pathpicker.DialogOptions{
        Options: pathpicker.Options{
            Mode:                     pathpicker.%s,
            ShowFilesInDirectoryMode: %t,
            CreatePolicy:             pathpicker.%s,
            IconTint:                 %s,
            ContextSubtitle:          prop.Str(%q),
            PathStyle:                pathpicker.%s,
            HomePath:                 prop.Str(%q),
            AllowedExtensions:        %#v,
            OnLoadDirectory: func(req pathpicker.LoadRequest) {
                // Carry req.RequestID into the result even when loading asynchronously.
                m.Picker.ApplyDirectoryResult(pathpicker.DirectoryResult{
                    RequestID: req.RequestID,
                    Path:      req.Path,
                    Status:    pathpicker.LoadReady,
                    Entries:   []pathpicker.Entry{{Name: "mila-ui", IsDir: true, GitBranch: "main"}},
                })
            },
            OnConfirm: func(ev pathpicker.ConfirmEvent) { m.Chosen = ev.Path },
        },
    })`, modeGoName(d.mode()), d.ShowFiles.Get(), policyGoName(d.policy()), formatTintCodeExpr(d.tint()), d.subtitle(), t.styleName(), t.homePath, d.allowedExtensions())
	if d.ReduceMotion.Get() {
		dialogCall = "    theme.WithReducedMotion(ui.NewSignal(true), func() {\n    " + strings.ReplaceAll(dialogCall, "\n", "\n    ") + "\n    })"
	}
	return fmt.Sprintf(`// Use MyGo ui and Mila button, pathpicker, prop and theme.
type WorkspacePicker struct {
    Open   *ui.Signal[bool]
    Picker *pathpicker.State
    Chosen string
}

func (m *WorkspacePicker) View() {
    if m.Open == nil {
        m.Open = ui.NewSignal(false)
        m.Picker = pathpicker.NewState(%q)
    }
    button.Button("Browse", button.Options{}).OnClick(func() { m.Open.Set(true) })
%s
}

func (m *WorkspacePicker) Close() { m.Picker.Close() }`, t.homePath, dialogCall)
}

func (s *State) pathPickerBrowserSections() documentDetail {
	d := &s.PathPickers.BrowserForm
	if s.Browser.ModuleStageOnly {
		d = &s.PathPickers.BrowserModule
	}
	d.seed()

	return documentDetail{
		Stages: []documentStage{{
			ID:      "usage",
			Title:   pathPickerCopy(s.locale, "BrowserTitle"),
			Preview: func(_ float32) { renderPathPickerBrowserShowcase(d, false) },
			Settings: func() {
				c := ui.Current()
				locale := c.Locale()
				ui.Column().Style(style.Gap(12)).Children(func() {
					ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(12)).Children(func() {
						ui.Text(pathPickerCopy(locale, "ModeLabel")).Style(pathPickerCaption())
						segmented.Segmented(d.ModeKey, []segmented.SegmentOption{
							{ID: "dir", Label: pathPickerCopy(locale, "ModeDir")},
							{ID: "file", Label: pathPickerCopy(locale, "ModeFile")},
						}, segmented.Options{Label: prop.Str(pathPickerCopy(locale, "ModeLabel")), Size: button.Small}).Key("mode-seg")
					})

					ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(12)).Children(func() {
						ui.Text(pathPickerCopy(locale, "PolicyLabel")).Style(pathPickerCaption())
						segmented.Segmented(d.PolicyKey, []segmented.SegmentOption{
							{ID: "forbidden", Label: pathPickerCopy(locale, "PolicyForbidden")},
							{ID: "explicit", Label: pathPickerCopy(locale, "PolicyExplicit")},
							{ID: "auto", Label: pathPickerCopy(locale, "PolicyAuto")},
						}, segmented.Options{Label: prop.Str(pathPickerCopy(locale, "PolicyLabel")), Size: button.Small}).Key("policy-seg")
					})

					ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(12)).Children(func() {
						ui.Text(pathPickerCopy(locale, "StyleLabel")).Style(pathPickerCaption())
						segmented.Segmented(d.StyleKey, []segmented.SegmentOption{
							{ID: "posix", Label: "POSIX (~/)"},
							{ID: "windows", Label: `Windows (C:\)`},
						}, segmented.Options{
							Label: prop.Str(pathPickerCopy(locale, "StyleLabel")),
							Size:  button.Small,
							OnChange: func(id string) {
								d.resetTree(id == "windows")
							},
						}).Key("style-seg")
					})

					ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(8)).Children(func() {
						ui.Text(pathPickerCopy(locale, "ScenarioLabel")).Style(pathPickerCaption())
						for _, sc := range []struct{ id, key string }{
							{"ready", "ScenarioReady"},
							{"slow", "ScenarioSlow"},
							{"loading", "ScenarioLoading"},
							{"empty", "ScenarioEmpty"},
							{"denied", "ScenarioDenied"},
							{"notfound", "ScenarioNotFound"},
						} {
							sc := sc
							scID := sc.id
							variant := func() button.Variant {
								if d.ScenarioKey.Get() == scID {
									return button.Neutral
								}
								return button.Quiet
							}
							ui.DynamicOn(variant, func(v button.Variant) {
								button.Button(pathPickerCopy(locale, sc.key), button.Options{
									Style: button.Style{Variant: v, Size: button.Small},
								}).Key("sc-" + scID).OnClick(func() { d.applyScenario(scID) })
							})
						}
					})

					ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
						checkbox.Checkbox(d.ShowFiles, checkbox.Options{Label: prop.Str(pathPickerCopy(locale, "ShowFiles"))})
						checkbox.Checkbox(d.ShowContext, checkbox.Options{Label: prop.Str(pathPickerCopy(locale, "ShowContext"))})
						checkbox.Checkbox(d.Narrow, checkbox.Options{Label: prop.Str(pathPickerCopy(locale, "Narrow"))})
						checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: prop.Str(pathPickerCopy(locale, "ReduceMotion"))})
					})

					d.tintSettings("path-picker-browser-tint", locale)
				})
			},
		}},
		BuildCode: d.source,
	}
}

func (d *pathPickerInputDemo) source() string {
	t := d.sourceTree.Get()
	start := "~/workspaces/"
	if t.style == pathpicker.PathStyleWindows {
		start = `C:\Workspaces\`
	}
	disabledChain := ""
	if d.Disabled.Get() {
		disabledChain = ".Disabled(true)"
	}
	readOnlyExpr := "prop.False"
	if d.ReadOnly.Get() {
		readOnlyExpr = "prop.True"
	}
	inputCall := fmt.Sprintf(`    pathpicker.PathInput(m.Dir, m.State, pathpicker.InputOptions{
        Label:            prop.Str("Workspace directory"),
        Compact:          %t,
        ReadOnly:         %s,
        HideBrowseButton: %t,
        Options: pathpicker.Options{
            CreatePolicy: pathpicker.%s,
            IconTint:     %s,
            HomePath:     prop.Str(%q),
            PathStyle:    pathpicker.%s,
            OnLoadDirectory: func(req pathpicker.LoadRequest) {
                m.State.ApplyDirectoryResult(pathpicker.DirectoryResult{
                    RequestID: req.RequestID,
                    Path:      req.Path,
                    Status:    pathpicker.LoadReady,
                    Entries:   []pathpicker.Entry{{Name: "mila-ui", IsDir: true, GitBranch: "main"}},
                })
            },
        },
    })%s`, d.Compact.Get(), readOnlyExpr, d.HideBrowse.Get(), policyGoName(d.policy()), formatTintCodeExpr(d.tint()), t.homePath, t.styleName(), disabledChain)
	if d.ReduceMotion.Get() {
		inputCall = "    theme.WithReducedMotion(ui.NewSignal(true), func() {\n    " + strings.ReplaceAll(inputCall, "\n", "\n    ") + "\n    })"
	}
	return fmt.Sprintf(`// Use MyGo ui and Mila pathpicker, prop and theme.
type SettingsForm struct {
    Dir   *ui.Signal[string]
    State *pathpicker.State
}

func (m *SettingsForm) View() {
    if m.Dir == nil {
        m.Dir = ui.NewSignal(%q)
        m.State = pathpicker.NewState(%q)
    }
%s
}

func (m *SettingsForm) Close() { m.State.Close() }`, start, t.homePath, inputCall)
}

func (s *State) pathPickerInputSections() documentDetail {
	d := &s.PathPickers.InputForm
	if s.Browser.ModuleStageOnly {
		d = &s.PathPickers.InputModule
	}
	d.seed()

	return documentDetail{
		Stages: []documentStage{{
			ID:      "usage",
			Title:   pathPickerCopy(s.locale, "InputTitle"),
			Preview: func(_ float32) { renderPathPickerInputShowcase(d, false) },
			Settings: func() {
				c := ui.Current()
				locale := c.Locale()
				ui.Column().Style(style.Gap(12)).Children(func() {
					ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(12)).Children(func() {
						ui.Text(pathPickerCopy(locale, "PolicyLabel")).Style(pathPickerCaption())
						segmented.Segmented(d.PolicyKey, []segmented.SegmentOption{
							{ID: "forbidden", Label: pathPickerCopy(locale, "PolicyForbidden")},
							{ID: "explicit", Label: pathPickerCopy(locale, "PolicyExplicit")},
							{ID: "auto", Label: pathPickerCopy(locale, "PolicyAuto")},
						}, segmented.Options{Label: prop.Str(pathPickerCopy(locale, "PolicyLabel")), Size: button.Small}).Key("in-policy-seg")
					})

					ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(12)).Children(func() {
						ui.Text(pathPickerCopy(locale, "StyleLabel")).Style(pathPickerCaption())
						segmented.Segmented(d.StyleKey, []segmented.SegmentOption{
							{ID: "posix", Label: "POSIX (~/)"},
							{ID: "windows", Label: `Windows (C:\)`},
						}, segmented.Options{
							Label: prop.Str(pathPickerCopy(locale, "StyleLabel")),
							Size:  button.Small,
							OnChange: func(id string) {
								d.resetTree(id == "windows")
							},
						}).Key("in-style-seg")
					})

					ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
						checkbox.Checkbox(d.Compact, checkbox.Options{Label: prop.Str(pathPickerCopy(locale, "Compact"))})
						checkbox.Checkbox(d.ReadOnly, checkbox.Options{Label: prop.Str(pathPickerCopy(locale, "ReadOnly"))})
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: prop.Str(pathPickerCopy(locale, "Disabled"))})
						checkbox.Checkbox(d.HideBrowse, checkbox.Options{Label: prop.Str(pathPickerCopy(locale, "HideBrowse"))})
						checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: prop.Str(pathPickerCopy(locale, "ReduceMotion"))})
					})

					d.tintSettings("path-picker-input-tint", locale)
				})
			},
		}},
		BuildCode: d.source,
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
			Guide:            "path-picker",
			sourceFile:       "path_picker.go",
			Measure:          MeasureReading,
			LivePreview:      true,
			frame:            scrollFrame,
			sections:         func(s *State) documentDetail { return s.pathPickerInputSections() },
			render: func(s *State, d demoSize) {
				s.renderDocumentDetail(s.pathPickerInputSections(), d.ContentWidth)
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
		Guide:            "path-picker",
		sourceFile:       "path_picker.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.pathPickerBrowserSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.pathPickerBrowserSections(), d.ContentWidth)
		},
	}
}
