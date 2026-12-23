package auth

import (
	"fmt"

	"github.com/alexedwards/argon2id"
)

func HashPassword(password string) (string, error) {
	hashedPassword, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		fmt.Errorf("hashing password: %w", err)
		return "", err
	}
	fmt.Println(hashedPassword)
	return hashedPassword, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		fmt.Errorf("comparing password with hash: %w", err)
		return false, err
	}
	return match, nil
}
