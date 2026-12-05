package auth

import "github.com/alexedwards/argon2id"

func HashPassword(pw string) (string, error) {
	hashedPw, err := argon2id.CreateHash(pw, argon2id.DefaultParams)
	if err != nil {
		return "", err
	}
	return hashedPw, nil
}

func CheckPasswordHash(pw string, hash string) (bool, error) {
	isMatch, err := argon2id.ComparePasswordAndHash(pw, hash)
	if err != nil {
		return false, err
	}
	return isMatch, nil
}
