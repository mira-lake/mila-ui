package filtercore

import "strings"

// Issue describes a localized condition validation failure with its canonical
// English fallback text and fixed i18n catalog key.
type Issue struct {
	English   string
	LocaleKey string
}

// Keep existing catalog keys fixed when editing the English validation text.
var (
	// IssueConditionID reports a missing or duplicated condition ID.
	IssueConditionID = &Issue{"Condition ID is missing or duplicated", "filterConditionIDIsMissingOrDuplicated"}
	// IssueDuplicateField reports more than one condition targeting the same field.
	IssueDuplicateField = &Issue{"Multiple conditions for one field", "filterMultipleConditionsForOneField"}
	// IssueUnavailableField reports a condition referencing an unknown field ID.
	IssueUnavailableField = &Issue{"Field unavailable", "filterFieldUnavailable"}
	// IssueUnavailableOperator reports a condition referencing an unknown operator ID.
	IssueUnavailableOperator = &Issue{"Choose an available operator", "filterChooseAnAvailableOperator"}
	// IssueUnaryValue reports a unary operator carrying a non-empty value.
	IssueUnaryValue = &Issue{"This operator takes no value", "filterThisOperatorTakesNoValue"}
	// IssueMissingText reports a blank text predicate or unexpected choice values.
	IssueMissingText = &Issue{"Enter a value", "filterEnterAValue"}
	// IssueInvalidDate reports a malformed or non-ISO civil date value.
	IssueInvalidDate = &Issue{"Use YYYY-MM-DD", "filterUseDateFormat"}
	// IssueMissingChoice reports a choice/multi predicate missing required option IDs.
	IssueMissingChoice = &Issue{"Choose a value", "filterChooseAValue"}
	// IssueUnavailableValue reports a choice ID that is absent, disabled, or repeated.
	IssueUnavailableValue = &Issue{"Value unavailable", "filterValueUnavailable"}
	// IssueUnsupportedKind reports an unknown field Kind value.
	IssueUnsupportedKind = &Issue{"Value editor unavailable", "filterValueEditorUnavailable"}
)

const linearScanThreshold = 8

// ValidateConditions inspects every condition in order and invokes report for
// each invalid index. Precedence matches the public filter contract: duplicate
// field overrides missing/duplicate ID, which overrides predicate issues.
func ValidateConditions(fields FieldCatalog, conditions ConditionCatalog, scratch *Scratch, report func(int, *Issue)) {
	if conditions == nil || report == nil {
		return
	}
	n := conditions.ConditionCount()
	if n == 0 {
		return
	}
	var fieldMap map[string]int
	if n > 1 {
		var release func()
		fieldMap, release = buildFieldIndex(fields, scratch)
		defer release()
	}
	validateConditionsWithFields(fields, conditions, fieldMap, scratch, report)
}

func validateConditionsWithFields(fields FieldCatalog, conditions ConditionCatalog, fieldMap map[string]int, scratch *Scratch, report func(int, *Issue)) {
	n := conditions.ConditionCount()
	if n <= linearScanThreshold {
		for i := range n {
			v := conditions.ConditionAt(i)
			issue := predicateIssueWithFields(fields, v, fieldMap, scratch)
			dupID := v.ID == ""
			dupField := false
			for j := range i {
				prev := conditions.ConditionAt(j)
				if !dupID && prev.ID == v.ID {
					dupID = true
				}
				if !dupField && prev.Field == v.Field {
					dupField = true
				}
				if dupID && dupField {
					break
				}
			}
			if dupID {
				issue = IssueConditionID
			}
			if dupField {
				issue = IssueDuplicateField
			}
			if issue != nil {
				report(i, issue)
			}
		}
		return
	}

	var seen, seenFields map[string]bool
	if scratch != nil {
		seen = scratch.takeBoolMap(&scratch.seenIDs, n)
		seenFields = scratch.takeBoolMap(&scratch.seenFields, n)
		defer func() {
			scratch.releaseBoolMap(&scratch.seenIDs, seen)
			scratch.releaseBoolMap(&scratch.seenFields, seenFields)
		}()
	} else {
		seen = make(map[string]bool, n)
		seenFields = make(map[string]bool, n)
	}
	for i := range n {
		v := conditions.ConditionAt(i)
		issue := predicateIssueWithFields(fields, v, fieldMap, scratch)
		if v.ID == "" || seen[v.ID] {
			issue = IssueConditionID
		}
		seen[v.ID] = true
		if seenFields[v.Field] {
			issue = IssueDuplicateField
		}
		seenFields[v.Field] = true
		if issue != nil {
			report(i, issue)
		}
	}
}

