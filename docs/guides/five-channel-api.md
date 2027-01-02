# Mila UI 1.0 Five-Channel API Guide

Every public component in `github.com/mira-lake/mila-ui/ui/*` and `github.com/mira-lake/mila-ui/x/*` routes inputs, modifiers, configuration, lifecycle commands, and motion policy through five distinct channels. Keeping each concern on its own channel eliminates duplicate option fields, prevents native slot collisions, and keeps Go call sites small and predictable.

| Channel | Mechanism | Owns |
| --- | --- | --- |
| 1. Primary Data | Positional arguments (`ui.*Value`, `prop.IntValue`, `func() T`, `*ui.Signal[T]`) | Required values, bound editable signals, live collections |
| 2. Native Chaining | Returned `ui.Element` or native editor (`*ui.TextInputElement`, `*ui.TextAreaElement`) | `.Disabled`, `.Hidden`, `.Label`, `.Tooltip`, `.Description`, `.Style` (plus `.OnClick` on action controls that expose it) |
| 3. Reactive Options | `ui/prop` aliases (`prop.Text`, `prop.Bool`, `prop.Int`, `prop.Float32`, `prop.Float64`) on keyed `Options` | Optional labels, placeholders, flags, numeric thresholds, visual metadata |
| 4. Lifecycle & State | Host-owned `*State` + `Close()` / `Dismiss()` / `Reset()` + outer `ui.DynamicOn` | Imperative commands, permanent disposal, popup dismissal, reusable resets, structural owner swaps |
| 5. Reduced Motion | `theme.Appearance.ReduceMotion`, `theme.WithReducedMotion`, `motion.Adopt`, `motion.Reduced()` | Scoped, window, and system motion settlement |

## Channel 1 — Positional Primary Data

Required data and live writable bindings are passed as explicit positional arguments before the keyed `Options` struct.

- **Read-only scalar & list inputs** accept MyGo value constraints (`ui.StringValue`, `ui.BoolValue`, `ui.FloatValue`, `ui.ListValue[T]`) or `prop.IntValue` (`int | func() int`), so callers pass static values, closures, or `sig.Get` without boilerplate.
- **Writable controls** accept the caller's `*ui.Signal[T]` directly (never a copy).
- **Structured domain views** accept concrete `func() T` readers or `*ui.Signal[*Data]` snapshots rather than bespoke generic union interfaces.

```go
button.Button(titleSig, button.Options{Style: button.Style{Variant: button.Primary}})
badge.Count(unreadSig.Get, badge.Options{})
gauge.Gauge(cpuPct, gauge.Options{})
motion.PanelReveal(openSig, motion.PanelRevealOptions{}, renderPanel)
list.List(listState, itemsSig, list.Options{})
input.Input(nameSig, input.Options{Placeholder: prop.Str("Workspace name")})
```

## Channel 2 — Native `ui.Element` Chaining & Root-Element Purity

Components return the native root `ui.Element` (or, for text-input controls such as `input.Input` and `textarea.TextArea`, the inner native editor `*ui.TextInputElement` / `*ui.TextAreaElement`) so callers apply standard MyGo modifiers directly on the returned element or an enclosing container:

```go
button.Button("Deploy", button.Options{
    Style: button.Style{Variant: button.Primary},
}).
    Disabled(isBusy).
    Hidden(hideDeploy).
    Tooltip("Deploy the active release").
    Description("Publishes the current build to production").
    Style(style.AlignSelf(style.Start)).
    OnClick(runDeploy)
```

**Concrete element chaining order**: Constructors that return a concrete element pointer—such as `*ui.TableElement[T, string]` (`table.Table`), `*ui.TextInputElement` (`input.Input`), or `*ui.TextAreaElement` (`textarea.TextArea`)—return `ui.Element` once you call a generic embedded `ui.Element` modifier (such as `.Key(...)`, `.Disabled(...)`, or, on `*ui.TextInputElement` / `*ui.TextAreaElement`, `.Style(...)`; `*ui.TableElement.Style(...)` preserves the concrete table pointer). Chain concrete methods (`.RowLabel`, `.SelectMany`, `.KeepOffset`, editor methods, etc.) before calling modifiers that return `ui.Element`.

**Root-element purity rule**: Public components never call `.Disabled(...)` on their own returned element. Because MyGo stores one `.Disabled` slot per element, keeping that slot untouched guarantees that caller `.Disabled(...)` chaining and ancestor `.Disabled(...)` subtrees always compose cleanly without overwriting each other. Chain `.OnClick(...)` only on action controls that leave the click slot open for callers (such as `button.Button`); stateful triggers that bind internal toggle or popover handlers (such as `todo.Popover`) own their own click slot.

## Channel 3 — `ui/prop` Type Aliases

