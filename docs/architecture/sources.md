# Dependencies and assets

The [module manifest](../../go.mod) pins MyGo, the text segmentation library, and the diff library. Component packages use MyGo to build native elements. The [prose comparison kernel](../../internal/uikernel/textdiffcore/compare.go) segments text and computes differences.

The Gallery loads its own fonts, while component packages use the font family supplied by the application. [Interface icons](../../ui/icons) are embedded assets.
