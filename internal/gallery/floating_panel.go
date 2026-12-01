package gallery

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	Handle     ui.Handle
}

type floatingPanelDemo struct {
	initialized  bool
	localeInit   string
	Placement    string
	Backdrop     string
	ReduceMotion bool

	// Variant 0: Session rename with prefix + AI context helper actions.
	RenameState   floatingpanel.State
	ProjectPrefix string
	Sessions      [3]fpSessionItem
	ActiveSession int
	AIBusy        bool
	AIDue         time.Time
	AITargetIdx   int
	AIToken       floatingpanel.DraftToken

	// Variant 1: Quick note multiline panel.
	NoteState  floatingpanel.State
	NoteSource floatingpanel.Source
	Notes      []string

	// Variant 2: Composable multi-field project edit panel.
	FormState      floatingpanel.State
	ProjectName    string
	ProjectTag     string
	ProjectSummary string
	DraftName      string
	DraftTag       string
	DraftSummary   string
	FormError      string
	nameField      ui.Handle

	code exampleCodeCache[floatingPanelCodeKey]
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
		base := floatingPanelDemo{
			Placement: defPlacement,
			Backdrop:  "scrim",
		}
		f.Forms[i] = base
		f.Modules[i] = base
		f.Previews[i] = base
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

		d.NoteSource = floatingpanel.Source{ID: "workspace/quick-note", Revision: 1, Value: ""}
		d.Notes = []string{
			floatingPanelCopy(locale, "NoteSeed0"),
			floatingPanelCopy(locale, "NoteSeed1"),
		}

		d.ProjectName = "Atlas Workspace"
		d.ProjectTag = "atlas-"
		d.ProjectSummary = floatingPanelCopy(locale, "ProjectSeedSummary")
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
	}

	oldNote0 := floatingPanelCopy(old, "NoteSeed0")
	oldNote1 := floatingPanelCopy(old, "NoteSeed1")
	newNote0 := floatingPanelCopy(locale, "NoteSeed0")
	newNote1 := floatingPanelCopy(locale, "NoteSeed1")
	for i := range d.Notes {
		switch d.Notes[i] {
		case oldNote0:
			d.Notes[i] = newNote0
		case oldNote1:
			d.Notes[i] = newNote1
		}
	}

	oldSummary := floatingPanelCopy(old, "ProjectSeedSummary")
	newSummary := floatingPanelCopy(locale, "ProjectSeedSummary")
	if d.ProjectSummary == oldSummary {
		d.ProjectSummary = newSummary
	}
	if d.DraftSummary == oldSummary {
		d.DraftSummary = newSummary
	}
	d.localeInit = locale
}

