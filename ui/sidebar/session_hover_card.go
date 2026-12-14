package sidebar

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SessionHoverField describes one configurable metadata row rendered inside
// SessionHoverCard. Callers own field order and visibility.
type SessionHoverField struct {
	ID        string
	Label     string
	Value     string
	Icon      *ui.SVG
	Monospace bool
	Muted     bool
}

// SessionHoverWorker summarizes one active or recent background worker inside
// SessionHoverCard.
type SessionHoverWorker struct {
	ID      string
	Title   string
	Runtime status.SessionRuntimeKind
	Tone    status.SessionTone
	Detail  string
}

func resolveSidebarHoverPlacement(p hovercard.Placement) hovercard.Placement {
	if p < hovercard.BottomStart || p > hovercard.Start {
		return hovercard.EndStart
	}
	return p
}

// SessionHoverCardOptions configures a slow, interactive session intelligence
// hover card anchored to a navigation row. A zero Placement defaults to
// [hovercard.EndStart], with hovercard.SlowOpenDelay (380ms) and
// hovercard.SlowWarmDelay (80ms) so pointer sweeps across dense session lists
// do not trigger accidental popups.
//
// Fields render in caller-supplied order and omit entries with empty Values.
// OnOpenFamily is the card's sole interactive entry (opening the full family
// task panel); management actions such as pin, rename, or archive remain on the
// row context menu.
type SessionHoverCardOptions struct {
	ID              string
	Scope           *hovercard.Scope
	Placement       hovercard.Placement
	Width           float32
	MaxHeight       float32
	OpenDelay       time.Duration
	WarmDelay       time.Duration
	Disabled        bool
	DisabledFunc    func() bool
	ReduceMotion    bool
	Program         string
	ProgramIcon     *ui.SVG
	Title           string
	Runtime         status.SessionRuntimeKind
	Status          SessionStatus
	StatusSummary   string
	WorktreeBranch  string
	Fields          []SessionHoverField
	Workers         []SessionHoverWorker
	ActiveWorkers   int
	FamilyWorkers   int
	OpenFamilyLabel string
	OnOpenFamily    func()
}

const (
	sessionHoverDefaultWidth     float32 = 352
	sessionHoverDefaultMaxHeight float32 = 420
	sessionHoverMaxWorkers               = 4
)

func resolveSlowOpenDelayFor(nativeDelay, d time.Duration) time.Duration {
	if d == 0 {
		return overlay.HoverDelayFor(nativeDelay, hovercard.SlowOpenDelay, overlay.HoverSlowOpenFloor)
	}
	return d
}

func resolveSlowWarmDelayFor(nativeDelay, d time.Duration) time.Duration {
	if d == 0 {
		return overlay.HoverDelayFor(nativeDelay, hovercard.SlowWarmDelay, overlay.HoverPreviewFloor)
	}
	return d
}

// SessionHoverCard attaches a slow, interactive session intelligence card to
// anchor. Call it immediately after building a keyed navigation row element.
// Key sibling overlays by row ID before building each card. A nil Scope keeps
// the card independent of sibling handoff and shared dismissal.
func SessionHoverCard(anchor ui.Element, o SessionHoverCardOptions) ui.Reader[ui.Element] {
	width := o.Width
	if width <= 0 {
		width = sessionHoverDefaultWidth
	}
	maxHeight := o.MaxHeight
	if maxHeight <= 0 {
		maxHeight = sessionHoverDefaultMaxHeight
	}
	interactive := o.OnOpenFamily != nil
	label := ""
	if interactive {
		label = o.Title
	}
	c := ui.Current()
	mountCard := func(nativeDelay time.Duration) ui.Reader[ui.Element] {
		return hovercard.HoverCard(anchor, hovercard.Options{
			ID:          o.ID,
			Scope:       o.Scope,
			Placement:   resolveSidebarHoverPlacement(o.Placement),
			Width:       width,
			MaxHeight:   maxHeight,
			OpenDelay:   resolveSlowOpenDelayFor(nativeDelay, o.OpenDelay),
			WarmDelay:   resolveSlowWarmDelayFor(nativeDelay, o.WarmDelay),
			Label:       prop.Str(label),
			Interactive: interactive,
			Disabled:    func() bool { return readers.Resolve(o.Disabled, o.DisabledFunc) },
		}, func() {
			SessionHoverCardContent(o)
		})
	}
	mountResolved := func() ui.Reader[ui.Element] {
		if o.OpenDelay != 0 && o.WarmDelay != 0 {
			return mountCard(0)
		}
		panelSig := ui.NewSignal(ui.Element{}).OwnedWrite()
		ui.DynamicOn(func() time.Duration {
			return c.Theme().TooltipDelay
		}, func(nativeDelay time.Duration) {
			r := mountCard(nativeDelay)
			panelSig.Set(r.Peek())
			ui.Watch(func() ui.Element { return r.Get() }, func(el, _ ui.Element) {
				panelSig.Set(el)
			})
		})
		return panelSig
	}
	if o.ReduceMotion {
		var out ui.Reader[ui.Element]
		theme.WithReducedMotion(readers.FlagOf(prop.True), func() {
			out = mountResolved()
		}).Style(paintutil.AnchorStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)
		return out
	}
	return mountResolved()
}

