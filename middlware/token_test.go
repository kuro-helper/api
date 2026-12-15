package middlware

import (
	"testing"
	"time"
)

func TestTokenExpired(t *testing.T) {
	expiresAt := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name      string
		expiresAt *time.Time
		now       time.Time
		want      bool
	}{
		{"no expiration", nil, expiresAt, false},
		{"before expiration", &expiresAt, expiresAt.Add(-time.Nanosecond), false},
		{"at expiration", &expiresAt, expiresAt, true},
		{"after expiration", &expiresAt, expiresAt.Add(time.Nanosecond), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tokenExpired(tc.expiresAt, tc.now); got != tc.want {
				t.Fatalf("tokenExpired() = %v, want %v", got, tc.want)
			}
		})
	}
}
