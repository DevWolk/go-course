package main

import "fmt"

// main calls the exercise's functions on a few inputs from its tests.
func main() {
	fmt.Printf("Encode(%q, 2) = %q\n", "XOXOXOXOXOXOXOXOXO", Encode("XOXOXOXOXOXOXOXOXO", 2))
	fmt.Printf("Encode(%q, 3) = %q\n", "WEAREDISCOVEREDFLEEATONCE", Encode("WEAREDISCOVEREDFLEEATONCE", 3))
	fmt.Printf("Encode(%q, 4) = %q\n", "EXERCISES", Encode("EXERCISES", 4))
	fmt.Printf("Decode(%q, 3) = %q\n", "TEITELHDVLSNHDTISEIIEA", Decode("TEITELHDVLSNHDTISEIIEA", 3))
	fmt.Printf("Decode(%q, 5) = %q\n", "EIEXMSMESAORIWSCE", Decode("EIEXMSMESAORIWSCE", 5))
}
