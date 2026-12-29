package composer_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/x/composer"
)

func TestConfigurationBeforeMount(t *testing.T) {
	t.Run("action", func(t *testing.T) {
		if action := composer.KeepVerbatimAction("edit"); action.Label == "" || action.Description == "" {
			t.Fatal("missing action text")
		}
	})
	t.Run("rows", func(t *testing.T) {
		if rows := composer.DraftBoxShortcutRows(composer.DraftBoxOptions{}); len(rows) != 1 || rows[0].Action == "" {
			t.Fatal("missing shortcut text")
		}
	})
}
