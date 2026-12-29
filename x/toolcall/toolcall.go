package toolcall

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Style controls how a settled resting ToolCall row frames itself.
// Running, attention, failed, action-bearing, compaction-field and expanded
// rows always retain their frame.
type Style uint8

const (
	// Quiet blends settled rows into surrounding prose without a resting
	// outline. Hover or keyboard focus reveals the disclosure target.
	Quiet Style = iota
	// Soft adds a subtle surface tint and hairline. OLED keeps the face black.
	Soft
	// Outlined keeps a crisp resting outline around every card.
	Outlined
)

// DiffStats supplies read-only line addition and deletion counts
// displayed inline beside the summary text (for example "+24" or "+1 −1").
// Non-positive counts are omitted individually; a nil pointer renders nothing.
type DiffStats struct {
	// Added is the count of added lines; non-positive values are omitted.
	Added int
	// Deleted is the count of deleted lines; non-positive values are omitted.
	Deleted int
}

// Action describes a compact icon button revealed in place over the
// settled status-dot slot when a ToolCall header is hovered or focused (for
// example, opening a file diff or jumping to a destination workspace view).
// At rest the slot renders the normal status indicator so sibling rows keep
// one aligned status column without extra trailing chrome.
type Action struct {
	// Icon is the vector glyph rendered inside the compact trailing icon button.
	Icon *ui.SVG
	// Label supplies the accessible name for the trailing action button.
	Label string
	// Description optionally supplies extra accessible description for the button.
	Description string
	// Tooltip optionally overrides the hover tooltip shown on the action button.
	Tooltip string
	// OnClick runs when the user activates the trailing action button.
	OnClick func()
}

// IconTone selects an opt-in category accent for resting tool-card icons.
// Set Options.IconTint to override the appearance tint for the category.
type IconTone uint8

const (
	// IconNeutral leaves the leading icon untinted in neutral theme ink.
	IconNeutral IconTone = iota
	// IconInspect tints inspection and read-only tool icons.
	IconInspect
	// IconMutate tints editing and file-mutation tool icons.
	IconMutate
	// IconExecute tints command and execution tool icons.
	IconExecute
	// IconThink tints planning and reasoning tool icons.
	IconThink
	// IconTeal selects the teal category accent.
	IconTeal
	// IconSand selects the warm sand category accent.
	IconSand
	// IconIndigo selects the indigo category accent.
	IconIndigo
	// IconMoss selects the yellow-green moss category accent.
	IconMoss
)

// IconTones returns the curated chromatic icon tones in display order.
// Hosts can pair these with IconNeutral ("no tint") in settings pickers.
func IconTones() []IconTone {
	return []IconTone{
		IconInspect,
		IconMutate,
		IconExecute,
		IconThink,
		IconTeal,
		IconSand,
		IconIndigo,
		IconMoss,
	}
}

func resolveTokens(tok *theme.Tokens) *theme.Tokens {
	if tok != nil {
		return tok
	}
	if mount.CurrentOrNil() != nil {
		return theme.TokensOf().Peek()
	}
	return theme.TokensPtrFor(nil)
}

func toolIconColorFromTokens(tok *theme.Tokens, tone IconTone) s.Color {
	accent := tok.Accent
	switch tone {
	case IconInspect:
		return accent.Blue.Mark
	case IconMutate:
		return accent.Brand.Mark
	case IconExecute:
		return accent.Green.Mark
	case IconThink:
		return accent.Purple.Mark
	case IconTeal:
		return accent.Teal.Mark
	case IconSand:
		return accent.Amber.Mark
	case IconIndigo:
		return accent.Indigo.Mark
	case IconMoss:
		// Keep moss a yellow-green distinct from execution green and sand.
		return accent.Green.Mark.Mix(accent.Amber.Mark, .45)
	default:
		return s.Color{}
	}
}

// IconTint resolves the category ink for tone and tint against tok.
// When tok is nil, it falls back to the active window's scoped tokens (or
// default Light tokens outside a window). Pass theme.TintAmount(1) for a vivid
// 100% category accent, or the zero theme.Tint to use tok's default icon tint
// concentration.
func IconTint(tok *theme.Tokens, tone IconTone, tint theme.Tint) s.Color {
	return toolIconTint(resolveTokens(tok), tone, tint)
}

