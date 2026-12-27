package sidebar

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
)

// SessionHoverField describes one configurable metadata row rendered inside
// SessionHoverCard. Callers own field order and visibility.
type SessionHoverField struct {
	// ID uniquely identifies the metadata field row within the hover card.
	ID string
	// Label is the field key caption displayed beside Value.
	Label string
	// Value is the formatted field value; rows with an empty Value are omitted.
	Value string
	// Icon optionally renders a leading glyph beside Label.
	Icon *ui.SVG
	// Monospace renders Value in the theme's monospace font family.
	Monospace bool
	// Muted softens Value to muted foreground ink instead of primary text.
	Muted bool
}

// SessionHoverWorker summarizes one active or recent subagent inside
// SessionHoverCard.
type SessionHoverWorker struct {
	// ID uniquely identifies the worker entry inside the hover card.
	ID string
	// Title is the short worker title or role label.
	Title string
	// Runtime identifies whether the worker runs as an agent or CLI runtime.
	Runtime session.RuntimeKind
	// Tone selects the worker's semantic status dot color and motion.
	Tone session.Tone
	// Detail supplies optional trailing status text for the worker row.
	Detail string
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
// OnOpenFamily opens the collaboration panel. Management actions such as
// pin, rename, or archive remain on the row context menu.
type SessionHoverCardOptions struct {
	// ID uniquely identifies the hover card within Scope.
	ID string
	// Scope coordinates handoff and single-open exclusion across sibling hover cards; nil keeps this card independent.
	Scope *hovercard.Scope
	// Placement sets the preferred popup placement; zero defaults to hovercard.EndStart.
	Placement hovercard.Placement
	// Width sets the card width in DIP; non-positive values default to 352 DIP.
	Width float32
	// MaxHeight caps the card height in DIP with internal scrolling. Non-positive values default to 576 DIP.
	MaxHeight float32
	// OpenDelay overrides the slow initial hover delay before opening; zero uses the slow default floor.
	OpenDelay time.Duration
	// WarmDelay overrides the handoff delay when another card in Scope is already open; zero uses the warm default.
	WarmDelay time.Duration
	// SuppressPreview suppresses hover-card opening (for example while dragging
	// or when the user disables previews) and dismisses an open card. It combines
	// with the anchor's effective disabled state and is ignored by
	// [SessionHoverCardContent].
	SuppressPreview prop.Bool
	// Program is the optional provider or program label shown in the card header.
	Program prop.Text
	// ProgramIcon optionally supplies the provider or program SVG shown in the card header.
	ProgramIcon func() *ui.SVG
	// Title is the session title displayed prominently in the card header.
	Title prop.Text
	// Runtime supplies the session's runtime kind badge shown in the header.
	Runtime func() session.RuntimeKind
	// Status supplies the session's live execution status dot configuration.
	Status func() SessionStatus
	// StatusSummary supplies optional human-readable status detail text below the header.
	StatusSummary prop.Text
	// WorktreeBranch optionally displays the session's Git worktree branch badge.
	WorktreeBranch prop.Text
	// Fields supplies ordered metadata rows rendered in the card body; entries with empty Value are omitted.
	Fields func() []SessionHoverField
	// Workers supplies active or recent subagents. The card displays up to four rows.
	Workers func() []SessionHoverWorker
	// ActiveWorkers reports the number of currently active subagents.
	ActiveWorkers prop.Int
	// FamilyWorkers reports the cumulative number of subagents, including active ones.
	FamilyWorkers prop.Int
	// OpenFamilyLabel optionally overrides the default localized label on the open-family button.
	OpenFamilyLabel prop.Text
	// OnOpenFamily opens the collaboration panel for this session. Nil hides the action.
	OnOpenFamily func()
}

const (
	sessionHoverDefaultWidth     float32 = 352
	sessionHoverDefaultMaxHeight float32 = 576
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
		if o.Scope == nil {
			o.Scope = new(hovercard.Scope)
		}
	}
	var tokens ui.Reader[*theme.Tokens]
	var rtl ui.Reader[bool]
	if anchor.Valid() {
		tokens = paintutil.ObserveTheme(anchor)
		rtl = mount.WatchRTL(ui.Current(), anchor)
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
		func() { sessionHoverCardContent(o, tokens, rtl) },
	)
}

func readSessionStatus(fn func() SessionStatus) SessionStatus {
	if fn == nil {
		return SessionStatus{}
	}
	return fn()
}

func readSessionRuntime(fn func() session.RuntimeKind) session.RuntimeKind {
	if fn == nil {
		return ""
	}
	return fn()
}

