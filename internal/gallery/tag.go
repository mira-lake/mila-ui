package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var tagIDs = []string{
	"tag-basic",
	"tag-closable",
	"tag-status",
	"tag-color",
	"tag-checkable",
	"tag-editable",
	"tag-animated",
}

func tagIndex(id string) int { return stringIndex(tagIDs, id) }

type editableTagItem struct {
	ID, Label string
}

type tagCodeKey struct {
	index                                                           int
	language                                                        string
	disabled, borderless, external, spin, showOutline, solid, outln bool
	reduced, showClear, brandTone                                   bool
}

type tagDemo struct {
	Disabled, Borderless, External *ui.Signal[bool]
	Spin, ShowOutline              *ui.Signal[bool]
	Solid, Outline, Reduced        *ui.Signal[bool]

	ShowTag2, ShowTag3 *ui.Signal[bool]
	Intercepted        *ui.Signal[int]
	Checked            [5]*ui.Signal[bool]

	Items                 *ui.Signal[*[]editableTagItem]
	NextSeq               int
	Editing               *ui.Signal[bool]
	Draft, DuplicateLabel *ui.Signal[string]

	TransferSelected     *ui.Signal[[]string]
	ShowClear, BrandTone *ui.Signal[bool]
	code                 exampleCodeCache
}

type tagFamily struct {
	Forms, Previews, Modules [7]tagDemo
}

func defaultEditableTags(language string) []editableTagItem {
	_ = language
	return []editableTagItem{
		{ID: "seed-1", Label: "MyGo"},
		{ID: "seed-2", Label: "Design Tokens"},
		{ID: "seed-3", Label: "WCAG AA"},
	}
}

func defaultTransferSelection() []string {
	return []string{"code-search", "terminal", "git-ops"}
}

func animatedTagItems(locale string, compact bool) []tag.AnimatedItem {
	all := []tag.AnimatedItem{
		{ID: "code-search", Label: tagCopy(locale, "TransferCodeSearch"), Icon: icons.Search()},
		{ID: "terminal", Label: tagCopy(locale, "TransferTerminal"), Icon: icons.Terminal()},
		{ID: "git-ops", Label: tagCopy(locale, "TransferGitOps"), Icon: icons.GitBranch()},
		{ID: "browser", Label: tagCopy(locale, "TransferBrowser"), Icon: icons.Globe()},
		{ID: "sql-query", Label: tagCopy(locale, "TransferSQL"), Icon: icons.Database()},
		{ID: "file-edit", Label: tagCopy(locale, "TransferFileEdit"), Icon: icons.FileCode()},
		{ID: "test-runner", Label: tagCopy(locale, "TransferTests"), Icon: icons.Zap()},
		{ID: "diff-review", Label: tagCopy(locale, "TransferDiff"), Icon: icons.Layers()},
		{ID: "policy-audit", Label: tagCopy(locale, "TransferAudit"), Icon: icons.Shield()},
		{ID: "wrap-check", Label: tagCopy(locale, "TransferLongWrap"), Icon: icons.Sparkles()},
	}
	if compact {
		return all[:5]
	}
	return all
}

func newTagDemo(_ int) tagDemo {
	d := tagDemo{
		Disabled: ui.NewSignal(false), Borderless: ui.NewSignal(false), External: ui.NewSignal(true),
		Spin: ui.NewSignal(true), ShowOutline: ui.NewSignal(false),
		Solid: ui.NewSignal(false), Outline: ui.NewSignal(false), Reduced: ui.NewSignal(false),
		ShowTag2: ui.NewSignal(true), ShowTag3: ui.NewSignal(true), Intercepted: ui.NewSignal(0),
		Items: ui.NewSignalFunc(new(defaultEditableTags("zh-Hans")), func(a, b *[]editableTagItem) bool {
			if len(*a) != len(*b) {
				return false
			}
			for i := range *a {
				if (*a)[i] != (*b)[i] {
					return false
				}
			}
			return true
		}),
		NextSeq: 4, Editing: ui.NewSignal(false), Draft: ui.NewSignal(""), DuplicateLabel: ui.NewSignal(""),
		TransferSelected: ui.NewSignalFunc(defaultTransferSelection(), stringsEqual),
		ShowClear:        ui.NewSignal(true), BrandTone: ui.NewSignal(false),
	}
	for i := range d.Checked {
		d.Checked[i] = ui.NewSignal(i == 0 || i == 2)
	}
	return d
}

