package middleware

import "testing"

func TestParseIPBlacklist(t *testing.T) {
	exact, nets := parseIPBlacklist(" 203.0.113.7, 10.0.0.0/8 ;2001:db8::/32 ,, 坏数据 1.1.1.1 ")
	if !exact["203.0.113.7"] || !exact["1.1.1.1"] {
		t.Fatalf("exact ips wrong: %#v", exact)
	}
	if len(nets) != 2 {
		t.Fatalf("want 2 cidr nets got %d", len(nets))
	}
	e2, _ := parseIPBlacklist("")
	if len(e2) != 0 {
		t.Fatal("empty should yield no rules")
	}
}

func TestIPBlocked(t *testing.T) {
	exact, nets := parseIPBlacklist("203.0.113.7,10.0.0.0/8")
	cases := map[string]bool{
		"203.0.113.7": true,
		"10.1.2.3":    true,
		"8.8.8.8":     false,
		"":            false,
		"not-an-ip":   false,
	}
	for ip, want := range cases {
		if got := ipBlocked(ip, exact, nets); got != want {
			t.Errorf("ipBlocked(%q)=%v want %v", ip, got, want)
		}
	}
}
