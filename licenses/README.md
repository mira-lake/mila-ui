# Third-party dependencies and distributed assets

## Direct Go dependencies

| Upstream | Use in this repository | License |
| --- | --- | --- |
| [MyGo v1.0.0-beta.17](https://github.com/egoist/mygo/tree/v1.0.0-beta.17) | [go.mod](../go.mod) pins the native UI and Gallery toolchain. `ReaderGoToLine` layout and localization adapt upstream go-to-line UI in [codechrome/line.go](../internal/uishared/codechrome/line.go) and [i18n/locales](../internal/uishared/i18n/locales). Pure-Go chart math and geometry in [chartcore/scale.go](../internal/uikernel/chartcore/scale.go), [trend_clip.go](../internal/uikernel/chartcore/trend_clip.go), [pie.go](../internal/uikernel/chartcore/pie.go) and the stacking reference in [projection_reference_test.go](../internal/uikernel/chartcore/projection_reference_test.go) adapt upstream `ui/chart` helpers from [MyGo v0.10.0](https://github.com/egoist/mygo/tree/v0.10.0). | [MIT license](mygo/LICENSE) |
| [go-text/typesetting v0.3.5](https://github.com/go-text/typesetting/tree/v0.3.5) | Grapheme segmentation in [text comparison](../internal/uikernel/textdiffcore/compare.go), [path display](../ui/descriptions/path.go) and [Gallery text selection](../internal/gallery/inlineedit.go). | [Unlicense OR BSD-3-Clause](https://github.com/go-text/typesetting/blob/v0.3.5/LICENSE) |
| [sergi/go-diff v1.4.0](https://github.com/sergi/go-diff/tree/v1.4.0) | Unicode token comparison in the [prose diff kernel](../internal/uikernel/textdiffcore/compare.go). | [MIT](https://github.com/sergi/go-diff/blob/v1.4.0/LICENSE), [Diff Match Patch Apache-2.0](https://github.com/sergi/go-diff/blob/v1.4.0/APACHE-LICENSE-2.0) |
| [golang.org/x/image v0.46.0](https://github.com/golang/image/tree/v0.46.0) | WebP image decoding in [dropzone/decode.go](../ui/dropzone/decode.go). | [BSD-3-Clause](https://github.com/golang/image/blob/v0.46.0/LICENSE) |

## Distributed fonts and SVGs

| Upstream | Material in this repository | License |
| --- | --- | --- |
| [Geist v1.9.2](https://github.com/vercel/geist-font/releases/tag/v1.9.2) and [Noto Sans SC](https://github.com/google/fonts/tree/a85815a42757630ce188fdad368c2dfc444d4773/ofl/notosanssc) | The Gallery distributes native TTFs and web WOFF2s. The [font manifest](../internal/galleryfont/manifest.json) identifies the files and checksums. | SIL OFL 1.1 for [Geist](interface-fonts/geist-OFL.txt) and [Noto](interface-fonts/noto-OFL.txt), with [versions and formats](interface-fonts/README.md) |
| Lucide 1.66.0 | The [embedded interface SVGs](../ui/icons/svg), [picker metadata](../ui/iconpicker/catalog.json), and pre-expanded bell Bezier path in [notificationcenter/bell.go](../ui/notificationcenter/bell.go) use Lucide glyphs, names and categories. | [ISC and applicable Feather MIT notices](../ui/icons/LICENSE), [metadata notice](../ui/iconpicker/LICENSE) |
| LobeHub Icons 1.107.0 | The [brand icon package](../ui/icons/brands/brands.go) embeds the [SVGs](../ui/icons/brands/svg) that identify model and provider names. The Qwen mark comes from 1.94.0. | [MIT](../ui/icons/brands/LICENSE), [trademark notice](../ui/icons/brands/README.md) |

## Interface colors

| Upstream | Use in this repository | License |
| --- | --- | --- |
| [Flexoki 2.0.0](https://github.com/kepano/flexoki/tree/2.0.0) by Steph Ango, [stephango.com/flexoki](https://stephango.com/flexoki) | The [Paper Ink preset](../ui/theme/presets.go) and several shared [ink and brand colors](../ui/theme/ink.go) use values from this palette. | [MIT](palettes/flexoki-LICENSE) |

## Code highlighting themes

The [`ui/codeblock` presets](../ui/codeblock/syntax_themes.go) adapt the following themes for syntax highlighting and interface elements. The [palette selector](../internal/uikernel/codeblockcore/palettes.go) chooses the light or dark variant.

| Upstream | Use in this repository | License |
| --- | --- | --- |
| [Visual Studio Code 1.151.1](https://github.com/microsoft/vscode/tree/1.151.1/extensions/theme-defaults) | [Classic light and dark, from Light+ and Dark+](../internal/uikernel/codeblockcore/palettes_data.go) | [MIT](code-themes/vscode-LICENSE) |
| [Catppuccin Palette v1.8.0](https://github.com/catppuccin/palette/tree/v1.8.0) | [Catppuccin Latte and Mocha](../internal/uikernel/codeblockcore/palettes_data.go) | [MIT](code-themes/catppuccin-LICENSE) |
| [GitHub VS Code Theme v6.5.0](https://github.com/primer/github-vscode-theme/tree/v6.5.0) | [GitHub Light Default and Dark Default](../internal/uikernel/codeblockcore/palettes_data.go) | [MIT](code-themes/github-vscode-theme-LICENSE) |
| [Tokyo Night v4.14.1](https://github.com/folke/tokyonight.nvim/tree/v4.14.1) | We extracted and adapted the Neovim [Day and Night colors](../internal/uikernel/codeblockcore/palettes_data.go) for syntax highlighting and interface elements, using the Storm background for the dark surface. | [Apache-2.0](code-themes/tokyo-night-LICENSE) |
| [Dracula Theme `f7dd2bb`](https://github.com/dracula/dracula-theme/tree/f7dd2bb6a8a35637a398e8a8a3a0bab5174aa18d) | [Dracula Alucard and Classic](../internal/uikernel/codeblockcore/palettes_data.go) | [MIT](code-themes/dracula-LICENSE) |
