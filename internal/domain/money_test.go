package domain

import "testing"

func TestParseAndFormatAmount(t *testing.T) {
	cases := []struct {
		in      string
		want    int64
		wantStr string
	}{
		{"0", 0, "0.00000"},
		{"1", 100000, "1.00000"},
		{"1.2", 120000, "1.20000"},
		{"1.23", 123000, "1.23000"},
		{"1.23456", 123456, "1.23456"},
	}

	for _, tc := range cases {
		got, err := ParseAmount(tc.in)
		if err != nil {
			t.Fatalf("ParseAmount(%q) unexpected error: %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("ParseAmount(%q) = %d, want %d", tc.in, got, tc.want)
		}
		if gotStr := FormatAmount(got); gotStr != tc.wantStr {
			t.Fatalf("FormatAmount(%d) = %q, want %q", got, gotStr, tc.wantStr)
		}
	}

	if _, err := ParseAmount("-1.0"); err == nil {
		t.Fatalf("expected error for negative amount")
	}

	if _, err := ParseAmount("1.234567"); err == nil {
		t.Fatalf("expected error for too many fractional digits")
	}
}


