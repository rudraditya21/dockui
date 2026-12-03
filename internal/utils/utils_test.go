package utils

import "testing"

func TestHumanBytes(t *testing.T) {
	tests := []struct {
		size int64
		want string
	}{
		{size: 0, want: "0B"},
		{size: 1023, want: "1023B"},
		{size: 1024, want: "1.0KiB"},
		{size: 1572864, want: "1.5MiB"},
	}

	for _, test := range tests {
		if got := HumanBytes(test.size); got != test.want {
			t.Errorf("HumanBytes(%d) = %q, want %q", test.size, got, test.want)
		}
	}
}
