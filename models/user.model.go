package models

type User struct {
	ID   int    `json:"id"`
	Name string `json:"login"`
	// Email string `json:"email"`
}
