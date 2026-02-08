package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"

	"redis-go/cmd"
	"redis-go/data"
	"redis-go/resp"
)

var _ = net.Listen
var _ = os.Exit

// encodeBulkString encodes a string as a RESP bulk string
// Example: "hey" -> "$3\r\nhey\r\n"
func encodeBulkString(s string) string {
	return fmt.Sprintf("$%d\r\n%s\r\n", len(s), s)
}

func main() {
	// A single storage instance shared by all connections
	storage := data.NewMemoryStorage()

	// TCP server
	listen, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}

	for {
		connection, err := listen.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		go handleConnection(connection, storage)
	}
}

func handleConnection(connection net.Conn, storage data.Storage) {
	defer connection.Close()

	// Wrap the connection in a bufio.Reader for efficient reading
	// This also allows us to use our RESP parser which expects a bufio.Reader
	reader := bufio.NewReader(connection)

	for {
		// Parse the incoming RESP message into an array of strings
		// For example: ["ECHO", "hey"] or ["PING"]
		args, err := resp.ParseMessage(reader)
		if err != nil {
			fmt.Println("Error parsing message:", err.Error())
			return
		}

		// If no arguments, nothing to do
		if len(args) == 0 {
			continue
		}

		command := strings.ToUpper(args[0])

		// Handle different commands
		switch command {
		case "PING":
			// PING returns +PONG\r\n (simple string)
			connection.Write([]byte("+PONG\r\n"))
		case "ECHO":
			// ECHO returns the argument as a bulk string
			// Format: $<length>\r\n<argument>\r\n
			if len(args) < 2 {
				connection.Write([]byte("-ERR wrong number of arguments for 'echo' command\r\n"))
				continue
			}
			response := encodeBulkString(args[1])
			connection.Write([]byte(response))
		case "SET":
			// SET key value - stores a key-value pair
			setCmd := &cmd.SetCommand{}
			response, err := setCmd.Execute(storage, args)
			if err != nil {
				connection.Write([]byte(err.Error()))
				continue
			}
			connection.Write([]byte(response))
		case "GET":
			// GET key - retrieves a value by key
			getCmd := &cmd.GetCommand{}
			response, err := getCmd.Execute(storage, args)
			if err != nil {
				connection.Write([]byte(err.Error()))
				continue
			}
			connection.Write([]byte(response))
		case "TTL":
			// TTL key - returns remaining time to live in seconds
			ttlCmd := &cmd.TTLCommand{}
			response, err := ttlCmd.Execute(storage, args)
			if err != nil {
				connection.Write([]byte(err.Error()))
				continue
			}
			connection.Write([]byte(response))
		case "PTTL":
			// PTTL key - returns remaining time to live in milliseconds
			pttlCmd := &cmd.PTTLCommand{}
			response, err := pttlCmd.Execute(storage, args)
			if err != nil {
				connection.Write([]byte(err.Error()))
				continue
			}
			connection.Write([]byte(response))
		default:
			// Unknown command
			connection.Write([]byte("-ERR unknown command\r\n"))
		}
	}
}
