package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	if counter := NewVoteCounter(3); counter != nil {
		fmt.Printf("*NewVoteCounter(3) = %d\n", *counter)
	} else {
		fmt.Println("NewVoteCounter(3) = nil")
	}

	votes := 3
	fmt.Printf("VoteCount(&votes) = %d\n", VoteCount(&votes))
	IncrementVoteCount(&votes, 2)
	fmt.Printf("after IncrementVoteCount(&votes, 2), votes = %d\n", votes)

	fmt.Printf("NewElectionResult(%q, 2) = %+v\n", "Peter", NewElectionResult("Peter", 2))

	result := &ElectionResult{Name: "John", Votes: 5}
	fmt.Printf("DisplayResult(%+v) = %q\n", result, DisplayResult(result))

	results := map[string]int{"Mary": 10, "John": 3}
	DecrementVotesOfCandidate(results, "Mary")
	fmt.Printf("after DecrementVotesOfCandidate(results, %q), results = %v\n", "Mary", results)
}
