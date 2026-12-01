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

const contextPercentCompactDelay = 4500 * time.Millisecond

type contextPercentCodeKey struct {
	Locale              string
	Used                float64
	Summary             float64
	Unknown, Categories bool
}
type contextPercentDemo struct {
	Used                             float64
	Unknown, Categories, initialized bool
	Fail                             bool
	Compaction                       meter.ContextCompaction
	request                          int
	compactDue                       time.Time
	compactFrom, compactTo           float64
	compactSummaryAdd                float64
	compactReleased                  float64
	summaryTokens                    float64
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

func (d *contextPercentDemo) categorySplit(usedTokens float64) (sys, files, tools, summary, hist float64) {
	if usedTokens <= 0 {
		return 0, 0, 0, 0, 0
	}
	summary = min(d.summaryTokens, math.Round(usedTokens*0.45))
	rem := max(0, usedTokens-summary)
	sys = math.Round(rem * 0.14)
	files = math.Round(rem * 0.22)
	tools = math.Round(rem * 0.14)
	hist = max(0, rem-sys-files-tools)
	return sys, files, tools, summary, hist
}

func (d *contextPercentDemo) startCompact(c *ui.Context, locale string) {
	if d.Unknown || d.Compaction.Phase == meter.ContextCompactionRunning {
		return
	}
	const windowTokens = 200000.0
	usedTokens := math.Round(d.Used * windowTokens / 100)
	_, _, _, _, hist := d.categorySplit(usedTokens)
	d.request++
	var targets []meter.ContextCompactionTarget
	var summaryAdd, released float64
	if d.Categories && hist > 12000 {
		fold := math.Round((hist - 8000) * 0.82)
		if fold < 4000 {
			fold = math.Round(hist * 0.6)
		}
		summaryAdd = math.Round(fold * 0.14)
		released = max(0, fold-summaryAdd)
		targets = []meter.ContextCompactionTarget{{CategoryID: "history", Amount: fold}}
	} else {
		nextUsed := math.Round(usedTokens * 0.42)
		if nextUsed < 32000 && usedTokens > 32000 {
			nextUsed = 32000
		}
		released = max(0, usedTokens-nextUsed)
		if d.Categories && released > 0 {
			summaryAdd = math.Round(released * 0.12)
			targets = []meter.ContextCompactionTarget{{CategoryID: "history", Amount: min(hist, released+summaryAdd)}}
		}
	}
	nextUsed := max(0, usedTokens-released)
	d.compactFrom = d.Used
	d.compactTo = math.Round(nextUsed/windowTokens*1000) / 10
	d.compactSummaryAdd = summaryAdd
	d.compactReleased = released
	d.Compaction = meter.ContextCompaction{
		ID:                fmt.Sprintf("percent-compact-%d", d.request),
		Phase:             meter.ContextCompactionRunning,
		Targets:           targets,
		SummaryCategoryID: "summary",
	}
	d.compactDue = c.Now().Add(contextPercentCompactDelay)
	d.lastFeedback = percentCopy(locale, "Compacting")
	c.After(contextPercentCompactDelay)
}

func (d *contextPercentDemo) advance(c *ui.Context, locale string) {
	if d.Compaction.Phase != meter.ContextCompactionRunning {
		return
	}
	if d.compactDue.IsZero() {
		d.compactDue = c.Now().Add(contextPercentCompactDelay)
	}
	if remaining := d.compactDue.Sub(c.Now()); remaining > 0 {
		c.After(remaining)
		return
	}
	d.compactDue = time.Time{}
	if d.Fail {
		d.Compaction.Phase = meter.ContextCompactionFailed
		d.Compaction.Detail = windowCopy(locale, "FailureDetail")
		d.lastFeedback = d.Compaction.Detail
		return
	}
	d.Used = d.compactTo
	d.summaryTokens += d.compactSummaryAdd
	d.Compaction.Phase = meter.ContextCompactionDone
	d.Compaction.Released = meter.ContextAmount{Known: true, Amount: d.compactReleased, Text: formatContextTokens(d.compactReleased)}
	d.Compaction.Detail = windowCopy(locale, "Retained")
	d.lastFeedback = galleryText(locale, "contextPercentCompacted", map[string]any{
		"from": fmt.Sprintf("%.1f%%", d.compactFrom),
		"to":   fmt.Sprintf("%.1f%%", d.compactTo),
	})
}

func (d *contextPercentDemo) snapshot(locale, window string) meter.ContextSnapshot {
	d.init()
	const windowTokens = 200000.0
	usedTokens := math.Round(d.Used * windowTokens / 100)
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
		sys, files, tools, summary, hist := d.categorySplit(usedTokens)
		v.CategoriesComparable = true
		v.Categories = []meter.ContextCategory{
			{ID: "system", Name: percentCopy(locale, "System"), Value: meter.ContextAmount{Known: true, Amount: sys, Text: formatContextTokens(sys)}, Color: meter.UsageColor(contextDemoColorSlot("system")), Readable: true},
			{ID: "files", Name: percentCopy(locale, "Files"), Value: meter.ContextAmount{Known: true, Amount: files, Text: formatContextTokens(files)}, Color: meter.UsageColor(contextDemoColorSlot("files")), Readable: true},
			{ID: "tools", Name: percentCopy(locale, "Tools"), Value: meter.ContextAmount{Known: true, Amount: tools, Text: formatContextTokens(tools)}, Color: meter.UsageColor(contextDemoColorSlot("tools")), Readable: true},
			{ID: "summary", Name: windowCopy(locale, "Summary"), Value: meter.ContextAmount{Known: true, Amount: summary, Text: formatContextTokens(summary)}, Color: meter.UsageColor(contextDemoColorSlot("summary")), Readable: summary > 0},
			{ID: "history", Name: percentCopy(locale, "History"), Value: meter.ContextAmount{Known: true, Amount: hist, Text: formatContextTokens(hist)}, Color: meter.UsageColor(contextDemoColorSlot("messages")), Readable: true},
		}
	}
	return v
}

