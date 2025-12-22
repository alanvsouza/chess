package storage

import (
	"fmt"
)

type BTree struct {
	dm     *DiskManager
	rootId PageID
}

const initialRootRrn = 1

func NewBTree(filename string) (*BTree, error) {
	dm, err := NewDiskManager(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to instantiate DiskManager: %w", err)
	}

	rootId, err := dm.ReadHeader()
	if err == ErrFileEmpty {
		err = dm.WriteHeader(initialRootRrn)
		if err != nil {
			return nil, fmt.Errorf("failed to create file header: %w", err)
		}

		rootPageId, err := dm.AllocatePage()
		if err != nil {
			return nil, fmt.Errorf("failed to allocate root page: %w", err)
		}
		if rootPageId != initialRootRrn {
			return nil, ErrInitialRootIdMismatch
		}

		rootPage := NewPage(rootPageId)
		rootPage.SetNodeType(LeafNode)

		err = dm.WritePage(rootPage)
		if err != nil {
			return nil, fmt.Errorf("failed to write root page: %w", err)
		}

		rootId = rootPageId
	} else if err != nil {
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	return &BTree{
		dm:     dm,
		rootId: rootId,
	}, nil
}

func (t *BTree) Set(key uint32, offset uint32) error {
	rootPage, err := t.dm.ReadPage(t.rootId)
	if err != nil {
		return fmt.Errorf("failed to read root page: %w", err)
	}

	err = rootPage.InsertLeaf(key, offset, t.dm)
	if err != nil {
		return fmt.Errorf("failed to insert into leaf node: %w", err)
	}

	err = t.dm.WritePage(rootPage)
	if err != nil {
		return fmt.Errorf("failed to write root page: %w", err)
	}

	return nil
}

func (t *BTree) Get(key uint32) (uint32, error) {
	rootPage, err := t.dm.ReadPage(t.rootId)
	if err != nil {
		return 0, fmt.Errorf("failed to read root page: %w", err)
	}

	pos, found := rootPage.getPosition(key)
	if !found {
		return 0, ErrKeyNotFound
	}

	offset := rootPage.GetValueAt(pos)
	return offset, nil
}
