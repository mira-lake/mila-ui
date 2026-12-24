package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	shortcutIDs   = []string{"shortcut-keys", "shortcut-recorder", "shortcut-recorder-conflict", "shortcut-recorder-compact"}
	shortcutCodes = []string{"ShortcutKeys-01", "ShortcutRecorder-01", "ShortcutRecorder-02", "ShortcutRecorder-03"}
	shortcutPages = []int{602, 603, 604, 774}
)

const compactShortcutNarrowWidth = 330

type shortcutRowDemo struct {
	ID      string
	Title   string
	Scope   string
	Default shortcut.Chord
	Chord   *ui.Signal[shortcut.Chord]
	State   shortcut.RecorderState
}

type shortcutDemo struct {
	initialized       bool
	Mac               *ui.Signal[bool]
	SmallCaps         *ui.Signal[bool]
	LivePressed       *ui.Signal[bool]
	Muted             *ui.Signal[bool]
	AllowSingleKey    *ui.Signal[bool]
	Disabled          *ui.Signal[bool]
	Narrow            *ui.Signal[bool]
	ReplaceOnConflict *ui.Signal[bool]
	PrimaryDefault    shortcut.Chord
	PrimaryChord      *ui.Signal[shortcut.Chord]
	PrimaryState      shortcut.RecorderState
	LastChange        *ui.Signal[string]
	Rows              [5]shortcutRowDemo
}

type shortcutFamily struct {
	Forms    [4]shortcutDemo
	Modules  [4]shortcutDemo
	Previews [4]shortcutDemo
}

