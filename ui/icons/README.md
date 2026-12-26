# Shared icons

Full embedded vocabulary of [Lucide 1.66.0](https://www.npmjs.com/package/lucide-react/v/1.66.0)
(2,015 primary icons plus 276 historical aliases and 5 custom shapes: 2,020 canonical embedded icons).
The SVGs retain the 24×24 grid, 2-unit round strokes and `currentColor`.
They are normalized static assets; no JavaScript binding or morphing engine is
included. ISC and applicable Feather MIT notices are in [LICENSE](LICENSE).

AI model and provider brand marks live in the separate [`icons/brands`](brands/README.md)
subpackage under [LobeHub MIT attribution](brands/LICENSE) with a nominative
trademark notice.

## Usage

Use typed functions (`icons.Plus()`, `icons.Copy()`, `icons.Search()`, `icons.SlidersHorizontal()`)
or dynamic lookup (`icons.ByName("sliders-horizontal")`) with native `ui.Icon`
or Mila button/input/sidebar options. Returned `*ui.SVG` values are lazily parsed
on first use and shared read-only across the process. Use `icons.NameOf(glyph)`
or `brands.NameOf(glyph)` to recover its canonical asset name, including when
the caller loaded an alias. Caller-created SVGs and filled selection derivatives
have no canonical embedded name.

Typed accessors reference individual generated SVG string constants, allowing the
Go linker to discard unused glyphs from static and WebAssembly (Wasm) binaries.
Prefer typed functions (`icons.Plus()`, `brands.Claude()`) when minimizing bundle
size; dynamic `ByName` and `Must` lookups retain the canonical name, alias, and
raw SVG lookup inventory.

### Canonical names and compatibility aliases

- `Names()` returns a sorted copy of the 2,020 canonical kebab-case asset names
  (without duplicate alias entries).
- `ByName(name)` and `Must(name)` trim whitespace, fold case, and accept both
  canonical names and the 276 historical Lucide aliases. Both resolve to the
  same shared `*ui.SVG`, and `NameOf(glyph)` always returns the canonical name.
- Generated Go accessors expose canonical names (for example
  `BetweenHorizontalEnd()`, `SendHorizontal()`, `Axis3d()`, `Grid2x2()`) along
  with compatibility aliases preserved from upstream Lucide spelling and casing
  history (such as `BetweenHorizonalEnd()`, `SendHorizonal()`, `Axis3D()`,
  `Grid2X2()`). Prefer the canonical function in new code; alias GoDoc comments
  point directly to their canonical target (`is an alias for [...]`).

Button labels belong to the action, not the decorative glyph. Keep color and
rendered size with the consuming component. To add or regenerate SVG wrappers,
place normalized `.svg` files in `svg/` (or `brands/svg/`) and run `go run ./cmd/icon-gen`.
Pinned aliases and retained semantic descriptions live in `metadata.json`; the
generator reads only these repository inputs and needs no private workspace.
Run it twice and compare the generated files to check reproducibility.

`HeartFilled()` and `BookmarkFilled()` are lazy read-only filled selection
derivatives of the pinned outline path resources. They do not change the shared
outline glyphs or the generated source inventory.

## Animated semantic recipes

`AnimatedByName`, `AnimatedFor`, and `AnimatedNames` expose lightweight,
data-driven MyGo vector motion recipes (`animated.go`, `animated_recipes.go`)
aligned to the exact 24×24 Lucide stroke geometry. Consuming controls (such as
`toolcall.ToolCall`) render the static `*ui.SVG` at rest with zero animation cost
and invoke `Animated.Paint` / `Animated.PaintSettle` only while running,
settling, or playing a single-shot hover pulse.

## Two-state geometric morphing icons

`Morph`, `PaintMorph`, `MorphVariants`, and `MorphVariantByName` provide eight
native two-state geometric morph recipes (`MorphSidebar`, `MorphList`,
`MorphGrid`, `MorphCompact`, `MorphMenu`, `MorphSearch`, `MorphPlay`, and
`MorphCheck`) rendered directly with `ui.Path` primitives (`morph.go`,
`morph_recipes.go`). Rapid `active` flips reverse smoothly from the current
interpolated progress along a 300ms `cubic-bezier(0.645, 0.045, 0.355, 1)`
curve, snap immediately under reduced motion, `c.Instant()`, hidden/inactive
windows, offscreen clipping, or disabled ancestors, and schedule zero frames
once settled. Host controls own actions, focus, and accessible labels.
