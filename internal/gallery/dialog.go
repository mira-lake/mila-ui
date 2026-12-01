package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var dialogIDs = []string{"dialog-basic", "dialog-icon", "dialog-form", "dialog-scroll", "dialog-confirmation", "dialog-nested"}

func dialogIndex(id string) int              { return slices.Index(dialogIDs, id) }
func dialogCopy(language, key string) string { return galleryText(language, "dialog"+key) }

type dialogDemo struct {
	Open, Child, Busy, Attempted, Confirmed bool
	ChildWasOpen                            bool
	OpenEscapePending, ChildEscapePending   bool
	OpenEscapeReturn, ChildEscapeReturn     uint8
	ChildTrigger                            ui.Handle
	Value                                   string
	Width                                   float32
	Footerless                              bool
	Scroll, ChildScroll                     ui.ScrollState
	code                                    exampleCodeCache[dialogCodeKey]
}

const (
	dialogEscapeReturnNone uint8 = iota
	dialogEscapeReturnActive
	dialogEscapeReturnPending = 4
)

func applyDialogEscapeFocusRing(c *ui.Context, btn ui.Element, state *uint8, dialogOpen bool) {
	if dialogOpen {
		*state = dialogEscapeReturnNone
		return
	}
	btn.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown {
			*state = dialogEscapeReturnNone
		}
	})
	if *state == dialogEscapeReturnNone {
		return
	}
	if btn.FocusVisible() || btn.Pressed() {
		*state = dialogEscapeReturnNone
		return
	}
	if btn.Focused() {
		*state = dialogEscapeReturnActive
		theme.TokensFor(c.Theme()).ApplyFocusRingRadius(btn, c.Theme().Radius, false)
		return
	}
	if *state > dialogEscapeReturnActive {
		// Native restoreFocus runs during frame commit after the dismissal passes
		// finish; hold pending across the remaining passes and request a follow-up
		// frame so the restored focus can be observed.
		*state--
		if *state > dialogEscapeReturnActive {
			c.Invalidate()
			return
		}
	}
	*state = dialogEscapeReturnNone
}

type dialogFamily struct{ Forms, Modules, Previews [6]dialogDemo }
type dialogCodeKey struct {
	Language         string
	Width            float32
	Busy, Footerless bool
}

func dialogOptions(index int, language string, width float32) surface.DialogOptions {
	o := surface.DialogOptions{Title: dialogCopy(language, fmt.Sprintf("Heading%d", index)), Description: dialogCopy(language, fmt.Sprintf("Description%d", index)), Width: width}
	switch index {
	case 1:
		o.Icon = icons.Info()
	case 4:
		o.Icon = icons.TriangleAlert()
	}
	return o
}

