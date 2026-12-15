package gallery

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	contextDemoCompaction
	Used, summaryTokens       *ui.Signal[float64]
	Unknown, Categories, Fail *ui.Signal[bool]
	lastFeedback              *ui.Signal[string]
	compactFrom, compactTo    float64
	compactSummaryAdd         float64
	compactReleased           float64
	capacity                  *meter.ContextCapacityState
	code                      exampleCodeCache
}
type contextPercentFamily struct{ Form, Preview, Module contextPercentDemo }

func (d *contextPercentDemo) init() {
	if d.Used != nil {
		return
	}
	d.contextDemoCompaction.init()
	d.Used = ui.NewSignal(67.0)
	d.summaryTokens = ui.NewSignal(0.0)
	d.Unknown = ui.NewSignal(false)
	d.Categories = ui.NewSignal(true)
	d.Fail = ui.NewSignal(false)
	d.lastFeedback = ui.NewSignal("")
}

func (d *contextPercentDemo) buffer() *meter.ContextAmount {
	d.init()
	if d.Unknown.Get() || !d.Categories.Get() || d.Used.Get() > 92 {
		return nil
	}
	return &meter.ContextAmount{Known: true, Amount: 16000, Text: "16k"}
}

func (d *contextPercentDemo) categorySplit(usedTokens float64) (sys, files, tools, summary, hist float64) {
	if usedTokens <= 0 {
		return 0, 0, 0, 0, 0
	}
	summary = min(d.summaryTokens.Get(), math.Round(usedTokens*0.45))
	rem := max(0, usedTokens-summary)
	sys = math.Round(rem * 0.14)
	files = math.Round(rem * 0.22)
	tools = math.Round(rem * 0.14)
	hist = max(0, rem-sys-files-tools)
	return sys, files, tools, summary, hist
}

func (d *contextPercentDemo) startCompact(locale string) {
	c := ui.Current()
	if d.Unknown.Get() || d.running() {
		return
	}
	const windowTokens = 200000.0
	usedTokens := math.Round(d.Used.Get() * windowTokens / 100)
	_, _, _, _, hist := d.categorySplit(usedTokens)
	d.request++
	var targets []meter.ContextCompactionTarget
	var summaryAdd, released float64
	if d.Categories.Get() && hist > 12000 {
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
		if d.Categories.Get() && released > 0 {
			summaryAdd = math.Round(released * 0.12)
			targets = []meter.ContextCompactionTarget{{CategoryID: "history", Amount: min(hist, released+summaryAdd)}}
		}
	}
	nextUsed := max(0, usedTokens-released)
	d.compactFrom = d.Used.Get()
	d.compactTo = math.Round(nextUsed/windowTokens*1000) / 10
	d.compactSummaryAdd = summaryAdd
	d.compactReleased = released
	d.Compaction.Set(&meter.ContextCompaction{
		ID:                fmt.Sprintf("percent-compact-%d", d.request),
		Phase:             meter.ContextCompactionRunning,
		Targets:           targets,
		SummaryCategoryID: "summary",
	})
	d.due.Set(c.Now().Add(contextPercentCompactDelay))
	d.lastFeedback.Set(percentCopy(locale, "Compacting"))
}

func (d *contextPercentDemo) finish(locale string) {
	op := *d.Compaction.Peek()
	if op.Phase != meter.ContextCompactionRunning {
		return
	}
	if d.Fail.Peek() {
		op.Phase = meter.ContextCompactionFailed
		op.Detail = windowCopy(locale, "FailureDetail")
		d.lastFeedback.Set(op.Detail)
	} else {
		d.Used.Set(d.compactTo)
		d.summaryTokens.Set(d.summaryTokens.Peek() + d.compactSummaryAdd)
		op.Phase = meter.ContextCompactionDone
		op.Released = meter.ContextAmount{Known: true, Amount: d.compactReleased, Text: formatContextTokens(d.compactReleased)}
		op.Detail = windowCopy(locale, "Retained")
		d.lastFeedback.Set(galleryText(locale, "contextPercentCompacted", map[string]any{
			"from": fmt.Sprintf("%.1f%%", d.compactFrom),
			"to":   fmt.Sprintf("%.1f%%", d.compactTo),
		}))
	}
	d.due.Set(time.Time{})
	d.Compaction.Set(new(op))
}