func floatingPanelPlacement(value string) floatingpanel.Placement {
	switch value {
	case "right":
		return floatingpanel.PlacementRight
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

func renderFloatingPanel(c *ui.Context, index int, d *floatingPanelDemo, preview bool) {
	locale := c.Locale()
	d.ensure(locale)

	switch index {
	case 0:
		renderFloatingRename(c, d, preview)
	case 1:
		renderFloatingNote(c, d, preview)
	case 2:
		renderFloatingForm(c, d, preview)
	}
}

func floatingPanelBadge(c *ui.Context, fill ui.Color) ui.Element {
	badge := ui.Row(c).Padding(2, 6).Radius(6)
	if theme.ModeOf(c.Theme()) == theme.AppearanceBlack {
		return badge.Border(1, c.Theme().Border)
	}
	return badge.Background(fill)
}

func renderFloatingRename(c *ui.Context, d *floatingPanelDemo, preview bool) {
	locale := c.Locale()
	t := c.Theme()
	now := c.Now()
	if d.AIBusy {
		if !d.RenameState.IsOpen() {
			d.AIBusy = false
			d.AIDue = time.Time{}
			d.AIToken = floatingpanel.DraftToken{}
		} else if now.Before(d.AIDue) {
			c.After(d.AIDue.Sub(now))
		} else {
			d.AIBusy = false
			d.AIDue = time.Time{}
			tok := d.AIToken
			d.AIToken = floatingpanel.DraftToken{}
			if d.AITargetIdx >= 0 && d.AITargetIdx < len(d.Sessions) {
				sess := &d.Sessions[d.AITargetIdx]
				if len(sess.Suggestion) > 0 {
					next := sess.Suggestion[sess.SuggestIdx%len(sess.Suggestion)]
					sess.SuggestIdx++
					if d.RenameState.ReplaceDraftForToken(tok, next) {
						d.RenameState.SelectDraft()
					}
				}
			}
		}
	}

	count := len(d.Sessions)
	if preview {
		count = 2
	}

	openSession := func(idx int) {
		d.ActiveSession = idx
		d.AIBusy = false
		d.AIDue = time.Time{}
		d.AIToken = floatingpanel.DraftToken{}
		s := &d.Sessions[idx]
		d.RenameState.OpenDraft(&s.Handle, floatingpanel.Source{
			ID:       s.ID,
			Revision: s.Revision,
			Value:    s.Title,
		})
	}

	maxW := float32(336)
	if preview {
		maxW = 300
	}

	ui.Column(c).FillWidth().MaxWidth(maxW).MinWidth(0).
		Padding(10).Gap(6).Radius(theme.TokensOf(c).Radius.Panel).
		Background(t.Surface).Border(1, t.Border).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Padding(0, 4, 4, 4).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(6).MinWidth(0).Children(func() {
				ui.Icon(c, icons.Must("folder")).Size(14, 14).TextColor(t.TextMuted).AccessHidden(true)
				ui.Text(c, "Atlas Workspace").FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).SingleLine().MinWidth(0)
			})
			floatingPanelBadge(c, t.Text.Alpha(0.06)).Children(func() {
				ui.Text(c, d.ProjectPrefix).FontSize(11).TextColor(t.TextMuted).SingleLine()
			})
		})

		for i := range count {
			idx := i
			item := &d.Sessions[idx]
			c.Key(item.ID)
			isActive := d.RenameState.IsOpen() && d.ActiveSession == idx
			row := ui.Row(c).FillWidth().MinWidth(0).Height(34).Padding(0, 4, 0, 8).Gap(6).
				AlignItems(ui.Center).Radius(8).Focusable().
				Label(item.Title).
				Bind(&item.Handle).
				OnShortcut(0, ui.KeyF2, func() { openSession(idx) })
			if theme.ModeOf(t) == theme.AppearanceBlack {
				if isActive || row.Hovered() {
					row.Border(1, t.TextMuted)
				}
			} else if isActive {
				row.Background(t.Accent.Alpha(0.10))
			} else if row.Hovered() {
				row.Background(t.Text.Alpha(0.04))
			}
			row.Children(func() {
				dotColor := t.TextMuted.Alpha(0.55)
				if idx == 0 {
					dotColor = t.Success
				}
				ui.Box(c).Size(6, 6).Shrink(0).Radius(3).Background(dotColor).AccessHidden(true)
				ui.Text(c, item.Title).Grow(1).MinWidth(0).FontSize(theme.TokensOf(c).Typography.Body).SingleLine()
				c.Key("rename-btn")
				button.IconButton(c, floatingPanelCopy(locale, "RenameAction")+": "+item.Title, icons.Pencil(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					ReduceMotion: d.ReduceMotion,
				}).Size(26, 26).OnClick(func() {
					openSession(idx)
				})
			})
		}
	})

	active := &d.Sessions[d.ActiveSession]
	src := floatingpanel.Source{
		ID:       active.ID,
		Revision: active.Revision,
		Value:    active.Title,
	}

	c.Key("rename-floating-panel")
	floatingpanel.TextPanel(c, &d.RenameState, src, floatingpanel.TextPanelOptions{
		PanelOptions: floatingpanel.PanelOptions{
			Title:        floatingPanelCopy(locale, "RenameTitle"),
			Subtitle:     "Atlas Workspace",
			Icon:         icons.Pencil(),
			Width:        380,
			Placement:    floatingPanelPlacement(d.Placement),
			Backdrop:     floatingPanelBackdrop(d.Backdrop),
			ReduceMotion: d.ReduceMotion,

			OnClose: func() {
				d.AIBusy = false
				d.AIDue = time.Time{}
				d.AIToken = floatingpanel.DraftToken{}
			},
		},
		Label:       floatingPanelCopy(locale, "RenameFieldLabel"),
		Placeholder: floatingPanelCopy(locale, "RenamePlaceholder"),
		SubmitLabel: floatingPanelCopy(locale, "SaveButton"),
		Busy:        d.AIBusy,
		BusyText:    floatingPanelCopy(locale, "AIBusyText"),
		Actions: func() {
			prefix := d.ProjectPrefix
			hasPrefix := strings.HasPrefix(d.RenameState.Draft(), prefix)
			c.Key("helper-prefix")
			button.Button(c, floatingPanelCopy(locale, "InsertPrefix")+" "+prefix, button.Options{
				Style: button.Style{
					Variant:      button.Neutral,
					Size:         button.Small,
					Disabled:     d.AIBusy || hasPrefix,
					ReduceMotion: d.ReduceMotion,
				},
				Icon: icons.Must("tag"),
			}).OnClick(func() {
				draft := d.RenameState.Draft()
				if !strings.HasPrefix(draft, prefix) {
					d.RenameState.ReplaceDraft(src.ID, prefix+draft)
				}
			})

			c.Key("helper-ai")
			button.LoadingButton(c, floatingPanelCopy(locale, "AIRename"), button.Options{
				Style: button.Style{
					Variant:      button.Neutral,
					Size:         button.Small,
					Busy:         d.AIBusy,
					ReduceMotion: d.ReduceMotion,
				},
				Icon: icons.Must("sparkles"),
			}).OnClick(func() {
				if d.AIBusy {
					return
				}
				d.AIBusy = true
				d.AIDue = c.Now().Add(550 * time.Millisecond)
				d.AITargetIdx = d.ActiveSession
				d.AIToken = d.RenameState.DraftToken()
			})

			if d.RenameState.Draft() != src.Value && !d.AIBusy {
				c.Key("helper-reset")
				button.Button(c, floatingPanelCopy(locale, "ResetOriginal"), button.Options{
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Small,
						ReduceMotion: d.ReduceMotion,
					},
					Icon: icons.Must("rotate-ccw"),
				}).OnClick(func() {
					d.RenameState.ReplaceDraft(src.ID, src.Value)
				})
			}
		},
		OnConfirm: func(ch floatingpanel.Change) error {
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
			return nil
		},
	})
}

