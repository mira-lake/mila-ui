package appearance

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/designcore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const customFontChoicePrefix = "\x00custom-font:"

func (m messages) defaultUIFontChoices() []FontChoice {
	return []FontChoice{
		{ID: "system", Label: m.text("appearanceFontSystem")},
		{ID: "inter", Label: "Inter", Family: "Inter"},
		{ID: "geist", Label: "Geist", Family: "Geist"},
		{ID: "ibm-plex", Label: "IBM Plex Sans", Family: "IBM Plex Sans"},
		{ID: "sf-pro", Label: "SF Pro Text", Family: "SF Pro Text"},
		{ID: "segoe-ui", Label: "Segoe UI", Family: "Segoe UI"},
	}
}

func (m messages) defaultMonoFontChoices() []FontChoice {
	return []FontChoice{
		{ID: "system", Label: m.text("appearanceMonoSystem")},
		{ID: "geist-mono", Label: "Geist Mono", Family: "Geist Mono"},
		{ID: "jetbrains-mono", Label: "JetBrains Mono", Family: "JetBrains Mono"},
		{ID: "cascadia-mono", Label: "Cascadia Mono", Family: "Cascadia Mono"},
		{ID: "menlo", Label: "Menlo", Family: "Menlo"},
	}
}

func (m messages) readingFontChoices() []FontChoice {
	return []FontChoice{
		{ID: "follow", Label: m.text("appearanceReadingFontFollow")},
		{ID: "serif", Label: m.text("appearanceReadingFontSerif"), Family: "Georgia, serif"},
		{ID: "custom", Label: m.text("appearanceReadingFontCustom")},
	}
}

func fontStackLead(stack string) string {
	lead, _, _ := strings.Cut(stack, ",")
	return strings.Trim(strings.TrimSpace(lead), `"'`)
}

func defaultFontChoiceID(choices []FontChoice) string {
	for _, ch := range choices {
		if strings.TrimSpace(ch.Family) == "" {
			return ch.ID
		}
	}
	return ""
}

func matchFontChoiceID(stack string, choices []FontChoice) string {
	if len(choices) == 0 {
		return ""
	}
	if strings.TrimSpace(stack) == "" {
		return defaultFontChoiceID(choices)
	}
	lead := fontStackLead(stack)
	for _, ch := range choices {
		if strings.TrimSpace(ch.Family) != "" && strings.EqualFold(fontStackLead(ch.Family), lead) {
			return ch.ID
		}
	}
	if lead == "" {
		return defaultFontChoiceID(choices)
	}
	return customFontChoicePrefix + lead
}

func customFontMissingLabels(id string) map[string]string {
	if label, ok := strings.CutPrefix(id, customFontChoicePrefix); ok && label != "" {
		return map[string]string{id: label}
	}
	return nil
}

func fontFamilyForID(id string, choices []FontChoice) string {
	for _, ch := range choices {
		if ch.ID == id {
			return ch.Family
		}
	}
	return ""
}

func uiFontFamilyForChoice(id string, choices []FontChoice, hostFamily string) string {
	fam := fontFamilyForID(id, choices)
	if fam == "" {
		return ""
	}
	hostFamily = strings.TrimSpace(hostFamily)
	if hostFamily == "" {
		return fam
	}
	if id == "geist" && strings.Contains(strings.ToLower(fontStackLead(hostFamily)), "geist") {
		return fam + ", " + hostFamily
	}
	if _, tail, ok := strings.Cut(hostFamily, ","); ok {
		if tail = strings.TrimSpace(tail); tail != "" {
			return fam + ", " + tail
		}
	}
	return fam
}

func fontPickerOptions(choices []FontChoice) []picker.SelectOption {
	out := make([]picker.SelectOption, 0, len(choices))
	for _, ch := range choices {
		out = append(out, picker.SelectOption{ID: ch.ID, Label: ch.Label})
	}
	return out
}

func isBuiltinSerifStack(stack string) bool {
	var parts [3]string
	n := 0
	for item := range strings.SplitSeq(stack, ",") {
		name := strings.Trim(strings.TrimSpace(item), `"'`)
		if name == "" {
			continue
		}
		if n >= len(parts) {
			return false
		}
		parts[n] = name
		n++
	}
	return n == 2 && strings.EqualFold(parts[0], "Georgia") && strings.EqualFold(parts[1], "serif")
}

