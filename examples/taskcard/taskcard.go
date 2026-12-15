// Package taskcardexamples contains canonical, compilable Mila UI task card usage examples.
package taskcardexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taskcard"
)

// TaskCard01 demonstrates a sent delegated task card in the originating conversation.
//
//mila:example TaskCard-01
func TaskCard01(
	reading *taskcard.State,
	attempt taskcard.Attempt,
	snapshot *ui.Signal[taskcard.Observation],
	adoptIntent func(taskcard.Intent),
) {
	// Keep the original dispatch, a signal for the latest observation,
	// and each conversation's reading state.
	taskcard.Card(reading, taskcard.Options{
		Attempt:     attempt,
		Observation: snapshot.Get,
		Side:        taskcard.Sent,
		ToolName:    prop.Str("Dispatch task"),
		Actions: taskcard.Actions{
			Session:  prop.Str("Open conversation"),
			Details:  prop.Str("Dispatch details"),
			OnIntent: adoptIntent,
		},
	})
}

// TaskCard02 demonstrates a received delegated task card in the target conversation.
//
//mila:example TaskCard-02
func TaskCard02(
	reading *taskcard.State,
	attempt taskcard.Attempt,
	snapshot *ui.Signal[taskcard.Observation],
	adoptIntent func(taskcard.Intent),
) {
	// Keep the original dispatch, a signal for the latest observation,
	// and each conversation's reading state.
	taskcard.Card(reading, taskcard.Options{
		Attempt:     attempt,
		Observation: snapshot.Get,
		Side:        taskcard.Received,
		Actions: taskcard.Actions{
			Session:  prop.Str("Open conversation"),
			Details:  prop.Str("Dispatch details"),
			OnIntent: adoptIntent,
		},
	})
}