func newShortcutDemo() shortcutDemo {
	cmdPalette := shortcut.NewChord(ui.Cmd, ui.KeyK)
	projSearch := shortcut.NewChord(ui.Cmd|ui.Shift, ui.KeyF)
	edFind := shortcut.NewChord(ui.Cmd, ui.KeyF)
	termFind := shortcut.NewChord(ui.Cmd, ui.KeyR)
	return shortcutDemo{
		initialized:       true,
		Mac:               ui.NewSignal(false),
		SmallCaps:         ui.NewSignal(false),
		LivePressed:       ui.NewSignal(true),
		Muted:             ui.NewSignal(false),
		AllowSingleKey:    ui.NewSignal(false),
		Disabled:          ui.NewSignal(false),
		Narrow:            ui.NewSignal(false),
		ReplaceOnConflict: ui.NewSignal(false),
		LastChange:        ui.NewSignal(""),
		PrimaryDefault:    cmdPalette,
		PrimaryChord:      ui.NewSignal(cmdPalette),
		Rows: [5]shortcutRowDemo{
			{ID: "nav.palette", Title: "RowPalette", Scope: "Always", Default: cmdPalette, Chord: ui.NewSignal(cmdPalette)},
			{ID: "nav.search", Title: "RowProjectSearch", Scope: "!terminalFocus", Default: projSearch, Chord: ui.NewSignal(projSearch)},
			{ID: "editor.find", Title: "RowEditorFind", Scope: "editorFocus", Default: edFind, Chord: ui.NewSignal(edFind)},
			{ID: "terminal.find", Title: "RowTerminalFind", Scope: "terminalFocus", Default: termFind, Chord: ui.NewSignal(termFind)},
			{ID: "view.focus", Title: "RowUnassigned", Scope: "Always", Chord: ui.NewSignal(shortcut.Chord{})},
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

func shortcutIndex(id string) int              { return stringIndex(shortcutIDs, id) }
func shortcutCopy(language, key string) string { return galleryText(language, "shortcutDemo"+key) }

func (d *shortcutDemo) platform() shortcut.Platform {
	if d.Mac.Get() {
		return shortcut.PlatformMac
	}
	return shortcut.PlatformAuto
}

func shortcutBindings(rows []shortcutRowDemo, locale string) []shortcut.Binding {
	bindings := make([]shortcut.Binding, len(rows))
	for i := range rows {
		row := &rows[i]
		bindings[i] = shortcut.Binding{
			ID: row.ID, Label: shortcutCopy(locale, row.Title), Scope: row.Scope, Chord: row.Chord.Get(),
		}
	}
	return bindings
}

// The recorder identifies the first conflict. The host policy applies to
// every overlapping command, including those outside the compact preview.
func shortcutOwners(rows []shortcutRowDemo, row *shortcutRowDemo, chord shortcut.Chord, locale string) ([]*shortcutRowDemo, []string) {
	var owners []*shortcutRowDemo
	var names []string
	if !chord.IsZero() {
		for i := range rows {
			other := &rows[i]
			if other.ID != row.ID && other.Chord.Get().Equal(chord) && shortcut.ScopesCollide(row.Scope, other.Scope) {
				owners = append(owners, other)
				names = append(names, shortcutCopy(locale, other.Title))
			}
		}
	}
	return owners, names
}

func shortcutOwnerNames(locale string, names []string) string {
	if i18n.IsChineseLocale(locale) {
		return strings.Join(names, "、")
	}
	return strings.Join(names, ", ")
}

func shortcutConflictFeedback(locale, target, chord string, names []string, transfer bool) string {
	key := "shortcutDemoEventShared"
	if transfer {
		key = "shortcutDemoEventTransferred"
	}
	return galleryText(locale, key, map[string]any{
		"target": target, "chord": chord, "other": shortcutOwnerNames(locale, names),
	})
}

func (d *shortcutDemo) conflictHint(rows []shortcutRowDemo, row *shortcutRowDemo, locale string) string {
	chord := row.State.Candidate()
	_, names := shortcutOwners(rows, row, chord, locale)
	if len(names) == 0 {
		return ""
	}
	key := "shortcutDemoConfirmShare"
	if d.ReplaceOnConflict.Get() {
		key = "shortcutDemoConfirmTransfer"
	}
	action := galleryText(locale, key, map[string]any{
		"target": shortcutCopy(locale, row.Title), "chord": chord.Format(d.platform()),
	})
	if len(names) == 1 {
		return action
	}
	return galleryText(locale, "shortcutDemoConfirmOthers", map[string]any{
		"other": shortcutOwnerNames(locale, names[1:]), "action": action,
	})
}

func (d *shortcutDemo) applyScopedChange(rows []shortcutRowDemo, row *shortcutRowDemo, ch shortcut.ChangeDetail, locale string) {
	if ch.Reason == shortcut.ChangeUseAnyway {
		owners, names := shortcutOwners(rows, row, ch.Current, locale)
		if len(owners) != 0 {
			transfer := d.ReplaceOnConflict.Peek()
			if transfer {
				for _, other := range owners {
					other.Chord.Set(shortcut.Chord{})
				}
			}
			d.LastChange.Set(shortcutConflictFeedback(locale, shortcutCopy(locale, row.Title), ch.Current.Format(d.platform()), names, transfer))
			return
		}
	}
	d.LastChange.Set(formatShortcutChange(locale, ch, d.platform()))
}

func renderShortcutExample(index int, d *shortcutDemo, preview bool) {
	c := ui.Current()
	tok := theme.TokensOf()
	label := func(key string) func() string { return func() string { return shortcutCopy(c.Locale(), key) } }
	maxW := func() float32 {
		if d.Narrow.Get() {
			return compactShortcutNarrowWidth
		}
		return 600
	}
	full := style.Of(style.Width(style.Fill), style.MinWidth(0))
	panel := style.Of(full, paintutil.PanelRadius(tok), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	body := paintutil.BodySize(tok)
	caption := paintutil.CaptionSize(tok)
	switch index {
	case 0:
		sizeFor := func(small bool) shortcut.CapSize {
			if small {
				return shortcut.CapSmall
			}
			return shortcut.CapMedium
		}
		heading := style.Of(caption, style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
		ui.Column().Style(full, style.MaxWidth(maxW), style.Gap(14)).Children(func() {
			ui.Column().Style(panel, style.Gap(8), style.Padding(14, 16)).Children(func() {
				ui.Text(label("SingleCapsHeading")).Style(heading)
				ui.DynamicOn(d.SmallCaps.Get, func(small bool) {
					capSize := sizeFor(small)
					ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
						for _, item := range []struct{ capText, spoken string }{
							{"Esc", "Escape"}, {"↵", "Enter"}, {"", "Shift"}, {"↑", "Up Arrow"}, {"Space", "Space"}, {"F5", "F5"},
						} {
							shortcut.Kbd(func() string {
								if item.capText == "" {
									return shortcut.ModifierParts(ui.Shift, d.platform())[0]
								}
								return item.capText
							}, shortcut.KbdOptions{
								Size:    capSize,
								Muted:   d.Muted.Get,
								Pressed: func() bool { return item.capText == "F5" && !preview && !d.Muted.Get() },
							}).Label(item.spoken)
						}
					})
				})
			})
			ui.Column().Style(panel, style.Gap(10), style.Padding(14, 16)).Children(func() {
				ui.Text(label("ChordCapsHeading")).Style(heading)
				type keysCfg struct {
					plat  shortcut.Platform
					small bool
					live  bool
				}
				ui.DynamicOn(func() keysCfg {
					return keysCfg{plat: d.platform(), small: d.SmallCaps.Get(), live: !preview && d.LivePressed.Get()}
				}, func(cfg keysCfg) {
					capSize := sizeFor(cfg.small)
					for i, row := range []struct {
						label string
						mods  ui.Modifiers
						key   ui.Key
					}{
						{"RowPalette", 0, ui.KeyK}, {"RowProjectSearch", ui.Shift, ui.KeyF}, {"RowTogglePanel", ui.Alt, ui.KeyB}, {"RowUnassigned", 0, 0},
					} {
						if preview && row.key == 0 {
							continue
						}
						if i > 0 {
							ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(style.Palette.Border.Alpha(.65)))
						}
						ui.Row().Style(full, style.Wrap(true), style.Justify(style.SpaceBetween), style.Align(style.Center), style.Gap(10), style.Padding(4, 0)).Children(func() {
							ui.Text(label(row.label)).Style(body, style.MinWidth(0))
							shortcut.Keys(func() shortcut.Chord {
								if row.key == 0 {
									return shortcut.Chord{}
								}
								return shortcut.NewChord(shortcut.PrimaryModifier(cfg.plat)|row.mods, row.key)
							}, shortcut.KeysOptions{
								Platform:    cfg.plat,
								Size:        capSize,
								Muted:       d.Muted.Get,
								ShowEmpty:   true,
								LivePressed: cfg.live,
							})
						})
					}
				})
			})
		})
	case 1:
		type recCfg struct {
			plat   shortcut.Platform
			single bool
		}
		ui.Column().Style(panel, style.MaxWidth(maxW), style.Gap(10), style.Padding(16)).Children(func() {
			ui.Row().Style(full, style.Wrap(true), style.Justify(style.SpaceBetween), style.Align(style.Start), style.Gap(12)).Children(func() {
				ui.Column().Style(style.MinWidth(0), style.Gap(4), style.Grow(1)).Children(func() {
					ui.Text(label("PrimaryActionTitle")).Style(body, style.FontWeight(600))
					ui.Text(label("PrimaryActionHint")).Style(caption, style.TextColor(style.Palette.TextMuted))
				})
				// Keep the recorder still when its validation hint wraps to two lines.
				controls := ui.Column().Style(style.MinWidth(0), style.Width(240), style.MaxWidth(style.Percent(100)))
				if !preview {
					controls.Style(theme.Style(func(t *theme.Tokens) style.Attr {
						return style.MinHeight(theme.ControlHeightMedium + theme.SpaceMicro + 2*t.Typography.Caption*theme.LineHeightCaption)
					}))
				}
				controls.Children(func() {
					ui.DynamicOn(func() recCfg {
						return recCfg{plat: d.platform(), single: d.AllowSingleKey.Get()}
					}, func(cfg recCfg) {
						galleryReduced(preview, func() {
							shortcut.Recorder(d.PrimaryChord, &d.PrimaryState, shortcut.RecorderOptions{
								BindingID:      prop.Str("command.palette"),
								Label:          label("PrimaryActionTitle"),
								Platform:       cfg.plat,
								Clearable:      true,
								HasReset:       prop.True,
								ResetValue:     func() shortcut.Chord { return d.PrimaryDefault },
								AllowSingleKey: cfg.single,
								OnChange:       func(ch shortcut.ChangeDetail) { d.LastChange.Set(formatShortcutChange(c.Locale(), ch, d.platform())) },
							}).Disabled(d.Disabled.Get)
						})
					})
				})
			})
		})
	case 2, 3:
		compact := index == 3
		rows := d.Rows[:4]
		if compact {
			rows = d.Rows[:]
		}
		bindings := ui.NewMemo(func() *shortcut.BindingIndex { return shortcut.IndexBindings(shortcutBindings(rows, c.Locale()), nil) })
		shown := len(rows)
		if preview {
			shown--
		}
		type scopedCfg struct {
			plat     shortcut.Platform
			autoHide bool
		}
		box := ui.Column().Style(panel, style.MaxWidth(maxW), style.Overflow(style.Clip))
		width := box.Size()
		box.Children(func() {
			ui.DynamicOn(func() scopedCfg {
				return scopedCfg{plat: d.platform(), autoHide: compact || !d.Narrow.Get()}
			}, func(cfg scopedCfg) {
				for i := range shown {
					row := &rows[i]
					opts := shortcut.RecorderOptions{
						BindingID:          prop.Str(row.ID),
						Scope:              prop.Str(row.Scope),
						Label:              label(row.Title),
						Platform:           cfg.plat,
						Compact:            true,
						AutoHideActions:    cfg.autoHide,
						HideConflictBanner: true,
						Clearable:          true,
						HasReset:           prop.True,
						ResetValue:         func() shortcut.Chord { return row.Default },
						BindingIndex:       bindings.Get,
						OnChange:           func(ch shortcut.ChangeDetail) { d.applyScopedChange(rows, row, ch, c.Locale()) },
					}
					gap, py, px, armed, hover := float32(8), float32(10), float32(16), float32(.05), float32(.035)
					if compact {
						opts.Size = theme.ControlSmall
						gap, py, px, armed, hover = 6, 5, 12, .06, .04
					}
					if i > 0 {
						ui.Box().Style(style.Width(style.Fill), style.Padding(0, px)).Children(func() {
							ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(style.Palette.Border.Alpha(.45)))
						})
					}
					ui.Column().Key(row.ID).Style(full, style.Gap(gap), style.Padding(py, px), style.Dynamic(func() style.Attr {
						if row.State.Recording() {
							return style.Background(tok.Get().Action.InlineText.Alpha(armed))
						}
						if !preview && !d.Disabled.Get() && !row.State.HasConflict() {
							return style.Hover(style.Background(style.Palette.Text.Alpha(hover)))
						}
						return style.Background(style.Transparent)
					})).Children(func() {
						if compact {
							ui.Row().Style(full, style.Wrap(true), style.Align(style.Center), style.GapX(10), style.GapY(4)).Children(func() {
								ui.Row().Style(style.Basis(116), style.Grow(1), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.GapX(8), style.GapY(3)).Children(func() {
									title := label(row.Title)
									ui.Text(title).Style(style.FontSize(13), style.FontWeight(500), style.TextColor(style.Palette.Text), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.MaxWidth(style.Percent(100))).Tooltip(title)
									ui.Show(func() bool { return row.Scope != "Always" || width.Get().Width > compactShortcutNarrowWidth }, func() { shortcutScope(row.Scope, true) })
								})
								galleryReduced(preview, func() {
									shortcut.Recorder(row.Chord, &row.State, opts).Style(style.MarginStart(style.AutoMargin)).Disabled(d.Disabled.Get)
								})
							})
						} else {
							ui.Row().Style(full, style.Wrap(true), style.Justify(style.SpaceBetween), style.Align(style.Center), style.Gap(12)).Children(func() {
								ui.Column().Style(style.MinWidth(140), style.Grow(1), style.Gap(3)).Children(func() {
									ui.Text(label(row.Title)).Style(body, style.FontWeight(500), style.TextColor(style.Palette.Text))
									ui.Row().Style(style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Gap(6)).Children(func() {
										ui.Text(label("WhenLabel")).Style(style.FontSize(11), paintutil.MutedText(tok))
										shortcutScope(row.Scope, false)
									})
								})
								galleryReduced(preview, func() {
									shortcut.Recorder(row.Chord, &row.State, opts).Disabled(d.Disabled.Get)
								})
							})
						}
						ui.Show(row.State.HasConflict, func() {
							ui.Column().Style(full, style.Gap(theme.SpaceMicro)).Children(func() {
								galleryReduced(preview, func() {
									shortcut.ConflictBanner(row.Chord, &row.State, opts).Disabled(d.Disabled.Get)
								})
								ui.Text(func() string { return d.conflictHint(rows, row, c.Locale()) }).Style(
									full, caption, style.PaddingX(theme.SpaceControl),
									style.TextColor(func() style.Color { return tok.Get().Status.Warning.Text }),
								)
							})
						})
					})
				}
			})
		})
	}
}

func shortcutScope(scope string, compact bool) {
	chip := ui.Text(scope).Style(style.FontSize(11), theme.Style(func(t *theme.Tokens) style.Attr {
		color, alpha := style.Palette.TextMuted, float32(.055)
		if t.Mode == theme.AppearanceBlack {
			alpha = .085
		}
		if scope == "Always" {
			color, alpha = t.Text.Muted, .03
			if t.Mode == theme.AppearanceBlack {
				alpha = .045
			}
		}
		return style.Of(style.Font(t.Typography.MonoFont), style.TextColor(color), style.Background(style.Palette.Text.Alpha(alpha)))
	}))
	if !compact {
		chip.Style(style.Padding(1, 6), style.Radius(4))
		return
	}
	chip.Style(style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.MaxWidth(style.Percent(100)), style.NoShrink(true))
	if scope == "Always" {
		chip.Style(style.Background(style.Transparent))
	} else {
		chip.Style(style.Padding(1, 5), style.Radius(4)).Tooltip(scope)
	}
}

func shortcutFeedback(change *ui.Signal[string]) {
	ui.Show(textDiffers(change, ""), func() {
		ui.Text(change).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
	})
}

func formatShortcutChange(language string, ch shortcut.ChangeDetail, plat shortcut.Platform) string {
	switch ch.Reason {
	case shortcut.ChangeCleared:
		return galleryText(language, "shortcutDemoEventCleared", map[string]any{"id": ch.ID})
	case shortcut.ChangeReset:
		return galleryText(language, "shortcutDemoEventReset", map[string]any{"id": ch.ID, "chord": ch.Current.Format(plat)})
	default:
		return galleryText(language, "shortcutDemoEventRecorded", map[string]any{"id": ch.ID, "chord": ch.Current.Format(plat)})
	}
}

func (s *State) shortcutSections(index int) documentDetail {
	d := s.Shortcuts.owner(index, false, s.Browser.ModuleStageOnly)
	var feedback func()
	if index > 0 {
		feedback = func() { shortcutFeedback(d.LastChange) }
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: shortcutCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderShortcutExample(index, d, false)
			},
			Settings: func() {
				c := ui.Current()
				t := func(key string) string { return shortcutCopy(c.Locale(), key) }
				ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.Mac, checkbox.Options{Label: func() string { return t("MacSymbols") }})
					checkbox.Checkbox(d.Narrow, checkbox.Options{Label: func() string { return t("NarrowWidth") }})
					switch index {
					case 0:
						checkbox.Checkbox(d.SmallCaps, checkbox.Options{Label: func() string { return t("SmallCaps") }})
						checkbox.Checkbox(d.LivePressed, checkbox.Options{Label: func() string { return t("LivePressed") }})
						checkbox.Checkbox(d.Muted, checkbox.Options{Label: func() string { return t("MutedCaps") }})
					case 1:
						checkbox.Checkbox(d.AllowSingleKey, checkbox.Options{Label: func() string { return t("AllowSingleKey") }})
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return t("Disabled") }})
					case 2, 3:
						checkbox.Checkbox(d.ReplaceOnConflict, checkbox.Options{Label: func() string { return t("ReplaceConflict") }})
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return t("Disabled") }})
						button.Button(func() string { return t("ResetAllRows") }, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(func() {
							for i := range d.Rows {
								d.Rows[i].Chord.Set(d.Rows[i].Default)
								d.Rows[i].State.Cancel()
							}
							d.LastChange.Set("")
						})
					}
				})
			},
			Feedback: feedback,
		}},
		Code: compiledExample(shortcutCodes[index]),
	}
}

func shortcutCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{
		Index:            shortcutPages[index],
		ID:               shortcutIDs[index],
		Name:             shortcutCopy("zh-Hans", fmt.Sprintf("Title%d", index)),
		ShortName:        shortcutCopy("zh-Hans", fmt.Sprintf("Title%d", index)),
		Purpose:          shortcutCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)),
		NavigationGroup:  "基础控件",
		NavigationModule: "输入框",
		Category:         "输入与选择",
		Topic:            "shortcut-recorder", Guide: "shortcut",
		sourceFile:  "shortcut.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.shortcutSections(index) },
	}
}
