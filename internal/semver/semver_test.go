package semver

import "testing"

func TestValid(t *testing.T) {
	tests := []struct {
		v    string
		want bool
	}{
		{"0.1.0", true},
		{"1.2.3", true},
		{"v1.2.3", false},
		{"1.2", false},
		{"1.2.3-beta.1", true},
		{"", false},
	}
	for _, tt := range tests {
		if got := Valid(tt.v); got != tt.want {
			t.Errorf("Valid(%q) = %v, want %v", tt.v, got, tt.want)
		}
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.0", 0},
		{"1.0.1", "1.0.0", 1},
		{"1.0.0", "1.0.1", -1},
		{"2.0.0", "1.99.99", 1},
		{"1.10.0", "1.9.9", 1},
		{"1.0.0-beta", "1.0.0", -1},
	}
	for _, tt := range tests {
		if got := Compare(tt.a, tt.b); got != tt.want {
			t.Errorf("Compare(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestMatches(t *testing.T) {
	tests := []struct {
		version, constraint string
		want                bool
		wantErr             bool
	}{
		{"0.1.0", ">=0.1.0", true, false},
		{"0.0.9", ">=0.1.0", false, false},
		{"1.2.3", ">=1.0.0 <2.0.0", true, false},
		{"2.0.0", ">=1.0.0 <2.0.0", false, false},
		{"1.2.3", "1.2.3", true, false},
		{"1.2.4", "1.2.3", false, false},
		{"1.2.3", "=1.2.3", true, false},
		{"1.2.3", "", true, false},
		{"1.2.3", ">=bogus", false, true},
	}
	for _, tt := range tests {
		got, err := Matches(tt.version, tt.constraint)
		if (err != nil) != tt.wantErr {
			t.Errorf("Matches(%q, %q) error = %v, wantErr %v", tt.version, tt.constraint, err, tt.wantErr)
			continue
		}
		if got != tt.want {
			t.Errorf("Matches(%q, %q) = %v, want %v", tt.version, tt.constraint, got, tt.want)
		}
	}
}
