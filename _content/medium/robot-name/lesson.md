Manage robot factory settings.

When a robot comes off the factory floor, it has no name.

The first time you turn on a robot, a random name is generated in the format of two uppercase letters followed by three digits, such as RX837 or BC811.

Every once in a while we need to reset a robot to its factory settings, which means that its name gets wiped.
The next time you ask, that robot will respond with a new random name.

The names must be random: they should not follow a predictable sequence.
Using random names means a risk of collisions.
Your solution must ensure that every existing robot has a unique name.

## Implementation

It is possible to run out of robot names - once every possible robot name has been allocated then an error should be returned.

## Bonus test

The test file also has a test named `TestCollisions`, which creates robots until every possible name is taken. It is skipped, because a slow solution would exceed the time limit, and the test file is read-only, so it does not run here. It would pass only if a robot's name has not been used before and names are allocated efficiently.

## Names the tests use

The test files are part of the same package and already declare `New`, `Robot.getName`, `lotsOfNames`, `maxNames`, `namePat`, `seen`. Give your own declarations other names, or the tests do not build.
