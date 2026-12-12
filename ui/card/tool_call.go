package card

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ToolCallStyle controls how a settled resting ToolCall row frames itself.
// Running, attention, failed, action-bearing, compaction-field and expanded
// rows always retain their frame.
type ToolCallStyle uint8

const (
	// ToolCallQuiet blends settled rows into surrounding prose without a resting
	// outline. Hover or keyboard focus reveals the disclosure target.
	ToolCallQuiet ToolCallStyle = iota
	// ToolCallSoft adds a subtle surface tint and hairline. OLED keeps the face black.
	ToolCallSoft
	// ToolCallOutlined keeps a crisp resting outline around every card.
	ToolCallOutlined
)

// ToolCallDiffStats supplies read-only line addition and deletion counts
// displayed inline beside the summary text (for example "+24" or "+1 −1").
// Non-positive counts are omitted individually; a nil pointer renders nothing.
type ToolCallDiffStats struct {
	Added, Deleted int
}

// ToolCallAction describes a compact icon button revealed in place over the
// settled status-dot slot when a ToolCall header is hovered or focused (for
// example, opening a file diff or jumping to a destination workspace view).
// At rest the slot renders the normal status indicator so sibling rows keep
// one aligned status column without extra trailing chrome.
type ToolCallAction struct {
	Icon        *ui.SVG
	Label       string
	Description string
	Tooltip     string
	OnClick     func()
}

// ToolIconTone selects an opt-in category accent for resting tool-card icons.
// Set ToolCallOptions.IconTint to override the appearance tint for the category.
type ToolIconTone uint8

const (
	ToolIconNeutral ToolIconTone = iota
	ToolIconInspect
	ToolIconMutate
	ToolIconExecute
	ToolIconThink
	ToolIconTeal
	ToolIconSand
	ToolIconIndigo
	ToolIconMoss
)

// ToolIconTones returns the curated chromatic icon tones in display order.
// Hosts can pair these with ToolIconNeutral ("no tint") in settings pickers.
func ToolIconTones() []ToolIconTone {
	return []ToolIconTone{
		ToolIconInspect,
		ToolIconMutate,
		ToolIconExecute,
		ToolIconThink,
		ToolIconTeal,
		ToolIconSand,
		ToolIconIndigo,
		ToolIconMoss,
	}
}

func toolIconColorFromTokens(tok theme.Tokens, tone ToolIconTone) s.Color {
	accent := tok.Accent
	switch tone {
	case ToolIconInspect:
		return accent.Blue.Mark
	case ToolIconMutate:
		return accent.Brand.Mark
	case ToolIconExecute:
		return accent.Green.Mark
	case ToolIconThink:
		return accent.Purple.Mark
	case ToolIconTeal:
		return accent.Teal.Mark
	case ToolIconSand:
		return accent.Amber.Mark
	case ToolIconIndigo:
		return accent.Indigo.Mark
	case ToolIconMoss:
		// Keep moss a yellow-green distinct from execution green and sand.
		return accent.Green.Mark.Mix(accent.Amber.Mark, .45)
	default:
		return s.Color{}
	}
}

// ToolIconColor returns a theme-aware vivid (100%) base tint for a ToolIconTone.
func ToolIconColor(t *ui.Theme, tone ToolIconTone) s.Color {
	if t == nil {
		return s.Color{}
	}
	return toolIconColorFromTokens(theme.TokensFor(t), tone)
}

// ToolIconTintForTokens resolves the category ink against tok without
// accessing a window context.
func ToolIconTintForTokens(tok theme.Tokens, tone ToolIconTone, tint theme.Tint) s.Color {
	return toolIconTint(tok, tone, tint)
}

// ToolIconTint resolves the category ink against the active window appearance,
// or the default theme tokens when called outside a window.
func ToolIconTint(tone ToolIconTone, tint theme.Tint) s.Color {
	if mount.CurrentOrNil() != nil {
		return toolIconTint(*theme.TokensOf().Get(), tone, tint)
	}
	return toolIconTint(theme.TokensFor(nil), tone, tint)
}

