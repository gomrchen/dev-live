package v1

import "testing"

func TestCalcPayout(t *testing.T) {
	cases := []struct {
		name   string
		amount uint64
		odds   uint64
		want   uint64
	}{
		{"odds200", 100, 200, 200},
		{"odds150", 100, 150, 150},
		{"odds100", 100, 100, 100},
		{"zero odds", 100, 0, 0},
		{"round down", 3, 150, 4},
		{"min one cent", 1, 50, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := calcPayout(c.amount, c.odds); got != c.want {
				t.Fatalf("calcPayout(%d,%d)=%d want %d", c.amount, c.odds, got, c.want)
			}
		})
	}
}
