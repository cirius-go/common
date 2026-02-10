package uniqueid

import "github.com/google/uuid"

// New creates a new unique ID.
func New() string {
	id, err := uuid.NewV7()
	if err != nil {
		panic("failed to generate UUIDv7: " + err.Error())
	}
	return id.String()
}
