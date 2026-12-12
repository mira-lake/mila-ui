package markdowneditor

import (
	"runtime"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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

// Capture can move to a second button before the primary button comes up.
// Check both the current hit and the press owner. Keyboard and accessibility
// actions don't require a pointer event.
func (v *view) action(b ui.Element, run func()) {
	v.observeAction(b, b, run)
}

func (v *view) observeAction(b, observer ui.Element, run func()) {
	var pointerEpoch, spaceEpoch uint64
	var pressed, hit, reject bool
	observer.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button != 0 {
				pressed = false
			}
		case ui.InputPointerUp:
			hit = ev.Button == 0 && !ev.Canceled
		case ui.InputKeyDown:
			reject = false
			if ev.Key == ui.KeySpace && !ev.Repeat {
				spaceEpoch = v.epoch
			}
		case ui.InputKeyUp:
			reject = ev.Key == ui.KeySpace && spaceEpoch != v.epoch
		}
	})
	b.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pointerEpoch = v.epoch
			pressed, hit, reject = ev.Button == 0, false, false
		case ui.PointerCancel:
			pressed, hit, reject = false, false, false
		case ui.PointerRelease:
			reject = ev.Button == 0 && (!pressed || !hit || pointerEpoch != v.epoch)
			pressed, hit = false, false
			if reject {
				v.c.Post(func() { reject = false })
			}
		}
	}).OnClick(func() {
		if reject {
			reject = false
			return
		}
		if b.Valid() && v.available() {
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
	b := button.IconButton(label, icons.Save(), button.Style{
		VariantFunc: func() button.Variant {
			if canSave() {
				return button.Primary
			}
			return button.Quiet
		},
		Size: button.Compact, DisabledFunc: func() bool { return !canSave() }, ReduceMotionFunc: v.reduced,
	}).KeepFocus().Tooltip(tip).Description(tip).KeyShortcuts(ui.Cmd, ui.KeyS)
	v.action(b, func() {
		if !v.autoSave() {
			v.save()
		}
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
			Variant: button.Quiet, Size: button.Compact, ReduceMotionFunc: v.reduced, DisabledFunc: func() bool { return v.readOnly() || !can() },
		}).KeepFocus().Tooltip(tip).Description(tip).KeyShortcuts(mods, ui.KeyZ)
		v.action(b, func() { v.history(redo) })
	}
	visible := func() bool { return v.Mode() == ModeRich && v.FormattingOpen() }
	v.toggle = button.Button(v.label("FormatToggle"), button.Options{
		Icon: icons.Type(),
		Style: button.Style{
			Variant: button.Quiet, Size: button.Compact, IconOnly: iconOnly, ReduceMotionFunc: v.reduced,
			SelectedFunc: visible, DisabledFunc: func() bool { return v.Mode() != ModeRich },
		},
	}).KeepFocus().Tooltip(v.label("FormatToggleTip")).Expanded(visible)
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
			Variant: button.Quiet, Size: button.Compact, ReduceMotionFunc: v.reduced,
		}).KeepFocus().Style(s.NoShrink(true)).Tooltip("")
	})
	v.observeAction(b, wrapper, func() { v.changeMode(ModeSource) })
	hovercard.HoverCard(b, func() hovercard.Options {
		return hovercard.Options{Scope: &v.preview, Placement: hovercard.BottomStart, Width: 280, MaxHeight: 240, ReduceMotion: v.reduced(), Disabled: v.disabled()}
	}, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
				ui.Icon(icons.Braces()).Style(s.Size(theme.IconSmall), s.TextColor(s.Palette.TextMuted), s.NoShrink(true)).AccessHidden(true)
				ui.Text(label).Style(s.Dynamic(func() s.Attr { return s.FontSize(v.tokens.Get().Typography.Caption) }),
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
				s.Dynamic(func() s.Attr { return s.FontSize(v.tokens.Get().Typography.Micro) }))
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
			IconFunc: func() *ui.SVG {
				if source() {
					return icons.BookOpen()
				}
				return icons.CodeXml()
			},
			Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true, SelectedFunc: source, ReduceMotionFunc: v.reduced},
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
		selected := ui.NewSignal(ui.Untrack(v.Mode))
		readers.WatchSnapshot(v.Mode, func(m, _ Mode) { selected.Set(m) })
		segmented.Segmented(selected, func() []segmented.SegmentOption {
			return []segmented.SegmentOption{
				{ID: string(ModeRich), Label: v.text("ModeRich")},
				{ID: string(ModeSource), Label: v.text("ModeSource")},
			}
		}, segmented.Options{
			LabelFunc: v.label("ModeLabel"), Size: button.Compact, ReduceMotionFunc: v.reduced,
			OnChange: func(id string) {
				if owner == v.generation {
					v.changeMode(normalizeMode(Mode(id)))
				}
				selected.Set(v.Mode())
			},
		}).Style(s.NoShrink(true))
	})
}
