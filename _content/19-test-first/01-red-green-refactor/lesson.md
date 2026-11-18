In the Testing chapter you wrote tests for code that already existed. Test-driven development (TDD) reverses the order: you write a test for the next small piece of behaviour, watch it fail, and only then write the code. The work goes in short cycles of three steps:

1. **Red.** Write a test for one new requirement and run it. It has to fail, and its message has to say clearly what is missing. Often the first failure is a compile error, because the test calls a function or passes an argument that does not exist yet. Make it compile with the smallest change, such as a body that returns the zero value, run it again and read the message.
2. **Green.** Write the simplest code that makes the test pass. A hard-coded answer is fine: the next test will force a general one.
3. **Refactor.** With every test passing, clean up the code and the tests: name magic values, remove duplication, split long functions. Run the tests after each change; they have to stay green.

Why watch the test fail first? A test you have never seen fail may not check anything: it may call the wrong function, compare a value with itself or never run. A red run proves that the test can notice the missing behaviour, and it shows you the message that the next person will read when the test breaks.

Why the simplest code? Each step stays small, so when something breaks you know which change did it. And every line of code exists because a test asked for it, so the tests describe all of it.

## How Hello grew

`Hello` started as `func Hello() string` returning `"Hello, world"`. These were the cycles that brought it to the starting code of this lesson.

**A name.** The test called `Hello("Chris")` and wanted `"Hello, Chris"`. The first run did not compile:

```
./main_test.go:6:15: too many arguments in call to Hello
	have (string)
	want ()
```

The compiler says what to change. With a `name` parameter and the old body, the test compiled and failed for the right reason:

```
Hello("Chris") = "Hello, world", want "Hello, Chris"
```

Green was `return "Hello, " + name`. The refactor moved `"Hello, "` into a constant, `englishHelloPrefix`.

**An empty name.** A new test wanted `Hello("")` to return `"Hello, World"`. It failed with `"Hello, "`; an `if name == ""` made it pass. Now two tests repeated the same comparison, so the refactor this time was in the test file: the check moved into the helper `assertGreeting`.

**A language.** A test for `Hello("Elodie", "Spanish")` failed to compile with `too many arguments ... have (string, string) want (string)`. After adding the parameter, the compiler pointed at every old call, and they got `""` as the language. Then the test failed with `"Hello, Elodie"`, an `if language == "Spanish"` made it pass, and the refactor named the strings `spanish` and `spanishHelloPrefix`.

Each cycle changed a few lines, and the tests stayed green after each refactor.

## Your task

`main_test.go` now has one more subtest, `in French`. Press Check and read the failure:

```
Hello("Lauren", "French") = "Hello, Lauren", want "Bonjour, Lauren"
```

1. **Green.** Make it pass with the smallest change: one more `if` and a constant for `"Bonjour, "`. Press Check.
2. **Refactor.** Two `if` statements now test the same variable, and every new language would add another. Change `Hello` so that a `switch` picks the prefix, in a function of its own:

```go
func Hello(name, language string) string {
	if name == "" {
		name = "World"
	}

	return greetingPrefix(language) + name
}

func greetingPrefix(language string) string {
	switch language {
	case spanish:
		return spanishHelloPrefix
	case french:
		return frenchHelloPrefix
	default:
		return englishHelloPrefix
	}
}
```

Press Check again. The tests do not care how `Hello` is written, only what it returns, so they should all still pass. That is what makes the refactor safe. `Hello` now reads as one sentence, and a new language is one constant and one `case`.

Split the steps on purpose. Making a test pass and cleaning up at the same time is a bigger step, and when it goes wrong you do not know which half broke it.

*Adapted from the "Hello, World" chapter of Learn Go with Tests (MIT licence).*
