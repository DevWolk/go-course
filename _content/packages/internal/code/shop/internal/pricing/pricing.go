// Package pricing computes prices for package shop. It is internal: only
// packages under shop/ may import it.
package pricing

// WithVAT adds 20% value-added tax to a price in cents, rounding down.
func WithVAT(cents int) int {
	return cents * 120 / 100
}
