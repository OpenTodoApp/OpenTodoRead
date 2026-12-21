package server

import (
	"fmt"
	"testing"
	"time"
)

func TestLimiterIsNotResetBySprayingAddresses(t *testing.T) {
	l := limiter{every: time.Minute, most: 2}
	now := time.Unix(1_800_000_000, 0)
	l.allow("victim", now)
	l.allow("victim", now)
	for i := range limiterKeys + 50 {
		l.allow(fmt.Sprint("spray-", i), now)
	}
	if l.allow("victim", now) {
		t.Fatal("spraying other addresses reset the victim's limit")
	}
	// Once the windows close, new keys are welcome again.
	later := now.Add(2 * time.Minute)
	if !l.allow("someone new", later) || len(l.seen) > 1 {
		t.Fatalf("after the windows closed: %d keys kept", len(l.seen))
	}
}

func TestLimitsCountAnIPv6NetworkAsOne(t *testing.T) {
	for in, want := range map[string]string{
		"203.0.113.7":          "203.0.113.7",
		"2001:db8:1:2:aaaa::1": "2001:db8:1:2::/64",
		"2001:db8:1:2:bbbb::9": "2001:db8:1:2::/64",
		"::ffff:203.0.113.7":   "::ffff:203.0.113.7",
		"not an address":       "not an address",
	} {
		if got := network(in); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}
