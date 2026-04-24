package registry

import "testing"

func TestFormatInstalls(t *testing.T) {
	tests := []struct {
		count int
		want  string
	}{
		{0, ""},
		{-1, ""},
		{1, "1 install"},
		{2, "2 installs"},
		{10, "10 installs"},
		{999, "999 installs"},
		{1000, "1.0K installs"},
		{1500, "1.5K installs"},
		{9999, "10.0K installs"},
		{999999, "1000.0K installs"},
		{1_000_000, "1.0M installs"},
		{2_500_000, "2.5M installs"},
		{15_000_000, "15.0M installs"},
	}

	for _, tt := range tests {
		t.Run(string(rune('a'+tt.count%26)), func(t *testing.T) {
			got := FormatInstalls(tt.count)
			if got != tt.want {
				t.Errorf("FormatInstalls(%d) = %q, want %q", tt.count, got, tt.want)
			}
		})
	}
}
