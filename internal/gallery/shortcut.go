package gallery

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var shortcutIDs = []string{"shortcut-keys", "shortcut-recorder", "shortcut-recorder-conflict"}

type shortcutRowDemo struct {
	ID      string
	Title   string
	Scope   string
	Default shortcut.Chord
	Chord   shortcut.Chord
	State   shortcut.RecorderState
}

type shortcutCodeKey struct {
	index                                                  int
	language                                               string
	mac, smallCaps, livePressed, muted                     bool
	allowSingleKey, disabled, narrow, replaceOnConflictUse bool
	primaryChord, row0, row1, row2, row3                   string
}

type shortcutDemo struct {
	initialized       bool
	Mac               bool
	SmallCaps         bool
	LivePressed       bool
	Muted             bool
	AllowSingleKey    bool
	Disabled          bool
	Narrow            bool
	ReplaceOnConflict bool
	PrimaryDefault    shortcut.Chord
	PrimaryChord      shortcut.Chord
	PrimaryState      shortcut.RecorderState
	LastChange        string
	Rows              [4]shortcutRowDemo
	code              exampleCodeCache[shortcutCodeKey]
}

type shortcutFamily struct {
	Forms    [3]shortcutDemo
	Modules  [3]shortcutDemo
	Previews [3]shortcutDemo
}

func newShortcutDemo() shortcutDemo {
	cmdPalette := shortcut.NewChord(ui.Cmd, ui.KeyK)
	projSearch := shortcut.NewChord(ui.Cmd|ui.Shift, ui.KeyF)
	edFind := shortcut.NewChord(ui.Cmd, ui.KeyF)
	termFind := shortcut.NewChord(ui.Cmd, ui.KeyR)
	return shortcutDemo{
		initialized:    true,
		LivePressed:    true,
		PrimaryDefault: cmdPalette,
		PrimaryChord:   cmdPalette,
		Rows: [4]shortcutRowDemo{
			{ID: "nav.palette", Title: "RowPalette", Scope: "Always", Default: cmdPalette, Chord: cmdPalette},
			{ID: "nav.search", Title: "RowProjectSearch", Scope: "!terminalFocus", Default: projSearch, Chord: projSearch},
			{ID: "editor.find", Title: "RowEditorFind", Scope: "editorFocus", Default: edFind, Chord: edFind},
			{ID: "terminal.find", Title: "RowTerminalFind", Scope: "terminalFocus", Default: termFind, Chord: termFind},
		},
	}
}

func newShortcutFamily() shortcutFamily {
	var f shortcutFamily
	for i := range f.Forms {
		f.Forms[i] = newShortcutDemo()
		f.Modules[i] = newShortcutDemo()
		f.Previews[i] = newShortcutDemo()
	}
	return f
}

func (d *shortcutDemo) ensureInit() {
	if !d.initialized {
		*d = newShortcutDemo()
	}
}

func (f *shortcutFamily) owner(index int, preview, moduleStage bool) *shortcutDemo {
	var d *shortcutDemo
	if preview {
		d = &f.Previews[index]
	} else if moduleStage {
		d = &f.Modules[index]
	} else {
		d = &f.Forms[index]
	}
	d.ensureInit()
	return d
}

func shortcutIndex(id string) int              { return slices.Index(shortcutIDs, id) }
func shortcutCopy(language, key string) string { return galleryText(language, "shortcutDemo"+key) }

func (d *shortcutDemo) platform() shortcut.Platform {
	if d.Mac {
		return shortcut.PlatformMac
	}
	return shortcut.PlatformAuto
}