func (p *panel) layoutSection() {
	resetZoom := func() {
		if p.opts.OnZoomChange != nil && p.enabled() {
			p.opts.OnZoomChange(1)
		}
	}
	resetWidth := func() {
		if p.opts.OnReadingWidthChange != nil && p.enabled() {
			p.opts.OnReadingWidthChange(ReadingWidthRegular)
		}
	}
	p.section("appearanceSecLayout", LayoutModifiedCount, func() {
		p.resetLayoutDrafts()
		resetZoom()
		resetWidth()
		p.updateTheme(func(t *theme.AppearanceOptions) { t.Typography = theme.TypographyOptions{} })
	}, func(sc *settings.Scope) {
		zoom := p.row("appearanceZoom", func(v SettingsValue) bool { return isZoomModified(v.Zoom) }, resetZoom)
		sc.Row(zoom, func() {
			levels := theme.ZoomLevels()
			list := make([]segmented.SegmentOption, 0, len(levels))
			for _, z := range levels {
				id := zoomStopID(z)
				list = append(list, segmented.SegmentOption{ID: id, Label: id + "%"})
			}
			p.segments(zoom, nil, func() string { return zoomLevelID(p.value.Get().Zoom) }, func() []segmented.SegmentOption { return list }, func(id string) {
				if p.opts.OnZoomChange != nil {
					p.opts.OnZoomChange(zoomFromID(id))
				}
			})
		})
		width := p.row("appearanceReadingWidth", func(v SettingsValue) bool { return effectiveReadingWidth(v.ReadingWidth) != ReadingWidthRegular }, resetWidth)
		sc.Row(width, func() {
			p.segments(width, nil, func() string { return string(effectiveReadingWidth(p.value.Get().ReadingWidth)) }, func() []segmented.SegmentOption {
				m := p.locale()
				return []segmented.SegmentOption{
					{ID: string(ReadingWidthRegular), Label: m.text("appearanceReadingWidthRegular")},
					{ID: string(ReadingWidthWide), Label: m.text("appearanceReadingWidthWide")},
					{ID: string(ReadingWidthFull), Label: m.text("appearanceReadingWidthFull")},
				}
			}, func(id string) {
				if p.opts.OnReadingWidthChange != nil {
					p.opts.OnReadingWidthChange(effectiveReadingWidth(ReadingWidth(id)))
				}
			})
		})
		p.readingSizeRow(sc)
		p.fontRows(sc)
		p.advancedTypography(sc)
	})
}

func (p *panel) fontRows(sc *settings.Scope) {
	o := p.opts
	fonts := func(read func() []FontChoice, defaults func(messages) []FontChoice) *ui.Memo[*[]FontChoice] {
		return ui.NewMemoFunc(func() *[]FontChoice {
			var list []FontChoice
			if read != nil {
				list = read()
			}
			if len(list) == 0 {
				list = defaults(p.locale())
			} else {
				list = slices.Clone(list)
			}
			return &list
		}, func(a, b *[]FontChoice) bool { return slices.Equal(*a, *b) })
	}
	uiFonts := fonts(o.UIFonts, messages.defaultUIFontChoices)
	monoFonts := fonts(o.MonoFonts, messages.defaultMonoFontChoices)
	setUI := func(fam string) { p.applyTheme(func(t *theme.AppearanceOptions) { t.Typography.UIFont = fam }) }
	setMono := func(fam string) { p.applyTheme(func(t *theme.AppearanceOptions) { t.Typography.MonoFont = fam }) }

	uiSelected := func() string { return matchFontChoiceID(p.value.Get().Theme.Typography.UIFont, *uiFonts.Get()) }
	uiRow := p.row("appearanceUIFont", func(v SettingsValue) bool { return strings.TrimSpace(v.Theme.Typography.UIFont) != "" }, func() { setUI("") })
	sc.Row(uiRow, func() {
		p.selectFieldWith(picker.SelectOptions{
			Label:         uiRow.Title,
			Placeholder:   p.label("appearanceFontSystem"),
			MissingLabels: func() map[string]string { return customFontMissingLabels(uiSelected()) },
		}, uiSelected, func() []picker.SelectOption { return fontPickerOptions(*uiFonts.Get()) }, func(id string) {
			if strings.HasPrefix(id, customFontChoicePrefix) {
				return
			}
			setUI(uiFontFamilyForChoice(id, *uiFonts.Peek(), readers.PeekText(o.HostUIFont)))
		}, nil)
	})

	monoSelected := func() string { return matchFontChoiceID(p.value.Get().Theme.Typography.MonoFont, *monoFonts.Get()) }
	mono := p.row("appearanceMonoFont", func(v SettingsValue) bool { return strings.TrimSpace(v.Theme.Typography.MonoFont) != "" }, func() { setMono("") })
	sc.Row(mono, func() {
		p.selectFieldWith(picker.SelectOptions{
			Label:         mono.Title,
			Placeholder:   p.label("appearanceMonoSystem"),
			MissingLabels: func() map[string]string { return customFontMissingLabels(monoSelected()) },
		}, monoSelected, func() []picker.SelectOption { return fontPickerOptions(*monoFonts.Get()) }, func(id string) {
			if strings.HasPrefix(id, customFontChoicePrefix) {
				return
			}
			setMono(fontFamilyForID(id, *monoFonts.Peek()))
		}, nil)
	})
}

