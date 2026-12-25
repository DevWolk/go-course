Report network IO statistics.

You are writing a [PaaS][paas], and you need a way to bill customers based on network and filesystem usage.

Create a wrapper for network connections and files that can report IO statistics.
The wrapper must report:

- The total number of bytes read/written.
- The total number of read/write operations.

[paas]: https://en.wikipedia.org/wiki/Platform_as_a_service

## Names the tests use

The test files are part of the same package and already declare `nopReadWriter`, `nopReader`, `nopWriter`, `readWriter`. Give your own declarations other names, or the tests do not build.
