package visual_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func pickerAndSurfaceScenes() []visualScene {
	return []visualScene{
		calendarDateReelScene(),
		colorPickerPanelScene(),
		sliderPrecisionScene(),
		tabsSurfaceScene(),
		dialogOverlayScene(),
		commandPaletteOpenScene(),
	}
}

func calendarDateReelScene() visualScene {
	return visualScene{
		name:   "calendar-datereel",
		width:  640,
		height: 360,
		build: func(_ *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			today := fixedVisualTime
			first := time.Monday
			var calState calendar.State
			calVal := ui.NewSignalFunc(calendar.CalendarValue{
				DateRange: calendar.DateRange{
					Start: time.Date(2026, time.May, 12, 0, 0, 0, 0, time.UTC),
					End:   time.Date(2026, time.May, 18, 0, 0, 0, 0, time.UTC),
				},
			}, nil)

			var reelState calendar.DateReelState
			reelVal := ui.NewSignal(time.Date(2026, time.May, 15, 14, 30, 0, 0, time.UTC))

			return func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.SpaceGroup), s.Align(s.Start), s.Justify(s.Center)).Children(func() {
					calendar.Calendar(&calState, calVal, calendar.Options{
						Mode:         calendar.Range,
						Today:        func() time.Time { return today },
						WeekStartsOn: &first,
						ShowToday:    false,
					}).Label("Release window").Style(s.Width(272))

					calendar.DateReel(&reelState, reelVal, calendar.DateReelOptions{
						Label:      prop.Str("Review schedule"),
						Title:      prop.Str("Review deadline"),
						Today:      func() time.Time { return today },
						Layout:     calendar.DateReelCalendar,
						Clock:      calendar.DateReelClock24,
						MinuteStep: 5,
						Constraints: func() calendar.DateConstraints {
							return calendar.DateConstraints{
								Min: time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
								Max: time.Date(2028, time.December, 31, 0, 0, 0, 0, time.UTC),
							}
						},
						ConfirmLabel: prop.Str("Apply"),
						ShowCancel:   true,
					})
				})
			}, nil
		},
	}
}

func colorPickerPanelScene() visualScene {
	return visualScene{
		name:   "colorpicker-panel",
		width:  340,
		height: 436,
		build: func(t *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			state := colorpicker.NewState(true, colorpicker.FormatHex)
			t.Cleanup(state.Dismiss)
			accent := ui.NewSignal(s.RGBA(37, 99, 235, 224))
			swatches := ui.NewSignalFunc([]s.Color{
				s.Hex("#2563eb"),
				s.Hex("#0d9488"),
				s.Hex("#16a34a"),
				s.Hex("#d97706"),
				s.Hex("#dc2626"),
				s.Hex("#7c3aed"),
			}, nil)

			return func() {
				tok := theme.TokensOf()
				colorpicker.ColorPicker(state, accent, colorpicker.Options{
					Label:            prop.Str("Accent color"),
					Background:       func() s.Color { return tok.Get().Surface.Canvas },
					ShowContrast:     true,
					Swatches:         swatches.Get,
					MaxSwatches:      6,
					OnSwatchesChange: swatches.Set,
				})
			}, nil
		},
	}
}

func sliderPrecisionScene() visualScene {
	return visualScene{
		name:   "slider-precision",
		width:  520,
		height: 260,
		build: func(_ *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			precision := ui.NewSignal(60.0)
			low := ui.NewSignal(25.0)
			high := ui.NewSignal(75.0)
			elastic := ui.NewSignal(68.0)

			return func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceSection)).Children(func() {
					slider.Slider(precision, 0, 100, slider.Options{
						Label:     prop.Str("Precision scale"),
						Step:      10,
						StartIcon: icons.Volume1(),
						EndIcon:   icons.Volume2(),
						Marks: []slider.SliderMark{
							{Value: 0, Label: "0"},
							{Value: 25, Label: "25"},
							{Value: 50, Label: "50"},
							{Value: 75, Label: "75"},
							{Value: 100, Label: "100"},
						},
					})

					slider.RangeSlider(low, high, 0, 100, slider.Options{
						Label: prop.Str("Target window"),
						Step:  5,
						Marks: []slider.SliderMark{
							{Value: 0, Label: "0%"},
							{Value: 50, Label: "50%"},
							{Value: 100, Label: "100%"},
						},
					})

					slider.ElasticSlider(elastic, 0, 100, slider.ElasticSliderOptions{
						Label: prop.Str("Output gain"),
					})
				})
			}, nil
		},
	}
}

