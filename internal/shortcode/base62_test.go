package shortcode

import "testing"

func TestEncode(t *testing.T) {
	tests := []struct {
		value    int64
		expected string
	}{
		{value: 0, expected: "0"},
		{value: 1, expected: "1"},
		{value: 10, expected: "a"},
		{value: 61, expected: "Z"},
		{value: 62, expected: "10"},
		{value: 125, expected: "21"},
	}

	for _, test := range tests {
		result := Encode(test.value)
		if result != test.expected {
			t.Fatalf("expected %s, got %s", test.expected, result)
		}
	}
}