func (d *contextPercentDemo) snapshot(locale, window string, native *ui.Theme) meter.ContextSnapshot {
	d.init()
	const windowTokens = 200000.0
	usedTokens := math.Round(d.Used.Get() * windowTokens / 100)
	buf := d.buffer()
	bufTokens := 0.0
	if buf != nil {
		bufTokens = buf.Amount
	}
	remTokens := max(0, windowTokens-usedTokens-bufTokens)
	v := meter.ContextSnapshot{
		Readable:   !d.Unknown.Get(),
		Ref:        meter.ContextRef{Program: "synthetic", Session: "reading-standard", Window: window, Snapshot: "demo", Source: "local-example"},
		Used:       meter.ContextAmount{Known: !d.Unknown.Get(), Amount: usedTokens, Text: formatContextTokens(usedTokens)},
		Window:     meter.ContextAmount{Known: true, Amount: windowTokens, Text: "200k"},
		Remaining:  meter.ContextAmount{Known: !d.Unknown.Get(), Amount: remTokens, Text: formatContextTokens(remTokens)},
		Buffer:     buf,
		Compaction: *d.Compaction.Get(),
	}
	if d.Categories.Get() && !d.Unknown.Get() && usedTokens > 0 {
		sys, files, tools, summary, hist := d.categorySplit(usedTokens)
		v.CategoriesComparable = true
		v.Categories = []meter.ContextCategory{
			{ID: "system", Name: percentCopy(locale, "System"), Value: meter.ContextAmount{Known: true, Amount: sys, Text: formatContextTokens(sys)}, Color: meter.UsageColorFor(native, contextDemoColorSlot("system")), Readable: true},
			{ID: "files", Name: percentCopy(locale, "Files"), Value: meter.ContextAmount{Known: true, Amount: files, Text: formatContextTokens(files)}, Color: meter.UsageColorFor(native, contextDemoColorSlot("files")), Readable: true},
			{ID: "tools", Name: percentCopy(locale, "Tools"), Value: meter.ContextAmount{Known: true, Amount: tools, Text: formatContextTokens(tools)}, Color: meter.UsageColorFor(native, contextDemoColorSlot("tools")), Readable: true},
			{ID: "summary", Name: windowCopy(locale, "Summary"), Value: meter.ContextAmount{Known: true, Amount: summary, Text: formatContextTokens(summary)}, Color: meter.UsageColorFor(native, contextDemoColorSlot("summary")), Readable: summary > 0},
			{ID: "history", Name: percentCopy(locale, "History"), Value: meter.ContextAmount{Known: true, Amount: hist, Text: formatContextTokens(hist)}, Color: meter.UsageColorFor(native, contextDemoColorSlot("messages")), Readable: true},
		}
	}
	return v
}

func contextCompactionTargetsEqual(a, b []meter.ContextCompactionTarget) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func contextPercentSnapshotsEqual(a, b meter.ContextSnapshot) bool {
	if a.Ref != b.Ref || a.Readable != b.Readable || a.CategoriesComparable != b.CategoriesComparable || a.Used != b.Used || a.Window != b.Window || a.Remaining != b.Remaining || len(a.Categories) != len(b.Categories) {
		return false
	}
	if (a.Buffer == nil) != (b.Buffer == nil) || (a.Buffer != nil && *a.Buffer != *b.Buffer) {
		return false
	}
	if a.Compaction.ID != b.Compaction.ID || a.Compaction.Phase != b.Compaction.Phase || a.Compaction.SummaryCategoryID != b.Compaction.SummaryCategoryID || a.Compaction.Released != b.Compaction.Released || a.Compaction.Detail != b.Compaction.Detail || !contextCompactionTargetsEqual(a.Compaction.Targets, b.Compaction.Targets) {
		return false
	}
	for i := range a.Categories {
		if a.Categories[i] != b.Categories[i] {
			return false
		}
	}
	return true
}