func tabsSurfaceScene() visualScene {
	return visualScene{
		name:   "tabs-surface",
		width:  560,
		height: 240,
		build: func(_ *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			lineSelected := ui.NewSignal("overview")
			deckSelected := ui.NewSignal("diff")

			lineItems := []tabs.Item{
				{
					ID: "overview", Label: "Overview", Icon: icons.Layers(),
					Content: func() {
						ui.Text("Underline tab panel with status badges and trailing metadata.")
					},
				},
				{
					ID: "changes", Label: "Changes", Icon: icons.GitBranch(), Attention: "3 updates",
					Content: func() { ui.Text("Pending changes") },
				},
				{
					ID: "logs", Label: "Build log", Icon: icons.Terminal(), Closable: true,
					Content: func() { ui.Text("Build output") },
				},
			}

			deckItems := []tabs.Item{
				{
					ID: "source", Label: "config.go", Icon: icons.Code(), Closable: true,
					Content: func() { ui.Text("Source buffer") },
				},
				{
					ID: "diff", Label: "renderer.go", Icon: icons.FileText(), Closable: true, Attention: "Modified",
					Content: func() {
						ui.Text("Deck tab strip renders elevated active cards with close and add controls.")
					},
				},
				{
					ID: "notes", Label: "notes.md", Icon: icons.Bookmark(), Closable: true,
					Content: func() { ui.Text("Documentation") },
				},
			}

			return func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceSection)).Children(func() {
					tabs.Tabs(lineSelected, lineItems, tabs.Options{
						Label:   prop.Str("Primary navigation"),
						Variant: tabs.Line,
						OnClose: func(string) {},
						Trailing: func() {
							badge.Badge(badge.Options{
								Text: prop.Str("3"),
								Tone: func() badge.Tone { return badge.Brand },
							})
						},
					})

					tabs.Tabs(deckSelected, deckItems, tabs.Options{
						Label:   prop.Str("Open files"),
						Variant: tabs.Deck,
						OnClose: func(string) {},
						OnAdd:   func() {},
						Trailing: func() {
							badge.Badge(badge.Options{
								Text: prop.Str("2 open"),
								Tone: func() badge.Tone { return badge.Neutral },
							})
						},
					})
				})
			}, nil
		},
	}
}

func dialogOverlayScene() visualScene {
	return visualScene{
		name:   "dialog-overlay",
		width:  560,
		height: 320,
		build: func(_ *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			open := ui.NewSignal(true)
			scroll := ui.NewScrollState()

			return func() {
				tok := theme.TokensOf()
				ui.Column().Style(s.Gap(theme.SpaceTight)).Children(func() {
					ui.Text("Workspace settings").Style(s.FontWeight(s.Semibold), s.FontSize(16))
					ui.Text("Background workspace content framed behind the active modal dialog.").Style(
						s.TextColor(func() s.Color { return tok.Get().Text.Secondary }),
					)
				})

				surface.Dialog(open, surface.DialogOptions{
					Title:       prop.Str("Archive workspace"),
					Description: prop.Str("Archived workspaces stay searchable and read-only."),
					Width:       420,
					Icon:        icons.Info(),
				}, func() {
					ui.Text("You can restore this workspace at any time from the archive panel. Active drafts remain saved locally.").Style(
						theme.Style(func(t *theme.Tokens) s.Attr { return s.FontSize(t.Typography.Body) }),
						s.LineHeight(1.6),
					)
				}, func() {
					button.Button("Cancel", button.Options{
						Style: button.Style{Variant: button.Quiet},
					}).OnClick(func() { open.Set(false) })
					button.Button("Archive", button.Options{
						Style: button.Style{Variant: button.Primary},
					}).OnClick(func() { open.Set(false) })
				}, scroll)
			}, nil
		},
	}
}

func commandPaletteOpenScene() visualScene {
	return visualScene{
		name:   "commandpalette-open",
		width:  600,
		height: 380,
		build: func(_ *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			state := commandpalette.NewState()
			state.Open.Set(true)
			state.Query.Set("re")

			items := []commandpalette.Item{
				{ID: "new-repo", Label: "Create repository", Group: "Suggestions", Scope: "commands", Icon: icons.FolderPlus(), Shortcut: []string{"Ctrl", "N"}},
				{ID: "refresh", Label: "Refresh workspace index", Group: "Suggestions", Scope: "commands", Icon: icons.ArrowLeftRight(), Shortcut: []string{"Ctrl", "R"}},
				{ID: "release", Label: "Release checklist", Group: "Recent documents", Scope: "docs", Icon: icons.CircleDot(), IconColor: &s.Palette.Warning, Meta: "REL-104"},
				{ID: "review", Label: "Review visual baselines", Group: "Recent documents", Scope: "docs", Icon: icons.CircleDot(), IconColor: &s.Palette.Success, Meta: "DOC-211"},
				{ID: "readme", Label: "Read architecture guide", Group: "Navigation", Scope: "nav", Icon: icons.FileText(), Shortcut: []string{"G", "R"}},
				{ID: "reports", Label: "Go to Reports", Group: "Navigation", Scope: "nav", Icon: icons.House(), Shortcut: []string{"G", "P"}},
			}
			scopes := []commandpalette.Scope{
				{ID: "", Label: "All"},
				{ID: "commands", Label: "Commands"},
				{ID: "docs", Label: "Documents"},
				{ID: "nav", Label: "Navigation"},
			}

			return func() {
				ui.Text("Command workspace")
				commandpalette.Palette(state, items, commandpalette.Options{
					Width:     520,
					MaxHeight: 332,
					Scopes:    func() []commandpalette.Scope { return scopes },
					OnChoose:  func(string) {},
				})
			}, nil
		},
	}
}
