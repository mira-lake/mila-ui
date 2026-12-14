package gallery

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var floatingPanelIDs = [...]string{
	"floating-panel-rename",
	"floating-panel-note",
	"floating-panel-form",
}

type floatingPanelCodeKey struct {
	Variant      int
	Locale       string
	Placement    string
	Backdrop     string
	ReduceMotion bool
}

type fpSessionItem struct {
	ID         string
	Revision   uint64
	Title      string
	Suggestion []string
	SuggestIdx int
	Anchor     floatingpanel.Anchor
	source     *ui.Signal[*floatingpanel.Source]
}

func (s *fpSessionItem) publish() {
	src := floatingpanel.Source{ID: s.ID, Revision: s.Revision, Value: s.Title}
	if s.source == nil {
		s.source = ui.NewSignalFunc(new(src), func(a, b *floatingpanel.Source) bool { return *a == *b })
	} else {
		s.source.Set(new(src))
	}
}

type floatingPanelDemo struct {
	initialized         bool
	localeInit          string
	Placement, Backdrop *ui.Signal[string]
	ReduceMotion        *ui.Signal[bool]

	// Variant 0: Session rename with prefix + AI context helper actions.
	RenameState      floatingpanel.State
	ProjectPrefix    string
	Sessions         [3]fpSessionItem
	ActiveSession    *ui.Signal[int]
	AIBusy           *ui.Signal[bool]
	cancelSuggestion func()

	// Variant 1: Quick note multiline panel.
	NoteState  floatingpanel.State
	NoteSource *ui.Signal[*floatingpanel.Source]
	Notes      *ui.Signal[[]string]

	// Variant 2: Composable multi-field project edit panel.
	FormState                                    floatingpanel.State
	configureForm                                func(ui.Element)
	ProjectName, ProjectTag, ProjectSummary      *ui.Signal[string]
	DraftName, DraftTag, DraftSummary, FormError *ui.Signal[string]

	code exampleCodeCache
}

type floatingPanelFamily struct {
	Forms    [3]floatingPanelDemo
	Modules  [3]floatingPanelDemo
	Previews [3]floatingPanelDemo
}

func newFloatingPanelFamily() floatingPanelFamily {
	var f floatingPanelFamily
	for i := range 3 {
		defPlacement := "auto"
		if i == 0 {
			defPlacement = "right"
		}
		for _, d := range []*floatingPanelDemo{&f.Forms[i], &f.Modules[i], &f.Previews[i]} {
			d.Placement = ui.NewSignal(defPlacement)
			d.Backdrop = ui.NewSignal("scrim")
			d.ReduceMotion = ui.NewSignal(false)
		}
	}
	return f
}

func floatingPanelCopy(locale, key string) string {
	return galleryText(locale, "floatingPanel"+key)
}

