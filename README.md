# Redis Server in Go

A Redis-compatible server implementation written entirely in Go for learning purposes. This project demonstrates how to build a Redis clone from scratch, understanding the Redis Serialization Protocol (RESP) and network programming concepts.

## Overview

This Redis server supports:
- **PING** - Returns PONG
- **ECHO** - Echoes back the provided argument

## Architecture

The project is structured to teach fundamental concepts:

```
├── app/
│   └── main.go          # TCP server and connection handling
├── resp/
│   ├── resp.go          # RESP protocol parser
│   └── resp_test.go     # Unit tests
└── your_program.sh      # Entry point script
```

## Running the Server

```bash
# Build and run the server
./your_program.sh

# Test with redis-cli
redis-cli PING                    # Returns: PONG
redis-cli ECHO hello world        # Returns: "hello world"
```

## RESP Protocol

The Redis Serialization Protocol (RESP) is how clients and servers communicate. This project includes a full parser that handles:

- **Bulk Strings** (`$4\r\ntest\r\n`) - String data with length prefix
- **Arrays** (`*2\r\n$4\r\ntest\r\n$1\r\nx\r\n`) - Collections of values
- **Simple Strings** (`+OK\r\n`) - Simple responses

### Example

When you run `redis-cli ECHO hey`, the client sends:
```
*2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n
```

This represents an array with two elements: `["ECHO", "hey"]`

The server responds with:
```
$3\r\nhey\r\n
```

A bulk string containing "hey".

## Learning Objectives

Building this project teaches:
- **TCP Network Programming** - Using `net.Listen` and connection handling
- **Protocol Parsing** - Understanding and implementing RESP
- **Buffered I/O** - Using `bufio.Reader` for efficient stream processing
- **Command Pattern** - Extensible command handling architecture

## Running Tests

```bash
# Run all tests
go test ./...

# Run with verbose output
go test -v ./resp/...
```

## Roadmap

Future commands to implement:
- [ ] GET - Retrieve values
- [ ] SET - Store key-value pairs
- [ ] CONFIG - Server configuration
- [ ] KEYS - List all keys
- [ ] And more...
