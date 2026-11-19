package gallery

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const contextPercentID = "context-percent-standard"

func percentCopy(locale, key string) string { return galleryText(locale, "contextPercent"+key) }

func formatContextTokens(tokens float64) string {
	if tokens <= 0 {
		return "0"
	}
	if tokens >= 1000 {
		k := tokens / 1000
		if math.Abs(k-math.Round(k)) < 0.05 {
			return fmt.Sprintf("%.0fk", math.Round(k))
		}
		return fmt.Sprintf("%.1fk", k)
	}
	return fmt.Sprintf("%.0f", tokens)
}

type contextPercentCodeKey struct {
	Locale              string
	Used                float64
	Unknown, Categories bool
}
type contextPercentDemo struct {
	Used                             float64
	Unknown, Categories, initialized bool
	compacting                       bool
	compactDue                       time.Time
	compactFrom, compactTo           float64
	locale                           string
	lastFeedback                     string
	capacity                         *meter.ContextCapacityState
	code                             exampleCodeCache[contextPercentCodeKey]
}
type contextPercentFamily struct{ Form, Preview, Module contextPercentDemo }

func (d *contextPercentDemo) init() {
	if !d.initialized {
		d.Used, d.Categories, d.initialized = 67, true, true
	}
}

func (d *contextPercentDemo) buffer() *meter.ContextAmount {
	d.init()
	if d.Unknown || !d.Categories || d.Used > 92 {
		return nil
	}
	return &meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"}
}

func (d *contextPercentDemo) advance(c *ui.Context, locale string) {
	if !d.compacting {
		return
	}
	if d.compactDue.IsZero() {
		d.compactDue = c.Now().Add(1500 * time.Millisecond)
	}
	if remaining := d.compactDue.Sub(c.Now()); remaining > 0 {
		c.After(remaining)
		return
	}
	d.compacting = false
	d.compactDue = time.Time{}
	d.Used = d.compactTo
	d.lastFeedback = galleryText(locale, "contextPercentCompacted", map[string]any{
		"from": fmt.Sprintf("%.1f%%", d.compactFrom),
		"to":   fmt.Sprintf("%.1f%%", d.compactTo),
	})
}

func (d *contextPercentDemo) snapshot(locale, window string) meter.ContextSnapshot {
	d.init()
	const windowTokens = 200000.0
	usedTokens := math.Round(d.Used * windowTokens / 100)
	if d.capacity != nil && d.locale == locale {
		old := d.capacity.Snapshot()
		if old.Ref.Window == window && old.Used.Amount == usedTokens && old.Used.Known == !d.Unknown && (len(old.Categories) > 0) == (d.Categories && !d.Unknown && usedTokens > 0) {
			return old
		}
	}
	bufTokens := 0.0
	if b := d.buffer(); b != nil {
		bufTokens = b.Amount
	}
	remTokens := max(0, windowTokens-usedTokens-bufTokens)
	v := meter.ContextSnapshot{
		Readable:  !d.Unknown,
		Ref:       meter.ContextRef{Program: "synthetic", Session: "reading-standard", Window: window, Snapshot: "demo", Source: "local-example"},
		Used:      meter.ContextAmount{Known: !d.Unknown, Amount: usedTokens, Text: formatContextTokens(usedTokens)},
		Window:    meter.ContextAmount{Known: true, Amount: windowTokens, Text: "200k"},
		Remaining: meter.ContextAmount{Known: !d.Unknown, Amount: remTokens, Text: formatContextTokens(remTokens)},
	}
	if d.Categories && !d.Unknown && usedTokens > 0 {
		sys := math.Round(usedTokens * 0.15)
		files := math.Round(usedTokens * 0.35)
		hist := math.Round(usedTokens * 0.32)
		tools := max(0, usedTokens-sys-files-hist)
		v.CategoriesComparable = true
		v.Categories = []meter.ContextCategory{
			{ID: "system", Name: percentCopy(locale, "System"), Value: meter.ContextAmount{Known: true, Amount: sys, Text: formatContextTokens(sys)}, Readable: true},
			{ID: "files", Name: percentCopy(locale, "Files"), Value: meter.ContextAmount{Known: true, Amount: files, Text: formatContextTokens(files)}, Readable: true},
			{ID: "history", Name: percentCopy(locale, "History"), Value: meter.ContextAmount{Known: true, Amount: hist, Text: formatContextTokens(hist)}, Readable: true},
			{ID: "tools", Name: percentCopy(locale, "Tools"), Value: meter.ContextAmount{Known: true, Amount: tools, Text: formatContextTokens(tools)}, Readable: true},
		}
	}
	return v
}

func renderContextPercent(c *ui.Context, d *contextPercentDemo, window string) {
	locale := c.Locale()
	d.advance(c, locale)
	v := d.snapshot(locale, window)
	if d.capacity == nil {
		d.capacity = meter.NewContextCapacityState(v)
	} else {
		old := d.capacity.Snapshot()
		if old.Used != v.Used || old.Remaining != v.Remaining || old.Readable != v.Readable || d.locale != locale || len(old.Categories) != len(v.Categories) {
			d.capacity.Update(old.Ref, v)
		}
	}
	d.locale = locale
	ui.Row(c).Wrap().Gap(theme.SpaceSection).AlignItems(ui.Center).Children(func() {
		c.Key("number")
		meter.ContextPercent(c, v).FontSize(theme.FontSection).FontWeight(600)
		c.Key("circle")
		meter.ContextCapacityWith(c, d.capacity, meter.ContextCapacityOptions{
			Buffer:     d.buffer(),
			Compacting: d.compacting,
			Read: func(r meter.ContextRead) {
				if r.Category == "" {
					d.lastFeedback = percentCopy(locale, "ReadFull")
					return
				}
				name := r.Category
				for _, cat := range v.Categories {
					if cat.ID == r.Category {
						name = cat.Name
						break
					}
				}
				d.lastFeedback = galleryText(locale, "contextPercentReadCategory", map[string]any{"category": name})
			},
			OnCompact: func() {
				if d.compacting {
					return
				}
				next := math.Round(d.Used * 0.36)
				if next < 16 && d.Used > 16 {
					next = 16
				}
				d.compacting = true
				d.compactFrom = d.Used
				d.compactTo = next
				d.compactDue = c.Now().Add(1500 * time.Millisecond)
				d.lastFeedback = percentCopy(locale, "Compacting")
				c.After(1500 * time.Millisecond)
			},
		})
	})
}

