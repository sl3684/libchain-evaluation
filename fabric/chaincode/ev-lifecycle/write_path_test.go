package main

import "testing"

func TestUniqueNanosKeepsMillisecondsAndSeparatesTransactions(t *testing.T) {
	const ms = 123_000_000 // .123 s, as a client SDK with millisecond resolution sets it
	a := uniqueNanos(ms, "tx-a")
	b := uniqueNanos(ms, "tx-b")
	if a == b {
		t.Fatalf("two transactions in the same millisecond got the same value %d", a)
	}
	for _, v := range []int32{a, b, uniqueNanos(ms+456_789, "tx-a")} {
		if v/1_000_000 != 123 {
			t.Errorf("millisecond part changed: %d", v)
		}
		if v < 0 || v > 999_999_999 {
			t.Errorf("out of range: %d", v)
		}
	}
	if uniqueNanos(ms, "tx-a") != a {
		t.Error("not deterministic for the same transaction ID")
	}
}