func renderContextPercent(d *contextPercentDemo, window string) {
	c := ui.Current()
	locale := c.Locale()
	d.init()
	watchReadingDeadline(d.due, func() { d.finish(locale) })
	var curSnap meter.ContextSnapshot
	var hasSnap bool
	snapVer := memoVersion(func() bool {
		next := d.snapshot(locale, window, c.Theme())
		if !hasSnap || !contextPercentSnapshotsEqual(curSnap, next) {
			curSnap, hasSnap = next, true
			return true
		}
		return false
	})
	getSnap := func() meter.ContextSnapshot { snapVer.Get(); return curSnap }
	peekSnap := func() meter.ContextSnapshot { snapVer.Peek(); return curSnap }
	if d.capacity == nil {
		d.capacity = meter.NewContextCapacityState(peekSnap())
	}
	readers.WatchUint64(snapVer.Get, func(_, _ uint64) {
		v := curSnap
		old := ui.Untrack(func() meter.ContextSnapshot { return d.capacity.Snapshot() })
		if !contextPercentSnapshotsEqual(old, v) {
			d.capacity.Update(old.Ref, v)
		}
	})
	ui.OnCleanup(d.capacity.Close)
	ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceSection), style.Align(style.Center)).Children(func() {
		meter.ContextPercent(getSnap).Style(theme.Style(func(tok *theme.Tokens) style.Attr { return style.FontSize(tok.Typography.Section) }), style.FontWeight(600))
		meter.ContextCapacity(d.capacity, meter.ContextCapacityOptions{
			ReserveLabel:    prop.Str(windowCopy(locale, "Reserve")),
			CompactDisabled: d.Unknown.Get,
			Read: func(r meter.ContextRead) {
				if r.Category == "" {
					d.lastFeedback.Set(percentCopy(locale, "ReadFull"))
					return
				}
				name := r.Category
				for _, cat := range peekSnap().Categories {
					if cat.ID == r.Category {
						name = cat.Name
						break
					}
				}
				d.lastFeedback.Set(galleryText(locale, "contextPercentReadCategory", map[string]any{"category": name}))
			},
			OnCompact: func() { d.startCompact(locale) },
		})
	})
}