func newTagFamily() tagFamily {
	var f tagFamily
	for i := range f.Forms {
		f.Forms[i] = newTagDemo(i)
		f.Previews[i] = newTagDemo(i)
		f.Modules[i] = newTagDemo(i)
	}
	return f
}

func tagCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "tag"+key, args...)
}

func (d *tagDemo) selectedVariant() tag.Variant {
	if d.Solid.Get() {
		return tag.Solid
	}
	if d.Outline.Get() {
		return tag.Outline
	}
	return tag.Subtle
}

func (d *tagDemo) commitDraft() {
	if d.Disabled.Peek() || !d.Editing.Peek() {
		return
	}
	trimmed := strings.TrimSpace(d.Draft.Peek())
	d.Draft.Set("")
	d.Editing.Set(false)
	d.DuplicateLabel.Set("")
	if trimmed == "" {
		return
	}
	items := *d.Items.Peek()
	for _, existing := range items {
		if strings.EqualFold(existing.Label, trimmed) {
			d.DuplicateLabel.Set(existing.Label)
			return
		}
	}
	id := fmt.Sprintf("custom-%d", d.NextSeq)
	d.NextSeq++
	next := make([]editableTagItem, len(items)+1)
	copy(next, items)
	next[len(items)] = editableTagItem{ID: id, Label: trimmed}
	d.Items.Set(new(next))
}

func tagCaption() style.Attr {
	tokens := theme.TokensOf()
	return style.Of(paintutil.CaptionSize(tokens), style.TextColor(style.Palette.TextMuted))
}

func tagRow() ui.Element {
	return ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center))
}

func renderStatusRow(variant tag.Variant, d *tagDemo) {
	entries := []struct {
		name string
		tone tag.Tone
		icon func() *ui.SVG
		spin func() bool
	}{
		{"tagStatusSuccess", tag.TagSuccess, icons.CircleCheck, nil},
		{"tagStatusProcessing", tag.TagProcessing, icons.RefreshCw, d.Spin.Get},
		{"tagStatusWarning", tag.TagWarning, icons.CircleAlert, nil},
		{"tagStatusError", tag.TagDanger, icons.CircleX, nil},
		{"tagStatusDefault", tag.TagNeutral, icons.Clock, nil},
	}
	galleryWithReduced(d.Reduced, func() {
		ui.DynamicOn(d.Borderless.Get, func(borderless bool) {
			tagRow().Children(func() {
				for _, item := range entries {
					it := item
					tag.Tag(pickerText(it.name), tag.Options{
						Tone: func() tag.Tone { return it.tone }, Variant: variant, Borderless: borderless,
						Icon: it.icon, Spin: it.spin,
					}).Disabled(d.Disabled.Get)
				}
			})
		})
	})
}

func renderTag(index int, d *tagDemo, compact bool) {
	switch index {
	case 0:
		renderTagBasic(d, compact)
	case 1:
		renderTagClosable(d, compact)
	case 2:
		renderTagStatus(d, compact)
	case 3:
		renderTagColor(d, compact)
	case 4:
		renderTagCheckable(d, compact)
	case 5:
		renderTagEditable(d, compact)
	case 6:
		renderTagAnimated(d, compact)
	}
}

