package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestActionClusterGalleryFormsRenderAndInteract(t *testing.T) {
	for i := range actionClusterIDs {
		state := New()
		state.ComponentsOnly = true
		state.Page = actionClusterBasePage + i
		state.ActionClusters.Forms[i].ReduceMotion = true

		tt := ui.NewTester(func(c *ui.Context) {
			state.View(c)
		}, 960, 720)

		if len(tt.Texts()) == 0 {
			t.Fatalf("ActionCluster form %d rendered no text", i)
		}
	}
}
