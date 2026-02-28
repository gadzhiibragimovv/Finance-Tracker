package utils

import (
	"golang.org/x/crypto/bcrypt"
)

// HashPassword - хеширует пароль с помощью bcrypt
// Принимает обычный пароль, возвращает хеш
func HashPassword(password string) (string, error) {
	// Генерируем хеш с cost=10 (баланс между безопасностью и скоростью)
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// VerifyPassword - проверяет соответствие пароля и хеша
// Возвращает nil если пароль правильный, ошибку если нет
func VerifyPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}
