package approval

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

type imeTracker struct {
	owner   *ui.TextAreaElement
	primary bool
	blocked func(keyboard bool) bool
}

// Card renders an outlined desktop approval or question card built on
// x/toolcall.ToolCall and native controls. State must be non-nil. Allocate a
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
	// Hosts can validate answers before expanding the card.
	for i, q := range options.Questions {
		if q.MultiSelect && len(q.Options) > 0 {
			a := state.answer(i)
			if a.checked == nil {
				a.options = q.Options
				a.checked = make([]*ui.Signal[bool], len(q.Options))
				a.other = q.Other
				a.restoreChecks(a.text.Peek())
			}
		}
	}
	state.fileLimit = max(1, len(options.Files))
	if state.file != nil && state.file.Peek() >= state.fileLimit {
		// File clamps immediately. Notify any pre-mount readers after construction.
		c.Post(func() {
			if state.file.Peek() >= state.fileLimit {
				state.SelectFile(state.fileLimit - 1)
			}
		})
	}

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
	)
	tokens := paintutil.ObserveTheme(root)
	gate := overlay.TrackAvailability(root, nil, nil)
	_, disabledNow := mount.ObserveHostDisabled(root)
	blocked := func(keyboard bool) bool {
		a := gate.Peek()
		// A pointer press may itself activate the window.
		return !*alive || a.Hidden || disabledNow() || (keyboard && a.Inactive)
	}
	ime := &imeTracker{blocked: blocked}
	readers.WatchBool(func() bool {
		a := gate.Get()
		return a.Hidden || a.Inactive || a.Disabled
	}, func(inactive, _ bool) {
		if inactive {
			ime.primary = false
		}
	})

	hasPayload := options.Command != nil || len(options.Files) > 0 || len(options.Questions) > 0
	readOnly := approvalRestriction(options.ReadOnly)
	scope := actionScope(c, options, readOnly)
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
	heading := toolcall.Options{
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
		Style:           toolcall.Outlined,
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
			heading.TrailingAction = func() *toolcall.Action {
				return &toolcall.Action{Icon: icons.FileDiff(), Label: label(), OnClick: navigation.OnOpenDiff}
			}
		}
	}

	if len(options.Actions) > 0 {
		actions := options.Actions
		heading.Actions = func() {
			if scope != nil {
				ui.Show(func() bool { return scope() != "" }, func() {
					ui.Text(scope).Key("approval-scope").AccessHidden(true).Style(
						s.Basis(s.MaxContent), s.Grow(1), s.MinWidth(0),
						s.AlignSelf(s.Center), paintutil.SecondaryLabel(tokens),
					)
				})
			}
			group := button.ActionGroup().Role(ui.RoleGroup).
				Label(func() string { return copyActionsLabel(c) }).
				Style(s.MinWidth(0), s.Justify(s.End))
			if scope != nil {
				group.Description(scope)
			} else {
				group.Style(s.Width(s.Fill))
			}
			mount.IgnoreInheritedRepeat(group)
			group.Children(func() {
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
					mountActionButton(group, act, actionKey, readOnly, state, &options, ime)
				}
			})
		}
	}

	root.Children(func() {
		imeHost := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
		)
		mount.ObserveInput(imeHost, func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputPointerDown:
				ime.primary = ev.Button == 0 && ev.Clicks <= 1 && ime.owner == nil
			case ui.InputKeyDown:
				ime.primary = false
			case ui.InputPointerUp:
				if ev.Canceled {
					ime.primary = false
				}
			}
		})
		imeHost.Children(func() {
			toolcall.ToolCall(state.openSignal(), heading).Key("approval-tool-call")
		})
	})

	return root
}

