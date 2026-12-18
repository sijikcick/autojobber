package models

import (
	"database/sql"
	"fmt"
)

type User struct {
	ID      int
	Name    string
	Email   string
	Phone   string
	Address string
	City    string
}

func CreateUser(db *sql.DB, user *User) error {
	_, err := db.Exec("INSERT INTO users (name, email, phone, address, city) VALUES (?, ?, ?, ?, ?)",
		user.Name, user.Email, user.Phone, user.Address, user.City)
	if err != nil {
		return fmt.Errorf("failed to create user: %v", err)
	}
	return nil
}

func GetUser(db *sql.DB, email string) (*User, error) {
	var user User
	row := db.QueryRow("SELECT id, name, email, phone, address, city FROM users WHERE email = ?", email)
	if err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Phone, &user.Address, &user.City); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found: %s", email)
		}
		return nil, fmt.Errorf("failed to get user: %v", err)
	}
	return &user, nil
}
