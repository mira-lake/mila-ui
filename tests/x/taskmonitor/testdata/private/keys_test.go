package taskmonitor

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestTaskRowKeysKeepDisplayOccurrences(t *testing.T) {
	id := strings.Repeat("private\x00\n", 64)
	tasks := []Task{{ID: id, Status: TaskCompleted}, {ID: id, Status: TaskRunning}, {}, {}}
	valid := regexp.MustCompile(`^task-row-h-[0-9a-f]{16}$`)
	seen := make(map[string]bool)
	visitTaskRows(tasks, func(index int, k taskRowKey, target taskActionTarget) {
		task := tasks[index]
		if task.Status == TaskRunning && task.ID == id {
			if k != (taskRowKey{id: id}) || target.key != (taskRowKey{id: id, occurrence: 1}) {
				t.Error("running task should be first on display and second in the source")
			}
		}
		got := fmt.Sprint(k)
		if !valid.MatchString(got) || seen[got] || got != fmt.Sprint(k) {
			t.Errorf("invalid, repeated or unstable task key %q", got)
		}
		seen[got] = true
	})
	if len(seen) != len(tasks) {
		t.Fatal("missing task row keys")
	}
}
