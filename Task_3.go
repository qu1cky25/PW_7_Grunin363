package main

import (
	"crypto/sha256"
	"fmt"
)

type User struct {
	Username string
	Email    string
	Password []byte
}

func (u *User) SetPassword(password string) {
	var hash = sha256.New()
	hash.Write([]byte(password))
	u.Password = hash.Sum(nil)
}

func (u *User) VerifyPassword(password string) bool {
	var hash = sha256.Sum256([]byte(password))
	return fmt.Sprintf("% x", hash) == fmt.Sprintf("% x", u.Password)
}

func main() {
	var user = User{"user1", "user1@gmail.com", nil}
	user.SetPassword("qwerty")

	if user.VerifyPassword("asdfgh") {
		fmt.Println("Пароль верный")
	} else {
		fmt.Println("Неверный пароль")
	}

	if user.VerifyPassword("qwerty") {
		fmt.Println("Пароль верный")
	} else {
		fmt.Println("Неверный пароль")
	}
}