func readIntFunc(fn func() int) int { return prop.ReadInt(fn) }

// SessionHoverCardContent renders the three-section body of a session
// intelligence card (identity and status, caller-ordered metadata fields, and
// subagent summary with an optional collaboration link). It can be used
// directly inside settings previews or custom overlays.
func SessionHoverCardContent(o SessionHoverCardOptions) ui.Element {
	return sessionHoverCardContent(o, nil, nil)
}

func sessionHoverCardContent(o SessionHoverCardOptions, tokens ui.Reader[*theme.Tokens], rtl ui.Reader[bool]) ui.Element {
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl))
	if tokens == nil {
		tokens = paintutil.ObserveTheme(root)
	}
	if rtl == nil {
		rtl = mount.WatchRTL(ui.Current(), root)
	}
	root.Children(func() {
		ui.Dynamic(func() {
			tok := *tokens.Get()
			active := prop.ReadInt(o.ActiveWorkers)
			st := readSessionStatus(o.Status).withActiveWorkers(active)
			unread := session.HasUnread(st.Tone, st.Unread)

			renderSessionHoverHeader(tok, o, st, unread)
		})
		if o.Fields != nil {
			ui.Dynamic(func() {
				renderSessionHoverFields(*tokens.Get(), o.Fields())
			})
		}
		mountSessionWorkers(tokens, rtl, o)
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
					iconColor = session.UnreadInk(&tok, statusOpts.Saturation)
				}
				ui.Icon(progIcon).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.NoShrink(true), s.TextColor(iconColor)).AccessHidden(true)
			} else if program != "" {
				session.ProgramTag(program, unread)
			}
			if worktreeBranch != "" {
				session.WorktreeBadge(worktreeBranch, session.WorktreeOptions{})
			}
			ui.Text(title).Style(s.Grow(1), s.MinWidth(0), s.FontSize(tok.Typography.Body), s.FontWeight(600), s.LineHeight(1.32), s.TextColor(tok.Text.Primary), s.MaxLines(2)).Selectable().TooltipTruncated()
			if runtimeKind != "" {
				session.RuntimeTag(func() session.RuntimeKind { return runtimeKind }, session.RuntimeOptions{})
			}
		})

		if statusOpts.QueuePaused {
			statusOpts.ReservePauseSlot = true
		}
		showMark := statusOpts.Semantics != session.DotMinimal || statusOpts.QueuePaused || !statuscore.Tone(statusOpts.Tone).MinimalBlank()
		summary := prop.ReadText(o.StatusSummary)
		if summary == "" {
			tone := statusOpts.Tone
			if tone == session.Idle && statusOpts.Unread {
				tone = session.Unread
			}
			useLabel := !showMark && statusOpts.Label != ""
			if useLabel {
				summary = statusOpts.Label
			} else {
				summary = session.StatusText(tone)
			}
			if unread && (tone != session.Unread || useLabel) {
				summary = i18n.Text("sessionWithUnread", map[string]any{"status": summary})
			}
			if statusOpts.QueuePaused {
				summary = i18n.Text("sessionWithQueuePaused", map[string]any{"status": summary})
			}
		}
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.Align(s.Center)).Children(func() {
			if showMark {
				session.StatusDot(func() session.Tone { return statusOpts.Tone }, session.StatusOptions{
					Unread:           prop.Flag(statusOpts.Unread),
					QueuePaused:      prop.Flag(statusOpts.QueuePaused),
					ReservePauseSlot: statusOpts.ReservePauseSlot,
					Semantics:        statusOpts.Semantics,
					Saturation:       statusOpts.Saturation,
					Label:            prop.Str(statusOpts.Label),
				})
			}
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
				ui.Row().Style(s.NoShrink(true), s.MaxWidth(s.Percent(48)), s.Gap(theme.SpaceMicro), s.Align(s.Center)).Children(func() {
					if f.Icon != nil {
						ui.Icon(f.Icon).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), s.TextColor(tok.Text.Muted)).AccessHidden(true)
					}
					ui.Text(f.Label).Style(s.MinWidth(0), s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted), s.SingleLine(true)).TooltipTruncated()
				})
				valColor := tok.Text.Primary
				if f.Muted {
					valColor = tok.Text.Secondary
				}
				val := ui.Text(f.Value).Style(s.Grow(1), s.MinWidth(0), s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(valColor), s.TextAlign(s.End), s.SingleLine(true), s.Ellipsis("…")).Selectable().TooltipTruncated()
				if f.Monospace {
					val.Style(s.Font(tok.Typography.MonoFont))
				}
			})
		}
	})
}

