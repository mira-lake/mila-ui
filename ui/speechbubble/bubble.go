package speechbubble

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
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
// native controls below the body. Slots build when mounted. Non-nil Func
// fields override their static values.
// MaxWidth limits the bubble within the row. When FullWidth is false,
// an unset or invalid MaxWidth defaults to 640 DIPs.
// Message storage, clipboard policy and action effects belong to the caller.
type Options struct {
	Text, Metadata string
	Alignment      Alignment
	MaxWidth       float32
	// FullWidth fills the available row up to a positive, finite MaxWidth.
	FullWidth bool
	// FontSize overrides the reading size when positive and finite.
	FontSize         float32
	Content, Actions func()
	// Unframed omits the message surface and its padding for responses that
	// read directly on their host canvas. Disclosure and footer stay intact;
	// cropped content uses a plain clip without an opaque preview fade.
	// Alignment remains independent; use Start for assistant responses.
	Unframed bool
	// Queued presents a pending message waiting to dispatch after the active
	// turn finishes: a restrained dashed neutral frame without elevation shadow,
	// subdued secondary body ink, and a default localized queued caption when
	// Metadata is empty. Unframed retains the ink and caption without a border.
	Queued bool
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
	// InlineTagTint scales the semantic color concentration of InlineTags from
	// 0% neutral monochrome to 100% full accent saturation. The zero value uses
	// theme.DefaultTintPercent (40%).
	InlineTagTint theme.Tint
	// OnInlineTagClick runs when a user activates an enabled InlineTag via pointer
	// or keyboard. When nil, inline tags render as quiet read-only chips while
	// still showing Detail tooltips on hover.
	OnInlineTagClick func(InlineTag)
	// ReduceMotion disables disclosure height animations in addition to system settings.
	ReduceMotion bool

	TextFunc             func() string
	MetadataFunc         func() string
	AlignmentFunc        func() Alignment
	MaxWidthFunc         func() float32
	FontSizeFunc         func() float32
	QueuedFunc           func() bool
	PreviewLinesFunc     func() int
	AttachmentCountFunc  func() int
	InlineTagsFunc       func() []InlineTag
	InlineTagTintFunc    func() theme.Tint
	OnInlineTagClickFunc func() func(InlineTag)
	ReduceMotionFunc     func() bool
	// ContentFunc supplies a replacement body builder or nil for Text.
	// Content and Attachments read snapshots when mounted. Bind changing
	// values to individual controls inside those slots.
	ContentFunc func() func()
	// ExpandedFunc switches the bound message, retiring the previous slots.
	// Use a keyed ui.For or ui.DynamicOn for messages without a distinct signal.
	ExpandedFunc func() *ui.Signal[bool]
}

type message struct {
	Options
	text     ui.Reader[string]
	queued   ui.Reader[bool]
	lines    ui.Reader[int]
	runs     ui.Reader[*paragraph]
	expanded *ui.Signal[bool]
	tokens   ui.Reader[*theme.Tokens]
	locale   func() string
	rtl      ui.Reader[bool]
	rowSize  ui.Reader[ui.Size]
}

func (m *message) count() int { return readers.Resolve(m.AttachmentCount, m.AttachmentCountFunc) }
func (m *message) readingSize() float32 {
	n := readers.Resolve(m.FontSize, m.FontSizeFunc)
	if n > 0 && !math.IsInf(float64(n), 0) {
		return n
	}
	return m.tokens.Get().Typography.ReadingSize
}

func (m Options) align() s.Alignment {
	switch readers.Resolve(m.Alignment, m.AlignmentFunc) {
	case Center:
		return s.Center
	case Start:
		return s.Start
	}
	return s.End
}

func (m *message) width() float32 {
	n := readers.Resolve(m.MaxWidth, m.MaxWidthFunc)
	if n > 0 && !math.IsInf(float64(n), 0) {
		return n
	}
	if m.FullWidth {
		return 0
	}
	return theme.UserBubbleRegularMaxWidth
}

// Bubble renders the complete message and its separate footer. Key each
// message in a ui.For to retain local disclosure across reordering.
func Bubble(o Options) ui.Element {
	root := ui.Row().Style(s.Justify(o.align), s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true)).Role(ui.RoleGroup)
	c := ui.Current()
	rtl := mount.WatchRTL(c, root)
	build := func(expanded *ui.Signal[bool]) {
		if expanded == nil {
			expanded = ui.NewSignal(false)
		}
		m := &message{Options: o, expanded: expanded, tokens: theme.TokensOf(), rowSize: root.Size(), rtl: rtl, locale: func() string { return i18n.ResolveLocaleIn(c) }}
		m.queued = ui.NewMemo(func() bool { return readers.Resolve(o.Queued, o.QueuedFunc) })
		m.text = ui.NewMemo(func() string { return readers.Resolve(o.Text, o.TextFunc) })
		m.lines = ui.NewMemo(func() int {
			n := readers.Resolve(o.PreviewLines, o.PreviewLinesFunc)
			if n == 0 {
				return 6
			}
			return n
		})
		m.runs = ui.NewMemoFunc(m.paragraph, nil)
		column := ui.Column().Style(s.MinWidth(0), s.Shrink(1), s.Gap(8), s.Dynamic(func() s.Attr {
			if w := m.width(); w > 0 {
				return s.MaxWidth(w)
			}
			return s.Attr{}
		}))
		if o.FullWidth {
			column.Style(s.Width(s.Fill))
		}
		column.Children(func() {
			body := ui.Column().Style(s.MinWidth(0), s.Gap(theme.SpaceControl), theme.Style(m.bodyStyle))
			body.Children(func() {
				render := func(content func()) {
					if content != nil || o.Attachments != nil {
						m.composite(content)
						return
					}
					ui.Show(func() bool { return len(m.runs.Get().keys) > 0 }, func() { m.composite(nil) }, m.plain)
				}
				if o.ContentFunc == nil {
					render(o.Content)
					return
				}
				ui.Dynamic(func() {
					content := o.ContentFunc()
					readers.Untrack(func() { render(content) })
				})
			})
			m.footer()
		})
	}

	root.Children(func() {
		if o.ExpandedFunc == nil {
			build(o.Expanded)
		} else {
			ui.DynamicOn(o.ExpandedFunc, build)
		}
	})
	return root
}

