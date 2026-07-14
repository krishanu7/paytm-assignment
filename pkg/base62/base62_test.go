package base62

import (
	"testing"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		name     string
		input    uint64
		expected string
	}{
		{"zero", 0, "0"},
		{"one", 1, "1"},
		{"ten", 10, "A"},
		{"last_single_char", 61, "z"},
		{"first_two_chars", 62, "10"},
		{"large_number", 999, "G7"},
		{"very_large_number", 1000000000, "15ftgG"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Encode(tt.input)
			if result != tt.expected {
				t.Errorf("Encode(%d) = %s, want %s", tt.input, result, tt.expected)
			}
		})
	}
}

func TestDecode(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expected  uint64
		wantError bool
	}{
		{"zero", "0", 0, false},
		{"one", "1", 1, false},
		{"ten", "A", 10, false},
		{"last_single_char", "z", 61, false},
		{"first_two_chars", "10", 62, false},
		{"large_number", "G7", 999, false},
		{"very_large_number", "15ftgG", 1000000000, false},
		{"invalid_chars", "15F-Gg", 0, true},
		{"empty_string", "", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Decode(tt.input)
			if (err != nil) != tt.wantError {
				t.Errorf("Decode(%s) error = %v, wantError %v", tt.input, err, tt.wantError)
				return
			}
			if result != tt.expected {
				t.Errorf("Decode(%s) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestRoundTrip(t *testing.T) {
	inputs := []uint64{0, 1, 61, 62, 100, 999, 1000000, 1234567890}
	
	for _, input := range inputs {
		encoded := Encode(input)
		decoded, err := Decode(encoded)
		if err != nil {
			t.Errorf("Roundtrip failed for %d: %v", input, err)
		}
		if decoded != input {
			t.Errorf("Roundtrip failed for %d: got %d", input, decoded)
		}
	}
}
