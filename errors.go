package floxy

import (
	"errors"
)

var (
	ErrEntityNotFound = errors.New("entity not found")
	ErrRowLocked      = errors.New("row is locked by another transaction")
)