func renderTagBasic(d *tagDemo, compact bool) {
	galleryWithReduced(d.Reduced, func() {
		ui.DynamicOn(func() [2]bool { return [2]bool{d.Borderless.Get(), d.External.Get()} }, func(cfg [2]bool) {
			borderless, external := cfg[0], cfg[1]
			ui.Column().Style(style.MinWidth(0), style.Gap(10)).Children(func() {
				tagRow().Children(func() {
					tag.Tag(pickerText("tagBasic1"), tag.Options{Borderless: borderless}).Disabled(d.Disabled.Get)
					tag.Tag("v0.10.0", tag.Options{
						Tone: func() tag.Tone { return tag.TagBrand }, Borderless: borderless, Icon: icons.Tag,
					}).Disabled(d.Disabled.Get)
					link := tag.LinkTagOptions{
						Borderless: borderless, External: external,
					}
					tag.LinkTag(pickerText("tagLinkLabel"), repositoryURL, link).Disabled(d.Disabled.Get)
					if !compact {
						link.Tone = func() tag.Tone { return tag.TagProcessing }
						link.Icon = icons.BookOpen
						tag.LinkTag(pickerText("tagDocsLinkLabel"), repositoryURL, link).Disabled(d.Disabled.Get)
					}
				})
			})
		})
	})
}

