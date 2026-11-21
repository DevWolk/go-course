package main

import "slices"

// Converter turns a value in one unit into another unit.
type Converter func(float64) float64

// converters maps a name such as "c-to-f" to its converter. A package-level
// variable gets its value before any init function runs, so init functions
// in every file can register into it.
var converters = map[string]Converter{}

// Register makes conv available under name. Like database/sql.Register, it
// panics if name is empty, conv is nil or name is already registered: those
// are mistakes in the program, found the moment it starts.
func Register(name string, conv Converter) {
	if name == "" {
		panic("register: empty name")
	}

	if conv == nil {
		panic("register " + name + ": nil converter")
	}

	if _, dup := converters[name]; dup {
		panic("register " + name + ": name already registered")
	}

	converters[name] = conv
}

// Lookup returns the converter registered under name.
func Lookup(name string) (Converter, bool) {
	conv, ok := converters[name]
	return conv, ok
}

// Names returns the registered names in sorted order, so the result does not
// depend on map iteration or on the order in which files were initialized.
func Names() []string {
	names := make([]string, 0, len(converters))
	for name := range converters {
		names = append(names, name)
	}

	slices.Sort(names)

	return names
}
