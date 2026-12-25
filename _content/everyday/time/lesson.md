## Time

The lesson's files hold the exercise at the end, not the programs before it; to run one of those, join its pieces in the [Go Playground](https://go.dev/play/).

Go offers extensive support for times and durations;
here are some examples.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	p := fmt.Println
```

We'll start by getting the current time.

```go
now := time.Now()
p(now)
```

You can build a `time` struct by providing the
year, month, day, etc. Times are always associated
with a `Location`, i.e. time zone.

```go
then := time.Date(
	2009, 11, 17, 20, 34, 58, 651387237, time.UTC)
p(then)
```

You can extract the various components of the time
value as expected.

```go
p(then.Year())
p(then.Month())
p(then.Day())
p(then.Hour())
p(then.Minute())
p(then.Second())
p(then.Nanosecond())
p(then.Location())
```

The Monday-Sunday `Weekday` is also available.

```go
p(then.Weekday())
```

These methods compare two times, testing if the
first occurs before, after, or at the same time
as the second, respectively.

```go
p(then.Before(now))
p(then.After(now))
p(then.Equal(now))
```

The `Sub` methods returns a `Duration` representing
the interval between two times.

```go
diff := now.Sub(then)
p(diff)
```

We can compute the length of the duration in
various units.

```go
p(diff.Hours())
p(diff.Minutes())
p(diff.Seconds())
p(diff.Nanoseconds())
```

You can use `Add` to advance a time by a given
duration, or with a `-` to move backwards by a
duration.

```go
	p(then.Add(diff))
	p(then.Add(-diff))
}
```

The program prints:

```
2012-10-31 15:50:13.793654 +0000 UTC
2009-11-17 20:34:58.651387237 +0000 UTC
2009
November
17
20
34
58
651387237
UTC
Tuesday
true
false
false
25891h15m15.142266763s
25891.25420618521
1.5534752523711128e+06
9.320851514226677e+07
93208515142266763
2012-10-31 15:50:13.793654 +0000 UTC
2006-12-05 01:19:43.509120474 +0000 UTC
```

Next we'll look at the related idea of time relative to
the Unix epoch.

## Epoch

A common requirement in programs is getting the number
of seconds, milliseconds, or nanoseconds since the
[Unix epoch](https://en.wikipedia.org/wiki/Unix_time).
Here's how to do it in Go.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
```

Use `time.Now` with `Unix`, `UnixMilli` or `UnixNano`
to get elapsed time since the Unix epoch in seconds,
milliseconds or nanoseconds, respectively.

```go
now := time.Now()
fmt.Println(now)

fmt.Println(now.Unix())
fmt.Println(now.UnixMilli())
fmt.Println(now.UnixNano())
```

You can also convert integer seconds or nanoseconds
since the epoch into the corresponding `time`.

```go
	fmt.Println(time.Unix(now.Unix(), 0))
	fmt.Println(time.Unix(0, now.UnixNano()))
}
```

The program prints:

```
2012-10-31 16:13:58.292387 +0000 UTC
1351700038
1351700038292
1351700038292387000
2012-10-31 16:13:58 +0000 UTC
2012-10-31 16:13:58.292387 +0000 UTC
```

Next we'll look at another time-related task: time
parsing and formatting.

## Time Formatting / Parsing

Go supports time formatting and parsing via
pattern-based layouts.

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	p := fmt.Println
```

Here's a basic example of formatting a time
according to RFC3339, using the corresponding layout
constant.

```go
t := time.Now()
p(t.Format(time.RFC3339))
```

Time parsing uses the same layout values as `Format`.

```go
t1, _ := time.Parse(time.RFC3339, "2012-11-01T22:08:41+00:00")
p(t1)
```

`Format` and `Parse` use example-based layouts. Usually
you'll use a constant from `time` for these layouts, but
you can also supply custom layouts. Layouts must use the
reference time `Mon Jan 2 15:04:05 MST 2006` to show the
pattern with which to format/parse a given time/string.
The example time must be exactly as shown: the year 2006,
15 for the hour, Monday for the day of the week, etc.

```go
p(t.Format("3:04PM"))
p(t.Format("Mon Jan _2 15:04:05 2006"))
p(t.Format("2006-01-02T15:04:05.999999-07:00"))
form := "3 04 PM"
t2, _ := time.Parse(form, "8 41 PM")
p(t2)
```

For purely numeric representations you can also
use standard string formatting with the extracted
components of the time value.

```go
fmt.Printf("%d-%02d-%02dT%02d:%02d:%02d-00:00\n",
	t.Year(), t.Month(), t.Day(),
	t.Hour(), t.Minute(), t.Second())