func renderTagClosable(d *tagDemo, compact bool) {
	c := ui.Current()
	ui.Column().Style(style.MinWidth(0), style.Gap(10)).Children(func() {
		ui.DynamicOn(d.Borderless.Get, func(borderless bool) {
			tagRow().Children(func() {
				base := tag.Options{Borderless: borderless}
				tag.Tag(pickerText("tagBasic1"), base).Disabled(d.Disabled.Get)
				intercept := base
				intercept.OnClose = func() { d.Intercepted.Set(d.Intercepted.Peek() + 1) }
				tag.Tag(pickerText("tagPreventDefault"), intercept).Disabled(d.Disabled.Get)
				closeable := func(shown *ui.Signal[bool], label string, icon func() *ui.SVG) {
					ui.Show(shown, func() {
						opts := base
						opts.CloseIcon = icon
						opts.OnClose = setFlag(shown, false)
						tag.Tag(pickerText(label), opts).Disabled(d.Disabled.Get)
					})
				}
				closeable(d.ShowTag2, "tagClosable2", icons.CircleX)
				closeable(d.ShowTag3, "tagClosable3", icons.Trash2)
				ui.Show(func() bool { return !d.ShowTag2.Get() || !d.ShowTag3.Get() }, func() {
					button.Button(pickerText("tagRestore"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Disabled(d.Disabled.Get).OnClick(func() {
						d.ShowTag2.Set(true)
						d.ShowTag3.Set(true)
					})
				})
			})
		})
		if !compact {
			ui.Show(func() bool { return d.Intercepted.Get() > 0 }, func() {
				ui.Text(func() string {
					return tagCopy(c.Locale(), "InterceptedNote", map[string]any{"count": d.Intercepted.Get()})
				}).Style(tagCaption())
			})
		}
	})
}

func renderTagStatus(d *tagDemo, compact bool) {
	heading := func(key string) {
		ui.Row().Style(style.Width(style.Fill), style.Gap(10), style.Align(style.Center)).Children(func() {
			ui.Text(pickerText(key)).Style(tagCaption(), style.FontWeight(600))
			ui.Box().Style(style.Grow(1), style.Height(1), style.Background(style.Palette.Border.Alpha(.5)))
		})
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Children(func() {
		if !compact {
			heading("tagStatusSubtleHeading")
		}
		renderStatusRow(tag.Subtle, d)
		if compact {
			return
		}
		heading("tagStatusSolidHeading")
		renderStatusRow(tag.Solid, d)
		ui.Show(d.ShowOutline, func() {
			heading("tagStatusOutlineHeading")
			renderStatusRow(tag.Outline, d)
		})
	})
}

func renderTagColor(d *tagDemo, compact bool) {
	type colorCfg struct {
		variant    tag.Variant
		borderless bool
	}
	ui.DynamicOn(func() colorCfg { return colorCfg{d.selectedVariant(), d.Borderless.Get()} }, func(cfg colorCfg) {
		opts := func(tone tag.Tone, icon func() *ui.SVG) tag.Options {
			return tag.Options{Tone: func() tag.Tone { return tone }, Variant: cfg.variant, Borderless: cfg.borderless, Icon: icon}
		}
		ui.Column().Style(style.MinWidth(0), style.Gap(10)).Children(func() {
			tagRow().Children(func() {
				tag.Tag("release/v0.8", opts(tag.TagBrand, icons.GitBranch)).Disabled(d.Disabled.Get)
				tag.Tag(pickerText("tagColorCraft"), opts(tag.TagProcessing, icons.Sparkles)).Disabled(d.Disabled.Get)
				tag.Tag(pickerText("tagColorZeroAlloc"), opts(tag.TagSuccess, icons.Zap)).Disabled(d.Disabled.Get)
				if !compact {
					tag.Tag(pickerText("tagColorVerified"), opts(tag.TagWarning, icons.Shield)).Disabled(d.Disabled.Get)
				}
			})
			if !compact {
				tagRow().Children(func() {
					for _, hex := range []string{"#7c3aed", "#0891b2", "#db2777", "#ca8a04"} {
						h := hex
						o := opts(tag.TagNeutral, icons.Bookmark)
						o.Color = func() style.Color { return style.Hex(h) }
						tag.Tag(h, o).Disabled(d.Disabled.Get)
					}
				})
			}
		})
	})
}

func renderTagCheckable(d *tagDemo, compact bool) {
	c := ui.Current()
	topics := []struct {
		label func() string
		tone  tag.Tone
	}{
		{func() string { return "MyGo" }, tag.TagProcessing},
		{pickerText("tagFilterTokens"), tag.TagBrand},
		{pickerText("tagFilterA11y"), tag.TagSuccess},
		{func() string { return "Wasm" }, tag.TagProcessing},
		{pickerText("tagFilterMotion"), tag.TagWarning},
	}
	if compact {
		topics = topics[:3]
	}
	type checkCfg struct {
		variant    tag.Variant
		borderless bool
	}
	ui.Column().Style(style.MinWidth(0), style.Gap(10)).Children(func() {
		galleryWithReduced(d.Reduced, func() {
			ui.DynamicOn(func() checkCfg { return checkCfg{d.selectedVariant(), d.Borderless.Get()} }, func(cfg checkCfg) {
				tagRow().Children(func() {
					for i, item := range topics {
						it := item
						tag.CheckableTag(d.Checked[i], it.label, tag.Options{
							Tone: func() tag.Tone { return it.tone }, Variant: cfg.variant, Borderless: cfg.borderless,
						}).Disabled(d.Disabled.Get)
					}
				})
			})
		})
		if !compact {
			ui.Text(func() string {
				var active []string
				for i, item := range topics {
					if d.Checked[i].Get() {
						active = append(active, item.label())
					}
				}
				if len(active) == 0 {
					return tagCopy(c.Locale(), "FilterNone")
				}
				return tagCopy(c.Locale(), "FilterSelected", map[string]any{"items": strings.Join(active, ", ")})
			}).Style(tagCaption())
		}
	})
}

func renderTagEditable(d *tagDemo, compact bool) {
	c := ui.Current()
	tokens := theme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(10)).Children(func() {
		tagRow().Style(style.Width(style.Fill), style.MinWidth(0), style.Justify(style.Center)).Children(func() {
			labels := make(map[string]string)
			ui.For(func() []string {
				items := *d.Items.Get()
				ids := make([]string, len(items))
				clear(labels)
				for i, item := range items {
					ids[i], labels[item.ID] = item.ID, item.Label
				}
				return ids
			}, stringKey, func(id string) {
				ui.DynamicOn(d.Borderless.Get, func(borderless bool) {
					tag.Tag(labels[id], tag.Options{
						Borderless: borderless,
						OnClose: func() {
							cur := *d.Items.Peek()
							kept := make([]editableTagItem, 0, len(cur))
							for _, x := range cur {
								if x.ID != id {
									kept = append(kept, x)
								}
							}
							d.Items.Set(new(kept))
							d.DuplicateLabel.Set("")
						},
					}).Disabled(d.Disabled.Get)
				})
			})
			// Keep the native editor mounted so changing the tag list preserves undo and composition.
			editor := ui.Row().Hidden(inverted(d.Editing)).Disabled(d.Disabled).Style(style.Gap(6), style.Align(style.Center))
			var field *ui.TextInputElement
			editor.Children(func() {
				field = input.StyleInput(ui.TextInput(d.Draft))
				field.Placeholder(pickerText("tagNewTagPlaceholder")).OnSubmit(d.commitDraft)
				field.Label(pickerText("tagNewTagInputLabel")).Style(style.Width(132), style.Height(26), style.Padding(0, 8),
					paintutil.CaptionSize(tokens))
				button.Button(pickerText("tagAddConfirm"), button.Options{
					Style: button.Style{Variant: button.Primary, Size: button.Small},
				}).Style(style.Height(26), style.Padding(0, 8)).OnClick(d.commitDraft)
			})
			editor.OnShortcut(0, ui.KeyEscape, func() {
				if field.Composing() || d.Disabled.Peek() {
					return
				}
				d.Draft.Set("")
				d.Editing.Set(false)
			})
			requestFocus := false
			ui.Watch(d.Editing.Get, func(editing, _ bool) {
				if editing && requestFocus && !d.Disabled.Peek() {
					field.Focus()
				}
				requestFocus = false
			})
			button.Button(pickerText("tagNewTagButton"), button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Compact},
				Icon:  icons.Plus,
			}).Disabled(d.Disabled.Get).Hidden(d.Editing).Style(style.Padding(0, 8),
				style.Radius(6), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Transparent),
				style.Hover(style.Background(style.Palette.SurfaceHover))).OnClick(func() {
				requestFocus = true
				d.DuplicateLabel.Set("")
				d.Editing.Set(true)
			})
		})
		if !compact {
			ui.Show(textDiffers(d.DuplicateLabel, ""), func() {
				ui.Text(func() string {
					return tagCopy(c.Locale(), "DuplicateNotice", map[string]any{"label": d.DuplicateLabel.Get()})
				}).Style(tagCaption())
			})
		}
	})
}

