package sidebar

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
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

// HoverPlacement selects the preferred anchor side and alignment for
// [SessionHoverCard] and [WorktreeHoverCard]. Zero value is
// [HoverPlacementEndStart], opening beside a sidebar row on its inline-end edge.
type HoverPlacement uint8

const (
	// HoverPlacementEndStart opens on the inline-end side aligned to the trigger's top edge.
	HoverPlacementEndStart HoverPlacement = iota
	// HoverPlacementEnd opens vertically centered on the inline-end side.
	HoverPlacementEnd
	// HoverPlacementStartStart opens on the inline-start side aligned to the trigger's top edge.
	HoverPlacementStartStart
	// HoverPlacementStart opens vertically centered on the inline-start side.
	HoverPlacementStart
	// HoverPlacementBottomStart opens below the trigger aligned to its inline-start edge.
	HoverPlacementBottomStart
	// HoverPlacementBottom opens centered below the trigger.
	HoverPlacementBottom
	// HoverPlacementBottomEnd opens below the trigger aligned to its inline-end edge.
	HoverPlacementBottomEnd
	// HoverPlacementTopStart opens above the trigger aligned to its inline-start edge.
	HoverPlacementTopStart
	// HoverPlacementTop opens centered above the trigger.
	HoverPlacementTop
	// HoverPlacementTopEnd opens above the trigger aligned to its inline-end edge.
	HoverPlacementTopEnd
)

func (p HoverPlacement) toHoverCard() hovercard.Placement {
	switch p {
	case HoverPlacementEnd:
		return hovercard.End
	case HoverPlacementStartStart:
		return hovercard.StartStart
	case HoverPlacementStart:
		return hovercard.Start
	case HoverPlacementBottomStart:
		return hovercard.BottomStart
	case HoverPlacementBottom:
		return hovercard.Bottom
	case HoverPlacementBottomEnd:
		return hovercard.BottomEnd
	case HoverPlacementTopStart:
		return hovercard.TopStart
	case HoverPlacementTop:
		return hovercard.Top
	case HoverPlacementTopEnd:
		return hovercard.TopEnd
	default:
		return hovercard.EndStart
	}
}

// SessionHoverCardOptions configures a slow, interactive session intelligence
// hover card anchored to a navigation row. It defaults to
// [HoverPlacementEndStart], hovercard.SlowOpenDelay (380ms), and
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
	Placement       HoverPlacement
	Width           float32
	MaxHeight       float32
	OpenDelay       time.Duration
	WarmDelay       time.Duration
	Disabled        bool
	ReduceMotion    bool
	Program         string
	ProgramIcon     *ui.SVG
	Title           string
	Runtime         status.SessionRuntimeKind
	Status          status.SessionStatusOptions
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

func resolveSlowOpenDelay(c *ui.Context, d time.Duration) time.Duration {
	if d == 0 {
		return overlay.HoverDelay(c, hovercard.SlowOpenDelay, overlay.HoverSlowOpenFloor)
	}
	return d
}

func resolveSlowWarmDelay(c *ui.Context, d time.Duration) time.Duration {
	if d == 0 {
		return overlay.HoverDelay(c, hovercard.SlowWarmDelay, overlay.HoverPreviewFloor)
	}
	return d
}

func hoverIndexedKey(kind, name string, index int) string {
	return "hc-" + kind + "-" + strconv.Itoa(index) + "-" + name
}

// SessionHoverCard attaches a slow, interactive session intelligence card to
// anchor. Call it immediately after building a keyed navigation row element.
// Key sibling overlays by row ID before building each card. A nil Scope keeps
// the card independent of sibling handoff and shared dismissal.
func SessionHoverCard(c *ui.Context, anchor ui.Element, o SessionHoverCardOptions) ui.Element {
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
	return hovercard.HoverCard(c, anchor, hovercard.Options{
		ID:           o.ID,
		Scope:        o.Scope,
		Placement:    o.Placement.toHoverCard(),
		Width:        width,
		MaxHeight:    maxHeight,
		OpenDelay:    resolveSlowOpenDelay(c, o.OpenDelay),
		WarmDelay:    resolveSlowWarmDelay(c, o.WarmDelay),
		Label:        label,
		Interactive:  interactive,
		Disabled:     o.Disabled,
		ReduceMotion: o.ReduceMotion,
	}, func() {
		SessionHoverCardContent(c, o)
	})
}

