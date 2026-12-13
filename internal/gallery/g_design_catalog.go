package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

func foundationClipboard(locale string, catalog bool) (copyToken func(string), feedback func()) {
	receipt := ui.NewSignalFunc(&foundationCopyReceipt{}, func(a, b *foundationCopyReceipt) bool { return *a == *b })
	var attempt uint64
	ui.OnCleanup(func() { attempt++ })
	copyToken = func(value string) {
		attempt++
		current := attempt
		ui.Current().WriteClipboardThen(value, func(err error) {
			if current != attempt {
				return
			}
			if err != nil {
				receipt.Set(&foundationCopyReceipt{failed: true})
				return
			}
			receipt.Set(&foundationCopyReceipt{value: value})
		})
	}
	feedback = func() {
		ui.Text(func() string {
			r := *receipt.Get()
			if r.failed && catalog {
				return foundationCopy(locale, "CopyFailed")
			}
			if r.value != "" {
				return foundationCopy(locale, "CopiedToken") + ": " + r.value
			}
			return foundationCopy(locale, "CopyHint")
		}).Style(uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
			r := *receipt.Get()
			role, ink := uitheme.TextCaption, tok.Native.TextMuted
			if catalog {
				ink = tok.Text.Tertiary
				if r.failed {
					ink = tok.Status.Danger.Text
				}
			}
			if r.value != "" {
				role, ink = uitheme.TextCode, tok.Native.Success
				if catalog {
					ink = tok.Status.Success.Text
				}
			}
			return style.Of(tok.Typography.Attr(role), style.TextColor(ink))
		}))
	}
	return copyToken, feedback
}

func foundationContrastToggle(locale, key string, current func() bool, apply func(bool)) ui.Element {
	on := ui.NewSignal(ui.Untrack(current))
	ui.Watch(current, func(v, _ bool) { on.Set(v) })
	return button.ToggleButton(on, foundationCopy(locale, key), button.Options{Style: button.Style{Size: button.Small}}).
		OnChange(func() { apply(on.Peek()) })
}

type foundationCatalogSnapshot struct {
	active, light, dark, black []uitheme.TokenSpec
}

func foundationCatalog(locale string, group *ui.Signal[string], options ui.Reader[uitheme.AppearanceOptions], setContrast, setDiff func(bool), copyToken func(string)) {
	tokens := uitheme.TokensOf()
	catalog := ui.NewMemo(func() *foundationCatalogSnapshot {
		tok := tokens.Get()
		opts := options.Get()
		resolve := func(mode uitheme.AppearanceMode) []uitheme.TokenSpec {
			opts.Mode = mode
			return uitheme.ResolveOptions(opts, tok.ReduceTransparency).Catalog()
		}
		return &foundationCatalogSnapshot{
			active: tok.Catalog(),
			light:  resolve(uitheme.AppearanceLight),
			dark:   resolve(uitheme.AppearanceDark),
			black:  resolve(uitheme.AppearanceBlack),
		}
	})
	ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceTight)).Children(func() {
		groups := []struct{ id, key string }{
			{string(uitheme.GroupSurface), "GroupSurface"},
			{string(uitheme.GroupBorder), "GroupBorder"},
			{string(uitheme.GroupText), "GroupText"},
			{string(uitheme.GroupDisabled), "GroupDisabled"},
			{string(uitheme.GroupBrand), "GroupBrand"},
			{string(uitheme.GroupAction), "GroupAction"},
			{string(uitheme.GroupStatus), "GroupStatus"},
			{string(uitheme.GroupAccent), "GroupAccent"},
			{string(uitheme.GroupFocus), "GroupFocus"},
			{string(uitheme.GroupSelection), "GroupSelection"},
			{string(uitheme.GroupChart), "GroupChart"},
			{string(uitheme.GroupDiff), "GroupDiff"},
			{string(uitheme.GroupProgress), "GroupProgress"},
			{"all", "GroupAll"},
		}
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceInline), style.Align(style.Center)).Children(func() {
			for _, item := range groups {
				selected := ui.NewSignal(group.Peek() == item.id)
				ui.Watch(func() bool { return group.Get() == item.id }, func(on, _ bool) { selected.Set(on) })
				button.ToggleButton(selected, foundationCopy(locale, item.key), button.Options{Style: button.Style{Size: button.Small}}).Key("grp-" + item.id).
					OnChange(func() {
						group.Set(item.id)
						selected.Set(true)
					})
			}
		})
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceControl), style.Align(style.Center)).Children(func() {
			foundationContrastToggle(locale, "HighContrast", func() bool { return options.Get().HighContrast }, setContrast).Key("catalog-hc")
			foundationContrastToggle(locale, "HighContrastDiff", func() bool { return options.Get().HighContrastDiff }, setDiff).Key("catalog-hcd")
			foundationText(foundationCopy(locale, "HighContrastHint"), uitheme.TextCaption, foundationTertiary)
		})
		ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceInline)).Children(func() {
			// Catalog order and membership are fixed. Only changing the filter
			// changes the row set. Colors, grades and copy targets stay bound.
			ui.DynamicOn(group.Get, func(id string) {
				for i, spec := range catalog.Peek().active {
					if id == "all" || string(spec.Group) == id {
						foundationCatalogRow(catalog, i, copyToken)
					}
				}
			})
		})
	})
}

