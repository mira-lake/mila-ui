package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

var contextWindowIDs = []string{"context-window-details", "context-window-compaction"}

func contextWindowIndex(id string) int     { return slices.Index(contextWindowIDs, id) }
func windowCopy(locale, key string) string { return galleryText(locale, "contextWindow"+key) }

type contextWindowSnapshotKey struct {
	Locale                       string
	Completed, Unknown, Mismatch bool
}
type contextWindowDemo struct {
	snapshotKey                                           contextWindowSnapshotKey
	snapshot                                              mila.ContextSnapshot
	snapshotReady                                         bool
	Open, FilesOpen, Unknown, Mismatch, Fail, initialized bool
	Compaction                                            mila.ContextCompaction
	Completed                                             bool
	request                                               int
	due                                                   time.Time
	code                                                  exampleCodeCache[contextWindowCodeKey]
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
	}
}
func (d *contextWindowDemo) start() {
	d.request++
	d.Compaction = mila.ContextCompaction{ID: fmt.Sprintf("compact-%d", d.request), Phase: mila.ContextCompactionRunning, Targets: []mila.ContextCompactionTarget{{CategoryID: "messages", Amount: 215000}}, SummaryCategoryID: "summary"}
	d.due = time.Time{}
}
func (d *contextWindowDemo) advance(c *ui.Context) {
	if d.Compaction.Phase != mila.ContextCompactionRunning {
		return
	}
	if d.due.IsZero() {
		d.due = c.Now().Add(900 * time.Millisecond)
	}
	if c.Now().Before(d.due) {
		c.After(d.due.Sub(c.Now()))
		return
	}
	if d.Fail {
		d.Compaction.Phase = mila.ContextCompactionFailed
		d.Compaction.Detail = windowCopy(c.Locale(), "FailureDetail")
	} else {
		d.Completed = true
		d.Compaction.Phase = mila.ContextCompactionDone
		d.Compaction.Released = mila.ContextAmount{Known: true, Amount: 196400}
		d.Compaction.Detail = windowCopy(c.Locale(), "Retained")
	}
	d.due = time.Time{}
}
func contextWindowSnapshot(d *contextWindowDemo, locale string) mila.ContextSnapshot {
	key := contextWindowSnapshotKey{locale, d.Completed, d.Unknown, d.Mismatch}
	if d.snapshotReady && d.snapshotKey == key {
		return d.snapshot
	}
	used, summary, messages := 318400.0, 0.0, 257000.0
	if d.Completed {
		used, summary, messages = 122000, 18600, 42000
	}
	values := []float64{12000, 19000, 21200, 9200, summary, messages}
	ids := []string{"system", "tools", "files", "skills", "summary", "messages"}
	names := []string{"System", "Tools", "Files", "Skills", "Summary", "Messages"}
	slots := []int{1, 0, 3, 4, 5, 2}
	v := mila.ContextSnapshot{Used: mila.ContextAmount{Known: !d.Unknown, Amount: used}, Window: mila.ContextAmount{Known: true, Amount: 475000, Text: "475k"}, Remaining: mila.ContextAmount{Known: !d.Unknown, Amount: 475000 - used - 28000}, CategoriesComparable: true}
	for i, id := range ids {
		amount := values[i]
		quality := ""
		if d.Mismatch && id == "tools" {
			amount -= 500
			quality = "≈"
		}
		v.Categories = append(v.Categories, mila.ContextCategory{ID: id, Name: windowCopy(locale, names[i]), Value: mila.ContextAmount{Known: true, Amount: amount, Quality: quality}, Color: mila.UsageColor(slots[i])})
	}
	d.snapshotKey, d.snapshot, d.snapshotReady = key, v, true
	return v
}
func contextWindowFiles() []mila.ContextUsageFile {
	return []mila.ContextUsageFile{{ID: "agents", Name: "AGENTS.md", Value: mila.ContextAmount{Known: true, Amount: 3400}}, {ID: "readme", Name: "README.md", Value: mila.ContextAmount{Known: true, Amount: 6800}}, {ID: "notes", Name: "project-notes.md", Value: mila.ContextAmount{Known: true, Amount: 11000}}}
}
func renderContextWindow(c *ui.Context, index int, d *contextWindowDemo) {
	d.init()
	d.advance(c)
	reserve := mila.ContextAmount{Known: true, Amount: 28000}
	o := mila.ContextWindowOptions{Usage: mila.ContextUsageOptions{Expanded: &d.Open, Buffer: &reserve, Files: contextWindowFiles(), FilesExpanded: &d.FilesOpen}, Model: windowCopy(c.Locale(), "Session"), ReserveLabel: windowCopy(c.Locale(), "Reserve"), FilesCategoryID: "files", Threshold: .8}
	if index == 1 {
		o.Compaction = d.Compaction
		o.OnCompact = d.start
		o.CompactDisabled = d.Completed || d.Unknown || d.Mismatch
	}
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(380).AlignSelf(ui.Start).Children(func() { mila.ContextWindow(c, contextWindowSnapshot(d, c.Locale()), o) })
}
func contextWindowSource(index int, d *contextWindowDemo, locale string) string {
	return d.code.get(contextWindowCodeKey{index, locale}, func() string {
		var b strings.Builder
		b.WriteString("// Keep model.Snapshot, preferences and compaction receipt on the original window.\n// A snapshot uses one common unit and source; unknown amounts remain unknown.\nc.Key(model.ID)\nmila.ContextWindow(c, model.Snapshot, mila.ContextWindowOptions{\n    Usage: mila.ContextUsageOptions{\n        Expanded: &model.Open, Buffer: &model.Reserve,\n        Files: model.Files, FilesExpanded: &model.FilesOpen,\n    },\n")
		fmt.Fprintf(&b, "    Model: %q, ReserveLabel: %q,\n    FilesCategoryID: \"files\", Threshold: 0.8,\n", windowCopy(locale, "Session"), windowCopy(locale, "Reserve"))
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
			ui.Text(c, windowCopy(c.Locale(), fmt.Sprintf("Purpose%d", index))).FontSize(mila.FontBody).LineHeight(1.6).TextColor(c.Theme().TextMuted)
		}
		s.documentExample(c, documentExampleOptions{ID: contextWindowIDs[index], Label: windowCopy(c.Locale(), fmt.Sprintf("Name%d", index)), Code: contextWindowSource(index, d, c.Locale()), Preview: func() { renderContextWindow(c, index, d) }, Settings: func() {
			mila.Checkbox(c, &d.Unknown, mila.CheckboxOptions{Label: windowCopy(c.Locale(), "Unknown")})
			mila.Checkbox(c, &d.Mismatch, mila.CheckboxOptions{Label: windowCopy(c.Locale(), "Mismatch")})
			if index == 1 {
				mila.Checkbox(c, &d.Fail, mila.CheckboxOptions{Label: windowCopy(c.Locale(), "FailNext")})
				ui.Row(c).Wrap().Gap(mila.SpaceInline).Children(func() {
					mila.Button(c, windowCopy(c.Locale(), "Cancel"), mila.ButtonOptions{Style: mila.ButtonStyle{Variant: mila.Neutral, Size: mila.Small}}).Disabled(d.Compaction.Phase != mila.ContextCompactionRunning).OnClick(func() { d.Compaction.Phase = mila.ContextCompactionCancelled; d.due = time.Time{} })
					mila.Button(c, windowCopy(c.Locale(), "Reset"), mila.ButtonOptions{Style: mila.ButtonStyle{Variant: mila.Neutral, Size: mila.Small}}).OnClick(func() { d.Completed = false; d.Compaction = mila.ContextCompaction{}; d.due = time.Time{} })
				})
				ui.Text(c, windowCopy(c.Locale(), "Simulation")).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
			}
		}})
	}}, {ID: "contract", Title: windowCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, windowCopy(c.Locale(), "Contract")).FontSize(mila.FontBody).LineHeight(1.7)
	}}}
}
func contextWindowCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 228 + index, ID: contextWindowIDs[index], Name: windowCopy("zh-Hans", fmt.Sprintf("Name%d", index)), ShortName: windowCopy("zh-Hans", fmt.Sprintf("Name%d", index)), Purpose: windowCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "场景组合", NavigationModule: "上下文窗口", Category: "上下文与用量", Doc: "docs/context-window.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, render: func(s *State, c *ui.Context, d demoSize) {
		for _, section := range s.contextWindowSections(index) {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(mila.SpaceControl).Children(func() {
				ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
				section.Body(c, d.ContentWidth)
			})
		}
	}, sections: func(s *State) []documentSection { return s.contextWindowSections(index) }}
}
