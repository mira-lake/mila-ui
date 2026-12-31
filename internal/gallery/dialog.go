package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var dialogIDs = []string{"dialog-basic", "dialog-icon", "dialog-form", "dialog-scroll", "dialog-confirmation", "dialog-nested"}

func dialogIndex(id string) int              { return stringIndex(dialogIDs, id) }
func dialogCopy(language, key string) string { return galleryText(language, "dialog"+key) }

type dialogDemo struct {
	Open, Child, Busy, Attempted, Confirmed, Footerless *ui.Signal[bool]
	Value, Submitted, Width                             *ui.Signal[string]
	Scroll, ChildScroll                                 *ui.ScrollState
}

func (d *dialogDemo) init() {
	if d.Open != nil {
		return
	}
	d.Open, d.Child = ui.NewSignal(false), ui.NewSignal(false)
	d.Busy, d.Attempted = ui.NewSignal(false), ui.NewSignal(false)
	d.Confirmed, d.Footerless = ui.NewSignal(false), ui.NewSignal(false)
	d.Value, d.Submitted, d.Width = ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("440")
	d.Scroll, d.ChildScroll = ui.NewScrollState(), ui.NewScrollState()
}

func (d *dialogDemo) width() float32 {
	switch d.Width.Get() {
	case "360":
		return 360
	case "640":
		return 640
	}
	return 440
}

// The modal restores its own trigger. Mark that return as keyboard focus
// after Escape, even if the trigger was originally clicked.
func dialogFocusReturn(o *surface.DialogOptions, trigger ui.Element) {
	c := ui.Current()
	// Start tracking before the first key press, even when nothing in the
	// modal has focus. A failed submit is not a later dismissal.
	readers.UntrackValue(c.KeysDown)
	o.OnDismiss = func() {
		trigger.FocusRing(c.KeyDown(ui.KeyEscape) || c.KeyDown(ui.KeyEnter) || c.KeyDown(ui.KeySpace))
	}
	trigger.OnFocus(func(focused bool) {
		if !focused {
			trigger.FocusRing(true)
		} else if c.KeyDown(ui.KeyEscape) {
			trigger.Focus(ui.FocusOptions{PreventScroll: true, FocusVisible: true})
		}
	})
}

type dialogFamily struct{ Forms, Modules, Previews [6]dialogDemo }

const dialogDiscardTargetPath = "ui/surface/dialog.go"

type dialogScrollClause struct {
	titleKey string
	bodyKeys []string
	bullets  bool
}

var dialogScrollClauses = []dialogScrollClause{
	{titleKey: "foundationColors", bodyKeys: []string{"foundationColorMeaning"}},
	{titleKey: "foundationSurfaces", bodyKeys: []string{"foundationSurfacesMeaning", "foundationThreeModesMeaning"}},
	{titleKey: "foundationEmphasis", bodyKeys: []string{"foundationEmphasisMeaning"}},
	{titleKey: "foundationOLEDContractTitle", bodyKeys: []string{
		"foundationOLEDRuleCanvas",
		"foundationOLEDRuleLines",
		"foundationOLEDRuleSelection",
		"foundationOLEDRuleActions",
		"foundationOLEDRuleInverse",
	}, bullets: true},
	{titleKey: "foundationTypography", bodyKeys: []string{"foundationTypeMeaning"}},
	{titleKey: "foundationStates", bodyKeys: []string{"foundationStatesMeaning", "foundationCompositionMeaning"}},
	{titleKey: "foundationSizes", bodyKeys: []string{"foundationSizesMeaning"}},
	{titleKey: "foundationGeometry", bodyKeys: []string{"foundationGeometryMeaning", "foundationSpaceRadiusMeaning"}},
	{titleKey: "foundationMotionScaleTitle", bodyKeys: []string{"foundationMotionScaleMeaning"}},
}

func dialogOptions(index int, width float32) surface.DialogOptions {
	title := liveText(dialogCopy, fmt.Sprintf("Heading%d", index))
	desc := liveText(dialogCopy, fmt.Sprintf("Description%d", index))
	o := surface.DialogOptions{Title: title, Description: desc, Width: width}
	switch index {
	case 1:
		o.Icon = icons.Info()
	case 4:
		o.Icon = icons.TriangleAlert()
	}
	return o
}