func renderFloatingNote(c *ui.Context, d *floatingPanelDemo, preview bool) {
	locale := c.Locale()
	t := c.Theme()

	ui.Column(c).FillWidth().MaxWidth(420).MinWidth(0).Gap(10).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			c.Key("note-trigger")
			floatingpanel.Trigger(c, &d.NoteState, floatingPanelCopy(locale, "AddNote"), floatingpanel.TriggerOptions{
				Style: button.Style{
					Variant:      button.Neutral,
					Size:         button.Medium,
					ReduceMotion: d.ReduceMotion,
				},
				Icon: icons.Plus(),
				OnOpen: func() {
					d.NoteState.OpenDraft(d.NoteState.Anchor(), d.NoteSource)
				},
			})
			ui.Text(c, fmt.Sprintf("%d %s", len(d.Notes), floatingPanelCopy(locale, "NoteCountUnit"))).
				FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted).SingleLine()
		})

		limit := len(d.Notes)
		if preview && limit > 1 {
			limit = 1
		}
		for i := range limit {
			c.Key(i)
			ui.Row(c).FillWidth().MinWidth(0).Padding(8, 10).Gap(8).AlignItems(ui.Start).
				Radius(8).Background(t.Surface).Border(1, t.Border).Children(func() {
				ui.Box(c).Size(6, 6).Shrink(0).Margin(6, 0, 0, 0).Radius(3).Background(t.Accent.Alpha(0.7)).AccessHidden(true)
				ui.Text(c, d.Notes[i]).Grow(1).MinWidth(0).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.45)
			})
		}
	})

	c.Key("note-floating-panel")
	floatingpanel.TextPanel(c, &d.NoteState, d.NoteSource, floatingpanel.TextPanelOptions{
		PanelOptions: floatingpanel.PanelOptions{
			Title:        floatingPanelCopy(locale, "AddNote"),
			Subtitle:     floatingPanelCopy(locale, "NoteSubtitle"),
			Width:        360,
			Placement:    floatingPanelPlacement(d.Placement),
			Backdrop:     floatingPanelBackdrop(d.Backdrop),
			ReduceMotion: d.ReduceMotion,
		},
		Label:            floatingPanelCopy(locale, "NoteFieldLabel"),
		Placeholder:      floatingPanelCopy(locale, "NotePlaceholder"),
		Multiline:        true,
		MinLines:         3,
		MaxLines:         6,
		SubmitLabel:      floatingPanelCopy(locale, "SubmitNote"),
		ConfirmUnchanged: true,
		Actions: func() {
			c.Key("note-checklist")
			button.Button(c, floatingPanelCopy(locale, "InsertChecklist"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: d.ReduceMotion},
				Icon:  icons.Must("list-todo"),
			}).OnClick(func() {
				cur := d.NoteState.Draft()
				if cur != "" && !strings.HasSuffix(cur, "\n") {
					cur += "\n"
				}
				d.NoteState.ReplaceDraft(d.NoteSource.ID, cur+"- [ ] ")
			})
		},
		OnConfirm: func(ch floatingpanel.Change) error {
			trimmed := strings.TrimSpace(ch.Value)
			if trimmed == "" {
				return errors.New(floatingPanelCopy(locale, "NoteRequired"))
			}
			d.Notes = append([]string{trimmed}, d.Notes...)
			d.NoteSource.Revision++
			d.NoteSource.Value = ""
			return nil
		},
	})
}

