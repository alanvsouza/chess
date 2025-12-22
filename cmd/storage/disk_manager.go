package storage

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
)

type DiskManager struct {
	file *os.File
}

func NewDiskManager(filename string) (*DiskManager, error) {
	dirname := "./storage/indexes/"
	path := filepath.Join(dirname, filename)

	os.MkdirAll(dirname, 0744)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open or create file %s: %w", filename, err)
	}

	return &DiskManager{
		file: file,
	}, nil
}

func (d *DiskManager) WritePage(page *Page) error {
	offset := int64(page.id) * PageSize
	_, err := d.file.WriteAt(page.data[:], offset)
	if err != nil {
		return fmt.Errorf("failed to write page: %w", err)
	}
	return nil
}

func (d *DiskManager) ReadPage(pageId PageID) (*Page, error) {
	if pageId == 0 {
		return nil, ErrOutOfBoundsPage
	}

	offset := int64(pageId) * PageSize
	page := NewPage(pageId)

	_, err := d.file.ReadAt(page.data[:], offset)
	if err != nil {
		return nil, fmt.Errorf("failed to read page: %w", err)
	}

	return page, nil
}

func (d *DiskManager) ReadHeader() (PageID, error) {
	fileInfo, err := d.file.Stat()
	if err != nil {
		return 0, fmt.Errorf("failed to read index file info")
	}
	if fileInfo.Size() == 0 {
		return 0, ErrFileEmpty
	}

	headerBytes := [PageSize]byte{}
	_, err = d.file.ReadAt(headerBytes[:], 0)
	if err != nil {
		return 0, fmt.Errorf("failed to read header: %w", err)
	}

	rootRrn := binary.BigEndian.Uint32(headerBytes[:])
	return PageID(rootRrn), nil
}

func (d *DiskManager) WriteHeader(rootRrn PageID) error {
	headerBytes := [PageSize]byte{}
	for i := range headerBytes[:] {
		headerBytes[i] = 0x0
	}
	binary.BigEndian.PutUint32(headerBytes[:], uint32(rootRrn))
	_, err := d.file.WriteAt(headerBytes[:], 0)
	if err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}
	return nil
}

func (d *DiskManager) AllocatePage() (PageID, error) {
	fileInfo, err := d.file.Stat()
	if err != nil {
		return 0, fmt.Errorf("failed to read fileInfo: %w", err)
	}

	return PageID(fileInfo.Size() / PageSize), nil
}

func (d *DiskManager) Close() (err error) {
	err = d.file.Close()
	if err != nil {
		err = fmt.Errorf("failed to close file: %w", err)
	}
	return
}
