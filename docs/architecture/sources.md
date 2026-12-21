# Dependencies and assets

The [module manifest](../../go.mod) pins MyGo, the text segmentation library, the diff library, and `golang.org/x/image`. Component packages use MyGo to build native elements, the [prose comparison kernel](../../internal/uikernel/textdiffcore/compare.go) segments text and computes differences, and [dropzone/decode.go](../../ui/dropzone/decode.go) decodes WebP images via `golang.org/x/image`.

The Gallery loads its own fonts, while component packages use the font family supplied by the application. [Interface icons](../../ui/icons) are embedded assets.
