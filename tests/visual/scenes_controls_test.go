package visual_test

import (
	"fmt"
	"path"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/numberinput"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/taginput"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func controlScenes() []visualScene {
	return []visualScene{
		buttonVariantsScene(),
		inputControlsScene(),
		choiceControlsScene(),
		tableValueBarScene(),
		fileTreeHierarchyScene(),
	}
}

func buttonVariantsScene() visualScene {
	return visualScene{
		name:   "button-variants",
		width:  520,
		height: 192,
		build: func(_ *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			return func() {
				// Row 1: semantic variants with icons.
				ui.Row().Style(s.Wrap(true), s.Gap(theme.SpaceControl), s.Align(s.Center)).Children(func() {
					button.Button("Save", button.Options{
						Icon:  icons.Check,
						Style: button.Style{Variant: button.Primary},
					})
					button.Button("Cancel", button.Options{
						Style: button.Style{Variant: button.Neutral},
					})
					button.Button("Later", button.Options{
						Style: button.Style{Variant: button.Quiet},
					})
					button.Button("Delete", button.Options{
						Icon:  icons.Trash2,
						Style: button.Style{Variant: button.Danger},
					})
					button.Button("Locked", button.Options{
						Style: button.Style{Variant: button.Primary},
					}).Disabled(true)
				})

				// Row 2: sizes, pill, selected, and disabled neutral.
				ui.Row().Style(s.Wrap(true), s.Gap(theme.SpaceControl), s.Align(s.Center)).Children(func() {
					button.Button("Compact", button.Options{
						Style: button.Style{Size: button.Small},
					})
					button.Button("Standard", button.Options{
						Style: button.Style{Size: button.Medium, Selected: prop.True},
					})
					button.Button("Large", button.Options{
						Style: button.Style{Size: button.Large},
					})
					button.Button("Pill", button.Options{
						Icon:  icons.Plus,
						Style: button.Style{Variant: button.Primary, Pill: true},
					})
					button.Button("Disabled", button.Options{}).Disabled(true)
				})

				// Row 3: icon-only button matrix across variants and shapes.
				ui.Row().Style(s.Wrap(true), s.Gap(theme.SpaceControl), s.Align(s.Center)).Children(func() {
					button.IconButton("Add", icons.Plus(), button.Style{Variant: button.Primary})
					button.IconButton("Search", icons.Search(), button.Style{Variant: button.Neutral})
					button.IconButton("Settings", icons.Settings(), button.Style{Variant: button.Quiet})
					button.IconButton("Remove", icons.Trash2(), button.Style{Variant: button.Danger})
					button.IconButton("Selected filter", icons.SlidersHorizontal(), button.Style{
						Variant:  button.Neutral,
						Selected: prop.True,
					})
					button.IconButton("Circular action", icons.Bell(), button.Style{
						Variant: button.Primary,
						Pill:    true,
					})
					button.IconButton("Unavailable", icons.Mail(), button.Style{Variant: button.Neutral}).Disabled(true)
				})
			}, nil
		},
	}
}

func inputControlsScene() visualScene {
	return visualScene{
		name:   "input-controls",
		width:  560,
		height: 340,
		build: func(_ *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			projectName := ui.NewSignal("mila-studio")
			budget := ui.NewSignal("invalid-amt")
			latency := ui.NewSignal("42.5")
			tags := ui.NewSignalFunc([]string{"release", "native", "stable"}, nil)
			var tagState taginput.State
			notes := ui.NewSignal("Deterministic baseline checks cover light, dark, and pure black appearances.\nFocus and validation frames stay crisp across surfaces.")

			render := func() {
				// Top row: focused text input + invalid input with affixes.
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.SpaceControl), s.Align(s.Start)).Children(func() {
					ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						input.Input(projectName, input.Options{
							Label:       prop.Str("Project name"),
							Placeholder: prop.Str("Enter project name"),
							Icon:        icons.Search,
						})
					})
					ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						input.Input(budget, input.Options{
							Label:   prop.Str("Monthly budget"),
							Prefix:  prop.Str("$"),
							Suffix:  prop.Str("/mo"),
							Invalid: prop.True,
						})
					})
				})

				// Middle row: exact decimal NumberInput + TagInput.
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.SpaceControl), s.Align(s.Start)).Children(func() {
					ui.Box().Style(s.Width(196), s.NoShrink(true)).Children(func() {
						numberinput.NumberInput(latency, numberinput.NumberOptions{
							Label:  prop.Str("Latency budget"),
							Min:    "0",
							Max:    "100",
							Step:   "0.5",
							Suffix: prop.Str("ms"),
						})
					})
					ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						taginput.Input(&tagState, tags, taginput.Options{
							Label:       prop.Str("Release tags"),
							Placeholder: prop.Str("Add tag…"),
							Comma:       true,
						})
					})
				})

				// Bottom row: multiline TextArea.
				textarea.TextArea(notes, textarea.Options{
					Label:       prop.Str("Release notes"),
					Placeholder: prop.Str("Write summary…"),
					MinLines:    3,
					MaxLines:    3,
				})
			}

			prepare := func(t *testing.T, h *testkit.Harness) {
				t.Helper()
				h.MustFocus("Project name")
				h.Frame()
			}
			return render, prepare
		},
	}
}

