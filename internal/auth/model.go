package auth

var _ error = (*ErrInvalidEntry)(nil)

type ErrInvalidEntry struct {
	message string
}

func (e *ErrInvalidEntry) Error() string {
	return "invalid auth entry: " + e.message
}

type Entry struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	APIKey    string `json:"key" firestore:"ApiKey"`
	CreatedAt string `json:"createdAt"`
}

// Validate checks that a name and email were provided.
func (auth *Entry) Validate() error {
	if auth.Name == "" {
		return &ErrInvalidEntry{message: "name cannot be empty"}
	}
	if auth.Email == "" {
		return &ErrInvalidEntry{message: "email cannot be empty"}
	}
	return nil
}