func (d *floatingPanelDemo) ensure(locale string) {
	if !d.initialized {
		d.initialized = true
		d.localeInit = locale
		d.ProjectPrefix = "atlas-"
		d.Sessions = [3]fpSessionItem{
			{
				ID:       "session-101/title",
				Revision: 1,
				Title:    floatingPanelCopy(locale, "Session0Title"),
				Suggestion: []string{
					floatingPanelCopy(locale, "Session0SuggestA"),
					floatingPanelCopy(locale, "Session0SuggestB"),
				},
			},
			{
				ID:       "session-102/title",
				Revision: 1,
				Title:    floatingPanelCopy(locale, "Session1Title"),
				Suggestion: []string{
					floatingPanelCopy(locale, "Session1SuggestA"),
					floatingPanelCopy(locale, "Session1SuggestB"),
				},
			},
			{
				ID:       "session-103/title",
				Revision: 1,
				Title:    floatingPanelCopy(locale, "Session2Title"),
				Suggestion: []string{
					floatingPanelCopy(locale, "Session2SuggestA"),
					floatingPanelCopy(locale, "Session2SuggestB"),
				},
			},
		}

		for i := range d.Sessions {
			d.Sessions[i].publish()
		}
		d.ActiveSession = ui.NewSignal(0)
		d.AIBusy = ui.NewSignal(false)
		d.NoteSource = ui.NewSignalFunc(&floatingpanel.Source{ID: "workspace/quick-note", Revision: 1}, func(a, b *floatingpanel.Source) bool { return *a == *b })
		d.Notes = ui.NewSignalFunc([]string{
			floatingPanelCopy(locale, "NoteSeed0"),
			floatingPanelCopy(locale, "NoteSeed1"),
		}, nil)

		d.ProjectName = ui.NewSignal("Atlas Workspace")
		d.ProjectTag = ui.NewSignal("atlas-")
		d.ProjectSummary = ui.NewSignal(floatingPanelCopy(locale, "ProjectSeedSummary"))
		d.DraftName, d.DraftTag = ui.NewSignal(""), ui.NewSignal("")
		d.DraftSummary, d.FormError = ui.NewSignal(""), ui.NewSignal("")
		return
	}
	if d.localeInit == locale {
		return
	}
	old := d.localeInit
	for i := range d.Sessions {
		oldTitle := floatingPanelCopy(old, fmt.Sprintf("Session%dTitle", i))
		oldA := floatingPanelCopy(old, fmt.Sprintf("Session%dSuggestA", i))
		oldB := floatingPanelCopy(old, fmt.Sprintf("Session%dSuggestB", i))
		newTitle := floatingPanelCopy(locale, fmt.Sprintf("Session%dTitle", i))
		newA := floatingPanelCopy(locale, fmt.Sprintf("Session%dSuggestA", i))
		newB := floatingPanelCopy(locale, fmt.Sprintf("Session%dSuggestB", i))
		d.Sessions[i].Suggestion = []string{newA, newB}
		switch d.Sessions[i].Title {
		case oldTitle:
			d.Sessions[i].Title = newTitle
		case oldA:
			d.Sessions[i].Title = newA
		case oldB:
			d.Sessions[i].Title = newB
		}
		d.Sessions[i].publish()
	}

	// New notes are prepended. The original two rows keep their positions
	// from the end even when a user saves the same text.
	notes := append([]string(nil), d.Notes.Peek()...)
	if n := len(notes); n >= 2 {
		notes[n-2] = floatingPanelCopy(locale, "NoteSeed0")
		notes[n-1] = floatingPanelCopy(locale, "NoteSeed1")
		d.Notes.Set(notes)
	}
	oldSummary := floatingPanelCopy(old, "ProjectSeedSummary")
	newSummary := floatingPanelCopy(locale, "ProjectSeedSummary")
	if d.ProjectSummary.Peek() == oldSummary {
		d.ProjectSummary.Set(newSummary)
	}
	if d.DraftSummary.Peek() == oldSummary {
		d.DraftSummary.Set(newSummary)
	}
	d.localeInit = locale
}

func floatingPanelPlacement(value string) floatingpanel.Placement {
	switch value {
	case "right":
		return floatingpanel.PlacementEnd
	case "above":
		return floatingpanel.PlacementAbove
	default:
		return floatingpanel.PlacementAuto
	}
}

func floatingPanelBackdrop(value string) floatingpanel.BackdropStyle {
	switch value {
	case "blur":
		return floatingpanel.BackdropBlur
	case "none":
		return floatingpanel.BackdropNone
	default:
		return floatingpanel.BackdropScrim
	}
}

func floatingPanelIndex(id string) int {
	for i, item := range floatingPanelIDs {
		if item == id {
			return i
		}
	}
	return -1
}

func renderFloatingPanel(index int, d *floatingPanelDemo, preview bool) {
	c := ui.Current()
	ui.Watch(c.Locale, func(locale, _ string) { d.ensure(locale) })

	switch index {
	case 0:
		renderFloatingRename(d, preview)
	case 1:
		renderFloatingNote(d, preview)
	case 2:
		renderFloatingForm(d, preview)
	}
}

