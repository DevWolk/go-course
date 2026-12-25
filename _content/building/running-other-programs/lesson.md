Sometimes our Go programs need to spawn other
processes.

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"time"
)

func main() {
```

We'll start with a simple command that takes no
arguments or input and just prints something to
stdout. The `exec.Command` helper creates an object
to represent this external process.

```go
dateCmd := exec.Command("date")
```

The `Output` method runs the command, waits for it
to finish and collects its standard output.
 If there were no errors, `dateOut` will hold bytes
with the date info.

```go
dateOut, err := dateCmd.Output()
if err != nil {
	panic(err)
}
fmt.Println("> date")
fmt.Println(string(dateOut))
```

`Output` and other methods of `Cmd` will return
`*exec.Error` if there was a problem executing the
command (e.g. wrong path), and `*exec.ExitError`
if the command ran but exited with a non-zero return
code.

```go
_, err = exec.Command("date", "-x").Output()
if err != nil {
	if e, ok := errors.AsType[*exec.Error](err); ok {
		fmt.Println("failed executing:", e)
	} else if e, ok := errors.AsType[*exec.ExitError](err); ok {
		exitCode := e.ExitCode()
		fmt.Println("command exit rc =", exitCode)
	} else {
		panic(err)
	}
}
```

These calls wait for as long as the program runs.
`exec.CommandContext` sets a limit: it kills the
process when the context ends
([Timeouts, deadlines and causes](#/context/deadlines)).

```go
ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
defer cancel()

err = exec.CommandContext(ctx, "sleep", "10").Run()
fmt.Println("> sleep 10")
fmt.Println(err)
fmt.Println(ctx.Err())
```

Next we'll look at a slightly more involved case
where we pipe data to the external process on its
`stdin` and collect the results from its `stdout`.

```go
grepCmd := exec.Command("grep", "hello")
```

Here we explicitly grab input/output pipes, start
the process, write some input to it, read the
resulting output, and finally wait for the process
to exit.

```go
grepIn, _ := grepCmd.StdinPipe()
grepOut, _ := grepCmd.StdoutPipe()
grepCmd.Start()
grepIn.Write([]byte("hello grep\ngoodbye grep"))
grepIn.Close()
grepBytes, _ := io.ReadAll(grepOut)
grepCmd.Wait()
```

We omitted error checks in the above example, but
you could use the usual `if err != nil` pattern for
all of them. We also only collect the `StdoutPipe`
results, but you could collect the `StderrPipe` in
exactly the same way.

```go
fmt.Println("> grep hello")
fmt.Println(string(grepBytes))
```

Note that when spawning commands we need to
provide an explicitly delineated command and
argument array, vs. being able to just pass in one
command-line string. If you want to spawn a full
command with a string, you can use `bash`'s `-c`
option. Do this only with a string that is fixed in
your program: the shell runs every command it finds
in the string.

```go
	lsCmd := exec.Command("bash", "-c", "ls -a -l -h")
	lsOut, err := lsCmd.Output()
	if err != nil {
		panic(err)
	}
	fmt.Println("> ls -a -l -h")
	fmt.Println(string(lsOut))
}
```

Never put input from outside into such a string. With
`name` set to `x; rm notes.txt`,
`exec.Command("bash", "-c", "grep hello "+name)` runs
`rm` as well. Pass the input as an argument of its own
instead: `exec.Command("grep", "--", "hello", name)`
starts no shell, and `grep` looks for a file with that
whole text as its name. The `--` tells `grep` that no
options follow; without it, a name such as `-r` would be
read as an option.

The spawned programs return output that is the same
as if we had run them directly from the command-line.

```
$ go run spawning-processes.go 
> date
Thu 05 May 2022 10:10:12 PM PDT
```

date doesn't have a `-x` flag so it will exit with
an error message and non-zero return code.

```
command exit rc = 1
> sleep 10
signal: killed
context deadline exceeded
> grep hello
hello grep

