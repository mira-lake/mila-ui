package speechbubble

import (
	"fmt"
	"hash/fnv"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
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
	// TagReference identifies a file or directory reference such as @ui/speechbubble/bubble.go.
	TagReference
	// TagAttachment identifies an inline attachment or pasted snippet anchor.
	TagAttachment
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
	ID       string
	Start    int
	End      int
	Kind     InlineTagKind
	Label    string
	Detail   string
	Disabled bool
}

const (
	inlineChipHeight   float32 = 19
	inlineChipAscent   float32 = 14
	inlineChipDescent  float32 = 5
	inlineChipIconSize float32 = 11
	inlineChipPadLead  float32 = 5
	inlineChipPadTrail float32 = 6
	inlineChipIconGap  float32 = 4
	inlineChipMarginX  float32 = 1.5
	inlineObjectChar           = "\uFFFC"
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

func inlineTagElementKey(k inlineTagKey) string {
	if k.explicit {
		clean := len(k.id) > 0 && len(k.id) <= 48 && !strings.ContainsAny(k.id, "\x00\r\n{}")
		if clean {
			for i := range len(k.id) {
				if k.id[i] < 0x20 || k.id[i] == 0x7f {
					clean = false
					break
				}
			}
		}
		if clean {
			return fmt.Sprintf("tag-ek-%d-%s", k.occurrence, k.id)
		}
		h := fnv.New64a()
		_, _ = h.Write([]byte(k.id))
		return fmt.Sprintf("tag-eh-%d-%016x", k.occurrence, h.Sum64())
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(strconv.Itoa(len(k.raw))))
	_, _ = h.Write([]byte{':'})
	_, _ = h.Write([]byte(k.raw))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(strconv.Itoa(len(k.display))))
	_, _ = h.Write([]byte{':'})
	_, _ = h.Write([]byte(k.display))
	return fmt.Sprintf("tag-ah-%d-%d-%016x", int(k.kind), k.occurrence, h.Sum64())
}

type inlineChipMeasureKey struct {
	label     string
	maxWidthQ int
	font      ui.Font
}

type inlineChipMeasured struct {
	layout *ui.TextLayout
	width  float32
	height float32
	gen    uint64
}

type inlineChipMeasureCache struct {
	gen     uint64
	entries map[inlineChipMeasureKey]inlineChipMeasured
}

func (cache *inlineChipMeasureCache) beginBuild() {
	if cache != nil {
		cache.gen++
	}
}

func (cache *inlineChipMeasureCache) prune() {
	if cache == nil || len(cache.entries) == 0 {
		return
	}
	for k, v := range cache.entries {
		if v.gen != cache.gen {
			delete(cache.entries, k)
		}
	}
}

func (cache *inlineChipMeasureCache) shape(label string, maxLabelW float32, font ui.Font) inlineChipMeasured {
	q := int(math.Floor(float64(maxLabelW) * 2))
	key := inlineChipMeasureKey{
		label:     label,
		maxWidthQ: q,
		font:      font,
	}
	if cache != nil {
		if cache.entries == nil {
			cache.entries = make(map[inlineChipMeasureKey]inlineChipMeasured, 16)
		} else if hit, ok := cache.entries[key]; ok {
			hit.gen = cache.gen
			cache.entries[key] = hit
			return hit
		}
	}
	res := fitChipLabel(label, maxLabelW, font)
	if cache != nil {
		res.gen = cache.gen
		cache.entries[key] = res
	}
	return res
}

