package main

import (
	"bytes"
	"fmt"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
)

// read returns the value of one of the runtime's metrics.
func read(name string) uint64 {
	sample := []metrics.Sample{{Name: name}}
	metrics.Read(sample)

	return sample[0].Value.Uint64()
}

// liveMiB runs the garbage collector and returns how much memory the values
// in use take, in MiB.
func liveMiB() uint64 {
	runtime.GC()

	return read("/gc/heap/live:bytes") >> 20
}

// readFile stands for reading a file of 1 MiB.
func readFile() []byte {
	return make([]byte, 1<<20)
}

const headerSize = 16

func keepSlice(data []byte) []byte { return data[:headerSize] }

func keepCopy(data []byte) []byte { return bytes.Clone(data[:headerSize]) }

// headers reads 50 files and keeps what header returns for each.
func headers(header func([]byte) []byte) [][]byte {
	var kept [][]byte
	for range 50 {
		kept = append(kept, header(readFile()))
	}

	return kept
}

var garbage []byte

// collections allocates 1 GiB in small pieces that nobody keeps, and returns
// how many times the garbage collector ran.
func collections() uint64 {
	before := read("/gc/cycles/total:gc-cycles")

	for range 1 << 20 {
		garbage = make([]byte, 1<<10)
	}

	return read("/gc/cycles/total:gc-cycles") - before
}

func main() {
	kept := headers(keepSlice)
	fmt.Printf("50 headers as slices of the files: %d MiB in use\n", liveMiB())
	runtime.KeepAlive(kept)

	kept = headers(keepCopy)
	fmt.Printf("50 headers copied:                 %d MiB in use\n", liveMiB())
	runtime.KeepAlive(kept)

	// 50 MiB that stay in use while collections makes garbage.
	inUse := make([]byte, 50<<20)

	for _, percent := range []int{25, 100, 400} {
		debug.SetGCPercent(percent)
		runtime.GC()
		fmt.Printf("GOGC=%-3d %3d collections for 1 GiB of garbage\n", percent, collections())
	}

	debug.SetGCPercent(-1)
	debug.SetMemoryLimit(200 << 20)
	runtime.GC()
	fmt.Printf("GOGC=off, GOMEMLIMIT=200MiB: %d collections\n", collections())

	runtime.KeepAlive(inUse)
}
