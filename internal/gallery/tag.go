package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
)

var tagIDs = []string{
	"tag-basic",
	"tag-closable",
	"tag-status",
	"tag-color",
	"tag-checkable",
	"tag-editable",
}

func tagIndex(id string) int { return slices.Index(tagIDs, id) }

type editableTagItem struct {
	ID, Label string
}

type tagCodeKey struct {
	index                                                           int
	language                                                        string
	disabled, borderless, external, spin, showOutline, solid, outln bool
	reduced                                                         bool
}

type tagDemo struct {
	Disabled, Borderless, External bool
	Spin, ShowOutline              bool
	Solid, Outline                 bool
	Reduced                        bool

	// Tag-02 closable state
	ShowTag2, ShowTag3 bool
	Intercepted        int

	// Tag-05 checkable filter state
	Checked [5]bool

	// Tag-06 dynamic editable state
	Items   []editableTagItem
	NextSeq int
	Editing bool
	Draft   string
	Notice  string
	Focus   ui.Handle

	code exampleCodeCache[tagCodeKey]
}

type tagFamily struct {
	Forms, Previews, Modules [6]tagDemo
}

func defaultEditableTags(language string) []editableTagItem {
	_ = language
	return []editableTagItem{
		{ID: "seed-1", Label: "MyGo"},
		{ID: "seed-2", Label: "Design Tokens"},
		{ID: "seed-3", Label: "WCAG AA"},
	}
}

func newTagDemo(index int) tagDemo {
	d := tagDemo{
		External: true,
		Spin:     true,
		ShowTag2: true,
		ShowTag3: true,
		Checked:  [5]bool{true, false, true, false, false},
		Items:    defaultEditableTags("zh-Hans"),
		NextSeq:  4,
	}
	_ = index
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

func (d *tagDemo) selectedVariant() mila.TagVariant {
	if d.Solid {
		return mila.TagSolid
	}
	if d.Outline {
		return mila.TagOutline
	}
	return mila.TagSubtle
}

func (d *tagDemo) commitDraft(language string) {
	trimmed := strings.TrimSpace(d.Draft)
	d.Draft = ""
	d.Editing = false
	if trimmed == "" {
		d.Notice = ""
		return
	}
	for _, existing := range d.Items {
		if strings.EqualFold(existing.Label, trimmed) {
			d.Notice = tagCopy(language, "DuplicateNotice", map[string]any{"label": existing.Label})
			return
		}
	}
	id := fmt.Sprintf("custom-%d", d.NextSeq)
	d.NextSeq++
	d.Items = append(d.Items, editableTagItem{ID: id, Label: trimmed})
	d.Notice = ""
}

func renderStatusRow(c *ui.Context, variant mila.TagVariant, d *tagDemo) {
	entries := []struct {
		key  string
		name string
		tone mila.TagTone
		icon *ui.SVG
		spin bool
	}{
		{"success", tagCopy(c.Locale(), "StatusSuccess"), mila.TagSuccess, icons.CircleCheck(), false},
		{"processing", tagCopy(c.Locale(), "StatusProcessing"), mila.TagProcessing, icons.RefreshCw(), d.Spin},
		{"warning", tagCopy(c.Locale(), "StatusWarning"), mila.TagWarning, icons.CircleAlert(), false},
		{"error", tagCopy(c.Locale(), "StatusError"), mila.TagDanger, icons.CircleX(), false},
		{"default", tagCopy(c.Locale(), "StatusDefault"), mila.TagNeutral, icons.Clock(), false},
	}
	ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
		for _, item := range entries {
			c.Key(item.key)
			mila.Tag(c, item.name, mila.TagOptions{
				Tone:         item.tone,
				Variant:      variant,
				Borderless:   d.Borderless,
				Icon:         item.icon,
				Spin:         item.spin,
				Disabled:     d.Disabled,
				ReduceMotion: d.Reduced,
			})
		}
	})
}

