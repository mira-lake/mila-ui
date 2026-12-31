package speechbubble

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Alignment selects the horizontal position of a bubble and its footer.
type Alignment int

const (
	// End places the bubble at the trailing edge; it is the default for user messages.
	End Alignment = iota
	// Start places the bubble at the leading edge.
	Start
	// Center places the bubble in the middle of the available row.
	Center
)

// Options configures a message presentation. Text is literal plain text;
// Content, when supplied, builds the body instead. Metadata is caller-localized
// supporting text such as a turn number or timestamp. Actions builds independent
// native controls below the body. Slots build synchronously when mounted.
// MaxWidth limits the bubble within the row. When FullWidth is false, an unset
// or invalid MaxWidth defaults to 640 DIPs. Disable the bubble by chaining
// Element.Disabled on the returned element or an ancestor, and configure
// reduced motion via theme.WithReducedMotion or motion.Adopt.
// Message storage, clipboard policy and action effects belong to the caller.
type Options struct {
	// Text sets the literal plain-text message body when Content is nil.
	Text prop.Text
	// Metadata sets caller-localized supporting caption text shown in the footer.
	Metadata prop.Text
	// Alignment chooses whether the bubble aligns to End, Start, or Center of its row.
	Alignment Alignment
	// MaxWidth caps the bubble width in DIPs; nonpositive values default to 640 when FullWidth is false.
	MaxWidth float32
	// FullWidth fills the available row up to a positive, finite MaxWidth.
	FullWidth bool
	// FontSize overrides the reading size when positive and finite.
	FontSize float32
	// Content optionally builds a custom body subtree in place of Text.
	Content func()
	// Actions optionally builds independent native controls below the bubble body.
	Actions func()
	// SideAction builds one compact, icon-only control beside the body. It
	// appears on hover or focus within the message and stays visible on touch
	// devices. The slot reserves space outside MaxWidth, opposite the aligned
	// edge (on the trailing side for Center). It never folds with the text.
	SideAction func()
	// Unframed omits the message surface and its padding for responses that
	// read directly on their host canvas. Disclosure and footer stay intact;
	// cropped content uses a plain clip without an opaque preview fade.
	// Alignment remains independent; use Start for assistant responses.
	Unframed bool
	// Queued presents a pending message waiting to dispatch after the active
	// turn finishes: a restrained dashed neutral frame without elevation shadow,
	// subdued secondary body ink, and a default localized queued caption when
	// Metadata is empty. Unframed retains the ink and caption without a border.
	Queued prop.Bool
	// PreviewLines sets the complete message preview budget; zero uses six.
	// Plain text uses measured lines. Content and attachments share the same
	// typography-derived reading height. A negative value keeps everything open.
	// Trailing empty plain-text rows at the preview boundary are omitted.
	PreviewLines int
	// Expanded optionally binds disclosure to host-owned per-message state.
	// Disclosure clicks update the supplied signal directly. Nil retains local
	// state under the bubble's stable key.
	Expanded *ui.Signal[bool]
	// Attachments builds native attachment controls after the body text/content.
	// It runs synchronously and folds together with the text or custom content.
	Attachments func()
	// AttachmentCount is the host's total number of attachments, including images.
	// Positive values add a localized count beside the complete-message disclosure.
	// Zero or negative values omit it; the component does not inspect slot children.
	AttachmentCount int
	// InlineTags highlights host-supplied UTF-8 byte ranges [Start, End) in Text
	// as compact inline chips when Content is nil. Invalid, out-of-range or
	// overlapping ranges are ignored. When empty, Bubble uses the plain-text path.
	InlineTags []InlineTag
	// InlineTagsReader optionally supplies reactive inline tags in place of
	// static InlineTags, for example when toggling a message between two
	// language views whose protected spans sit at different UTF-8 byte offsets.
	InlineTagsReader func() []InlineTag
	// InlineTagTint scales the semantic color concentration of InlineTags from
	// 0% neutral monochrome to 100% full accent saturation. The zero value uses
	// theme.DefaultTintPercent (40%).
	InlineTagTint theme.Tint
	// OnInlineTagClick runs when a user activates an enabled InlineTag via pointer
	// or keyboard. When nil, inline tags render as quiet read-only chips while
	// still showing Detail tooltips on hover.
	OnInlineTagClick func(InlineTag)
}

type message struct {
	Options
	text      ui.Reader[string]
	queued    ui.Reader[bool]
	lines     int
	maxWidth  float32
	align     s.Alignment
	runs      ui.Reader[*paragraph]
	expanded  *ui.Signal[bool]
	tokens    ui.Reader[*theme.Tokens]
	locale    func() string
	rtl       ui.Reader[bool]
	chipWidth ui.Reader[float32]
}

func resolveAlignment(a Alignment) s.Alignment {
	switch a {
	case Center:
		return s.Center
	case Start:
		return s.Start
	default:
		return s.End
	}
}