// SessionHoverCardContent renders the three-section body of a session
// intelligence card (identity and status, caller-ordered metadata fields, and
// background worker digest with an optional family panel link). It can be used
// directly inside settings previews or custom overlays.
func SessionHoverCardContent(o SessionHoverCardOptions) ui.Element {
	tokens := theme.TokensOf()
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl)).Children(func() {
		ui.Dynamic(func() {
			c := ui.Current()
			tok := *tokens.Get()
			unread := status.SessionHasUnread(o.Status.Tone, o.Status.Unread)

			// Section 1: Identity, runtime kind, and complete execution status.
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Align(s.Center)).Children(func() {
					if o.ProgramIcon != nil {
						iconColor := tok.Text.Secondary
						if unread {
							iconColor = status.SessionUnreadInkForTokens(tok, o.Status.Saturation)
						}
						ui.Icon(o.ProgramIcon).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.NoShrink(true), s.TextColor(iconColor)).AccessHidden(true)
					} else if o.Program != "" {
						status.SessionProgramTag(o.Program, unread)
					}
					if o.WorktreeBranch != "" {
						status.SessionWorktreeBadge(o.WorktreeBranch, status.SessionWorktreeOptions{})
					}
					ui.Text(o.Title).Style(s.Grow(1), s.MinWidth(0), s.FontSize(tok.Typography.Body), s.FontWeight(600), s.LineHeight(1.32), s.TextColor(tok.Text.Primary), s.MaxLines(2)).Selectable()
					if o.Runtime != "" {
						status.SessionRuntimeTag(func() status.SessionRuntimeKind { return o.Runtime }, status.SessionRuntimeOptions{})
					}
				})

				statusOpts := o.Status
				if statusOpts.QueuePaused {
					statusOpts.ReservePauseSlot = true
				}
				summary := o.StatusSummary
				if summary == "" {
					tone := statusOpts.Tone
					if tone == status.SessionIdle && statusOpts.Unread {
						tone = status.SessionUnread
					}
					summary = status.SessionStatusText(tone)
					if unread && tone != status.SessionUnread {
						summary = i18n.Text("sessionWithUnread", map[string]any{"status": summary})
					}
					if statusOpts.QueuePaused {
						summary = i18n.Text("sessionWithQueuePaused", map[string]any{"status": summary})
					}
				}
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Align(s.Center)).Children(func() {
					mountDot := func() {
						status.SessionStatusDot(func() status.SessionTone { return statusOpts.Tone }, status.SessionStatusOptions{
							Unread:           prop.Flag(statusOpts.Unread),
							QueuePaused:      prop.Flag(statusOpts.QueuePaused),
							ReservePauseSlot: statusOpts.ReservePauseSlot,
							Semantics:        statusOpts.Semantics,
							Saturation:       statusOpts.Saturation,
							Label:            prop.Str(statusOpts.Label),
						})
					}
					if o.ReduceMotion {
						theme.WithReducedMotion(readers.FlagOf(prop.True), mountDot).Style(s.NoShrink(true))
					} else {
						mountDot()
					}
					ui.Text(summary).Style(s.Grow(1), s.MinWidth(0), s.FontSize(tok.Typography.Caption), s.LineHeight(1.4), s.TextColor(tok.Text.Secondary)).Selectable()
				})
			})

			// Section 2: Caller-ordered metadata fields.
			hasFields := false
			for _, f := range o.Fields {
				if f.Value != "" {
					hasFields = true
					break
				}
			}
			if hasFields {
				divider.Divider(divider.Options{Decorative: true})
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
					for _, f := range o.Fields {
						if f.Value == "" {
							continue
						}
						ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Align(s.Center)).Children(func() {
							ui.Row().Style(s.NoShrink(true), s.Gap(theme.SpaceMicro), s.Align(s.Center)).Children(func() {
								if f.Icon != nil {
									ui.Icon(f.Icon).Style(s.Width(13), s.Height(13), s.NoShrink(true), s.TextColor(tok.Text.Muted)).AccessHidden(true)
								}
								ui.Text(f.Label).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted), s.SingleLine(true))
							})
							valColor := tok.Text.Primary
							if f.Muted {
								valColor = tok.Text.Secondary
							}
							val := ui.Text(f.Value).Style(s.Grow(1), s.MinWidth(0), s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(valColor), s.TextAlign(s.End), s.SingleLine(true), s.Ellipsis("…")).Selectable()
							if f.Monospace {
								val.Style(s.Font(tok.Typography.MonoFont))
							}
						})
					}
				})
			}

			// Section 3: Background worker digest and sole interactive family link.
			hasWorkers := len(o.Workers) > 0 || o.ActiveWorkers > 0 || o.FamilyWorkers > 0
			if hasWorkers || o.OnOpenFamily != nil {
				divider.Divider(divider.Options{Decorative: true})
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
					if hasWorkers {
						ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Center)).Children(func() {
							ui.Text(i18n.Text("sessionHoverWorkersHeading", nil)).
								Style(s.Grow(1), s.MinWidth(0), s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.TextColor(tok.Text.Secondary), s.SingleLine(true))
							if o.ActiveWorkers > 0 {
								status.SessionWorkerBadge(o.ActiveWorkers, status.SessionWorkerBadgeOptions{
									Tone: func() status.SessionWorkerBadgeTone { return status.SessionWorkerActive },
								})
							}
							if o.FamilyWorkers > 0 {
								status.SessionWorkerBadge(o.FamilyWorkers, status.SessionWorkerBadgeOptions{
									Tone: func() status.SessionWorkerBadgeTone { return status.SessionWorkerFamily },
								})
							}
						})
						if len(o.Workers) > 0 {
							shown := min(len(o.Workers), sessionHoverMaxWorkers)
							ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
								for i := range shown {
									w := o.Workers[i]
									ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Center)).Children(func() {
										mountWorkerDot := func() {
											status.SessionStatusDot(func() status.SessionTone { return w.Tone }, status.SessionStatusOptions{})
										}
										if o.ReduceMotion {
											theme.WithReducedMotion(readers.FlagOf(prop.True), mountWorkerDot).Style(s.NoShrink(true))
										} else {
											mountWorkerDot()
										}
										ui.Text(w.Title).Style(s.Grow(1), s.MinWidth(0), s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.Ellipsis("…")).Selectable()
										if w.Detail != "" {
											ui.Text(w.Detail).Style(s.NoShrink(true), s.FontSize(tok.Typography.Micro), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true))
										}
										if w.Runtime != "" {
											status.SessionRuntimeTag(func() status.SessionRuntimeKind { return w.Runtime }, status.SessionRuntimeOptions{})
										}
									})
								}
								if extra := len(o.Workers) - shown; extra > 0 {
									ui.Text(i18n.Text("sessionHoverWorkersMore", map[string]any{"count": extra})).
										Style(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted))
								}
							})
						}
					}

					if o.OnOpenFamily != nil {
						actionLabel := o.OpenFamilyLabel
						if actionLabel == "" {
							actionLabel = i18n.Text("sessionHoverOpenFamily", nil)
						}
						inlineText := tok.Action.InlineText
						captionSize := tok.Typography.Caption
						mutedInk := tok.Text.Muted

						button.Button(actionLabel, button.Options{
							Style: button.Style{
								Variant: button.Quiet,
								Size:    button.Small,
							},
							Content: func() {
								ui.Row().Style(s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Center)).Children(func() {
									ui.Icon(icons.Layers()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), s.TextColor(inlineText)).AccessHidden(true)
									ui.Text(actionLabel).Style(s.FontSize(captionSize), s.FontWeight(500), s.TextColor(inlineText), s.SingleLine(true), s.Ellipsis("…")).AccessHidden(true)
								})
								chevron := icons.ChevronRight()
								if c.Direction() == ui.RightToLeft {
									chevron = icons.ChevronLeft()
								}
								ui.Icon(chevron).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), s.TextColor(mutedInk)).AccessHidden(true)
							},
						}).Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).OnClick(func() {
							if o.Scope != nil {
								o.Scope.Close()
							}
							o.OnOpenFamily()
						})
					}
				})
			}
		})
	})
	return root
}