func (d *dialogDemo) formHint(lang string) string {
	value := d.Value.Get()
	if value == d.Submitted.Get() {
		return dialogCopy(lang, "FormHint")
	}
	if strings.TrimSpace(value) == "" {
		return dialogCopy(lang, "FormEmpty")
	}
	return galleryText(lang, "dialogFormDraft", map[string]any{"value": value})
}

func renderDialog(index int, d *dialogDemo, compact bool) {
	c := ui.Current()
	d.init()
	var openBtn ui.Element
	ui.OnCleanup(func() {
		d.Child.Set(false)
		d.Open.Set(false)
	})
	preview := ui.Column().Style(style.MinWidth(0), style.MaxWidth(480), style.Align(style.Center), style.Gap(12))
	form := index == 2 && !compact
	if form {
		preview.Style(style.Width(style.Fill))
	}
	line := style.Of(style.Width(style.Fill), style.MinWidth(0), style.TextAlign(style.Center), style.SingleLine(true), style.Ellipsis("…"))
	preview.Children(func() {
		if form {
			ui.Text(func() string { return d.formHint(c.Locale()) }).TooltipTruncated().Style(line, theme.TextRoleStyle(theme.TextBody))
		} else if !compact {
			ui.Text(liveText(dialogCopy, "PreviewHint")).Style(paintutil.BodySize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.55))
		}
		ui.Row().Children(func() {
			onOpen := setFlag(d.Open, true)
			if index == 4 {
				onOpen = func() {
					d.Confirmed.Set(false)
					d.Attempted.Set(false)
					d.Open.Set(true)
				}
			}
			openBtn = button.StyleButton(ui.Button(liveText(dialogCopy, "Open")), button.Style{Variant: button.Neutral}).OnClick(onOpen)
		})
		if !compact {
			if form {
				slot := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0))
				slot.Children(func() {
					msg := ui.Text(func() string {
						return galleryText(c.Locale(), "dialogFormReceipt", map[string]any{"value": d.Submitted.Get()})
					}).Role(ui.RoleStatus).Hidden(inverted(d.Confirmed)).TooltipTruncated().
						Style(line, paintutil.MutedText(theme.TokensOf()), theme.TextRoleStyle(theme.TextCaption))
					slot.Measure(msg.MeasureWithin)
				})
			} else if index == 4 {
				slot := ui.Row().Style(style.Justify(style.Center))
				slot.Children(func() {
					msg := ui.Text(liveText(dialogCopy, "DiscardReceipt")).Role(ui.RoleStatus).Hidden(inverted(d.Confirmed)).
						Style(style.TextColor(style.Palette.TextMuted), paintutil.CaptionSize(theme.TokensOf()))
					slot.Measure(msg.MeasureWithin)
				})
			} else {
				ui.Show(d.Confirmed, func() {
					ui.Text(liveText(dialogCopy, "Receipt")).Role(ui.RoleStatus).Style(style.TextColor(style.Palette.TextMuted), paintutil.CaptionSize(theme.TokensOf()))
				})
			}
		}
	})
	o := dialogOptions(index, 0)
	dialogFocusReturn(&o, openBtn)
	show := surface.Dialog
	if index == 4 {
		show = surface.AlertDialog
	}
	var formField ui.Element
	body := func() {
		switch index {
		case 2:
			errorText := func() string {
				if d.Attempted.Get() && strings.TrimSpace(d.Value.Get()) == "" {
					return dialogCopy(c.Locale(), "Required")
				}
				return ""
			}
			input.SettingRow(input.FieldOptions{
				Label: liveText(dialogCopy, "Field"),
				Help: func() string {
					if errorText() != "" {
						return ""
					}
					return dialogCopy(c.Locale(), "FieldHelp")
				},
				Error:   errorText,
				Stacked: true,
			}, func() ui.Element {
				var field *ui.TextInputElement
				var resume, posted bool
				ui.Watch(d.Busy.Get, func(busy, wasBusy bool) {
					if field == nil {
						return
					}
					if busy {
						resume = resume || field.Focused()
					} else if wasBusy && resume && !posted {
						// Let the input apply its enabled binding before returning focus.
						posted = true
						c.Post(func() {
							posted = false
							if field.Valid() && d.Open.Peek() && !d.Busy.Peek() {
								resume = false
								field.Focus()
							}
						})
					}
				})
				field = input.Input(d.Value, input.Options{
					Label:       liveText(dialogCopy, "Field"),
					Placeholder: liveText(dialogCopy, "Placeholder"),
					Invalid:     func() bool { return errorText() != "" },
				})
				field.Disabled(d.Busy.Get).Ref(&formField)
				field.OnSubmit(func() { d.submit(index, formField) })
				return field.AutoFocus()
			})
		case 3:
			tok := theme.TokensOf()
			for i, clause := range dialogScrollClauses {
				ui.Column().Key(i).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
					ui.Text(func() string {
						return fmt.Sprintf("%02d · %s", i+1, galleryText(c.Locale(), clause.titleKey))
					}).Style(style.FontWeight(500))
					for j, key := range clause.bodyKeys {
						if clause.bullets {
							ui.Row().Key(j).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8), style.Align(style.Start)).Children(func() {
								ui.Box().Style(
									style.Width(4),
									style.Height(4),
									style.NoShrink(true),
									style.Margin(8, 0, 0, 0),
									style.Radius(theme.RadiusPill),
									style.Background(func() style.Color { return tok.Get().Text.Muted }),
								).AccessHidden(true)
								ui.Text(liveGallery(key)).Style(style.Grow(1), style.MinWidth(0), paintutil.BodySize(tok), style.TextColor(style.Palette.TextMuted), style.LineHeight(theme.LineHeightBody))
							})
						} else {
							ui.Text(liveGallery(key)).Key(j).Style(paintutil.BodySize(tok), style.TextColor(style.Palette.TextMuted), style.LineHeight(theme.LineHeightBody))
						}
					}
				})
			}
		case 4:
			tok := theme.TokensOf()
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(10)).Children(func() {
				ui.Row().Style(
					style.Width(style.Fill),
					style.MinWidth(0),
					style.Padding(8, 10),
					style.Gap(8),
					style.Align(style.Center),
					paintutil.ControlRadius(tok),
					paintutil.SurfaceInset(tok),
					paintutil.SubtleBorder(tok),
				).Children(func() {
					ui.Icon(icons.Must("file-code")).Style(style.Width(14), style.Height(14), style.NoShrink(true), paintutil.MutedText(tok)).AccessHidden(true)
					ui.Text(dialogDiscardTargetPath).Style(
						style.Grow(1),
						style.MinWidth(0),
						cardCaption(),
						theme.Style(func(t *theme.Tokens) style.Attr { return style.Font(t.Typography.MonoFont) }),
						style.SingleLine(true),
						style.Ellipsis("…"),
					)
					diffviewer.DiffStats(diffviewer.DiffCounts{
						Added:   18,
						Deleted: 6,
						Status:  diffviewer.StatsComplete,
					}, diffviewer.DiffStatsOptions{}).Style(style.NoShrink(true))
				})
				ui.Text(liveText(dialogCopy, "Body4")).Style(paintutil.BodySize(tok), style.LineHeight(theme.LineHeightBody))
			})
		case 5:
			ui.Text(liveText(dialogCopy, "NestedBody")).Style(style.LineHeight(1.6))
			childBtn := button.StyleButton(ui.Button(liveText(dialogCopy, "OpenChild")), button.Style{}).Key("child-trigger").AutoFocus().OnClick(setFlag(d.Child, true))
			childOptions := surface.DialogOptions{Title: liveText(dialogCopy, "ChildTitle"), Description: liveText(dialogCopy, "ChildDescription"), Width: 360}
			dialogFocusReturn(&childOptions, childBtn)
			ui.OnCleanup(setFlag(d.Child, false))
			surface.Dialog(d.Child, childOptions, func() {
				ui.Text(liveText(dialogCopy, "ChildBody")).Style(style.LineHeight(1.6))
			}, func() {
				button.StyleButton(ui.Button(liveText(dialogCopy, "Back")), button.Style{Variant: button.Primary}).AutoFocus().OnClick(setFlag(d.Child, false))
			}, d.ChildScroll)
		default:
			ui.Text(liveText(dialogCopy, fmt.Sprintf("Body%d", index))).Style(paintutil.BodySize(theme.TokensOf()), style.LineHeight(1.6))
		}
	}
	actions := func() {
		cancelKey := "Cancel"
		if index == 4 {
			cancelKey = "KeepEditing"
		}
		cancel := button.StyleButton(ui.Button(liveText(dialogCopy, cancelKey)), button.Style{Variant: button.Quiet}).OnClick(setFlag(d.Open, false))
		if index == 4 {
			cancel.AutoFocus()
		}
		if index == 2 {
			submit, submitting := liveText(dialogCopy, "Submit"), liveText(dialogCopy, "Submitting")
			opts := button.Options{Style: button.Style{Variant: button.Primary, Busy: d.Busy.Get}}
			button.LoadingButton(func() string {
				if d.Busy.Get() {
					return submitting()
				}
				return submit()
			}, opts).Style(buttonLabelMinWidth(submit, submitting, opts)).OnClick(func() { d.submit(index, formField) })
			return
		}
		labelKey, variant := "Continue", button.Primary
		if index == 4 {
			labelKey, variant = "Confirm", button.Danger
		}
		button.StyleButton(ui.Button(liveText(dialogCopy, labelKey)), button.Style{Variant: variant, Busy: d.Busy.Get}).OnClick(func() { d.submit(index, formField) })
	}
	ui.DynamicOn(d.width, func(w float32) {
		opts := o
		opts.Width = w
		if index == 0 {
			ui.DynamicOn(d.Footerless.Get, func(footerless bool) {
				if footerless {
					show(d.Open, opts, body, nil, d.Scroll)
				} else {
					show(d.Open, opts, body, actions, d.Scroll)
				}
			})
		} else {
			show(d.Open, opts, body, actions, d.Scroll)
		}
	})
}

