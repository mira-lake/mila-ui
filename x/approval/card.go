package approval

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type imeTracker struct {
	composing, primary bool
}

// Card renders an outlined desktop approval or question card built on
// ui/card.ToolCall and native controls. State must be non-nil. Allocate a
// distinct State for each request to keep drafts and view state isolated.
//
// Disable the entire card by chaining native Element.Disabled on the returned
// element or an ancestor container, and configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
func Card(state *State, options Options) ui.Element {
	if state == nil {
		panic("approval.Card: nil state")
	}
	c := ui.Current()
	alive := mount.Alive()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
	)
	tokens := paintutil.ObserveTheme(root)
	hostDis := paintutil.EffectiveDisabled(root)
	probe := paintutil.DisabledProbe(root)
	inactive := func() bool {
		return !*alive || winHidden.Peek() || hostDis.Peek() || mount.DisabledSync(root, probe)
	}
	ime := &imeTracker{}
	readers.WatchBool(func() bool {
		return winHidden.Get() || !winActive.Get() || hostDis.Get()
	}, func(inactive, _ bool) {
		if inactive {
			ime.composing = false
			ime.primary = false
		}
	})

	hasPayload := options.Command != nil || len(options.Files) > 0 || len(options.Questions) > 0
	readOnly := func() bool { return prop.ReadBool(options.ReadOnly) }
	isFailed := func() bool { return prop.ReadBool(options.Failed) }
	isSucceeded := func() bool { return prop.ReadBool(options.Succeeded) }
	missingDetail := func() bool { return prop.ReadBool(options.MissingDetail) || !hasPayload }
	isAttention := func() bool {
		if prop.ReadBool(options.Attention) {
			return true
		}
		return missingDetail() && !isSucceeded() && !isFailed()
	}

	nameWidth := options.NameWidth
	if math.IsNaN(float64(nameWidth)) || math.IsInf(float64(nameWidth), 0) || nameWidth < 0 {
		nameWidth = 0
	}

	var navigation *FileNavigation
	if options.Summary == nil && len(options.Files) > 0 {
		files := options.Files
		if len(files) == 1 && files[0].Name != "" {
			options.Summary = prop.Str(files[0].Name)
			if options.ExpandedSummary == nil {
				navigation = files[0].Navigation
			}
		} else {
			count := len(files)
			options.Summary = func() string { return copyFileCount(c, count) }
		}
	}
	heading := card.ToolCallOptions{
		Name:            options.Name,
		NameWidth:       nameWidth,
		Icon:            resolveCardIcon(options),
		IconTone:        options.IconTone,
		Summary:         options.Summary,
		ExpandedSummary: options.ExpandedSummary,
		Status:          options.Status,
		CompactStatus:   options.CompactStatus,
		Elapsed:         options.Elapsed,
		StatusColor:     options.StatusColor,
		DiffStats:       resolveDiffStats(options),
		Attention:       isAttention,
		Failed:          options.Failed,
		Succeeded:       options.Succeeded,
		Style:           card.ToolCallOutlined,
		Detail: func() {
			mountCardDetail(c, state, options, tokens, ime, readOnly, isAttention, isFailed, missingDetail, navigation != nil)
		},
	}

	if navigation != nil {
		name := options.Files[0].Name
		heading.OnOpenSummary = navigation.OnOpen
		heading.OpenSummaryLabel = fileActionLabel(c, "turnChangesOpenFile", name)
		if navigation.OnOpenDiff != nil {
			label := fileActionLabel(c, "worktreeMenuViewDiff", name)
			heading.TrailingAction = func() *card.ToolCallAction {
				return &card.ToolCallAction{Icon: icons.FileDiff(), Label: label(), OnClick: navigation.OnOpenDiff}
			}
		}
	}

	if len(options.Actions) > 0 {
		actions := options.Actions
		confirmKey := options.OnConfirmKey
		heading.Actions = func() {
			button.ActionGroup().
				Role(ui.RoleGroup).
				Label(func() string { return copyActionsLabel(c) }).
				Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Justify(s.End),
				).
				Children(func() {
					seen := make(keyutil.Occurrences, len(actions))
					for i, act := range actions {
						rawKey := act.Key
						if rawKey == "" {
							rawKey = "idx-" + strconv.Itoa(i)
						}
						occ := seen.Next(rawKey)
						actionKey := occ.Label("act-")
						if occ.Index == 0 && isExplicitActionKey(act.Key) {
							actionKey = act.Key
						}
						mountActionButton(act, actionKey, readOnly, confirmKey, ime, inactive)
					}
				})
		}
	}

	root.Children(func() {
		imeHost := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
		)
		imeHost.ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputCompose:
				ime.composing = ev.Text != ""
			case ui.InputText:
				ime.composing = false
			case ui.InputPointerDown:
				ime.primary = ev.Button == 0 && ev.Clicks <= 1 && !ime.composing
			case ui.InputKeyDown:
				ime.primary = false
			case ui.InputPointerUp:
				if ev.Canceled {
					ime.primary = false
				}
			}
		})
		imeHost.Children(func() {
			card.ToolCall(state.openSignal(), heading).Key("approval-tool-call")
		})
	})

	return root
}

func resolveCardIcon(o Options) *ui.SVG {
	if o.Icon != nil {
		return o.Icon
	}
	switch {
	case o.Command != nil:
		return icons.Terminal()
	case len(o.Files) > 0:
		return icons.FileDiff()
	case len(o.Questions) > 0:
		return icons.CircleHelp()
	default:
		return icons.ShieldAlert()
	}
}