func toolIconTint(tok *theme.Tokens, tone IconTone, tint theme.Tint) s.Color {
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

// Options describes a single invocation. All displayed strings are
// caller-localized via prop.Text (for example prop.Str or a signal getter).
// Disable the card via native Element.Disabled on the returned element or an
// ancestor, and control reduced motion via theme.WithReducedMotion or motion.Adopt.
// Busy adds a quiet accent wash or a brighter stroke and a small activity marker.
// Attention tints a blocking decision with warning emphasis.
// SoftAttention marks a deferrable or optional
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
// neutral wait treatment, and expanded Group headers yield running visuals
// to their visible child rows.
// StatusColor optionally tints the status text and idle mark, for example
// for an explicit approval or denial.
// Attention and failure retain their theme colors.
// Elapsed is formatted by the caller and can be omitted while unknown.
type Options struct {
	// Name supplies the localized tool name displayed in the leading column.
	Name prop.Text
	// Summary supplies the primary single-line description shown in the header.
	Summary prop.Text
	// Status supplies the status label, hover copy, and accessible description.
	Status prop.Text
	// Elapsed supplies optional caller-formatted elapsed duration copy.
	Elapsed prop.Text

	// CompactStatus optionally provides a complete shorter status label used on
	// narrow rows when full Status would clip or crowd the header. Hover text
	// and accessible labels always retain the full Status.
	CompactStatus prop.Text
	// ExpandedSummary replaces the visible header summary while reading the detail.
	// The disclosure keeps the original summary in its accessible name.
	ExpandedSummary prop.Text
	// OnOpenSummary when non-nil renders the visible summary text as an
	// independently clickable, keyboard-focusable link-toned target while
	// keeping the rest of the header row as the disclosure trigger.
	OnOpenSummary func()
	// OpenSummaryLabel optionally supplies the accessible label and hover
	// tooltip for the clickable summary target when OnOpenSummary is set.
	// When empty, the visible summary text is used.
	OpenSummaryLabel prop.Text
	// DiffStats optionally reads inline addition and deletion counts displayed
	// immediately beside the summary text.
	DiffStats func() *DiffStats
	// TrailingAction optionally reads a compact icon button mounted in place
	// over the settled status-dot slot, revealed on header hover or keyboard
	// focus while keeping resting rows aligned as a single quiet column of
	// status dots without shifting layout.
	TrailingAction func() *Action
	// HeaderMetadata renders passive information before the elapsed readout,
	// fixed status slot, and disclosure chevron.
	HeaderMetadata func()

	// NameWidth sets the preferred tool-name column width in DIP; non-positive defaults to 92.
	NameWidth float32
	// Icon optionally renders the leading vector glyph identifying the tool.
	Icon *ui.SVG
	// StatusIcon optionally overrides the non-successful idle status glyph.
	StatusIcon func() *ui.SVG
	// IconColor optionally tints the leading tool icon on resting and running cards.
	// A nil reader or transparent result falls back to IconTone and state colors.
	IconColor func() s.Color
	// StatusColor optionally tints the status text and idle mark when not in warning or failure state.
	StatusColor func() s.Color
	// IconTone selects a curated semantic category accent for the leading tool icon.
	IconTone IconTone
	// IconTint overrides the tint concentration applied to IconTone.
	IconTint theme.Tint

	// BusyIconAccent switches the leading tool icon to the info running accent
	// whenever the header renders active running visuals (Busy is true, excluding
	// RetryField's neutral wait treatment and expanded Group headers whose
	// visible child rows own running chrome), overriding IconColor. When false
	// (the default), a tinted icon keeps its category tint while running,
	// while monochrome icons still use the info accent.
	// Attention and Failed always retain their status tints.
	BusyIconAccent prop.Bool
	// Busy indicates that the tool invocation is actively running.
	Busy prop.Bool
	// Attention applies warning emphasis for a blocking pending decision.
	Attention prop.Bool
	// SoftAttention marks a deferrable pending decision with neutral framing and an amber dot.
	SoftAttention prop.Bool
	// Failed indicates that the tool invocation ended in failure.
	Failed prop.Bool
	// Succeeded marks a settled successful invocation with a quiet neutral session dot.
	Succeeded prop.Bool
	// HideStatusText hides the visible status text while retaining hover and accessible status copy.
	HideStatusText prop.Bool
	// AttentionFrame applies warning framing while preserving the header execution status.
	AttentionFrame prop.Bool
	// ActivityMarkerOnly suppresses the ordinary animated outline around a
	// running call. The status spinner still identifies the active row.
	ActivityMarkerOnly prop.Bool
	// CompactionField gives the disclosure the pixel surface used for context compaction.
	CompactionField prop.Bool
	// RecapBeam gives a generating conversation recap a narrow light along the lower header edge.
	RecapBeam prop.Bool
	// RetryField paints a continuous neutral pixel sweep across the busy header.
	RetryField prop.Bool
	// Style controls resting framing for settled rows (Quiet default).
	Style Style

	// Detail renders the collapsible body content when the card is expanded.
	Detail func()
	// Actions renders a footer that remains visible while the detail is collapsed.
	Actions func()
	// ResultMark optionally renders a 16-DIP decorative mark for a settled successful call.
	ResultMark func()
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

// Keep terminal colors out of pending presentations.
func failureFlag(failed, busy, attention, softAttention prop.Bool) prop.Bool {
	if failed == nil || (busy == nil && attention == nil && softAttention == nil) {
		return failed
	}
	return func() bool {
		return failed() && cardcore.ClassifyOutcome(cardcore.OutcomeInput{
			Busy: prop.ReadBool(busy), Attention: prop.ReadBool(attention),
			SoftAttention: prop.ReadBool(softAttention), Failed: true,
		}) == cardcore.OutcomeFailed
	}
}

// ToolCall renders one disclosure row. Keep expanded with the invocation so
// streaming content and result updates preserve the reader's choice. Actions
// stay visible while folded. The caller owns execution, timing and approvals.
// Disable the card via native Element.Disabled on the returned element or an
// ancestor, and control reduced motion via theme.WithReducedMotion or motion.Adopt.
func ToolCall(expanded *ui.Signal[bool], o Options) ui.Element {
	c := ui.Current()
	alive := true

	failed := o.Failed
	o.Failed = failureFlag(o.Failed, o.Busy, o.Attention, o.SoftAttention)
	hasDetail := o.Detail != nil
	hasActions := o.Actions != nil
	var headerExpanded *ui.Signal[bool]
	var showingDetail ui.Reader[bool]
	switch {
	case !hasDetail:
		showingDetail = readers.FlagOf(prop.False)
	case expanded == nil:
		showingDetail = readers.FlagOf(prop.True)
	default:
		headerExpanded = expanded
		showingDetail = expanded
	}

	reduced := motion.Reduced()

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
	).Role(ui.RoleGroup)
	tokens := paintutil.ObserveTheme(root)
	hostDisabled, syncDisabled := mount.ObserveHostDisabled(root)
	env := newToolActivity(c, root, tokens, hostDisabled, syncDisabled, reduced)
	gate := env.gate

	rootHovered := ui.NewSignal(false).OwnedWrite()
	root.OnHover(func(in bool) {
		if alive && rootHovered.Peek() != in {
			rootHovered.Set(in)
		}
	})

	type rowFrame struct {
		cardcore.CallFramePlan
		running bool
	}
	framePlanMemo := ui.NewMemo(func() rowFrame {
		tok := tokens.Get()
		in := cardcore.CallFrameInput{
			Style:              cardcore.CallStyle(o.Style),
			Busy:               prop.ReadBool(o.Busy),
			SoftAttention:      prop.ReadBool(o.SoftAttention),
			Attention:          prop.ReadBool(o.Attention),
			AttentionFrame:     prop.ReadBool(o.AttentionFrame),
			Failed:             prop.ReadBool(o.Failed),
			CompactionField:    prop.ReadBool(o.CompactionField),
			RecapBeam:          prop.ReadBool(o.RecapBeam),
			RetryField:         prop.ReadBool(o.RetryField),
			ActivityMarkerOnly: prop.ReadBool(o.ActivityMarkerOnly),
			HasDetail:          hasDetail,
			ShowingDetail:      showingDetail.Get(),
			HasActions:         hasActions,
			Hovered:            rootHovered.Get(),
			Disabled:           hostDisabled.Get(),
			StrokeElevation:    tok.Traits.StrokeElevation,
		}
		value := rowFrame{CallFramePlan: cardcore.ResolveCallFrame(in)}
		if !in.Busy || in.SoftAttention || value.Fill == cardcore.SurfaceWarning {
			return value
		}
		// Failure can arrive before Busy clears. Keep the pending marker and
		// outline during that handoff, but show the failure face immediately.
		if prop.ReadBool(failed) {
			value.Fill = cardcore.SurfaceDanger
			value.CompositeOverBase = in.ShowingDetail
			value.CompositeOverCanvas = !in.ShowingDetail
		} else {
			value.running = !in.RetryField && !in.CompactionField && !in.RecapBeam
		}
		return value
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
		if fp.running {
			attrs = append(attrs, tok.RunningFrameStyle(fill))
		}
		return s.Of(attrs...)
	}))

	showOutlineMemo := ui.NewMemo(func() bool {
		return framePlanMemo.Get().ShowActivityOutline
	})
	mountToolCallActivityOutline(root, showOutlineMemo, false, env)

	var headTrigger ui.Element
	ui.OnCleanup(func() {
		alive = false
		root = ui.Element{}
		headTrigger = ui.Element{}
	})

	if headerExpanded != nil {
		root.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || ev.Key != ui.KeyEscape {
				return false
			}
			if syncDisabled() || gate.Peek().Hidden {
				return false
			}
			if !headerExpanded.Peek() {
				return false
			}
			headerExpanded.Set(false)
			if headTrigger.Valid() {
				headTrigger.Focus()
			}
			return true
		})
	}

	mounted := false
	root.Children(func() {
		_, headTrigger = buildToolCallHeader(toolCallHeaderParams{
			c:                c,
			activityOnParent: false,
			expanded:         headerExpanded,
			mode:             cardcore.HeadCall,
			o:                o,
			env:              env,
		})

		if hasDetail {
			detail := ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr {
					if !showingDetail.Get() {
						return s.Of(s.BorderWidth(0), s.Padding(0), s.Background(s.Transparent), s.Radius(0))
					}
					tok := tokens.Get()
					fp := framePlanMemo.Get()
					divider := resolveCallBorderColor(*tok, fp.Divider)
					radAttr := s.Radius(0)
					if !hasActions {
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
				ui.Show(func() bool { return showingDetail.Get() }, func() {
					initP := float32(1)
					pendingEnter := false
					if a := gate.Peek(); mounted && !reduced.Peek() && !syncDisabled() && !a.Hidden && a.InView {
						initP = 0
						if a.Inactive {
							pendingEnter = true
						}
					}
					enterAnim := ui.NewAnimated(initP, toolCallDetailMotion)
					ui.OnCleanup(enterAnim.Stop)
					bodyAlive := true
					ui.OnCleanup(func() { bodyAlive = false })
					if initP == 0 && !pendingEnter {
						enterAnim.Animate(1, toolCallDetailMotion)
					}
					readers.WatchUint64(func() uint64 {
						var bits uint64
						a := gate.Get()
						if reduced.Get() || hostDisabled.Get() || a.Hidden || !a.InView {
							bits |= 1 << 0
						}
						if !a.Inactive {
							bits |= 1 << 1
						}
						return bits
					}, func(bits, _ uint64) {
						if !bodyAlive {
							return
						}
						if bits&(1<<0) != 0 || syncDisabled() || (!pendingEnter && bits&(1<<1) == 0) {
							pendingEnter = false
							paintutil.Snap(enterAnim, 1)
							return
						}
						if pendingEnter && bits&(1<<1) != 0 {
							pendingEnter = false
							enterAnim.Animate(1, toolCallDetailMotion)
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
					body.Children(o.Detail)
				})
			})
		}

		if hasActions {
			actions := ui.Row().Style(
				s.Width(s.Fill),
				s.Wrap(true),
				s.Justify(s.End),
				s.Gap(6),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					innerR := theme.NestedRadius(tok.Radius.Card, theme.BorderWidthBase)
					if showingDetail.Get() {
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
			)
			actions.Children(o.Actions)
		}
	})

	mounted = true
	return root
}