func renderFloatingForm(c *ui.Context, d *floatingPanelDemo, preview bool) {
	locale := c.Locale()
	t := c.Theme()

	openForm := func() {
		d.DraftName = d.ProjectName
		d.DraftTag = d.ProjectTag
		d.DraftSummary = d.ProjectSummary
		d.FormError = ""
		d.FormState.Open(d.FormState.Anchor())
	}

	ui.Column(c).FillWidth().MaxWidth(400).MinWidth(0).
		Padding(12, 14).Gap(8).Radius(theme.TokensOf(c).Radius.Panel).
		Background(t.Surface).Border(1, t.Border).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(8).MinWidth(0).Children(func() {
					ui.Text(c, d.ProjectName).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600).SingleLine().MinWidth(0)
					if d.ProjectTag != "" {
						floatingPanelBadge(c, t.Accent.Alpha(0.12)).Children(func() {
							ink := t.Accent
							if theme.ModeOf(t) == theme.AppearanceBlack {
								ink = t.TextMuted
							}
							ui.Text(c, d.ProjectTag).FontSize(11).FontWeight(500).TextColor(ink).SingleLine()
						})
					}
				})
				if !preview {
					ui.Text(c, d.ProjectSummary).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.TextMuted).LineHeight(1.45)
				}
			})
			c.Key("form-trigger")
			floatingpanel.Trigger(c, &d.FormState, floatingPanelCopy(locale, "EditProject"), floatingpanel.TriggerOptions{
				Style: button.Style{
					Variant:      button.Neutral,
					Size:         button.Small,
					ReduceMotion: d.ReduceMotion,
				},
				Icon:   icons.Pencil(),
				OnOpen: openForm,
			})
		})
	})

	applyForm := func() {
		if strings.TrimSpace(d.DraftName) == "" {
			d.FormError = floatingPanelCopy(locale, "ProjectNameRequired")
			d.nameField.Focus(c)
			return
		}
		d.ProjectName = strings.TrimSpace(d.DraftName)
		d.ProjectTag = strings.TrimSpace(d.DraftTag)
		d.ProjectSummary = strings.TrimSpace(d.DraftSummary)
		d.FormError = ""
		d.FormState.Close()
	}

	c.Key("project-floating-panel")
	floatingpanel.Panel(c, &d.FormState, floatingpanel.PanelOptions{
		Title:           floatingPanelCopy(locale, "FormTitle"),
		Subtitle:        floatingPanelCopy(locale, "FormSubtitle"),
		Icon:            icons.Must("sliders-horizontal"),
		Width:           380,
		Placement:       floatingPanelPlacement(d.Placement),
		Backdrop:        floatingPanelBackdrop(d.Backdrop),
		ShowCloseButton: true,
		ReduceMotion:    d.ReduceMotion,
	}, func() {
		renderCompactField(c, "field-name", floatingPanelCopy(locale, "ProjectNameLabel"), floatingPanelCopy(locale, "ProjectNamePlaceholder"), &d.DraftName, d.FormError, false, func() {
			d.FormError = ""
		}, applyForm).Bind(&d.nameField).AutoFocus()
		renderCompactField(c, "field-prefix", floatingPanelCopy(locale, "ProjectPrefixLabel"), "atlas-", &d.DraftTag, "", false, nil, applyForm)
		renderCompactField(c, "field-summary", floatingPanelCopy(locale, "ProjectSummaryLabel"), floatingPanelCopy(locale, "ProjectSummaryPlaceholder"), &d.DraftSummary, "", true, nil, applyForm)
	}, func() {
		c.Key("form-cancel")
		button.Button(c, floatingPanelCopy(locale, "CancelButton"), button.Options{
			Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: d.ReduceMotion},
		}).OnClick(func() { d.FormState.Close() })

		c.Key("form-apply")
		button.Button(c, floatingPanelCopy(locale, "ApplyButton"), button.Options{
			Style: button.Style{Variant: button.Primary, Size: button.Small, ReduceMotion: d.ReduceMotion},
		}).OnClick(applyForm)
	})
}

