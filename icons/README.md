# Shared icons

A selected, embedded subset of [Lucide 1.47.0](https://www.npmjs.com/package/lucide/v/1.47.0).
The SVGs retain the 24×24 grid, 2-unit round strokes and `currentColor`.
They are normalized static assets; no JavaScript binding or morphing engine is
included. ISC and applicable Feather MIT notices are in [LICENSE](LICENSE).

Use `icons.Plus()`, `icons.Copy()` and the other named functions with native
`ui.Icon` or Mila button options. Returned SVGs are shared read-only resources.
Button labels belong to the action, not the decorative glyph. Keep color and
rendered size with the consuming component. Add a glyph only for a real use;
keep the same visual vocabulary across a surface.
