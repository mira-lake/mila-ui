package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const contextWindowID = "context-window-compaction"

func windowCopy(locale, key string) string { return galleryText(locale, "contextWindow"+key) }

// The simulated requests keep their deadline while their view is away.
// Only the current mount owns a timer, and a superseded request cannot finish.
func watchReadingDeadline(due ui.Reader[time.Time], finish func()) {
	c := ui.Current()
	hidden := c.WindowHidden()
	var cancel func()
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ui.OnCleanup(stop)
	readers.WatchSnapshot(func() time.Time {
		if hidden.Get() {
			return time.Time{}
		}
		return due.Get()
	}, func(at, _ time.Time) {
		stop()
		if at.IsZero() {
			return
		}
		if delay := at.Sub(c.Now()); delay > 0 {
			cancel = c.After(delay, func() {
				if !hidden.Peek() && due.Peek() == at {
					finish()
				}
			})
		} else {
			finish()
		}
	})
}

type contextDemoCompaction struct {
	Compaction *ui.Signal[*meter.ContextCompaction]
	due        *ui.Signal[time.Time]
	request    int
}

func (d *contextDemoCompaction) init() {
	d.Compaction = ui.NewSignal(&meter.ContextCompaction{})
	d.due = ui.NewSignal(time.Time{})
}

func (d *contextDemoCompaction) running() bool {
	return d.Compaction.Get().Phase == meter.ContextCompactionRunning
}

func (d *contextDemoCompaction) cancel() {
	if !d.running() {
		return
	}
	op := *d.Compaction.Peek()
	op.Phase = meter.ContextCompactionCancelled
	d.due.Set(time.Time{})
	d.Compaction.Set(new(op))
}

type contextWindowDemo struct {
	contextDemoCompaction
	Open, CategoriesOpen, Unknown, Mismatch, Fail *ui.Signal[bool]
	Completed                                     *ui.Signal[bool]
	extraReleased, generation                     *ui.Signal[int]
	code                                          exampleCodeCache
}
type contextWindowFamily struct {
	Form, Preview contextWindowDemo
	Module        *contextWindowDemo
}

func (d *contextWindowDemo) init() {
	if d.Open != nil {
		return
	}
	d.contextDemoCompaction.init()
	d.Open = ui.NewSignal(true)
	d.CategoriesOpen = ui.NewSignal(true)
	d.Unknown = ui.NewSignal(false)
	d.Mismatch = ui.NewSignal(false)
	d.Fail = ui.NewSignal(false)
	d.Completed = ui.NewSignal(false)
	d.extraReleased = ui.NewSignal(0)
	d.generation = ui.NewSignal(0)
}

func (d *contextWindowDemo) compactTarget() int {
	if !d.Completed.Get() {
		return 215000
	}
	// Keep the newest 12k messages and fold half the remaining older prefix.
	return (30000 - d.extraReleased.Get() + 1) / 2
}

func (d *contextWindowDemo) start() {
	target := d.compactTarget()
	if target <= 0 || d.running() || d.Unknown.Peek() || d.Mismatch.Peek() {
		return
	}
	d.request++
	d.Compaction.Set(&meter.ContextCompaction{ID: fmt.Sprintf("compact-%d", d.request), Phase: meter.ContextCompactionRunning, Targets: []meter.ContextCompactionTarget{{CategoryID: "messages", Amount: float64(target)}}, SummaryCategoryID: "summary"})
	d.due.Set(ui.Current().Now().Add(8 * time.Second))
}

func (d *contextWindowDemo) finish(locale string) {
	op := *d.Compaction.Peek()
	if op.Phase != meter.ContextCompactionRunning {
		return
	}
	if d.Fail.Peek() {
		op.Phase = meter.ContextCompactionFailed
		op.Detail = windowCopy(locale, "FailureDetail")
	} else {
		released := 196400
		if d.Completed.Peek() {
			released = int(op.Targets[0].Amount)
			d.extraReleased.Set(d.extraReleased.Peek() + released)
		}
		d.Completed.Set(true)
		op.Phase = meter.ContextCompactionDone
		op.Released = meter.ContextAmount{Known: true, Amount: float64(released)}
		op.Detail = windowCopy(locale, "Retained")
	}
	d.due.Set(time.Time{})
	d.Compaction.Set(new(op))
}

func contextWindowSnapshot(d *contextWindowDemo, locale string, native *ui.Theme) meter.ContextSnapshot {
	used, summary, messages := 318400.0, 0.0, 257000.0
	if d.Completed.Get() {
		used, summary, messages = 122000-float64(d.extraReleased.Get()), 18600, 42000-float64(d.extraReleased.Get())
	}
	values := []float64{12000, 19000, 21200, 9200, summary, messages}
	ids := []string{"system", "tools", "files", "skills", "summary", "messages"}
	names := []string{"System", "Tools", "Files", "Skills", "Summary", "Messages"}
	v := meter.ContextSnapshot{Used: meter.ContextAmount{Known: !d.Unknown.Get(), Amount: used}, Window: meter.ContextAmount{Known: true, Amount: 475000, Text: "475k"}, Remaining: meter.ContextAmount{Known: !d.Unknown.Get(), Amount: 475000 - used - 28000}, CategoriesComparable: true}
	for i, id := range ids {
		amount := values[i]
		quality := ""
		if d.Mismatch.Get() && id == "tools" {
			amount -= 500
			quality = "≈"
		}
		v.Categories = append(v.Categories, meter.ContextCategory{ID: id, Name: windowCopy(locale, names[i]), Value: meter.ContextAmount{Known: true, Amount: amount, Quality: quality}, Color: meter.UsageColorFor(native, contextDemoColorSlot(id))})
	}
	return v
}

