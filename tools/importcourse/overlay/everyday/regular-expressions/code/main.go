package main

import "fmt"

// main calls the exercise's functions on a few inputs. Run shows what your
// code returns now; Check runs the tests.
func main() {
	fmt.Printf("IsValidLine(%q) = %t\n", "[ERR] A good error here", IsValidLine("[ERR] A good error here"))
	fmt.Printf("SplitLogLine(%q) = %q\n", "section 1<*>section 2<~~~>section 3", SplitLogLine("section 1<*>section 2<~~~>section 3"))

	lines := []string{
		`[INF] passWord`,
		`[INF] "passWord"`,
		`[WRN] User USR1 entered "PassWord"`,
		`[INF] User Alice123 logged in end-of-line23033`,
	}

	fmt.Println("CountQuotedPasswords(lines) =", CountQuotedPasswords(lines))
	fmt.Printf("RemoveEndOfLineText(%q) = %q\n", lines[3], RemoveEndOfLineText(lines[3]))
	fmt.Printf("TagWithUserName(lines) = %q\n", TagWithUserName(lines))
}