func renderCompactField(c *ui.Context, key, label, placeholder string, value *string, validationMessage string, multiline bool, onChange, onSubmit func()) ui.Element {
	t := c.Theme()
	c.Key(key)
	var inp ui.Element
	ui.Column(c).FillWidth().MinWidth(0).Gap(5).Children(func() {
		ui.Text(c, label).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).TextColor(t.TextMuted)
		restBorder := t.Border
		highContrast := t.FocusRingWidth >= 3 || c.Preferences().HighContrast
		if theme.ModeOf(t) != theme.AppearanceBlack && !highContrast {
			restBorder = t.Border.Alpha(0.85)
		}
		if multiline {
			inp = ui.TextAreaBase(c, value).Lines(2, 3).
				FillWidth().MinWidth(0).Padding(7, 11).
				FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.45).Label(label).Placeholder(placeholder).
				Radius(8).Background(theme.TokensOf(c).Surface.Inset).Border(1, restBorder).
				FocusRing(false)
		} else {
			inp = ui.TextInputBase(c, value).
				FillWidth().MinWidth(0).MinHeight(36).Padding(7, 11).
				FontSize(theme.TokensOf(c).Typography.Body).Label(label).Placeholder(placeholder).
				Radius(8).Background(theme.TokensOf(c).Surface.Inset).Border(1, restBorder).
				FocusRing(false)
		}
		if validationMessage != "" {
			var message ui.Element
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(5).Children(func() {
				ui.Icon(c, icons.AlertCircle()).Size(13, 13).Shrink(0).TextColor(t.Danger).AccessHidden(true)
				message = ui.Text(c, validationMessage).Grow(1).MinWidth(0).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(t.Danger).LineHeight(1.4).Role(ui.RoleAlert)
			})
			inp.BorderColor(t.Danger).Invalid(true).ErrorMessage(message)
		} else if inp.Focused() {
			inp.BorderColor(t.Focus)
		}
		preedit := overlay.TrackPreedit(inp)
		inp.OnTextKey(func(k ui.TextKey) bool {
			if (k.Key == ui.KeyEscape || k.Key == ui.KeyEnter) && preedit.Composing(k) {
				return true
			}
			submit := k.Key == ui.KeyEnter && onSubmit != nil && ((!multiline && k.Mods == 0) || (multiline && (k.Mods == ui.Ctrl || k.Mods == ui.Super)))
			if submit {
				*value = k.Text()
				onSubmit()
				return true
			}
			return false
		})
		if onChange != nil {
			inp.OnChange(onChange)
		}
	})
	return inp
}

