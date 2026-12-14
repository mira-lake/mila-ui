package sidebar

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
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
	ID        string
	Scope     *hovercard.Scope
	Placement hovercard.Placement
	Width     float32
	MaxHeight float32
	OpenDelay time.Duration
	WarmDelay time.Duration
	// SuppressPreview suppresses hover-card opening (for example while dragging
	// or when the user disables previews) and dismisses an open card. It combines
	// with the anchor's effective disabled state and is ignored by
	// [SessionHoverCardContent].
	SuppressPreview prop.Bool
	Program         prop.Text
	ProgramIcon     func() *ui.SVG
	Title           prop.Text
	Runtime         func() status.SessionRuntimeKind
	Status          func() SessionStatus
	StatusSummary   prop.Text
	WorktreeBranch  prop.Text
	Fields          func() []SessionHoverField
	Workers         func() []SessionHoverWorker
	ActiveWorkers   func() int
	FamilyWorkers   func() int
	OpenFamilyLabel prop.Text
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
	var label prop.Text
	if interactive {
		label = o.Title
	}
	return sidebarHoverCard(
		anchor,
		o.ID,
		o.Scope,
		o.Placement,
		width,
		maxHeight,
		o.OpenDelay,
		o.WarmDelay,
		label,
		interactive,
		o.SuppressPreview,
		func() { SessionHoverCardContent(o) },
	)
}

func readSessionStatus(fn func() SessionStatus) SessionStatus {
	if fn == nil {
		return SessionStatus{}
	}
	return fn()
}

func readSessionRuntime(fn func() status.SessionRuntimeKind) status.SessionRuntimeKind {
	if fn == nil {
		return ""
	}
	return fn()
}

func readIntFunc(fn func() int) int {
	if fn == nil {
		return 0
	}
	return fn()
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
			st := readSessionStatus(o.Status)
			unread := status.SessionHasUnread(st.Tone, st.Unread)

			renderSessionHoverHeader(tok, o, st, unread)

			var fields []SessionHoverField
			if o.Fields != nil {
				fields = o.Fields()
			}
			renderSessionHoverFields(tok, fields)

			var workers []SessionHoverWorker
			if o.Workers != nil {
				workers = o.Workers()
			}
			renderSessionHoverWorkers(c, tok, o, workers, readIntFunc(o.ActiveWorkers), readIntFunc(o.FamilyWorkers))
		})
	})
	return root
}

func renderSessionHoverHeader(tok theme.Tokens, o SessionHoverCardOptions, statusOpts SessionStatus, unread bool) {
	var progIcon *ui.SVG
	if o.ProgramIcon != nil {
		progIcon = o.ProgramIcon()
	}
	program := prop.ReadText(o.Program)
	worktreeBranch := prop.ReadText(o.WorktreeBranch)
	title := prop.ReadText(o.Title)
	runtimeKind := readSessionRuntime(o.Runtime)

	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Align(s.Center)).Children(func() {
			if progIcon != nil {
				iconColor := tok.Text.Secondary
				if unread {
					iconColor = status.SessionUnreadInkForTokens(tok, statusOpts.Saturation)
				}
				ui.Icon(progIcon).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.NoShrink(true), s.TextColor(iconColor)).AccessHidden(true)
			} else if program != "" {
				status.SessionProgramTag(program, unread)
			}
			if worktreeBranch != "" {
				status.SessionWorktreeBadge(worktreeBranch, status.SessionWorktreeOptions{})
			}
			ui.Text(title).Style(s.Grow(1), s.MinWidth(0), s.FontSize(tok.Typography.Body), s.FontWeight(600), s.LineHeight(1.32), s.TextColor(tok.Text.Primary), s.MaxLines(2)).Selectable()
			if runtimeKind != "" {
				status.SessionRuntimeTag(func() status.SessionRuntimeKind { return runtimeKind }, status.SessionRuntimeOptions{})
			}
		})

		if statusOpts.QueuePaused {
			statusOpts.ReservePauseSlot = true
		}
		summary := prop.ReadText(o.StatusSummary)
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
			status.SessionStatusDot(func() status.SessionTone { return statusOpts.Tone }, status.SessionStatusOptions{
				Unread:           prop.Flag(statusOpts.Unread),
				QueuePaused:      prop.Flag(statusOpts.QueuePaused),
				ReservePauseSlot: statusOpts.ReservePauseSlot,
				Semantics:        statusOpts.Semantics,
				Saturation:       statusOpts.Saturation,
				Label:            prop.Str(statusOpts.Label),
			})
			ui.Text(summary).Style(s.Grow(1), s.MinWidth(0), s.FontSize(tok.Typography.Caption), s.LineHeight(1.4), s.TextColor(tok.Text.Secondary)).Selectable()
		})
	})
}

func renderSessionHoverFields(tok theme.Tokens, fields []SessionHoverField) {
	hasFields := false
	for _, f := range fields {
		if f.Value != "" {
			hasFields = true
			break
		}
	}
	if !hasFields {
		return
	}
	divider.Divider(divider.Options{Decorative: true})
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
		for _, f := range fields {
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

func renderSessionHoverWorkers(c *ui.Context, tok theme.Tokens, o SessionHoverCardOptions, workers []SessionHoverWorker, activeWorkers, familyWorkers int) {
	hasWorkers := len(workers) > 0 || activeWorkers > 0 || familyWorkers > 0
	if !hasWorkers && o.OnOpenFamily == nil {
		return
	}
	divider.Divider(divider.Options{Decorative: true})
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
		if hasWorkers {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Center)).Children(func() {
				ui.Text(i18n.Text("sessionHoverWorkersHeading", nil)).
					Style(s.Grow(1), s.MinWidth(0), s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.TextColor(tok.Text.Secondary), s.SingleLine(true))
				if activeWorkers > 0 {
					status.SessionWorkerBadge(activeWorkers, status.SessionWorkerBadgeOptions{
						Tone: func() status.SessionWorkerBadgeTone { return status.SessionWorkerActive },
					})
				}
				if familyWorkers > 0 {
					status.SessionWorkerBadge(familyWorkers, status.SessionWorkerBadgeOptions{
						Tone: func() status.SessionWorkerBadgeTone { return status.SessionWorkerFamily },
					})
				}
			})
			if len(workers) > 0 {
				shown := min(len(workers), sessionHoverMaxWorkers)
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
					for i := range shown {
						w := workers[i]
						ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Center)).Children(func() {
							tone := w.Tone
							status.SessionStatusDot(func() status.SessionTone { return tone }, status.SessionStatusOptions{})
							ui.Text(w.Title).Style(s.Grow(1), s.MinWidth(0), s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.Ellipsis("…")).Selectable()
							if w.Detail != "" {
								ui.Text(w.Detail).Style(s.NoShrink(true), s.FontSize(tok.Typography.Micro), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true))
							}
							if w.Runtime != "" {
								rt := w.Runtime
								status.SessionRuntimeTag(func() status.SessionRuntimeKind { return rt }, status.SessionRuntimeOptions{})
							}
						})
					}
					if extra := len(workers) - shown; extra > 0 {
						ui.Text(i18n.Text("sessionHoverWorkersMore", map[string]any{"count": extra})).
							Style(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted))
					}
				})
			}
		}

		if o.OnOpenFamily != nil {
			actionLabel := prop.ReadText(o.OpenFamilyLabel)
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
					chevronIcon := icons.ChevronRight()
					if c.Direction() == ui.RightToLeft {
						chevronIcon = icons.ChevronLeft()
					}
					ui.Icon(chevronIcon).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), s.TextColor(mutedInk)).AccessHidden(true)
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
