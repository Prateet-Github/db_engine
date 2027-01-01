package model

import (
	"bytes"
	"testing"
)

func TestEncodeKeyOrder(t *testing.T) {
	pk := PartitionKey("tenant-1")

	ascA, err := EncodeKey(pk, ClusteringKey{
		Parts:  [][]byte{[]byte("2026-01-01")},
		Orders: []Order{OrderAsc},
	}, "latency")
	if err != nil {
		t.Fatal(err)
	}

	ascB, err := EncodeKey(pk, ClusteringKey{
		Parts:  [][]byte{[]byte("2026-01-02")},
		Orders: []Order{OrderAsc},
	}, "latency")
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Compare(ascA, ascB) >= 0 {
		t.Fatalf("expected ascA < ascB")
	}

	descA, err := EncodeKey(pk, ClusteringKey{
		Parts:  [][]byte{[]byte("2026-01-01")},
		Orders: []Order{OrderDesc},
	}, "latency")
	if err != nil {
		t.Fatal(err)
	}

	descB, err := EncodeKey(pk, ClusteringKey{
		Parts:  [][]byte{[]byte("2026-01-02")},
		Orders: []Order{OrderDesc},
	}, "latency")
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Compare(descA, descB) <= 0 {
		t.Fatalf("expected descA > descB for DESC ordering")
	}
}

func TestCompareVersionTieBreaks(t *testing.T) {
	if got := CompareVersion(200, false, []byte("a"), 100, true, []byte("z")); got <= 0 {
		t.Fatalf("expected higher timestamp to win, got %d", got)
	}
	if got := CompareVersion(100, true, nil, 100, false, []byte("val")); got <= 0 {
		t.Fatalf("expected tombstone to win tie, got %d", got)
	}
	if got := CompareVersion(100, false, []byte("b"), 100, false, []byte("a")); got <= 0 {
		t.Fatalf("expected larger value bytes to win tie, got %d", got)
	}
}

func TestNextTimestampMonotonic(t *testing.T) {
	if got := NextTimestamp(500, 1000); got != 1001 {
		t.Fatalf("expected 1001, got %d", got)
	}
	if got := NextTimestamp(2000, 1000); got != 2000 {
		t.Fatalf("expected 2000, got %d", got)
	}
}
