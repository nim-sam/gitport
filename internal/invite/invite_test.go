package invite

import (
	"regexp"
	"testing"
)

func TestGenerateFormat(t *testing.T) {
	format := regexp.MustCompile(`^[` + alphabet + `]{4}-[` + alphabet + `]{4}$`)
	seen := map[string]bool{}

	for range 1000 {
		code, hash, err := Generate()
		if err != nil {
			t.Fatal(err)
		}
		if !format.MatchString(code) {
			t.Fatalf("code %q does not match XXXX-XXXX over the alphabet", code)
		}
		if hash != Hash(code) {
			t.Fatalf("returned hash differs from Hash(%q)", code)
		}
		if seen[code] {
			t.Fatalf("duplicate code %q in 1000 draws", code)
		}
		seen[code] = true
	}
}

func TestAlphabetSize(t *testing.T) {
	// 256 must be a multiple of the alphabet size for unbiased codes.
	if 256%len(alphabet) != 0 {
		t.Fatalf("alphabet has %d characters, want a divisor of 256", len(alphabet))
	}
}

func TestHashIgnoresSpelling(t *testing.T) {
	want := Hash("7F3K-Q9WM")
	for _, s := range []string{"7f3k-q9wm", "7F3KQ9WM", " 7F3K-Q9WM ", "invite-7F3K-Q9WM", "INVITE-7f3kq9wm"} {
		if got := Hash(s); got != want {
			t.Errorf("Hash(%q) differs from Hash(\"7F3K-Q9WM\")", s)
		}
	}
	if Hash("7F3K-Q9WN") == want {
		t.Error("different codes hash the same")
	}
}

func TestFromSSHUser(t *testing.T) {
	cases := []struct {
		user string
		code string
		ok   bool
	}{
		{"invite-7F3K-Q9WM", "7F3KQ9WM", true},
		{"Invite-7f3k-q9wm", "7F3KQ9WM", true},
		{"invite-7F3KQ9WM", "7F3KQ9WM", true},
		{"git", "", false},
		{"alice", "", false},
		{"invite-", "", false},
		{"invite-7F3K", "", false},
		{"invite-7F3K-Q9WM-XX", "", false},
	}
	for _, c := range cases {
		code, ok := FromSSHUser(c.user)
		if code != c.code || ok != c.ok {
			t.Errorf("FromSSHUser(%q) = %q, %v; want %q, %v", c.user, code, ok, c.code, c.ok)
		}
	}
}