func floatingPanelBadge(fill style.Color) ui.Element {
	return ui.Row().Style(style.Padding(2, 6), style.Radius(6), theme.Style(func(t *theme.Tokens) style.Attr {
		if t.Mode == theme.AppearanceBlack {
			return style.Of(style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		}
		return style.Background(fill)
	}))
}

func (d *floatingPanelDemo) stopSuggestion() {
	if d.cancelSuggestion != nil {
		d.cancelSuggestion()
		d.cancelSuggestion = nil
		d.AIBusy.Set(false)
	}
}

func (d *floatingPanelDemo) suggest() {
	if d.AIBusy.Peek() || !d.RenameState.IsOpen() {
		return
	}
	token := d.RenameState.DraftToken()
	item := &d.Sessions[d.ActiveSession.Peek()]
	if !token.Valid() || len(item.Suggestion) == 0 {
		return
	}
	d.cancelSuggestion = ui.Current().After(550*time.Millisecond, func() {
		d.cancelSuggestion = nil
		d.AIBusy.Set(false)
		next := item.Suggestion[item.SuggestIdx%len(item.Suggestion)]
		if d.RenameState.ReplaceDraftForToken(token, next) {
			item.SuggestIdx++
			d.RenameState.SelectDraft()
		}
	})
	d.AIBusy.Set(true)
}

func renderFloatingRename(d *floatingPanelDemo, preview bool) {
	c := ui.Current()
	locale := c.Locale()
	ui.OnCleanup(d.stopSuggestion)
	hidden := c.WindowHidden()
	readers.WatchSnapshot(func() floatingpanel.DraftToken {
		if hidden.Get() {
			return floatingpanel.DraftToken{}
		}
		return d.RenameState.DraftToken()
	}, func(_, _ floatingpanel.DraftToken) { d.stopSuggestion() })
	count := len(d.Sessions)
	if preview {
		count = 2
	}

	openSession := func(idx int) {
		d.stopSuggestion()
		d.ActiveSession.Set(idx)
		item := &d.Sessions[idx]
		d.RenameState.OpenDraft(&item.Anchor, *item.source.Peek())
	}

	maxW := float32(336)
	if preview {
		maxW = 300
	}

	ui.Column().Style(style.Width(style.Fill), style.MaxWidth(maxW), style.MinWidth(0), style.Padding(10), style.Gap(6), theme.Style(func(t *theme.Tokens) style.Attr { return style.Radius(t.Radius.Panel) }), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Padding(0, 4, 4, 4)).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(6), style.MinWidth(0)).Children(func() {
				ui.Icon(icons.Must("folder")).Style(style.Width(14), style.Height(14), style.TextColor(style.Palette.TextMuted)).AccessHidden(true)

				ui.Text("Atlas Workspace").Style(cardCaption(), style.FontWeight(600), style.SingleLine(true), style.MinWidth(0))
			})
			floatingPanelBadge(style.Palette.Text.Alpha(0.06)).Children(func() {
				ui.Text(d.ProjectPrefix).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
			})
		})

		for i := range count {
			idx := i
			item := &d.Sessions[idx]

			title := func() string { return item.source.Get().Value }
			row := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Height(34), style.Padding(0, 4, 0, 8), style.Gap(6), style.Align(style.Center), style.Radius(8)).Focusable().
				Label(title).Key(idx).
				OnShortcut(0, ui.KeyF2, func() { openSession(idx) })

			item.Anchor.Bind(row)
			row.Style(theme.Style(func(t *theme.Tokens) style.Attr {
				active := d.RenameState.IsOpen() && d.ActiveSession.Get() == idx
				if t.Mode == theme.AppearanceBlack {
					edge := style.Of(style.BorderWidth(1), style.BorderColor(style.Palette.TextMuted))
					if active {
						return edge
					}
					return style.Hover(edge)
				}
				if active {
					return style.Background(style.Palette.Accent.Alpha(.10))
				}
				return style.Hover(style.Background(style.Palette.Text.Alpha(.04)))
			}))
			row.Children(func() {
				dotColor := style.Palette.TextMuted.Alpha(0.55)
				if idx == 0 {
					dotColor = style.Palette.Success
				}

				ui.Box().Style(style.Width(6), style.Height(6), style.NoShrink(true), style.Radius(3), style.Background(dotColor)).AccessHidden(true)

				ui.Text(title).Style(style.Grow(1), style.MinWidth(0), paintutil.BodySize(theme.TokensOf()), style.SingleLine(true))

				button.IconButton(func() string { return floatingPanelCopy(locale, "RenameAction") + ": " + title() }, icons.Pencil(), button.Style{
					Variant: button.Quiet,
					Size:    button.Small,
				}).Style(style.Width(26), style.Height(26)).OnClick(func() {
					openSession(idx)
				})
			})
		}
	})

	source := func() floatingpanel.Source { return *d.Sessions[d.ActiveSession.Get()].source.Get() }
	galleryWithReducedOverlay(d.ReduceMotion, func() {
		ui.DynamicOn(func() uint16 {
			return (uint16(floatingPanelPlacement(d.Placement.Get())) << 8) | uint16(floatingPanelBackdrop(d.Backdrop.Get()))
		}, func(packed uint16) {
			floatingpanel.TextPanel(&d.RenameState, source, floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:     prop.Str(floatingPanelCopy(locale, "RenameTitle")),
					Subtitle:  prop.Str("Atlas Workspace"),
					Icon:      icons.Pencil(),
					Width:     380,
					Placement: floatingpanel.Placement(packed >> 8),
					Backdrop:  floatingpanel.BackdropStyle(packed & 0xff),
					OnClose:   d.stopSuggestion,
				},
				Label:       prop.Str(floatingPanelCopy(locale, "RenameFieldLabel")),
				Placeholder: prop.Str(floatingPanelCopy(locale, "RenamePlaceholder")),
				SubmitLabel: prop.Str(floatingPanelCopy(locale, "SaveButton")),
				Busy:        d.AIBusy.Get,
				BusyText:    prop.Str(floatingPanelCopy(locale, "AIBusyText")),
				Actions: func() {
					prefix := d.ProjectPrefix

					button.Button(floatingPanelCopy(locale, "InsertPrefix")+" "+prefix, button.Options{
						Style: button.Style{
							Variant: button.Neutral,
							Size:    button.Small,
						},
						Icon: func() *ui.SVG { return icons.Must("tag") },
					}).Disabled(func() bool { return d.AIBusy.Get() || strings.HasPrefix(d.RenameState.Draft(), prefix) }).OnClick(func() {
						draft := d.RenameState.Draft()
						if !strings.HasPrefix(draft, prefix) {
							d.RenameState.ReplaceDraft(source().ID, prefix+draft)
						}
					})

					button.LoadingButton(floatingPanelCopy(locale, "AIRename"), button.Options{
						Style: button.Style{
							Variant: button.Neutral,
							Size:    button.Small,
							Busy:    d.AIBusy.Get,
						},
						Icon: func() *ui.SVG { return icons.Must("sparkles") },
					}).KeepFocus().OnClick(d.suggest)
					ui.Show(func() bool { return d.RenameState.Draft() != source().Value && !d.AIBusy.Get() }, func() {
						button.Button(floatingPanelCopy(locale, "ResetOriginal"), button.Options{
							Style: button.Style{
								Variant: button.Quiet,
								Size:    button.Small,
							},
							Icon: func() *ui.SVG { return icons.Must("rotate-ccw") },
						}).OnClick(func() {
							src := source()
							d.RenameState.ReplaceDraft(src.ID, src.Value)
						})
					})
				},
				OnConfirm: func(ch floatingpanel.Change) error {
					active := &d.Sessions[d.ActiveSession.Peek()]
					if ch.ID != active.ID || ch.Revision != active.Revision {
						return errors.New(galleryText(locale, "editableTextChanged"))
					}
					trimmed := strings.TrimSpace(ch.Value)
					if trimmed == "" {
						return errors.New(floatingPanelCopy(locale, "ErrorRequired"))
					}
					if utf8.RuneCountInString(ch.Value) > 120 {
						return errors.New(floatingPanelCopy(locale, "ErrorTooLong"))
					}
					active.Title = ch.Value
					active.Revision++
					active.publish()
					return nil
				},
			})
		})
	})
}

