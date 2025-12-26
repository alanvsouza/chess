package storage

import (
	"encoding/binary"
	"errors"
	"fmt"
)

type InternalNode struct {
	p *Page
}

func NewInternalNode(p *Page) *InternalNode {
	if p.GetNodeType() != InternalNodeType {
		panic("interpreting leaf as internal node")
	}
	return &InternalNode{
		p: p,
	}
}

func (i *InternalNode) GetChildPageIdByKey(key uint32) (PageID, error) {
	low, high := int32(0), int32(i.p.GetEntryCount())

	for low < high {
		middle := (low + high) / 2
		middleKey, err := i.getSeparatorAt(middle)
		if err != nil {
			return 0, fmt.Errorf("failed to look up childPage: %w", err)
		}

		if key > middleKey {
			low = middle + 1
		} else if key < middleKey {
			high = middle - 1
		} else {
			break
		}
	}

	childPageId, err := i.getChildPagePointerAt(high)
	if err != nil {
		return 0, err
	}

	return childPageId, nil
}

func (i *InternalNode) getSeparatorAt(index int32) (uint32, error) {
	if index < 0 || index >= int32(i.p.GetEntryCount()) {
		return 0, errors.New("separator index out of bounds")
	}
	separatorOffset := OffsetEntries + EntrySize*index
	return binary.BigEndian.Uint32(i.p.data[separatorOffset:]), nil
}

func (i *InternalNode) getChildPagePointerAt(index int32) (PageID, error) {
	if index < 0 || index > int32(i.p.GetEntryCount()) {
		return 0, errors.New("childPage index out of bounds")
	}
	index-- // entries hold the pointer to the right child page (values larger than separator key)
	childPagePointerOffset := OffsetEntries + EntrySize*index + KeySize
	return PageID(binary.BigEndian.Uint32(i.p.data[childPagePointerOffset:])), nil
}