func floatingPanelSettings(c *ui.Context, d *floatingPanelDemo) {
	locale := c.Locale()
	ui.Row(c).Wrap().Gap(12).AlignItems(ui.End).Children(func() {
		ui.Column(c).Gap(5).MinWidth(0).Children(func() {
			ui.Text(c, floatingPanelCopy(locale, "PlacementLabel")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
			segmented.Segmented(c, &d.Placement, []segmented.SegmentOption{
				{ID: "auto", Label: floatingPanelCopy(locale, "PlacementAuto")},
				{ID: "right", Label: floatingPanelCopy(locale, "PlacementRight")},
				{ID: "above", Label: floatingPanelCopy(locale, "PlacementAbove")},
			}, segmented.Options{Label: floatingPanelCopy(locale, "PlacementLabel"), Size: button.Small})
		})
		ui.Column(c).Gap(5).MinWidth(0).Children(func() {
			ui.Text(c, floatingPanelCopy(locale, "BackdropLabel")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
			segmented.Segmented(c, &d.Backdrop, []segmented.SegmentOption{
				{ID: "scrim", Label: floatingPanelCopy(locale, "BackdropScrim")},
				{ID: "none", Label: floatingPanelCopy(locale, "BackdropNone")},
				{ID: "blur", Label: floatingPanelCopy(locale, "BackdropBlur")},
			}, segmented.Options{Label: floatingPanelCopy(locale, "BackdropLabel"), Size: button.Small})
		})
		checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: floatingPanelCopy(locale, "ReduceMotion")})
	})
}

