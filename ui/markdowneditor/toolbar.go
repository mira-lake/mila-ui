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
	floatingFormatMinW     float32 = 24
	floatingFormatChromeW  float32 = 40
)

func shortcutHint(macHint, otherHint string) string {
	if runtime.GOOS == "darwin" {
		return macHint
	}
	return otherHint
}

func bindAction(v *view, b ui.Element, run func()) {
	blocked := mount.GuardTargetRelease(b, func() func() bool {
		epoch := v.epoch
		return func() bool { return v.epoch == epoch }
	})
	b.OnClick(func() {
		if !blocked() && v.available() {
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
	bar := ui.Row().Style(
		s.Width(s.Fill), s.MinWidth(0), s.Height(toolbarHeight), s.NoShrink(true),
		s.Padding(0, theme.SpaceTight), s.Gap(barGap), s.Align(s.Center),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
		barBackgroundStyle(o.Frameless, v.tokens),
		s.BorderColor(func() s.Color {
			tok := v.tokens.Get()
			if o.Leading != nil {
				return seamdivider.SeamColor(*tok)
			}
			return tok.Border.Hairline
		}),
	).Disabled(func() bool { return v.paused() }).DimDisabled(false).
		OnKey(func(k ui.KeyEvent) bool { return v.key(k) })
	v.observeLinkPress(bar, linkEditor)
	slot := func(content func(), gap float32, sizing s.Attr) {
		row := ui.Row().Style(sizing, s.Gap(gap), s.Align(s.Center))
		v.observeLinkPress(row, linkHost)
		row.Children(content)
	}
	size := bar.Size()
	bar.Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Overflow(s.Clip), s.Gap(theme.SpaceMicro), s.Align(s.Center)).Children(func() {
			if o.Leading != nil {
				slot(o.Leading, theme.SpaceMicro, s.MinWidth(0))
			} else {
				mount.KeyedBool(func() bool { w := size.Get().Width; return w > 0 && w < compactModeToggleWidth }, func(compact bool) { v.editControls(compact) })
			}
			ui.Show(func() bool { v.metrics.Get(); return ui.Untrack(func() string { return v.Frontmatter() }) != "" }, func() { v.frontmatterButton() })
			if o.LeadingActions != nil {
				slot(o.LeadingActions, theme.SpaceMicro, s.NoShrink(true))
			}
		})
		ui.Row().Style(s.NoShrink(true), s.Gap(trailingGap), s.Align(s.Center)).Children(func() {
			if o.OnSave != nil && o.HideSaveWhenClean {
				ui.Show(func() bool {
					return !v.autoSave() && v.displayDirty()
				}, func() { v.saveButton() })
			}
			if o.Leading != nil {
				v.editControls(true)
				divider.Divider(divider.Options{Orientation: ui.Vertical, Hairline: true, Length: 16, Decorative: true}).Style(s.Margin(0, theme.SpaceHairline))
			}
			if o.Actions != nil {
				slot(o.Actions, theme.SpaceMicro, s.NoShrink(true))
			}
			if o.OnSave != nil && !o.HideSaveWhenClean {
				ui.Show(func() bool {
					return !v.autoSave()
				}, func() { v.saveButton() })
			}
			mount.KeyedBool(func() bool {
				w := size.Get().Width
				return o.CompactModeToggle || w > 0 && w < compactModeToggleWidth
			}, func(compact bool) { v.modeSwitch(compact) })
			if o.TrailingActions != nil {
				slot(o.TrailingActions, theme.SpaceHairline, s.NoShrink(true))
			}
		})
	})
}

func (v *view) saveButton() {
	canSave := func() bool { return v.canSave(v.displayDirty) }
	label := v.label("Save")
	tip := func() string { return label() + " (" + shortcutHint("⌘S", "Ctrl+S") + ")" }
	mount.KeyedInt(func() int {
		if canSave() {
			return int(button.Primary)
		}
		return int(button.Quiet)
	}, func(raw int) {
		variant := button.Variant(raw)
		b := button.IconButton(label, icons.Save(), button.Style{
			Variant: variant,
			Size:    button.Compact,
		}).Disabled(func() bool { return !canSave() }).KeepFocus().Tooltip(tip).KeyShortcuts(ui.Cmd, ui.KeyS)
		bindAction(v, b, func() {
			if !v.autoSavePeek() {
				v.save()
			}
		})
	})
}

