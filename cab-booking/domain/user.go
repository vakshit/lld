package domain

import "github.com/google/uuid"

type User struct {
	id       string
	name     string
	phone    string
	email    string
	location *Location
}

func NewUser(name, phone, email string) *User {
	return &User{uuid.New().String(), name, phone, email, nil}
}

func (u *User) Id() string {
	return u.id
}
func (u *User) Name() string {
	return u.name
}
func (u *User) Phone() string {
	return u.phone
}
func (u *User) Email() string {
	return u.email
}
func (u *User) Location() *Location {
	return u.location
}

func (u *User) SetLocation(l *Location) *User {
	u.location = l
	return u
}