func renderTag(c *ui.Context, index int, d *tagDemo, compact bool) {
	locale := c.Locale()
	muted := c.Theme().TextMuted

	switch index {
	case 0: // Tag-01: Basic and Link Tag
		ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
			ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				c.Key("tag-1")
				mila.Tag(c, tagCopy(locale, "Basic1"), mila.TagOptions{
					Borderless: d.Borderless,
					Disabled:   d.Disabled,
				})
				c.Key("tag-release")
				mila.Tag(c, "v0.8.3", mila.TagOptions{
					Tone:       mila.TagBrand,
					Borderless: d.Borderless,
					Icon:       icons.Tag(),
					Disabled:   d.Disabled,
				})
				c.Key("tag-link")
				mila.LinkTag(c, tagCopy(locale, "LinkLabel"), linkDemoURL, mila.LinkTagOptions{
					Borderless:   d.Borderless,
					External:     d.External,
					Disabled:     d.Disabled,
					ReduceMotion: d.Reduced,
				})
				if !compact {
					c.Key("tag-docs")
					mila.LinkTag(c, tagCopy(locale, "DocsLinkLabel"), linkDemoURL, mila.LinkTagOptions{
						Tone:         mila.TagProcessing,
						Borderless:   d.Borderless,
						Icon:         icons.BookOpen(),
						External:     d.External,
						Disabled:     d.Disabled,
						ReduceMotion: d.Reduced,
					})
				}
			})
		})

	case 1: // Tag-02: Closable & Prevent Default + Custom Close Icons
		ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
			ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				c.Key("static")
				mila.Tag(c, tagCopy(locale, "Basic1"), mila.TagOptions{
					Borderless: d.Borderless,
					Disabled:   d.Disabled,
				})
				c.Key("prevent")
				mila.Tag(c, tagCopy(locale, "PreventDefault"), mila.TagOptions{
					Borderless: d.Borderless,
					Disabled:   d.Disabled,
					OnClose:    func() { d.Intercepted++ },
				})
				if d.ShowTag2 {
					c.Key("tag-2")
					mila.Tag(c, tagCopy(locale, "Closable2"), mila.TagOptions{
						Borderless: d.Borderless,
						Disabled:   d.Disabled,
						CloseIcon:  icons.CircleX(),
						OnClose:    func() { d.ShowTag2 = false },
					})
				}
				if d.ShowTag3 {
					c.Key("tag-3")
					mila.Tag(c, tagCopy(locale, "Closable3"), mila.TagOptions{
						Borderless: d.Borderless,
						Disabled:   d.Disabled,
						CloseIcon:  icons.Trash2(),
						OnClose:    func() { d.ShowTag3 = false },
					})
				}
				if !d.ShowTag2 || !d.ShowTag3 {
					c.Key("restore")
					mila.Button(c, tagCopy(locale, "Restore"), mila.ButtonOptions{
						Style: mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small, Disabled: d.Disabled},
					}).OnClick(func() {
						d.ShowTag2 = true
						d.ShowTag3 = true
					})
				}
			})
			if !compact && d.Intercepted > 0 {
				ui.Text(c, tagCopy(locale, "InterceptedNote", map[string]any{"count": d.Intercepted})).
					FontSize(mila.FontCaption).TextColor(muted)
			}
		})

	case 2: // Tag-03: Status & Animated Tag (Subtle + Solid + Optional Outline)
		ui.Column(c).FillWidth().MinWidth(0).Gap(12).Children(func() {
			if !compact {
				ui.Text(c, tagCopy(locale, "StatusSubtleHeading")).FontSize(mila.FontCaption).FontWeight(600).TextColor(muted)
			}
			c.Key("subtle-row")
			renderStatusRow(c, mila.TagSubtle, d)
			if compact {
				return
			}
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, tagCopy(locale, "StatusSolidHeading")).FontSize(mila.FontCaption).FontWeight(600).TextColor(muted)
				ui.Box(c).Grow(1).Height(1).Background(c.Theme().Border.Alpha(.5))
			})
			c.Key("solid-row")
			renderStatusRow(c, mila.TagSolid, d)
			if d.ShowOutline {
				ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
					ui.Text(c, tagCopy(locale, "StatusOutlineHeading")).FontSize(mila.FontCaption).FontWeight(600).TextColor(muted)
					ui.Box(c).Grow(1).Height(1).Background(c.Theme().Border.Alpha(.5))
				})
				c.Key("outline-row")
				renderStatusRow(c, mila.TagOutline, d)
			}
		})

	case 3: // Tag-04: Icon & Colored Tag (Semantic Tones + Custom Colors)
		v := d.selectedVariant()
		ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
			ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				c.Key("branch")
				mila.Tag(c, "release/v0.8", mila.TagOptions{Tone: mila.TagBrand, Variant: v, Borderless: d.Borderless, Icon: icons.GitBranch(), Disabled: d.Disabled})
				c.Key("ai")
				mila.Tag(c, tagCopy(locale, "ColorCraft"), mila.TagOptions{Tone: mila.TagProcessing, Variant: v, Borderless: d.Borderless, Icon: icons.Sparkles(), Disabled: d.Disabled})
				c.Key("fast")
				mila.Tag(c, tagCopy(locale, "ColorZeroAlloc"), mila.TagOptions{Tone: mila.TagSuccess, Variant: v, Borderless: d.Borderless, Icon: icons.Zap(), Disabled: d.Disabled})
				if !compact {
					c.Key("audit")
					mila.Tag(c, tagCopy(locale, "ColorVerified"), mila.TagOptions{Tone: mila.TagWarning, Variant: v, Borderless: d.Borderless, Icon: icons.Shield(), Disabled: d.Disabled})
				}
			})
			if !compact {
				ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
					presets := []struct {
						key, hex, name string
					}{
						{"violet", "#7c3aed", "#7c3aed"},
						{"cyan", "#0891b2", "#0891b2"},
						{"rose", "#db2777", "#db2777"},
						{"amber", "#ca8a04", "#ca8a04"},
					}
					for _, p := range presets {
						c.Key(p.key)
						mila.Tag(c, p.name, mila.TagOptions{
							Color:      ui.Hex(p.hex),
							Variant:    v,
							Borderless: d.Borderless,
							Icon:       icons.Bookmark(),
							Disabled:   d.Disabled,
						})
					}
				})
			}
		})

	case 4: // Tag-05: Checkable Tag
		topics := [5]struct {
			key   string
			label string
			tone  mila.TagTone
		}{
			{"mygo", "MyGo", mila.TagProcessing},
			{"tokens", tagCopy(locale, "FilterTokens"), mila.TagBrand},
			{"a11y", tagCopy(locale, "FilterA11y"), mila.TagSuccess},
			{"wasm", "Wasm", mila.TagProcessing},
			{"motion", tagCopy(locale, "FilterMotion"), mila.TagWarning},
		}
		limit := len(topics)
		if compact {
			limit = 3
		}
		v := mila.TagSubtle
		if d.Solid {
			v = mila.TagSolid
		}
		ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
			ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				for i := range limit {
					item := topics[i]
					c.Key(item.key)
					mila.CheckableTag(c, &d.Checked[i], item.label, mila.TagOptions{
						Tone:         item.tone,
						Variant:      v,
						Borderless:   d.Borderless,
						Disabled:     d.Disabled,
						ReduceMotion: d.Reduced,
					})
				}
			})
			if !compact {
				var active []string
				for i, item := range topics {
					if d.Checked[i] {
						active = append(active, item.label)
					}
				}
				summary := tagCopy(locale, "FilterNone")
				if len(active) > 0 {
					summary = tagCopy(locale, "FilterSelected", map[string]any{"items": strings.Join(active, ", ")})
				}
				ui.Text(c, summary).FontSize(mila.FontCaption).TextColor(muted)
			}
		})

	case 5: // Tag-06: Dynamic Editable Tags (+ New Tag)
		ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
			ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				for _, item := range d.Items {
					id := item.ID
					c.Key(id)
					mila.Tag(c, item.Label, mila.TagOptions{
						Borderless: d.Borderless,
						Disabled:   d.Disabled,
						OnClose: func() {
							d.Items = slices.DeleteFunc(d.Items, func(x editableTagItem) bool { return x.ID == id })
							d.Notice = ""
						},
					})
				}
				// Keep the inline editor keyed and mounted under Hidden so opening
				// focuses immediately and language switches preserve draft/undo.
				c.Key("new-tag-editor")
				ui.Row(c).Hidden(!d.Editing).Gap(6).AlignItems(ui.Center).Children(func() {
					c.Key("input")
					mila.StyleInput(c, ui.TextInput(c, &d.Draft)).
						Bind(&d.Focus).
						Width(132).Height(26).Padding(0, 8).FontSize(mila.FontCaption).
						Label(tagCopy(locale, "NewTagInputLabel")).
						Placeholder(tagCopy(locale, "NewTagPlaceholder")).
						Disabled(d.Disabled).
						OnSubmit(func() { d.commitDraft(locale) }).
						OnShortcut(0, ui.KeyEscape, func() {
							d.Draft = ""
							d.Editing = false
						})
					c.Key("confirm")
					mila.Button(c, tagCopy(locale, "AddConfirm"), mila.ButtonOptions{
						Style: mila.ButtonStyle{Variant: mila.Primary, Size: mila.Small, Disabled: d.Disabled},
					}).Height(26).Padding(0, 8).OnClick(func() { d.commitDraft(locale) })
				})
				if !d.Editing {
					c.Key("new-tag-trigger")
					btn := ui.ButtonBase(c).MinHeight(24).Padding(0, 8).Gap(4).AlignItems(ui.Center).
						Radius(6).Border(1, c.Theme().Border).Background(ui.Transparent).
						Label(tagCopy(locale, "NewTagButton")).Disabled(d.Disabled)
					if !btn.IsDisabled() {
						btn.Cursor(ui.CursorPointer)
						if btn.Hovered() {
							btn.Background(c.Theme().SurfaceHover)
						}
					}
					fg := c.Theme().Text
					if btn.IsDisabled() {
						fg = mila.Colors(c.Theme().Dark).Muted
					}
					btn.Children(func() {
						ui.Icon(c, icons.Plus()).Size(12, 12).TextColor(fg).AccessHidden(true)
						ui.Text(c, tagCopy(locale, "NewTagButton")).FontSize(mila.FontCaption).FontWeight(500).TextColor(fg).SingleLine().AccessHidden(true)
					}).OnClick(func() {
						d.Editing = true
						d.Notice = ""
						d.Focus.Focus(c)
					})
				}
			})
			if !compact && d.Notice != "" {
				ui.Text(c, d.Notice).FontSize(mila.FontCaption).TextColor(muted)
			}
		})
	}
}

