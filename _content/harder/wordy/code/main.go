package main

import "fmt"

// main calls the exercise's function on a few inputs from its tests.
func main() {
	for _, question := range []string{
		"What is 5?",
		"What is 1 plus 1?",
		"What is -3 multiplied by 25?",
		"What is -3 plus 7 multiplied by -2?",
		"What is 52 cubed?",
		"Who is the President of the United States?",
		"What is 1 plus plus 2?",
	} {
		answer, ok := Answer(question)
		fmt.Printf("Answer(%q) = %d, %t\n", question, answer, ok)
	}
}