func toolIconTint(tok theme.Tokens, tone ToolIconTone, tint theme.Tint) s.Color {
	base := toolIconColorFromTokens(tok, tone)
	if base.A == 0 {
		return s.Color{}
	}
	return tok.TintColor(base, tok.Text.Tertiary, tint)
}

var (
	toolCallHoverMotion   = ui.Animation{Duration: theme.DurationFast}
	toolCallChevronMotion = ui.Animation{Duration: theme.DurationNormal, Ease: ui.CubicBezier(.22, .68, .28, 1)}
	toolCallDetailMotion  = ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.CubicBezier(.22, .68, .28, 1)}
)

// ToolCallOptions describes a single invocation. All displayed strings are
// caller-localized. Reactive *Func overrides take precedence over their static
// counterparts and never fall back to static values when returning nil.
// Busy enables a small activity marker; Attention tints a blocking pending
// decision with warning emphasis; SoftAttention marks a deferrable or optional
// pending decision with neutral card framing, a quiet neutral status pill, and
// a subdued amber indicator dot. Succeeded presents a settled result with a
// quiet gray session dot. Status supplies its accessible description and hover
// text; CompactStatus optionally supplies a complete shorter badge label for
// narrow rows before compressing the tool title.
// HideStatusText leaves Status available to hover and assistive technology.
// NameWidth sets the preferred tool-name column in DIP (default 92). Supply
// the same width to adjacent calls to align their summaries. Narrow rows
// compress summary first, then release NameWidth padding or degrade the title
// to icon-only before truncating the status badge or elapsed readout.
// ResultMark optionally provides a 16-DIP decorative mark for a successful
// invocation, such as a segmented plan-progress ring.
// StatusIcon optionally overrides the symbol for a non-successful idle call.
// The default dots use the session idle, waiting and error appearances.
// IconColor optionally tints the leading tool icon on resting and running cards.
// Set BusyIconAccent to switch active running icons to the info accent instead;
// attention and failure states retain their status colors, RetryField keeps its
// neutral wait treatment, and expanded ToolGroup headers yield running visuals
// to their visible child rows.
// StatusColor optionally tints the status text and idle mark, for example
// for an explicit approval or denial.
// Attention and failure retain their theme colors.
// Elapsed is formatted by the caller and can be omitted while unknown.
type ToolCallOptions struct {
	// ExpandedFunc optionally supplies the disclosure signal reactively when
	// non-nil, overriding the expanded argument passed to ToolCall or
	// ToolCallHeader. Returning nil disables disclosure.
	ExpandedFunc func() *ui.Signal[bool]

	Name        string
	NameFunc    func() string
	Summary     string
	SummaryFunc func() string
	Status      string
	StatusFunc  func() string
	Elapsed     string
	ElapsedFunc func() string

	// CompactStatus optionally provides a complete shorter status label used on
	// narrow rows when full Status would clip or crowd the header. Hover text
	// and accessible labels always retain the full Status.
	CompactStatus     string
	CompactStatusFunc func() string
	// ExpandedSummary replaces the visible header summary while reading the detail.
	// The disclosure keeps the original summary in its accessible name.
	ExpandedSummary     string
	ExpandedSummaryFunc func() string
	// OnOpenSummary, when non-nil, renders the visible summary text as an
	// independently clickable, keyboard-focusable link-toned target while
	// keeping the rest of the header row as the disclosure trigger.
	OnOpenSummary     func()
	OnOpenSummaryFunc func() func()
	// OpenSummaryLabel optionally supplies the accessible label and hover
	// tooltip for the clickable summary target when OnOpenSummary is set.
	// When empty, the visible summary text is used.
	OpenSummaryLabel     string
	OpenSummaryLabelFunc func() string
	// DiffStats optionally displays read-only inline addition and deletion
	// counts immediately beside the summary text.
	DiffStats     *ToolCallDiffStats
	DiffStatsFunc func() *ToolCallDiffStats
	// TrailingAction optionally mounts a compact icon button in place over the
	// settled status-dot slot, revealed on header hover or keyboard focus while
	// keeping resting rows aligned as a single quiet column of status dots
	// without shifting layout.
	TrailingAction     *ToolCallAction
	TrailingActionFunc func() *ToolCallAction
	// HeaderMetadata renders passive information before the fixed status and disclosure slots.
	HeaderMetadata     func()
	HeaderMetadataFunc func() func()

	NameWidth       float32
	NameWidthFunc   func() float32
	Icon            *ui.SVG
	IconFunc        func() *ui.SVG
	StatusIcon      *ui.SVG
	StatusIconFunc  func() *ui.SVG
	IconColor       s.Color
	IconColorFunc   func() s.Color
	StatusColor     s.Color
	StatusColorFunc func() s.Color
	IconTone        ToolIconTone
	IconToneFunc    func() ToolIconTone
	IconTint        theme.Tint
	IconTintFunc    func() theme.Tint

	// BusyIconAccent switches the leading tool icon to the info running accent
	// whenever the header renders active running visuals (Busy is true, excluding
	// RetryField's neutral wait treatment and expanded ToolGroup headers whose
	// visible child rows own running chrome), overriding IconColor. When false
	// (the default), a non-zero IconColor keeps its category tint while running,
	// while monochrome icons (zero IconColor) still use the info accent.
	// Attention and Failed always retain their status tints.
	BusyIconAccent     bool
	BusyIconAccentFunc func() bool
	Busy               bool
	BusyFunc           func() bool
	Attention          bool
	AttentionFunc      func() bool
	SoftAttention      bool
	SoftAttentionFunc  func() bool
	Failed             bool
	FailedFunc         func() bool
	Succeeded          bool
	SucceededFunc      func() bool
	HideStatusText     bool
	HideStatusTextFunc func() bool
	// AttentionFrame applies warning framing while preserving the header execution status.
	AttentionFrame     bool
	AttentionFrameFunc func() bool
	// ActivityMarkerOnly suppresses the ordinary animated outline around a
	// running call. The status spinner still identifies the active row.
	ActivityMarkerOnly     bool
	ActivityMarkerOnlyFunc func() bool
	// Disabled makes the card and its interactive slots unavailable.
	Disabled     bool
	DisabledFunc func() bool
	// ReduceMotion disables animated transitions on this invocation in
	// addition to the system reduce-motion preference.
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// CompactionField gives the disclosure the pixel surface used for context compaction.
	CompactionField     bool
	CompactionFieldFunc func() bool
	// RecapBeam gives a generating conversation recap a narrow light along the lower header edge.
	RecapBeam     bool
	RecapBeamFunc func() bool
	// RetryField paints a continuous neutral pixel sweep across the busy header.
	RetryField     bool
	RetryFieldFunc func() bool
	// Style controls resting framing for settled rows (ToolCallQuiet default).
	Style     ToolCallStyle
	StyleFunc func() ToolCallStyle

	Detail         func()
	DetailFunc     func() func()
	Actions        func()
	ActionsFunc    func() func()
	ResultMark     func()
	ResultMarkFunc func() func()
}

