package resp

import (
	"bufio"
	"strings"
	"testing"
)

// TestParseMessage tests the entry point parser
func TestParseMessage(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		want     []string
		wantErr  bool
	}{
		{
			name:    "ECHO command array",
			input:   "*2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n",
			want:    []string{"ECHO", "hey"},
			wantErr: false,
		},
		{
			name:    "PING command",
			input:   "*1\r\n$4\r\nPING\r\n",
			want:    []string{"PING"},
			wantErr: false,
		},
		{
			name:    "single bulk string",
			input:   "$5\r\nhello\r\n",
			want:    []string{"hello"},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bufio.NewReader(strings.NewReader(tt.input))
			got, err := ParseMessage(reader)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseMessage() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if len(got) != len(tt.want) {
					t.Errorf("ParseMessage() got %d elements, want %d", len(got), len(tt.want))
					return
				}
				for i := range tt.want {
					if got[i] != tt.want[i] {
						t.Errorf("ParseMessage() element[%d] = %v, want %v", i, got[i], tt.want[i])
					}
				}
			}
		})
	}
}

func TestParseArray(t *testing.T) {
	// Test: *2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n
	input := "*2\r\n$4\r\nECHO\r\n$3\r\nhey\r\n"
	reader := bufio.NewReader(strings.NewReader(input))

	result, err := parseArray(reader)
	if err != nil {
		t.Fatalf("parseArray failed: %v", err)
	}

	if len(result) != 2 {
		t.Errorf("expected 2 elements, got %d", len(result))
	}
	if result[0] != "ECHO" {
		t.Errorf("expected 'ECHO', got '%s'", result[0])
	}
	if result[1] != "hey" {
		t.Errorf("expected 'hey', got '%s'", result[1])
	}
}

func TestParseBulkString(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"simple", "$3\r\nhey\r\n", "hey"},
		{"empty", "$0\r\n\r\n", ""},
		{"longer", "$11\r\nhello world\r\n", "hello world"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := bufio.NewReader(strings.NewReader(tt.input))
			got, err := parseBulkString(reader)
			if err != nil {
				t.Fatalf("parseBulkString failed: %v", err)
			}
			if got != tt.want {
				t.Errorf("got '%s', want '%s'", got, tt.want)
			}
		})
	}
}
