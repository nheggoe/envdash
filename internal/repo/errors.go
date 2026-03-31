package repo

import "errors"

// ErrNotFound is returned when a requested document does not exist in the repository.
var ErrNotFound = errors.New("not found")
