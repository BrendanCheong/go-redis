# Redis Server in Go

A Redis-compatible server implementation written entirely in Go for learning purposes. This project demonstrates how to build a Redis clone from scratch, understanding the Redis Serialization Protocol (RESP) and network programming concepts.

## Overview

This Redis server supports:
- **PING** - Returns PONG
- **ECHO** - Echoes back the provided argument
- **SET** - Store key-value pairs with optional expiry (PX, EX, EXAT, PXAT) and conditions (NX, XX)
- **GET** - Retrieve values by key
- **TTL** - Get remaining time to live in seconds
- **PTTL** - Get remaining time to live in milliseconds

## Architecture

```
├── app/
│   └── main.go          # TCP server and command dispatch
├── cmd/
│   ├── command.go       # Command interface
│   ├── set.go           # SET with expiry/conditional options
│   ├── get.go           # GET with lazy expiration
│   ├── ttl.go           # TTL command
│   └── pttl.go          # PTTL command
├── data/
│   ├── storage.go       # Storage interface
│   └── memory.go        # In-memory storage with expiry maps
├── resp/
│   ├── resp.go          # RESP protocol parser
│   ├── encoder.go       # RESP response encoding
│   └── *_test.go        # Comprehensive tests
└── your_program.sh      # Entry point script
```

## Commands

### SET

Store a key-value pair with optional expiry and conditions:

```bash
SET key value                    # Basic set
SET key value PX 100            # Expire in 100ms
SET key value EX 10              # Expire in 10 seconds
SET key value NX                 # Only set if key doesn't exist
SET key value XX                 # Only set if key exists
SET key value EX 10 NX           # Combined: expire + condition
```

### GET

Retrieve a value by key. Returns `(nil)` if the key doesn't exist or has expired.

### TTL / PTTL

Get remaining time to live:
- `TTL key` - Returns seconds (or -1 if no expiry, -2 if key doesn't exist)
- `PTTL key` - Returns milliseconds (or -1 if no expiry, -2 if key doesn't exist)

## Running

```bash
./your_program.sh

# In another terminal:
redis-cli PING
redis-cli SET foo bar
redis-cli GET foo
redis-cli SET foo bar PX 100
redis-cli TTL foo
```

## Running Tests

```bash
go test ./...
```
