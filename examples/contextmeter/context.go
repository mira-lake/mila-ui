package contextmeterexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

// ContextUsageModel holds host-owned disclosure state for ContextMeter-02.
type ContextUsageModel struct {
	Expanded *ui.Signal[bool]
}

// ContextWindowModel holds host-owned context window state for ContextMeter-03.
type ContextWindowModel struct {
	Capacity        *contextmeter.ContextCapacityState
	Unknown         *ui.Signal[bool]
	Mismatch        *ui.Signal[bool]
	NoOlderMessages *ui.Signal[bool]
	RequestCompact  func()
}

// NewContextWindowModel builds a ready-to-render ContextWindowModel with a sample snapshot.
func NewContextWindowModel(onCompact func()) *ContextWindowModel {
	reserve := contextmeter.ContextAmount{Known: true, Amount: 28000}
	snapshot := contextmeter.ContextSnapshot{
		Model:                "GPT-6.1",
		ModelIcon:            brands.OpenAI(),
		Reasoning:            "xhigh",
		Threshold:            0.8,
		Buffer:               &reserve,
		Used:                 contextmeter.ContextAmount{Known: true, Amount: 318400},
		Window:               contextmeter.ContextAmount{Known: true, Amount: 475000, Text: "475k"},
		Remaining:            contextmeter.ContextAmount{Known: true, Amount: 128600},
		CategoriesComparable: true,
		Categories: []contextmeter.ContextCategory{
			{ID: "system", Name: "System prompt", Value: contextmeter.ContextAmount{Known: true, Amount: 12000}},
			{ID: "tools", Name: "Tool outputs", Value: contextmeter.ContextAmount{Known: true, Amount: 19000}},
			{ID: "files", Name: "Files and memory", Value: contextmeter.ContextAmount{Known: true, Amount: 21200}},
			{ID: "skills", Name: "Loaded skills", Value: contextmeter.ContextAmount{Known: true, Amount: 9200}},
			{ID: "summary", Name: "History summary", Value: contextmeter.ContextAmount{Known: true, Amount: 0}},
			{ID: "messages", Name: "Messages", Value: contextmeter.ContextAmount{Known: true, Amount: 257000}},
		},
	}
	return &ContextWindowModel{
		Capacity:        contextmeter.NewContextCapacityState(snapshot),
		Unknown:         ui.NewSignal(false),
		Mismatch:        ui.NewSignal(false),
		NoOlderMessages: ui.NewSignal(false),
		RequestCompact:  onCompact,
	}
}

// Context01 demonstrates the shared context percentage reading, capacity popover,
// and occupancy color helper.
//
//mila:example ContextMeter-01
func Context01(handleRead func(contextmeter.ContextRead), handleCompact func()) {
	snapshot := contextmeter.ContextSnapshot{
		Readable:  true,
		Used:      contextmeter.ContextAmount{Known: true, Amount: 134000, Text: "134k"},
		Window:    contextmeter.ContextAmount{Known: true, Amount: 200000, Text: "200k"},
		Remaining: contextmeter.ContextAmount{Known: true, Amount: 50000, Text: "50k"},
		Buffer:    &contextmeter.ContextAmount{Known: true, Amount: 16000, Text: "16k"},
	}
	snapshot.CategoriesComparable = true
	snapshot.Categories = []contextmeter.ContextCategory{
		{ID: "system", Name: "System prompt", Value: contextmeter.ContextAmount{Known: true, Amount: 18760, Text: "18.8k"}, Readable: true},
		{ID: "files", Name: "Referenced files", Value: contextmeter.ContextAmount{Known: true, Amount: 29480, Text: "29.5k"}, Readable: true},
		{ID: "tools", Name: "Tool outputs", Value: contextmeter.ContextAmount{Known: true, Amount: 18760, Text: "18.8k"}, Readable: true},
		{ID: "summary", Name: "History summary", Value: contextmeter.ContextAmount{Known: true, Amount: 0, Text: "0"}, Readable: false},
		{ID: "history", Name: "Conversation history", Value: contextmeter.ContextAmount{Known: true, Amount: 67000, Text: "67k"}, Readable: true},
	}

	// Retain capacity on the original host object, outside View.
	// Publish compaction phase updates on snapshot.Compaction via capacity.Update.
	capacity := contextmeter.NewContextCapacityState(snapshot)

	// In View, use the shared reading and ContextWindow-aligned capacity popover.
	ui.OnCleanup(capacity.Dismiss)
	contextmeter.ContextPercent(capacity.Snapshot)
	contextmeter.ContextCapacity(capacity, contextmeter.ContextCapacityOptions{
		ReserveLabel:    prop.Str("Reserved space"),
		CompactDisabled: func() bool { return !capacity.Snapshot().Used.Known },
		Read:            handleRead,
		OnCompact:       handleCompact,
	})

	// The same occupancy tone can be used by other native indicators.
	tokens := theme.TokensOf()
	tone := ui.NewMemo(func() style.Color { return contextmeter.ContextPercentColor(tokens.Get(), capacity.Snapshot()) })
	_ = tone
}

