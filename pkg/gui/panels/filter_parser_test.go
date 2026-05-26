package panels

import (
	"testing"
	"time"
)

func TestParseFilter(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		wantConditions int
		wantFreeText   string
	}{
		{
			name:           "empty string",
			input:          "",
			wantConditions: 0,
			wantFreeText:   "",
		},
		{
			name:           "simple free text",
			input:          "nginx",
			wantConditions: 0,
			wantFreeText:   "nginx",
		},
		{
			name:           "single condition",
			input:          "status:running",
			wantConditions: 1,
			wantFreeText:   "",
		},
		{
			name:           "multiple conditions",
			input:          "status:running project:myapp",
			wantConditions: 2,
			wantFreeText:   "",
		},
		{
			name:           "mixed conditions and free text",
			input:          "status:running nginx",
			wantConditions: 1,
			wantFreeText:   "nginx",
		},
		{
			name:           "equals operator",
			input:          "name=nginx",
			wantConditions: 1,
			wantFreeText:   "",
		},
		{
			name:           "contains operator",
			input:          "image~ubuntu",
			wantConditions: 1,
			wantFreeText:   "",
		},
		{
			name:           "greater than operator",
			input:          "port>8000",
			wantConditions: 1,
			wantFreeText:   "",
		},
		{
			name:           "less than operator",
			input:          "port<1000",
			wantConditions: 1,
			wantFreeText:   "",
		},
		{
			name:           "greater or equal operator",
			input:          "port>=8080",
			wantConditions: 1,
			wantFreeText:   "",
		},
		{
			name:           "less or equal operator",
			input:          "port<=9000",
			wantConditions: 1,
			wantFreeText:   "",
		},
		{
			name:           "quoted value with spaces",
			input:          `label:"com.example=test value"`,
			wantConditions: 1,
			wantFreeText:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseFilter(tt.input)
			if len(got.Conditions) != tt.wantConditions {
				t.Errorf("ParseFilter() conditions count = %v, want %v", len(got.Conditions), tt.wantConditions)
			}
			if got.FreeText != tt.wantFreeText {
				t.Errorf("ParseFilter() freeText = %v, want %v", got.FreeText, tt.wantFreeText)
			}
		})
	}
}

func TestParsedFilter_MatchField(t *testing.T) {
	tests := []struct {
		name      string
		filter    string
		fieldName string
		value     string
		want      bool
	}{
		{
			name:      "status match contains",
			filter:    "status:running",
			fieldName: "status",
			value:     "running",
			want:      true,
		},
		{
			name:      "status no match",
			filter:    "status:running",
			fieldName: "status",
			value:     "exited",
			want:      false,
		},
		{
			name:      "status partial match",
			filter:    "status:run",
			fieldName: "status",
			value:     "running",
			want:      true,
		},
		{
			name:      "case insensitive",
			filter:    "STATUS:RUNNING",
			fieldName: "status",
			value:     "running",
			want:      true,
		},
		{
			name:      "equals operator exact match",
			filter:    "name=nginx",
			fieldName: "name",
			value:     "nginx",
			want:      true,
		},
		{
			name:      "equals operator no match",
			filter:    "name=nginx",
			fieldName: "name",
			value:     "nginx-test",
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pf := ParseFilter(tt.filter)
			if got := pf.MatchField(tt.fieldName, tt.value); got != tt.want {
				t.Errorf("MatchField() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParsedFilter_MatchString(t *testing.T) {
	tests := []struct {
		name   string
		filter string
		value  string
		want   bool
	}{
		{
			name:   "no free text always matches",
			filter: "status:running",
			value:  "anything",
			want:   true,
		},
		{
			name:   "free text match",
			filter: "nginx",
			value:  "my-nginx-container",
			want:   true,
		},
		{
			name:   "free text no match",
			filter: "nginx",
			value:  "my-redis-container",
			want:   false,
		},
		{
			name:   "case insensitive match",
			filter: "NGINX",
			value:  "nginx",
			want:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pf := ParseFilter(tt.filter)
			if got := pf.MatchString(tt.value); got != tt.want {
				t.Errorf("MatchString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParsedFilter_MatchInt(t *testing.T) {
	tests := []struct {
		name      string
		filter    string
		fieldName string
		value     int
		want      bool
	}{
		{
			name:      "port equals",
			filter:    "port=8080",
			fieldName: "port",
			value:     8080,
			want:      true,
		},
		{
			name:      "port greater than",
			filter:    "port>8000",
			fieldName: "port",
			value:     8080,
			want:      true,
		},
		{
			name:      "port less than",
			filter:    "port<9000",
			fieldName: "port",
			value:     8080,
			want:      true,
		},
		{
			name:      "port greater or equal",
			filter:    "port>=8080",
			fieldName: "port",
			value:     8080,
			want:      true,
		},
		{
			name:      "port less or equal",
			filter:    "port<=8080",
			fieldName: "port",
			value:     8080,
			want:      true,
		},
		{
			name:      "port no match",
			filter:    "port>9000",
			fieldName: "port",
			value:     8080,
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pf := ParseFilter(tt.filter)
			if got := pf.MatchInt(tt.fieldName, tt.value); got != tt.want {
				t.Errorf("MatchInt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParsedFilter_MatchLabels(t *testing.T) {
	tests := []struct {
		name   string
		filter string
		labels map[string]string
		want   bool
	}{
		{
			name:   "label key match",
			filter: "label:com.example",
			labels: map[string]string{"com.example.app": "test"},
			want:   true,
		},
		{
			name:   "label key and value match",
			filter: "label:com.example=test",
			labels: map[string]string{"com.example.app": "test"},
			want:   true,
		},
		{
			name:   "label no match",
			filter: "label:other.label",
			labels: map[string]string{"com.example": "test"},
			want:   false,
		},
		{
			name:   "no label conditions",
			filter: "status:running",
			labels: map[string]string{},
			want:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pf := ParseFilter(tt.filter)
			if got := pf.MatchLabels(tt.labels); got != tt.want {
				t.Errorf("MatchLabels() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParsedFilter_MatchPorts(t *testing.T) {
	tests := []struct {
		name   string
		filter string
		ports  []int
		want   bool
	}{
		{
			name:   "port match",
			filter: "port:8080",
			ports:  []int{80, 8080, 443},
			want:   true,
		},
		{
			name:   "port no match",
			filter: "port:9000",
			ports:  []int{80, 443},
			want:   false,
		},
		{
			name:   "port greater than match",
			filter: "port>8000",
			ports:  []int{80, 8080},
			want:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pf := ParseFilter(tt.filter)
			if got := pf.MatchPorts(tt.ports); got != tt.want {
				t.Errorf("MatchPorts() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParsedFilter_MatchTime(t *testing.T) {
	now := time.Now()
	oneHourAgo := now.Add(-time.Hour)
	twoHoursAgo := now.Add(-2 * time.Hour)

	tests := []struct {
		name      string
		filter    string
		fieldName string
		value     time.Time
		want      bool
	}{
		{
			name:      "created within last hour",
			filter:    "created>1h",
			fieldName: "created",
			value:     oneHourAgo,
			want:      false,
		},
		{
			name:      "created older than 1 hour",
			filter:    "created<1h",
			fieldName: "created",
			value:     twoHoursAgo,
			want:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pf := ParseFilter(tt.filter)
			if got := pf.MatchTime(tt.fieldName, tt.value); got != tt.want {
				t.Errorf("MatchTime() = %v, want %v", got, tt.want)
			}
		})
	}
}
