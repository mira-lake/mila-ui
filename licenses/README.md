# Third-party dependencies and distributed assets

## Direct Go dependencies

| Module | Use |
| --- | --- |
| [MyGo v0.10.0](https://github.com/egoist/mygo/tree/v0.10.0) (MIT) | Native UI, text, rendering and the Gallery toolchain. The official build uses the pinned module in [go.mod](../go.mod). The optional enhanced build applies local patches to that revision and retains the [SDK license and notice](../enhancements/mygo-v0.10.0/licenses/NOTICE.md). |
| [go-text/typesetting v0.3.5](https://github.com/go-text/typesetting/tree/v0.3.5) (Unlicense OR BSD-3-Clause) | Grapheme segmentation in the [prose comparison engine](../internal/uikernel/textdiffcore/compare.go), [path display](../ui/descriptions/path.go) and [Gallery text selections](../internal/gallery/inlineedit.go). |
| [sergi/go-diff v1.4.0](https://github.com/sergi/go-diff/tree/v1.4.0) (MIT) | Unicode token comparison in the [prose diff kernel](../internal/uikernel/textdiffcore/compare.go). Covered by upstream [MIT](https://github.com/sergi/go-diff/blob/v1.4.0/LICENSE) and [Diff Match Patch Apache-2.0](https://github.com/sergi/go-diff/blob/v1.4.0/APACHE-LICENSE-2.0) via go.mod. |

The module manifest and checksums also record the resolved indirect dependencies.

## Distributed fonts and SVGs

- **Geist and Noto Sans SC** (SIL OFL 1.1) ship with the Gallery as native
  TTFs and web WOFF2s. The [font asset record](interface-fonts/README.md)
  identifies versions, file formats and license texts.
- **Lucide 1.66.0** supplies the embedded interface SVGs and icon picker
  metadata. The ISC and applicable Feather MIT notices stay with the
  [SVGs](../ui/icons/LICENSE) and [picker metadata](../ui/iconpicker/LICENSE).
- **LobeHub** supplies provider and model brand SVGs. The
  [brand asset notice](../ui/icons/brands/LICENSE) records attribution and
  nominative trademark use.
