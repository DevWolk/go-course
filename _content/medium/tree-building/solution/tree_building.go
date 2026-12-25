package main

import "fmt"

type Record struct {
	ID, Parent int
}

type Node struct {
	ID       int
	Children []*Node
}

// Build returns the tree the records describe, or nil for no records.
func Build(records []Record) (*Node, error) {
	if len(records) == 0 {
		return nil, nil
	}
	nodes := make([]Node, len(records))
	parents := make([]int, len(records))
	seen := make([]bool, len(records))
	for _, r := range records {
		switch {
		case r.ID < 0 || r.ID >= len(records):
			return nil, fmt.Errorf("record %d: id out of range", r.ID)
		case seen[r.ID]:
			return nil, fmt.Errorf("record %d occurs more than once", r.ID)
		case r.ID == 0 && r.Parent != 0:
			return nil, fmt.Errorf("root record has parent %d", r.Parent)
		case r.ID != 0 && (r.Parent < 0 || r.Parent >= r.ID):
			return nil, fmt.Errorf("record %d has parent %d, which is not a lower id", r.ID, r.Parent)
		}
		seen[r.ID] = true
		nodes[r.ID].ID = r.ID
		parents[r.ID] = r.Parent
	}
	// Every id from 0 to len(records)-1 occurs once. Adding the children in
	// id order keeps every Children slice sorted.
	for id := 1; id < len(nodes); id++ {
		parent := &nodes[parents[id]]
		parent.Children = append(parent.Children, &nodes[id])
	}
	return &nodes[0], nil
}