func contextPercentSource(d *contextPercentDemo, locale string) string {
	d.init()
	return d.code.get(contextPercentCodeKey{locale, d.Used, d.Unknown, d.Categories}, func() string {
		v := d.snapshot(locale, "percent-form")
		code := fmt.Sprintf(`snapshot := meter.ContextSnapshot{
    Readable:  %t,
    Used:      meter.ContextAmount{Known: %t, Amount: %g, Text: %q},
    Window:    meter.ContextAmount{Known: %t, Amount: %g, Text: %q},
    Remaining: meter.ContextAmount{Known: %t, Amount: %g, Text: %q},
}
`,
			v.Readable,
			v.Used.Known, v.Used.Amount, v.Used.Text,
			v.Window.Known, v.Window.Amount, v.Window.Text,
			v.Remaining.Known, v.Remaining.Amount, v.Remaining.Text)
		if len(v.Categories) > 0 {
			code += "snapshot.CategoriesComparable = true\nsnapshot.Categories = []meter.ContextCategory{\n"
			for _, cat := range v.Categories {
				code += fmt.Sprintf("    {ID: %q, Name: %q, Value: meter.ContextAmount{Known: true, Amount: %g, Text: %q}, Readable: true},\n", cat.ID, cat.Name, cat.Value.Amount, cat.Value.Text)
			}
			code += "}\n"
		}
		bufLine := ""
		if b := d.buffer(); b != nil {
			bufLine = fmt.Sprintf("\n    Buffer:     &meter.ContextAmount{Known: true, Amount: %g, Text: %q},", b.Amount, b.Text)
		}
		return code + fmt.Sprintf(`
// Retain capacity on the original host object, outside View.
capacity := meter.NewContextCapacityState(snapshot)

// In View, use the shared reading and two-stage capacity popover.
meter.ContextPercent(c, snapshot)
meter.ContextCapacityWith(c, capacity, meter.ContextCapacityOptions{%s
    Compacting: compacting,
    Read:       handleRead,
    OnCompact:  handleCompact,
})

// The same occupancy tone can be used by other native indicators.
tone := meter.ContextPercentColor(c, snapshot)
_ = tone
`, bufLine)
	})
}

func (s *State) contextPercentSections() []documentSection {
	d := &s.ContextPercents.Form
	window := "percent-form"
	if s.Browser.ModuleStageOnly {
		d, window = &s.ContextPercents.Module, "percent-module"
	}
	return []documentSection{{ID: "usage", Title: percentCopy(s.locale, "Example"), Body: func(c *ui.Context, width float32) {
		if !s.Browser.ModuleStageOnly {
			ui.Text(c, percentCopy(c.Locale(), "Description")).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted)
		}
		var feedback func()
		if d.lastFeedback != "" {
			feedback = func() {
				ui.Text(c, d.lastFeedback).Role(ui.RoleStatus).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
			}
		}
		s.documentExample(c, documentExampleOptions{ID: contextPercentID, Label: percentCopy(c.Locale(), "Name"), Code: contextPercentSource(d, c.Locale()), Preview: func() {
			renderContextPercent(c, d, window)
		}, Settings: func() {
			ui.Row(c).Wrap().Gap(theme.SpaceInline).Children(func() {
				for _, item := range []struct {
					name string
					used float64
				}{{"Normal", 67}, {"Elevated", 82}, {"High", 95}, {"Zero", 0}, {"Overflow", 110}} {
					button.Button(c, percentCopy(c.Locale(), item.name), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small}}).OnClick(func() {
						d.compacting, d.compactDue = false, time.Time{}
						d.Used, d.Unknown, d.lastFeedback = item.used, false, ""
					})
				}
			})
			checkbox.Checkbox(c, &d.Unknown, checkbox.CheckboxOptions{Label: percentCopy(c.Locale(), "Unknown")})
			checkbox.Checkbox(c, &d.Categories, checkbox.CheckboxOptions{Label: percentCopy(c.Locale(), "Categories")})
			ui.Text(c, percentCopy(c.Locale(), "Bands")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
		}, Feedback: feedback})
	}}, {ID: "contract", Title: percentCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, percentCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
	}}}
}

func contextPercentCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 230, ID: contextPercentID, Name: percentCopy("zh-Hans", "Name"), ShortName: percentCopy("zh-Hans", "Name"), Purpose: percentCopy("zh-Hans", "Description"), NavigationGroup: "视觉标准", NavigationModule: "读数标准", Category: "数据展示", Doc: "docs/components/context-percent.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.contextPercentSections() {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
				ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
				section.Body(c, size.ContentWidth)
			})
		}
	}, sections: func(s *State) []documentSection { return s.contextPercentSections() }}
}
