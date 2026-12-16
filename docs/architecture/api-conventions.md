# Public API conventions

## Names

The package qualifier supplies the component name. Use `pkg.Options`,
`pkg.State`, `pkg.Style`, `pkg.Tone`, `pkg.Size`, `pkg.Variant`, `pkg.Item`,
and `pkg.Entry` where the package already identifies the role. Keep a
form-specific qualifier when it distinguishes APIs in the same package, as in
`menu.ActionMenuOptions`. Name configuration structs `Options` or
`<Form>Options`. Reserve `Config` and `Props` suffixes outside the public UI API.
Attach GoDoc comments starting with the exported identifier to every exported
type, function, method, constant, variable, and named exported struct field
(anonymous embedded types inherit documentation from the embedded type).

## Options

Make the zero value of an options struct safe and useful. Omitted fields use
documented defaults or leave optional behavior disabled. Pass required values
as explicit arguments where practical. Use keyed literals in consumers, Gallery
usage, and documentation so optional fields can be added with compatible
zero-value behavior.

## Render slots and event callbacks

Render slots run when their content mounts. Use `func()` for plain content
and business arguments such as `func(id string)` or `func(Preview) ui.Element`
for parameterized slots. Use `ui.Current()` inside the mounted view when a
window service is needed. Bind changing labels, values and options to readers
or the component's documented function fields. A slot can remain mounted
through many updates.

Event callbacks use the `On*` prefix (`OnClick`, `OnChange`, `OnSubmit`,
`OnAction`, `OnOpen`, `OnClose`, `OnInvoke`, and so on). Keep side effects in
event handlers. Publish background results through the owning window's
`Update` method.

## Disabled state

When `.Disabled(true)` is chained on a component's returned element—or when a
control renders inside an ancestor marked `.Disabled(true)`—the following
baseline contract applies (sub-feature flags with narrower scope, such as
`composer.ContextOptions.CompactDisabled`, follow their own field GoDoc):

- **Interaction inertness**: Native controls become disabled (`.Disabled(true)`),
  blocking pointer/touch activation, hover/press feedback, keyboard focus and
  Tab traversal, and component `On*` callbacks. Popover and menu controls (such
  as `menu.ActionMenu`, `sidebar.SessionActionMenu`, and
  `sidebar.WorktreeActionMenu`) close any open popup and disable context-menu
  opening. Inside open menus, disabled items stay readable with their label or
  reason while native keyboard and typeahead navigation skip them.
- **Visual and motion behavior**: Interactive controls prefer
  `theme.Tokens.Disabled` (`ApplyDisabled`) for unavailable surfaces, borders,
  and inks; non-interactive or decorative indicators (such as
  `badge.Count` / `badge.Badge` with `.Disabled(...)`) may use muted semantic foreground tokens per their
  component semantics. Interactive and continuous animations settle immediately
  with zero pending frames.
- **Host boundary**: `Disabled` governs UI interaction, not domain authorization.
  Hosts should still guard asynchronous completions or programmatic calls
  against stale state.

## Motion and reduced motion

The reader returned by `motion.Reduced()` tracks three sources.
Read it in the binding that controls the transition.

1. Scoped theme `theme.Appearance.ReduceMotion` (or `theme.WithReducedMotion`)
2. Window-level `motion.Policy.ReduceMotion` (adopted via `motion.Adopt`)
3. System preference `ui.Current().Preferences().ReduceMotion`

When any of the three is true, finite transitions snap immediately and
decorative or ambient motion stops requesting frames.

## Theme, paint, and reactive boundaries

- **Accessibility preferences belong to `ui/theme`**: Only `ui/theme` reads
  system contrast and transparency preferences (`Preferences().HighContrast`,
  `Preferences().ReduceTransparency`). Components consume semantic tokens and
  recipes from `theme.TokensOf()` rather than branching on `theme.Tokens.Traits`,
  `theme.Tokens.HighContrast`, or `theme.AppearanceMode` comparisons.
- **No static-weight color mixing outside `ui/theme`**: Components do not derive
  new static palette colors with constant-weight `Mix`, `MixOklab`, `Blend`,
  `WithAlpha`, `theme.WithAlpha8`, `Lighten`, or `Darken` calls; dynamic
  interpolation driven by live animation or interaction variables remains
  allowed.
- **Paint hot-path hygiene**: Keep `.Draw`, `.DrawOver`, and `.DrawUnder`
  callbacks (and direct draw helpers called from them) free of uncached
  `ShapeText`/`ShapeRichText*`, `fmt.Sprint*`, and `sort.*` work;
  cache shaped layouts and measurements across frames when drawing custom text.
- **Reactive observation**: Prefer unified snapshot watchers and repaint
  helpers over hand-rolled revision-counter diffing loops, and avoid ad-hoc
  `ui.Flush()` calls, `DisabledNow` probes, or package-global `atomic` identity
  counters in component packages.

## State and cleanup

The host retains mutable `State` across frames for each logical instance and
window. Lifecycle methods use three distinct, nil-safe, idempotent verbs:

- **`Close()`** (permanent disposal, not reusable): Declared by types that own
  timers, background tasks, channels, bitmaps, terminal receipt guards, or
  closeable sub-states. Call it when permanently retiring the owner; subsequent
  mounts and mutations are safely ignored or rejected and never silently revive
  a closed state. A promoted method on an embedded field cannot cover the
  owning state's cleanup contract.
- **`Dismiss()`** (transient UI dismissal, reusable): Closes popovers, menus,
  floating panels, previews, or lightboxes so the same state can open again.
  Document focus return, confirmation-guard clearing, or hover warmth reset
  explicitly in GoDoc.
- **`Reset()`** (return to initial or detached state, reusable): Clears caches,
  filters, active selections, mounted view handles, or transient timers and
  animation loops while keeping the state usable or remountable.

Review ownership and cleanup behavior even when the
[architecture checks](../../tests/architecture/api_conventions_test.go) pass.

### Nil-state contract

- **Required state panics immediately**: Stateful rendering entry points that
  require caller-owned state panic at entry with
  `"<pkg>: <Func> requires a non-nil *<Type>"`.
- Some components accept `nil` for a mount-local owner. For example,
  `composer.Composer` and `codeblock.CodeBlock` can allocate local state.
  Retain an explicit state when the content must survive a remount.
  Other entry points may render nothing or provide a read-only fallback.
  Consult the function's GoDoc and the
  [optional-state checks](../../tests/architecture/api_contracts_gate_test.go)
  for the contract of a specific component.

## Compatibility

Before v1.0, make intentional API corrections directly and migrate callers,
examples, tests, and docs together. Record the old and new public names in the
[migration guide](migration.md#package-scoped-public-type-names) when removing superseded names.

From v1.0 onward, compare the candidate against the latest release in its
major version with [`apidiff`](https://pkg.go.dev/golang.org/x/exp/cmd/apidiff).
Review behavioral contracts separately. Publish compatible additions in a
minor release and compatible fixes in a patch release. Put incompatible
changes in a new major version with migration guidance. Follow the
[Go module versioning rules](https://go.dev/doc/modules/version-numbers).
