# Code, Diffs & AI Workbench Patterns

Packages covered include `ui/codeblock`, `ui/codeeditor`, `ui/diffviewer`, `ui/textdiff`, `ui/annotation`, `x/inlineedit`, `ui/markdown`, `ui/markdowneditor` ([markdown-editor](components/markdown-editor.md)), `x/composer` ([composer](components/composer.md)), `x/toolcall`, `x/turnchanges` ([turn-changes](components/turn-changes.md)), `x/speechbubble`, `x/messagenav`, `x/working`, `x/contextmeter`, `x/quotapool`, `ui/split`, and `x/shell` ([shell](components/shell.md)).

## 1. Code, Diff & Document Primitives

| Component | Package & API | Key Pattern |
| --- | --- | --- |
| Read-only snippet / live log | `codeblock.CodeBlock` (`CodeBlock-01`..`11`) | Scoped `Style` (`CodeStyleGitHub`, etc.); `FollowOutput: true` for streams |
| Full code editor | `codeeditor.CodeEditor` (`CodeEditor-01`..`13`) | Retain the native view state. Close a file-backed document on retirement |
| Split / unified code diff | `diffviewer.DiffViewer` / `ReadOnlyPreview` / `DiffStats` (`DiffViewer-01`..`16`, `DiffStats-01`..`03`) | Host owns `editor.DiffState`; `ReadOnlyPreview` mirrors read-only without mutating source; `DiffStats` needs no diff state |
| Inline prose diff | `textdiff.Compare` + `textdiff.View` (`TextDiff-01`..`06`) | Compare once on change; pass immutable `*Comparison` |
| Versioned review notes | `annotation.Reader` / `Review` (`TextAnnotation-01`..`06`) | `OnLocate` opens source review; host owns submission |
| Selection-anchored AI edit | `inlineedit.View` (`x/inlineedit`, `AIInlineEdit-01`..`06`) | `Ctrl/Super+K`; writes only via host `OnAccept` |
| Streaming / long Markdown | `markdown.Reader` (`MarkdownReader-01`..`14`, `MarkdownStream-01`..`04`) | `Streaming: true` while chunks arrive; `Paused: true` off-screen |
| Hybrid Markdown editor | `markdowneditor.MarkdownEditor` (`MarkdownEditor-01`..`02`) | Retain `markdowneditor.State`; byte-exact until edited; call `State.Dismiss()` |

Import native editor types from `github.com/egoist/mygo/ui/editor`. A tab
can own independent scratch and comparison buffers alongside a file document:

```go
type editorTab struct {
    scratch editor.State
    diff    editor.DiffState
    file    *codeeditor.FileDocument
}

func newEditorTab(ref filetree.FileRef, oldText, newText string) *editorTab {
    return &editorTab{
        scratch: editor.State{Buffer: editor.NewBuffer(newText)},
        diff: editor.DiffState{Old: editor.NewBuffer(oldText), New: editor.NewBuffer(newText)},
        file: codeeditor.NewFileDocument(ref),
    }
}
```

Pass the retained view states by address. The file document initializes its
own editor buffers. Call `tab.file.Close()` before releasing the tab and its
native view states. For a standalone reading surface like `MarkdownReader-14`,
retain `markdown.FocusRailState` and use `markdown.FocusRail` with
`FocusRailOptions.Enabled`. Wrap each tracked block with `scope.Track(key, content)`.

```go
codeblock.CodeBlock(&w.codeState, src, codeblock.Options{
    Title:    prop.Str("main.go"),
    Language: prop.Str("go"),
    Style:    codeblock.CodeStyleTokyoNight,
    Copy:     true,
    Controls: true,
})
```

## 2. AI Conversation, Tools & Agent Workbench

### Composer, WorkingBar & Context Window

- **Composer (`x/composer` + `x/sendbutton` + `x/modelpicker` + `x/goal`)**: `composer.Composer` (`Composer-01`..`09`) pairs `composer.State`, `modelpicker.Picker` / `modelpicker.Panel`, `goal.Popover`, prompt history, inline voice strip, and `sendbutton.Button` (`SendButton-01`). Retain `composer.State` (`Close()` on permanent retire), `modelpicker.State` (`Dismiss()`), and `goal.State` (`Dismiss()`), on the conversation model.
- **WorkingBar (`x/working`)**: `working.Bar` and `working.RoundMetrics` (`Working-01`..`11`) render a 36-DIP (or 32-DIP `Docked: true`) execution strip above the composer driven by truthful host `working.ExecutionState` (`ExecutionWorking`, `ExecutionThinking`, `ExecutionWaiting`, `ExecutionPaused`, `ExecutionCompleted`, `ExecutionFailed`) and decorative `ActivityVariant` (`ActivityCodex`, `ActivityKimi`, `ActivityClaude`, `ActivityGemini`, `ActivityRaster`, `ActivityOrb`, `ActivityParticles`, `ActivityParticleRing`), plus a 36-DIP round-ending metrics footer (`RoundMetrics`, `Working-11`) with leading actions, structured readings, optional `MetricTone` semantic emphasis (`MetricToneWarning`, `MetricToneDanger`, `MetricTonePositive`), and diagnostic `AlertNote` details.
- **Context (`x/contextmeter`)**: `contextmeter.ContextPercent`, `contextmeter.ContextUsage`, and `contextmeter.ContextWindow` (`Context-01`..`03`) report observed token usage and emit `OnCompact` intents without mutating host state.