Optional reactive fields inside `Options` structs use the zero-cost type aliases in `github.com/mira-lake/mila-ui/ui/prop`:

- `prop.Text` (`type Text = func() string`): nil means `""`. Use `prop.Str("literal")` for static strings or pass `sig.Get` directly.
- `prop.Bool` (`type Bool = func() bool`): nil means `false` unless documented otherwise. Use `prop.True`, `prop.False`, `prop.Flag(v)`, `prop.Not(b)`, or pass `sig.Get` directly.
- `prop.Int` (`type Int = func() int`), `prop.Float32` (`type Float32 = func() float32`), and `prop.Float64` (`type Float64 = func() float64`): nil means unset (use the component's documented default). Use `prop.IntVal(n)`, `prop.Float32Val(x)`, `prop.Float64Val(x)` for static values (zero-alloc for `0`, distinct from `nil`), or pass `sig.Get` directly.

Every optional property has a single field—there are no `*Func` twin fields or `*Func` twin constructors.

**Icon field types (`func() *ui.SVG` vs `*ui.SVG`)**: Reactive icon fields on action options such as `button.Options.Icon` / `button.Options.EndIcon` take `func() *ui.SVG`—pass the icon constructor function value directly (for example `icons.Command`, without parentheses). By contrast, data-item structs and direct icon constructors such as `commandpalette.Item.Icon`, `segmented.SegmentOption.Icon`, `settings.SubNavItem.Icon`, `filetree.FileNode.Icon`, and `button.IconButton` take `*ui.SVG` (call `icons.Command()`).

```go
checkbox.Checkbox(agreedSig, checkbox.Options{
    Label:       prop.Str("Accept release terms"),
    Description: errMsgSig.Get,
    Invalid:     hasErrSig.Get,
})

input.Input(tokenSig, input.Options{
    Label:       prop.Str("API token"),
    Placeholder: prop.Str("Paste token"),
    ReadOnly:    prop.Flag(locked),
    Invalid:     prop.Not(validSig.Get),
})
```

## Channel 4 — `*State` Imperative Commands & Lifecycle Ownership

Stateful components separate durable state from transient view rendering:

- **Host owns `*State`**: Allocate and retain `*State` on your window or domain model—never inside a reactive view closure.
- **Imperative commands live on `*State`**: Methods such as opening, focusing, resetting, or acknowledging async receipts run on the retained state handle.
- **Distinct lifecycle verbs (nil-safe and idempotent)**:
  - `Close()` permanently disposes resource owners (`composer.State`, `dropzone.State`, `pathpicker.State`, `treetable.State`, `codeeditor.FileDocument`, `settings.PreferenceField[T]`, `sidebar.ArchivedSessionsState`); closed instances cannot be reused.
  - `Dismiss()` closes transient overlays, popovers, menus, or lightboxes (for example `floatingpanel.State.Dismiss()`, `hovercard.Scope.Dismiss()`, `imageviewer.State.Dismiss()`) while keeping the state reusable.
  - `Reset()` clears transient mount state, caches, active requests, or timers (for example `markdown.State.Reset()`, `searchresults.State.Reset()`, `undobutton.State.Reset()`) while keeping the state reusable.
- **Wrap structural or owner swaps in `ui.DynamicOn`**: Keep keyed `Options` structs immutable per mount; when switching to a different document, session, or structural configuration, remount cleanly at the boundary with `ui.DynamicOn`.

```go
// Retained on the window or session model (outside View):
state := composer.NewState()
// On session or window retirement:
state.Close()

// Inside View, remount cleanly when the active session owner changes:
ui.DynamicOn(activeSessionID.Get, func(id string) {
    composer.Composer(sessions[id].Composer, composer.Options{})
})
```

## Channel 5 — Scoped Reduced Motion

Components never declare per-widget `ReduceMotion` fields on `Options`. Instead, reduced motion flows hierarchically through three layers and is read with zero-argument `motion.Reduced()`:

1. **System preference**: `ui.Current().Preferences().ReduceMotion`
2. **Window policy**: `motion.Adopt(motion.Policy{ReduceMotion: true})`
3. **Subtree or appearance scope**: `theme.Appearance.ReduceMotion` (via `theme.AppearanceOptions{ReduceMotion: true}`) or `theme.WithReducedMotion(localReader, build)`

```go
// Window-wide policy:
motion.Adopt(motion.Policy{ReduceMotion: windowReduced})

// Local subtree override (read by every nested component automatically):
theme.WithReducedMotion(localReducedSig, func() {
    renderAnimatedSection()
})

// Inside any component or custom animation:
reduced := motion.Reduced() // true if system, window, or scoped theme reduces motion
```

When `motion.Reduced()` reports `true`, finite transitions settle immediately and ambient animations schedule zero frames.
