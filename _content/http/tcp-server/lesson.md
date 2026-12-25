The `net` package provides the tools we need to easily build
TCP socket servers.

```go
package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
)

func main() {
```

`net.Listen` starts the server on the given network
(TCP) and address (port 8090 on the loopback interface).

```go
listener, err := net.Listen("tcp", "localhost:8090")
if err != nil {
	log.Fatal("Error listening:", err)
}
```

Close the listener to free the port
when the application exits.

```go
defer listener.Close()
```

Loop indefinitely to accept new client connections.

```go
for {
```

Wait for a connection.

```go
conn, err := listener.Accept()
if err != nil {
	log.Println("Error accepting conn:", err)
	continue
}
```

We use a goroutine here to handle the connection
so that the main loop can continue accepting more
connections.

```go
		go handleConnection(conn)
	}
}
```

`handleConnection` handles a single client connection,
reading one line of text from the client and returning a response.

```go
func handleConnection(conn net.Conn) {
```

Closing the connection releases resources when
we are finished interacting with the client.

```go
defer conn.Close()
```

Use `bufio.NewReader` to read one line of data
from the client (terminated by a newline).

```go
reader := bufio.NewReader(conn)
message, err := reader.ReadString('\n')
if err != nil {
	log.Printf("Read error: %v", err)
	return
}
```

Create and send a response back to the client,
demonstrating two-way communication.

```go
	ackMsg := strings.ToUpper(strings.TrimSpace(message))
	response := fmt.Sprintf("ACK: %s\n", ackMsg)
	_, err = conn.Write([]byte(response))
	if err != nil {
		log.Printf("Server write error: %v", err)
	}
}
```

Run the TCP server in the background, in the directory of the lesson.

```
$ go run . &
```

Send data and capture the response using netcat.

```
$ echo "Hello from netcat" | nc localhost 8090
ACK: HELLO FROM NETCAT
```
