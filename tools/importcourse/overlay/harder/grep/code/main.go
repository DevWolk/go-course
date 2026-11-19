package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// main writes two of the tests' files to a scratch directory and searches
// them with a few of the tests' patterns and flags.
func main() {
	dir, err := os.MkdirTemp("", "grep-")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(dir)

	files := map[string]string{
		"iliad.txt": `Achilles sing, O Goddess! Peleus' son;
His wrath pernicious, who ten thousand woes
Caused to Achaia's host, sent many a soul
Illustrious into Ades premature,
And Heroes gave (so stood the will of Jove)
To dogs and to all ravening fowls a prey,
When fierce dispute had separated once
The noble Chief Achilles from the son
Of Atreus, Agamemnon, King of men.
`,
		"midsummer-night.txt": `I do entreat your grace to pardon me.
I know not by what power I am made bold,
Nor how it may concern my modesty,
In such a presence here to plead my thoughts;
But I beseech your grace that I may know
The worst that may befall me in this case,
If I refuse to wed Demetrius.
`,
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			fmt.Println(err)
			return
		}
	}

	// Search opens the names it is given, so work in the scratch directory.
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
		return
	}

	if err := os.Chdir(dir); err != nil {
		fmt.Println(err)
		return
	}
	defer os.Chdir(wd)

	both := []string{"iliad.txt", "midsummer-night.txt"}
	searches := []struct {
		pattern string
		flags   []string
		files   []string
	}{
		{"Agamemnon", nil, []string{"iliad.txt"}},
		{"may", []string{"-n"}, []string{"midsummer-night.txt"}},
		{"ACHILLES", []string{"-i"}, []string{"iliad.txt"}},
		{"OF ATREUS, Agamemnon, KIng of MEN.", []string{"-n", "-i", "-x"}, []string{"iliad.txt"}},
		{"who", []string{"-l"}, both},
		{"that", []string{"-n"}, both},
	}
	for _, s := range searches {
		fmt.Printf("Search(%q, %q, %q) = %q\n", s.pattern, s.flags, s.files, Search(s.pattern, s.flags, s.files))
	}
}
