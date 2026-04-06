package security

import "golang.org/x/crypto/bcrypt"

// HashPassword mengenkripsi password menggunakan bcrypt.
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// CheckPasswordHash membandingkan password plain dengan hash dari database.
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

type bcryptHasher struct{}

func NewPasswordHasher() *bcryptHasher {
	return &bcryptHasher{}
}

func (h *bcryptHasher) HashPassword(password string) (string, error) {
	return HashPassword(password)
}

func (h *bcryptHasher) CheckPasswordHash(password, hash string) bool {
	return CheckPasswordHash(password, hash)
}
