package threadpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// FilesPanel renders a responsive workspace file browser and editor panel with
// a 36-DIP header bar, embedded Markdown/Code/Image/HTML/Binary viewer on the
// leading side, and a collapsible 220-DIP directory tree on the trailing side.
// At widths >= WideSplitThreshold (520 DIP), the tree docks beside the viewer;
// below WideSplitThreshold, it opens as a dismissible overlay drawer (or inline
// full-width when no file is open yet). All state is caller-owned via state;
// FilesPanel panics if state is nil.
func FilesPanel(c *ui.Context, state *FilesState, data FilesData, o FilesOptions) ui.Element {
	if state == nil {
		panic("threadpanel: a retained FilesState is required")
	}

	tok := theme.TokensOf(c)
	reduced := motion.Reduced(c, o.ReduceMotion)
	panelWidth := resolveFilesWidth(c, state, o.Width)
	wide := panelWidth >= WideSplitThreshold
	treeOpen := state.syncTreeOpen(wide)

	if data.Document != nil && data.Document.Path != "" {
		state.SelectedPath = data.Document.Path
	}

	kind := syncFilesDocument(state, data.Document)
	readOnly := o.ReadOnly || (data.Document != nil && data.Document.ReadOnly)

	inlineNarrowTree := !wide && data.Document == nil && len(data.Tree) > 0
	showDockedTree := wide && treeOpen
	showDrawer := !wide && !inlineNarrowTree && treeOpen

	if c.WindowHidden() && showDrawer {
		state.setTreeOpen(false, false)
		state.drawerJustOpened = false
		showDrawer = false
	}

	label := o.Label
	if label == "" {
		label = panelText(c, "threadPanelFilesTitle", nil)
	}

	root := ui.Column(c).Fill().MinWidth(0).MinHeight(0).Bind(&state.rootHandle).
		Background(tok.Surface.Canvas).Role(ui.RoleGroup).Label(label)
	mount.Bind(c, root, "files-panel-mount", state, (*FilesState).Close)
	if isFinitePositive(o.Width) {
		root.Width(o.Width)
	}
	if showDrawer {
		root.OnShortcut(0, ui.KeyEscape, func() {
			closeFilesTreeDrawer(c, state, true)
		})
	}

	palette := icons.NewFileTypePalette(tok, tok.Text.Muted)

	return root.Children(func() {
		renderFilesTopBar(c, state, data, o, label, kind, readOnly, palette, panelWidth, wide, inlineNarrowTree, showDockedTree || showDrawer, reduced)

		ui.Box(c.Key("body-stage")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Clip().Children(func() {
			if inlineNarrowTree {
				ui.Column(c.Key("tree-inline")).Fill().MinWidth(0).MinHeight(0).Children(func() {
					renderFilesTreePane(c, state, data, o, false, reduced)
				})
				return
			}

			bodyRow := ui.Row(c.Key("body-row")).Fill().MinWidth(0).MinHeight(0)
			if showDrawer {
				bodyRow.Disabled(true).DimDisabled(false).AccessHidden(true)
			}
			bodyRow.Children(func() {
				renderFilesViewerPane(c, state, data.Document, o, kind, readOnly, reduced)
				if showDockedTree {
					docked := ui.Column(c.Key("tree-docked")).Width(filesDockedTreeWidth).FillHeight().Shrink(0).
						MinWidth(0).MinHeight(0).Background(tok.Surface.Canvas)
					applyTrailingPaneDivider(c, tok, docked).Children(func() {
						renderFilesTreePane(c, state, data, o, false, reduced)
					})
				}
			})

			if showDrawer {
				renderFilesTreeDrawer(c, state, data, o, panelWidth, reduced)
			}
		})
	})
}

func resolveFilesWidth(c *ui.Context, state *FilesState, explicit float32) float32 {
	if isFinitePositive(explicit) {
		return explicit
	}
	if b := state.rootHandle.Bounds(c); isFinitePositive(b.W) {
		return b.W
	}
	if winW, _ := c.Size(); isFinitePositive(winW) {
		return winW
	}
	return 0
}

func closeFilesTreeDrawer(c *ui.Context, state *FilesState, restoreFocus bool) {
	state.setTreeOpen(false, true)
	state.drawerJustOpened = false
	if restoreFocus {
		state.treeFocusPending = true
		if c != nil {
			state.treeToggleHandle.Focus(c)
		}
	}
}

func renderFilesTopBar(
	c *ui.Context,
	state *FilesState,
	data FilesData,
	o FilesOptions,
	panelLabel string,
	kind FileKind,
	readOnly bool,
	palette icons.FileTypePalette,
	panelWidth float32,
	wide, inlineNarrowTree, treeVisible, reduced bool,
) {
	tok := theme.TokensOf(c)
	doc := data.Document
	dirty := filesDocDirty(state, doc, kind, readOnly)
	showDualToggle := supportsDualPreviewSource(doc, kind)
	showCodeSave := showsCodeEditor(doc, kind, state.PreviewMode) && !readOnly && o.OnSave != nil &&
		state.Code.Buffer != nil && state.Code.Buffer.Modified()

	ui.Row(c.Key("top-bar")).FillWidth().Height(filesTopBarHeight).Shrink(0).MinWidth(0).
		Padding(0, theme.SpaceTight).Gap(theme.SpaceMicro).AlignItems(ui.Center).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).Children(func() {
		left := ui.Row(c.Key("header-path")).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro)
		if doc != nil && doc.Path != "" {
			left.Tooltip(doc.Path)
			left.Children(func() {
				palette.DrawFile(c, doc.Path, theme.IconSmall, theme.Tint{})
				name, dir := pathcore.SplitDisplayPath(doc.Path)
				if name == "" {
					name = doc.Path
				}
				ui.Text(c, name).FontSize(tok.Typography.Caption).FontWeight(600).
					TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").MinWidth(0).Shrink(0)
				if dir != "" {
					dirBudget := max(float32(48), panelWidth*0.36)
					fontFamily := c.Theme().Font
					compactDir := pathcore.CompactDirectory(dir, dirBudget, func(s string) float32 {
						w, _ := c.MeasureText(0, ui.Span{Text: s, Font: fontFamily, Size: tok.Typography.Caption, Weight: 400})
						return w
					})
					ui.Text(c, compactDir).FontSize(tok.Typography.Caption).
						TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
				}
				if dirty {
					unsavedLabel := panelText(c, "threadPanelFilesUnsaved", nil)
					ui.Box(c.Key("dirty-dot")).Size(6, 6).Radius(theme.RadiusPill).Shrink(0).
						Background(tok.Status.Warning.Mark).Tooltip(unsavedLabel).Label(unsavedLabel)
				}
			})
		} else {
			left.Children(func() {
				ui.Icon(c, icons.FolderOpen()).Size(theme.IconSmall, theme.IconSmall).
					TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
				ui.Text(c, panelLabel).FontSize(tok.Typography.Caption).FontWeight(600).
					TextColor(tok.Text.Secondary).SingleLine().Ellipsis("…").MinWidth(0)
			})
		}

		ui.Row(c.Key("header-actions")).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceHairline).Children(func() {
			if showDualToggle {
				toggleLabel := panelText(c, "threadPanelFilesViewSource", nil)
				toggleIcon := icons.Code()
				if !state.PreviewMode {
					toggleLabel = panelText(c, "threadPanelFilesViewPreview", nil)
					toggleIcon = icons.Eye()
				}
				button.IconButton(c.Key("preview-toggle"), toggleLabel, toggleIcon, button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					Selected:     !state.PreviewMode,
					ReduceMotion: reduced,
				}).Tooltip(toggleLabel).OnClick(func() {
					state.PreviewMode = !state.PreviewMode
				})
			}

			if showCodeSave {
				docPath := doc.Path
				onSave := o.OnSave
				saveLabel := panelText(c, "threadPanelFilesSave", nil)
				button.Button(c.Key("save-file"), saveLabel, button.Options{
					Icon: icons.Save(),
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Compact,
						ReduceMotion: reduced,
					},
				}).OnClick(func() {
					if state.Code.Buffer != nil {
						onSave(docPath, state.Code.Buffer.String())
					}
				})
			}

			if o.OnOpenInTab != nil && doc != nil && doc.Path != "" {
				docPath := doc.Path
				onOpen := o.OnOpenInTab
				openLabel := panelText(c, "threadPanelOpenInWorkspace", nil)
				button.IconButton(c.Key("open-in-tab"), openLabel, icons.ArrowUpRight(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				}).Tooltip(openLabel).OnClick(func() {
					onOpen(docPath)
				})
			}

			treeLabel := panelText(c, "threadPanelFilesToggleTree", nil)
			toggleSelected := treeVisible || inlineNarrowTree
			toggleBtn := button.IconButton(c.Key("tree-toggle"), treeLabel, icons.PanelRight(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				Selected:     toggleSelected,
				Disabled:     inlineNarrowTree,
				ReduceMotion: reduced,
			}).Bind(&state.treeToggleHandle).Expanded(toggleSelected).Tooltip(treeLabel).OnClick(func() {
				if wide {
					state.setTreeOpen(!treeVisible, true)
					return
				}
				if !treeVisible {
					state.setTreeOpen(true, true)
					state.drawerJustOpened = true
				} else {
					closeFilesTreeDrawer(c, state, true)
				}
			})
			if state.treeFocusPending {
				state.treeFocusPending = false
				if !inlineNarrowTree {
					toggleBtn.Focus(ui.FocusOptions{PreventScroll: true})
				}
			}
		})
	})
}
