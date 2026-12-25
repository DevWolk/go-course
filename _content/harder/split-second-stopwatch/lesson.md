You've always run for the thrill of it — no schedules, no timers, just the sound of your feet on the pavement.
But now that you've joined a competitive running crew, things are getting serious.
Training sessions are timed to the second, and every split second counts.
To keep pace, you've picked up the _Split-Second Stopwatch_ — a sleek, high-tech gadget that's about to become your new best friend.

Your task is to build a stopwatch to keep precise track of lap times.

The stopwatch uses four commands (start, stop, lap, and reset) to keep track of:

1. The current lap's tracked time
2. Previously recorded lap times

What commands can be used depends on which state the stopwatch is in:

1. Ready: initial state
2. Running: tracking time
3. Stopped: not tracking time

| Command | Begin state | End state | Effect                                                   |
| ------- | ----------- | --------- | -------------------------------------------------------- |
| Start   | Ready       | Running   | Start tracking time                                      |
| Start   | Stopped     | Running   | Resume tracking time                                     |
| Stop    | Running     | Stopped   | Stop tracking time                                       |
| Lap     | Running     | Running   | Add current lap to previous laps, then reset current lap |
| Reset   | Stopped     | Ready     | Reset current lap and clear previous laps                |

## Implementation

The stopwatch does not read a clock: `AdvanceTime` tells it how much time has passed, and it counts that time only while it is running. Every time is a string of hours, minutes and seconds, such as `"01:23:45"`.

`State` returns `"ready"`, `"running"` or `"stopped"`. `CurrentLap` returns the time of the current lap, `Total` the time of all laps including the current one, and `PreviousLaps` the recorded laps, oldest first.

A command that is not in the table for the current state changes nothing and returns an error:

- `Start`: `cannot start an already running stopwatch`
- `Stop`: `cannot stop a stopwatch that is not running`
- `Lap`: `cannot lap a stopwatch that is not running`
- `Reset`: `cannot reset a stopwatch that is not stopped`

## Names the tests use

The test files are part of the same package and already declare `operation`. Give your own declarations other names, or the tests do not build.
