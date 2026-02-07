package resp

// Encodes a RESP simple string: "+<s>\r\n"
// Example: "OK" becomes "+OK\r\n"
func EncodeSimpleString(s string) string

// Encodes a  RESP bulk string: "$<length>\r\n<data>\r\n"
// Example: "hello" becomes "$5\r\nhello\r\n"
// Example: "" (empty string) becomes "$0\r\n\r\n"
func EncodeBulkString(s string) string

// Encodes a RESP array of bulk strings: "*<numElements>\r\n$<length1>\r\n<data1>\r\n..."
// Example: []string{"ECHO", "hey"} becomes "*2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n"
func EncodeArray(elements []string) string

// Encodes a RESP null bulk string: "$-1\r\n"
// Example: null becomes "$-1\r\n"
func EncodeNullBulkString() string