func resolveMaxWidth(n float32, fullWidth bool) float32 {
	if n > 0 && !math.IsNaN(float64(n)) && !math.IsInf(float64(n), 0) {
		return n
	}
	if fullWidth {
		return 0
	}
	return theme.UserBubbleRegularMaxWidth
}

func (m *message) readingSize(t *theme.Tokens) float32 {
	if m.FontSize > 0 && !math.IsNaN(float64(m.FontSize)) && !math.IsInf(float64(m.FontSize), 0) {
		return m.FontSize
	}
	return t.Typography.ReadingSize
}

func (m *message) hasInlineTags() bool {
	return m.runs != nil && len(m.runs.Get().keys) > 0
}

// Bubble renders the complete message and its separate footer. Key each
// message in a ui.For to retain local disclosure across reordering.
func Bubble(o Options) ui.Element {
	align := resolveAlignment(o.Alignment)
	maxW := resolveMaxWidth(o.MaxWidth, o.FullWidth)
	lines := o.PreviewLines
	if lines == 0 {
		lines = 6
	}

	root := ui.Row().Style(s.Justify(align), s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true)).Role(ui.RoleGroup)
	c := ui.Current()
	rtl := mount.WatchRTL(c, root)
	tokens := paintutil.ObserveTheme(root)

	expanded := o.Expanded
	if expanded == nil {
		expanded = ui.NewSignal(false)
	}
	m := &message{
		Options:  o,
		lines:    lines,
		maxWidth: maxW,
		align:    align,
		expanded: expanded,
		tokens:   tokens,
		rtl:      rtl,
		locale:   func() string { return i18n.ResolveLocaleIn(c) },
	}
	m.queued = ui.NewMemo(func() bool { return prop.ReadBool(o.Queued) })
	m.text = ui.NewMemo(func() string { return prop.ReadText(o.Text) })
	if o.Content == nil && (len(o.InlineTags) > 0 || o.InlineTagsReader != nil) {
		size := root.Size()
		// Height changes during disclosure must not invalidate every chip.
		m.chipWidth = ui.NewMemo(func() float32 { return m.availableChipWidth(size.Get().Width) })
		m.runs = readers.MemoFunc(func() *paragraph { return m.paragraph() }, nil)
	}

	root.Children(func() {
		column := ui.Column().Style(s.MinWidth(0), s.Shrink(1), s.Gap(8))
		if m.maxWidth > 0 {
			column.Style(s.MaxWidth(m.maxWidth + m.sideSpace()))
		}
		if o.FullWidth {
			column.Style(s.Width(s.Fill))
		}
		column.Children(func() {
			if o.SideAction == nil {
				m.body()
			} else {
				column.Group()
				m.bodyWithAction(c)
			}
			m.footer(root)
		})
	})
	return root
}

const sideSpace = theme.ControlHeightCompact + theme.SpaceInline

func (m *message) sideSpace() float32 {
	if m.SideAction == nil {
		return 0
	}
	if m.align == s.Center {
		return 2 * sideSpace
	}
	return sideSpace
}

// Allow a short message to keep its own width while its footer expands.
// Long messages still wrap at the containing column's width.
func (m *message) alignBody(body ui.Element) {
	if !m.FullWidth && m.Actions != nil {
		body.Style(s.AlignSelf(m.align), s.MaxWidth(s.Percent(100)))
	}
}

func (m *message) bodyWithAction(c *ui.Context) {
	row := ui.Row().Style(s.MinWidth(0), s.Align(s.End), s.Gap(theme.SpaceInline))
	m.alignBody(row)
	if m.align == s.Center {
		row.Style(s.PaddingStart(sideSpace))
	}
	action := func() {
		slot := ui.Box().Style(s.Size(theme.ControlHeightCompact), s.NoShrink(true), s.Dynamic(func() s.Attr {
			p := c.Preferences()
			if p.Pointer == ui.PointerCoarse || !p.Hover() {
				return s.Opacity(1)
			}
			return s.Of(s.Opacity(0), s.GroupHover(s.Opacity(1)), s.GroupFocusWithin(s.Opacity(1)))
		}))
		if !m.Unframed {
			slot.Style(s.MarginBottom(theme.SpaceControl))
		}
		slot.Children(m.SideAction)
	}
	row.Children(func() {
		if m.align == s.End {
			action()
		}
		m.body()
		if m.align != s.End {
			action()
		}
	})
}

func (m *message) body() {
	body := ui.Column().Style(s.MinWidth(0), s.Gap(theme.SpaceControl), theme.Style(func(t *theme.Tokens) s.Attr {
		return m.bodyStyle(t)
	}))
	if m.SideAction != nil {
		body.Style(s.Grow(1), s.Shrink(1))
	} else {
		m.alignBody(body)
	}
	body.Children(func() {
		if m.Content != nil || m.Attachments != nil {
			m.composite(m.Content)
			return
		}
		if m.runs != nil {
			ui.Show(func() bool { return m.hasInlineTags() }, func() { m.composite(nil) }, func() { m.plain() })
			return
		}
		m.plain()
	})
}