```

`Parse` will return an error on malformed input
explaining the parsing problem.

```go
	_, err := time.Parse("Mon Jan _2 15:04:05 2006", "8:41PM")
	p(err)
}
```

The program prints:

```
2014-04-15T18:00:15-07:00
2012-11-01 22:08:41 +0000 +0000
6:00PM
Tue Apr 15 18:00:15 2014
2014-04-15T18:00:15.161182-07:00
0000-01-01 20:41:00 +0000 UTC
2014-04-15T18:00:15-00:00
parsing time "8:41PM" as "Mon Jan _2 15:04:05 2006": ...
```

## Exercise: Booking up for Beauty

In this exercise you'll be working on an appointment scheduler for a beauty salon that opened on September 15th in 2012.

You have five tasks, which will all involve appointment dates.

### 1. Parse appointment date

Implement the `Schedule` function to parse a textual representation of an appointment date into the corresponding `time.Time` format:

```go
Schedule("7/25/2019 13:45:00")
// => 2019-07-25 13:45:00 +0000 UTC
```

### 2. Check if an appointment has already passed

Implement the `HasPassed` function that takes an appointment date and checks if the appointment was somewhere in the past:

```go
HasPassed("July 25, 2019 13:45:00")
// => true
```

### 3. Check if appointment is in the afternoon

Implement the `IsAfternoonAppointment` function that takes an appointment date and checks if the appointment is in the afternoon (>= 12:00 and < 18:00):

```go
IsAfternoonAppointment("Thursday, July 25, 2019 13:45:00")
// => true
```

### 4. Describe the time and date of the appointment

Implement the `Description` function that takes an appointment date and returns a description of that date and time:

```go
Description("7/25/2019 13:45:00")
// => "You have an appointment on Thursday, July 25, 2019, at 13:45."
```

### 5. Return the anniversary date of the salon's opening

Implement the `AnniversaryDate` function that returns the anniversary date of the salon's opening for the current year in UTC.

Assuming the current year is 2020:

```go
AnniversaryDate()

// => 2020-09-15 00:00:00 +0000 UTC
```

**Note:** the return value is a `time.Time` at midnight UTC, 00:00:00, as in the example.

### Hints

#### General

- [Use the methods found in the time package.][time]

#### 1. Parse appointment date

- There is a [method][time.parse] for parsing a `string` into a `Time`.
- Additional information for formatting parts of a date can be found in the constants section of the [time package documentation][time-package-constants].

#### 2. Check if an appointment has already passed

- There are [methods][before] for [comparing][after] `Times` and [getting][now] the current date and time.

#### 3. Check if appointment is in the afternoon

- There is a [method][hour] for getting the hour of a `Time`.

#### 4. Describe the time and date of the appointment

- Convert the given string to a `Time` then format the answer string accordingly, using the appropriate [methods][time] to extract the needed constituents.

#### 5. Return the anniversary date of the salon's opening

- Create a `Time` of the anniversary date of the salon's opening for the current year.

[time]: https://golang.org/pkg/time/#pkg-index
[time.parse]: https://golang.org/pkg/time/#Parse
[before]: https://golang.org/pkg/time/#Time.Before
[after]: https://golang.org/pkg/time/#Time.After
[now]: https://golang.org/pkg/time/#Now
[hour]: https://golang.org/pkg/time/#Time.Hour
[time-package-constants]: https://pkg.go.dev/time#pkg-constants