func contextPercentSnapshotsEqual(a, b meter.ContextSnapshot) bool {
	if a.Readable != b.Readable || a.Used != b.Used || a.Window != b.Window || a.Remaining != b.Remaining || len(a.Categories) != len(b.Categories) {
		return false
	}
	for i := range a.Categories {
		if a.Categories[i] != b.Categories[i] {
			return false
		}
	}
	return true
}

func renderContextPercent(c *ui.Context, d *contextPercentDemo, window string) {
	locale := c.Locale()
	d.advance(c, locale)
	v := d.snapshot(locale, window)
	if d.capacity == nil {
		d.capacity = meter.NewContextCapacityState(v)
	} else {
		old := d.capacity.Snapshot()
		if !contextPercentSnapshotsEqual(old, v) || d.locale != locale {
			d.capacity.Update(old.Ref, v)
		}
	}
	d.locale = locale
	ui.Row(c).Wrap().Gap(theme.SpaceSection).AlignItems(ui.Center).Children(func() {
		c.Key("number")
		meter.ContextPercent(c, v).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
		c.Key("circle")
		meter.ContextCapacityWith(c, d.capacity, meter.ContextCapacityOptions{
			Buffer:          d.buffer(),
			ReserveLabel:    windowCopy(locale, "Reserve"),
			Compaction:      d.Compaction,
			CompactDisabled: d.Unknown,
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
			OnCompact: func() { d.startCompact(c, locale) },
		})
	})
}

func contextPercentSource(d *contextPercentDemo, locale string) string {
	d.init()
	return d.code.get(contextPercentCodeKey{locale, d.Used, d.summaryTokens, d.Unknown, d.Categories}, func() string {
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
				code += fmt.Sprintf("    {ID: %q, Name: %q, Value: meter.ContextAmount{Known: true, Amount: %g, Text: %q}, Readable: %t},\n", cat.ID, cat.Name, cat.Value.Amount, cat.Value.Text, cat.Readable)
			}
			code += "}\n"
		}
		bufLine := ""
		if b := d.buffer(); b != nil {
			bufLine = fmt.Sprintf("\n    Buffer:       &meter.ContextAmount{Known: true, Amount: %g, Text: %q},\n    ReserveLabel: %q,", b.Amount, b.Text, windowCopy(locale, "Reserve"))
		}
		return code + fmt.Sprintf(`
// Retain capacity on the original host object, outside View.
capacity := meter.NewContextCapacityState(snapshot)

// In View, use the shared reading and ContextWindow-aligned capacity popover.
meter.ContextPercent(c, snapshot)
meter.ContextCapacityWith(c, capacity, meter.ContextCapacityOptions{%s
    Compaction: compaction,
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
			ui.Text(c, percentCopy(c.Locale(), "Description")).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted)
		}
		var feedback func()
		if d.lastFeedback != "" {
			feedback = func() {
				ui.Text(c, d.lastFeedback).Role(ui.RoleStatus).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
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
					button.Button(c, percentCopy(c.Locale(), item.name), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).OnClick(func() {
						d.Compaction, d.compactDue = meter.ContextCompaction{}, time.Time{}
						d.summaryTokens = 0
						d.Used, d.Unknown, d.lastFeedback = item.used, false, ""
					})
				}
				button.Button(c, windowCopy(c.Locale(), "Cancel"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).
					Disabled(d.Compaction.Phase != meter.ContextCompactionRunning).
					OnClick(func() {
						d.Compaction.Phase = meter.ContextCompactionCancelled
						d.compactDue = time.Time{}
						d.lastFeedback = ""
					})
			})
			checkbox.Checkbox(c, &d.Unknown, checkbox.Options{Label: percentCopy(c.Locale(), "Unknown")})
			checkbox.Checkbox(c, &d.Categories, checkbox.Options{Label: percentCopy(c.Locale(), "Categories")})
			checkbox.Checkbox(c, &d.Fail, checkbox.Options{Label: windowCopy(c.Locale(), "FailNext")})
			ui.Text(c, percentCopy(c.Locale(), "Bands")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
		}, Feedback: feedback})
	}}, {ID: "contract", Title: percentCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, percentCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
	}}}
}

func contextPercentCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 230, ID: contextPercentID, Name: percentCopy("zh-Hans", "Name"), ShortName: percentCopy("zh-Hans", "Name"), Purpose: percentCopy("zh-Hans", "Description"), NavigationGroup: "视觉标准", NavigationModule: "读数标准", Category: "数据展示", Topic: "context-percent", sourceFile: "context_percent.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.contextPercentSections() {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
				ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
				section.Body(c, size.ContentWidth)
			})
		}
	}, sections: func(s *State) []documentSection { return s.contextPercentSections() }}
}
