package resp

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
)

// parseBulkString parses a RESP bulk string from the reader.
// A bulk string has the format: $<length>\r\n<data>\r\n
//
// Example: "$3\r\nhey\r\n" returns "hey".
// Example: "$0\r\n\r\n" returns "" (empty string).
func parseBulkString(reader *bufio.Reader) (string, error) {
	// Read type marker, verify its a bulk string, starting with '$'
	typeMarker, err := reader.ReadByte()
	if err != nil {
		return "", fmt.Errorf("failed to read type marker: %w", err)
	}

	if typeMarker != '$' {
		return "", fmt.Errorf("expected bulk string type '$', got '%c'", typeMarker)
	}

	// Read the <length>
	lengthStr, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("failed to read length: %w", err)
	}
	// trim the string to extract the length number
	lengthStr = lengthStr[:len(lengthStr)-2]

	// convert string to number
	lengthNum, err := strconv.Atoi(lengthStr)
	if err != nil {
		return "", fmt.Errorf("invalid length '%s': %w", lengthStr, err)
	}

	// edge case: length of -1 means null
	if lengthNum == -1 {
		return "", nil
	}

	// read bytes of data based off length
	buffer := make([]byte, lengthNum)
	_, err = reader.Read(buffer)
	if err != nil {
		return "", fmt.Errorf("failed to read data: %w", err)
	}
	// discard trailing `\r\n`
	trailer := make([]byte, 2)
	_, err = reader.Read(trailer)
	if err != nil {
		return "", fmt.Errorf("failed to read trailer: %w", err)
	}

	// verify length of trailer is `\r\n`
	if trailer[0] != '\r' || trailer[1] != '\n' {
		return "", errors.New("missing \\r\\n after bulk string data")
	}

	return string(buffer), nil

}

// parseArray parses a RESP array: *<count>\r\n<element1><element2>...
// Example: *2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n -> returns ["ECHO", "hey"]
func parseArray(reader *bufio.Reader) ([]string, error) {
	// Read the type marker '*'
	typeMarker, err := reader.ReadByte()
	if err != nil {
		return nil, fmt.Errorf("failed to read type marker: %w", err)
	}

	if typeMarker != '*' {
		return nil, fmt.Errorf("expected array type '*', got '%c'", typeMarker)
	}

	// Read the count (everything up to \r\n)
	countStr, err := reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("failed to read count: %w", err)
	}

	// Trim the \r\n from the end to get just the number
	countStr = countStr[:len(countStr)-2]

	// convert the string to number
	count, err := strconv.Atoi(countStr)
	if err != nil {
		return nil, fmt.Errorf("invalid count '%s': %w", countStr, err)
	}

	// Parse each element in the given array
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
		// Array - '*'
		return parseArray(reader)
	case '$':
		// Single bulk string - '$'
		s, err := parseBulkString(reader)
		return []string{s}, err
	default:
		return nil, fmt.Errorf("unsupported message type: %c", firstByte[0])
	}
}
