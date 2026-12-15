package breadcrumb_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestBreadcrumbZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	items := ui.NewSignalFunc([]breadcrumb.Item{
		{ID: "home", Label: "Workspace", URL: "/workspace"},
		{ID: "services", Label: "Services", URL: "/workspace/services", Children: []breadcrumb.Item{
			{ID: "api", Label: "Gateway", URL: "/workspace/services/gateway"},
			{ID: "worker", Label: "Worker", URL: "/workspace/services/worker"},
		}},
		{ID: "gateway", Label: "Gateway", URL: "/workspace/services/gateway"},
	}, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				breadcrumb.Breadcrumb(items, breadcrumb.Options{
					Label:    prop.Str("Location"),
					MaxItems: 3,
				}).Key("breadcrumb-idle")
			})
		})
	}, testkit.WithSize(560, 220))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Grow the path beyond MaxItems so overflow ellipsis activates, then verify zero idle repaints.
	items.Set([]breadcrumb.Item{
		{ID: "home", Label: "Workspace", URL: "/workspace"},
		{ID: "services", Label: "Services", URL: "/workspace/services"},
		{ID: "gateway", Label: "Gateway", URL: "/workspace/services/gateway"},
		{ID: "routes", Label: "Routes", URL: "/workspace/services/gateway/routes"},
		{ID: "v1", Label: "v1", URL: "/workspace/services/gateway/routes/v1"},
	})
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