func predicateIssueWithFields(fields FieldCatalog, v Condition, fieldMap map[string]int, scratch *Scratch) *Issue {
	fieldIndex := lookupFieldIndex(fields, v.Field, fieldMap)
	if fieldIndex < 0 {
		return IssueUnavailableField
	}
	return predicateIssueForField(fields, fieldIndex, v, scratch)
}

func predicateIssueForField(fields FieldCatalog, fieldIndex int, v Condition, scratch *Scratch) *Issue {
	if fields == nil || fieldIndex < 0 || fieldIndex >= fields.FieldCount() {
		return IssueUnavailableField
	}
	f := fields.FieldAt(fieldIndex)
	op, ok := findOperator(fields, fieldIndex, v.Operator)
	if !ok {
		return IssueUnavailableOperator
	}
	if op.Unary {
		if v.Text != "" || len(v.Values) > 0 {
			return IssueUnaryValue
		}
		return nil
	}
	switch f.Kind {
	case KindText:
		if strings.TrimSpace(v.Text) == "" || len(v.Values) > 0 {
			return IssueMissingText
		}
	case KindDate:
		if !isISODate(v.Text) || len(v.Values) > 0 {
			return IssueInvalidDate
		}
	case KindChoice, KindMultiple:
		if v.Text != "" || len(v.Values) == 0 || (f.Kind == KindChoice && len(v.Values) != 1) {
			return IssueMissingChoice
		}
		optCount := fields.OptionCount(fieldIndex)
		var avail map[string]bool
		if len(v.Values) > 1 && optCount > linearScanThreshold {
			if scratch != nil {
				avail = scratch.takeBoolMap(&scratch.availOptions, optCount)
				defer scratch.releaseBoolMap(&scratch.availOptions, avail)
			} else {
				avail = make(map[string]bool, optCount)
			}
			for oi := range optCount {
				o := fields.OptionAt(fieldIndex, oi)
				if !o.Disabled {
					avail[o.ID] = true
				}
			}
		}
		optionAvailable := func(id string) bool {
			if avail != nil {
				return avail[id]
			}
			for oi := range optCount {
				o := fields.OptionAt(fieldIndex, oi)
				if o.ID == id && !o.Disabled {
					return true
				}
			}
			return false
		}
		if len(v.Values) <= linearScanThreshold {
			for i, id := range v.Values {
				if !optionAvailable(id) {
					return IssueUnavailableValue
				}
				for j := range i {
					if v.Values[j] == id {
						return IssueUnavailableValue
					}
				}
			}
			return nil
		}
		var seen map[string]bool
		if scratch != nil {
			seen = scratch.takeBoolMap(&scratch.seenValues, len(v.Values))
			defer scratch.releaseBoolMap(&scratch.seenValues, seen)
		} else {
			seen = make(map[string]bool, len(v.Values))
		}
		for _, id := range v.Values {
			if !optionAvailable(id) || seen[id] {
				return IssueUnavailableValue
			}
			seen[id] = true
		}
	default:
		return IssueUnsupportedKind
	}
	return nil
}

// isISODate reports whether s is a valid proleptic Gregorian YYYY-MM-DD date.
func isISODate(s string) bool {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return false
	}
	for _, idx := range [8]int{0, 1, 2, 3, 5, 6, 8, 9} {
		if s[idx] < '0' || s[idx] > '9' {
			return false
		}
	}
	year := int(s[0]-'0')*1000 + int(s[1]-'0')*100 + int(s[2]-'0')*10 + int(s[3]-'0')
	month := int(s[5]-'0')*10 + int(s[6]-'0')
	day := int(s[8]-'0')*10 + int(s[9]-'0')
	if month < 1 || month > 12 || day < 1 {
		return false
	}
	var maxDay int
	switch month {
	case 2:
		if (year%4 == 0 && year%100 != 0) || year%400 == 0 {
			maxDay = 29
		} else {
			maxDay = 28
		}
	case 4, 6, 9, 11:
		maxDay = 30
	default:
		maxDay = 31
	}
	return day <= maxDay
}