func renderFloatingNote(d *floatingPanelDemo, preview bool) {
	c := ui.Current()
	locale := c.Locale()

	ui.Column().Style(style.Width(style.Fill), style.MaxWidth(420), style.MinWidth(0), style.Gap(10)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
			floatingpanel.Trigger(&d.NoteState, floatingPanelCopy(locale, "AddNote"), floatingpanel.TriggerOptions{
				Style: button.Style{
					Variant: button.Neutral,
					Size:    button.Medium,
				},
				Icon: icons.Plus(),
				OnOpen: func() {
					d.NoteState.OpenDraft(d.NoteState.Anchor(), *d.NoteSource.Peek())
				},
			})

			ui.Text(func() string {
				return fmt.Sprintf("%d %s", len(d.Notes.Get()), floatingPanelCopy(locale, "NoteCountUnit"))
			}).
				Style(cardCaption(), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
		})

		// Notes are prepended. Index from the oldest note so existing rows retain their keys.
		ui.For(func() []int {
			n := len(d.Notes.Get())
			limit := n
			if preview {
				limit = min(limit, 1)
			}
			ids := make([]int, limit)
			for i := range ids {
				ids[i] = n - 1 - i
			}
			return ids
		}, intKey, func(id int) {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(8, 10), style.Gap(8), style.Align(style.Start), style.Radius(8), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
				ui.Box().Style(style.Width(6), style.Height(6), style.NoShrink(true), style.Margin(6, 0, 0, 0), style.Radius(3), style.Background(style.Palette.Accent.Alpha(0.7))).AccessHidden(true)

				ui.Text(func() string {
					notes := d.Notes.Get()
					return notes[len(notes)-1-id]
				}).Style(style.Grow(1), style.MinWidth(0), paintutil.BodySize(theme.TokensOf()), style.LineHeight(1.45))
			})
		})
	})

	galleryWithReducedOverlay(d.ReduceMotion, func() {
		ui.DynamicOn(func() uint16 {
			return (uint16(floatingPanelPlacement(d.Placement.Get())) << 8) | uint16(floatingPanelBackdrop(d.Backdrop.Get()))
		}, func(packed uint16) {
			floatingpanel.TextPanel(&d.NoteState, func() floatingpanel.Source { return *d.NoteSource.Get() }, floatingpanel.TextPanelOptions{
				PanelOptions: floatingpanel.PanelOptions{
					Title:     prop.Str(floatingPanelCopy(locale, "AddNote")),
					Subtitle:  prop.Str(floatingPanelCopy(locale, "NoteSubtitle")),
					Width:     360,
					Placement: floatingpanel.Placement(packed >> 8),
					Backdrop:  floatingpanel.BackdropStyle(packed & 0xff),
				},
				Label:            prop.Str(floatingPanelCopy(locale, "NoteFieldLabel")),
				Placeholder:      prop.Str(floatingPanelCopy(locale, "NotePlaceholder")),
				Multiline:        true,
				MinLines:         3,
				MaxLines:         6,
				SubmitLabel:      prop.Str(floatingPanelCopy(locale, "SubmitNote")),
				ConfirmUnchanged: true,
				Actions: func() {
					button.Button(floatingPanelCopy(locale, "InsertChecklist"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
						Icon:  func() *ui.SVG { return icons.Must("list-todo") },
					}).OnClick(func() {
						cur := d.NoteState.Draft()
						if cur != "" && !strings.HasSuffix(cur, "\n") {
							cur += "\n"
						}
						d.NoteState.ReplaceDraft(d.NoteSource.Peek().ID, cur+"- [ ] ")
					})
				},
				OnConfirm: func(ch floatingpanel.Change) error {
					trimmed := strings.TrimSpace(ch.Value)
					if trimmed == "" {
						return errors.New(floatingPanelCopy(locale, "NoteRequired"))
					}
					d.Notes.Set(append([]string{trimmed}, d.Notes.Peek()...))
					src := *d.NoteSource.Peek()
					src.Revision++
					src.Value = ""
					d.NoteSource.Set(new(src))
					return nil
				},
			})
		})
	})
}