> ls -a -l -h
drwxr-xr-x  4 mark 136B Oct 3 16:29 .
drwxr-xr-x 91 mark 3.0K Oct 3 12:50 ..
-rw-r--r--  1 mark 1.3K Oct 3 16:28 spawning-processes.go
```

## OS Exec

**[You can find all the code here](https://github.com/quii/learn-go-with-tests/tree/592e9f747e9e851af40eb0a5cb0ac4fe86ef18a6/q-and-a/os-exec)**

[keith6014](https://www.reddit.com/user/keith6014) asks on [reddit](https://www.reddit.com/r/golang/comments/aaz8ji/testdata_and_function_setup_help/)

> I am executing a command using os/exec.Command() which generated XML data. The command will be executed in a function called GetData().

> In order to test GetData(), I have some testdata which I created.

> In my _test.go I have a TestGetData which calls GetData() but that will use os.exec, instead I would like for it to use my testdata.

> What is a good way to achieve this? When calling GetData should I have a "test" flag mode so it will read a file ie GetData(mode string)?

A few things

- When something is difficult to test, it's often due to the separation of concerns not being quite right
- Don't add "test modes" into your code, instead use [Dependency Injection](#/test-first/inject-the-writer) so that you can model your dependencies and separate concerns.

I have taken the liberty of guessing what the code might look like

```go
type Payload struct {
	Message string `xml:"message"`
}

func GetData() string {
	cmd := exec.Command("cat", "msg.xml")

	out, _ := cmd.StdoutPipe()
	var payload Payload
	decoder := xml.NewDecoder(out)

	// these 3 can return errors but I'm ignoring for brevity
	cmd.Start()
	decoder.Decode(&payload)
	cmd.Wait()

	return strings.ToUpper(payload.Message)
}
```

- It uses `exec.Command` which allows you to execute an external command to the process
- We capture the output in `cmd.StdoutPipe` which returns us a `io.ReadCloser` (this will become important)
- The rest of the code is more or less copy and pasted from the [excellent documentation](https://pkg.go.dev/os/exec#example-Cmd.StdoutPipe).
    - We capture any output from stdout into an `io.ReadCloser`, `Start` the command, decode the data into our `Payload` struct, and then call `Wait` for the command to exit. `Wait` closes the pipe, so all reads must finish before it.

Here is what is contained inside `msg.xml`

```xml
<payload>
    <message>Happy New Year!</message>
</payload>
```

I wrote a simple test to show it in action

```go
func TestGetData(t *testing.T) {
	got := GetData()
	want := "HAPPY NEW YEAR!"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
```

### Testable code

Testable code is decoupled and single purpose. To me it feels like there are two main concerns for this code

1. Retrieving the raw XML data
2. Decoding the XML data and applying our business logic (in this case `strings.ToUpper` on the `<message>`)

The first part is just copying the example from the standard lib.

The second part is where we have our business logic and by looking at the code we can see where the "seam" in our logic starts; it's where we get our `io.ReadCloser`. We can use this existing abstraction to separate concerns and make our code testable.

**The problem with GetData is the business logic is coupled with the means of getting the XML. To make our design better we need to decouple them**

Our `TestGetData` can act as our integration test between our two concerns so we'll keep hold of that to make sure it keeps working.

Here is what the newly separated code looks like

```go
type Payload struct {
	Message string `xml:"message"`
}

func GetData(data io.Reader) string {
	var payload Payload
	xml.NewDecoder(data).Decode(&payload)
	return strings.ToUpper(payload.Message)
}

func getXMLFromCommand() io.Reader {
	cmd := exec.Command("cat", "msg.xml")
	out, _ := cmd.StdoutPipe()

	cmd.Start()
	data, _ := io.ReadAll(out)
	cmd.Wait()

	return bytes.NewReader(data)
}

func TestGetDataIntegration(t *testing.T) {
	got := GetData(getXMLFromCommand())
	want := "HAPPY NEW YEAR!"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
```

Now that `GetData` takes its input from just an `io.Reader` we have made it testable and it is no longer concerned how the data is retrieved; people can re-use the function with anything that returns an `io.Reader` (which is extremely common). For example we could start fetching the XML from a URL instead of the command line.

```go
func TestGetData(t *testing.T) {
	input := strings.NewReader(`
<payload>
    <message>Cats are the best animal</message>
</payload>`)

	got := GetData(input)
	want := "CATS ARE THE BEST ANIMAL"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

```

Here is an example of a unit test for `GetData`.

By separating the concerns and using existing abstractions within Go testing our important business logic is a breeze.