// Context02 demonstrates an expandable token context breakdown panel.
//
//mila:example ContextMeter-02
func Context02(model *ContextUsageModel) {
	// Initialize model.Expanded with ui.NewSignal(true) on the owning model.
	tokens := theme.TokensOf()
	buffer := contextmeter.ContextAmount{Known: true, Amount: 28000, Text: "28.0k"}
	snapshot := func() contextmeter.ContextSnapshot {
		tok := tokens.Get()
		return contextmeter.ContextSnapshot{
			Ref: contextmeter.ContextRef{
				Program:  "editor",
				Session:  "workspace",
				Snapshot: "context-breakdown-1",
				Request:  "context-breakdown-1",
			},
			Scope:                "Editor",
			Basis:                "Captured request",
			At:                   "2025-01-01 09:00 UTC",
			SourceLabel:          "Request trace",
			Used:                 contextmeter.ContextAmount{Known: true, Amount: 320000, Text: "320.0k"},
			Window:               contextmeter.ContextAmount{Known: true, Amount: 500000, Text: "500.0k"},
			Remaining:            contextmeter.ContextAmount{Known: true, Amount: 152000, Text: "152.0k"},
			Buffer:               &buffer,
			CategoriesComparable: true,
			Categories: []contextmeter.ContextCategory{
				{ID: "tools", Name: "Tool definitions", Color: meter.UsageColor(tok, 0), Value: contextmeter.ContextAmount{Known: true, Amount: 16000, Text: "16.0k"}},
				{ID: "instructions", Name: "Base instructions", Color: meter.UsageColor(tok, 1), Value: contextmeter.ContextAmount{Known: true, Amount: 8000, Text: "8.0k"}},
				{ID: "messages", Name: "Messages and tool results", Color: meter.UsageColor(tok, 2), Value: contextmeter.ContextAmount{Known: true, Amount: 276000, Text: "276.0k"}},
				{ID: "skills", Name: "Loaded skills", Color: meter.UsageColor(tok, 3), Value: contextmeter.ContextAmount{Known: true, Amount: 10000, Text: "10.0k"}},
				{ID: "files", Name: "Memory and instruction files", Color: meter.UsageColor(tok, 4), Value: contextmeter.ContextAmount{Known: true, Amount: 8000, Text: "8.0k"}},
				{ID: "environment", Name: "Environment", Color: meter.UsageColor(tok, 5), Value: contextmeter.ContextAmount{Known: true, Amount: 1200, Text: "1.2k"}},
				{ID: "other", Name: "Other content", Color: meter.UsageColor(tok, 6), Value: contextmeter.ContextAmount{Known: true, Amount: 800, Text: "800"}},
			},
		}
	}
	contextmeter.ContextUsage(snapshot, model.Expanded)
}

// Context03 demonstrates a context window readout with host-managed compaction.
//
//mila:example ContextMeter-03
func Context03(model *ContextWindowModel) {
	// Retain model.Capacity (*contextmeter.ContextCapacityState) on the original window and call Dismiss() to close the popover.
	// A snapshot uses one common unit and source; unknown amounts remain unknown.
	// Populate Model, ModelIcon, Reasoning, Threshold, Buffer, and Compaction on
	// contextmeter.ContextSnapshot and publish updates via model.Capacity.Update.
	// snapshot := contextmeter.ContextSnapshot{
	//     Model: "GPT-6.1", ModelIcon: brands.OpenAI(), Reasoning: "xhigh",
	//     Threshold: 0.8, Buffer: &model.Reserve,
	//     Used: model.Used, Window: model.Window, Remaining: model.Remaining,
	//     CategoriesComparable: true, Categories: model.Categories,
	// }
	// model.Capacity = contextmeter.NewContextCapacityState(snapshot)
	contextmeter.ContextWindow(model.Capacity, contextmeter.ContextWindowOptions{
		ReserveLabel: prop.Str("Reserved space"),
		CompactDisabled: func() bool {
			return model.Unknown.Get() || model.Mismatch.Get() || model.NoOlderMessages.Get()
		},
		OnCompact: model.RequestCompact,
	})

	// RequestCompact emits host work and publishes a new request ID + Running on snapshot.Compaction.
	// Targets identify the older prefix: {CategoryID: "messages", Amount: 215000}.
	// Match the result to that original request before updating the model.
	// On success: replace Snapshot with Done + explicit Released via model.Capacity.Update.
	// Example receipt: 196400 released; SummaryCategoryID: "summary".
	// On failure/cancel: publish that phase without shrinking Snapshot.
	// No timer in this component changes an operation into success.
}