```go
working.Bar(func() working.BarData {
    return working.BarData{
        Visible:         w.running.Get(),
        Execution:       working.ExecutionWorking,
        AnimateActivity: true,
        Status:          "Running tests",
    }
}, working.BarOptions{
    Docked:   true,
    Activity: working.ActivityOrb,
})
composer.Composer(&w.composerState, composer.Options{
    Placeholder: prop.Str("Ask anything..."),
    Status:      w.composerStatus.Get,
    OnSubmit:    w.handleSubmit,
    OnStop:      w.handleStop,
})
```

### Tool Calls, Tasks, Quota Pools & Shell Layout

- **Tool invocations (`x/toolcall`)**: `toolcall.ToolCall`, `toolcall.Group`, `toolcall.Recap`, and `toolcall.Thinking` (`ToolCall-01`..`08`). Share one `NameWidth` (default 92 DIP) across adjacent calls so summaries align; call `toolcall.GroupState.Dismiss()` to close the category overflow menu.
- **Messages, tasks & navigation**: `speechbubble.Bubble` (`x/speechbubble`, `SpeechBubble-01`..`06`), `messagenav.Navigator` (`x/messagenav`, `MessageNavigation-01`..`02`), `turnchanges.Card` (`x/turnchanges`, `TurnChanges-01`), `checklist.TaskChecklist` (`ui/checklist`, `TaskChecklist-01`..`02`), `todo.Popover` / `todo.List` / `todo.Rail` (`x/todo`, `TodoList-01`), `taskcard.Card` (`TaskCard-01`..`02`), `taskmonitor.Popover` / `Panel` (`TaskMonitor-01`).
- In `SpeechBubble-05`, `speechbubble.Options.InlineTags` highlights half-open UTF-8 byte ranges `[Start, End)` in `Text` when `Content == nil`.
- **Quota pools & workbench shell (`x/quotapool`, `x/shell`, `ui/commandpalette`, `ui/searchresults`)**:
  - `quotapool.Rail` / `Indicator` (`QuotaPool-01`..`04`): retain `quotapool.RailState` (`Dismiss()` for the detail card, `Reset()` to settle motion/scroll and timers); supports `VariantCornerBadge` and `VariantSubmergedLogo`.
  - `shell.Layout` (`x/shell`, `ShellLayout-01`..`03`): multi-pane **Layout, Overlays & Settings** workbench layout; allocate bounded height or `Grow(1)`. See the Gallery `ThreadInfo-01` composition (`internal/gallery/threadinfo.go`) for composing session metadata, collaboration trees, git commits, and artifacts.
  - `commandpalette.Palette` (`CommandPalette-01`) hands off workspace text queries to `searchresults.Panel` (`SearchResults-01`).

## 3. Common Anti-Patterns

- **Never retain build-scoped elements inside slot callbacks**: `Composer` (`TopTray`, `Header`, `LeadingToolbar`, `TrailingToolbar`, `Footer`) and `toolcall.ToolCall` (`Detail`, `Actions`) run synchronously during frame build—never store `*ui.Context` or returned `ui.Element` values.
- **Never let UI widgets infer backend completion or run timers**: `MarkdownReader` `Streaming: false` or `WorkingBar` labels must reflect real host receipts; `WorkingBar` `ExecutionPaused` requires an actual resumable suspension.
- **Never skip lifecycle cleanup on stateful AI/editor owners**: Call `Close()` on permanent owners (`composer.State`, `codeeditor.FileDocument`), `Dismiss()` on transient popovers (`modelpicker.State`, `goal.State`, `toolcall.GroupState`, `taskmonitor.State`), and `Reset()` on reusable mount/query states (`quotapool.RailState`, `searchresults.State`) when leaving or disposing a tab or window.
- **Never compare prose every frame in `textdiff.View`**: Compute `textdiff.Compare` once when source text changes and pass the immutable `*textdiff.Comparison`.
