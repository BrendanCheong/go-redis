package resp

import (
	"testing"
)

func TestEncodeSimpleString(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "OK response",
			input: "OK",
			want:  "+OK\r\n",
		},
		{
			name:  "PONG response",
			input: "PONG",
			want:  "+PONG\r\n",
		},
		{
			name:  "simple message",
			input: "hello",
			want:  "+hello\r\n",
		},
		{
			name:  "empty string",
			input: "",
			want:  "+\r\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EncodeSimpleString(tt.input)
			if got != tt.want {
				t.Errorf("EncodeSimpleString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestEncodeBulkString(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "simple string",
			input: "bar",
			want:  "$3\r\nbar\r\n",
		},
		{
			name:  "empty string",
			input: "",
			want:  "$0\r\n\r\n",
		},
		{
			name:  "longer string",
			input: "hello world",
			want:  "$11\r\nhello world\r\n",
		},
		{
			name:  "single character",
			input: "x",
			want:  "$1\r\nx\r\n",
		},
		{
			name:  "string with numbers",
			input: "12345",
			want:  "$5\r\n12345\r\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EncodeBulkString(tt.input)
			if got != tt.want {
				t.Errorf("EncodeBulkString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestEncodeNullBulkString(t *testing.T) {
	got := EncodeNullBulkString()
	want := "$-1\r\n"

	if got != want {
		t.Errorf("EncodeNullBulkString() = %q, want %q", got, want)
	}
}

func TestEncodeArray(t *testing.T) {
	tests := []struct {
		name   string
		input  []string
		want   string
	}{
		{
			name:  "ECHO command array",
			input: []string{"ECHO", "hey"},
			want:  "*2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n",
		},
		{
			name:  "SET command array",
			input: []string{"SET", "foo", "bar"},
			want:  "*3\r\n$3\r\nSET\r\n$3\r\nfoo\r\n$3\r\nbar\r\n",
		},
		{
			name:  "single element",
			input: []string{"PING"},
			want:  "*1\r\n$4\r\nPING\r\n",
		},
		{
			name:  "empty array",
			input: []string{},
			want:  "*0\r\n",
		},
		{
			name:  "array with empty string",
			input: []string{"GET", ""},
			want:  "*2\r\n$3\r\nGET\r\n$0\r\n\r\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EncodeArray(tt.input)
			if got != tt.want {
				t.Errorf("EncodeArray() = %q, want %q", got, tt.want)
			}
		})
	}
}