func renderFloatingForm(d *floatingPanelDemo, preview bool) {
	c := ui.Current()
	locale := c.Locale()
	var nameField ui.Element
	openForm := func() {
		d.DraftName.Set(d.ProjectName.Peek())
		d.DraftTag.Set(d.ProjectTag.Peek())
		d.DraftSummary.Set(d.ProjectSummary.Peek())
		d.FormError.Set("")
		d.FormState.Open(d.FormState.Anchor())
	}

	ui.Column().Style(style.Width(style.Fill), style.MaxWidth(400), style.MinWidth(0), style.Padding(12, 14), style.Gap(8), theme.Style(func(t *theme.Tokens) style.Attr { return style.Radius(t.Radius.Panel) }), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(3)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(8), style.MinWidth(0)).Children(func() {
					ui.Text(d.ProjectName).Style(paintutil.BodySize(theme.TokensOf()), style.FontWeight(600), style.SingleLine(true), style.MinWidth(0))

					ui.Show(textDiffers(d.ProjectTag, ""), func() {
						floatingPanelBadge(style.Palette.Accent.Alpha(0.12)).Children(func() {
							ui.Text(d.ProjectTag).Style(style.FontSize(11), style.FontWeight(500), theme.Style(func(t *theme.Tokens) style.Attr {
								if t.Mode == theme.AppearanceBlack {
									return style.TextColor(style.Palette.TextMuted)
								}
								return style.TextColor(style.Palette.Accent)
							}), style.SingleLine(true))
						})
					})
				})
				if !preview {
					ui.Text(d.ProjectSummary).Style(cardCaption(), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.45))
				}
			})

			floatingpanel.Trigger(&d.FormState, floatingPanelCopy(locale, "EditProject"), floatingpanel.TriggerOptions{
				Style: button.Style{
					Variant: button.Neutral,
					Size:    button.Small,
				},
				Icon:   icons.Pencil(),
				OnOpen: openForm,
			})
		})
	})

	applyForm := func() {
		if strings.TrimSpace(d.DraftName.Peek()) == "" {
			d.FormError.Set(floatingPanelCopy(locale, "ProjectNameRequired"))
			nameField.Focus()
			return
		}
		d.ProjectName.Set(strings.TrimSpace(d.DraftName.Peek()))
		d.ProjectTag.Set(strings.TrimSpace(d.DraftTag.Peek()))
		d.ProjectSummary.Set(strings.TrimSpace(d.DraftSummary.Peek()))
		d.FormError.Set("")
		d.FormState.Close()
	}

	galleryWithReducedOverlay(d.ReduceMotion, func() {
		ui.DynamicOn(func() uint16 {
			return (uint16(floatingPanelPlacement(d.Placement.Get())) << 8) | uint16(floatingPanelBackdrop(d.Backdrop.Get()))
		}, func(packed uint16) {
			floatingpanel.Panel(&d.FormState, floatingpanel.PanelOptions{
				Title:           prop.Str(floatingPanelCopy(locale, "FormTitle")),
				Subtitle:        prop.Str(floatingPanelCopy(locale, "FormSubtitle")),
				Icon:            icons.Must("sliders-horizontal"),
				Width:           380,
				Placement:       floatingpanel.Placement(packed >> 8),
				Backdrop:        floatingpanel.BackdropStyle(packed & 0xff),
				ShowCloseButton: true,
				Configure:       d.configureForm,
			}, func() {
				renderCompactField("field-name", floatingPanelCopy(locale, "ProjectNameLabel"), floatingPanelCopy(locale, "ProjectNamePlaceholder"), d.DraftName, d.FormError, false, func() {
					d.FormError.Set("")
				}, applyForm).Ref(&nameField).AutoFocus()
				renderCompactField("field-prefix", floatingPanelCopy(locale, "ProjectPrefixLabel"), "atlas-", d.DraftTag, nil, false, nil, applyForm)
				renderCompactField("field-summary", floatingPanelCopy(locale, "ProjectSummaryLabel"), floatingPanelCopy(locale, "ProjectSummaryPlaceholder"), d.DraftSummary, nil, true, nil, applyForm)
			}, func() {
				button.Button(floatingPanelCopy(locale, "CancelButton"), button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() { d.FormState.Close() })

				button.Button(floatingPanelCopy(locale, "ApplyButton"), button.Options{
					Style: button.Style{Variant: button.Primary, Size: button.Small},
				}).OnClick(applyForm)
			})
		})
	})
}