// SessionHoverCardContent renders the three-section body of a session
// intelligence card (identity and status, caller-ordered metadata fields, and
// background worker digest with an optional family panel link). It can be used
// directly inside settings previews or custom overlays.
func SessionHoverCardContent(c *ui.Context, o SessionHoverCardOptions) ui.Element {
	tok := theme.TokensOf(c)
	unread := status.SessionHasUnread(o.Status.Tone, o.Status.Unread)

	return ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
		// Section 1: Identity, runtime kind, and complete execution status.
		ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).AlignItems(ui.Center).Children(func() {
				if o.ProgramIcon != nil {
					iconColor := tok.Text.Secondary
					if unread {
						iconColor = status.SessionUnreadInk(c.Theme(), o.Status.Saturation)
					}
					ui.Icon(c, o.ProgramIcon).Size(theme.IconDefault, theme.IconDefault).Shrink(0).TextColor(iconColor).AccessHidden(true)
				} else if o.Program != "" {
					status.SessionProgramTag(c, o.Program, unread)
				}
				if o.WorktreeBranch != "" {
					status.SessionWorktreeBadge(c, status.SessionWorktreeOptions{Branch: o.WorktreeBranch})
				}
				ui.Text(c, o.Title).Grow(1).MinWidth(0).
					FontSize(tok.Typography.Body).FontWeight(600).LineHeight(1.32).
					TextColor(tok.Text.Primary).MaxLines(2).Selectable()
				if o.Runtime != "" {
					status.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: o.Runtime})
				}
			})

			statusOpts := o.Status
			statusOpts.ReduceMotion = statusOpts.ReduceMotion || o.ReduceMotion
			if statusOpts.QueuePaused {
				statusOpts.ReservePauseSlot = true
			}
			summary := o.StatusSummary
			if summary == "" {
				tone := statusOpts.Tone
				if tone == status.SessionIdle && statusOpts.Unread {
					tone = status.SessionUnread
				}
				summary = status.SessionStatusText(c, tone)
				if unread && tone != status.SessionUnread {
					summary = i18n.Text(c, "sessionWithUnread", map[string]any{"status": summary})
				}
				if statusOpts.QueuePaused {
					summary = i18n.Text(c, "sessionWithQueuePaused", map[string]any{"status": summary})
				}
			}
			ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).AlignItems(ui.Center).Children(func() {
				status.SessionStatusDot(c, statusOpts)
				ui.Text(c, summary).Grow(1).MinWidth(0).
					FontSize(tok.Typography.Caption).LineHeight(1.4).
					TextColor(tok.Text.Secondary).Selectable()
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
			divider.Divider(c, divider.Options{Decorative: true})
			ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
				for i, f := range o.Fields {
					if f.Value == "" {
						continue
					}
					key := f.ID
					if key == "" {
						key = f.Label
					}
					c.Key(hoverIndexedKey("field", key, i))
					ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).AlignItems(ui.Center).Children(func() {
						ui.Row(c).Shrink(0).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
							if f.Icon != nil {
								ui.Icon(c, f.Icon).Size(13, 13).Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
							}
							ui.Text(c, f.Label).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
						})
						valColor := tok.Text.Primary
						if f.Muted {
							valColor = tok.Text.Secondary
						}
						val := ui.Text(c, f.Value).Grow(1).MinWidth(0).
							FontSize(tok.Typography.Caption).FontFeatures("tnum").
							TextColor(valColor).TextAlign(ui.End).SingleLine().Ellipsis("…").Selectable()
						if f.Monospace {
							val.Font(tok.Typography.MonoFont)
						}
					})
				}
			})
		}

		// Section 3: Background worker digest and sole interactive family link.
		hasWorkers := len(o.Workers) > 0 || o.ActiveWorkers > 0 || o.FamilyWorkers > 0
		if hasWorkers || o.OnOpenFamily != nil {
			divider.Divider(c, divider.Options{Decorative: true})
			ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
				if hasWorkers {
					ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
						ui.Text(c, i18n.Text(c, "sessionHoverWorkersHeading", nil)).
							Grow(1).MinWidth(0).FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Secondary).SingleLine()
						if o.ActiveWorkers > 0 {
							status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{
								Count: o.ActiveWorkers,
								Tone:  status.SessionWorkerActive,
							})
						}
						if o.FamilyWorkers > 0 {
							status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{
								Count: o.FamilyWorkers,
								Tone:  status.SessionWorkerFamily,
							})
						}
					})
					if len(o.Workers) > 0 {
						shown := min(len(o.Workers), sessionHoverMaxWorkers)
						ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
							for i := range shown {
								w := o.Workers[i]
								key := w.ID
								if key == "" {
									key = w.Title
								}
								c.Key(hoverIndexedKey("worker", key, i))
								ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
									status.SessionStatusDot(c, status.SessionStatusOptions{
										Tone:         w.Tone,
										ReduceMotion: o.ReduceMotion,
									})
									ui.Text(c, w.Title).Grow(1).MinWidth(0).
										FontSize(tok.Typography.Caption).TextColor(tok.Text.Primary).
										SingleLine().Ellipsis("…").Selectable()
									if w.Detail != "" {
										ui.Text(c, w.Detail).Shrink(0).
											FontSize(tok.Typography.Micro).FontFeatures("tnum").
											TextColor(tok.Text.Muted).SingleLine()
									}
									if w.Runtime != "" {
										status.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: w.Runtime})
									}
								})
							}
							if extra := len(o.Workers) - shown; extra > 0 {
								ui.Text(c, i18n.Text(c, "sessionHoverWorkersMore", map[string]any{"count": extra})).
									FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted)
							}
						})
					}
				}

				if o.OnOpenFamily != nil {
					actionLabel := o.OpenFamilyLabel
					if actionLabel == "" {
						actionLabel = i18n.Text(c, "sessionHoverOpenFamily", nil)
					}
					c.Key("open-family")
					action := button.StyleButton(c, ui.ButtonBase(c), button.Style{
						Variant:      button.Quiet,
						Size:         button.Small,
						ReduceMotion: o.ReduceMotion,
					}).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Label(actionLabel)
					action.Children(func() {
						ui.Row(c).MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, icons.Layers()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(tok.Action.InlineText).AccessHidden(true)
							ui.Text(c, actionLabel).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Action.InlineText).SingleLine().Ellipsis("…").AccessHidden(true)
						})
						chevron := icons.ChevronRight()
						if c.Direction() == ui.RightToLeft {
							chevron = icons.ChevronLeft()
						}
						ui.Icon(c, chevron).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
					}).OnClick(func() {
						if o.Scope != nil {
							o.Scope.Close()
						}
						o.OnOpenFamily()
					})
				}
			})
		}
	})
}