func renderTagAnimated(d *tagDemo, compact bool) {
	c := ui.Current()
	var curItems []tag.AnimatedItem
	itemsVer := memoVersion(func() bool {
		curItems = animatedTagItems(c.Locale(), compact)
		return true
	})
	items := func() []tag.AnimatedItem { itemsVer.Get(); return curItems }
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Children(func() {
		galleryWithReduced(d.Reduced, func() {
			ui.DynamicOn(func() bool { return !compact && d.ShowClear.Get() }, func(showClear bool) {
				opts := tag.AnimatedTagsOptions{
					SelectedTitle: pickerText("tagTransferSelectedTitle"), AvailableTitle: pickerText("tagTransferAvailableTitle"),
					SelectedEmpty: pickerText("tagTransferSelectedEmpty"), AvailableEmpty: pickerText("tagTransferAvailableEmpty"),
					ClearLabel: pickerText("tagTransferClear"),
					ShowClear:  showClear,
					Tone: func() tag.Tone {
						if d.BrandTone.Get() {
							return tag.TagBrand
						}
						return tag.TagNeutral
					},
				}
				tag.AnimatedTags(d.TransferSelected, items, opts).Disabled(d.Disabled.Get)
			})
		}, style.Width(style.Fill), style.MinWidth(0))
		if !compact {
			ui.Text(func() string {
				selected := d.TransferSelected.Get()
				names := make([]string, 0, len(selected))
				all := items()
				for _, id := range selected {
					for _, item := range all {
						if item.ID == id {
							names = append(names, item.Label)
							break
						}
					}
				}
				if len(names) == 0 {
					return tagCopy(c.Locale(), "TransferSummaryEmpty")
				}
				return tagCopy(c.Locale(), "TransferSummaryActive", map[string]any{"items": strings.Join(names, ", ")})
			}).Style(tagCaption()).Role(ui.RoleStatus)
		}
	})
}

func tagVariantLiteral(v tag.Variant) string {
	switch v {
	case tag.Solid:
		return "tag.Solid"
	case tag.Outline:
		return "tag.Outline"
	default:
		return "tag.Subtle"
	}
}

