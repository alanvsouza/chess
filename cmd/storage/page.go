package storage

import (
	"encoding/binary"
)

type NodeType uint8

type PageID uint32

type Page struct {
	id    PageID
	data  [PageSize]byte
	dirty bool
}

func NewPage(pageId PageID) (page *Page) {
	page = &Page{
		id:    pageId,
		dirty: false,
	}
	for i := range PageSize {
		page.data[i] = 0
	}
	return
}

func (p *Page) InsertLeaf(key uint32, offset uint32, dm *DiskManager) error {
	pos, found := p.getPosition(key)
	if found {
		return ErrElementAlreadyIndexed
	}

	err := p.createSpaceAt(pos)
	if err != nil {
		if err == ErrPageFull {
			panic("not implemented yet")
		}
		return err
	}
	p.insertEntryAt(pos, key, offset)

	p.SetKeyCount(p.GetKeyCount() + 1)
	p.dirty = true

	return nil
}

func (p *Page) createSpaceAt(index int32) error {
	if p.GetKeyCount() >= MaxKeyCount {
		return ErrPageFull
	}
	startOffset := PageHeaderSize + (EntrySize * index)
	copy(p.data[startOffset+EntrySize:], p.data[startOffset:])
	return nil
}

func (p *Page) getPosition(key uint32) (int32, bool) {
	if p.GetKeyCount() == 0 {
		return 0, false
	}

	low, high := int32(0), int32(p.GetKeyCount()-1)

	found := false
	for low <= high {
		middle := (low + high) / 2
		middleKey := p.GetKeyAt(middle)
		if key > middleKey {
			low = middle + 1
		} else if key < middleKey {
			high = middle - 1
		} else {
			low = middle
			found = true
			break
		}
	}

	return low, found
}

func (p *Page) GetKeyAt(index int32) (key uint32) {
	entryOffset := PageHeaderSize + (index * EntrySize)
	entry := p.data[entryOffset : entryOffset+EntrySize]
	key = binary.BigEndian.Uint32(entry[:])
	return
}

func (p *Page) GetValueAt(index int32) (offset uint32) {
	entryOffset := PageHeaderSize + (index * EntrySize)
	entry := p.data[entryOffset : entryOffset+EntrySize]
	offset = binary.BigEndian.Uint32(entry[KeySize:])
	return
}

func (p *Page) insertEntryAt(index int32, key, offset uint32) {
	entry := [EntrySize]byte{}

	binary.BigEndian.PutUint32(entry[:], key)
	binary.BigEndian.PutUint32(entry[KeySize:], offset)

	startOffset := PageHeaderSize + (index * EntrySize)
	copy(p.data[startOffset:], entry[:])
}

// header operations
func (p *Page) GetKeyCount() int16 {
	return int16(binary.BigEndian.Uint16(p.data[OffsetKeyCount:]))
}

func (p *Page) SetKeyCount(keyCount int16) {
	binary.BigEndian.PutUint16(p.data[OffsetKeyCount:], uint16(keyCount))
}

func (p *Page) GetNodeType() NodeType {
	return NodeType(p.data[0])
}

func (p *Page) SetNodeType(nodeType NodeType) {
	p.data[0] = byte(nodeType)
}

func (p *Page) GetPreviousPage() uint32 {
	return binary.BigEndian.Uint32(p.data[OffsetPreviousID:])
}

func (p *Page) SetPreviousPage(previousPage uint32) {
	binary.BigEndian.PutUint32(p.data[OffsetPreviousID:], previousPage)
}

func (p *Page) GetNextPage() uint32 {
	return binary.BigEndian.Uint32(p.data[OffsetNextID:])
}

func (p *Page) SetNextPage(nextPage uint32) {
	binary.BigEndian.PutUint32(p.data[OffsetNextID:], nextPage)
}
