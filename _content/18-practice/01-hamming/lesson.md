A warm-up: compare two strings position by position and report an error when the inputs cannot be compared. The exercises in this chapter come from the Exercism Go track; each one keeps Exercism's tests unchanged.

Your body is made up of cells that contain DNA.
Those cells regularly wear out and need replacing, which they achieve by dividing into daughter cells.
In fact, the average human body experiences about 10 quadrillion cell divisions in a lifetime!

When cells divide, their DNA replicates too.
Sometimes during this process mistakes happen and single pieces of DNA get encoded with the incorrect information.
If we compare two strands of DNA and count the differences between them, we can see how many mistakes occurred.
This is known as the "Hamming distance".

The Hamming distance is useful in many areas of science, not just biology, so it's a nice phrase to be familiar with :)

## Instructions

Calculate the Hamming distance between two DNA strands.

We read DNA using the letters C, A, G and T.
Two strands might look like this:

    GAGCCTACTAACGGGAT
    CATCGTAATGACGGCCT
    ^ ^ ^  ^ ^    ^^

They have 7 differences, and therefore the Hamming distance is 7.

### Implementation notes

The Hamming distance is only defined for sequences of equal length, so an attempt to calculate it between sequences of different lengths should not work.

## The test files

Most exercises in this chapter have two test files. `cases_test.go` holds the test data: Exercism generates it from a set of test cases shared by all its language tracks. The other file, here `hamming_test.go`, loops over that data and calls your code. Both are read-only; you edit `main.go`.

Adapted from the [Exercism Go track](https://github.com/exercism/go/tree/dafded5b8d89b1d289053efb9a7b2783a22a07b0/exercises/practice/hamming), MIT licence.