func tagVariantLiteral(v mila.TagVariant) string {
	switch v {
	case mila.TagSolid:
		return "mila.TagSolid"
	case mila.TagOutline:
		return "mila.TagOutline"
	default:
		return "mila.TagSubtle"
	}
}

func tagCode(index int, d *tagDemo, language string) string {
	key := tagCodeKey{
		index:       index,
		language:    language,
		disabled:    d.Disabled,
		borderless:  d.Borderless,
		external:    d.External,
		spin:        d.Spin,
		showOutline: d.ShowOutline,
		solid:       d.Solid,
		outln:       d.Outline,
		reduced:     d.Reduced,
	}
	return d.code.get(key, func() string {
		switch index {
		case 0:
			return fmt.Sprintf(
				"mila.Tag(c, %q, mila.TagOptions{Borderless: %t, Disabled: %t})\nmila.LinkTag(c, %q, %q, mila.LinkTagOptions{\n    External: %t, Borderless: %t, Disabled: %t,\n})",
				tagCopy(language, "Basic1"), d.Borderless, d.Disabled,
				tagCopy(language, "LinkLabel"), linkDemoURL,
				d.External, d.Borderless, d.Disabled,
			)
		case 1:
			return fmt.Sprintf(
				"// OnClose reports intent only; omitting slice removal prevents closing.\nc.Key(\"prevent\")\nmila.Tag(c, %q, mila.TagOptions{\n    Borderless: %t, Disabled: %t,\n    OnClose: func() { state.Intercepted++ },\n})\nc.Key(\"custom-close\")\nmila.Tag(c, %q, mila.TagOptions{\n    CloseIcon: icons.CircleX(),\n    OnClose:   func() { removeTag(\"tag-2\") },\n})",
				tagCopy(language, "PreventDefault"), d.Borderless, d.Disabled,
				tagCopy(language, "Closable2"),
			)
		case 2:
			var b strings.Builder
			fmt.Fprintf(&b, "mila.Tag(c, %q, mila.TagOptions{Tone: mila.TagSuccess, Icon: icons.CircleCheck()})\n", tagCopy(language, "StatusSuccess"))
			fmt.Fprintf(&b, "mila.Tag(c, %q, mila.TagOptions{\n    Tone: mila.TagProcessing, Icon: icons.RefreshCw(),\n    Spin: %t, Borderless: %t, ReduceMotion: %t,\n})\n", tagCopy(language, "StatusProcessing"), d.Spin, d.Borderless, d.Reduced)
			fmt.Fprintf(&b, "mila.Tag(c, %q, mila.TagOptions{\n    Tone: mila.TagDanger, Variant: mila.TagSolid, Icon: icons.CircleX(),\n})", tagCopy(language, "StatusError"))
			if d.ShowOutline {
				fmt.Fprintf(&b, "\nmila.Tag(c, %q, mila.TagOptions{\n    Tone: mila.TagWarning, Variant: mila.TagOutline, Icon: icons.CircleAlert(),\n})", tagCopy(language, "StatusWarning"))
			}
			return b.String()
		case 3:
			v := tagVariantLiteral(d.selectedVariant())
			return fmt.Sprintf(
				"mila.Tag(c, \"release/v0.8\", mila.TagOptions{\n    Tone: mila.TagBrand, Variant: %s,\n    Borderless: %t, Icon: icons.GitBranch(), Disabled: %t,\n})\nmila.Tag(c, \"#7c3aed\", mila.TagOptions{\n    Color: ui.Hex(\"#7c3aed\"), Variant: %s,\n    Borderless: %t, Icon: icons.Bookmark(), Disabled: %t,\n})",
				v, d.Borderless, d.Disabled, v, d.Borderless, d.Disabled,
			)
		case 4:
			v := "mila.TagSubtle"
			if d.Solid {
				v = "mila.TagSolid"
			}
			return fmt.Sprintf(
				"c.Key(\"filter-mygo\")\nmila.CheckableTag(c, &state.MyGo, \"MyGo\", mila.TagOptions{\n    Tone: mila.TagProcessing, Variant: %s,\n    Disabled: %t, ReduceMotion: %t,\n})",
				v, d.Disabled, d.Reduced,
			)
		default:
			return fmt.Sprintf(
				"for _, item := range state.Tags {\n    c.Key(item.ID)\n    mila.Tag(c, item.Label, mila.TagOptions{\n        Borderless: %t, Disabled: %t,\n        OnClose: func() { state.remove(item.ID) },\n    })\n}\n// Pair with a keyed TextInput OnSubmit to append new tags.",
				d.Borderless, d.Disabled,
			)
		}
	})
}

