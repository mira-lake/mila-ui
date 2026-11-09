package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type compressionDemo struct {
	Cards   []*mila.CompressionState
	Reduced bool
}

func newCompression() *compressionDemo {
	d := &compressionDemo{}
	for i := 0; i <= 6; i++ {
		d.Cards = append(d.Cards, &mila.CompressionState{Ref: mila.CompressionRef{Session: "s", Round: "same-round", Operation: fmt.Sprint(i), Window: "w", Source: "native", Version: "1"}, Snapshot: mila.CompressionSnapshot{Phase: mila.CompressionPhase(i), Acknowledged: i == 2, Detail: "合成原位压缩 · ACK 不代表完成"}})
	}
	d.Cards[4].Snapshot.Before = "128000 token"
	d.Cards[4].Snapshot.After = "24000 token"
	d.Cards[4].Snapshot.Elapsed = "2.4 秒"
	return d
}
func (d *compressionDemo) View(c *ui.Context) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(mila.SpaceControl).Children(func() {
		ui.Text(c, "每次独立原位压缩").FontSize(mila.FontTitle).FontWeight(600)
		ui.Checkbox(c, &d.Reduced, "减少动画")
		for _, card := range d.Cards {
			c.Key(card.Ref)
			mila.CompressionCard(c, card, d.Reduced)
		}
	})
}