func fitChipLabel(label string, maxLabelW float32, font ui.Font) inlineChipMeasured {
	clean := sanitizeSingleLine(label)
	full := ui.ShapeText(clean, font, 0)
	fw, fh := full.Size()
	if maxLabelW <= 0 || fw <= maxLabelW {
		return inlineChipMeasured{layout: full, width: fw, height: fh}
	}
	const ellipsis = "…"
	ell := ui.ShapeText(ellipsis, font, 0)
	ew, eh := ell.Size()
	if maxLabelW <= ew {
		return inlineChipMeasured{layout: ell, width: ew, height: eh}
	}
	runes := []rune(clean)
	lo, hi := 0, len(runes)
	best := inlineChipMeasured{layout: ell, width: ew, height: eh}
	for lo < hi {
		mid := (lo + hi + 1) / 2
		candidate := string(runes[:mid]) + ellipsis
		layout := ui.ShapeText(candidate, font, 0)
		w, h := layout.Size()
		if w <= maxLabelW {
			best = inlineChipMeasured{layout: layout, width: w, height: h}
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
	bg      ui.Color
	border  ui.Color
	text    ui.Color
	iconInk ui.Color
}

type inlineToneTable struct {
	tok   *theme.Tokens
	tint  theme.Tint
	ready [4]bool
	tones [4]theme.Tone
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
	default:
		return icons.FileText()
	}
}

func resolveInlineChipColors(tok *theme.Tokens, tone theme.Tone, queued, interactive, disabled, hovered, pressed, focused bool) inlineChipColors {
	if disabled {
		bg := tok.Disabled.Surface
		if tok.Mode == theme.AppearanceBlack {
			bg = tok.Surface.Base
		}
		return inlineChipColors{
			bg:      bg,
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
	if tok.Mode == theme.AppearanceBlack {
		border := tone.Border
		if interactive {
			switch {
			case pressed:
				border = tok.Border.Strong
				textInk = tok.Text.Primary
			case hovered || focused:
				border = tone.Mark
				textInk = tok.Text.Primary
			}
		}
		return inlineChipColors{
			bg:      tok.Surface.Base,
			border:  border,
			text:    textInk,
			iconInk: iconInk,
		}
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
	runeIndex int
	icon      *ui.SVG
	measured  inlineChipMeasured
	colors    inlineChipColors
	showIcon  bool
	padLead   float32
	padTrail  float32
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
	p.Stroke(pill, item.colors.border, radius, theme.BorderWidthBase)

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
	p.TextLayout(item.measured.layout, textX, textY, item.colors.text)
}

func renderInlineTagText(c *ui.Context, o Options, tags []resolvedInlineTag, availWidth float32, allowInput *bool, tok *theme.Tokens) {
	c.Key("inline-text")
	container := ui.Column(c).MinWidth(0).Selectable()
	cache := ui.Local(container, "chip-measure-cache", func() inlineChipMeasureCache {
		return inlineChipMeasureCache{}
	})
	cache.beginBuild()
	defer cache.prune()

	fontFamily := ""
	if th := c.Theme(); th != nil {
		fontFamily = th.Font
	}
	chipFont := ui.Font{
		Family:     fontFamily,
		Size:       tok.Typography.Caption,
		Weight:     500,
		LineHeight: 1,
		Lang:       c.Locale(),
	}
	fullChromeW := inlineChipPadLead + inlineChipIconSize + inlineChipIconGap + inlineChipPadTrail
	marginX := inlineChipMarginX
	if availWidth > 0 && availWidth <= 2*marginX+12 {
		marginX = 0
	}
	maxPillW := float32(0)
	if availWidth > 0 {
		maxPillW = max(availWidth-2*marginX, 1)
	}
	showIcon := true
	padLead, padTrail := inlineChipPadLead, inlineChipPadTrail
	chromeW := fullChromeW
	maxLabelW := float32(0)
	if maxPillW > 0 {
		if maxPillW >= fullChromeW+10 {
			maxLabelW = maxPillW - fullChromeW
		} else {
			// Very narrow container: omit leading icon and tighten padding so
			// the truncated label or ellipsis stays visible inside the pill.
			showIcon = false
			padLead, padTrail = 2, 2
			chromeW = padLead + padTrail
			maxLabelW = max(maxPillW-chromeW, 1)
		}
	}

	paints := make([]inlineChipPaint, 0, len(tags))
	objectTexts := make(map[int]string, len(tags))
	usedKeys := make(map[inlineTagKey]int, len(tags))
	tones := inlineToneTable{tok: tok, tint: o.InlineTagTint}
	rtl := c.Direction() == ui.RightToLeft
	windowHidden := c.WindowHidden()

	container.Children(func() {
		c.Key("para")
		para := ui.RichText(c).MinWidth(0)
		para.Children(func() {
			cursor := 0
			runeOffset := 0
			for i, item := range tags {
				if item.tag.Start > cursor {
					plain := o.Text[cursor:item.tag.Start]
					c.Key(fmt.Sprintf("seg-%d", i))
					ui.Text(c, plain)
					runeOffset += utf8.RuneCountInString(plain)
				}

				measured := cache.shape(item.display, maxLabelW, chipFont)
				pillW := chromeW + measured.width
				if maxPillW > 0 && pillW > maxPillW {
					pillW = maxPillW
				}
				objW := pillW + 2*marginX

				baseKey := inlineTagKey{
					explicit: item.tag.ID != "",
					id:       item.tag.ID,
				}
				if !baseKey.explicit {
					baseKey.kind = item.tag.Kind
					baseKey.raw = item.raw
					baseKey.display = item.display
				}
				occ := usedKeys[baseKey]
				usedKeys[baseKey] = occ + 1
				tagKey := baseKey
				tagKey.occurrence = occ

				c.Key(inlineTagElementKey(tagKey))
				chip := ui.RichText(c, ui.Span{
					Text:          inlineObjectChar,
					ObjectWidth:   objW,
					ObjectHeight:  inlineChipAscent,
					ObjectDescent: inlineChipDescent,
				}).Label(item.display)
				if item.tag.Detail != "" {
					chip.Description(item.tag.Detail).Tooltip(item.tag.Detail)
				}
				hasAction := o.OnInlineTagClick != nil
				visuallyDisabled := false
				interactive := false
				if hasAction {
					inheritedDisabled := chip.IsDisabled()
					visuallyDisabled = item.tag.Disabled || inheritedDisabled
					if visuallyDisabled || windowHidden {
						chip.Disabled(true)
					} else {
						interactive = true
						chip.Role(ui.RoleButton).Focusable().Cursor(ui.CursorPointer)
						tok.ConfigureFocusRing(chip, false)
						captured := item.tag
						onClick := o.OnInlineTagClick
						chip.OnClick(func() {
							if allowInput != nil && !*allowInput {
								return
							}
							if onClick != nil {
								onClick(captured)
							}
						})
					}
				}

				hovered, pressed, focused := false, false, false
				if interactive {
					hovered, pressed, focused = chip.Hovered(), chip.Pressed(), chip.Focused()
				}
				colors := resolveInlineChipColors(tok, tones.tone(item.tag.Kind), o.Queued, interactive, visuallyDisabled, hovered, pressed, focused)
				paints = append(paints, inlineChipPaint{
					runeIndex: runeOffset,
					icon:      resolveInlineChipIcon(item.tag.Kind, item.display, item.tag.Detail),
					measured:  measured,
					colors:    colors,
					showIcon:  showIcon,
					padLead:   padLead,
					padTrail:  padTrail,
				})
				objectTexts[runeOffset] = item.raw
				runeOffset++
				cursor = item.tag.End
			}
			if cursor < len(o.Text) {
				c.Key("seg-tail")
				ui.Text(c, o.Text[cursor:])
			}
		})

		chipRadius := tok.Radius.Small
		para.DrawObjects(func(p *ui.Painter, at int, r ui.Rect) {
			idx := sort.Search(len(paints), func(i int) bool { return paints[i].runeIndex >= at })
			if idx >= len(paints) || paints[idx].runeIndex != at {
				return
			}
			paintInlineChip(p, paints[idx], r, rtl, chipRadius)
		})
	})

	container.CopyData(func(parts []ui.SelectedText) transfer.Data {
		return transfer.TextData(selectedInlineText(parts, objectTexts))
	})
}
