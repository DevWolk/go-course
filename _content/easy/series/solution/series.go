package main

func All(n int, s string) (r []string) {
	if n <= 0 {
		return nil
	}
	for i := 0; n <= len(s); i++ {
		r = append(r, s[i:n])
		n++
	}
	return r
}

func UnsafeFirst(n int, s string) string {
	return s[:n]
}

// First is the bonus exercise.
func First(n int, s string) (first string, ok bool) {
	if n <= 0 || n > len(s) {
		return "", false
	}
	return s[:n], true
}
