package resp

import (
	"strconv"
	"strings"
)

// Encodes a RESP simple string: "+<s>\r\n"
// Example: "OK" becomes "+OK\r\n"
func EncodeSimpleString(s string) string {
	encodedString := []string{"+", s, "\r\n"}
	return strings.Join(encodedString, "")
}

// Encodes a  RESP bulk string: "$<length>\r\n<data>\r\n"
// Example: "hello" becomes "$5\r\nhello\r\n"
// Example: "" (empty string) becomes "$0\r\n\r\n"
func EncodeBulkString(s string) string {
	length := len(s)
	encodedString := []string{"$", strconv.Itoa(length), "\r\n", s, "\r\n"}
	return strings.Join(encodedString, "")
}

// Encodes a RESP array of bulk strings: "*<numElements>\r\n$<length1>\r\n<data1>\r\n..."
// Example: []string{"ECHO", "hey"} becomes "*2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n"
func EncodeArray(elements []string) string {
	numberOfElements := len(elements)
	encodedParts := []string{"*", strconv.Itoa(numberOfElements), "\r\n"}
	for _, string := range elements {
		bulkString := EncodeBulkString(string)
		encodedParts = append(encodedParts, bulkString)
	}
	return strings.Join(encodedParts, "")
}

// Encodes a RESP null bulk string: "$-1\r\n"
// Example: null becomes "$-1\r\n"
func EncodeNullBulkString() string {
	return "$-1\r\n"
}

// Encodes a RESP integer: ":<number>\r\n"
// Example: 42 becomes ":42\r\n"
// Example: -2 becomes ":-2\r\n"
func EncodeInteger(n int64) string {
	return ":" + strconv.FormatInt(n, 10) + "\r\n"
}
