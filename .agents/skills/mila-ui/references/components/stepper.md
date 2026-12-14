---
packages: ["ui/stepper"]
---

# Stepper (`ui/stepper`)

Process and task-plan stepper (`stepper.Stepper`) displaying a finite sequence of caller-supplied `status.State` steps with numbered, icon, or dot markers, horizontal or vertical layout, and optional `stepper.State` snapshot helpers.

## Use / Do Not Use

- Use `stepper.Stepper` for multi-step workflows, onboarding, or live task plans where each step carries a discrete `status.State` (`StatusPending`, `StatusRunning`, `StatusDone`, `StatusFailed`, `StatusUnknown`).
- Use `checklist.TaskChecklist` (as shown in `TaskChecklist-02` via `ui/checklist`) when you want a vertical task list with struck-through completed titles and per-row trailing action buttons.
- Do not confuse `stepper.Stepper` with MyGo's numeric `ui.Stepper`, which increments/decrements numbers.
- Do not expect `stepper.Stepper` to execute steps, advance `Options.Current`, or auto-mark prior steps as done; all step states are explicit host facts.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/stepper` (and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text`).
- Primary call & state: `stepper.Stepper(items, o) ui.Element` (`func Stepper[V ui.ListValue[StepItem]](items V, o Options) ui.Element`, accepting a slice, `func() []stepper.StepItem`, signal, or memo), `stepper.Options`, and optional `*stepper.State` (`stepper.NewState()` or zero-value `stepper.State`).
- State helper methods: `State.StepItems()`, `State.Current()`, `State.Replace(items, currentID)`, `State.Update(id, state, detail)`, `State.SetCurrent(id)`.
- Options channels: `Options.Label` and `Options.Current` are `prop.Text` (`prop.Str` or `func() string` getter, such as `State.Current`); `Style`, `Vertical`, `LabelsBelow`, and `OnSelect` are mount-time static options (wrap in `ui.DynamicOn` to switch layout or style dynamically).
- Marker styles (`stepper.Style`): `stepper.StepperNumbers` (default), `stepper.StepperIcons`, `stepper.StepperDots`; layout flags `Options.Vertical` and `Options.LabelsBelow`.
- Forms: `Stepper-01..07` (horizontal numbers, icons and connectors, `LabelsBelow`, `Vertical` details, failure state, selectable viewing with `OnSelect`, `StepperDots` with text states) and `TaskChecklist-02` (Live Task Plan projecting `stepper.State` into `checklist.TaskChecklist`).

## State, Identity & Host Ownership

- Supply nonempty unique `StepItem.ID` values across steps. Pass `State.StepItems` as `items` and `State.Current` as `Options.Current` into `stepper.Stepper` for reactive updates from `*stepper.State`, or pass a static `[]stepper.StepItem` slice directly.
- Caller owns `[]stepper.StepItem` and the current step ID (either directly or via `*stepper.State`, kept on the owning model and mutated only on the UI thread via `Window.Update`—there is no internal mutex). Chain native `.Disabled(...)` on the returned `ui.Element` to disable interaction, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- No public `Close()` method exists on `stepper.State`; spinner and check animations inside `status.TaskMarker` clean up automatically on unmount.
- The host owns step execution, retry/cancel logic, persistence, and detail inspection when `Options.OnSelect` fires.

## Key Contracts & Pitfalls

- Every `StepItem.ID` must be nonempty and unique; `State.Replace` copies the slice and validates unique IDs and `currentID` membership atomically, rejecting invalid inputs without partial updates.
- `State.Update(id, state, detail)` overwrites `Detail` verbatim—passing `""` explicitly clears prior detail text; `Options.Current` only highlights viewing context and never alters step completion states.
- Without `Options.OnSelect`, steps are read-only with zero Tab stops; when supplied, enabled steps become focusable buttons (reporting original `StepItem.ID`), while `StepItem.Disabled` blocks user activation without blocking host state updates.
- Horizontal `LabelsBelow` and `StepperDots` use a 180-DIP minimum per step. Other inline steps flex from 148 DIP, except the final step when both `Detail` and `Caption` are empty (capped at 240 DIP and contributing 100 DIP to the minimum total width). Overflow scrolls horizontally; vertical layouts wrap `Detail` to available width.

## Related & Next Hop

- Single-step status mark and vocabulary: [status-indicator.md](status-indicator.md)
- Task checklist composition: [checklist.md](checklist.md)
