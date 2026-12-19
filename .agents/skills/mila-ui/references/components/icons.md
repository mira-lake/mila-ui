---
packages: ["ui/icons", "ui/icons/brands"]
---

# Icons & Morph Icons

Embedded Lucide 1.66.0 SVG glyphs, file-type and folder icons, animated semantic icon recipes, two-state geometric morphing icons (`ui/icons`), and nominative AI provider brand marks (`ui/icons/brands`).

## Use / Do Not Use

- Prefer named functions (`icons.Plus`, `brands.Claude`, `brands.Codex`, `brands.Gemini`, `brands.OpenAI`) in static and Wasm apps so the Go linker prunes unused SVG constants; use `icons.ByName`, `icons.Must`, `brands.ByName`, or `brands.Must` only when dynamic string lookup is required.
- Use `icons.Morph` for purely decorative two-state transitions (`icons.MorphSidebar`, `icons.MorphList`, `icons.MorphGrid`, `icons.MorphCompact`, `icons.MorphMenu`, `icons.MorphSearch`, `icons.MorphPlay`, `icons.MorphCheck`).
- Use `icons.DrawFileType`, `icons.DrawFolder`, or `icons.NewFileTypePalette` for semantic file and folder glyphs, and `icons.AnimatedByName` or `icons.AnimatedFor` for custom hover/loop animated icon painting.
- Do not rely on `icons.Morph` for click handling, keyboard focus, or accessible labels; it sets `AccessHidden(true)` so enclosing controls such as `button.Button` or `button.StyleButton` own interaction.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/icons` and `github.com/mira-lake/mila-ui/ui/icons/brands`.
- Static lookup: `icons.ByName`, `icons.Must`, `icons.NameOf`, `icons.Names`; brand lookup `brands.ByName`, `brands.Must`, `brands.NameOf`, `brands.Names` (16 monochrome marks: `Claude`, `Codex`, `CommandCode`, `DeepSeek`, `Devin`, `Gemini`, `Kimi`, `Kiro`, `MiniMax`, `OpenAI`, `OpenCode`, `Qwen`, `StepFun`, `TencentCloud`, `Volcengine`, `Zhipu`).
- Morphing & animated APIs: `icons.Morph(variant, active, o)` (`variant` is `icons.MorphVariant`; `active` accepts `ui.BoolValue`) with `icons.MorphOptions` (`Size`, `StrokeWidth`, `Color func() style.Color`, `CheckColor func() style.Color`, `Duration`), `icons.MorphVariants`, `icons.MorphVariantByName`, `icons.PaintMorph`, `icons.AnimatedByName`, `icons.AnimatedFor`, `icons.AnimatedNames`. Configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- File-type icons: `icons.DrawFileType(name, size, tint)` (`name` accepts `ui.StringValue`), `icons.DrawFolder(open, size, tint)` (`open` accepts `ui.BoolValue`), `icons.NewFileTypePalette`, `icons.FileTypePalette`.
- Forms: `MorphIcon-01` (interactive 8-variant morphing icon matrix, mid-flight reversal, sizing, reduced motion, and button composition).

## State, Identity & Host Ownership

- Keep `icons.Morph` mounted with a reactive `active` signal or getter so mid-flight reversals track the same instance (key dynamic lists with `ui.For` or `.Key(...)` on sibling elements).
- `icons.ByName`, `icons.Must`, and named constructors return lazily parsed shared read-only `*ui.SVG` values (never mutate them); dynamic `ByName`/`Must` calls retain the full lookup inventory, whereas named functions allow Go linker pruning in static and Wasm binaries.
- No public `Close()` method exists on `ui/icons` or `ui/icons/brands`; morph interpolation state is local to the element and settles automatically.
- Enclosing host controls (`button.Button`, `button.IconButton`, `button.StyleButton`) own toggled booleans, click actions, focus rings, and accessible names.

## Key Contracts & Pitfalls

- Flipping `active` mid-flight reverses smoothly from current interpolated progress without jumping to an endpoint (`<= 1e-4` remaining distance snaps immediately; larger reversals scale duration proportionally); once settled, `icons.Morph` schedules zero animation frames.
- Motion snaps immediately under scoped `theme.WithReducedMotion`, window motion policy (`motion.Adopt`), system `ReduceMotion`, instant updates, hidden/inactive windows, offscreen clipping, or disabled ancestors.
- `icons.MorphCheck` automatically selects the highest-contrast checkmark cutout color against its resolved fill unless `MorphOptions.CheckColor` returns a non-zero color.
- Passing an invalid `icons.MorphVariant` to `icons.Morph` or `icons.PaintMorph` is a safe no-op that clears local motion state and renders an empty sized `AccessHidden(true)` box without drawing or animating.

## Related & Next Hop

- Button integration and toggle triggers: [button.md](button.md)
- Semantic colors and contrast tokens: [theme-and-tokens.md](../theme-and-tokens.md)