func renderDialog(c *ui.Context, index int, d *dialogDemo, compact bool) {
	language := c.Locale()
	ui.Column(c).MinWidth(0).MaxWidth(480).AlignItems(ui.Center).Gap(12).Children(func() {
		if !compact {
			ui.Text(c, dialogCopy(language, "PreviewHint")).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.55)
		}
		ui.Row(c).Children(func() {
			openBtn := button.StyleButton(c, ui.Button(c, dialogCopy(language, "Open")), button.Style{Variant: button.Neutral}).OnClick(func() {
				d.OpenEscapeReturn = dialogEscapeReturnNone
				d.Open = true
			})
			applyDialogEscapeFocusRing(c, openBtn, &d.OpenEscapeReturn, d.Open)
		})
		if d.Confirmed && !compact {
			ui.Text(c, dialogCopy(language, "Receipt")).Role(ui.RoleStatus).TextColor(c.Theme().TextMuted).FontSize(theme.TokensOf(c).Typography.Caption)
		}
	})
	if !d.Open {
		d.Child = false
		return
	}
	o := dialogOptions(index, language, d.Width)
	show := surface.Dialog
	if index == 4 {
		show = surface.AlertDialog
	}
	body := func() {
		switch index {
		case 2:
			errorText := ""
			if d.Attempted && strings.TrimSpace(d.Value) == "" {
				errorText = dialogCopy(language, "Required")
			}
			c.Key("value-field")
			input.SettingRow(c, input.FieldOptions{Label: dialogCopy(language, "Field"), Help: dialogCopy(language, "FieldHelp"), Error: errorText, Stacked: true}, func() ui.Element {
				c.Key("value")
				return input.Input(c, &d.Value, input.Options{Label: dialogCopy(language, "Field"), Placeholder: dialogCopy(language, "Placeholder"), Invalid: errorText != "", Disabled: d.Busy}).AutoFocus().OnSubmit(func() { d.submit(index) })
			})
		case 3:
			section, paragraph := dialogCopy(language, "Section"), dialogCopy(language, "Paragraph")
			for i := range 12 {
				c.Key(i)
				ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
					ui.Text(c, fmt.Sprintf("%02d · %s", i+1, section)).FontWeight(500)
					ui.Text(c, paragraph).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				})
			}
		case 5:
			ui.Text(c, dialogCopy(language, "NestedBody")).LineHeight(1.6)
			c.Key("child-trigger")
			childBtn := button.StyleButton(c, ui.Button(c, dialogCopy(language, "OpenChild")), button.Style{}).Bind(&d.ChildTrigger).AutoFocus().OnClick(func() {
				d.ChildEscapeReturn = dialogEscapeReturnNone
				d.Child = true
			})
			applyDialogEscapeFocusRing(c, childBtn, &d.ChildEscapeReturn, d.Child)
			c.Key(&d.Child)
			childPanel := surface.Dialog(c, &d.Child, surface.DialogOptions{Title: dialogCopy(language, "ChildTitle"), Description: dialogCopy(language, "ChildDescription"), Width: 360}, func() {
				ui.Text(c, dialogCopy(language, "ChildBody")).LineHeight(1.6)
			}, func() {
				button.StyleButton(c, ui.Button(c, dialogCopy(language, "Back")), button.Style{Variant: button.Primary}).AutoFocus().OnClick(func() { d.Child = false })
			}, &d.ChildScroll)
			if childPanel.Valid() {
				childPanel.ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputKeyDown && ev.Mods == 0 && ev.Key == ui.KeyEscape {
						d.ChildEscapePending = true
					}
				})
			}
			// Explicitly target the nested trigger: MyGo may first move focus to
			// the parent's first control when its top modal scope disappears.
			if d.ChildWasOpen && !d.Child {
				if d.ChildEscapePending && childPanel.Dismissed() {
					d.ChildEscapeReturn = dialogEscapeReturnPending
					c.Invalidate()
				}
				d.ChildTrigger.Focus(c)
			}
			d.ChildEscapePending = false
			d.ChildWasOpen = d.Child
		default:
			ui.Text(c, dialogCopy(language, fmt.Sprintf("Body%d", index))).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6)
		}
	}
	var actions func()
	if !d.Footerless || index != 0 {
		actions = func() {
			cancel := button.StyleButton(c, ui.Button(c, dialogCopy(language, "Cancel")), button.Style{Variant: button.Quiet}).OnClick(func() { d.Open = false })
			if index == 4 {
				cancel.AutoFocus()
			}
			label, variant := dialogCopy(language, "Continue"), button.Primary
			if index == 2 {
				label = dialogCopy(language, "Submit")
			}
			if index == 4 {
				label, variant = dialogCopy(language, "Confirm"), button.Danger
			}
			if index == 2 {
				button.LoadingButton(c, label, button.Options{
					Style: button.Style{Variant: variant, Busy: d.Busy},
				}).OnClick(func() { d.submit(index) })
			} else {
				button.StyleButton(c, ui.Button(c, label), button.Style{Variant: variant, Busy: d.Busy}).OnClick(func() { d.submit(index) })
			}
		}
	}
	c.Key(d)
	panel := show(c, &d.Open, o, body, actions, &d.Scroll)
	if panel.Valid() {
		panel.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown {
				d.ChildEscapeReturn = dialogEscapeReturnNone
			}
			if ev.Kind == ui.InputKeyDown && ev.Mods == 0 && ev.Key == ui.KeyEscape && !d.Child {
				d.OpenEscapePending = true
			}
		})
	}
	// Descendant presentation must not reappear after the parent was dismissed.
	if !d.Open {
		if d.OpenEscapePending && panel.Dismissed() {
			d.OpenEscapeReturn = dialogEscapeReturnPending
			c.Invalidate()
		}
		d.Child = false
		d.ChildEscapePending = false
		d.ChildEscapeReturn = dialogEscapeReturnNone
	}
	d.OpenEscapePending = false
}

func (d *dialogDemo) submit(index int) {
	if d.Busy {
		return
	}
	d.Attempted = true
	if index == 2 && strings.TrimSpace(d.Value) == "" {
		return
	}
	d.Confirmed, d.Open = true, false
}

func (s *State) dialogSections(index int) []documentSection {
	d := &s.Dialogs.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Dialogs.Modules[index]
	}
	title := rawCatalogText(s.locale, CatalogEntry{ID: dialogIDs[index]}, "name")
	return []documentSection{
		{ID: "usage", Title: title, Body: func(c *ui.Context, width float32) {
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.source(index, c.Locale())
			}
			s.documentExample(c, documentExampleOptions{ID: dialogIDs[index], Label: title, Code: code, Preview: func() { renderDialog(c, index, d, false) }, Settings: func() {
				widthKey := "440"
				switch d.Width {
				case 360:
					widthKey = "360"
				case 640:
					widthKey = "640"
				}
				ui.Row(c).Wrap().Gap(12).AlignItems(ui.End).Children(func() {
					ui.Column(c).Gap(5).MinWidth(0).Children(func() {
						ui.Text(c, dialogCopy(c.Locale(), "Width")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
						segmented.Segmented(c, &widthKey, []segmented.SegmentOption{
							{ID: "360", Label: "360"},
							{ID: "440", Label: "440"},
							{ID: "640", Label: "640"},
						}, segmented.Options{
							Label: dialogCopy(c.Locale(), "Width"),
							Size:  button.Small,
							OnChange: func(v string) {
								switch v {
								case "360":
									d.Width = 360
								case "640":
									d.Width = 640
								default:
									d.Width = 440
								}
							},
						})
					})
					if index == 0 {
						checkbox.Checkbox(c, &d.Footerless, checkbox.Options{Label: dialogCopy(c.Locale(), "Footerless")})
					}
					if index == 2 {
						checkbox.Checkbox(c, &d.Busy, checkbox.Options{Label: dialogCopy(c.Locale(), "Busy")})
					}
				})
			}})
		}},
		{ID: "contract", Title: dialogCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, dialogCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func dialogCatalogEntry(index int) CatalogEntry {
	id := dialogIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	name := galleryText("zh-Hans", key+"_name")
	return CatalogEntry{Index: 415 + index, ID: id, Name: name, ShortName: name, Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "对话框", Category: "布局与容器", Topic: "dialog", sourceFile: "dialog.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.dialogSections(index) },
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.dialogSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
	}
}
