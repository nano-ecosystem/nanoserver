package room

import "testing"

func TestNext(t *testing.T) {
	var manager numberManager
	var attempts int
	got := manager.next(func(candidate string) bool {
		attempts++
		if len(candidate) != roomNoLen {
			t.Fatalf("invalid room number length: %q", candidate)
		}
		for _, digit := range candidate {
			if digit < '0' || digit > '9' {
				t.Fatalf("non-numeric room number %q", candidate)
			}
		}
		return attempts == 1
	})
	if attempts != 2 || len(got) != roomNoLen {
		t.Fatalf("got %q after %d attempts, want one collision then success", got, attempts)
	}
}
