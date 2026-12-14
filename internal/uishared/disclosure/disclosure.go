// Package disclosure provides shared animated disclosure chevrons, accessible
// disclosure headers with focus restoration, and clipped preview measurement
// and fade-overlay helpers.
package disclosure

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func resolveTokens(tokens ui.Reader[*theme.Tokens]) ui.Reader[*theme.Tokens] {
	if !readers.IsNil(tokens) {
		return tokens
	}
	return theme.TokensOf()
}

// ChevronOptions configures an animated RTL-aware disclosure chevron mounted
// by Chevron.
type ChevronOptions struct {
	// Expanded reports whether the disclosure is currently expanded.
	Expanded prop.Bool
	// Size sets the square glyph box size in DIP. Non-positive values default to 14.
	Size float32
	// Tokens supplies the active theme tokens reader. Nil falls back to theme.TokensOf().
	Tokens ui.Reader[*theme.Tokens]
	// RTL optionally supplies a shared RTL direction reader. Nil creates a local direction watch.
	RTL ui.Reader[bool]
	// Ink optionally selects the chevron ink color from the live paint tokens.
	// Nil defaults to tok.Text.Muted.
	Ink func(*theme.Tokens) s.Color
}

// Chevron renders an accessibility-hidden, paint-only disclosure chevron that
// smoothly rotates between collapsed and expanded states using
// motion.DisclosureTurnSpring and paintutil.PaintDisclosureChevron. It honors
// scoped reduced motion, window visibility, RTL mirroring, and disabled snap.
func Chevron(o ChevronOptions) ui.Element {
	c := ui.Current()
	size := o.Size
	if size <= 0 {
		size = 14
	}
	toks := resolveTokens(o.Tokens)
	glyph := ui.Box().
		Style(s.Width(size), s.Height(size), s.NoShrink(true)).
		AccessHidden(true)

	rtl := o.RTL
	if readers.IsNil(rtl) {
		rtl = mount.WatchRTL(c, glyph)
	}

	initVal := float32(0)
	if readers.PeekBool(o.Expanded) {
		initVal = 1
	}
	turn := motion.TrackedAnimated(c, initVal, motion.DisclosureTurnSpring(), func() float32 {
		if prop.ReadBool(o.Expanded) {
			return 1
		}
		return 0
	})

	var (
		initialized bool
		lastBits    uint32
		lastRTL     bool
		lastStamp   uint64
		rev         uint64
	)
	readers.WatchUint64(func() uint64 {
		bits := math.Float32bits(turn.Get())
		isRTL := rtl.Get()
		stamp := paintutil.TokenStamp(toks.Get())
		if !initialized || bits != lastBits || isRTL != lastRTL || stamp != lastStamp {
			lastBits, lastRTL, lastStamp = bits, isRTL, stamp
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		if !initialized {
			initialized = true
			return
		}
		if glyph.Valid() {
			glyph.Repaint()
		}
	})

	glyph.Draw(func(p *ui.Painter, bounds ui.Rect) {
		tok := paintutil.PaintTokens(toks.Peek(), p.Theme())
		if tok == nil {
			return
		}
		ink := tok.Text.Muted
		if o.Ink != nil {
			ink = o.Ink(tok)
		}
		amount := turn.Peek()
		if p.Disabled() {
			amount = turn.Target()
		}
		paintutil.PaintDisclosureChevron(p, bounds, amount, rtl.Peek(), ink)
	})
	return glyph
}

// BindTrigger wires disclosure accessibility semantics (Expanded), click
// toggling, and focus restoration via mount.RestoreDisclosureFocus onto an
// existing trigger element without touching trigger's native Disabled binding.
func BindTrigger(
	trigger ui.Element,
	open *ui.Signal[bool],
	body ui.Element,
	disabled ui.Reader[bool],
	onToggle func(bool),
) ui.Element {
	if !trigger.Valid() || open == nil {
		return trigger
	}
	trigger.Expanded(open)
	mount.BindGuardedClick(trigger, func() bool {
		return readers.IsNil(disabled) || !disabled.Peek()
	}, func() {
		next := !open.Peek()
		open.Set(next)
		if onToggle != nil {
			onToggle(next)
		}
	})
	if body.Valid() {
		mount.RestoreDisclosureFocus(open, body, trigger, disabled)
	}
	return trigger
}

// HeaderOptions configures an accessible disclosure header row built by Header.
type HeaderOptions struct {
	// Label sets the accessible name of the disclosure trigger. When nil, Title
	// is used if supplied.
	Label prop.Text
	// Title renders the primary single-line heading text when Content is nil.
	Title prop.Text
	// ChevronSize sets the disclosure chevron box size in DIP (default 14).
	ChevronSize float32
	// TrailingChevron places the chevron at the inline end instead of leading.
	TrailingChevron bool
	// Tokens supplies the active theme tokens reader. Nil falls back to theme.TokensOf().
	Tokens ui.Reader[*theme.Tokens]
	// RTL optionally supplies a shared RTL direction reader.
	RTL ui.Reader[bool]
	// Body optionally identifies the controlled collapsible body element so
	// collapsing while focus is inside Body restores focus to the trigger.
	Body ui.Element
	// Disabled optionally reports external disable state for focus restoration
	// and toggle guarding without writing native Disabled on the returned element.
	Disabled ui.Reader[bool]
	// Content optionally renders custom heading content inside the trigger row.
	Content func()
	// Trigger optionally wraps the header content in a caller-provided button
	// element (for example button.Button or button.StyleFace). When nil, Header
	// builds a quiet accessible disclosure trigger row with native focus ring.
	Trigger func(content func()) ui.Element
	// OnToggle runs after the disclosure state changes through user activation.
	OnToggle func(bool)
}

// Header renders an accessible disclosure header trigger with an animated
// Chevron, native Expanded semantics, and automatic focus restoration when
// collapsing a focused body.
func Header(open *ui.Signal[bool], o HeaderOptions) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	toks := resolveTokens(o.Tokens)
	renderInner := func() {
		renderChevron := func() {
			Chevron(ChevronOptions{
				Expanded: open.Get,
				Size:     o.ChevronSize,
				Tokens:   toks,
				RTL:      o.RTL,
			})
		}
		if !o.TrailingChevron {
			renderChevron()
		}
		if o.Content != nil {
			o.Content()
		} else if o.Title != nil {
			ui.Text(o.Title).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.SingleLine(true),
				s.FontWeight(s.Medium),
				paintutil.PrimaryLabel(toks),
			)
		}
		if o.TrailingChevron {
			renderChevron()
		}
	}

	var trigger ui.Element
	if o.Trigger != nil {
		trigger = o.Trigger(renderInner)
	} else {
		trigger = ui.ButtonBase().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.MinHeight(theme.ControlHeightSmall),
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Gap(theme.SpaceInline),
			s.Padding(4, 6),
			paintutil.ControlRadius(toks),
			s.Dynamic(func() s.Attr {
				tok := toks.Get()
				return s.Of(
					s.Background(s.Transparent),
					s.Hover(s.Background(tok.Action.GhostHover)),
					s.Pressed(s.Background(tok.Action.GhostPressed)),
				)
			}),
		)
		paintutil.BindFocusRing(trigger, toks, nil)
		trigger.Children(renderInner)
	}

	if !trigger.Valid() {
		return trigger
	}
	if o.Label != nil {
		trigger.Label(o.Label)
	} else if o.Title != nil {
		trigger.Label(o.Title)
	}
	return BindTrigger(trigger, open, o.Body, o.Disabled, o.OnToggle)
}
