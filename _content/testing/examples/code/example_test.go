package main

import "fmt"

func ExampleFormatBytes() {
	fmt.Println(FormatBytes(512))
	fmt.Println(FormatBytes(1536))
	fmt.Println(FormatBytes(5 << 20))
	fmt.Println(FormatBytes(3 << 30))
	// Output:
	// 512 B
	// 1.5 KiB
	// 5.0 MiB
	// 3.0 GiB
}

func ExampleFormatBytes_limits() {
	fmt.Println(FormatBytes(0))
	fmt.Println(FormatBytes(1023))
	fmt.Println(FormatBytes(1024))
	fmt.Println(FormatBytes(2048 << 30))
	// Output:
	// 0 B
	// 1023 B
	// 1.0 KiB
	// 2048.0 GiB
}

func ExampleTotalByExt() {
	totals := TotalByExt(map[string]int64{
		"run.fit":   2048,
		"ride.fit":  1024,
		"notes.txt": 300,
	})

	for ext, size := range totals {
		fmt.Println(ext, FormatBytes(size))
	}
	// Unordered output:
	// .fit 3.0 KiB
	// .txt 300 B
}
