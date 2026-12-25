package main

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// hints says what to do about a wrong or missing field of the JSON.
var hints = map[string]string{
	"id":       `use the tag json:"id,string"`,
	"title":    `use the tag json:"title"`,
	"priority": `use the tag json:"priority" and give Priority a MarshalText method with a value receiver`,
	"estimate": `use the tag json:"estimate" without omitempty or omitzero, so that 0 is written`,
	"due":      `use the tag json:"due,omitzero"; omitempty never drops a time.Time`,
	"note":     `use the tag json:"note,omitempty" or json:"note,omitzero"`,
	"tags":     `use the tag json:"tags" and set nil Tags to []string{} in Encode`,
	"token":    `use the tag json:"-"`,
}

func hint(field string) string {
	if h, ok := hints[strings.ToLower(field)]; ok {
		return "Hint: " + h + "."
	}

	return "The names are in the comments of Task."
}

func TestEncode(t *testing.T) {
	due := time.Date(2026, time.July, 1, 9, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		task Task
		want map[string]string // field name to its JSON
	}{
		{
			name: "every field set",
			task: Task{
				ID: 9007199254740993, Title: "Water the plants", Priority: High, Estimate: 10,
				Due: due, Note: "not the cactus", Tags: []string{"home"}, Token: "s3cret",
			},
			want: map[string]string{
				"id": `"9007199254740993"`, "title": `"Water the plants"`, "priority": `"high"`, "estimate": `10`,
				"due": `"2026-07-01T09:00:00Z"`, "note": `"not the cactus"`, "tags": `["home"]`,
			},
		},
		{
			name: "only ID and title set",
			task: Task{ID: 1, Title: "Read"},
			want: map[string]string{
				"id": `"1"`, "title": `"Read"`, "priority": `"normal"`, "estimate": `0`, "tags": `[]`,
			},
		},
		{
			name: "low priority and empty tags",
			task: Task{ID: 2, Title: "Rest", Priority: Low, Tags: []string{}},
			want: map[string]string{
				"id": `"2"`, "title": `"Rest"`, "priority": `"low"`, "estimate": `0`, "tags": `[]`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := Encode(tt.task)
			if err != nil {
				t.Fatalf("Encode returned the error %q; want none", err)
			}

			var got map[string]json.RawMessage
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("Encode returned %s, which is not a JSON object: %v", data, err)
			}

			for _, field := range slices.Sorted(maps.Keys(tt.want)) {
				switch value, ok := got[field]; {
				case !ok:
					t.Errorf("the JSON has no field %q. %s", field, hint(field))
				case string(value) != tt.want[field]:
					t.Errorf("field %q is %s; want %s. %s", field, value, tt.want[field], hint(field))
				}
			}

			for _, field := range slices.Sorted(maps.Keys(got)) {
				// "Title" instead of "title" is reported above.
				if _, ok := tt.want[strings.ToLower(field)]; !ok {
					t.Errorf("the JSON has a field %q with the value %s; want no such field. %s", field, got[field], hint(field))
				}
			}

			if t.Failed() {
				t.Logf("Encode returned %s", data)
			}
		})
	}
}

// TestDecode checks that the JSON of a task decodes to the same task.
func TestDecode(t *testing.T) {
	for _, priority := range []Priority{Normal, Low, High} {
		want := Task{ID: 7, Title: "Read", Priority: priority, Estimate: 5, Tags: []string{"home"}}

		data, err := Encode(want)
		if err != nil {
			t.Fatalf("Encode returned the error %q; want none", err)
		}

		var got Task
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatalf("decoding %s: %v. Does Priority have an UnmarshalText method with a pointer receiver?", data, err)
		}

		if !reflect.DeepEqual(got, want) {
			t.Errorf("decoding %s gives %+v; want %+v", data, got, want)
		}
	}
}

func TestNewTask(t *testing.T) {
	tests := []struct {
		name    string
		request string
		want    Task
	}{
		{
			name:    "all fields",
			request: `{"title": "Read", "estimate": 5, "priority": "high"}`,
			want:    Task{ID: 3, Title: "Read", Estimate: 5, Priority: High},
		},
		{
			name:    "no priority",
			request: `{"title": "Read", "estimate": 5}`,
			want:    Task{ID: 3, Title: "Read", Estimate: 5, Priority: Normal},
		},
		{
			name:    "estimate is 0",
			request: `{"title": "Read", "estimate": 0, "priority": "low"}`,
			want:    Task{ID: 3, Title: "Read", Estimate: 0, Priority: Low},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewTask(3, []byte(tt.request))
			if err != nil {
				t.Fatalf("NewTask(3, %s) returned the error %q; want none", tt.request, err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NewTask(3, %s) = %+v; want %+v", tt.request, got, tt.want)
			}
		})
	}
}

func TestNewTaskErrors(t *testing.T) {
	tests := []struct {
		name    string
		request string
		mention string // what the error must name
		hint    string
	}{
		{
			name:    "no estimate",
			request: `{"title": "Read"}`,
			mention: "estimate",
			hint:    "Decode estimate into a *int and check it for nil.",
		},
		{
			name:    "estimate is null",
			request: `{"title": "Read", "estimate": null}`,
			mention: "estimate",
			hint:    "Decode estimate into a *int and check it for nil.",
		},
		{
			name:    "unknown priority",
			request: `{"title": "Read", "estimate": 5, "priority": "urgent"}`,
			mention: "urgent",
			hint:    "UnmarshalText must return an error with the name it does not know.",
		},
		{
			name:    "not JSON",
			request: `{"title": `,
			hint:    "Return the error from json.Unmarshal.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewTask(3, []byte(tt.request))

			switch {
			case err == nil:
				t.Errorf("NewTask(3, %s) = %+v with a nil error; want an error. %s", tt.request, got, tt.hint)
			case !strings.Contains(err.Error(), tt.mention):
				t.Errorf("NewTask(3, %s) returned the error %q; want one that contains %q. %s", tt.request, err, tt.mention, tt.hint)
			}
		})
	}
}
