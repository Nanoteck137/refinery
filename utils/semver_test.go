package utils

import "testing"

func TestParseSemver(t *testing.T) {
	tests := []struct {
		value string
		want  string
		ok    bool
	}{
		{value: "0.20.0", want: "0.20.0", ok: true},
		{value: "v1.2.3", want: "1.2.3", ok: true},
		{value: "10.0.42", want: "10.0.42", ok: true},
		{value: "1.2", ok: false},
		{value: "1.2.3.4", ok: false},
		{value: "1.2.x", ok: false},
		{value: "", ok: false},
	}

	for _, test := range tests {
		t.Run(test.value, func(t *testing.T) {
			got, ok := ParseSemver(test.value)
			if ok != test.ok {
				t.Fatalf("ok = %v, want %v", ok, test.ok)
			}

			if ok && got.String() != test.want {
				t.Fatalf("version = %q, want %q", got.String(), test.want)
			}
		})
	}
}

func TestCompareSemver(t *testing.T) {
	a, ok := ParseSemver("1.2.3")
	if !ok {
		t.Fatal("parse a")
	}
	b, ok := ParseSemver("1.2.4")
	if !ok {
		t.Fatal("parse b")
	}

	if CompareSemver(a, b) != -1 {
		t.Fatal("expected a < b")
	}
	if CompareSemver(b, a) != 1 {
		t.Fatal("expected b > a")
	}
	if CompareSemver(a, a) != 0 {
		t.Fatal("expected a == a")
	}
}
