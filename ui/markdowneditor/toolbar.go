package markdowneditor

import (
	"runtime"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	toolbarHeight          float32 = 36
	compactModeToggleWidth float32 = 420
	floatingFormatMaxW     float32 = 340
	floatingFormatMinW     float32 = 120
	floatingFormatChromeW  float32 = 32
)

func shortcutHint(macHint, otherHint string) string {
	if runtime.GOOS == "darwin" {
		return macHint
	}
	return otherHint
}

func (v *view) action(b ui.Element, run func()) {
	guard := mount.GuardPress(b, v.probe, func() uint64 { return v.epoch }, func() bool { return !v.available() })
	b.OnClick(func() {
		if guard.AllowClick() {
			run()
		}
	})
}

func (v *view) header() {
	o := v.o
	barGap, trailingGap := theme.SpaceTight, theme.SpaceInline
	if o.Leading != nil {
		barGap, trailingGap = theme.SpaceMicro, theme.SpaceHairline
	}
	bar := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(toolbarHeight), s.NoShrink(true),
		s.Padding(0, theme.SpaceTight), s.Gap(barGap), s.Align(s.Center), s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
		s.Dynamic(func() s.Attr {
			tok := v.tokens.Get()
			color := tok.Border.Hairline
			if o.Leading != nil {
				color = seamdivider.SeamColor(*tok)
			}
			return s.Of(v.barStyle(tok), s.BorderColor(color))
		}))
	size := bar.Size()
	bar.Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceMicro), s.Align(s.Center)).Children(func() {
			if o.Leading != nil {
				o.Leading()
			} else {
				v.editControls(false)
			}
			ui.Show(func() bool { return v.Frontmatter() != "" }, v.frontmatterButton)
			if o.LeadingActions != nil {
				o.LeadingActions()
			}
		})
		ui.Row().Style(s.NoShrink(true), s.Gap(trailingGap), s.Align(s.Center)).Children(func() {
			if o.Leading != nil {
				v.editControls(true)
				divider.Divider(divider.Options{Orientation: ui.Vertical, Hairline: true, Length: 16, Decorative: true}).Style(s.Margin(0, theme.SpaceHairline))
			}
			if o.Actions != nil {
				ui.Row().Style(s.NoShrink(true), s.Gap(theme.SpaceMicro), s.Align(s.Center)).Children(o.Actions)
			}
			if o.OnSave != nil {
				ui.Show(func() bool {
					return !v.autoSave() && (!readers.Resolve(o.HideSaveWhenClean, o.HideSaveWhenCleanFunc) || v.Dirty())
				}, v.saveButton)
			}
			ui.DynamicOn(func() bool {
				w := size.Get().Width
				return readers.Resolve(o.CompactModeToggle, o.CompactModeToggleFunc) || o.Leading != nil && w > 0 && w < compactModeToggleWidth
			}, v.modeSwitch)
			if o.TrailingActions != nil {
				ui.Row().Style(s.NoShrink(true), s.Gap(theme.SpaceHairline), s.Align(s.Center)).Children(o.TrailingActions)
			}
		})
	})
}

func (v *view) saveButton() {
	canSave := func() bool { return !v.readOnly() && v.Dirty() }
	label := v.label("Save")
	tip := func() string { return label() + " (" + shortcutHint("⌘S", "Ctrl+S") + ")" }
	ui.DynamicOn(func() button.Variant {
		if canSave() {
			return button.Primary
		}
		return button.Quiet
	}, func(variant button.Variant) {
		b := button.IconButton(label, icons.Save(), button.Style{
			Variant: variant,
			Size:    button.Compact,
		}).Disabled(func() bool { return !canSave() }).KeepFocus().Tooltip(tip).Description(tip).KeyShortcuts(ui.Cmd, ui.KeyS)
		v.action(b, func() {
			if !v.autoSave() {
				v.save()
			}
		})
	})
}

func (v *view) editControls(iconOnly bool) {
	for _, redo := range []bool{false, true} {
		name, icon, mods, hint, can := "Undo", icons.Undo2(), ui.Cmd, shortcutHint("⌘Z", "Ctrl+Z"), v.CanUndo
		if redo {
			name, icon, mods, hint, can = "Redo", icons.Redo2(), ui.Cmd|ui.Shift, shortcutHint("⇧⌘Z", "Ctrl+Shift+Z"), v.CanRedo
		}
		label := v.label(name)
		tip := func() string { return label() + " (" + hint + ")" }
		b := button.IconButton(label, icon, button.Style{
			Variant: button.Quiet, Size: button.Compact}).Disabled(func() bool { return v.readOnly() || !can() }).KeepFocus().Tooltip(tip).Description(tip).KeyShortcuts(mods, ui.KeyZ)
		v.action(b, func() { v.history(redo) })
	}
	visible := func() bool { return v.Mode() == ModeRich && v.FormattingOpen() }
	v.toggle = button.Button(v.label("FormatToggle"), button.Options{
		Icon: icons.Type,
		Style: button.Style{
			Variant: button.Quiet, Size: button.Compact, IconOnly: iconOnly,
			Selected: visible},
	}).Disabled(func() bool { return v.Mode() != ModeRich }).KeepFocus().Tooltip(v.label("FormatToggleTip")).Expanded(visible)
	v.action(v.toggle, func() {
		if v.Mode() == ModeRich {
			v.SetFormattingOpen(!v.FormattingOpen())
		}
	})
}

