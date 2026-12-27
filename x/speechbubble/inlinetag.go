package speechbubble

import (
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// InlineTagKind identifies the semantic category of an inline message tag.
type InlineTagKind uint8

const (
	// TagCommand identifies a slash command such as /plan or /review.
	TagCommand InlineTagKind = iota
	// TagSkill identifies a skill invocation such as $visual-review.
	TagSkill
	// TagReference identifies a file or directory reference such as @x/speechbubble/bubble.go.
	TagReference
	// TagAttachment identifies an inline attachment or pasted snippet anchor.
	TagAttachment
	// TagVerbatim identifies a protected literal span sent verbatim without translation.
	TagVerbatim
)

// InlineTag describes one host-supplied inline chip anchored to a UTF-8 byte
// range [Start, End) in Options.Text. Start and End must fall on valid UTF-8
// rune boundaries within [0, len(Text)] with Start < End; invalid, out-of-range
// or overlapping entries are ignored without panicking. When Label is empty,
// Text[Start:End] is displayed. Detail supplies optional hover tooltip text and
// accessible description. Prefer unique stable IDs. Overlaps favor earlier starts,
// then shorter ends and then input order. Convert composer.Reference.RuneStart
// and RuneEnd from Unicode rune offsets to UTF-8 byte offsets before use here.
// Disabled prevents activation when OnInlineTagClick is set.
type InlineTag struct {
	// ID supplies a stable host identifier used to key the chip element.
	ID string
	// Start is the inclusive UTF-8 byte offset within Options.Text.
	Start int
	// End is the exclusive UTF-8 byte offset within Options.Text.
	End int
	// Kind selects the semantic tone and glyph category for the chip.
	Kind InlineTagKind
	// Label overrides the displayed chip text; empty uses Text[Start:End].
	Label string
	// Detail supplies optional hover tooltip text and accessible description.
	Detail string
	// Disabled prevents activating this chip even when Options.OnInlineTagClick is set.
	Disabled bool
}

const (
	inlineChipHeight   float32 = 19
	inlineChipDescent  float32 = 5
	inlineChipIconSize float32 = 11
	inlineChipPadLead  float32 = 5
	inlineChipPadTrail float32 = 6
	inlineChipIconGap  float32 = 4
	inlineChipMarginX  float32 = 1.5
)

type resolvedInlineTag struct {
	tag       InlineTag
	origIndex int
	raw       string
	display   string
}

// inlineTagKey uniquely identifies an inline chip element without string-prefix
// collisions between explicit IDs, duplicate IDs and anonymous targets.
type inlineTagKey struct {
	explicit   bool
	id         string
	kind       InlineTagKind
	raw        string
	display    string
	occurrence int
}

// String returns the compact key shown in the automation tree.
func (k inlineTagKey) String() string {
	return keyutil.HashKey("inline-tag-", strconv.FormatBool(k.explicit), k.id,
		strconv.Itoa(int(k.kind)), k.raw, k.display, strconv.Itoa(k.occurrence))
}

type inlineChipMeasured struct {
	width, height float32
	draw          func(*ui.Painter, float32, float32, s.Color)
}

func fitChipLabel(c *ui.Context, label string, maxLabelW float32, font s.Attr) inlineChipMeasured {
	shape := func(text string) inlineChipMeasured {
		l := c.ShapeText(text, font, 0)
		return inlineChipMeasured{l.Width, l.Height, func(p *ui.Painter, x, y float32, ink s.Color) { p.Text(l, x, y, ink) }}
	}
	clean := sanitizeSingleLine(label)
	full := shape(clean)
	if maxLabelW <= 0 || full.width <= maxLabelW {
		return full
	}
	const ellipsis = "…"
	best := shape(ellipsis)
	if best.width >= maxLabelW {
		return best
	}
	runes := []rune(clean)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		candidate := shape(string(runes[:mid]) + ellipsis)
		if candidate.width <= maxLabelW {
			best = candidate
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return best
}

func sanitizeSingleLine(s string) string {
	if !strings.ContainsAny(s, "\r\n\t") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\r' || r == '\n' || r == '\t' {
			b.WriteByte(' ')
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isUTF8Boundary(s string, pos int) bool {
	if pos < 0 || pos > len(s) {
		return false
	}
	if pos == 0 || pos == len(s) {
		return true
	}
	return utf8.RuneStart(s[pos])
}

func normalizeInlineTags(text string, tags []InlineTag) []resolvedInlineTag {
	if text == "" || len(tags) == 0 {
		return nil
	}
	candidates := make([]resolvedInlineTag, 0, len(tags))
	for i, tag := range tags {
		if tag.Start < 0 || tag.End <= tag.Start || tag.End > len(text) {
			continue
		}
		if !isUTF8Boundary(text, tag.Start) || !isUTF8Boundary(text, tag.End) {
			continue
		}
		raw := text[tag.Start:tag.End]
		display := tag.Label
		if display == "" {
			display = raw
		}
		candidates = append(candidates, resolvedInlineTag{
			tag:       tag,
			origIndex: i,
			raw:       raw,
			display:   display,
		})
	}
	if len(candidates) == 0 {
		return nil
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].tag.Start != candidates[j].tag.Start {
			return candidates[i].tag.Start < candidates[j].tag.Start
		}
		if candidates[i].tag.End != candidates[j].tag.End {
			return candidates[i].tag.End < candidates[j].tag.End
		}
		return candidates[i].origIndex < candidates[j].origIndex
	})
	out := candidates[:0]
	lastEnd := 0
	for _, cand := range candidates {
		if cand.tag.Start < lastEnd {
			continue
		}
		out = append(out, cand)
		lastEnd = cand.tag.End
	}
	return out
}

type inlineChipColors struct {
	bg      s.Color
	border  s.Color
	text    s.Color
	iconInk s.Color
}

type inlineToneTable struct {
	tok   *theme.Tokens
	tint  theme.Tint
	ready [5]bool
	tones [5]theme.Tone
}

func (tt *inlineToneTable) tone(kind InlineTagKind) theme.Tone {
	if int(kind) < len(tt.ready) {
		if tt.ready[kind] {
			return tt.tones[kind]
		}
		var base theme.Tone
		switch kind {
		case TagCommand:
			base = tt.tok.Accent.Teal
		case TagSkill:
			base = tt.tok.Accent.Green
		case TagReference:
			base = tt.tok.Accent.Blue
		case TagAttachment:
			base = tt.tok.Accent.Amber
		case TagVerbatim:
			base = tt.tok.Accent.Purple
		}
		resolved := tt.tok.TintTone(base, tt.tint)
		tt.tones[kind] = resolved
		tt.ready[kind] = true
		return resolved
	}
	return tt.tok.Status.Neutral
}

func resolveInlineChipIcon(kind InlineTagKind, display, detail string) *ui.SVG {
	switch kind {
	case TagCommand:
		return icons.Terminal()
	case TagSkill:
		return icons.WandSparkles()
	case TagReference:
		if strings.HasSuffix(display, "/") || strings.HasSuffix(detail, "/") {
			return icons.Folder()
		}
		return icons.FileText()
	case TagAttachment:
		lower := strings.ToLower(display + " " + detail)
		switch {
		case strings.Contains(lower, "截图") ||
			strings.Contains(lower, "image") ||
			strings.Contains(lower, "screenshot") ||
			strings.Contains(lower, ".png") ||
			strings.Contains(lower, ".jpg") ||
			strings.Contains(lower, ".jpeg") ||
			strings.Contains(lower, ".webp") ||
			strings.Contains(lower, ".gif") ||
			strings.Contains(lower, ".svg"):
			return icons.Image()
		case strings.Contains(lower, "粘贴") ||
			strings.Contains(lower, "paste") ||
			strings.Contains(lower, "snippet"):
			return icons.Clipboard()
		default:
			return icons.Paperclip()
		}
	case TagVerbatim:
		return icons.Lock()
	default:
		return icons.FileText()
	}
}

func resolveInlineChipColors(tok *theme.Tokens, tone theme.Tone, queued, interactive, disabled, hovered, pressed, focused bool) inlineChipColors {
	if disabled {
		return inlineChipColors{
			bg:      tok.Disabled.Surface,
			border:  tok.Disabled.Border,
			text:    tok.Disabled.Text,
			iconInk: tok.Disabled.Icon,
		}
	}
	iconInk := tone.Mark
	if iconInk.A == 0 {
		iconInk = tone.Text
	}
	textInk := tone.Text
	if queued {
		textInk = tok.Text.Secondary
		iconInk = tone.Text
	}
	bg := tone.Surface
	border := tone.Border
	if interactive {
		switch {
		case pressed:
			bg = tone.SurfacePressed
			border = tone.Mark
		case hovered:
			bg = tone.SurfaceHover
			border = tone.Mark
		case focused:
			border = tone.Mark
		}
	}
	return inlineChipColors{
		bg:      bg,
		border:  border,
		text:    textInk,
		iconInk: iconInk,
	}
}

type inlineChipPaint struct {
	width float32

	icon     *ui.SVG
	measured inlineChipMeasured
	colors   inlineChipColors
	showIcon bool
	padLead  float32
}

func selectedInlineText(parts []ui.SelectedText, objectTexts map[int]string) string {
	var b strings.Builder
	for i, part := range parts {
		if i > 0 {
			b.WriteByte('\n')
		}
		runes := []rune(part.Text)
		start := min(max(part.Start, 0), len(runes))
		end := min(max(part.End, start), len(runes))
		for idx := start; idx < end; idx++ {
			if runes[idx] == '\uFFFC' {
				if orig, ok := objectTexts[idx]; ok {
					b.WriteString(orig)
					continue
				}
			}
			b.WriteRune(runes[idx])
		}
	}
	return b.String()
}

func paintInlineChip(p *ui.Painter, item inlineChipPaint, r ui.Rect, rtl bool, radius float32) {
	marginX := inlineChipMarginX
	if r.W <= 2*marginX+4 {
		marginX = 0
	}
	pill := ui.Rect{
		X: r.X + marginX,
		Y: r.Y + (r.H-inlineChipHeight)/2,
		W: max(r.W-2*marginX, 0),
		H: inlineChipHeight,
	}
	if pill.W <= 0 || pill.H <= 0 {
		return
	}
	p.Fill(pill, item.colors.bg, radius)
	p.Border(pill, item.colors.border, theme.BorderWidthBase, radius)

	var iconX, textX float32
	if item.showIcon && item.icon != nil {
		if rtl {
			iconX = pill.X + pill.W - item.padLead - inlineChipIconSize
			textX = iconX - inlineChipIconGap - item.measured.width
		} else {
			iconX = pill.X + item.padLead
			textX = iconX + inlineChipIconSize + inlineChipIconGap
		}
		iconRect := ui.Rect{
			X: iconX,
			Y: pill.Y + (pill.H-inlineChipIconSize)/2,
			W: inlineChipIconSize,
			H: inlineChipIconSize,
		}
		p.Icon(item.icon, iconRect, item.colors.iconInk)
	} else {
		textX = pill.X + max((pill.W-item.measured.width)/2, 0)
	}
	textY := pill.Y + (pill.H-item.measured.height)/2
	item.measured.draw(p, textX, textY, item.colors.text)
}

// The native rich paragraph owns wrapping, hit testing and text selection.
// Copy restores the raw token only at actual object positions.
type inlineRun struct {
	before string
	tag    resolvedInlineTag
}

type paragraph struct {
	keys      []string
	runs      map[string]inlineRun
	tail      string
	originals map[int]string
}

func (m *message) paragraph() *paragraph {
	text := m.text.Get()
	rawTags := m.InlineTags
	if m.InlineTagsReader != nil {
		rawTags = m.InlineTagsReader()
	}
	tags := normalizeInlineTags(text, rawTags)
	p := &paragraph{keys: make([]string, 0, len(tags)), runs: make(map[string]inlineRun, len(tags)), originals: make(map[int]string, len(tags))}
	seen := make(map[inlineTagKey]int, len(tags))
	cursor, offset := 0, 0
	for _, tag := range tags {
		k := inlineTagKey{explicit: tag.tag.ID != "", id: tag.tag.ID}
		if !k.explicit {
			k.kind, k.raw, k.display = tag.tag.Kind, tag.raw, tag.display
		}
		occurrence := seen[k]
		seen[k]++
		k.occurrence = occurrence
		before := text[cursor:tag.tag.Start]
		key := k.String()
		p.keys = append(p.keys, key)
		p.runs[key] = inlineRun{before, tag}
		offset += utf8.RuneCountInString(before)
		p.originals[offset] = tag.raw
		offset++
		cursor = tag.tag.End
	}
	p.tail = text[cursor:]
	return p
}

func (m *message) inline(cropped ui.Reader[bool]) {
	data := m.runs
	interactive := m.OnInlineTagClick != nil
	tones := readers.MemoFunc(func() *inlineToneTable {
		return &inlineToneTable{tok: m.tokens.Get(), tint: m.InlineTagTint}
	}, nil)
	box := ui.Column().Style(s.MinWidth(0)).Selectable()
	box.Children(func() {
		ui.RichText(func() {
			ui.For[string, string](func() []string { return data.Get().keys }, func(k string) string { return k }, func(k string) {
				ui.Text(func() string { return data.Get().runs[k].before })
				tag := readers.MemoFunc(func() *resolvedInlineTag {
					item := data.Get().runs[k].tag
					return &item
				}, func(a, b *resolvedInlineTag) bool { return *a == *b })
				chip := ui.Row().Label(func() string { return tag.Get().display }).Tooltip(func() string { return tag.Get().tag.Detail }).DimDisabled(false)
				if interactive {
					chip.Role(ui.RoleButton).Focusable().Style(s.Cursor(s.CursorPointer)).Disabled(func() bool { return tag.Get().tag.Disabled })
					paintutil.BindFocusRing(chip, m.tokens, nil)
					bindProtectedClick(chip, func() any {
						if cropped.Get() || tag.Get().tag.Disabled {
							return nil
						}
						return tag.Get()
					}, func() {
						m.OnInlineTagClick(tag.Peek().tag)
					})
				}
				layout := m.chipLayout(tag)
				chip.Style(s.Width(func() float32 { return layout.Get().width }), s.Height(inlineChipHeight), s.BaselineShift(-inlineChipDescent), s.Overflow(s.Clip))
				firstRepaint := true
				ui.Effect(func() {
					_ = layout.Get()
					_ = paintutil.TokenStamp(m.tokens.Get())
					_ = m.queued.Get()
					_ = m.rtl.Get()
					_ = chip.Focused()
					if firstRepaint {
						firstRepaint = false
						return
					}
					if chip.Valid() {
						chip.Repaint()
					}
				})
				chip.Draw(func(p *ui.Painter, r ui.Rect) {
					item := *layout.Peek()
					tt := tones.Peek()
					t := paintutil.PaintTokens(tt.tok, p.Theme())
					if t != tt.tok {
						tt = &inlineToneTable{tok: t, tint: m.InlineTagTint}
					}
					item.colors = resolveInlineChipColors(t, tt.tone(tag.Peek().tag.Kind), m.queued.Peek(), interactive, p.Disabled(), p.Hovered(), p.Pressed(), ui.Untrack(chip.Focused))
					paintInlineChip(p, item, r, m.rtl.Peek(), t.Radius.Small)
				})
				ui.OnCleanup(func() {
					chip = ui.Element{}
				})
			})
			ui.Text(func() string { return data.Get().tail })
		}).PreserveSpaces().Style(s.MinWidth(0))
	})
	box.CopyData(func(parts []ui.SelectedText) transfer.Data {
		return transfer.TextData(selectedInlineText(parts, data.Peek().originals))
	})
}

func (m *message) availableChipWidth(w float32) float32 {
	if w > 0 {
		w = max(1, w-m.sideSpace())
	}
	if cap := m.maxWidth; cap > 0 && (w <= 0 || cap < w) {
		w = cap
	}
	if !m.Unframed && w > 0 {
		w = max(1, w-34)
	}
	return w
}

func (m *message) chipLayout(tag ui.Reader[*resolvedInlineTag]) ui.Reader[*inlineChipPaint] {
	c := ui.Current()
	return readers.MemoFunc(func() *inlineChipPaint {
		_ = c.Locale()
		_ = c.Zoom()
		t := m.tokens.Get()
		item := tag.Get()
		w := m.chipWidth.Get()
		x := inlineChipPaint{icon: resolveInlineChipIcon(item.tag.Kind, item.display, item.tag.Detail), showIcon: true, padLead: inlineChipPadLead}
		chrome := inlineChipPadLead + inlineChipPadTrail + inlineChipIconSize + inlineChipIconGap
		maxLabel := float32(0)
		if w > 0 {
			if w < chrome+10+2*inlineChipMarginX {
				x.showIcon = false
				x.padLead = 2
				chrome = 4
			}
			maxLabel = max(w-chrome-2*inlineChipMarginX, 1)
		}
		font := s.Of(s.Font(t.Typography.UIFont), s.FontSize(t.Typography.Caption), s.FontWeight(s.Medium), s.LineHeight(1))
		x.measured = fitChipLabel(c, item.display, maxLabel, font)
		x.width = chrome + x.measured.width + 2*inlineChipMarginX
		if w > 0 {
			x.width = min(x.width, w)
		}
		return &x
	}, nil)
}