func sessionHoverCount(tok theme.Tokens, caption string, count int, tone session.WorkerBadgeTone) {
	if count <= 0 {
		return
	}
	ui.Row().Style(s.NoShrink(true), s.Gap(theme.SpaceMicro), s.Align(s.Center)).Children(func() {
		// The badge already announces the count and its meaning.
		ui.Text(caption).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Secondary), s.SingleLine(true)).AccessHidden(true)
		session.WorkerBadge(count, session.WorkerBadgeOptions{Tone: func() session.WorkerBadgeTone { return tone }})
	})
}

func mountSessionWorkers(tokens ui.Reader[*theme.Tokens], rtl ui.Reader[bool], o SessionHoverCardOptions) {
	summary := func() {
		tok := *tokens.Get()
		var workers []SessionHoverWorker
		if o.Workers != nil {
			workers = o.Workers()
		}
		activeWorkers, familyWorkers := prop.ReadInt(o.ActiveWorkers), prop.ReadInt(o.FamilyWorkers)
		if len(workers) == 0 && activeWorkers <= 0 && familyWorkers <= 0 {
			return
		}
		if o.OnOpenFamily == nil {
			divider.Divider(divider.Options{Decorative: true})
		}
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl), s.Align(s.Center)).Children(func() {
				ui.Text(i18n.Text("sessionHoverWorkersHeading", nil)).
					Style(s.Grow(1), s.MinWidth(0), s.FontSize(tok.Typography.Caption), s.FontWeight(600), s.TextColor(tok.Text.Primary), s.SingleLine(true))
				sessionHoverCount(tok, i18n.Text("sessionHoverWorkersActive", nil), activeWorkers, session.WorkerActive)
				sessionHoverCount(tok, i18n.Text("sessionHoverWorkersTotal", nil), familyWorkers, session.WorkerFamily)
			})
			if len(workers) > 0 {
				shown := min(len(workers), sessionHoverMaxWorkers)
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
					for i := range shown {
						w := workers[i]
						ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Center)).Children(func() {
							tone := w.Tone
							session.StatusDot(func() session.Tone { return tone }, session.StatusOptions{})
							ui.Text(w.Title).Style(s.Grow(1), s.MinWidth(0), s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.Ellipsis("…")).Selectable().TooltipTruncated()
							if w.Detail != "" {
								ui.Text(w.Detail).Style(s.NoShrink(true), s.MaxWidth(s.Percent(40)), s.FontSize(tok.Typography.Micro), s.FontFeatures("tnum"), s.TextColor(tok.Text.Secondary), s.SingleLine(true)).TooltipTruncated()
							}
							if w.Runtime != "" {
								rt := w.Runtime
								session.RuntimeTag(func() session.RuntimeKind { return rt }, session.RuntimeOptions{})
							}
						})
					}
					if extra := len(workers) - shown; extra > 0 {
						ui.Text(i18n.Text("sessionHoverWorkersMore", map[string]any{"count": extra})).
							Style(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted))
					}
				})
			}
		})
	}
	if o.OnOpenFamily == nil {
		ui.Dynamic(summary)
		return
	}
	divider.Divider(divider.Options{Decorative: true})
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
		ui.Dynamic(summary)
		actionLabel := func() string {
			if label := prop.ReadText(o.OpenFamilyLabel); label != "" {
				return label
			}
			return i18n.Text("sessionHoverOpenFamily", nil)
		}
		inlineText := func() s.Color { return tokens.Get().Action.InlineText }
		captionSize := func() float32 { return tokens.Get().Typography.Caption }
		mutedInk := func() s.Color { return tokens.Get().Text.Muted }
		button.Button(actionLabel, button.Options{
			Style: button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			},
			Content: func() {
				ui.Row().Style(s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Center)).Children(func() {
					ui.Icon(icons.Users()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), s.TextColor(inlineText)).AccessHidden(true)
					ui.Text(actionLabel).Style(s.FontSize(captionSize), s.FontWeight(500), s.TextColor(inlineText), s.SingleLine(true), s.Ellipsis("…")).AccessHidden(true)
				})
				chevronIcon := func() *ui.SVG {
					if rtl.Get() {
						return icons.ChevronLeft()
					}
					return icons.ChevronRight()
				}
				ui.Icon(chevronIcon).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.NoShrink(true), s.TextColor(mutedInk)).AccessHidden(true)
			},
		}).Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).OnClick(func() {
			if o.Scope != nil {
				o.Scope.Dismiss()
			}
			o.OnOpenFamily()
		})
	})
}
