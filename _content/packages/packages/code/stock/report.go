package stock

import (
	"fmt"
	"strings"
)

// Report lists every item with its count, one per line, in alphabetical order.
func (inv *Inventory) Report() string {
	var b strings.Builder

	for _, name := range inv.names() { // names is declared in stock.go
		fmt.Fprintf(&b, "%-8s %3d\n", name, inv.counts[name])
	}

	return b.String()
}
