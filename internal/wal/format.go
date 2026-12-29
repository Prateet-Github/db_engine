package wal

const (
	Magic         uint32 = 0x444F4F4D
	Version       uint16 = 1
	HeaderSize           = 16
	RecordHdrSize        = 9 // length(4) + crc32(4) + type(1)
	RecordPut     uint8  = 1
	RecordTomb    uint8  = 2
)