func choiceControlsScene() visualScene {
	return visualScene{
		name:   "choice-controls",
		width:  560,
		height: 340,
		build: func(_ *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			swOn := ui.NewSignal(true)
			swOff := ui.NewSignal(false)
			swIcon := ui.NewSignal(true)
			swLocked := ui.NewSignal(true)

			cbChecked := ui.NewSignal(true)
			cbUnchecked := ui.NewSignal(false)
			cbLockedOn := ui.NewSignal(true)
			cbLockedOff := ui.NewSignal(false)

			segSelected := ui.NewSignal("grid")
			tagChecked := ui.NewSignal(true)
			radioSelected := ui.NewSignal("balanced")

			return func() {
				// Row 1: Toggle switches + Checkboxes (active and disabled).
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(theme.SpaceGroup), s.Align(s.Center)).Children(func() {
					ui.Row().Style(s.Gap(theme.SpaceControl), s.Align(s.Center)).Children(func() {
						toggle.Switch(swOn, toggle.SwitchOptions{Label: prop.Str("Auto-save")})
						toggle.Switch(swOff, toggle.SwitchOptions{Label: prop.Str("Offline mode")})
						toggle.Switch(swIcon, toggle.SwitchOptions{
							Label:   prop.Str("Dark icons"),
							OnIcon:  icons.Moon,
							OffIcon: icons.Sun,
						})
						toggle.Switch(swLocked, toggle.SwitchOptions{Label: prop.Str("Locked switch")}).Disabled(true)
					})
					ui.Row().Style(s.Gap(theme.SpaceControl), s.Align(s.Center)).Children(func() {
						checkbox.Checkbox(cbChecked, checkbox.Options{Label: prop.Str("Line numbers")})
						checkbox.Checkbox(cbUnchecked, checkbox.Options{Label: prop.Str("Word wrap")})
						checkbox.Checkbox(cbLockedOn, checkbox.Options{Label: prop.Str("Pinned")}).Disabled(true)
						checkbox.Checkbox(cbLockedOff, checkbox.Options{Label: prop.Str("Archived")}).Disabled(true)
					})
				})

				// Row 2: Segmented control + semantic and checkable tags.
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(theme.SpaceControl), s.Align(s.Center)).Children(func() {
					segmented.Segmented(segSelected, []segmented.SegmentOption{
						{ID: "list", Label: "List", Icon: icons.List()},
						{ID: "grid", Label: "Grid", Icon: icons.LayoutGrid()},
						{ID: "columns", Label: "Columns", Icon: icons.Columns3()},
					}, segmented.Options{
						Label: prop.Str("View layout"),
					})
					ui.Row().Style(s.Gap(theme.SpaceTight), s.Align(s.Center)).Children(func() {
						tag.Tag("Ready", tag.Options{
							Tone: func() tag.Tone { return tag.Success },
							Icon: icons.CircleCheck,
						})
						tag.Tag("main", tag.Options{
							Tone:    func() tag.Tone { return tag.Brand },
							Variant: tag.Subtle,
							Icon:    icons.GitBranch,
						})
						tag.Tag("Error", tag.Options{
							Tone:    func() tag.Tone { return tag.Danger },
							Variant: tag.Solid,
							Icon:    icons.CircleX,
						})
						tag.CheckableTag(tagChecked, "Filter", tag.Options{
							Tone:    func() tag.Tone { return tag.Processing },
							Variant: tag.Subtle,
						})
					})
				})

				// Row 3: RadioCard group.
				radiocard.RadioCards(radioSelected, []radiocard.Option{
					{
						ID:          "compact",
						Label:       "Compact",
						Description: "Dense scan layout",
						Icon:        icons.List(),
					},
					{
						ID:          "balanced",
						Label:       "Balanced",
						Description: "Sidebar and canvas",
						Icon:        icons.PanelsTopLeft(),
					},
					{
						ID:          "focus",
						Label:       "Focus",
						Description: "Distraction-free view",
						Icon:        icons.PanelTop(),
					},
				}, radiocard.Options{
					Label: prop.Str("Workspace density"),
				})
			}, nil
		},
	}
}

