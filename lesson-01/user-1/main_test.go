package main

import "testing"

func TestFormatSize(t *testing.T) {
	tests := []struct {
		bytes int64
		want  string
	}{
		{0, "0.00 B"},
		{512, "512.00 B"},
		{1023, "1023.00 B"},
		{1024, "1.00 KB"},
		{1536, "1.50 KB"},
		{20480, "20.00 KB"},
		{1048576, "1.00 MB"},
		{3145728, "3.00 MB"},
		{1073741824, "1.00 GB"},
		{5368709120, "5.00 GB"},
		{1099511627776, "1024.00 GB"},
	}
	for _, tt := range tests {
		if got := formatSize(tt.bytes); got != tt.want {
			t.Errorf("formatSize(%d) = %q, want %q", tt.bytes, got, tt.want)
		}
	}
}
