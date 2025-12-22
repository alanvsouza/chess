package storage

const (
	PageSize       = 4096
	PageHeaderSize = 16
	BodySize       = PageSize - PageHeaderSize

	KeySize   = 4
	ValueSize = 8
	EntrySize = KeySize + ValueSize

	// page header offsets
	OffsetNodeType   = 0
	OffsetKeyCount   = 1
	OffsetPreviousID = 3
	OffsetNextID     = 7
	OffsetKeys       = 16

	MaxKeyCount = BodySize / EntrySize
)

const (
	LeafNode NodeType = iota
	InternalNode
)
