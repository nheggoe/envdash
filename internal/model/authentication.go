package model

var _ error = (*ErrInvalidAuthEntry)(nil)

type ErrInvalidAuthEntry struct {
	message string
}

func (e *ErrInvalidAuthEntry) Error() string {
	return "incomplete auth entry: " + e.message
}

type AuthEntry struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	ApiKey    string `json:"key"`
	CreatedAt string `json:"createdAt"`
}

// Validate checks if the Name and Email fields in the AuthEntry are non-empty
// and returns an error that can be checked with
//
//	if err, ok := errors.AsType[*ErrIncompleteAuth](err); ok {
//		...
//	}
func (auth *AuthEntry) Validate() error {
	if auth.Name == "" {
		return &ErrInvalidAuthEntry{message: "name cannot be empty"}
	}
	if auth.Email == "" {
		return &ErrInvalidAuthEntry{message: "email cannot be empty"}
	}
	return nil
}