func renderCompactField(key, label, placeholder string, value, validationMessage *ui.Signal[string], multiline bool, onChange, onSubmit func()) ui.Element {
	c := ui.Current()
	var inp ui.Element
	ui.Column().Key(key).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(5)).Children(func() {
		ui.Text(label).Style(cardCaption(), style.FontWeight(500), style.TextColor(style.Palette.TextMuted))
		var preedit *overlay.PreeditTracker
		handle := func(k ui.TextKey) bool {
			if (k.Key == ui.KeyEscape || k.Key == ui.KeyEnter) && preedit.Composing(k) {
				return true
			}
			if k.Key == ui.KeyEnter && onSubmit != nil && ((!multiline && k.Mods == 0) || (multiline && (k.Mods == ui.Ctrl || k.Mods == ui.Super))) {
				value.Set(k.Text())
				onSubmit()
				return true
			}
			return false
		}
		if multiline {
			field := ui.TextAreaBase(value).Lines(2, 3).Placeholder(placeholder).OnTextKey(handle)
			preedit = overlay.TrackPreedit(field, nil)
			inp = field.Style(style.LineHeight(1.45))
		} else {
			field := ui.TextInputBase(value).Placeholder(placeholder).OnTextKey(handle)
			preedit = overlay.TrackPreedit(field, nil)
			inp = field.Style(style.MinHeight(36))
		}
		invalid := func() bool { return validationMessage != nil && validationMessage.Get() != "" }
		inp.Label(label).FocusRing(false).Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(7, 11), style.Radius(8), style.BorderWidth(1), theme.Style(func(t *theme.Tokens) style.Attr {
			edge := style.Palette.Border
			switch {
			case invalid():
				edge = style.Palette.Danger
			case inp.Focused():
				edge = style.Palette.Focus
			case t.Mode != theme.AppearanceBlack && c.Theme().FocusRingWidth < 3 && !c.Preferences().HighContrast:
				edge = edge.Alpha(.85)
			}
			return style.Of(style.FontSize(t.Typography.Body), style.Background(t.Surface.Inset), style.BorderColor(edge))
		}))
		if validationMessage != nil {
			inp.Invalid(invalid).Description(validationMessage)
			ui.Show(invalid, func() {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(5)).Children(func() {
					ui.Icon(icons.AlertCircle()).Style(style.Width(13), style.Height(13), style.NoShrink(true), style.TextColor(style.Palette.Danger)).AccessHidden(true)
					ui.Text(validationMessage).Style(style.Grow(1), style.MinWidth(0), cardCaption(), style.TextColor(style.Palette.Danger), style.LineHeight(1.4)).Role(ui.RoleAlert)
				})
			})
		}
		inp.OnKey(func(k ui.KeyEvent) bool { return (k.Key == ui.KeyEnter || k.Key == ui.KeyEscape) && preedit.Marked() })
		if onChange != nil {
			inp.OnChange(onChange)
		}
	})
	return inp
}

