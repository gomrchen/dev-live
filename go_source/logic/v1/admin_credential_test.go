package v1

import "testing"

func TestVerifyAdminCredential(t *testing.T) {
	cases := []struct {
		name                         string
		user, pass, expUser, expPass string
		want                         bool
	}{
		{"exact match", "admin", "secret", "admin", "secret", true},
		{"wrong password", "admin", "bad", "admin", "secret", false},
		{"wrong user", "root", "secret", "admin", "secret", false},
		{"empty both mismatch", "", "", "admin", "secret", false},
		{"different length", "admin", "secretlong", "admin", "secret", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := VerifyAdminCredential(c.user, c.pass, c.expUser, c.expPass); got != c.want {
				t.Fatalf("VerifyAdminCredential = %v, want %v", got, c.want)
			}
		})
	}
}