func tagCode(index int, d *tagDemo, language string) string {
	key := tagCodeKey{
		index: index, language: language,
		disabled: d.Disabled.Get(), borderless: d.Borderless.Get(), external: d.External.Get(),
		spin: d.Spin.Get(), showOutline: d.ShowOutline.Get(), solid: d.Solid.Get(), outln: d.Outline.Get(),
		reduced: d.Reduced.Get(), showClear: d.ShowClear.Get(), brandTone: d.BrandTone.Get(),
	}
	if d.code.matches(key) {
		return d.code.text
	}
	switch index {
	case 0:
		return d.code.store(key, fmt.Sprintf(`tag.Tag(%q, tag.Options{Borderless: %t}).Disabled(%t)
tag.LinkTag(%q, %q, tag.LinkTagOptions{
    External: %t, Borderless: %t,
}).Disabled(%t)`, tagCopy(language, "Basic1"), key.borderless, key.disabled, tagCopy(language, "LinkLabel"), repositoryURL, key.external, key.borderless, key.disabled))
	case 1:
		return d.code.store(key, fmt.Sprintf(`// OnClose lets the host decide whether to remove the tag.
intercepted := ui.NewSignal(0)
tag.Tag(%q, tag.Options{
    Borderless: %t,
    OnClose: func() { intercepted.Set(intercepted.Peek() + 1) },
}).Disabled(%t)
shown := ui.NewSignal(true)
ui.Show(shown, func() {
    tag.Tag(%q, tag.Options{
        Borderless: %t, CloseIcon: icons.CircleX,
        OnClose: func() { shown.Set(false) },
    }).Disabled(%t)
})`, tagCopy(language, "PreventDefault"), key.borderless, key.disabled, tagCopy(language, "Closable2"), key.borderless, key.disabled))
	case 2:
		var b strings.Builder
		fmt.Fprintf(&b, `tag.Tag(%q, tag.Options{
    Tone: func() tag.Tone { return tag.TagSuccess }, Icon: icons.CircleCheck, Borderless: %t,
}).Disabled(%t)
tag.Tag(%q, tag.Options{
    Tone: func() tag.Tone { return tag.TagProcessing }, Icon: icons.RefreshCw, Spin: prop.Flag(%t),
    Borderless: %t,
}).Disabled(%t)
tag.Tag(%q, tag.Options{
    Tone: func() tag.Tone { return tag.TagDanger }, Variant: tag.Solid, Icon: icons.CircleX,
    Borderless: %t,
}).Disabled(%t)`, tagCopy(language, "StatusSuccess"), key.borderless, key.disabled, tagCopy(language, "StatusProcessing"), key.spin, key.borderless, key.disabled, tagCopy(language, "StatusError"), key.borderless, key.disabled)
		if key.showOutline {
			fmt.Fprintf(&b, `
tag.Tag(%q, tag.Options{
    Tone: func() tag.Tone { return tag.TagWarning }, Variant: tag.Outline, Icon: icons.CircleAlert,
    Borderless: %t,
}).Disabled(%t)`, tagCopy(language, "StatusWarning"), key.borderless, key.disabled)
		}
		return d.code.store(key, b.String())
	case 3:
		v := tagVariantLiteral(d.selectedVariant())
		return d.code.store(key, fmt.Sprintf(`tag.Tag("release/v0.8", tag.Options{
    Tone: func() tag.Tone { return tag.TagBrand }, Variant: %s,
    Borderless: %t, Icon: icons.GitBranch,
}).Disabled(%t)
tag.Tag("#7c3aed", tag.Options{
    Color: func() style.Color { return style.Hex("#7c3aed") }, Variant: %s,
    Borderless: %t, Icon: icons.Bookmark,
}).Disabled(%t)`, v, key.borderless, key.disabled, v, key.borderless, key.disabled))
	case 4:
		return d.code.store(key, fmt.Sprintf(`checked := ui.NewSignal(true)
tag.CheckableTag(checked, "MyGo", tag.Options{
    Tone: func() tag.Tone { return tag.TagProcessing }, Variant: %s,
}).Disabled(%t)`, tagVariantLiteral(d.selectedVariant()), key.disabled))
	case 5:
		return d.code.store(key, fmt.Sprintf(`type item struct{ ID, Label string }
tags := ui.NewSignalFunc([]item{{"seed-1", "MyGo"}, {"seed-2", "Design Tokens"}}, nil)
ui.For(tags, func(t item) string { return t.ID }, func(t item) {
    tag.Tag(t.Label, tag.Options{
        Borderless: %t,
        OnClose: func() {
            items := slices.Clone(tags.Peek())
            tags.Set(slices.DeleteFunc(items, func(x item) bool { return x.ID == t.ID }))
        },
    }).Disabled(%t)
})
// Append new tags with unique IDs from the editor's OnSubmit handler.`, key.borderless, key.disabled))
	default:
		tone := "tag.TagNeutral"
		if key.brandTone {
			tone = "tag.TagBrand"
		}
		var b strings.Builder
		b.WriteString("items := []tag.AnimatedItem{\n")
		for _, item := range animatedTagItems(language, false) {
			fmt.Fprintf(&b, "    {ID: %q, Label: %q, Icon: %s},\n", item.ID, item.Label, iconSource(item.Icon))
		}
		fmt.Fprintf(&b, `}
selected := ui.NewSignalFunc([]string{"code-search", "terminal", "git-ops"}, nil)
tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
    ShowClear: %t, Tone: func() tag.Tone { return %s },
    OnChange: func(next []string) { applyCapabilities(next) },
}).Disabled(%t)`, key.showClear, tone, key.disabled)
		return d.code.store(key, b.String())
	}

}