func (m *message) background(t *theme.Tokens) s.Color {
	switch {
	case m.Unframed:
		return s.Transparent
	case m.queued.Get():
		return t.Surface.Subtle
	default:
		return t.Surface.Raised
	}
}

func (m *message) bodyStyle(t *theme.Tokens) s.Attr {
	ink := t.Text.Primary
	if m.queued.Get() {
		ink = t.Text.Secondary
	}
	text := s.Of(s.TextColor(ink), s.Font(t.Typography.ReadingFont), s.FontSize(m.readingSize(t)), s.LineHeight(theme.LineHeightBody))
	if m.Unframed {
		return text
	}
	edge := t.Border.Frame
	var elevation s.Attr
	if m.queued.Get() {
		edge = t.Border.Base
		elevation = s.BorderStyle(s.Dashed)
	} else {
		elevation = t.Shadow.Card.Attr()
	}
	left, right := t.Radius.Panel, t.Radius.Panel
	if m.align != s.Center {
		if (m.align == s.Start) != m.rtl.Get() {
			left = t.Radius.Micro
		} else {
			right = t.Radius.Micro
		}
	}
	return s.Of(
		text,
		s.Padding(theme.SpaceControl, 16),
		s.Radius(t.Radius.Panel, t.Radius.Panel, right, left),
		s.Background(m.background(t)),
		s.BorderWidth(1),
		s.BorderColor(edge),
		elevation,
	)
}

func (m *message) more() string {
	key := "speechBubbleMore"
	if m.Attachments != nil || m.AttachmentCount > 0 {
		key = "speechBubbleMoreContent"
	}
	return i18n.TextFor(m.locale(), key, nil)
}

func (m *message) less() string { return i18n.TextFor(m.locale(), "speechBubbleLess", nil) }

func (m *message) plain() {
	ui.Show(func() bool { return m.text.Get() != "" }, func() {
		if m.lines < 0 {
			ui.Text(m.text.Get).PreserveSpaces().Style(s.MinWidth(0)).Selectable()
			return
		}
		ui.DynamicOn(func() string {
			t := m.tokens.Get()
			return t.Typography.ReadingFont + "|" + strconv.FormatUint(uint64(math.Float32bits(m.readingSize(t))), 16)
		}, func(_ string) {
			t := m.tokens.Peek()
			expandabletext.Text(m.expanded, m.text.Get, expandabletext.Options{
				Lines:          m.lines,
				Font:           t.Typography.ReadingFont,
				FontSize:       m.readingSize(t),
				LineHeight:     theme.LineHeightBody,
				FadeBackground: func() s.Color { return m.background(m.tokens.Get()) },
				MoreLabel:      func() string { return m.more() },
				LessLabel:      func() string { return m.less() },
			})
		})
	})
}

func (m *message) footer(root ui.Element) {
	const captionGap = 8
	meta := ui.NewMemo(func() string {
		v := prop.ReadText(m.Metadata)
		if v == "" && m.queued.Get() {
			return i18n.TextFor(m.locale(), "speechBubbleQueued", nil)
		}
		return v
	})
	render := func() {
		ui.Row().Style(s.MinWidth(0), s.Wrap(true), s.Justify(m.align), s.Align(s.Center), s.Gap(captionGap), s.GapY(theme.SpaceMicro)).Children(func() {
			caption := ui.Text(meta.Get).Style(s.MinWidth(0), theme.Style(func(t *theme.Tokens) s.Attr {
				return s.Of(s.Font(t.Typography.UIFont), s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Muted))
			})).Hidden(func() bool { return meta.Get() == "" })
			if m.Actions != nil {
				over := ui.NewSignal(false).OwnedWrite()
				actions := ui.Row().Style(s.Wrap(true), s.MinWidth(0), s.Gap(theme.SpaceMicro)).OnHover(over.Set)
				container, label := root.Size(), caption.Size()
				room := ui.NewMemo(func() float32 {
					w := container.Get().Width
					if m.maxWidth > 0 {
						w = min(w, m.maxWidth+m.sideSpace())
					}
					if meta.Get() != "" {
						w -= label.Get().Width + captionGap
					}
					return w
				})
				size := actions.Size()
				buttonface.WithExpansionScope(buttonface.ExpansionRow{
					Container: root, Floating: true, TowardStart: m.align == s.End,
					Width: room.Get, Gap: theme.SpaceMicro, Hovered: over.Get,
					ContentWidth: func() float32 { return size.Get().Width },
				}, func() { actions.Children(m.Actions) })
			}
		})
	}
	if m.Actions != nil {
		render()
	} else {
		ui.Show(func() bool { return meta.Get() != "" }, render)
	}
}