// Choosing Custom opens a draft even when there is no stack to commit.
// A host echo must keep it open while the user edits through an empty value.
type readingFont struct {
	id, draft *ui.Signal[string]
	shared    string
}

func (f *readingFont) sync(shared string) {
	f.shared = shared
	switch {
	case strings.TrimSpace(shared) == "":
		f.id.Set("follow")
		f.draft.Set("")
	case isBuiltinSerifStack(shared):
		f.id.Set("serif")
		f.draft.Set("")
	default:
		f.id.Set("custom")
		f.draft.Set(shared)
	}
}

func readingFontEquivalent(a, b string) bool {
	return a == b || designcore.NormalizeFontStack(a, false) == designcore.NormalizeFontStack(b, false)
}

func (p *panel) setReadingFontChecked(stack string) {
	p.font.shared = stack
	p.applyTheme(func(t *theme.AppearanceOptions) { t.Typography.ReadingFont = stack })
	if !*p.alive {
		return
	}
	got := p.value.Peek().Theme.Typography.ReadingFont
	if readingFontEquivalent(got, stack) {
		p.font.shared = got
		return
	}
	p.font.sync(got)
}

func (p *panel) advancedTypography(sc *settings.Scope) {
	base := func(v SettingsValue) bool { return isBaseSizeModified(v.Theme) }
	font := func(v SettingsValue) bool { return strings.TrimSpace(v.Theme.Typography.ReadingFont) != "" }
	f := &p.font
	summary := func() string {
		choices := p.locale().readingFontChoices()
		for _, ch := range choices {
			if ch.ID == f.id.Get() {
				return fmt.Sprintf("%s · %s", formatDIP(effectiveBaseSize(p.value.Get().Theme)), ch.Label)
			}
		}
		return ""
	}
	baseStops := make([]segmented.SegmentOption, 0, int(theme.BaseSizeMax-theme.BaseSizeMin)+1)
	for sz := int(theme.BaseSizeMin); sz <= int(theme.BaseSizeMax); sz++ {
		s := strconv.Itoa(sz)
		baseStops = append(baseStops, segmented.SegmentOption{ID: s, Label: s})
	}
	p.disclosure(sc, p.state.AdvancedTypographyOpen, "appearanceAdvancedTypo", summary, func(v SettingsValue) bool {
		return base(v) || font(v)
	}, func() {
		p.applyTheme(func(t *theme.AppearanceOptions) { t.Typography.BaseSize = 0; t.Typography.ReadingFont = "" })
		// A rejected or partial reset can leave the watched font unchanged.
		if *p.alive {
			f.sync(p.value.Peek().Theme.Typography.ReadingFont)
			if f.id.Peek() != "custom" {
				f.draft.Set("")
			}
		}
	}, func(sub *settings.Scope) {
		setBase := func(size float32) { p.applyTheme(func(t *theme.AppearanceOptions) { t.Typography.BaseSize = size }) }
		size := p.row("appearanceBaseSize", base, func() { setBase(0) })
		sub.Row(size, func() {
			p.segments(size, nil, func() string { return baseSizeOptionID(p.value.Get().Theme) }, func() []segmented.SegmentOption {
				return baseStops
			}, func(id string) {
				if v, err := strconv.Atoi(id); err == nil {
					setBase(float32(v))
				}
			})
		})
		follow := func() { f.id.Set("follow"); f.draft.Set(""); p.setReadingFontChecked("") }
		row := p.row("appearanceReadingFont", font, follow)
		sub.Row(row, func() {
			p.selectField(row.Title, f.id.Get, func() []picker.SelectOption { return fontPickerOptions(p.locale().readingFontChoices()) },
				func(id string) {
					f.id.Set(id)
					switch id {
					case "serif":
						p.setReadingFontChecked("Georgia, serif")
					case "custom":
						if draft := f.draft.Peek(); strings.TrimSpace(draft) != "" {
							p.setReadingFontChecked(draft)
						}
					default:
						follow()
					}
				}, func() {
					ui.Show(func() bool { return f.id.Get() == "custom" }, func() {
						input.Input(f.draft, input.Options{
							Label:       p.label("appearanceReadingFontCustom"),
							Placeholder: prop.Str("Newsreader, Georgia, serif"),
							Size:        button.Small,
						}).OnChange(func() {
							if p.enabled() && f.id.Peek() == "custom" {
								p.setReadingFontChecked(f.draft.Peek())
							}
						})
					})
				})
		})
	})
}
