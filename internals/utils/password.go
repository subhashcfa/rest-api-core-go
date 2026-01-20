package utils

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {

	// bytes, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	fmt.Println("qqqqqq", password)
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	fmt.Println("string(hash)", string(hash))
	return string(hash), nil
	// return string(bytes), nil
}

func VerifyPassword(password, hashPassword string) error {

	fmt.Println("password", password)
	fmt.Println("hashPassword before", hashPassword)

	err := bcrypt.CompareHashAndPassword(
		[]byte(hashPassword),
		[]byte(password),
	)

	if err != nil {
		fmt.Println("err====", err)
		return err
	}

	return nil
}
