package main

import (
	"encoding/json"
	"fmt"
	"time"
)

// Priority says how urgent a task is. In JSON it is one of priorityNames.
type Priority int

const (
	Normal Priority = iota // the zero value: used when a request names none
	Low
	High
)

// priorityNames holds the JSON form of each Priority. The constant in front of
// each name is its index in the slice.
var priorityNames = []string{Normal: "normal", Low: "low", High: "high"}

// TODO: write MarshalText and UnmarshalText for Priority.

// Task is one entry of a to-do list.
type Task struct {
	// TODO: add json tags.
	ID       int64     // "id", as a JSON string: IDs can be above 2^53
	Title    string    // "title"
	Priority Priority  // "priority"
	Estimate int       // "estimate", in minutes; written even when it is 0
	Due      time.Time // "due"; left out when not set
	Note     string    // "note"; left out when empty
	Tags     []string  // "tags"; always an array, never null
	Token    string    // secret: never in the JSON
}

// Encode returns t as JSON.
func Encode(t Task) ([]byte, error) {
	// TODO: write nil Tags as [].
	return json.Marshal(t)
}

// NewTask makes a task from a request such as
//
//	{"title": "Water the plants", "estimate": 10, "priority": "high"}
//
// estimate is required, and 0 is a valid value. Without a priority the task
// gets Normal.
func NewTask(id int64, request []byte) (Task, error) {
	// TODO: return an error when the request has no estimate.
	var in struct {
		Title    string   `json:"title"`
		Estimate int      `json:"estimate"`
		Priority Priority `json:"priority"`
	}

	if err := json.Unmarshal(request, &in); err != nil {
		return Task{}, fmt.Errorf("new task: %w", err)
	}

	return Task{ID: id, Title: in.Title, Estimate: in.Estimate, Priority: in.Priority}, nil
}

func main() {
	tasks := []Task{
		{ID: 1, Title: "Read", Token: "s3cret"},
		{
			ID:       9007199254740993,
			Title:    "Water the plants",
			Priority: High,
			Estimate: 10,
			Due:      time.Date(2026, time.July, 1, 9, 0, 0, 0, time.UTC),
			Tags:     []string{"home"},
		},
	}

	for _, t := range tasks {
		data, err := Encode(t)
		fmt.Println(string(data), err)
	}

	for _, request := range []string{
		`{"title": "Read", "estimate": 0}`,
		`{"title": "Read"}`,
		`{"title": "Read", "estimate": 5, "priority": "high"}`,
		`{"title": "Read", "estimate": 5, "priority": "urgent"}`,
	} {
		t, err := NewTask(3, []byte(request))
		fmt.Printf("%s\n  estimate=%d priority=%d error=%v\n", request, t.Estimate, t.Priority, err)
	}
}
