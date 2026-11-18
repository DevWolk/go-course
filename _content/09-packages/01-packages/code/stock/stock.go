// Package stock counts the items in a warehouse.
package stock

import "slices"

// Inventory holds a count for each item. Create one with New.
type Inventory struct {
	counts map[string]int // unexported: only code in package stock can touch it
}

// New returns an empty inventory.
func New() *Inventory {
	return &Inventory{counts: map[string]int{}}
}

// Add puts n units of item into the inventory.
func (inv *Inventory) Add(item string, n int) {
	inv.counts[item] += n
}

// Count reports how many units of item the inventory holds.
func (inv *Inventory) Count(item string) int {
	return inv.counts[item]
}

// names returns the items in alphabetical order. It is unexported, so other
// packages cannot call it, but every file of package stock can.
func (inv *Inventory) names() []string {
	names := make([]string, 0, len(inv.counts))
	for name := range inv.counts {
		names = append(names, name)
	}

	slices.Sort(names)

	return names
}
