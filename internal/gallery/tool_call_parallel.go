package gallery

import (
	_ "embed"
	"time"
)

//go:embed recordings/parallel-commands.json
var parallelCommandsJSON []byte

var parallelCommands = readSession(parallelCommandsJSON)

func (entry sessionEntry) runningCommand() sessionEntry {
	entry.Item.Status = "inProgress"
	entry.Completed, entry.Item.Duration, entry.Item.Exit, entry.Item.Output = nil, nil, nil, nil
	return entry
}

// Replay the observed starts and completions on the same clock. Only the
// gallery playback speed changes. Elapsed results keep their original units.
func parallelCommandStage(elapsed time.Duration) (shown []sessionEntry, next time.Duration) {
	const speed = 8
	for _, entry := range parallelCommands {
		start := time.Duration(*entry.Started-*parallelCommands[0].Started) * time.Millisecond / speed
		end := time.Duration(*entry.Completed-*parallelCommands[0].Started) * time.Millisecond / speed
		boundary := end
		if elapsed < start {
			boundary = start
		} else {
			if elapsed < end {
				entry = entry.runningCommand()
			}
			shown = append(shown, entry)
		}
		if wait := boundary - elapsed; wait > 0 && (next == 0 || wait < next) {
			next = wait
		}
	}
	return shown, next
}
