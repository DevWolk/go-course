Go's `math/rand/v2` package provides
[pseudorandom number](https://en.wikipedia.org/wiki/Pseudorandom_number_generator)
generation.

```go
package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
```

For example, `rand.IntN` returns a random `int` n,
`0 <= n < 100`.

```go
fmt.Print(rand.IntN(100), ",")
fmt.Print(rand.IntN(100))
fmt.Println()
```

`rand.Float64` returns a `float64` `f`,
`0.0 <= f < 1.0`.

```go
fmt.Println(rand.Float64())
```

This can be used to generate random floats in
other ranges, for example `5.0 <= f' < 10.0`.

```go
fmt.Print((rand.Float64()*5)+5, ",")
fmt.Print((rand.Float64() * 5) + 5)
fmt.Println()
```

If you want a known seed, create a new
`rand.Source` and pass it into the `New`
constructor. `NewPCG` creates a new
[PCG](https://en.wikipedia.org/wiki/Permuted_congruential_generator)
source that requires a seed of two `uint64`
numbers.

```go
	s2 := rand.NewPCG(42, 1024)
	r2 := rand.New(s2)
	fmt.Print(r2.IntN(100), ",")
	fmt.Print(r2.IntN(100))
	fmt.Println()

	s3 := rand.NewPCG(42, 1024)
	r3 := rand.New(s3)
	fmt.Print(r3.IntN(100), ",")
	fmt.Print(r3.IntN(100))
	fmt.Println()
}
```

Some of the generated numbers may be
different when you run the sample.

```
$ go run random-numbers.go
68,56
0.8090228139659177
5.840125017402497,6.937056298890035
94,49
94,49
```

See the [`math/rand/v2`](https://pkg.go.dev/math/rand/v2)
package docs for references on other random quantities
that Go can provide.

## Exercise: Animal Magic

Elaine is working on a new children's game that features animals and magic wands.
It is time to code functions for rolling a die, generating random wand energy and shuffling a slice.

### 1. Roll a die

Implement a `RollADie` function.

This will be the traditional twenty-sided die with numbers 1 to 20.

```go
d := RollADie() // d will be assigned a random int, 1 <= d <= 20
```

### 2. Generate wand energy

Implement a `GenerateWandEnergy` function.
The wand energy should be a random floating point number equal or greater than 0.0 and less than 12.0.

```go
f := GenerateWandEnergy()  // f will be assigned a random float64, 0.0 <= f < 12.0
```

### 3. Shuffle a slice

The game features eight different animals:

- ant
- beaver
- cat
- dog
- elephant
- fox
- giraffe
- hedgehog

Write a function `ShuffleAnimals` that returns a slice with the eight animals in random order.

### Hints

#### General

This [article][gobyexample] gives a nice introduction to package `math/rand`.

If you are working locally and use Go 1.19 or lower, make sure to seed your random number generator with the current time.

#### 1. Roll a die

This [article][yourbasic] shows how to generate integers in a certain range.

#### 2. Generate wand energy

Function [rand.Float64][float64] returns a random `float64` number between 0.0 and 1.0.

#### 3. Shuffle a slice

Create a slice with the eight animal strings, then call [rand.Shuffle][shuffle] to put it into a random order.

[gobyexample]: https://gobyexample.com/random-numbers
[yourbasic]: https://yourbasic.org/golang/generate-number-random-range
[shuffle]: https://pkg.go.dev/math/rand#Rand.Shuffle
[float64]: https://pkg.go.dev/math/rand#Float64