func resolveCallSurfaceColor(tok theme.Tokens, role cardcore.CallSurfaceRole) s.Color {
	switch role {
	case cardcore.SurfaceSubtle:
		return tok.Surface.Subtle
	case cardcore.SurfaceBase:
		return tok.Surface.Base
	case cardcore.SurfaceWarning:
		return tok.Status.Warning.Surface
	case cardcore.SurfaceDanger:
		return tok.Status.Danger.Surface
	default:
		return s.Color{}
	}
}

func resolveCallBorderColor(tok theme.Tokens, role cardcore.CallBorderRole) s.Color {
	switch role {
	case cardcore.BorderHairline:
		return tok.Border.Hairline
	case cardcore.BorderSubtle:
		return tok.Border.Subtle
	case cardcore.BorderBase:
		return tok.Border.Base
	case cardcore.BorderWarning:
		return tok.Status.Warning.Border
	case cardcore.BorderDanger:
		return tok.Status.Danger.Border
	default:
		return s.Color{}
	}
}

// ToolCall renders one disclosure row. Keep expanded with the invocation so
// streaming content and result updates preserve the reader's choice. Actions
// stay visible while folded. The caller owns execution, timing and approvals.
func ToolCall(expanded *ui.Signal[bool], o ToolCallOptions) ui.Element {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	var (
		rawExpandedVersioned ui.Reader[mount.Owner[*ui.Signal[bool]]]
		rawExpandedReader    ui.Reader[*ui.Signal[bool]]
		actionOwnerVersioned ui.Reader[mount.Owner[actionOwnerKey]]
	)
	if o.ExpandedFunc != nil {
		rawExpandedVersioned = mount.TrackOwner(o.ExpandedFunc)
		rawExpandedReader = ui.NewMemo(func() *ui.Signal[bool] { return rawExpandedVersioned.Get().Value })
		actionOwnerVersioned = mount.TrackOwner(func() actionOwnerKey {
			return actionOwnerKey{exp: rawExpandedVersioned.Get().Value}
		})
	} else {
		rawExpandedVersioned = mount.StaticOwner(expanded)
		rawExpandedReader = ui.NewSignal(expanded)
		actionOwnerVersioned = mount.StaticOwner(actionOwnerKey{exp: expanded})
	}

	readDetail, detailDyn := readers.SlotSource(o.Detail, o.DetailFunc)
	readActions, actionsDyn := readers.SlotSource(o.Actions, o.ActionsFunc)
	readStyle, _ := readers.Option(o.Style, o.StyleFunc)
	readBusy, _ := readers.Option(o.Busy, o.BusyFunc)
	readSoftAttention, _ := readers.Option(o.SoftAttention, o.SoftAttentionFunc)
	readAttention, _ := readers.Option(o.Attention, o.AttentionFunc)
	readAttentionFrame, _ := readers.Option(o.AttentionFrame, o.AttentionFrameFunc)
	readFailed, _ := readers.Option(o.Failed, o.FailedFunc)
	readCompactionField, _ := readers.Option(o.CompactionField, o.CompactionFieldFunc)
	readRecapBeam, _ := readers.Option(o.RecapBeam, o.RecapBeamFunc)
	readRetryField, _ := readers.Option(o.RetryField, o.RetryFieldFunc)
	readActivityMarkerOnly, _ := readers.Option(o.ActivityMarkerOnly, o.ActivityMarkerOnlyFunc)
	readOwnDisabled, disOptDyn := readers.Option(o.Disabled, o.DisabledFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	// Disclosure is enabled only while Detail is available.
	disclosureVersioned := mount.TrackOwner(func() *ui.Signal[bool] {
		if readDetail().Build == nil {
			return nil
		}
		return rawExpandedVersioned.Get().Value
	})
	disclosureReader := ui.NewMemo(func() *ui.Signal[bool] {
		return disclosureVersioned.Get().Value
	})
	showingDetailMemo := ui.NewMemo(func() bool {
		if readDetail().Build == nil {
			return false
		}
		exp := rawExpandedReader.Get()
		return exp == nil || exp.Get()
	})

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
	).Role(ui.RoleGroup)
	if disOptDyn {
		root.AccessDisabled(readOwnDisabled)
	} else if o.Disabled {
		root.AccessDisabled(true)
	}

	probe := paintutil.NewHostProbe(false, nil, nil)
	probe.AttachLeaf(root)
	tokens := probe.Tokens()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	inView := root.InView(ui.InViewOptions{})
	ambientPace := motion.PaceOf(motion.CadenceAmbient)
	interactivePace := motion.PaceOf(motion.CadenceInteractive)

	ownDisReader := ui.NewMemo(readOwnDisabled)
	syncDisabled := func() bool {
		return ui.Untrack(readOwnDisabled) || probe.IsDisabledSync()
	}

	env := toolCallActivityEnv{
		c:               c,
		tokens:          tokens,
		reduced:         reduced,
		ownDisabled:     ownDisReader,
		syncDisabled:    syncDisabled,
		inView:          inView,
		winHidden:       winHidden,
		winActive:       winActive,
		ambientPace:     ambientPace,
		interactivePace: interactivePace,
	}

	rootHovered := ui.NewSignal(false).OwnedWrite()
	root.OnHover(func(in bool) {
		if alive && rootHovered.Peek() != in {
			rootHovered.Set(in)
		}
	})

	framePlanMemo := ui.NewMemo(func() cardcore.CallFramePlan {
		tok := tokens.Get()
		return cardcore.ResolveCallFrame(cardcore.CallFrameInput{
			Style:              cardcore.CallStyle(readStyle()),
			Busy:               readBusy(),
			SoftAttention:      readSoftAttention(),
			Attention:          readAttention(),
			AttentionFrame:     readAttentionFrame(),
			Failed:             readFailed(),
			CompactionField:    readCompactionField(),
			RecapBeam:          readRecapBeam(),
			RetryField:         readRetryField(),
			ActivityMarkerOnly: readActivityMarkerOnly(),
			HasDetail:          readDetail().Build != nil,
			ShowingDetail:      showingDetailMemo.Get(),
			HasActions:         readActions().Build != nil,
			Hovered:            rootHovered.Get(),
			Disabled:           ownDisReader.Get(),
			StrokeElevation:    tok.Traits.StrokeElevation,
		})
	})

	root.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		fp := framePlanMemo.Get()
		fill := resolveCallSurfaceColor(*tok, fp.Fill)
		edge := resolveCallBorderColor(*tok, fp.Edge)
		switch {
		case fp.CompositeOverBase:
			fill = theme.Composite(fill, tok.Surface.Base)
		case fp.CompositeOverCanvas:
			fill = theme.Composite(fill, tok.Surface.Canvas)
		}
		fill = tok.RestingSurface(fill)

		var attrs []s.Attr
		if !fp.ShowActivityOutline && fp.OLEDState != cardcore.OLEDNone {
			state := theme.OLEDFrameRest
			switch fp.OLEDState {
			case cardcore.OLEDFocus:
				state = theme.OLEDFrameFocus
			case cardcore.OLEDHover:
				state = theme.OLEDFrameHover
			}
			attrs = append(attrs, tok.OLEDFrameStyle(tok.Radius.Card, state))
		} else {
			attrs = append(attrs,
				s.Radius(tok.Radius.Card),
				s.Background(fill),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(edge),
			)
			if fp.ShowShadow {
				attrs = append(attrs, tok.Shadow.Subtle.Attr())
			} else {
				attrs = append(attrs, s.Shadow(s.BoxShadow{}))
			}
		}
		return s.Of(attrs...)
	}))

	showOutlineMemo := ui.NewMemo(func() bool {
		return framePlanMemo.Get().ShowActivityOutline
	})
	mountToolCallActivityOutline(root, showOutlineMemo, false, env)

	var headTrigger ui.Element
	root.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEscape {
			return false
		}
		if syncDisabled() || winHidden.Peek() {
			return false
		}
		exp := ui.Untrack(disclosureReader.Get)
		if exp == nil || !ui.Untrack(showingDetailMemo.Get) || !exp.Peek() {
			return false
		}
		exp.Set(false)
		if headTrigger.Valid() {
			headTrigger.Focus()
		}
		return true
	})

	mounted := false
	hasStaticOrDynamicDetail := o.Detail != nil || o.DetailFunc != nil
	hasStaticOrDynamicActions := o.Actions != nil || o.ActionsFunc != nil

	root.Children(func() {
		frame := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
		if disOptDyn {
			frame.Disabled(readOwnDisabled)
		} else if o.Disabled {
			frame.Disabled(true)
		}
		frame.Children(func() {
			_, headTrigger = buildToolCallHeader(toolCallHeaderParams{
				hasStateOwner:        true,
				activityOnParent:     false,
				expandedReader:       disclosureReader,
				expandedVersioned:    disclosureVersioned,
				actionOwnerVersioned: actionOwnerVersioned,
				canEverDisclose:      (expanded != nil || o.ExpandedFunc != nil) && hasStaticOrDynamicDetail,
				o:                    o,
				env:                  env,
				ownDisabled:          readOwnDisabled,
				disOptDyn:            disOptDyn,
			})

			if hasStaticOrDynamicDetail {
				detail := ui.Column().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Overflow(s.Clip),
					s.Dynamic(func() s.Attr {
						if !showingDetailMemo.Get() {
							return s.Of(s.BorderWidth(0), s.Padding(0), s.Background(s.Transparent), s.Radius(0))
						}
						tok := tokens.Get()
						fp := framePlanMemo.Get()
						divider := resolveCallBorderColor(*tok, fp.Divider)
						radAttr := s.Radius(0)
						if readActions().Build == nil {
							innerR := theme.NestedRadius(tok.Radius.Card, theme.BorderWidthBase)
							radAttr = s.Radius(0, 0, innerR, innerR)
						}
						return s.Of(
							s.BorderWidth(1, 0, 0, 0),
							s.BorderColor(divider),
							s.Background(tok.Surface.Inset),
							s.Padding(10, 12, 12),
							radAttr,
						)
					}),
				)

				detail.Children(func() {
					ui.Show(showingDetailMemo.Get, func() {
						initP := float32(1)
						pendingEnter := false
						if mounted && !env.reduced.Peek() && !env.syncDisabled() && !winHidden.Peek() {
							initP = 0
							if !winActive.Peek() {
								pendingEnter = true
							}
						}
						enterAnim := ui.NewAnimated(initP, toolCallDetailMotion)
						ui.OnCleanup(enterAnim.Stop)
						bodyAlive := true
						ui.OnCleanup(func() { bodyAlive = false })
						enterDisWatch := newSyncDisableWatcher(
							&bodyAlive,
							func() bool { return pendingEnter || !ui.Untrack(enterAnim.Settled) },
							env.syncDisabled,
							func() {
								pendingEnter = false
								paintutil.Snap(enterAnim, 1)
							},
						)
						if initP == 0 && !pendingEnter {
							enterAnim.Animate(1, toolCallDetailMotion)
							enterDisWatch.Start()
						}
						type enterWatchIn struct {
							reduced bool
							dis     bool
							hidden  bool
							active  bool
						}
						readers.WatchSnapshot(func() enterWatchIn {
							return enterWatchIn{
								reduced: env.reduced.Get(),
								dis:     ownDisReader.Get(),
								hidden:  winHidden.Get(),
								active:  winActive.Get(),
							}
						}, func(in, _ enterWatchIn) {
							if !bodyAlive {
								return
							}
							if in.reduced || in.dis || in.hidden || env.syncDisabled() {
								pendingEnter = false
								paintutil.Snap(enterAnim, 1)
								return
							}
							if pendingEnter && in.active {
								pendingEnter = false
								enterAnim.Animate(1, toolCallDetailMotion)
								enterDisWatch.Start()
							}
						})
						body := ui.Column().Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Gap(8),
							ui.LivePose(func() s.Transform {
								p := enterAnim.Get()
								if p >= 1 {
									return s.Transform{}
								}
								return s.Transform{Y: -3 * (1 - p)}
							}),
							ui.LiveOpacity(func() float32 {
								p := enterAnim.Get()
								if p >= 1 {
									return 1
								}
								return 0.25 + 0.75*p
							}),
						)
						body.Children(func() {
							mountVersionedSlot(readDetail, detailDyn)
						})
					})
				})
			}

			if hasStaticOrDynamicActions {
				actions := ui.Row().Style(
					s.Width(s.Fill),
					s.Wrap(true),
					s.Justify(s.End),
					s.Gap(6),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						innerR := theme.NestedRadius(tok.Radius.Card, theme.BorderWidthBase)
						if showingDetailMemo.Get() {
							fp := framePlanMemo.Get()
							divider := resolveCallBorderColor(*tok, fp.Divider)
							return s.Of(
								s.Radius(0, 0, innerR, innerR),
								s.BorderWidth(1, 0, 0, 0),
								s.BorderColor(divider),
								s.Padding(8, 12, 10),
							)
						}
						return s.Of(
							s.Radius(0, 0, innerR, innerR),
							s.BorderWidth(0),
							s.Padding(4, 10, 8),
						)
					}),
				).Hidden(func() bool { return readActions().Build == nil })
				actions.Children(func() {
					mountVersionedSlot(readActions, actionsDyn)
				})
			}
		})
	})

	mounted = true
	return root
}
