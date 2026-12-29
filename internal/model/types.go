package model

type Kind uint8

const (
	KindPut Kind = iota + 1
	KindTombstone
)

type Order uint8

const (
	OrderAsc Order = iota + 1
	OrderDesc
)

type PartitionKey []byte

type ClusteringKey struct {
	Parts [][]byte
	Order []Order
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
	PK        PartitionKey
	CK        ClusteringKey // empty for partition/row-level as needed
	Column    string
	Timestamp int64
}