func (v *view) editControls(iconOnly bool) {
	for _, redo := range []bool{false, true} {
		name, icon, mods, hint := "Undo", icons.Undo2(), ui.Cmd, shortcutHint("⌘Z", "Ctrl+Z")
		can := func() bool { return v.CanUndo() }
		if redo {
			name, icon, mods, hint = "Redo", icons.Redo2(), ui.Cmd|ui.Shift, shortcutHint("⇧⌘Z", "Ctrl+Shift+Z")
			can = func() bool { return v.CanRedo() }
		}
		label := v.label(name)
		tip := func() string { return label() + " (" + hint + ")" }
		b := button.IconButton(label, icon, button.Style{
			Variant: button.Quiet, Size: button.Compact,
		}).Disabled(func() bool { return v.readOnly() || !can() }).KeepFocus().Tooltip(tip).KeyShortcuts(mods, ui.KeyZ)
		bindAction(v, b, func() { v.history(redo) })
	}
	visible := func() bool { return v.Mode() == ModeRich && v.FormattingOpen() }
	tog := button.Button(v.label("FormatToggle"), button.Options{
		Icon: icons.Type,
		Style: button.Style{
			Variant: button.Quiet, Size: button.Compact, IconOnly: iconOnly,
			Selected: visible,
		},
	}).Disabled(func() bool { return v.Mode() != ModeRich }).KeepFocus().Tooltip(v.label("FormatToggleTip")).Expanded(visible)
	v.toggle = tog
	ui.OnCleanup(func() {
		if v.toggle == tog {
			v.toggle = ui.Element{}
		}
		tog = ui.Element{}
	})
	bindAction(v, tog, func() {
		if v.Mode() == ModeRich {
			v.SetFormattingOpen(!v.FormattingOpen())
		}
	})
}

func (v *view) frontmatterButton() {
	label := func() string {
		v.metrics.Get()
		lines := strings.Count(strings.TrimSpace(ui.Untrack(func() string { return v.Frontmatter() })), "\n") + 1
		return i18n.TextFor(i18n.ResolveLocaleIn(v.ctx()), "markdownEditorFrontmatterPill", map[string]any{"count": lines})
	}
	// Keep the document identity on the wrapper via mount.ObserveInput so a
	// held key or button cannot switch modes in a replacement document.
	var b ui.Element
	wrapper := ui.Box().Style(s.NoShrink(true))
	wrapper.Children(func() {
		b = button.IconButton(label, icons.Braces(), button.Style{
			Variant: button.Quiet, Size: button.Compact,
		}).KeepFocus().Style(s.NoShrink(true)).Tooltip("")
	})
	blocked := v.guardPress(wrapper)
	mount.BindRootGuardedClick(b, func() bool {
		return !blocked() && v.available()
	}, func() {
		v.changeMode(ModeSource)
	})
	hovercard.HoverCard(b, hovercard.Options{
		Scope: &v.preview, Placement: hovercard.BottomStart, Width: 280, MaxHeight: 240,
		Disabled: func() bool { return v.paused() || v.hostDisabled.Get() },
	}, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
				ui.Icon(icons.Braces()).Style(s.Size(theme.IconSmall), s.TextColor(s.Palette.TextMuted), s.NoShrink(true)).AccessHidden(true)
				ui.Text(label).Style(paintutil.CaptionSize(v.tokens),
					s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
			})
			ui.Box().Style(
				s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceTight), s.BorderWidth(theme.BorderWidthBase),
				s.Background(func() s.Color { tok := v.tokens.Get(); return tok.RestingSurface(tok.Surface.Inset) }),
				paintutil.BorderHairline(v.tokens),
				paintutil.ControlRadius(v.tokens),
			).Children(func() {
				ui.Text(func() string { return strings.TrimSpace(v.Frontmatter()) }).Style(
					s.Font(func() string { return v.tokens.Get().Typography.MonoFont }),
					paintutil.MicroSize(v.tokens),
					paintutil.SecondaryText(v.tokens),
				)
			})
			ui.Text(v.label("FrontmatterClickHint")).Style(s.SingleLine(true), s.TextColor(s.Palette.TextMuted),
				paintutil.MicroSize(v.tokens))
		})
	})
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
		bindAction(v, b, func() {
			if source() {
				v.changeMode(ModeRich)
			} else {
				v.changeMode(ModeSource)
			}
		})
		return
	}
	mount.KeyedUint64(func() uint64 { v.revisionSignal().Get(); return v.generation }, func(owner uint64) {
		var initMode Mode
		readers.Untrack(func() { initMode = v.Mode() })
		selected := ui.NewSignal(string(initMode))
		readers.WatchString(func() string { return string(v.Mode()) }, func(m, _ string) { selected.Set(m) })
		var blocked func() bool
		control := segmented.Segmented(selected, func() []segmented.SegmentOption {
			return []segmented.SegmentOption{
				{ID: string(ModeRich), Label: v.text("ModeRich")},
				{ID: string(ModeSource), Label: v.text("ModeSource")},
			}
		}, segmented.Options{
			Label: v.label("ModeLabel"), Size: button.Compact,
			OnChange: func(id string) {
				if owner == v.generation && !blocked() {
					v.changeMode(normalizeMode(Mode(id)))
				}
				selected.Set(string(v.Mode()))
			},
		}).Style(s.NoShrink(true))
		blocked = v.guardPress(control)
	})
}

// guardPress rejects a release in a child control after the parent was dismissed.
func (v *view) guardPress(wrapper ui.Element) func() bool {
	var pointer, space uint64
	var primary, stale bool
	mount.ObserveInput(wrapper, func(ev ui.InputEvent) {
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
			if ctx := v.ctx(); ctx != nil {
				ctx.Post(func() { stale = false })
			}
		}
	})
	return func() bool { return stale }
}
