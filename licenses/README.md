# Third-party dependencies and distributed assets

## Direct Go dependencies

| Upstream | Use in this repository | License |
| --- | --- | --- |
| [MyGo v1.0.0-beta.14](https://github.com/egoist/mygo/tree/v1.0.0-beta.14) | [go.mod](../go.mod) pins the native UI and Gallery toolchain. `ReaderGoToLine` layout and localization adapt upstream go-to-line UI in [codechrome/line.go](../internal/uishared/codechrome/line.go) and [i18n/locales](../internal/uishared/i18n/locales). Pure-Go chart math and geometry in [chartcore/scale.go](../internal/uikernel/chartcore/scale.go), [trend_clip.go](../internal/uikernel/chartcore/trend_clip.go) and [pie.go](../internal/uikernel/chartcore/pie.go) adapt upstream `ui/chart` helpers from [MyGo v0.10.0](https://github.com/egoist/mygo/tree/v0.10.0). | [MIT license](mygo/LICENSE) |
| [go-text/typesetting v0.3.5](https://github.com/go-text/typesetting/tree/v0.3.5) | Grapheme segmentation in [text comparison](../internal/uikernel/textdiffcore/compare.go), [path display](../ui/descriptions/path.go) and [Gallery text selection](../internal/gallery/inlineedit.go). | [Unlicense OR BSD-3-Clause](https://github.com/go-text/typesetting/blob/v0.3.5/LICENSE) |
| [sergi/go-diff v1.4.0](https://github.com/sergi/go-diff/tree/v1.4.0) | Unicode token comparison in the [prose diff kernel](../internal/uikernel/textdiffcore/compare.go). | [MIT](https://github.com/sergi/go-diff/blob/v1.4.0/LICENSE), [Diff Match Patch Apache-2.0](https://github.com/sergi/go-diff/blob/v1.4.0/APACHE-LICENSE-2.0) |
| [golang.org/x/image v0.46.0](https://github.com/golang/image/tree/v0.46.0) | WebP image decoding in [dropzone/decode.go](../ui/dropzone/decode.go). | [BSD-3-Clause](https://github.com/golang/image/blob/v0.46.0/LICENSE) |

## Distributed fonts and SVGs

| Upstream | Material in this repository | License |
| --- | --- | --- |
| [Geist v1.9.2](https://github.com/vercel/geist-font/releases/tag/v1.9.2) and [Noto Sans SC](https://github.com/google/fonts/tree/a85815a42757630ce188fdad368c2dfc444d4773/ofl/notosanssc) | The Gallery distributes native TTFs and web WOFF2s. The [font manifest](../internal/galleryfont/manifest.json) identifies the files and checksums. | SIL OFL 1.1 for [Geist](interface-fonts/geist-OFL.txt) and [Noto](interface-fonts/noto-OFL.txt), with [versions and formats](interface-fonts/README.md) |
| Lucide 1.66.0 | The [embedded interface SVGs](../ui/icons/svg), [picker metadata](../ui/iconpicker/catalog.json), and pre-expanded bell Bezier path in [notificationcenter/bell.go](../ui/notificationcenter/bell.go) use Lucide glyphs, names and categories. | [ISC and applicable Feather MIT notices](../ui/icons/LICENSE), [metadata notice](../ui/iconpicker/LICENSE) |
| LobeHub Icons 1.107.0 | The [brand icon package](../ui/icons/brands/brands.go) embeds the [SVGs](../ui/icons/brands/svg) that identify model and provider names. | [MIT and trademark notice](../ui/icons/brands/LICENSE) |
