package t2

import "testing"

func TestParseBridgeTrain(t *testing.T) {
	cases := []struct {
		build, rom string
		want       int
	}{
		{"22P6105", "", 22},
		{"24P6005", "", 24},
		{"", "2075.140.4.0.0 (iBridge: 23.16.10306.0.0,0)", 23},
		{"", "22.16.15391.0.0,0", 22},
	}
	for _, c := range cases {
		got := ParseBridgeTrain(c.build, c.rom)
		if got == nil || *got != c.want {
			t.Fatalf("%q %q: want %d got %v", c.build, c.rom, c.want, got)
		}
	}
	if ParseBridgeTrain("unknown", "none") != nil {
		t.Fatal("expected nil")
	}
}