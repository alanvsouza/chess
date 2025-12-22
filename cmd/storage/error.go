package storage

import "errors"

var (
	ErrInitialRootIdMismatch = errors.New("initial root and allocated page have different ids")
	ErrElementAlreadyIndexed = errors.New("the element is already present in the page")
	ErrOutOfBoundsPage       = errors.New("there is no page for the given pageId")
	ErrKeyNotFound           = errors.New("the key is not present in the index")
	ErrFileEmpty             = errors.New("can't read an empty page")
	ErrPageFull              = errors.New("the page is full")
)
