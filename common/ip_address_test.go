package common

import (
	"bytes"
	"testing"
)

func ipv4Int32(a, b, c, d byte) int32 {
	v := uint32(a)<<24 | uint32(b)<<16 | uint32(c)<<8 | uint32(d)
	return int32(v)
}

func TestIPFormatToIntAndBytes(t *testing.T) {
	tests := []struct {
		name      string
		in        string
		wantIP    int32
		wantPort  uint16
		wantBytes []byte
	}{
		{
			name:      "ipv4 with port",
			in:        "192.168.1.2:27900",
			wantIP:    ipv4Int32(192, 168, 1, 2),
			wantPort:  27900,
			wantBytes: []byte{192, 168, 1, 2},
		},
		{
			name:      "ipv4 without port",
			in:        "198.51.100.7",
			wantIP:    ipv4Int32(198, 51, 100, 7),
			wantPort:  0,
			wantBytes: []byte{198, 51, 100, 7},
		},
		{
			name:      "ipv4-mapped ipv6 with port",
			in:        "[::ffff:203.0.113.5]:40000",
			wantIP:    ipv4Int32(203, 0, 113, 5),
			wantPort:  40000,
			wantBytes: []byte{203, 0, 113, 5},
		},
		{
			name:      "ipv4-mapped ipv6 without port",
			in:        "::ffff:203.0.113.5",
			wantIP:    ipv4Int32(203, 0, 113, 5),
			wantPort:  0,
			wantBytes: []byte{203, 0, 113, 5},
		},
		{
			name:      "pure ipv6 loopback with port",
			in:        "[::1]:27900",
			wantIP:    0,
			wantPort:  27900,
			wantBytes: []byte{0, 0, 0, 0},
		},
		{
			name:      "pure ipv6 loopback without port",
			in:        "::1",
			wantIP:    0,
			wantPort:  0,
			wantBytes: []byte{0, 0, 0, 0},
		},
		{
			name:      "pure ipv6 global with port",
			in:        "[2001:db8::1]:8080",
			wantIP:    0,
			wantPort:  8080,
			wantBytes: []byte{0, 0, 0, 0},
		},
		{
			name:      "pure ipv6 global without port",
			in:        "2001:db8::1",
			wantIP:    0,
			wantPort:  0,
			wantBytes: []byte{0, 0, 0, 0},
		},
		{
			name:      "empty string",
			in:        "",
			wantIP:    0,
			wantPort:  0,
			wantBytes: []byte{0, 0, 0, 0},
		},
		{
			name:      "malformed string",
			in:        "not-an-ip:notaport",
			wantIP:    0,
			wantPort:  0,
			wantBytes: []byte{0, 0, 0, 0},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotIP, gotPort := IPFormatToInt(tc.in)
			if gotIP != tc.wantIP || gotPort != tc.wantPort {
				t.Fatalf("IPFormatToInt(%q) = (%d, %d), want (%d, %d)", tc.in, gotIP, gotPort, tc.wantIP, tc.wantPort)
			}
			gotBytes := IPFormatBytes(tc.in)
			if !bytes.Equal(gotBytes, tc.wantBytes) {
				t.Fatalf("IPFormatBytes(%q) = %v, want %v", tc.in, gotBytes, tc.wantBytes)
			}
		})
	}
}