func resolveDiffStats(o Options) func() *card.ToolCallDiffStats {
	if o.DiffStats != nil {
		return o.DiffStats
	}
	if len(o.Files) == 0 {
		return nil
	}
	var added, deleted int
	for _, f := range o.Files {
		if f.Added > 0 {
			added += f.Added
		}
		if f.Deleted > 0 {
			deleted += f.Deleted
		}
	}
	if added == 0 && deleted == 0 {
		return nil
	}
	stats := &card.ToolCallDiffStats{Added: added, Deleted: deleted}
	return func() *card.ToolCallDiffStats { return stats }
}

func mountCardDetail(
	c *ui.Context,
	st *State,
	options Options,
	tokens ui.Reader[*theme.Tokens],
	ime *imeTracker,
	readOnly func() bool,
	isAttention func() bool,
	isFailed func() bool,
	missingDetail func() bool,
	headerNavigation bool,
) {
	readOnlyMemo := ui.NewMemo(readOnly)
	ui.Show(readOnlyMemo, func() {
		ui.Row().Key("approval-readonly-strip").Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Wrap(true),
			s.Align(s.Center),
			s.Gap(theme.SpaceInline),
		).Children(func() {
			tag.Tag(func() string {
				return sharedText(c, "fileTreeReadOnly")
			}, tag.Options{
				Tone:    func() tag.Tone { return tag.Neutral },
				Variant: tag.Subtle,
				Size:    tag.Micro,
				Icon:    func() *ui.SVG { return icons.Lock() },
			}).Role(ui.RoleStatus)
		})
	})

	alertText := ui.NewMemo(func() string {
		if w := prop.ReadText(options.Warning); w != "" {
			return w
		}
		if missingDetail() {
			return copyMissingDetailDefault(c)
		}
		return ""
	})
	ui.Show(func() bool { return alertText.Get() != "" }, func() {
		mountAlertBanner(alertText.Get, isFailed)
	})

	if options.Note != nil {
		hasNote := ui.NewMemo(func() bool { return options.Note() != "" })
		ui.Show(hasNote, func() {
			ui.Text(options.Note).Selectable().Key("approval-note").Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.LineHeight(1.5),
				paintutil.SecondaryBody(tokens),
			)
		})
	}

	if options.Command != nil {
		mountCommandSection(c, st, options.Command, options.CodeStyle, tokens, isAttention, isFailed)
	}
	if len(options.Files) > 0 {
		mountFilesSection(c, st, options.Files, options.CodeStyle, tokens, isFailed, headerNavigation)
	}
	if len(options.Questions) > 0 {
		mountQuestionsSection(c, st, options.Questions, tokens, ime, readOnly)
	}
}

func mountAlertBanner(text func() string, danger func() bool) {
	surface.Banner(surface.BannerOptions{
		Message: text, Role: ui.RoleAlert,
		Tone: func() surface.BannerTone {
			if danger != nil && danger() {
				return surface.BannerDanger
			}
			return surface.BannerWarning
		},
	})
}

func isExplicitActionKey(key string) bool {
	if key == "" || len(key) > 128 {
		return false
	}
	if len(key) >= 6 && key[:6] == "act-h-" {
		return false
	}
	for i := range len(key) {
		if key[i] <= 0x20 || key[i] >= 0x7f {
			return false
		}
	}
	return true
}

func mountActionButton(act Action, key string, readOnly func() bool, confirmKey func(ui.KeyEvent) bool, ime *imeTracker, inactive func() bool) {
	variant := button.Neutral
	if act.Primary {
		variant = button.Primary
	} else if act.Danger {
		variant = button.Danger
	}
	disabled := func() bool { return act.OnClick == nil || readOnly() || prop.ReadBool(act.Disabled) }
	enabled := func() bool { return !inactive() && !ime.composing && !ui.Untrack(disabled) }
	b := button.Button(act.Label, button.Options{Style: button.Style{Variant: variant, Size: button.Small}}).Key(key).Disabled(disabled)
	// Only a primary press on this button can arm the following click.
	// A native keyboard activation must never reuse a previous pointer press.
	c := ui.Current()
	var generation uint64
	released := false
	blocked := mount.GuardTargetRelease(b, func() func() bool {
		generation++
		at := generation
		released = false
		armed := ime.primary && enabled()
		return func() bool {
			released = at == generation && armed && ime.primary && enabled()
			if released {
				// Dragging off the button can leave a release without a click.
				c.Post(func() {
					if generation == at {
						released = false
					}
				})
			}
			return released
		}
	})
	b.OnClick(func() {
		isBlocked := blocked()
		ok := released && ime.primary
		released = false
		if !isBlocked && ok && enabled() {
			act.OnClick()
		}
	})
	b.OnKey(func(ev ui.KeyEvent) bool {
		switch ev.Key {
		case ui.KeySpace:
			return ev.Mods == 0 || ev.Mods == ui.Shift
		case ui.KeyEscape:
			return ev.Mods == 0
		case ui.KeyEnter:
			if ev.Mods == 0 {
				return true
			}
			if confirmKey == nil || !confirmKey(ev) {
				return false
			}
			if !ev.Repeat && enabled() && b.Valid() && ui.Untrack(b.Focused) {
				act.OnClick()
			}
			return true
		}
		return false
	})
}
