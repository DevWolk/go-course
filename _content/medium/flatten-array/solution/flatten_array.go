package main

// Flatten returns the elements of nested, a []any of values and more []any
// slices at any depth, in order and without the nil values.
func Flatten(nested any) []any {
	flat := []any{}
	items, _ := nested.([]any)
	for _, item := range items {
		switch v := item.(type) {
		case nil:
		case []any:
			flat = append(flat, Flatten(v)...)
		default:
			flat = append(flat, v)
		}
	}
	return flat
}