func tableValueBarScene() visualScene {
	type usageRow struct {
		id     string
		name   string
		hours  float64
		tokens float64
		cost   float64
	}
	rows := []usageRow{
		{id: "sol", name: "Sol-4.2", hours: 48.6, tokens: 124.5, cost: 18.40},
		{id: "vega", name: "Vega-Pro", hours: 37.2, tokens: 96.8, cost: 14.25},
		{id: "terra", name: "Terra-Mini", hours: 24.8, tokens: 61.2, cost: 5.90},
		{id: "luna", name: "Luna-Fast", hours: 16.4, tokens: 42.0, cost: 3.15},
		{id: "nova", name: "Nova-Edge", hours: 9.2, tokens: 18.4, cost: 1.40},
	}
	hoursScale := table.ValueBarScale(len(rows), func(i int) (float64, bool) { return rows[i].hours, true })
	tokensScale := table.ValueBarScale(len(rows), func(i int) (float64, bool) { return rows[i].tokens, true })

	return visualScene{
		name:   "table-valuebar",
		width:  600,
		height: 280,
		build: func(_ *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			sortOrder := ui.NewSignal(ui.SortOrder{Column: "hours", Descending: true})
			selected := ui.NewSignal("vega")
			columns := []ui.TableColumn{
				{ID: "model", Title: "Model", MinWidth: 144, Sortable: true},
				{ID: "hours", Title: "Active hours", Width: 176, MinWidth: 136, Align: s.End, Sortable: true},
				{ID: "tokens", Title: "Tokens", Width: 156, MinWidth: 120, Align: s.End, Sortable: true},
				{ID: "cost", Title: "Est. cost", Width: 88, MinWidth: 76, Align: s.End, Sortable: true},
			}
			indexByID := map[string]int{}
			for i, r := range rows {
				indexByID[r.id] = i
			}

			return func() {
				tok := theme.TokensOf()
				table.Table(func() []usageRow { return rows }, func(r usageRow) string { return r.id }, columns, func(r usageRow, col int) {
					switch columns[col].ID {
					case "model":
						ui.Row().Style(s.Width(s.Fill), s.MinHeight(26), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
							ui.Icon(icons.Cpu()).Style(
								s.Width(14),
								s.Height(14),
								s.NoShrink(true),
								s.TextColor(func() s.Color { return tok.Get().Text.Tertiary }),
							).AccessHidden(true)
							ui.Text(r.name).Style(s.FontWeight(s.Medium), s.SingleLine(true))
						})
					case "hours":
						table.ValueBarCell(r.hours, table.ValueBarOptions{
							Scale:    func() float64 { return hoursScale },
							Text:     prop.Str(fmt.Sprintf("%.1f", r.hours)),
							Unit:     prop.Str("h"),
							Tone:     table.ValueBarAccent,
							RowIndex: indexByID[r.id],
						})
					case "tokens":
						table.ValueBarCell(r.tokens, table.ValueBarOptions{
							Scale:    func() float64 { return tokensScale },
							Text:     prop.Str(fmt.Sprintf("%.1f", r.tokens)),
							Unit:     prop.Str("M"),
							Tone:     table.ValueBarNeutral,
							RowIndex: indexByID[r.id],
						})
					case "cost":
						ui.Row().Style(s.Width(s.Fill), s.MinHeight(26), s.Align(s.Center), s.Justify(s.End)).Children(func() {
							ui.Text(fmt.Sprintf("$%.2f", r.cost)).Style(
								s.FontFeatures("tnum"),
								s.TextColor(func() s.Color { return tok.Get().Text.Secondary }),
							)
						})
					}
				}, table.Options{
					Label:                 prop.Str("Model usage ranking"),
					Sort:                  sortOrder,
					SubtleSelection:       prop.True,
					HideSortColumnSurface: prop.True,
				}).Select(selected).RowLabel(func(r usageRow) string { return r.name }).Style(s.Width(s.Fill), s.Height(248))
			}, nil
		},
	}
}