func actionScope(c *ui.Context, o Options, readOnly func() bool) prop.Text {
	if len(o.Actions) == 0 {
		return nil
	}
	if o.Scope != nil {
		return approvalSample(o.Scope, "")
	}
	count := len(o.Files)
	if count < 2 || o.Command != nil || len(o.Questions) != 0 {
		return nil
	}
	// Only the scope should disappear while detail readers are unavailable.
	// The original bindings retain their values and report errors to the host.
	warning, missing := o.Warning, o.MissingDetail
	text := func() string {
		if readOnly() || prop.ReadBool(missing) || prop.ReadText(warning) != "" {
			return ""
		}
		return copyActionScope(c, count)
	}
	if warning == nil && missing == nil {
		return ui.NewMemo(text).Get
	}
	return approvalSample(text, "")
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

func resolveDiffStats(o Options) func() *toolcall.DiffStats {
	if o.DiffStats != nil {
		return o.DiffStats
	}
	if len(o.Files) == 0 {
		return nil
	}
	var added, deleted int
	for _, f := range o.Files {
		if f.Added > 0 {
			added += min(f.Added, math.MaxInt-added)
		}
		if f.Deleted > 0 {
			deleted += min(f.Deleted, math.MaxInt-deleted)
		}
	}
	if added == 0 && deleted == 0 {
		return nil
	}
	stats := &toolcall.DiffStats{Added: added, Deleted: deleted}
	return func() *toolcall.DiffStats { return stats }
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

// A suspended read can retain its previous value. Revoke it until the
// source resolves, including when the new source has never produced a value.
func approvalSample[T comparable](read func() T, fallback T) func() T {
	c := ui.Current()
	alive := mount.Alive()
	sample := ui.NewSignal(fallback).OwnedWrite()
	value := ui.NewMemo(read)
	var suspended bool
	ui.Errored(func(err error, _ func()) {
		if p, ok := err.(*ui.PanicError); ok {
			panic(p.Value)
		}
		sample.Set(fallback)
	}, func() {
		readers.WatchFunc(func() T {
			suspended = true
			defer func() {
				if suspended {
					c.Post(func() {
						if *alive && suspended {
							sample.Set(fallback)
						}
					})
				}
			}()
			var next T
			pending := ui.IsPending(func() { next = value.Get() })
			suspended = false
			if pending {
				return fallback
			}
			return next
		}, func(next, _ T) { sample.Set(next) }, nil)
	})
	return sample.Get
}

// A failed or suspended sample must revoke even a previously granted decision.
func approvalRestriction(read prop.Bool) func() bool {
	if read == nil {
		return readers.False
	}
	blocked := approvalSample(read, true)
	return func() bool {
		if blocked() {
			return true
		}
		// Event handlers can run before the watch has applied a source change.
		allowed := false
		pending := ui.Untrack(func() bool { return ui.IsPending(func() { allowed = !read() }) })
		return !allowed || pending
	}
}

func mountActionButton(group ui.Element, act Action, key string, readOnly func() bool, state *State, options *Options, ime *imeTracker) {
	variant := button.Neutral
	if act.Primary {
		variant = button.Primary
	} else if act.Danger {
		variant = button.Danger
	}
	restricted := approvalRestriction(act.Disabled)
	disabled := func() bool { return act.OnClick == nil || readOnly() || restricted() }
	enabled := func(keyboard bool) bool { return !ime.blocked(keyboard) && ime.owner == nil && !ui.Untrack(disabled) }
	b := button.Button(act.Label, button.Options{Style: button.Style{Variant: variant, Size: button.Small}}).Key(key)
	if act.OnClick == nil {
		b.Disabled(true)
	} else if act.Disabled != nil || options.ReadOnly != nil {
		readers.WatchBool(disabled, func(off, _ bool) {
			// Transfer focus before native disablement clears it.
			if off && b.Focused() {
				group.TabStop(false).FocusRing(false).Focus()
			}
			b.Disabled(off)
		})
	}
	// Only a primary press on this button can arm the following click.
	// A native keyboard activation must never reuse a previous pointer press.
	c := ui.Current()
	var generation uint64
	released := false
	blocked := mount.GuardTargetRelease(b, func() func() bool {
		generation++
		at := generation
		released = false
		armed := ime.primary && enabled(false)
		return func() bool {
			released = at == generation && armed && ime.primary && enabled(false)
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
		if !isBlocked && ok && enabled(false) {
			act.OnClick()
		}
	})
	b.OnKey(func(ev ui.KeyEvent) bool {
		switch ev.Key {
		case ui.KeySpace:
			return ev.Mods == 0 || ev.Mods == ui.Shift
		case ui.KeyEscape:
			return ev.Mods == 0 && state.Open()
		case ui.KeyEnter:
			if ev.Mods == 0 {
				return true
			}
			if options.OnConfirmKey == nil || !options.OnConfirmKey(ev) {
				return false
			}
			// Apply any request switch from the host before checking the original button.
			if !ev.Repeat && mount.FocusedEnabled(b, nil) && enabled(true) {
				act.OnClick()
			}
			return true
		}
		return false
	})
}