func renderShortcutExample(c *ui.Context, index int, d *shortcutDemo, preview bool) {
	loc := c.Locale()
	t := func(key string) string { return shortcutCopy(loc, key) }
	plat := d.platform()
	maxW := float32(600)
	if d.Narrow {
		maxW = 330
	}

	switch index {
	case 0:
		capSize := shortcut.CapMedium
		if d.SmallCaps {
			capSize = shortcut.CapSmall
		}
		live := d.LivePressed && !preview
		ui.Column(c).FillWidth().MaxWidth(maxW).MinWidth(0).Gap(14).Children(func() {
			c.Key("single-caps")
			ui.Column(c).FillWidth().MinWidth(0).Gap(8).Padding(14, 16).Radius(theme.RadiusPanel).Background(c.Theme().Surface).Border(1, c.Theme().Border).Children(func() {
				ui.Text(c, t("SingleCapsHeading")).FontSize(theme.FontCaption).FontWeight(600).TextColor(c.Theme().TextMuted)
				ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
					for i, item := range []struct {
						capText, spoken string
						pressed         bool
					}{
						{"Esc", "Escape", false},
						{"↵", "Enter", false},
						{"⇧", "Shift", false},
						{"↑", "Up Arrow", false},
						{"Space", "Space", false},
						{"F5", "F5", !preview && !d.Muted},
					} {
						c.Key(i)
						shortcut.Kbd(c, item.capText, shortcut.KbdOptions{
							Size:        capSize,
							Pressed:     item.pressed,
							Muted:       d.Muted,
							SpokenLabel: item.spoken,
						})
					}
				})
			})

			c.Key("chords")
			ui.Column(c).FillWidth().MinWidth(0).Gap(10).Padding(14, 16).Radius(theme.RadiusPanel).Background(c.Theme().Surface).Border(1, c.Theme().Border).Children(func() {
				ui.Text(c, t("ChordCapsHeading")).FontSize(theme.FontCaption).FontWeight(600).TextColor(c.Theme().TextMuted)
				chords := []struct {
					label string
					chord shortcut.Chord
				}{
					{t("RowPalette"), shortcut.NewChord(shortcut.PrimaryModifier(plat), ui.KeyK)},
					{t("RowProjectSearch"), shortcut.NewChord(shortcut.PrimaryModifier(plat)|ui.Shift, ui.KeyF)},
					{t("RowTogglePanel"), shortcut.NewChord(shortcut.PrimaryModifier(plat)|ui.Alt, ui.KeyB)},
				}
				if !preview {
					chords = append(chords, struct {
						label string
						chord shortcut.Chord
					}{t("RowUnassigned"), shortcut.Chord{}})
				}
				for i, row := range chords {
					c.Key(i)
					if i > 0 {
						ui.Box(c).FillWidth().Height(1).Background(c.Theme().Border.Alpha(0.65))
					}
					ui.Row(c).FillWidth().MinWidth(0).Wrap().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(10).Padding(4, 0).Children(func() {
						ui.Text(c, row.label).FontSize(theme.FontBody).MinWidth(0)
						shortcut.Keys(c, row.chord, shortcut.KeysOptions{
							Platform:    plat,
							Size:        capSize,
							LivePressed: live,
							Muted:       d.Muted,
							ShowEmpty:   true,
						})
					})
				}
			})
		})

	case 1:
		ui.Column(c).FillWidth().MaxWidth(maxW).MinWidth(0).Gap(10).Padding(16).Radius(theme.RadiusPanel).Background(c.Theme().Surface).Border(1, c.Theme().Border).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Wrap().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Column(c).MinWidth(0).Gap(4).Grow(1).Children(func() {
					ui.Text(c, t("PrimaryActionTitle")).FontSize(theme.FontBody).FontWeight(600)
					ui.Text(c, t("PrimaryActionHint")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				})
				ui.Column(c).MinWidth(0).Width(240).MaxWidthPercent(100).Children(func() {
					c.Key("primary-recorder")
					shortcut.Recorder(c, &d.PrimaryChord, &d.PrimaryState, shortcut.RecorderOptions{
						BindingID:      "command.palette",
						Label:          t("PrimaryActionTitle"),
						Platform:       plat,
						Clearable:      true,
						HasReset:       true,
						ResetValue:     d.PrimaryDefault,
						AllowSingleKey: d.AllowSingleKey,
						Disabled:       d.Disabled,
						ReduceMotion:   preview,
						OnChange: func(ch shortcut.ChangeDetail) {
							d.LastChange = formatShortcutChange(loc, ch, plat)
						},
					})
				})
			})
		})

	case 2:
		bindings := make([]shortcut.Binding, len(d.Rows))
		for i := range d.Rows {
			bindings[i] = shortcut.Binding{
				ID:    d.Rows[i].ID,
				Label: t(d.Rows[i].Title),
				Scope: d.Rows[i].Scope,
				Chord: d.Rows[i].Chord,
			}
		}
		rowsShown := d.Rows[:]
		if preview {
			rowsShown = d.Rows[:3]
		}
		ui.Column(c).FillWidth().MaxWidth(maxW).MinWidth(0).Radius(theme.RadiusPanel).Background(c.Theme().Surface).Border(1, c.Theme().Border).Clip().Children(func() {
			for i := range rowsShown {
				row := &d.Rows[i]
				c.Key(row.ID)
				if i > 0 {
					ui.Box(c).FillWidth().Height(1).Background(c.Theme().Border.Alpha(0.7))
				}
				recOpts := shortcut.RecorderOptions{
					BindingID:          row.ID,
					Scope:              row.Scope,
					Label:              t(row.Title),
					Platform:           plat,
					Compact:            true,
					AutoHideActions:    !d.Narrow,
					HideConflictBanner: true,
					Clearable:          true,
					HasReset:           true,
					ResetValue:         row.Default,
					Disabled:           d.Disabled,
					ReduceMotion:       preview,
					Bindings:           bindings,
					OnChange: func(ch shortcut.ChangeDetail) {
						if ch.Reason == shortcut.ChangeUseAnyway && !ch.Current.IsZero() && d.ReplaceOnConflict {
							for j := range d.Rows {
								if d.Rows[j].ID != row.ID && !d.Rows[j].Chord.IsZero() && d.Rows[j].Chord.Equal(ch.Current) && shortcut.ScopesCollide(row.Scope, d.Rows[j].Scope) {
									d.Rows[j].Chord = shortcut.Chord{}
								}
							}
						}
						d.LastChange = formatShortcutChange(loc, ch, plat)
					},
				}
				rowBox := ui.Column(c).FillWidth().MinWidth(0).Gap(8).Padding(12, 16)
				if !preview && !d.Disabled && !row.State.HasConflict() && rowBox.Hovered() {
					rowBox.Background(c.Theme().Text.Alpha(0.035))
				}
				rowBox.Children(func() {
					ui.Row(c).FillWidth().MinWidth(0).Wrap().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(12).Children(func() {
						ui.Column(c).MinWidth(140).Grow(1).Gap(4).Children(func() {
							ui.Text(c, t(row.Title)).FontSize(theme.FontBody).FontWeight(500)
							ui.Row(c).MinWidth(0).Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
								ui.Text(c, t("WhenLabel")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
								ui.Text(c, row.Scope).Font("monospace").FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).Padding(1, 6).Radius(5).Background(theme.Colors(c.Theme().Dark).Inset).Border(1, c.Theme().Border.Alpha(0.5))
							})
						})
						c.Key("recorder")
						shortcut.Recorder(c, &row.Chord, &row.State, recOpts)
					})
					if row.State.HasConflict() {
						c.Key("conflict")
						shortcut.ConflictBanner(c, &row.Chord, &row.State, recOpts)
					}
				})
			}
		})
	}
}

