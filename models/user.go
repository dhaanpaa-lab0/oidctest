package models

import "context"

// User represents an authenticated user
type User struct {
	ID    string
	Email string
	Name  string
}

// UserFromContext extracts user information from the request context
func UserFromContext(ctx context.Context) *User {
	userID, _ := ctx.Value("user_id").(string)
	email, _ := ctx.Value("user_email").(string)
	name, _ := ctx.Value("user_name").(string)

	if userID == "" {
		return nil
	}

	return &User{
		ID:    userID,
		Email: email,
		Name:  name,
	}
}
