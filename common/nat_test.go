package common

import "testing"

func TestNATCompatible(t *testing.T) {
	cases := []struct {
		a, b    string
		sameLAN bool
		want    bool
	}{
		{NATClassOpen, NATClassOpen, false, true},
		{NATClassOpen, NATClassModerate, false, true},
		{NATClassOpen, NATClassStrict, false, true},
		{NATClassModerate, NATClassModerate, false, true},
		{NATClassStrict, NATClassStrict, false, false},
		{NATClassStrict, NATClassModerate, false, false},
		{NATClassModerate, NATClassStrict, false, false},
		{NATClassStrict, NATClassStrict, true, true},
		{NATClassStrict, NATClassModerate, true, true},
		{NATClassStrict, NATClassUnknown, false, true},
		{"", NATClassStrict, false, true},
		{NATClassUnknown, NATClassUnknown, false, true},
	}
	for _, tc := range cases {
		if got := NATCompatible(tc.a, tc.b, tc.sameLAN); got != tc.want {
			t.Errorf("NATCompatible(%q, %q, %v) = %v, want %v", tc.a, tc.b, tc.sameLAN, got, tc.want)
		}
	}
}

func TestMergeNATClass(t *testing.T) {
	if got := MergeNATClass("", NATClassModerate); got != NATClassModerate {
		t.Fatalf("got %q, want moderate", got)
	}
	if got := MergeNATClass(NATClassStrict, NATClassUnknown); got != NATClassStrict {
		t.Fatalf("unknown overwrote strict: %q", got)
	}
	if got := MergeNATClass(NATClassStrict, NATClassOpen); got != NATClassStrict {
		t.Fatalf("open overwrote strict: %q", got)
	}
	if got := MergeNATClass(NATClassOpen, NATClassStrict); got != NATClassStrict {
		t.Fatalf("strict did not upgrade open: %q", got)
	}
}
