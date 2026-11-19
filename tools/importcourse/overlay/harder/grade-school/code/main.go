package main

import "fmt"

// main fills a school as the tests do and prints what each method returns.
func main() {
	s := New()
	fmt.Printf("s.Add(%q, 2) = %t\n", "Blair", s.Add("Blair", 2))
	fmt.Printf("s.Add(%q, 2) = %t\n", "James", s.Add("James", 2))
	fmt.Printf("s.Add(%q, 3) = %t\n", "James", s.Add("James", 3))
	fmt.Printf("s.Add(%q, 3) = %t\n", "Paul", s.Add("Paul", 3))
	fmt.Printf("s.Add(%q, 1) = %t\n", "Anna", s.Add("Anna", 1))
	fmt.Printf("s.Add(%q, 2) = %t\n", "Aimee", s.Add("Aimee", 2))

	fmt.Printf("s.Grade(2) = %q\n", s.Grade(2))
	fmt.Printf("s.Grade(5) = %q\n", s.Grade(5))
	fmt.Printf("s.Enrollment() = %q\n", s.Enrollment())
}
