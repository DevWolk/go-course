package main

import "fmt"

// intBox holds a number. Its method Number makes it a NumberBox.
type intBox struct {
	n int
}

// Number returns the number in the box.
func (b intBox) Number() int {
	return b.n
}

// wordNumber holds a number written as a word. Its method Value makes it a
// FancyNumberBox, but it is not a FancyNumber.
type wordNumber struct {
	word string
}

// Value returns the word.
func (w wordNumber) Value() string {
	return w.word
}

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Printf("DescribeNumber(-12.345) = %q\n", DescribeNumber(-12.345))
	fmt.Printf("DescribeNumberBox(intBox{4}) = %q\n", DescribeNumberBox(intBox{4}))
	fmt.Printf("ExtractFancyNumber(FancyNumber{%q}) = %d\n", "11", ExtractFancyNumber(FancyNumber{"11"}))
	fmt.Printf("ExtractFancyNumber(wordNumber{%q}) = %d\n", "eleven", ExtractFancyNumber(wordNumber{"eleven"}))
	fmt.Printf("DescribeFancyNumberBox(FancyNumber{%q}) = %q\n", "10", DescribeFancyNumberBox(FancyNumber{"10"}))
	fmt.Printf("DescribeAnything(7) = %q\n", DescribeAnything(7))
	fmt.Printf("DescribeAnything(2.5) = %q\n", DescribeAnything(2.5))
	fmt.Printf("DescribeAnything(intBox{3}) = %q\n", DescribeAnything(intBox{3}))
	fmt.Printf("DescribeAnything(FancyNumber{%q}) = %q\n", "8", DescribeAnything(FancyNumber{"8"}))
	fmt.Printf("DescribeAnything(%q) = %q\n", "text", DescribeAnything("text"))
}