func floatingPanelSettings(d *floatingPanelDemo) {
	c := ui.Current()
	locale := c.Locale()
	ui.Row().Style(style.Wrap(true), style.Gap(12), style.Align(style.End)).Children(func() {
		ui.Column().Style(style.Gap(5), style.MinWidth(0)).Children(func() {
			ui.Text(floatingPanelCopy(locale, "PlacementLabel")).Style(cardCaption(), style.TextColor(style.Palette.TextMuted))
			segmented.Segmented(d.Placement, []segmented.SegmentOption{
				{ID: "auto", Label: floatingPanelCopy(locale, "PlacementAuto")},
				{ID: "right", Label: floatingPanelCopy(locale, "PlacementRight")},
				{ID: "above", Label: floatingPanelCopy(locale, "PlacementAbove")},
			}, segmented.Options{Label: prop.Str(floatingPanelCopy(locale, "PlacementLabel")), Size: button.Small})
		})
		ui.Column().Style(style.Gap(5), style.MinWidth(0)).Children(func() {
			ui.Text(floatingPanelCopy(locale, "BackdropLabel")).Style(cardCaption(), style.TextColor(style.Palette.TextMuted))
			segmented.Segmented(d.Backdrop, []segmented.SegmentOption{
				{ID: "scrim", Label: floatingPanelCopy(locale, "BackdropScrim")},
				{ID: "none", Label: floatingPanelCopy(locale, "BackdropNone")},
				{ID: "blur", Label: floatingPanelCopy(locale, "BackdropBlur")},
			}, segmented.Options{Label: prop.Str(floatingPanelCopy(locale, "BackdropLabel")), Size: button.Small})
		})
		checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: prop.Str(floatingPanelCopy(locale, "ReduceMotion"))})
	})
}