func formatShortcutChange(language string, ch shortcut.ChangeDetail, plat shortcut.Platform) string {
	switch ch.Reason {
	case shortcut.ChangeCleared:
		return galleryText(language, "shortcutDemoEventCleared", map[string]any{"id": ch.ID})
	case shortcut.ChangeReset:
		return galleryText(language, "shortcutDemoEventReset", map[string]any{"id": ch.ID, "chord": ch.Current.Format(plat)})
	case shortcut.ChangeUseAnyway:
		other := ""
		if ch.Conflict != nil {
			other = ch.Conflict.Label
		}
		return galleryText(language, "shortcutDemoEventOverride", map[string]any{"id": ch.ID, "chord": ch.Current.Format(plat), "other": other})
	default:
		return galleryText(language, "shortcutDemoEventRecorded", map[string]any{"id": ch.ID, "chord": ch.Current.Format(plat)})
	}
}

func (s *State) shortcutSections(index int) []documentSection {
	return []documentSection{
		{ID: "usage", Title: shortcutCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
			d := s.Shortcuts.owner(index, false, s.Browser.ModuleStageOnly)
			var feedback func()
			if index > 0 && d.LastChange != "" {
				feedback = func() {
					ui.Text(c, d.LastChange).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				}
			}
			s.documentExample(c, documentExampleOptions{
				ID:      shortcutIDs[index],
				Label:   shortcutCopy(c.Locale(), fmt.Sprintf("Title%d", index)),
				Code:    shortcutCode(index, d, c.Locale()),
				Preview: func() { renderShortcutExample(c, index, d, false) },
				Settings: func() {
					t := func(key string) string { return shortcutCopy(c.Locale(), key) }
					ui.Row(c).Wrap().Gap(16).Children(func() {
						checkbox.Checkbox(c, &d.Mac, checkbox.CheckboxOptions{Label: t("MacSymbols")})
						checkbox.Checkbox(c, &d.Narrow, checkbox.CheckboxOptions{Label: t("NarrowWidth")})
						switch index {
						case 0:
							checkbox.Checkbox(c, &d.SmallCaps, checkbox.CheckboxOptions{Label: t("SmallCaps")})
							checkbox.Checkbox(c, &d.LivePressed, checkbox.CheckboxOptions{Label: t("LivePressed")})
							checkbox.Checkbox(c, &d.Muted, checkbox.CheckboxOptions{Label: t("MutedCaps")})
						case 1:
							checkbox.Checkbox(c, &d.AllowSingleKey, checkbox.CheckboxOptions{Label: t("AllowSingleKey")})
							checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: t("Disabled")})
						case 2:
							checkbox.Checkbox(c, &d.ReplaceOnConflict, checkbox.CheckboxOptions{Label: t("ReplaceConflict")})
							checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: t("Disabled")})
							c.Key("reset-all-rows")
							button.Button(c, t("ResetAllRows"), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small}}).OnClick(func() {
								for i := range d.Rows {
									d.Rows[i].Chord = d.Rows[i].Default
									d.Rows[i].State.Cancel()
								}
								d.LastChange = ""
							})
						}
					})
				},
				Feedback: feedback,
			})
		}},
		{ID: "contract", Title: shortcutCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, shortcutCopy(c.Locale(), fmt.Sprintf("Contract%d", index))).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func shortcutCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{
		Index:            602 + index,
		ID:               shortcutIDs[index],
		Name:             shortcutCopy("zh-Hans", fmt.Sprintf("Title%d", index)),
		ShortName:        shortcutCopy("zh-Hans", fmt.Sprintf("Title%d", index)),
		Purpose:          shortcutCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)),
		NavigationGroup:  "基础控件",
		NavigationModule: "输入框",
		Category:         "输入与选择",
		Doc:              "docs/components/shortcut-recorder.md",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.shortcutSections(index) },
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.shortcutSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
	}
}
