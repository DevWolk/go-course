[Time](#/everyday/time) covered dates, formatting and parsing. This lesson is about the two parts that cause most mistakes: the zone a time is shown in, and the unit of a duration.

## A time has a location

A `time.Time` is an instant plus a `*time.Location`, which decides what the clock shows. `t.In(loc)` returns the same instant in another location. `time.Local` is the zone of the machine and `time.UTC` is UTC.

`time.LoadLocation` finds a zone by its name in the IANA time zone database, such as `"Europe/Berlin"`. A name covers the zone's whole history, including the change to summer time and back, so use it rather than a fixed offset such as `+01:00`. An unknown name is an error:

```
unknown time zone Europe/Nowhere
```

You get the same error for a correct name when the program finds no database. `LoadLocation` looks in the system's directories (`/usr/share/zoneinfo` on Linux and macOS), then in the Go installation, then in the package `time/tzdata`. The first two are missing on a Windows machine without Go and in many small container images, so a program that worked with `go run` can fail there. Import the package in `main` and the database becomes part of the program, which grows by about 450 KB:

```go
import _ "time/tzdata"
```

The blank identifier `_` imports a package only for its effect ([Package initialization and init](#/packages/initialization)). The example has this import, so it also runs on such a machine.

Store and send times in UTC, and call `In` when you show them to a person. For an appointment in the future, store the local time and the name of the zone: the rules of a zone can change until then.

`time.Parse` takes a text without a zone as UTC. When the text means local time somewhere, use `time.ParseInLocation`.

## Compare with Equal

`==` on two `time.Time` values compares the instant, the location and a hidden reading of the monotonic clock that `time.Now` adds. The same instant in Berlin and in New York is not `==`. Use `t.Equal(u)`, which compares only the instant, and `t.IsZero()` to find out whether a time was set. For the same reason, convert times with `t.UTC()` before you use them as map keys, and call `t.Round(0)` to drop the monotonic reading.

## Durations

A `time.Duration` is an `int64` that counts nanoseconds. The constants from `time.Nanosecond` to `time.Hour` are its units.

`5 * time.Second` compiles because the untyped constant 5 becomes a `Duration`. A variable has a type already, so `seconds * time.Second` with an `int` does not compile:

```
invalid operation: seconds * time.Second (mismatched types int and time.Duration)
```

Convert the number, then multiply by the unit: `time.Duration(seconds) * time.Second`. `time.Duration(seconds)` alone compiles too, and means 90 nanoseconds.

`1.5 * time.Second` does not compile either, because the constant 1.5 is not an integer. Write `1500 * time.Millisecond`. For a `float64` variable, multiply first: `time.Duration(f * float64(time.Second))`.

`time.ParseDuration` reads the form that `Duration` prints, such as `"1h30m"` or `"250ms"`. It suits flags and configuration files, because the unit is part of the text. A number without a unit is an error, except `"0"`. The largest unit is the hour: `"1d"` fails with `unknown unit "d"`.

## A day is not always 24 hours

There is no `time.Day` constant because the length of a day varies. When Berlin changes to summer time, a day has 23 hours; in autumn, one has 25. So there are two ways to say "tomorrow":

- `t.Add(24 * time.Hour)` moves by an exact amount of time. Use it for timeouts and expiry.
- `t.AddDate(0, 0, 1)` moves by one day in the calendar and keeps the time on the clock. Use it for appointments and reminders.

`AddDate` normalizes a date that does not exist: January 31 plus one month is "February 31", which becomes March 3, or March 2 in a leap year.

Run the example. In Berlin, noon plus 24 hours is 13:00 on the day the clocks change, and `AddDate` gives noon.
