//go:build !mila_enhanced

package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type integratedReader struct{}

func (d *WorkbenchScenesDemo) integratedHistory(c *ui.Context, original *workbenchSession) {
	mila.MessageHistoryPane(c, original.History.State, func() { mila.MessageFlow(c, original.History.Flow.Flows[0], d.Reading) })
}
func (*messageHistoryDemo) closeReader() {}
