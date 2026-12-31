package model

import (
	"bytes"
	"encoding/binary"
	"errors"
)

var (
	ErrInvalidEncoding = errors.New("model: invalid encoded key")
	ErrOrderMismatch   = errors.New("model: clustering parts and orders length mismatch")
)

type Order uint8

const (
	OrderAsc  Order = 1
	OrderDesc Order = 2
)

type TombstoneKind uint8

const (
	TombstoneNone TombstoneKind = iota
	TombstoneCell
	TombstoneRow
	TombstoneRange
)

type PartitionKey []byte

type ClusteringKey struct {
	Parts  [][]byte
	Orders []Order
}

type Cell struct {
	PK        PartitionKey
	CK        ClusteringKey
	Column    string
	Value     []byte
	Timestamp int64
	TTLSec    uint32
}

type Tombstone struct {
	Kind      TombstoneKind
	PK        PartitionKey
	CK        ClusteringKey
	EndCK     ClusteringKey
	Column    string
	Timestamp int64
}

type Entry struct {
	PK        PartitionKey
	CK        ClusteringKey
	Column    string
	Value     []byte
	Timestamp int64
	TTLSec    uint32
	Tombstone TombstoneKind
}

func (e Entry) IsTombstone() bool {
	return e.Tombstone != TombstoneNone
}

// EncodeKey encodes (PK, CK, column) into a byte-comparable key.
func EncodeKey(pk PartitionKey, ck ClusteringKey, column string) ([]byte, error) {
	if len(ck.Parts) != len(ck.Orders) {
		return nil, ErrOrderMismatch
	}

	size := 4 + len(pk) + 4 + 4 + len(column)
	for _, p := range ck.Parts {
		size += 1 + 4 + len(p)
	}

	buf := make([]byte, 0, size)
	var u32 [4]byte

	binary.BigEndian.PutUint32(u32[:], uint32(len(pk)))
	buf = append(buf, u32[:]...)
	buf = append(buf, pk...)

	binary.BigEndian.PutUint32(u32[:], uint32(len(ck.Parts)))
	buf = append(buf, u32[:]...)

	for i, part := range ck.Parts {
		order := ck.Orders[i]
		if order != OrderAsc && order != OrderDesc {
			return nil, ErrInvalidEncoding
		}
		buf = append(buf, byte(order))

		plen := uint32(len(part))
		if order == OrderDesc {
			binary.BigEndian.PutUint32(u32[:], ^plen)
			buf = append(buf, u32[:]...)
			for _, b := range part {
				buf = append(buf, ^b)
			}
		} else {
			binary.BigEndian.PutUint32(u32[:], plen)
			buf = append(buf, u32[:]...)
			buf = append(buf, part...)
		}
	}

	binary.BigEndian.PutUint32(u32[:], uint32(len(column)))
	buf = append(buf, u32[:]...)
	buf = append(buf, column...)

	return buf, nil
}

func CompareVersion(tsA int64, tombA bool, valA []byte, tsB int64, tombB bool, valB []byte) int {
	if tsA != tsB {
		if tsA > tsB {
			return 1
		}
		return -1
	}
	if tombA != tombB {
		if tombA {
			return 1
		}
		return -1
	}
	return bytes.Compare(valA, valB)
}

func NextTimestamp(wallMicros, lastMicros int64) int64 {
	if wallMicros > lastMicros {
		return wallMicros
	}
	return lastMicros + 1
}
