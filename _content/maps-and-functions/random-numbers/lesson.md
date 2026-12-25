Go's `math/rand/v2` package provides
[pseudorandom number](https://en.wikipedia.org/wiki/Pseudorandom_number_generator)
generation.

The code calls it `rand`: a last element such as `v2` in an import path is a major
version, not the package name ([Modules](#/packages/modules) explains it). The older
`math/rand`, which [Packages](#/basics/packages) imports, is also called `rand`, but
some names differ: its `Intn` is `IntN` in `math/rand/v2`.

The lesson's files hold the exercise at the end, not the program below; to run it, join its pieces in the [Go Playground](https://go.dev/play/).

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

Some of the numbers differ from run to run.

The program prints:

```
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

#### 1. Roll a die

[rand.IntN][intn]`(n)` returns a random `int` from `0` to `n-1`. Add a number to move the range: `5 + rand.IntN(3)` is 5, 6 or 7.

#### 2. Generate wand energy

Function [rand.Float64][float64] returns a random `float64` `f` with `0.0 <= f < 1.0`.

#### 3. Shuffle a slice

Create a slice with the eight animal strings, then call [rand.Shuffle][shuffle] to put it into a random order.

[intn]: https://pkg.go.dev/math/rand/v2#IntN
[shuffle]: https://pkg.go.dev/math/rand/v2#Shuffle
[float64]: https://pkg.go.dev/math/rand/v2#Float64
