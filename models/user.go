package models

type User struct {
	ID       int
	Name     string
	Email    string
	Password string
	Avatar   string // avatar colors: teal, purple, amber, rose, blue
}

type UserSession struct {
	UserID int
	Email  string
	Name   string
}
