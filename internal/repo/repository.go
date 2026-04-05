package repo

import "errors"

// ErrNotFound is returned when a requested document does not exist in the repository.
var ErrNotFound = errors.New("not found")

// Repositories aggregate all repository instances.
type Repositories struct {
	Auth         AuthenticationRepo
	Registration RegistrationRepo
	Notification NotificationRepo
	Cache        CacheRepo
}