func (s *State) tagSections(index int) documentDetail {
	d := &s.Tags.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Tags.Modules[index]
	}
	return documentDetail{
		Stages: []documentStage{{
			ID: "usage", Title: tagCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				col := ui.Column().Style(style.MaxWidth(560), style.MinWidth(0))
				if index == 2 || index == 5 || index == 6 {
					col.Style(style.Width(style.Fill))
				}
				col.Children(func() { renderTag(index, d, false) })
			},
			Settings: func() {
				check := func(value *ui.Signal[bool], key string) ui.Element {
					return checkbox.Checkbox(value, checkbox.Options{Label: pickerText("tagOpt" + key)})
				}
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					check(d.Disabled, "Disabled")
					if index != 4 && index != 6 {
						check(d.Borderless, "Borderless")
					}
					switch index {
					case 0:
						check(d.External, "External")
					case 2:
						check(d.Spin, "Spin")
						check(d.ShowOutline, "OutlineRow")
						check(d.Reduced, "ReduceMotion")
					case 3:
						check(d.Solid, "Solid").OnChange(func() {
							if d.Solid.Peek() {
								d.Outline.Set(false)
							}
						})
						check(d.Outline, "Outline").OnChange(func() {
							if d.Outline.Peek() {
								d.Solid.Set(false)
							}
						})
					case 4:
						check(d.Solid, "Solid")
						check(d.Reduced, "ReduceMotion")
					case 6:
						check(d.ShowClear, "ShowClear")
						check(d.BrandTone, "BrandTone")
						check(d.Reduced, "ReduceMotion")
						button.Button(pickerText("tagTransferReset"), button.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Small},
							Icon:  icons.RotateCcw,
						}).Disabled(d.Disabled.Get).OnClick(func() { d.TransferSelected.Set(defaultTransferSelection()) })
					}
				})
			},
		}},
		BuildCode: func() string { return tagCode(index, d, s.locale) },
	}
}

func tagCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	pageIndex := 187 + index
	if index == 6 {
		pageIndex = 791
	}
	return CatalogEntry{
		Index:            pageIndex,
		ID:               id,
		Name:             galleryText("zh-Hans", key+"_name"),
		ShortName:        galleryText("zh-Hans", key+"_name"),
		Purpose:          galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "标签",
		Category:         "数据展示",
		Topic:            "tag", Guide: "tag",
		sourceFile:  "tag.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.tagSections(index) },
	}
}
