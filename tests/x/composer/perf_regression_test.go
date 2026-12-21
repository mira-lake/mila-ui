package composer_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestCheckoutTypingPreservesCommitButtonIdentity(t *testing.T) {
	f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.state.EnqueueBlock("queued draft", nil, nil)
	})

	blocks := f.state.OrchestrationBlocks()
	if len(blocks) != 1 {
		t.Fatalf("expected 1 queued block, got %d", len(blocks))
	}
	if !f.state.CheckoutBlock(blocks[0].ID) {
		t.Fatal("CheckoutBlock failed")
	}
	tt.Frame()
	tt.Frame()

	const commitLabel = "Enter · Save"
	if _, ok := tt.AccessByRole(ui.RoleButton, commitLabel); !ok {
		t.Fatalf("missing checkout commit button %q", commitLabel)
	}

	accessNodeID := func(role ui.AccessRole, label string) uint64 {
		t.Helper()
		tree := tt.Access()
		if tree == nil {
			t.Fatal("missing accessibility tree")
		}
		for _, n := range tree.Nodes {
			if n.Role == role && n.Label == label {
				return n.ID
			}
		}
		t.Fatalf("missing access node role=%v label=%q", role, label)
		return 0
	}

	commitIDBefore := accessNodeID(ui.RoleButton, commitLabel)

	// 1. Focus the Checkout Commit button and trigger frame updates; focus and
	//    element identity must survive without remounting the button.
	if err := tt.Focus(commitLabel); err != nil {
		t.Fatalf("focus commit button: %v", err)
	}
	tt.Frame()
	if !tt.Focused(commitLabel) {
		t.Fatalf("expected %q to hold focus before refresh", commitLabel)
	}
	beforeRefresh := tt.Stats()
	f.state.Text = "queued draft edited"
	f.state.Refresh()
	tt.Frame()
	afterRefresh := tt.Stats()
	if !tt.Focused(commitLabel) {
		t.Fatalf("expected %q to keep focus across frame tick during checkout", commitLabel)
	}
	if gotID := accessNodeID(ui.RoleButton, commitLabel); gotID != commitIDBefore {
		t.Fatalf("checkout commit button remounted across refresh: id %d -> %d", commitIDBefore, gotID)
	}
	if afterRefresh.Made != beforeRefresh.Made {
		t.Fatalf("unexpected node rebuilds on checkout refresh: made %d -> %d", beforeRefresh.Made, afterRefresh.Made)
	}

	// 2. Focus the composer editor and type ordinary characters; typing must
	//    not destroy/remount the Checkout Commit button or unaffected subtrees.
	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus composer editor: %v", err)
	}
	tt.Frame()
	beforeType := tt.Stats()
	tt.Type(" more text")
	tt.Frame()
	afterType := tt.Stats()

	if gotID := accessNodeID(ui.RoleButton, commitLabel); gotID != commitIDBefore {
		t.Fatalf("checkout commit button remounted while typing: id %d -> %d", commitIDBefore, gotID)
	}
	if afterType.Made != beforeType.Made {
		t.Fatalf("typing during checkout rebuilt nodes: made %d -> %d", beforeType.Made, afterType.Made)
	}

	// 3. Clicking the preserved Checkout Commit button commits the edited draft.
	if err := tt.Click(commitLabel); err != nil {
		t.Fatalf("click commit button: %v", err)
	}
	tt.Frame()
	if f.state.HasActiveCheckout() {
		t.Fatal("expected clicking commit button to end checkout")
	}
	var next composer.TurnBlock
	var ok bool
	next, ok = f.state.NextDispatchableBlock()
	if !ok || !strings.Contains(next.Messages[0].Text, "more text") {
		t.Fatalf("expected committed draft to contain typed text, ok=%v block=%+v", ok, next)
	}
}

func TestCheckoutCommitRejectsSwitchedDraft(t *testing.T) {
	for _, route := range []string{"AB", "ABA"} {
		t.Run(route, func(t *testing.T) {
			f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
				f.state.EnqueueBlock("first", nil, nil)
				f.state.EnqueueBlock("second", nil, nil)
			})
			blocks := f.state.OrchestrationBlocks()
			checkout := func(i int) {
				t.Helper()
				if !f.state.CheckoutBlock(blocks[i].ID) {
					t.Fatalf("checkout %d failed", i)
				}
				tt.Frame()
			}
			checkout(0)
			pt, ok := tt.Find("Enter · Save")
			if !ok {
				t.Fatal("missing commit button")
			}
			tt.Press(pt.Center(), 0)
			checkout(1)
			if route == "ABA" {
				checkout(0)
			}
			// Keep focus loss from masking a stale checkout identity.
			if err := tt.Focus("Enter · Save"); err != nil {
				t.Fatal(err)
			}
			want := f.state.CheckedOutBlockID()
			tt.Release(pt.Center())
			if got := f.state.CheckedOutBlockID(); got != want {
				t.Fatalf("stale press changed checkout from %q to %q", want, got)
			}
			tt.ClickAt(pt.Center())
			if f.state.HasActiveCheckout() {
				t.Fatal("fresh click failed to commit")
			}
		})
	}
}