func (m *message) background(t *theme.Tokens) s.Color {
	switch {
	case m.Unframed:
		return s.Transparent
	case t.Traits.StrokeElevation:
		return t.Surface.Base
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
	text := s.Of(s.TextColor(ink), s.Font(t.Typography.ReadingFont), s.FontSize(m.readingSize()), s.LineHeight(theme.LineHeightBody))
	if m.Unframed {
		return text
	}
	edge := t.Border.Subtle
	var elevation s.Attr
	if m.queued.Get() {
		edge = t.Border.Base
		elevation = s.BorderStyle(s.Dashed)
	} else if !t.Traits.SuppressShadows {
		elevation = t.Shadow.Card.Attr()
	}
	if t.Traits.StrokeElevation {
		edge = t.OLEDFrameBorder(theme.OLEDFrameRest)
	}
	left, right := t.Radius.Panel, t.Radius.Panel
	if align := m.align(); align != s.Center {
		if (align == s.Start) != m.rtl.Get() {
			left = t.Radius.Micro
		} else {
			right = t.Radius.Micro
		}
	}
	return s.Of(text, s.Padding(theme.SpaceControl, 16), s.Radius(t.Radius.Panel, t.Radius.Panel, right, left), s.Background(m.background(t)), s.BorderWidth(1), s.BorderColor(edge), elevation)
}

func (m *message) more() string {
	key := "speechBubbleMore"
	if m.Attachments != nil || m.count() > 0 {
		key = "speechBubbleMoreContent"
	}
	return i18n.TextFor(m.locale(), key, nil)
}

func (m *message) less() string { return i18n.TextFor(m.locale(), "speechBubbleLess", nil) }

func (m *message) plain() {
	ui.Show(func() bool { return m.text.Get() != "" }, func() {
		ui.Show(func() bool { return m.lines.Get() < 0 }, func() {
			ui.Text(m.text.Get).PreserveSpaces().Style(s.MinWidth(0)).Selectable()
		}, func() {
			type textGeomKey struct {
				lines int
				font  string
				size  float32
			}
			renderText := func() {
				mount.KeyedAny(func() any {
					return textGeomKey{
						lines: m.lines.Get(),
						font:  m.tokens.Get().Typography.ReadingFont,
						size:  m.readingSize(),
					}
				}, func(v any) {
					k := v.(textGeomKey)
					expandabletext.Text(m.expanded, m.text.Get, expandabletext.Options{
						Lines:          k.lines,
						Font:           k.font,
						FontSize:       k.size,
						LineHeight:     theme.LineHeightBody,
						FadeBackground: func() s.Color { return m.background(m.tokens.Get()) },
						MoreLabel:      m.more,
						LessLabel:      m.less,
					})
				})
			}
			if m.ReduceMotion || m.ReduceMotionFunc != nil {
				localRed := readers.Func[bool](func() bool {
					return m.ReduceMotion || (m.ReduceMotionFunc != nil && m.ReduceMotionFunc())
				})
				theme.WithReducedMotion(localRed, renderText)
			} else {
				renderText()
			}
		})
	})
}

func (m *message) footer() {
	meta := ui.NewMemo(func() string {
		v := readers.Resolve(m.Metadata, m.MetadataFunc)
		if v == "" && m.queued.Get() {
			return i18n.TextFor(m.locale(), "speechBubbleQueued", nil)
		}
		return v
	})
	render := func() {
		ui.Row().Style(s.MinWidth(0), s.Wrap(true), s.Justify(m.align), s.Align(s.Center), s.Gap(8), s.GapY(theme.SpaceMicro)).Children(func() {
			ui.Text(meta.Get).Style(s.MinWidth(0), theme.Style(func(t *theme.Tokens) s.Attr {
				return s.Of(s.Font(t.Typography.UIFont), s.FontSize(t.Typography.Caption), s.TextColor(t.Text.Muted))
			})).Hidden(func() bool { return meta.Get() == "" })
			if m.Actions != nil {
				ui.Row().Style(s.Wrap(true), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(m.Actions)
			}
		})
	}
	if m.Actions != nil {
		render()
	} else {
		ui.Show(func() bool { return meta.Get() != "" }, render)
	}
}