func contextPercentSource(d *contextPercentDemo, locale string) string {
	d.init()
	cacheKey := contextPercentCodeKey{locale, d.Used.Get(), d.summaryTokens.Get(), d.Unknown.Get(), d.Categories.Get()}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	v := d.snapshot(locale, "percent-form", nil)
	bufField := ""
	reserveOpt := ""
	if b := d.buffer(); b != nil {
		bufField = fmt.Sprintf("    Buffer:    &meter.ContextAmount{Known: true, Amount: %g, Text: %q},\n", b.Amount, b.Text)
		reserveOpt = fmt.Sprintf("\n    ReserveLabel:    prop.Str(%q),", windowCopy(locale, "Reserve"))
	}
	code := fmt.Sprintf(`snapshot := meter.ContextSnapshot{
    Readable:  %t,
    Used:      meter.ContextAmount{Known: %t, Amount: %g, Text: %q},
    Window:    meter.ContextAmount{Known: %t, Amount: %g, Text: %q},
    Remaining: meter.ContextAmount{Known: %t, Amount: %g, Text: %q},
%s}
`,
		v.Readable,
		v.Used.Known, v.Used.Amount, v.Used.Text,
		v.Window.Known, v.Window.Amount, v.Window.Text,
		v.Remaining.Known, v.Remaining.Amount, v.Remaining.Text,
		bufField)
	if len(v.Categories) > 0 {
		code += "snapshot.CategoriesComparable = true\nsnapshot.Categories = []meter.ContextCategory{\n"
		for _, cat := range v.Categories {
			code += fmt.Sprintf("    {ID: %q, Name: %q, Value: meter.ContextAmount{Known: true, Amount: %g, Text: %q}, Readable: %t},\n", cat.ID, cat.Name, cat.Value.Amount, cat.Value.Text, cat.Readable)
		}
		code += "}\n"
	}
	return d.code.store(cacheKey, code+fmt.Sprintf(`
// Retain capacity on the original host object, outside View.
// Publish compaction phase updates on snapshot.Compaction via capacity.Update.
capacity := meter.NewContextCapacityState(snapshot)

// In View, use the shared reading and ContextWindow-aligned capacity popover.
ui.OnCleanup(capacity.Close)
meter.ContextPercent(capacity.Snapshot)
meter.ContextCapacity(capacity, meter.ContextCapacityOptions{%s
    CompactDisabled: func() bool { return !capacity.Snapshot().Used.Known },
    Read:            handleRead,
    OnCompact:       handleCompact,
})

// The same occupancy tone can be used by other native indicators.
tone := ui.NewMemo(func() style.Color { return meter.ContextPercentColor(capacity.Snapshot()) })
_ = tone
`, reserveOpt))

}

func (s *State) contextPercentSections() documentDetail {
	d := &s.ContextPercents.Form
	window := "percent-form"
	if s.Browser.ModuleStageOnly {
		d, window = &s.ContextPercents.Module, "percent-module"
	}
	d.init()
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: percentCopy(s.locale, "Example"),
			Preview: func(_ float32) {
				renderContextPercent(d, window)
			},
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceInline)).Children(func() {
					for _, item := range []struct {
						name string
						used float64
					}{{"Normal", 67}, {"Elevated", 82}, {"High", 95}, {"Zero", 0}, {"Overflow", 110}} {
						button.Button(percentCopy(c.Locale(), item.name), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).OnClick(func() {
							d.due.Set(time.Time{})
							d.Compaction.Set(&meter.ContextCompaction{})
							d.summaryTokens.Set(0)
							d.Used.Set(item.used)
							d.Unknown.Set(false)
							d.lastFeedback.Set("")
						})
					}
					button.Button(windowCopy(c.Locale(), "Cancel"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).
						Disabled(func() bool { return !d.running() }).
						OnClick(func() {
							d.cancel()
							d.lastFeedback.Set("")
						})
				})
				checkbox.Checkbox(d.Unknown, checkbox.Options{Label: func() string { return percentCopy(c.Locale(), "Unknown") }})
				checkbox.Checkbox(d.Categories, checkbox.Options{Label: func() string { return percentCopy(c.Locale(), "Categories") }})
				checkbox.Checkbox(d.Fail, checkbox.Options{Label: func() string { return windowCopy(c.Locale(), "FailNext") }})
				ui.Text(percentCopy(c.Locale(), "Bands")).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
			},
			Feedback: func() {
				ui.Show(textDiffers(d.lastFeedback, ""), func() {
					ui.Text(d.lastFeedback).Role(ui.RoleStatus).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
				})
			},
		}},
		BuildCode: func() string { return contextPercentSource(d, s.locale) },
	}
}

func contextPercentCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 230, ID: contextPercentID, Name: percentCopy("zh-Hans", "Name"), ShortName: percentCopy("zh-Hans", "Name"), Purpose: percentCopy("zh-Hans", "Description"), NavigationGroup: "视觉标准", NavigationModule: "读数标准", Category: "数据展示", Topic: "context-percent", Guide: "context-meter", sourceFile: "context_percent.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.contextPercentSections() }}
}