func (s *State) tagSections(index int) []documentSection {
	d := &s.Tags.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Tags.Modules[index]
	}
	return []documentSection{
		{
			ID:    "usage",
			Title: tagCopy(s.locale, "Usage"),
			Body: func(c *ui.Context, width float32) {
				s.documentExample(c, documentExampleOptions{
					ID:    "usage",
					Label: tagCopy(c.Locale(), "Usage"),
					Code:  tagCode(index, d, c.Locale()),
					Preview: func() {
						ui.Column(c).FillWidth().MaxWidth(560).MinWidth(0).Children(func() {
							renderTag(c, index, d, false)
						})
					},
					Settings: func() {
						locale := c.Locale()
						ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
							mila.Checkbox(c, &d.Disabled, mila.CheckboxOptions{Label: tagCopy(locale, "OptDisabled")})
							if index != 4 {
								mila.Checkbox(c, &d.Borderless, mila.CheckboxOptions{Label: tagCopy(locale, "OptBorderless")})
							}
							switch index {
							case 0:
								mila.Checkbox(c, &d.External, mila.CheckboxOptions{Label: tagCopy(locale, "OptExternal")})
							case 2:
								mila.Checkbox(c, &d.Spin, mila.CheckboxOptions{Label: tagCopy(locale, "OptSpin")})
								mila.Checkbox(c, &d.ShowOutline, mila.CheckboxOptions{Label: tagCopy(locale, "OptOutlineRow")})
								mila.Checkbox(c, &d.Reduced, mila.CheckboxOptions{Label: tagCopy(locale, "OptReduceMotion")})
							case 3:
								mila.Checkbox(c, &d.Solid, mila.CheckboxOptions{Label: tagCopy(locale, "OptSolid")}).OnChange(func() {
									if d.Solid {
										d.Outline = false
									}
								})
								mila.Checkbox(c, &d.Outline, mila.CheckboxOptions{Label: tagCopy(locale, "OptOutline")}).OnChange(func() {
									if d.Outline {
										d.Solid = false
									}
								})
							case 4:
								mila.Checkbox(c, &d.Solid, mila.CheckboxOptions{Label: tagCopy(locale, "OptSolid")})
								mila.Checkbox(c, &d.Reduced, mila.CheckboxOptions{Label: tagCopy(locale, "OptReduceMotion")})
							}
						})
					},
				})
			},
		},
		{
			ID:    "contract",
			Title: tagCopy(s.locale, "ContractTitle"),
			Body: func(c *ui.Context, width float32) {
				ui.Text(c, tagCopy(c.Locale(), "Contract")).FontSize(mila.FontBody).LineHeight(1.7)
			},
		},
	}
}

func tagCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{
		Index:            187 + index,
		ID:               id,
		Name:             galleryText("zh-Hans", key+"_name"),
		ShortName:        galleryText("zh-Hans", key+"_name"),
		Purpose:          galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "标签",
		Category:         "数据展示",
		Doc:              "docs/tag.md",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.tagSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.tagSections(index) },
	}
}