func floatingPanelCode(index int, locale string, d *floatingPanelDemo) string {
	key := floatingPanelCodeKey{
		Variant:      index,
		Locale:       locale,
		Placement:    d.Placement,
		Backdrop:     d.Backdrop,
		ReduceMotion: d.ReduceMotion,
	}
	return d.code.get(key, func() string {
		placement := map[string]string{
			"auto": "PlacementAuto", "right": "PlacementRight", "above": "PlacementAbove",
		}[d.Placement]
		backdrop := map[string]string{
			"blur": "BackdropBlur", "scrim": "BackdropScrim", "none": "BackdropNone",
		}[d.Backdrop]
		switch index {
		case 0:
			return fmt.Sprintf(`// Bind a row handle, open with OpenDraft, and guard async helpers with DraftToken.
ui.Row(c).Bind(&row.Handle).Children(func() {
    ui.Text(c, row.Title)
    button.IconButton(c, "Rename", icons.Pencil(), smallQuiet).OnClick(func() {
        model.Rename.OpenDraft(&row.Handle, model.Source)
    })
})
c.Key("rename-panel")
floatingpanel.TextPanel(c, &model.Rename, model.Source, floatingpanel.TextPanelOptions{
    PanelOptions: floatingpanel.PanelOptions{
        Title: "Rename session", Subtitle: "Atlas Workspace",
        Placement: floatingpanel.%s, Backdrop: floatingpanel.%s,
        ReduceMotion: %v,
    },
    Actions: func() {
        button.Button(c, "+ atlas-", smallNeutral).OnClick(func() {
            model.Rename.ReplaceDraft(model.Source.ID, "atlas-"+model.Rename.Draft())
        })
        button.LoadingButton(c, "AI rename", aiStyle).OnClick(func() {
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
})`, placement, backdrop, d.ReduceMotion)
		case 1:
			return fmt.Sprintf(`// Multiline quick-note panel: checklist helper, blank validation, Cmd/Ctrl+Enter submit.
c.Key("note-trigger")
floatingpanel.Trigger(c, &model.Note, "Add note", floatingpanel.TriggerOptions{
    OnOpen: func() { model.Note.OpenDraft(model.Note.Anchor(), model.Source) },
})
c.Key("note-panel")
floatingpanel.TextPanel(c, &model.Note, model.Source, floatingpanel.TextPanelOptions{
    PanelOptions: floatingpanel.PanelOptions{
        Title: "Add note", Placement: floatingpanel.%s,
        Backdrop: floatingpanel.%s, ReduceMotion: %v,
    },
    Multiline: true, MinLines: 3, MaxLines: 6,
    ConfirmUnchanged: true, // route blank submission through OnConfirm validation
    Actions: func() {
        button.Button(c, "Add checklist item", smallNeutral).OnClick(func() {
            draft := model.Note.Draft()
            if draft != "" && !strings.HasSuffix(draft, "\n") {
                draft += "\n"
            }
            model.Note.ReplaceDraft(model.Source.ID, draft+"- [ ] ")
        })
    },
    OnConfirm: model.AppendNote,
})`, placement, backdrop, d.ReduceMotion)
		default:
			return fmt.Sprintf(`// Composable floating panel opened via Trigger for compact multi-field editing.
c.Key("project-trigger")
floatingpanel.Trigger(c, &model.Form, "Edit project", floatingpanel.TriggerOptions{
    OnOpen: func() {
        model.ResetDraft()
        model.Form.Open(model.Form.Anchor())
    },
})
c.Key("project-panel")
floatingpanel.Panel(c, &model.Form, floatingpanel.PanelOptions{
    Title: "Edit project", ShowCloseButton: true,
    Placement: floatingpanel.%s, Backdrop: floatingpanel.%s,
    ReduceMotion: %v,
}, func() {
    ui.TextInputBase(c, &model.DraftName).Label("Project name").AutoFocus()
    ui.TextInputBase(c, &model.DraftPrefix).Label("Session prefix")
    ui.TextAreaBase(c, &model.DraftSummary).Lines(2, 3).Label("Summary")
}, func() {
    button.Button(c, "Cancel", quietSmall).OnClick(model.Form.Close)
    button.Button(c, "Apply", primarySmall).OnClick(model.Apply)
})`, placement, backdrop, d.ReduceMotion)
		}
	})
}

func (s *State) floatingPanelSections(index int) []documentSection {
	d := &s.FloatingPanels.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.FloatingPanels.Modules[index]
	}
	d.ensure(s.locale)
	return []documentSection{
		{
			ID:    "usage",
			Title: floatingPanelCopy(s.locale, fmt.Sprintf("Title%d", index)),
			Body: func(c *ui.Context, width float32) {
				locale := c.Locale()
				s.documentExample(c, documentExampleOptions{
					ID:       floatingPanelIDs[index],
					Label:    floatingPanelCopy(locale, fmt.Sprintf("Title%d", index)),
					Code:     floatingPanelCode(index, locale, d),
					Preview:  func() { renderFloatingPanel(c, index, d, false) },
					Settings: func() { floatingPanelSettings(c, d) },
				})
			},
		},
		{
			ID:    "contract",
			Title: floatingPanelCopy(s.locale, "ContractTitle"),
			Body: func(c *ui.Context, width float32) {
				ui.Text(c, floatingPanelCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
			},
		},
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
		Topic:            "floating-panel",
		sourceFile:       "floating_panel.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.floatingPanelSections(index) },
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.floatingPanelSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
	}
}
