package panels

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

type FilterOperator string

const (
	OpEquals    FilterOperator = "="
	OpContains  FilterOperator = "~"
	OpGreater   FilterOperator = ">"
	OpLess      FilterOperator = "<"
	OpGreaterEq FilterOperator = ">="
	OpLessEq    FilterOperator = "<="
)

type FilterCondition struct {
	Key      string
	Operator FilterOperator
	Value    string
}

type ParsedFilter struct {
	Conditions []FilterCondition
	FreeText   string
}

func ParseFilter(input string) ParsedFilter {
	var conditions []FilterCondition
	var freeTextParts []string

	conditionPattern := regexp.MustCompile(`^(\w+)(>=|<=|>|<|=|~|:)(.*)$`)

	tokens := tokenizeFilter(input)

	for _, token := range tokens {
		if matches := conditionPattern.FindStringSubmatch(token); matches != nil {
			key := strings.ToLower(matches[1])
			op := FilterOperator(matches[2])
			value := matches[3]
			if value != "" {
				conditions = append(conditions, FilterCondition{
					Key:      key,
					Operator: op,
					Value:    value,
				})
				continue
			}
		}
		if token != "" {
			freeTextParts = append(freeTextParts, token)
		}
	}

	return ParsedFilter{
		Conditions: conditions,
		FreeText:   strings.Join(freeTextParts, " "),
	}
}

func tokenizeFilter(input string) []string {
	var tokens []string
	var current strings.Builder
	inQuotes := false

	for i := 0; i < len(input); i++ {
		ch := input[i]
		switch ch {
		case '"':
			inQuotes = !inQuotes
		case ' ':
			if inQuotes {
				current.WriteByte(ch)
			} else {
				if current.Len() > 0 {
					tokens = append(tokens, current.String())
					current.Reset()
				}
			}
		default:
			current.WriteByte(ch)
		}
	}
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}

	return tokens
}

func (pf ParsedFilter) HasCondition(fieldName string) bool {
	for _, cond := range pf.Conditions {
		if strings.EqualFold(cond.Key, fieldName) {
			return true
		}
	}
	return false
}

// GetConditionKeys returns all unique condition keys (field names) in the filter
func (pf ParsedFilter) GetConditionKeys() []string {
	seen := make(map[string]bool)
	var keys []string
	for _, cond := range pf.Conditions {
		key := strings.ToLower(cond.Key)
		if !seen[key] {
			seen[key] = true
			keys = append(keys, key)
		}
	}
	return keys
}

// ValidateFields checks if all condition fields are in the supported fields list.
// Returns a list of unsupported field names.
func (pf ParsedFilter) ValidateFields(supportedFields []string) []string {
	if len(supportedFields) == 0 {
		return nil
	}

	supported := make(map[string]bool)
	for _, f := range supportedFields {
		supported[strings.ToLower(f)] = true
	}

	var unsupported []string
	for _, key := range pf.GetConditionKeys() {
		if !supported[key] {
			unsupported = append(unsupported, key)
		}
	}
	return unsupported
}

func (pf ParsedFilter) MatchString(value string) bool {
	if pf.FreeText == "" {
		return true
	}
	return strings.Contains(strings.ToLower(value), strings.ToLower(pf.FreeText))
}

func (pf ParsedFilter) MatchField(fieldName string, value string) bool {
	for _, cond := range pf.Conditions {
		if !strings.EqualFold(cond.Key, fieldName) {
			continue
		}
		if !matchCondition(cond, value) {
			return false
		}
	}
	return true
}

func (pf ParsedFilter) MatchInt(fieldName string, value int) bool {
	for _, cond := range pf.Conditions {
		if !strings.EqualFold(cond.Key, fieldName) {
			continue
		}
		condValue, err := strconv.Atoi(cond.Value)
		if err != nil {
			continue
		}
		if !compareInt(cond.Operator, value, condValue) {
			return false
		}
	}
	return true
}

func (pf ParsedFilter) MatchTime(fieldName string, value time.Time) bool {
	for _, cond := range pf.Conditions {
		if !strings.EqualFold(cond.Key, fieldName) {
			continue
		}
		condTime, ok := parseTimeValue(cond.Value)
		if !ok {
			continue
		}
		if !compareTime(cond.Operator, value, condTime) {
			return false
		}
	}
	return true
}

func (pf ParsedFilter) MatchLabels(labels map[string]string) bool {
	for _, cond := range pf.Conditions {
		if !strings.EqualFold(cond.Key, "label") {
			continue
		}
		parts := strings.SplitN(cond.Value, "=", 2)
		labelKey := parts[0]
		var labelValue string
		if len(parts) > 1 {
			labelValue = parts[1]
		}
		found := false
		for k, v := range labels {
			if strings.Contains(strings.ToLower(k), strings.ToLower(labelKey)) {
				if labelValue == "" || strings.Contains(strings.ToLower(v), strings.ToLower(labelValue)) {
					found = true
					break
				}
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func (pf ParsedFilter) MatchPorts(ports []int) bool {
	for _, cond := range pf.Conditions {
		if !strings.EqualFold(cond.Key, "port") {
			continue
		}
		condValue, err := strconv.Atoi(cond.Value)
		if err != nil {
			continue
		}
		found := false
		for _, port := range ports {
			if compareInt(cond.Operator, port, condValue) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func matchCondition(cond FilterCondition, value string) bool {
	switch cond.Operator {
	case OpEquals:
		return strings.EqualFold(value, cond.Value)
	case OpContains, ":":
		return strings.Contains(strings.ToLower(value), strings.ToLower(cond.Value))
	default:
		return strings.Contains(strings.ToLower(value), strings.ToLower(cond.Value))
	}
}

func compareInt(op FilterOperator, a, b int) bool {
	switch op {
	case OpEquals, ":":
		return a == b
	case OpGreater:
		return a > b
	case OpLess:
		return a < b
	case OpGreaterEq:
		return a >= b
	case OpLessEq:
		return a <= b
	default:
		return a == b
	}
}

func compareTime(op FilterOperator, a, b time.Time) bool {
	switch op {
	case OpEquals, ":":
		return a.Equal(b)
	case OpGreater:
		return a.After(b)
	case OpLess:
		return a.Before(b)
	case OpGreaterEq:
		return !a.Before(b)
	case OpLessEq:
		return !a.After(b)
	default:
		return a.Equal(b)
	}
}

func parseTimeValue(value string) (time.Time, bool) {
	if duration, err := time.ParseDuration(value); err == nil {
		return time.Now().Add(-duration), true
	}
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t, true
	}
	if t, err := time.Parse("2006-01-02", value); err == nil {
		return t, true
	}
	return time.Time{}, false
}
