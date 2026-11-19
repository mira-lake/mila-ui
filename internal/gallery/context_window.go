package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var contextWindowIDs = []string{"context-window-details", "context-window-compaction"}

func contextWindowIndex(id string) int     { return slices.Index(contextWindowIDs, id) }
func windowCopy(locale, key string) string { return galleryText(locale, "contextWindow"+key) }

type contextWindowSnapshotKey struct {
	Locale                       string
	Completed, Unknown, Mismatch bool
	ExtraReleased                int
}
type contextWindowDemo struct {
	snapshotKey                                                contextWindowSnapshotKey
	snapshot                                                   meter.ContextSnapshot
	snapshotReady                                              bool
	Open, CategoriesOpen, Unknown, Mismatch, Fail, initialized bool
	Compaction                                                 meter.ContextCompaction
	Completed                                                  bool
	extraReleased                                              int
	request                                                    int
	generation                                                 int
	due                                                        time.Time
	code                                                       exampleCodeCache[contextWindowCodeKey]
}
type contextWindowCodeKey struct {
	Index  int
	Locale string
}
type contextWindowFamily struct{ Forms, Previews [2]contextWindowDemo }

func (d *contextWindowDemo) init() {
	if !d.initialized {
		d.initialized = true
		d.Open = true
		d.CategoriesOpen = true
	}
}
func (d *contextWindowDemo) compactTarget() int {
	if !d.Completed {
		return 215000
	}
	// Keep the newest 12k messages and fold half the remaining older prefix.
	return (30000 - d.extraReleased + 1) / 2
}

func (d *contextWindowDemo) start() {
	target := d.compactTarget()
	if target <= 0 {
		return
	}
	d.request++
	d.Compaction = meter.ContextCompaction{ID: fmt.Sprintf("compact-%d", d.request), Phase: meter.ContextCompactionRunning, Targets: []meter.ContextCompactionTarget{{CategoryID: "messages", Amount: float64(target)}}, SummaryCategoryID: "summary"}
	d.due = time.Time{}
}
func (d *contextWindowDemo) advance(c *ui.Context) {
	if d.Compaction.Phase != meter.ContextCompactionRunning {
		return
	}
	if d.due.IsZero() {
		d.due = c.Now().Add(8 * time.Second)
	}
	if c.Now().Before(d.due) {
		c.After(d.due.Sub(c.Now()))
		return
	}
	if d.Fail {
		d.Compaction.Phase = meter.ContextCompactionFailed
		d.Compaction.Detail = windowCopy(c.Locale(), "FailureDetail")
	} else {
		released := 196400
		if d.Completed {
			released = int(d.Compaction.Targets[0].Amount)
			d.extraReleased += released
		}
		d.Completed = true
		d.Compaction.Phase = meter.ContextCompactionDone
		d.Compaction.Released = meter.ContextAmount{Known: true, Amount: float64(released)}
		d.Compaction.Detail = windowCopy(c.Locale(), "Retained")
	}
	d.due = time.Time{}
}
func contextWindowSnapshot(d *contextWindowDemo, locale string) meter.ContextSnapshot {
	key := contextWindowSnapshotKey{locale, d.Completed, d.Unknown, d.Mismatch, d.extraReleased}
	if d.snapshotReady && d.snapshotKey == key {
		return d.snapshot
	}
	used, summary, messages := 318400.0, 0.0, 257000.0
	if d.Completed {
		used, summary, messages = 122000-float64(d.extraReleased), 18600, 42000-float64(d.extraReleased)
	}
	values := []float64{12000, 19000, 21200, 9200, summary, messages}
	ids := []string{"system", "tools", "files", "skills", "summary", "messages"}
	names := []string{"System", "Tools", "Files", "Skills", "Summary", "Messages"}
	v := meter.ContextSnapshot{Used: meter.ContextAmount{Known: !d.Unknown, Amount: used}, Window: meter.ContextAmount{Known: true, Amount: 475000, Text: "475k"}, Remaining: meter.ContextAmount{Known: !d.Unknown, Amount: 475000 - used - 28000}, CategoriesComparable: true}
	for i, id := range ids {
		amount := values[i]
		quality := ""
		if d.Mismatch && id == "tools" {
			amount -= 500
			quality = "≈"
		}
		v.Categories = append(v.Categories, meter.ContextCategory{ID: id, Name: windowCopy(locale, names[i]), Value: meter.ContextAmount{Known: true, Amount: amount, Quality: quality}, Color: meter.UsageColor(contextDemoColorSlot(id))})
	}
	d.snapshotKey, d.snapshot, d.snapshotReady = key, v, true
	return v
}

