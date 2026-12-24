package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

// One active write across the mounted sections. Only the previous and
// current buttons need to update, even when the entire catalog is visible.
type foundationClipboard struct {
	current *foundationCopyTarget
	attempt uint64
	cancel  func()
}

type foundationCopyTarget struct {
	group   *foundationClipboard
	receipt *ui.Signal[foundationCopyReceipt]
	status  *ui.Signal[clipboard.Status]
	locale  string
}

func (g *foundationClipboard) clear() {
	t := g.current
	if t == nil {
		return
	}
	g.current = nil
	if g.cancel != nil {
		g.cancel()
		g.cancel = nil
	}
	t.status.Set(clipboard.Idle)
	t.receipt.Set(foundationCopyReceipt{})
}

func (t *foundationCopyTarget) begin(value string) func(error) {
	g := t.group
	g.clear()
	g.current = t
	g.attempt++
	attempt := g.attempt
	return func(err error) {
		if g.current != t || g.attempt != attempt {
			return
		}
		if err != nil {
			t.status.Set(clipboard.Failed)
			t.receipt.Set(foundationCopyReceipt{failed: true})
		} else {
			t.status.Set(clipboard.Succeeded)
			t.receipt.Set(foundationCopyReceipt{value: value})
		}
		g.cancel = ui.Current().After(3*time.Second, func() {
			g.cancel = nil
			t.status.Set(clipboard.Idle)
		})
	}
}

func (t *foundationCopyTarget) copy(value string) {
	ui.Current().WriteClipboardThen(value, t.begin(value))
}

func (t *foundationCopyTarget) message() string {
	switch t.status.Get() {
	case clipboard.Succeeded:
		return galleryText(t.locale, "documentCodeCopied")
	case clipboard.Failed:
		return galleryText(t.locale, "documentCodeCopyFailed")
	}
	return ""
}

func (t *foundationCopyTarget) mark() {
	ui.Icon(func() *ui.SVG {
		if t.status.Get() == clipboard.Failed {
			return icons.TriangleAlert()
		}
		return icons.Check()
	}).Style(style.Width(uitheme.IconSmall), style.Height(uitheme.IconSmall),
		style.Invisible(func() bool { return t.status.Get() == clipboard.Idle }),
		style.TextColor(uitheme.Color(func(tok *uitheme.Tokens) style.Color {
			if t.status.Get() == clipboard.Failed {
				return tok.Status.Danger.Text
			}
			return tok.Status.Success.Text
		}))).AccessHidden(true)
}

type foundationCopyBinding func(ui.Reader[string]) *foundationCopyTarget

func (g *foundationClipboard) section(locale string, catalog bool) (bind foundationCopyBinding, feedback func()) {
	receipt := ui.NewSignal(foundationCopyReceipt{})
	bind = func(hex ui.Reader[string]) *foundationCopyTarget {
		t := &foundationCopyTarget{group: g, receipt: receipt, status: ui.NewSignal(clipboard.Idle), locale: locale}
		retire := func() {
			if g.current == t {
				g.clear()
			}
		}
		ui.OnCleanup(retire)
		ui.Watch(hex.Get, func(_, _ string) { retire() })
		return t
	}
	feedback = func() {
		ui.Text(func() string {
			r := receipt.Get()
			if r.failed {
				return foundationCopy(locale, "CopyFailed")
			}
			if r.value != "" {
				return foundationCopy(locale, "CopiedToken") + ": " + r.value
			}
			return foundationCopy(locale, "CopyHint")
		}).Style(uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
			r := receipt.Get()
			role, ink := uitheme.TextCaption, tok.Native.TextMuted
			if catalog {
				ink = tok.Text.Tertiary
			}
			if r.failed {
				ink = tok.Status.Danger.Text
			} else if r.value != "" {
				role, ink = uitheme.TextCode, tok.Native.Success
				if catalog {
					ink = tok.Status.Success.Text
				}
			}
			return style.Of(tok.Typography.Attr(role), style.TextColor(ink))
		}))
	}
	return bind, feedback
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

func foundationCatalog(locale string, group *ui.Signal[string], options ui.Reader[uitheme.AppearanceOptions], setContrast, setDiff func(bool), bind foundationCopyBinding) {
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
						foundationCatalogRow(catalog, i, bind)
					}
				}
			})
		})
	})
}

func foundationCatalogRow(catalog ui.Reader[*foundationCatalogSnapshot], i int, bind foundationCopyBinding) {
	spec := func() uitheme.TokenSpec { return catalog.Get().active[i] }
	meta := catalog.Peek().active[i]
	hex := ui.NewMemo(func() string { return uitheme.FormatHex(spec().Color) })
	target := bind(hex)
	label := func() string { return meta.Name + " " + meta.GoExpr + " " + hex.Get() }
	button.Button(label, button.Options{
		Style: button.Style{Variant: button.Quiet},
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
						ui.Row().Style(style.Align(style.Center), style.Gap(uitheme.SpaceInline)).Children(func() {
							foundationText(meta.Name, uitheme.TextLabel, foundationPrimary)
							target.mark()
						})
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
		Description(target.message).OnClick(func() { target.copy(meta.GoExpr + " // " + hex.Peek()) })
}