func (d *dialogDemo) submit(index int, field ui.Element) {
	if !d.Open.Peek() || d.Child.Peek() || d.Busy.Peek() {
		return
	}
	if index == 2 {
		value := d.Value.Peek()
		if strings.TrimSpace(value) == "" {
			d.Attempted.Set(true)
			field.Focus()
			return
		}
		d.Submitted.Set(value)
		d.Attempted.Set(false)
	} else {
		d.Attempted.Set(true)
	}
	d.Confirmed.Set(true)
	d.Open.Set(false)
}

func (s *State) dialogSections(index int) documentDetail {
	d := &s.Dialogs.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.Dialogs.Modules[index]
	}
	title := rawCatalogText(s.locale, CatalogEntry{key: dialogIDs[index]}, "name")
	d.init()
	return documentDetail{
		Stages: []documentStage{{
			ID:      "usage",
			Title:   title,
			Preview: func(_ float32) { renderDialog(index, d, false) },
			Settings: func() {
				ui.Row().Style(style.Wrap(true), style.Gap(12), style.Align(style.End)).Children(func() {
					ui.Column().Style(style.Gap(5), style.MinWidth(0)).Children(func() {
						ui.Text(liveText(dialogCopy, "Width")).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
						segmented.Segmented(d.Width, []segmented.SegmentOption{
							{ID: "360", Label: "360"},
							{ID: "440", Label: "440"},
							{ID: "640", Label: "640"},
						}, segmented.Options{
							Label: liveText(dialogCopy, "Width"),
							Size:  button.Small,
						})
					})
					if index == 0 {
						checkbox.Checkbox(d.Footerless, checkbox.Options{Label: liveText(dialogCopy, "Footerless")})
					}
					if index == 2 {
						checkbox.Checkbox(d.Busy, checkbox.Options{Label: liveText(dialogCopy, "Busy")})
					}
				})
			},
		}},
		Code: compiledExample(fmt.Sprintf("Dialog-%02d", index+1)),
	}
}

func dialogCatalogEntry(index int) CatalogEntry {
	id := dialogIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	name := galleryText("zh-Hans", key+"_name")
	return CatalogEntry{key: id, Name: name, ShortName: name, Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "对话框", Category: "布局与容器", Topic: "dialog", Guide: "dialog", sourceFile: "dialog.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.dialogSections(index) },
	}
}