func renderContextWindow(c *ui.Context, index int, d *contextWindowDemo) {
	d.init()
	d.advance(c)
	reserve := meter.ContextAmount{Known: true, Amount: 28000}
	o := meter.ContextWindowOptions{Usage: meter.ContextUsageOptions{Expanded: &d.Open, Buffer: &reserve}, CategoriesExpanded: &d.CategoriesOpen, Model: "GPT-6.1", ModelIcon: brands.OpenAI(), Reasoning: "xhigh", ReserveLabel: windowCopy(c.Locale(), "Reserve"), Threshold: .8}
	if index == 1 {
		o.Compaction = d.Compaction
		o.OnCompact = d.start
		o.CompactDisabled = d.Unknown || d.Mismatch || d.compactTarget() <= 0
	}
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(380).AlignSelf(ui.Start).Children(func() {
		c.Key(d.generation)
		meter.ContextWindow(c, contextWindowSnapshot(d, c.Locale()), o)
	})
}
func contextWindowSource(index int, d *contextWindowDemo, locale string) string {
	return d.code.get(contextWindowCodeKey{index, locale}, func() string {
		var b strings.Builder
		b.WriteString("// Keep model.Snapshot, preferences and compaction receipt on the original window.\n// A snapshot uses one common unit and source; unknown amounts remain unknown.\nc.Key(model.ID)\nmeter.ContextWindow(c, model.Snapshot, meter.ContextWindowOptions{\n    Usage: meter.ContextUsageOptions{\n        Expanded: &model.Open, Buffer: &model.Reserve,\n    },\n")
		fmt.Fprintf(&b, "    Model: \"GPT-6.1\", ModelIcon: brands.OpenAI(), Reasoning: \"xhigh\",\n    ReserveLabel: %q, Threshold: 0.8,\n", windowCopy(locale, "Reserve"))
		b.WriteString("    CategoriesExpanded: &model.CategoriesOpen, // initialize true outside View\n")
		if index == 1 {
			b.WriteString("    Compaction: model.Compaction,\n    CompactDisabled: model.NoOlderMessages,\n    OnCompact: model.RequestCompact,\n")
		}
		b.WriteString("})")
		if index == 1 {
			b.WriteString("\n\n// RequestCompact emits host work and publishes a new request ID + Running.\n// Targets identify the older prefix: {CategoryID: \"messages\", Amount: 215000}.\n// Match the result to that original request before updating the model.\n// On success: replace Snapshot, then publish Done + explicit Released.\n// Example receipt: 196400 released; SummaryCategoryID: \"summary\".\n// On failure/cancel: publish that phase without shrinking Snapshot.\n// No timer in this component changes an operation into success.")
		}
		return b.String()
	})
}
func (s *State) contextWindowSections(index int) []documentSection {
	d := &s.ContextWindows.Forms[index]
	d.init()
	return []documentSection{{ID: "usage", Title: windowCopy(s.locale, "Example"), Body: func(c *ui.Context, width float32) {
		if !s.Browser.ModuleStageOnly {
			ui.Text(c, windowCopy(c.Locale(), fmt.Sprintf("Purpose%d", index))).FontSize(theme.FontBody).LineHeight(1.6).TextColor(c.Theme().TextMuted)
		}
		s.documentExample(c, documentExampleOptions{ID: contextWindowIDs[index], Label: windowCopy(c.Locale(), fmt.Sprintf("Name%d", index)), Code: contextWindowSource(index, d, c.Locale()), Preview: func() { renderContextWindow(c, index, d) }, Settings: func() {
			checkbox.Checkbox(c, &d.Unknown, checkbox.CheckboxOptions{Label: windowCopy(c.Locale(), "Unknown")})
			checkbox.Checkbox(c, &d.Mismatch, checkbox.CheckboxOptions{Label: windowCopy(c.Locale(), "Mismatch")})
			if index == 1 {
				checkbox.Checkbox(c, &d.Fail, checkbox.CheckboxOptions{Label: windowCopy(c.Locale(), "FailNext")})
				ui.Row(c).Wrap().Gap(theme.SpaceInline).Children(func() {
					button.Button(c, windowCopy(c.Locale(), "Cancel"), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small}}).Disabled(d.Compaction.Phase != meter.ContextCompactionRunning).OnClick(func() { d.Compaction.Phase = meter.ContextCompactionCancelled; d.due = time.Time{} })
					button.Button(c, windowCopy(c.Locale(), "Reset"), button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small}}).OnClick(func() {
						// Reset starts a fresh fixture, including the window's retained receipt.
						d.generation++
						d.Completed = false
						d.extraReleased = 0
						d.Compaction = meter.ContextCompaction{}
						d.due = time.Time{}
					})
				})
				ui.Text(c, windowCopy(c.Locale(), "Simulation")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
			}
		}})
	}}, {ID: "contract", Title: windowCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, windowCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
	}}}
}
func contextWindowCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 228 + index, ID: contextWindowIDs[index], Name: windowCopy("zh-Hans", fmt.Sprintf("Name%d", index)), ShortName: windowCopy("zh-Hans", fmt.Sprintf("Name%d", index)), Purpose: windowCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "AI 组件", NavigationModule: "上下文窗口", Category: "上下文与用量", Doc: "docs/components/context-window.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) {
		for _, section := range s.contextWindowSections(index) {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
				ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
				section.Body(c, d.ContentWidth)
			})
		}
	}, sections: func(s *State) []documentSection { return s.contextWindowSections(index) }}
}
