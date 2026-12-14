// Command probe_workspace measures the Wasm footprint of a richer workspace
// application consuming only public Mila UI packages.
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

type workspaceModel struct {
	selectedNav string
	files       *filetree.State
	tree        *treetable.State
	mdState     *markdown.State
	editorState editor.State
	diffState   editor.DiffState
	compState   *composer.State
	palette     *commandpalette.State
	mdSource    *ui.Signal[string]
}

func newWorkspaceModel() *workspaceModel {
	tree, _ := treetable.NewTreeTableState([]treetable.TreeTableRow{
		{ID: "src", Label: "src", Children: []treetable.TreeTableRow{{ID: "main", Label: "main.go"}}},
	})
	buf := editor.NewBuffer("package main\n\nfunc main() {}\n")
	oldBuf := editor.NewBuffer("package main\n\nfunc main() {}\n")
	newBuf := editor.NewBuffer("package main\n\nfunc main() { println(\"ok\") }\n")
	return &workspaceModel{
		selectedNav: "files",
		files: &filetree.State{
			Nodes: []*filetree.FileNode{
				{Name: "main.go", Path: "main.go"},
			},
		},
		tree:        tree,
		mdState:     &markdown.State{},
		editorState: editor.State{Buffer: buf},
		diffState:   editor.DiffState{Old: oldBuf, New: newBuf},
		compState:   composer.NewState(),
		palette:     commandpalette.NewState(),
		mdSource:    ui.NewSignal("# Workspace\n\nReady."),
	}
}

func (m *workspaceModel) view() {
	theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
	navNodes := []sidebar.SidebarNode{
		{ID: "files", Label: "Files"},
		{ID: "settings", Label: "Settings"},
	}
	columns := []ui.TableColumn{
		{ID: "name", Title: "Name", Width: 220},
	}
	commands := []commandpalette.Item{
		{ID: "open", Label: "Open file", Group: "Workspace"},
		{ID: "diff", Label: "Inspect diff", Group: "Workspace"},
	}

	ui.Column().Style(s.Size(s.Fill)).Children(func() {
		split.SplitLayout(split.Options{}, func() {
			ui.Column().Style(s.Size(s.Fill), s.Gap(theme.SpaceControl)).Children(func() {
				sidebar.Sidebar(nil, navNodes, sidebar.Options{
					Label:      prop.Str("Navigation"),
					SelectedID: prop.Str(m.selectedNav),
				})
				filetree.FileTree(m.files, filetree.Options{Label: prop.Str("Explorer")})
				treetable.TreeTable(m.tree, columns, func(id string, _ int) {
					ui.Text(m.tree.Label(id))
				}, treetable.Options{Label: prop.Str("Structure")})
			})
		}, func() {
			ui.Column().Style(s.Size(s.Fill), s.Gap(theme.SpaceControl)).Children(func() {
				markdown.MarkdownReader(m.mdState, m.mdSource, markdown.MarkdownReaderOptions{Label: prop.Str("Notes")})
				codeeditor.CodeEditor(&m.editorState, codeeditor.Options{Title: prop.Str("main.go"), Height: 180})
				diffviewer.DiffViewer(&m.diffState, diffviewer.Options{Title: prop.Str("Changes"), Height: 160})
				composer.Composer(m.compState, composer.Options{Placeholder: prop.Str("Write a prompt")})
				settings.Page(settings.PageOptions{}, func() {
					settings.Section(settings.SectionOptions{Title: prop.Str("Workspace")}, func(sc *settings.Scope) {
						sc.Row(settings.RowOptions{Title: prop.Str("Profile")}, func() {
							ui.Text("Default")
						})
					})
				})
			})
		})
		commandpalette.Palette(m.palette, commands, commandpalette.Options{Placeholder: prop.Str("Run a command")})
	})
}

func main() {
	mygo.App.SetName("Mila UI Workspace Probe")
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Workspace Probe",
			Width:   1280,
			Height:  800,
			Content: ui.View(newWorkspaceModel().view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