func renderContextWindow(d *contextWindowDemo) {
	c := ui.Current()
	d.init()
	locale := c.Locale()
	watchReadingDeadline(d.due, func() { d.finish(locale) })
	reserve := meter.ContextAmount{Known: true, Amount: 28000}
	o := meter.ContextWindowOptions{Usage: meter.ContextUsageOptions{Expanded: d.Open, Buffer: &reserve}, CategoriesExpanded: d.CategoriesOpen, Model: "GPT-6.1", ModelIcon: brands.OpenAI(), Reasoning: "xhigh", ReserveLabel: windowCopy(locale, "Reserve"), Threshold: .8}
	o.CompactionFunc = func() meter.ContextCompaction { return *d.Compaction.Get() }
	o.OnCompact = d.start
	o.CompactDisabledFunc = func() bool { return d.Unknown.Get() || d.Mismatch.Get() || d.compactTarget() <= 0 }
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(380)).Children(func() {
		ui.DynamicOn(d.generation.Get, func(_ int) {
			meter.ContextWindow(func() meter.ContextSnapshot {
				return contextWindowSnapshot(d, locale, c.Theme())
			}, o)
		})
	})
}

func contextWindowSource(d *contextWindowDemo, locale string) string {
	if d.code.matches(locale) {
		return d.code.text
	}
	return d.code.build(locale, func() string {
		var b strings.Builder
		b.WriteString("// Keep model.Snapshot, preferences and compaction receipt on the original window.\n// A snapshot uses one common unit and source; unknown amounts remain unknown.\n// Open and CategoriesOpen are *ui.Signal[bool], initially true.\nmeter.ContextWindow(model.Snapshot, meter.ContextWindowOptions{\n    Usage: meter.ContextUsageOptions{\n        Expanded: model.Open, Buffer: &model.Reserve,\n    },\n")
		fmt.Fprintf(&b, "    Model: \"GPT-6.1\", ModelIcon: brands.OpenAI(), Reasoning: \"xhigh\",\n    ReserveLabel: %q, Threshold: 0.8,\n", windowCopy(locale, "Reserve"))
		b.WriteString("    CategoriesExpanded: model.CategoriesOpen,\n")
		b.WriteString("    CompactionFunc: model.Compaction.Get,\n    CompactDisabledFunc: func() bool { return model.Unknown.Get() || model.Mismatch.Get() || model.NoOlderMessages.Get() },\n    OnCompact: model.RequestCompact,\n")
		b.WriteString("})")
		b.WriteString("\n\n// RequestCompact emits host work and publishes a new request ID + Running.\n// Targets identify the older prefix: {CategoryID: \"messages\", Amount: 215000}.\n// Match the result to that original request before updating the model.\n// On success: replace Snapshot, then publish Done + explicit Released.\n// Example receipt: 196400 released; SummaryCategoryID: \"summary\".\n// On failure/cancel: publish that phase without shrinking Snapshot.\n// No timer in this component changes an operation into success.")
		return b.String()
	})
}
func (s *State) contextWindowSections() documentDetail {
	d := &s.ContextWindows.Form
	if s.Browser.ModuleStageOnly {
		if s.ContextWindows.Module == nil {
			s.ContextWindows.Module = &contextWindowDemo{}
		}
		d = s.ContextWindows.Module
	}
	d.init()
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: windowCopy(s.locale, "Example"),
			Preview: func(_ float32) {
				renderContextWindow(d)
			},
			Settings: func() {
				c := ui.Current()
				checkbox.Checkbox(d.Unknown, checkbox.Options{Label: func() string { return windowCopy(c.Locale(), "Unknown") }})
				checkbox.Checkbox(d.Mismatch, checkbox.Options{Label: func() string { return windowCopy(c.Locale(), "Mismatch") }})
				checkbox.Checkbox(d.Fail, checkbox.Options{Label: func() string { return windowCopy(c.Locale(), "FailNext") }})
				ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceInline)).Children(func() {
					button.Button(windowCopy(c.Locale(), "Cancel"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).Disabled(func() bool { return !d.running() }).OnClick(d.cancel)
					button.Button(windowCopy(c.Locale(), "Reset"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).OnClick(func() {
						// Reset starts a fresh fixture, including the window's retained receipt.
						d.generation.Set(d.generation.Peek() + 1)
						d.Completed.Set(false)
						d.extraReleased.Set(0)
						d.Compaction.Set(&meter.ContextCompaction{})
						d.due.Set(time.Time{})
					})
				})
				ui.Text(windowCopy(c.Locale(), "Simulation")).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
			},
		}},
		Code: contextWindowSource(d, s.locale),
	}
}
func contextWindowCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 229, ID: contextWindowID, Name: windowCopy("zh-Hans", "Name"), ShortName: windowCopy("zh-Hans", "Name"), Purpose: windowCopy("zh-Hans", "Purpose"), NavigationGroup: "AI 组件", NavigationModule: "上下文窗口", Category: "上下文与用量", Topic: "context-window", Guide: "context-meter", sourceFile: "context_window.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, d demoSize) {
		s.renderDocumentDetail(s.contextWindowSections(), d.ContentWidth)
	}, sections: func(s *State) documentDetail { return s.contextWindowSections() }}
}
