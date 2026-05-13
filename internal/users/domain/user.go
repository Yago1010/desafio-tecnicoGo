package domain

// User represents the persistence shape of a registered account.
type User struct {
	ID           string
	Email        string
	PasswordHash string
}
