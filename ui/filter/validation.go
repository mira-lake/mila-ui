package filter

import (
	"strings"
	"time"
)

// Problem describes an incomplete or unavailable predicate and its position.
// Message contains the English validation text.
type Problem struct {
	Index   int
	Message string
}

// Validate reports every invalid condition. An empty result indicates a valid
// AND set. Callers must reject the whole set if problems exist.
func Validate(fields []Field, conditions []Condition) []Problem {
	var out []Problem
	validateConditions(fields, conditions, func(index int, issue *conditionIssue) {
		out = append(out, Problem{Index: index, Message: issue.english})
	})
	return out
}

type conditionIssue struct {
	english   string
	localeKey string
}

// Keep existing catalog keys fixed when editing the English validation text.
var (
	issueConditionID         = &conditionIssue{"Condition ID is missing or duplicated", "filterCondition ID is missing or duplicated"}
	issueDuplicateField      = &conditionIssue{"Multiple conditions for one field", "filterMultiple conditions for one field"}
	issueUnavailableField    = &conditionIssue{"Field unavailable", "filterField unavailable"}
	issueUnavailableOperator = &conditionIssue{"Choose an available operator", "filterChoose an available operator"}
	issueUnaryValue          = &conditionIssue{"This operator takes no value", "filterThis operator takes no value"}
	issueMissingText         = &conditionIssue{"Enter a value", "filterEnter a value"}
	issueInvalidDate         = &conditionIssue{"Use YYYY-MM-DD", "filterUse YYYY-MM-DD"}
	issueMissingChoice       = &conditionIssue{"Choose a value", "filterChoose a value"}
	issueUnavailableValue    = &conditionIssue{"Value unavailable", "filterValue unavailable"}
	issueUnsupportedKind     = &conditionIssue{"Value editor unavailable", "filterValue editor unavailable"}
)

func validateConditions(fields []Field, conditions []Condition, report func(int, *conditionIssue)) {
	seen := map[string]bool{}
	seenFields := map[string]bool{}
	for i, v := range conditions {
		issue := predicateIssue(fields, v)
		if v.ID == "" || seen[v.ID] {
			issue = issueConditionID
		}
		seen[v.ID] = true
		if seenFields[v.Field] {
			issue = issueDuplicateField
		}
		seenFields[v.Field] = true
		if issue != nil {
			report(i, issue)
		}
	}
}

func predicateIssue(fields []Field, v Condition) *conditionIssue {
	f, ok := findField(fields, v.Field)
	if !ok {
		return issueUnavailableField
	}
	op, ok := findOperator(f, v.Operator)
	if !ok {
		return issueUnavailableOperator
	}
	if op.Unary {
		if v.Text != "" || len(v.Values) > 0 {
			return issueUnaryValue
		}
		return nil
	}
	switch f.Kind {
	case Text:
		if strings.TrimSpace(v.Text) == "" || len(v.Values) > 0 {
			return issueMissingText
		}
	case Date:
		if _, err := time.Parse("2006-01-02", v.Text); err != nil || len(v.Values) > 0 {
			return issueInvalidDate
		}
	case Choice, Multiple:
		if v.Text != "" || len(v.Values) == 0 || (f.Kind == Choice && len(v.Values) != 1) {
			return issueMissingChoice
		}
		seen := map[string]bool{}
		for _, id := range v.Values {
			found := false
			for _, o := range f.Options {
				if o.ID == id && !o.Disabled {
					found = true
				}
			}
			if !found || seen[id] {
				return issueUnavailableValue
			}
			seen[id] = true
		}
	default:
		return issueUnsupportedKind
	}
	return nil
}