func floatingPanelCode(index int, locale string, d *floatingPanelDemo) string {
	key := floatingPanelCodeKey{
		Variant:      index,
		Locale:       locale,
		Placement:    d.Placement.Get(),
		Backdrop:     d.Backdrop.Get(),
		ReduceMotion: d.ReduceMotion.Get(),
	}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		placement := map[string]string{
			"auto": "PlacementAuto", "right": "PlacementEnd", "above": "PlacementAbove",
		}[key.Placement]
		backdrop := map[string]string{
			"blur": "BackdropBlur", "scrim": "BackdropScrim", "none": "BackdropNone",
		}[key.Backdrop]
		wrapReduced := func(call string) string {
			if !key.ReduceMotion {
				return call
			}
			return "theme.WithReducedMotion(ui.NewSignal(true), func() {\n    " + strings.ReplaceAll(call, "\n", "\n    ") + "\n})"
		}
		switch index {
		case 0:
			panelCall := fmt.Sprintf(`floatingpanel.TextPanel(&model.Rename, model.Source.Get, floatingpanel.TextPanelOptions{
    PanelOptions: floatingpanel.PanelOptions{
        Title: prop.Str("Rename session"), Subtitle: prop.Str("Atlas Workspace"),
        Placement: floatingpanel.%s, Backdrop: floatingpanel.%s,
    },
    Actions: func() {
        button.Button("+ atlas-", smallNeutral).OnClick(func() {
            model.Rename.ReplaceDraft(model.Source.Peek().ID, "atlas-"+model.Rename.Draft())
        })
        button.LoadingButton("AI rename", aiStyle).KeepFocus().OnClick(func() {
            tok := model.Rename.DraftToken()
            go model.SuggestTitle(func(title string) {
                win.Update(func() {
                    if model.Rename.ReplaceDraftForToken(tok, title) {
                        model.Rename.SelectDraft()
                    }
                })
            })
        })
    },
    // ConfirmRename checks the current ID and revision, then adopts the change or returns an error.
    OnConfirm: model.ConfirmRename,
})`, placement, backdrop)
			return fmt.Sprintf(`// Keep model.Source as a *ui.Signal[floatingpanel.Source] and advance Revision on edits.
row.Anchor.Bind(ui.Row().Focusable()).Children(func() {
    ui.Text(func() string { return model.Source.Get().Value })
    button.IconButton("Rename", icons.Pencil(), smallQuiet).OnClick(func() {
        model.Rename.OpenDraft(&row.Anchor, model.Source.Peek())
    })
})
%s`, wrapReduced(panelCall))
		case 1:
			panelCall := fmt.Sprintf(`floatingpanel.TextPanel(&model.Note, model.Source.Get, floatingpanel.TextPanelOptions{
    PanelOptions: floatingpanel.PanelOptions{
        Title: prop.Str("Add note"), Placement: floatingpanel.%s,
        Backdrop: floatingpanel.%s,
    },
    Multiline: true, MinLines: 3, MaxLines: 6,
    ConfirmUnchanged: true, // route blank submission through OnConfirm validation
    Actions: func() {
        button.Button("Add checklist item", smallNeutral).OnClick(func() {
            draft := model.Note.Draft()
            if draft != "" && !strings.HasSuffix(draft, "\n") {
                draft += "\n"
            }
            model.Note.ReplaceDraft(model.Source.Peek().ID, draft+"- [ ] ")
        })
    },
    OnConfirm: model.AppendNote,
})`, placement, backdrop)
			return fmt.Sprintf(`// Keep the current note source in model.Source, a *ui.Signal[floatingpanel.Source].
// Press Cmd+Enter or Ctrl+Enter to submit the multiline draft.
floatingpanel.Trigger(&model.Note, "Add note", floatingpanel.TriggerOptions{
    OnOpen: func() { model.Note.OpenDraft(model.Note.Anchor(), model.Source.Peek()) },
})
%s`, wrapReduced(panelCall))
		default:
			panelCall := fmt.Sprintf(`floatingpanel.Panel(&model.Form, floatingpanel.PanelOptions{
    Title: prop.Str("Edit project"), ShowCloseButton: true,
    Placement: floatingpanel.%s, Backdrop: floatingpanel.%s,
}, func() {
    ui.TextInputBase(model.DraftName).Label("Project name").AutoFocus()
    ui.TextInputBase(model.DraftPrefix).Label("Session prefix")
    ui.TextAreaBase(model.DraftSummary).Lines(2, 3).Label("Summary")
}, func() {
    button.Button("Cancel", quietSmall).OnClick(model.Form.Close)
    button.Button("Apply", primarySmall).OnClick(model.Apply)
})`, placement, backdrop)
			return fmt.Sprintf(`// Composable floating panel opened via Trigger for compact multi-field editing.
floatingpanel.Trigger(&model.Form, "Edit project", floatingpanel.TriggerOptions{
    OnOpen: func() {
        model.ResetDraft()
        model.Form.Open(model.Form.Anchor())
    },
})
%s`, wrapReduced(panelCall))
		}
	})
}

func (s *State) floatingPanelSections(index int) documentDetail {
	d := &s.FloatingPanels.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.FloatingPanels.Modules[index]
	}

	locale := s.locale
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: floatingPanelCopy(s.locale, fmt.Sprintf("Title%d", index)),
			Preview: func(_ float32) {
				renderFloatingPanel(index, d, false)
			},
			Settings: func() {
				floatingPanelSettings(d)
			},
		}},
		BuildCode: func() string { return floatingPanelCode(index, locale, d) },
	}
}

func floatingPanelCatalogEntry(index int) CatalogEntry {
	name := floatingPanelCopy("zh-Hans", fmt.Sprintf("Title%d", index))
	return CatalogEntry{
		Index:            766 + index,
		ID:               floatingPanelIDs[index],
		Name:             name,
		ShortName:        name,
		Purpose:          floatingPanelCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)),
		NavigationGroup:  "基础控件",
		NavigationModule: "浮动面板",
		Category:         "布局与容器",
		Topic:            "floating-panel", Guide: "floating-panel",
		sourceFile:  "floating_panel.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.floatingPanelSections(index) },
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.floatingPanelSections(index), size.ContentWidth)
		},
	}
}