func (v *view) frontmatterButton() {
	label := func() string {
		lines := v.Info().FrontmatterLines
		if lines == 0 {
			lines = strings.Count(strings.TrimSpace(v.Frontmatter()), "\n") + 1
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "markdownEditorFrontmatterPill", map[string]any{"count": lines})
	}
	// HoverCard owns the anchor's ObserveInput slot.
	var b ui.Element
	wrapper := ui.Box().Style(s.NoShrink(true))
	wrapper.Children(func() {
		b = button.IconButton(label, icons.Braces(), button.Style{
			Variant: button.Quiet, Size: button.Compact,
		}).KeepFocus().Style(s.NoShrink(true)).Tooltip("")
	})
	// Keep the document identity on the wrapper so a held key or button
	// cannot switch modes in a replacement document.
	var pointer, space uint64
	var primary, stale bool
	wrapper.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			pointer, primary, stale = v.epoch, ev.Button == 0, false
		case ui.InputPointerUp:
			stale = ev.Button == 0 && (!primary || pointer != v.epoch)
			primary = false
		case ui.InputKeyDown:
			stale = false
			if ev.Key == ui.KeySpace && !ev.Repeat {
				space = v.epoch
			}
		case ui.InputKeyUp:
			stale = ev.Key == ui.KeySpace && space != v.epoch
		}
		if stale {
			v.c.Post(func() { stale = false })
		}
	})
	release := mount.GuardRelease(b, v.probe.IsDisabledSync)
	b.OnClick(func() {
		if !release.ConsumeBlocked() && !stale {
			v.changeMode(ModeSource)
		}
	})
	theme.WithReducedMotion(readers.Func[bool](func() bool { return v.reduced() }), func() {
		hovercard.HoverCard(b, hovercard.Options{
			Scope: &v.preview, Placement: hovercard.BottomStart, Width: 280, MaxHeight: 240,
			Disabled: func() bool { return v.disabled() },
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
					ui.Icon(icons.Braces()).Style(s.Size(theme.IconSmall), s.TextColor(s.Palette.TextMuted), s.NoShrink(true)).AccessHidden(true)
					ui.Text(label).Style(paintutil.CaptionSize(v.tokens),
						s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
				})
				ui.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceTight), s.BorderWidth(theme.BorderWidthBase),
					s.Dynamic(func() s.Attr {
						tok := v.tokens.Get()
						return s.Of(s.Background(tok.RestingSurface(tok.Surface.Inset)), s.BorderColor(tok.Border.Hairline), s.Radius(tok.Radius.Control))
					})).Children(func() {
					ui.Text(func() string { return strings.TrimSpace(v.Frontmatter()) }).Style(s.Dynamic(func() s.Attr {
						tok := v.tokens.Get()
						return s.Of(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Secondary))
					}))
				})
				ui.Text(v.label("FrontmatterClickHint")).Style(s.SingleLine(true), s.TextColor(s.Palette.TextMuted),
					paintutil.MicroSize(v.tokens))
			})
		})
	}).Style(paintutil.AnchorStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)
}

func (v *view) modeSwitch(compact bool) {
	if compact {
		source := func() bool { return v.Mode() == ModeSource }
		label := func() string {
			if source() {
				return v.text("SwitchToRich")
			}
			return v.text("SwitchToSource")
		}
		b := button.Button(label, button.Options{
			Icon: func() *ui.SVG {
				if source() {
					return icons.BookOpen()
				}
				return icons.CodeXml()
			},
			Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true, Selected: source},
		}).KeepFocus().Style(s.NoShrink(true))
		v.action(b, func() {
			if source() {
				v.changeMode(ModeRich)
			} else {
				v.changeMode(ModeSource)
			}
		})
		return
	}
	ui.DynamicOn(func() uint64 { v.revisionSignal().Get(); return v.generation }, func(owner uint64) {
		selected := ui.NewSignal(readers.UntrackValue(v.Mode))
		readers.WatchSnapshot(v.Mode, func(m, _ Mode) { selected.Set(m) })
		theme.WithReducedMotion(readers.Func[bool](v.reduced), func() {
			segmented.Segmented(selected, func() []segmented.SegmentOption {
				return []segmented.SegmentOption{
					{ID: string(ModeRich), Label: v.text("ModeRich")},
					{ID: string(ModeSource), Label: v.text("ModeSource")},
				}
			}, segmented.Options{
				Label: v.label("ModeLabel"), Size: button.Compact,
				OnChange: func(id string) {
					if owner == v.generation {
						v.changeMode(normalizeMode(Mode(id)))
					}
					selected.Set(v.Mode())
				},
			}).Style(s.NoShrink(true))
		}).Style(s.NoShrink(true))
	})
}
