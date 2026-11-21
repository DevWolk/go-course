In word search puzzles you get a square of letters and have to find specific words in them.

For example:

```text
jefblpepre
camdcimgtc
oivokprjsm
pbwasqroua
rixilelhrs
wolcqlirpc
screeaumgr
alxhpburyi
jalaycalmp
clojurermt
```

There are several programming languages hidden in the above square.

Words can be hidden in all kinds of directions: left-to-right, right-to-left, vertical and diagonal.

Given a puzzle and a list of words return the location of the first and last letter of each word.

## Implementation

`Solve` returns, for each word, the positions of its first and last letter as `[2][2]int{{x1, y1}, {x2, y2}}`: the column, then the row, both counted from 0. If a word is not in the puzzle, it returns an error.
