# Code Block

`CodeBlock` presents a caller-supplied code snapshot through MyGo's native
read-only editor. It provides syntax highlighting, native selection/search,
optional line numbers, wrapping, full-source copy, real collapse, emphasized
lines and a host toolbar slot. It performs no file access or execution.

Example imports for this page:

```go
import (
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

```go
var reader codeblock.State
reader.SetLineNumbers(true)
codeblock.CodeBlock(&reader, source, codeblock.Options{
	Title: prop.Str("main.go"), Language: prop.Str("go"), Copy: true,
	Collapsible: true, Controls: true, Height: 260,
})
```

## Presentation and ownership

Mount the block once in the view. Pass a string for a fixed snapshot or a
`*ui.Signal[string]` for changing source. Give each mounted file, comparison
panel or language sample its own zero-value `codeblock.State` per window.
Keep mutations on the UI thread. With a nil state the block owns local state
until unmount. Wrap `CodeBlock` in `ui.DynamicOn` to switch owners and bind
the matching source to the same document choice.

`Wrap()`, `LineNumbers()` and `Collapsed()` report local preferences. Update
them with `SetWrap`, `SetLineNumbers` and `SetCollapsed` without changing the
source. `Controls` exposes find, wrap and line-number buttons.
`Collapsible` exposes collapse/expand. A collapsed body stays mounted
while becoming hidden, preserving native selection and scroll. `HideHeader`
omits the toolbar. `Copy` explicitly opts into a full-original-source action.
Expand a collapsed block before using its find toolbar button. The button
toggles its native panel; Escape and the panel close
button keep its emphasis synchronized with keyboard-opened search too.
`Actions` builds native controls in the trailing toolbar slot; the host owns
their callbacks. Use `ui.Current()` in handlers for window services.

Hosts can opt into a denser header with `Compact: true`. Its header shows a title and soft wrap, with optional leading disclosure and original-text copy; add `Controls: true` to show the detected native language name for a declared grammar, find in the original text and toggle line numbers.

Use `Embedded: true` when placing a code block inside an enclosing card (such as an expanded tool card). It softens the outer border to a whisper hairline (with a stronger adaptive hairline on pure-black OLED surfaces), scales the header strip down to 28 DIP below the host row, dims resting toolbar buttons until hover/focus/copy while keeping standard `Controls` and `Copy` button roles intact. For managed `diff` blocks (`Theme == nil`), `@@` hunk headers use calm cool-blue metadata ink rather than red; unfocused managed read-only blocks suppress stray bracket-matching outlines at the idle caret. Both `Compact` and `Embedded` size zero-`Height` short snapshots to their content, make room while find is open, and respect `MaxHeight` for long output.

`Title` is an optional filename/heading. `Label` overrides the native content
accessibility name; otherwise it uses Title or the library's code-content label.
`Language` selects a native lexer by its name/alias (for example `go`, `tsx`,
`json`, `python`, `yaml`, `shell`, `rust`, `css`, `sql`, `markdown`). Empty or
unknown names use plain text; no language is guessed from the source.

`Height` is the bounded body viewport in DIPs. With zero Height, the component
estimates short logical content at 19.5 DIPs per line, with an 84 DIP minimum
and an effective cap of `max(MaxHeight, 84)` (default 320). A cap of 40 therefore yields 84 DIPs. Compact and embedded automatic layouts cap the measured body plus padding at the configured limit without the 84-DIP floor. Additional wrapped rows scroll within that
viewport. Horizontal scrolling remains native when wrapping is off. Native
editor rendering handles the visible viewport of long content; initialization,
snapshot replacement and full copy still process the complete source.

`Highlights` contains one-based inclusive logical `CodeLineRange` values.
Out-of-range ends clamp to the last line and invalid ranges are ignored.
Automatic Mila on OLED marks static `Highlights` in the native gutter, including
when line numbers are hidden. Other palettes use full-row reading emphasis;
across all appearances, whenever `LineNumbers` is enabled, line-background
highlights (both static `Highlights` and `ScrollTo` locate pulses) extend
continuously across the line-number gutter with a 2-DIP leading accent rail and
contrast-checked line numbers, clipping around any open find or go-to-line panel.

## Exact source and native selection

For a running command, publish accumulated output snapshots to the same
source signal with `FollowOutput: prop.True`. The viewport follows while the reader is at
the end. Scrolling back or selecting text keeps the reading position as output
arrives. Scroll back to the end to follow again after clearing the selection,
or use **Latest output** in the header. This action moves the caret to the end.
When a final receipt adds missing leading lines ahead of a uniquely identifiable
output segment, the reader keeps selected bytes and the visible line with that
segment. Copy always uses the supplied snapshot.

`Source()` returns the exact supplied string. The toolbar's **Copy original**
action copies that complete string, including indentation, trailing spaces,
CRLF/LF, trailing newlines and large JSON integer spelling, even while collapsed.
The button shows “Original source copied” when the clipboard accepts the write.
“Copy failed” lets the reader retry immediately with the same selection and
collapse state. Feedback lasts two seconds for the current snapshot.

MyGo normalizes CRLF and lone CR to LF in its display buffer. Native Ctrl+C/context-menu
selection copy follows that LF representation. `SelectedSource()` instead
exports original bytes for nonempty native selections, joining disjoint ranges
with LF. `Select(start, end)` uses original UTF-8 byte offsets; a CRLF is one
display newline and an offset inside it resolves to its beginning.

`SetSource(snapshot)` replaces this same object's snapshot; CodeBlock applies the
initial source and subsequent source binding changes automatically. Equal snapshots do nothing. Replacement preserves
selection endpoints by original byte position, clamped when shortened, and
retains vertical scroll where possible. It does not semantically track text
inserted before a selection. Snapshots do not build an editable document undo
history. An empty snapshot clears old content. `ScrollTo(line)` reveals a
one-based logical line without activating another file, clamping lines outside
the snapshot to its first or last line, positioning the target near the upper
third of the viewport (clamped at document boundaries), and triggering a brief
locate pulse highlight on that line (holding then fading smoothly; under
reduced motion—via `theme.WithReducedMotion`, `motion.Adopt`, or the system preference—it holds briefly and fades linearly from 65%
of the normal peak, and collapsing the body or hiding the window clears the
pulse immediately). Replacing with an unrelated snapshot clears any pending
scroll target and active locate pulse; when `FollowOutput` rendering detects
complete prepended lines ahead of a unique occurrence of the previous snapshot,
both pending scroll and active pulse lines shift forward by the prepended line
count (calling `SetSource(prefix + old)` directly or rendering with
`FollowOutput` off treats the replacement as an unrelated snapshot and clears
them); trailing appends preserve them while in bounds; jumping to the
latest output clears both pending scroll and pulse, and `Select` clears any
pending scroll. `ViewOffset` and `RawOffset` map
between original and normalized byte positions, clamping to the corresponding
buffer bounds. `Editor()` exposes the retained read-only editor for selection
and match queries, including before the first render. Supply snapshots through
`SetSource` or `CodeBlock` to keep its offset mapping synchronized.

Native read-only behavior still permits selection, scrolling and find, while
typing, cut, paste and delete cannot modify the code. The shared find face keeps
the native query/match engine, Enter/Shift+Enter navigation and Escape closing.
Keyboard, platform accessibility and clipboard delivery retain the capabilities
of the consuming MyGo target.

## Shared code palette

`CodeTheme(uiTheme)` returns a caller-owned native `editor.Theme`. It starts
with the pinned SDK's GitHub token colors and Mila's text/selection/focus roles,
uses the warm inset code surface, strengthens light comment/function/invalid-token colors and
keeps line numbers opaque. CodeBlock caches that default theme per retained
state. Supply `codeblock.Options.Theme` for a custom native palette.

`CodeStyles()` lists the built-in `CodeStyle` values in picker order. The zero value
(`CodeStyleAuto`) selects the syntax palette paired with the active UI preset.
An explicit `CodeStyleMila` selects the native face. Unknown styles use that face. The named styles adapt
VS Code Light+/Dark+ (`CodeStyleClassic`), Latte/Mocha
(`CodeStyleCatppuccin`), GitHub Light/Dark Default (`CodeStyleGitHub`),
Tokyo Night Day/Night (`CodeStyleTokyoNight`), and Dracula Alucard/Classic
(`CodeStyleDracula`). Each maps its original colors to MyGo token classes and
adjusts foregrounds as needed for contrast. Language and style are independent.
`ColorMode` selects a `CodeColorMode`:
`CodeColorAuto` (zero, following the surrounding app), `CodeColorLight` or
`CodeColorDark` for this block alone. Unknown modes follow the app.
With the Mila style, automatic mode uses the shared inset of the window. The
OLED inset is black. Choose `CodeColorDark` to keep the regular dark code
surface there.

```go
var sample codeblock.State
codeblock.CodeBlock(&sample, source, codeblock.Options{
	Title: prop.Str("sample.py"), Language: prop.Str("python"),
	Style: codeblock.CodeStyleCatppuccin, ColorMode: codeblock.CodeColorDark,
	Copy: true, Controls: true, Collapsible: true,
})
```

The whole block uses a native `ui.Themed` scope: title, toolbar, find panel,
context menus and tooltips adopt the same local appearance. It preserves host
metrics and typography and does not change the window or sibling controls.
Call `sample.SetStyle(...)` and `sample.SetColorMode(...)` to change palettes in place.
Switching style/mode retains the original native buffer, selection, search and
scroll. Theme adoption is cached per reading state, with no global registry.

`CodeThemeFor(uiTheme, style)` returns the corresponding caller-owned native
editor palette for editors or diffs. `ResolveStyle(style)` normalizes an unknown
or automatic `CodeStyle` to a concrete built-in style, while
`ResolveStyleFor(style, preset)` resolves `CodeStyleAuto` against a specific
`theme.PresetID`. `ApplyFace(parent, style, dark)` returns a caller-owned
`*ui.Theme` copy carrying the selected code chrome and polarity without mutating
`parent`. Components that repeatedly scope local code palettes across frames can
retain a zero-value `AppearanceState` and call `Resolve`, `ResolveFor`, or
`ResolveAppearance` to cache the resolved `(theme.Appearance, *editor.Theme)` pair.
These presets map colors onto MyGo's
25 token classes; they do not import TextMate scope rules or language-service
semantic coloring. Some light palette colors are darkened to maintain 4.5:1
small-text contrast on the normal code surface; emphasis/selection use their
native overlay colors. See [attribution](../architecture/sources.md#code-palette-adaptations).

An explicit `Theme` remains a native editor override. Its nonzero background,
text, line number, cursor and selection colors also scope the block's chrome;
a visible custom background determines the light/dark appearance and takes
precedence over ColorMode. Translucent backgrounds are evaluated over the
enclosing background. Other zero native fields keep the SDK's fallback
semantics.
For a customized preset, start from CodeThemeFor and edit that caller-owned
value. The component never mutates the supplied theme.

[CodeEditor](code-editor.md) uses this same palette and search face; native diffs
can also consume CodeThemeFor.
It does not replace the existing gallery usage blocks or Markdown rendering.

## Discoverable forms

Under **Reading & Developer → Code Display**, `CodeBlock-01`–`11` show basic highlighting,
line numbers, long lines/wrapping, collapse/original copy, multiple languages,
toolbar actions, line emphasis, host snapshot updates and 10,000-line reading, followed by theme selection and a same-source
three-palette comparison. Each comparison panel retains an independent reader.
The module showcase contains real controls; each detail page adds relevant
settings and matching usage. Language samples and update chunks are local demo
data, not application services.

[Implementation](../../ui/codeblock)
