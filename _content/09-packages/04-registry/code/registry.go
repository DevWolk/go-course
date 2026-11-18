package main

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
	// TODO: check the arguments, then store conv.
}

// Lookup returns the converter registered under name.
func Lookup(name string) (Converter, bool) {
	// TODO
	return nil, false
}

// Names returns the registered names in sorted order, so the result does not
// depend on map iteration or on the order in which files were initialized.
func Names() []string {
	// TODO
	return nil
}
