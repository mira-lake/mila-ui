package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func renderThreadInfoStorage(c *ui.Context, d *threadInfoModel) {
	t := func(key string) string { return threadInfoText(c.Locale(), key) }
	d.section(c, "storage", t("Storage"), threadInfoStorageCount(d.Storage.Nodes), func() {
		glyph, label := icons.Search(), t("Search")
		if d.Search {
			glyph, label = icons.X(), t("CloseSearch")
		}
		button.IconButton(c, label, glyph, button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).Size(24, 24).OnClick(func() {
			d.Search = !d.Search
			if !d.Search {
				d.Storage.Query = ""
			}
		})
	}, func() {
		filetree.FileTree(c, &d.Storage, filetree.FileTreeOptions{Label: t("StoredFiles"), Height: 218, Compact: true, Search: d.Search, HideGuides: false, MonochromeIcons: true}).BorderWidth(0).Radius(0)
	})
}
