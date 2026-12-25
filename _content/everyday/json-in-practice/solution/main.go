package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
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

// MarshalText returns the name of p.
func (p Priority) MarshalText() ([]byte, error) {
	if p < 0 || int(p) >= len(priorityNames) {
		return nil, fmt.Errorf("unknown priority %d", int(p))
	}

	return []byte(priorityNames[p]), nil
}

// UnmarshalText sets p to the priority called text.
func (p *Priority) UnmarshalText(text []byte) error {
	i := slices.Index(priorityNames, string(text))
	if i < 0 {
		return fmt.Errorf("unknown priority %q", text)
	}

	*p = Priority(i)

	return nil
}

// Task is one entry of a to-do list.
type Task struct {
	ID       int64     `json:"id,string"` // IDs can be above 2^53
	Title    string    `json:"title"`
	Priority Priority  `json:"priority"`
	Estimate int       `json:"estimate"` // in minutes; written even when it is 0
	Due      time.Time `json:"due,omitzero"`
	Note     string    `json:"note,omitempty"`
	Tags     []string  `json:"tags"` // always an array, never null
	Token    string    `json:"-"`    // secret
}

// Encode returns t as JSON.
func Encode(t Task) ([]byte, error) {
	if t.Tags == nil {
		t.Tags = []string{}
	}

	return json.Marshal(t)
}

// NewTask makes a task from a request such as
//
//	{"title": "Water the plants", "estimate": 10, "priority": "high"}
//
// estimate is required, and 0 is a valid value. Without a priority the task
// gets Normal.
func NewTask(id int64, request []byte) (Task, error) {
	var in struct {
		Title    string   `json:"title"`
		Estimate *int     `json:"estimate"`
		Priority Priority `json:"priority"`
	}

	if err := json.Unmarshal(request, &in); err != nil {
		return Task{}, fmt.Errorf("new task: %w", err)
	}

	if in.Estimate == nil {
		return Task{}, errors.New("new task: estimate is missing")
	}

	return Task{ID: id, Title: in.Title, Estimate: *in.Estimate, Priority: in.Priority}, nil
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
