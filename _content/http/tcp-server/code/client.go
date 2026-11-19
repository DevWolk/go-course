package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"time"
)

// On the Go by Example site, the server runs in the background and netcat
// sends it a line:
//
//	$ echo "Hello from netcat" | nc localhost 8090
//
// This client does the same once the server listens, prints the answer and
// ends the program, so that Run finishes.
func init() {
	go func() {
		for range 50 {
			conn, err := net.Dial("tcp", "localhost:8090")
			if err != nil {
				time.Sleep(100 * time.Millisecond)
				continue
			}

			fmt.Fprintln(conn, "Hello from the client")

			answer, err := bufio.NewReader(conn).ReadString('\n')
			if err != nil {
				fmt.Println("read:", err)
				os.Exit(1)
			}

			fmt.Print(answer)
			os.Exit(0)
		}

		fmt.Println("the server did not start listening on port 8090")
		os.Exit(1)
	}()
}
