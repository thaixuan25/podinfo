package http

import "testing"

func TestCacheFormatCompatibility(t *testing.T) {
	cases := []struct {
		write, read string
		same, fails bool
	}{
		{"v1", "v1", true, false},
		{"v1", "expand", true, false},
		{"v1", "v2", true, false},
		{"v1", "strict", false, true},
		{"expand", "v1", true, false},
		{"v2", "v1", false, false}, // ban cu tra ve chuoi JSON, khong bao loi
		{"v2", "expand", true, false},
		{"v2", "v2", true, false},
		{"v2", "strict", true, false},
		{"strict", "v1", false, false},
	}
	for _, c := range cases {
		stored := encodeCacheValue(c.write, []byte("gia-tri-1"))
		got, err := decodeCacheValue(c.read, stored)
		if (err != nil) != c.fails {
			t.Errorf("%s -> %s: err = %v, want fails = %v", c.write, c.read, err, c.fails)
			continue
		}
		if !c.fails && (string(got) == "gia-tri-1") != c.same {
			t.Errorf("%s -> %s: got %q, same = %v", c.write, c.read, got, c.same)
		}
	}
}