func foundationCatalogRow(catalog ui.Reader[*foundationCatalogSnapshot], i int, copyToken func(string)) {
	spec := func() uitheme.TokenSpec { return catalog.Get().active[i] }
	meta := catalog.Peek().active[i]
	hex := ui.NewMemo(func() string { return uitheme.FormatHex(spec().Color) })
	label := func() string { return meta.Name + " " + meta.GoExpr + " " + hex.Get() }
	button.Button(label, button.Options{
		Style: button.Style{Variant: button.Quiet, ReduceMotion: true},
		Content: func() {
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceControl), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
				ui.Row().Style(style.Gap(uitheme.SpaceTight), style.Align(style.Center)).Children(func() {
					ui.Box().Style(style.Width(24), style.Height(24), uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
						bg, edge, w := spec().Color, tok.Border.Control, uitheme.BorderWidthBase
						if meta.IsStroke {
							bg, edge, w = tok.Surface.Canvas, bg, uitheme.BorderWidthStrong
						}
						return style.Of(style.Radius(tok.Radius.Small), style.Background(bg), style.BorderWidth(w), style.BorderColor(edge))
					}))
					ui.Column().Style(style.Gap(uitheme.SpaceHairline), style.Align(style.Start)).Children(func() {
						foundationText(meta.Name, uitheme.TextLabel, foundationPrimary)
						foundationText(meta.GoExpr, uitheme.TextMono, foundationSecondary)
					})
				})
				ui.Row().Style(style.Wrap(true), style.Gap(uitheme.SpaceTight), style.Align(style.Center)).Children(func() {
					foundationLiveText(func() string {
						colors := catalog.Get()
						return fmt.Sprintf("L %s · D %s · B %s", uitheme.FormatHex(colors.light[i].Color), uitheme.FormatHex(colors.dark[i].Color), uitheme.FormatHex(colors.black[i].Color))
					}, uitheme.TextMono, foundationTertiary)
					ui.Show(func() bool { return spec().Contrast != uitheme.ContrastUnchecked }, func() {
						ratio := ui.NewMemo(func() float64 { v := spec(); return uitheme.ContrastRatio(v.Color, v.Against) })
						ui.Box().Style(style.Padding(uitheme.SpaceHairline, uitheme.SpaceInline), uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
							tone := tok.Status.Success
							if ratio.Get() < spec().Contrast.MinRatio() {
								tone = tok.Status.Danger
							}
							return tok.ToneSurfaceStyle(tone, false)
						})).Children(func() {
							ui.Text(func() string {
								v, r := spec(), ratio.Get()
								name := fmt.Sprintf("%.1f:1 %s", r, uitheme.ContrastGradeFor(r, v.Contrast))
								if v.AgainstName != "" {
									name += " · vs " + v.AgainstName
								}
								return name
							}).Style(uitheme.TextRoleStyle(uitheme.TextMono))
						})
					})
				})
			})
		},
	}).Key(meta.Name).Style(style.Width(style.Fill), style.Height(style.Auto), style.Padding(uitheme.SpaceTight, uitheme.SpaceControl), foundationCopyFace(false)).
		Tooltip(func() string { return meta.GoExpr + " (" + hex.Get() + ")" }).
		OnClick(func() { copyToken(meta.GoExpr + " // " + hex.Peek()) })
}
