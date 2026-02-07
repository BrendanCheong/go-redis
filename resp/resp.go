package resp

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
)

// parseBulkString parses a RESP bulk string: $<length>\r\n<data>\r\n
// Example: $4\r\nhey\r\n -> returns "hey"
// Example: $0\r\n\r\n -> returns "" (empty string)
func parseBulkString(reader *bufio.Reader) (string, error) {
	// Step 1: Read the type marker '$'
	// ReadByte reads exactly one byte from the reader
	typeMarker, err := reader.ReadByte()
	if err != nil {
		return "", fmt.Errorf("failed to read type marker: %w", err)
	}

	// Verify it's actually a bulk string (must start with '$')
	if typeMarker != '$' {
		return "", fmt.Errorf("expected bulk string type '$', got '%c'", typeMarker)
	}

	// Step 2: Read the length (everything up to \r\n)
	// ReadString reads until the delimiter and returns the string WITHOUT the delimiter
	lengthStr, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("failed to read length: %w", err)
	}

	// Trim the \r\n from the end to get just the number
	// "4\r\n" -> "4"
	lengthStr = lengthStr[:len(lengthStr)-2]

	// Step 3: Convert the length string to an integer
	length, err := strconv.Atoi(lengthStr)
	if err != nil {
		return "", fmt.Errorf("invalid length '%s': %w", lengthStr, err)
	}

	// Special case: length of -1 means null (we'll handle this as empty string for now)
	// In Redis, $-1\r\n represents a null value
	if length == -1 {
		return "", nil
	}

	// Step 4: Read exactly 'length' bytes of data
	// We allocate a byte slice of the exact size we need
	data := make([]byte, length)
	// ReadFull reads exactly len(data) bytes - it keeps reading until the buffer is full
	_, err = reader.Read(data)
	if err != nil {
		return "", fmt.Errorf("failed to read data: %w", err)
	}

	// Step 5: Read and discard the trailing \r\n
	// After the data, there's always a \r\n that we need to consume
	trailer := make([]byte, 2)
	_, err = reader.Read(trailer)
	if err != nil {
		return "", fmt.Errorf("failed to read trailer: %w", err)
	}

	// Verify the trailer is actually \r\n
	if trailer[0] != '\r' || trailer[1] != '\n' {
		return "", errors.New("missing \\r\\n after bulk string data")
	}

	return string(data), nil
}

// parseArray parses a RESP array: *<count>\r\n<element1><element2>...
// Example: *2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n -> returns ["ECHO", "hey"]
func parseArray(reader *bufio.Reader) ([]string, error) {
	// Step 1: Read the type marker '*'
	typeMarker, err := reader.ReadByte()
	if err != nil {
		return nil, fmt.Errorf("failed to read type marker: %w", err)
	}

	// Verify it's actually an array (must start with '*')
	if typeMarker != '*' {
		return nil, fmt.Errorf("expected array type '*', got '%c'", typeMarker)
	}

	// Step 2: Read the count (everything up to \r\n)
	countStr, err := reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("failed to read count: %w", err)
	}

	// Trim the \r\n from the end to get just the number
	countStr = countStr[:len(countStr)-2]

	// Step 3: Convert the count string to an integer
	count, err := strconv.Atoi(countStr)
	if err != nil {
		return nil, fmt.Errorf("invalid count '%s': %w", countStr, err)
	}

	// Step 4: Parse each element in the array
	// Most Redis commands send arrays of bulk strings
	result := make([]string, 0, count)
	for i := 0; i < count; i++ {
		element, err := parseBulkString(reader)
		if err != nil {
			return nil, fmt.Errorf("failed to parse element %d: %w", i, err)
		}
		result = append(result, element)
	}

	return result, nil
}

// ParseMessage is the entry point for parsing RESP messages.
// It reads the first byte to determine the type and dispatches to the appropriate parser.
// Currently only supports arrays (which is what Redis commands use).
func ParseMessage(reader *bufio.Reader) ([]string, error) {
	// Peek at the first byte without consuming it
	// This lets us decide what parser to use
	firstByte, err := reader.Peek(1)
	if err != nil {
		return nil, fmt.Errorf("failed to peek at message type: %w", err)
	}

	switch firstByte[0] {
	case '*':
		// Array - this is what Redis commands use
		return parseArray(reader)
	case '$':
		// Single bulk string
		s, err := parseBulkString(reader)
		return []string{s}, err
	default:
		return nil, fmt.Errorf("unsupported message type: %c", firstByte[0])
	}
}
