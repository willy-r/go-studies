package models

import (
	"backend/src/security"
	"errors"
	"strings"
	"time"

	"github.com/badoux/checkmail"
)

type User struct {
	Id        uint64    `json:"id,omitempty"`
	Name      string    `json:"name,omitempty"`
	Nick      string    `json:"nick,omitempty"`
	Email     string    `json:"email,omitempty"`
	Password  string    `json:"password,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func (u *User) Handle(update bool) error {
	if err := u.validate(update); err != nil {
		return err
	}

	if err := u.format(update); err != nil {
		return err
	}

	return nil
}

func (u *User) validate(update bool) error {
	if u.Name == "" {
		return errors.New("Field name is required")
	}

	if u.Nick == "" {
		return errors.New("Field nick is required")
	}

	if u.Email == "" {
		return errors.New("Field email is required")
	}

	if err := checkmail.ValidateFormat(u.Email); err != nil {
		return errors.New("Invalid email")
	}

	if !update && u.Password == "" {
		return errors.New("Field password is required")
	}

	return nil
}

func (u *User) format(update bool) error {
	u.Name = strings.TrimSpace(u.Name)
	u.Nick = strings.TrimSpace(u.Nick)
	u.Email = strings.TrimSpace(u.Email)

	if !update {
		hashedPassword, err := security.Hash(u.Password)
		if err != nil {
			return err
		}

		u.Password = string(hashedPassword)
	}

	return nil
}
