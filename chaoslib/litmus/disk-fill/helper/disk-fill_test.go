package helper

import "testing"

func TestFillPath(t *testing.T) {
	tests := []struct {
		name    string
		hasHome bool
		want    string
	}{
		{name: "container with /home", hasHome: true, want: "/proc/42/root/home/diskfill"},
		{name: "container without /home (scratch, distroless)", hasHome: false, want: "/proc/42/root/diskfill"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var asked string
			got := fillPath(42, func(path string) bool {
				asked = path
				return tt.hasHome
			})
			if asked != "/proc/42/root/home" {
				t.Errorf("fillPath checked %q, want /proc/42/root/home", asked)
			}
			if got != tt.want {
				t.Errorf("fillPath() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSizeGiven(t *testing.T) {
	tests := []struct {
		value string
		want  bool
	}{
		{value: "", want: false},
		{value: "0", want: false},
		{value: "-5", want: false},
		{value: "abc", want: false},
		{value: "500", want: true},
		{value: " 256 ", want: true},
	}
	for _, tt := range tests {
		if got := sizeGiven(tt.value); got != tt.want {
			t.Errorf("sizeGiven(%q) = %v, want %v", tt.value, got, tt.want)
		}
	}
}