func fileTreeHierarchyScene() visualScene {
	return visualScene{
		name:   "filetree-hierarchy",
		width:  480,
		height: 312,
		build: func(_ *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			const root = "/workspace/mila-ui"
			leaf := func(rel string) *filetree.FileNode {
				return &filetree.FileNode{
					ID:   rel,
					Name: path.Base(rel),
					Path: path.Join(root, rel),
				}
			}
			dir := func(rel string, expanded bool, children ...*filetree.FileNode) *filetree.FileNode {
				return &filetree.FileNode{
					ID:        rel,
					Name:      path.Base(rel),
					Path:      path.Join(root, rel),
					Directory: true,
					Loaded:    true,
					Expanded:  expanded,
					Children:  children,
				}
			}

			buttonGo := leaf("ui/button/button.go")
			buttonGo.Status, buttonGo.StatusLabel, buttonGo.StatusTone = "M", "Modified", filetree.FileTreeStatusWarning
			tokensGo := leaf("ui/theme/tokens.go")
			tokensGo.Status, tokensGo.StatusLabel, tokensGo.StatusTone = "A", "Added", filetree.FileTreeStatusSuccess

			uiButton := dir("ui/button", true, buttonGo, leaf("ui/button/style.go"))
			uiButton.ContainsChanges = true
			uiTheme := dir("ui/theme", true, tokensGo)
			uiTheme.ContainsChanges = true
			uiRoot := dir("ui", true, uiButton, uiTheme)
			uiRoot.ContainsChanges = true

			xRoot := dir("x", true, leaf("x/composer.go"))
			ignored := dir("dist", false, leaf("dist/bundle.wasm"))
			ignored.Ignored = true

			st := &filetree.State{
				Ref:   filetree.FileRef{Server: "local", Session: "visual", Root: root, Source: "memory", Window: "tree"},
				CWD:   root,
				Nodes: []*filetree.FileNode{uiRoot, xRoot, ignored, leaf("go.mod"), leaf("README.md")},
			}
			st.SetSelected("ui/button/button.go")
			st.SetActive(filetree.Item{Ref: st.Ref, ID: "ui/button/button.go"})

			return func() {
				filetree.FileTree(st, filetree.Options{
					Label:       prop.Str("Workspace files"),
					Height:      280,
					Density:     filetree.FileTreeDensityCompact,
					FolderClick: filetree.FileTreeFolderClickToggle,
					IconTint:    theme.TintPercent(60),
				}).Key("visual-filetree")
			}, nil
		},
	}
}
